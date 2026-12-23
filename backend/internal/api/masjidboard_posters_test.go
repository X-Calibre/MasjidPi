package api

import (
	"bytes"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/display"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
	boardruntime "github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/runtime"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/selection"
	"image"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPosterResize(t *testing.T) {
	if _, e := preparePoster(bytes.NewBufferString("invalid")); e == nil {
		t.Fatal("invalid accepted")
	}
	raw := new(bytes.Buffer)
	if e := png.Encode(raw, image.NewRGBA(image.Rect(0, 0, 2400, 1200))); e != nil {
		t.Fatal(e)
	}
	data, e := preparePoster(raw)
	if e != nil {
		t.Fatal(e)
	}
	cfg, e := jpeg.DecodeConfig(bytes.NewReader(data))
	if e != nil || cfg.Width != 1920 || cfg.Height != 960 {
		t.Fatal(cfg, e)
	}
}
func TestPosterCacheAndVisibility(t *testing.T) {
	id := "testPosterABC123"
	b := selection.Board{CatalogueID: "test"}
	board := model.Board{Media: []model.Media{{SourceID: id, MediaType: "poster"}, {SourceID: id, MediaType: "large"}}}
	provider := fakeMasjidBoardStatusProvider{configured: true, selection: selection.State{Boards: []selection.Board{b}}, results: []boardruntime.Result{{Selection: b, Board: &board, LastSuccessfulUpdate: time.Now()}}}
	dir := t.TempDir()
	cache := filepath.Join(dir, "poster-cache")
	if e := os.Mkdir(cache, 0700); e != nil {
		t.Fatal(e)
	}
	url := display.PosterURL(id)
	if e := os.WriteFile(filepath.Join(cache, filepath.Base(url)+".jpg"), []byte("cached"), 0600); e != nil {
		t.Fatal(e)
	}
	check := func(want int) {
		s := Server{masjidBoardCataloguePath: filepath.Join(dir, "boards.json"), masjidBoardService: provider}
		w := httptest.NewRecorder()
		s.masjidBoardPoster(w, httptest.NewRequest("GET", url, nil))
		if w.Code != want || (want == 200 && w.Body.String() != "cached") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	check(200)
	if len(display.Build(true, provider.selection, provider.results).Boards[0].Posters) != 1 {
		t.Fatal("duplicate")
	}
	disabled := false
	provider.selection.ShowMasjidPosters = &disabled
	check(404)
	provider.selection.ShowMasjidPosters = nil
	provider.results[0].LastSuccessfulUpdate = time.Now().Add(-25 * time.Hour)
	check(404)
	provider.results[0].LastSuccessfulUpdate = time.Now()
	board.Media = nil
	check(404)
}

func TestSharedCommunityPosterAppearsOnceAcrossBoards(t *testing.T) {
	first, second := selection.Board{CatalogueID: "first"}, selection.Board{CatalogueID: "second"}
	state := selection.State{Boards: []selection.Board{first, second}}
	board := model.Board{Media: []model.Media{{SourceID: "sharedPoster123", MediaType: "community"}}}
	results := []boardruntime.Result{
		{Selection: first, Board: &board, LastSuccessfulUpdate: time.Now()},
		{Selection: second, Board: &board, LastSuccessfulUpdate: time.Now()},
	}
	view := display.Build(true, state, results)
	if len(view.Boards[0].Posters) != 1 || len(view.Boards[1].Posters) != 0 {
		t.Fatal("shared artwork should appear once")
	}
	results[0].LastSuccessfulUpdate = time.Now().Add(-25 * time.Hour)
	view = display.Build(true, state, results)
	if len(view.Boards[0].Posters) != 0 || len(view.Boards[1].Posters) != 1 {
		t.Fatal("expired board must not hide current artwork")
	}
}

type posterPreferences struct{ fakeMasjidBoardStatusProvider }

func (p *posterPreferences) SetPosterHidden(url string, hide bool) error {
	if hide {
		p.selection.HiddenPosters = []string{url}
	} else {
		p.selection.HiddenPosters = nil
	}
	return nil
}

func TestHiddenPosterAccess(t *testing.T) {
	id := "testPosterABC123"
	b := selection.Board{CatalogueID: "test", Name: "Example"}
	board := model.Board{Media: []model.Media{{SourceID: id, MediaType: "poster"}}}
	p := &posterPreferences{fakeMasjidBoardStatusProvider{configured: true, selection: selection.State{Boards: []selection.Board{b}}, results: []boardruntime.Result{{Selection: b, Board: &board, LastSuccessfulUpdate: time.Now()}}}}
	dir := t.TempDir()
	s := Server{masjidBoardCataloguePath: filepath.Join(dir, "boards.json"), masjidBoardService: p}
	cache := filepath.Join(dir, "poster-cache")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	url := display.PosterURL(id)
	raw := new(bytes.Buffer)
	if err := jpeg.Encode(raw, image.NewRGBA(image.Rect(0, 0, 640, 320)), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, filepath.Base(url)+".jpg"), raw.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	settings := func(method, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		s.masjidBoardHiddenPosters(w, httptest.NewRequest(method, "/api/masjidboard/hidden-posters", bytes.NewBufferString(body)))
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	imageRequest := func(suffix string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		s.masjidBoardPoster(w, httptest.NewRequest("GET", url+suffix, nil))
		if w.Code != want {
			t.Fatal(w.Code, want)
		}
		if suffix != "" && want == 200 {
			cfg, err := jpeg.DecodeConfig(w.Body)
			if err != nil || cfg.Width != 256 || cfg.Height != 128 {
				t.Fatal(cfg, err)
			}
		}
	}
	settings("PUT", `{"action":"hide","url":"/unknown"}`, 404)
	hide := `{"action":"hide","url":"` + url + `"}`
	settings("PUT", hide, 204)
	imageRequest("", 404)
	imageRequest("?thumbnail=1", 200)
	if !bytes.Contains([]byte(settings("GET", "", 200)), []byte(url)) {
		t.Fatal("missing hidden poster")
	}
	settings("PUT", `{"action":"restore","url":"`+url+`"}`, 204)
	imageRequest("", 200)
	imageRequest("?thumbnail=1", 404)
	settings("PUT", hide, 204)
	board.Media = nil
	imageRequest("?thumbnail=1", 404)
	if bytes.Contains([]byte(settings("GET", "", 200)), []byte(url)) {
		t.Fatal("withdrawn thumbnail")
	}
	settings("PUT", `{"action":"restore_all"}`, 204)
	imageRequest("", 404)
}
