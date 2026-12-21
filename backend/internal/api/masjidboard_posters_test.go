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
