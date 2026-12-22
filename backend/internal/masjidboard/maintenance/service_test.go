package maintenance

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/hierarchy"
)

type blockedSource struct {
	hierarchy.Source
	requests int
	resume   chan struct{}
}

func (b *blockedSource) Countries(context.Context) ([]hierarchy.Location, error) {
	b.requests++
	<-b.resume
	return nil, errors.New("offline")
}

type emptyStore struct{ hierarchy.Persistence }

func (emptyStore) Load() (hierarchy.State, error) { return hierarchy.State{}, nil }

func TestStartupAndWizardShareDownload(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &blockedSource{resume: make(chan struct{})}
		service := Service{Hierarchy: &hierarchy.Updater{Source: source, Store: emptyStore{}}}
		done := make(chan error, 2)
		for _, manual := range []bool{false, true} {
			go func() { _, err := service.refreshLocations(t.Context(), time.Now(), manual); done <- err }()
			synctest.Wait()
		}
		close(source.resume)
		for range 2 {
			if <-done == nil {
				t.Fatal("expected offline error")
			}
		}
		if source.requests != 1 {
			t.Fatalf("got %d downloads", source.requests)
		}
		_, _ = service.RefreshHierarchy(t.Context(), time.Now())
		if source.requests != 2 {
			t.Fatal("retry did not start a new download")
		}
	})
}
