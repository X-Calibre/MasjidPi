package api

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/display"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
	boardruntime "github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/runtime"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/selection"
)

type simulatedPosterSource struct {
	data    []byte
	offline bool
	calls   int
}

func (s *simulatedPosterSource) RoundTrip(r *http.Request) (*http.Response, error) {
	s.calls++
	if s.offline {
		return nil, errors.New("offline")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(s.data)), Request: r}, nil
}

func TestPosterOfflineAndWithdrawal(t *testing.T) {
	// Serial only. Intercept every HTTP request, including cache misses.
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, image.NewRGBA(image.Rect(0, 0, 720, 960)), nil); err != nil {
		t.Fatal(err)
	}
	source := &simulatedPosterSource{data: raw.Bytes()}
	original := http.DefaultTransport
	http.DefaultTransport = source
	t.Cleanup(func() { http.DefaultTransport = original })
	id := "offlineTest123"
	url := display.PosterURL(id)
	dir := t.TempDir()
	cache := filepath.Join(dir, "poster-cache", filepath.Base(url)+".jpg")
	b := selection.Board{CatalogueID: "test"}
	board := model.Board{Media: []model.Media{{SourceID: id, MediaType: "community"}}}
	p := &fakeMasjidBoardStatusProvider{configured: true, selection: selection.State{Boards: []selection.Board{b}}, results: []boardruntime.Result{{Selection: b, Board: &board, LastSuccessfulUpdate: time.Now()}}}
	get := func(code, calls int) []byte {
		t.Helper()
		s := Server{masjidBoardCataloguePath: filepath.Join(dir, "boards.json"), masjidBoardService: p}
		w := httptest.NewRecorder()
		s.masjidBoardPoster(w, httptest.NewRequest("GET", url, nil))
		if w.Code != code || source.calls != calls {
			t.Fatalf("status %d, source calls %d, expected %d/%d", w.Code, source.calls, code, calls)
		}
		return w.Body.Bytes()
	}
	first := get(200, 1)
	if _, err := jpeg.Decode(bytes.NewReader(first)); err != nil {
		t.Fatal(err)
	}
	source.offline = true
	if !bytes.Equal(first, get(200, 1)) {
		t.Fatal("offline image changed")
	}
	stale := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(cache, stale, stale); err != nil {
		t.Fatal(err)
	}
	get(502, 2)
	source.offline = false
	get(200, 3)
	source.offline = true
	p.results[0].LastSuccessfulUpdate = stale
	get(404, 3)
	p.results[0].LastSuccessfulUpdate = time.Now()
	get(200, 3)
	p.results[0].Board = &model.Board{}
	if len(display.Build(true, p.selection, p.results).Boards[0].Posters) != 0 {
		t.Fatal("withdrawn poster still listed")
	}
	get(404, 3)
	if _, err := os.Stat(cache); err != nil {
		t.Fatal("expected file still on disk", err)
	}
}
