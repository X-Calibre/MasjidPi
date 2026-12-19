package api

import (
	"github.com/X-Calibre/MasjidFrame/backend/internal/storage"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAddSetupFavourite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "favourites.json")
	s := Server{favourites: storage.NewFavourites(path)}
	for _, step := range []struct {
		body string
		code int
	}{
		{`{}`, 400}, {`{"id":"existing"}`, 204}, {`{"id":"offline"}`, 204}, {`{"id":"existing"}`, 204},
	} {
		w := httptest.NewRecorder()
		s.favouritesHandler(w, httptest.NewRequest("POST", "/api/favourites", strings.NewReader(step.body)))
		if w.Code != step.code {
			t.Fatalf("%s: %d", step.body, w.Code)
		}
	}
	got, err := storage.NewFavourites(path).Load()
	if err != nil || !slices.Equal(got, []string{"existing", "offline"}) {
		t.Fatalf("reloaded %v: %v", got, err)
	}
}
