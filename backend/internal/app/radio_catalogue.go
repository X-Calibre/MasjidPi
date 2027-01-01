package app

import (
	"context"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/listen"
	"github.com/X-Calibre/MasjidFrame/backend/internal/radio"
	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

func monitorRadioCatalogue(ctx context.Context, catalogue *radio.RemoteCatalogue, streams *stream.Store, controller *listen.Controller, log interface {
	Info(string, ...any)
	Warn(string, ...any)
}) {
	// Defer the first check to allow network initialisation and first-run setup.
	timer := time.NewTimer(2 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			changed, err := catalogue.Refresh(ctx)
			if err != nil {
				log.Warn("Radio catalogue refresh unavailable; retaining last known good", "error", err)
			} else if changed {
				stations := catalogue.Stations()
				streams.ReplaceKind(stream.KindRadio, stations)
				controller.RefreshRadioCatalogue(stations)
				log.Info("Verified radio catalogue updated", "stations", len(stations))
			}
			timer.Reset(24 * time.Hour)
		}
	}
}
