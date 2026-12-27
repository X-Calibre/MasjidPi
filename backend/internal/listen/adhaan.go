package listen

import (
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

type adhaanSchedule struct {
	enabled     bool
	recording   stream.Stream
	due         func(time.Time) time.Time
	lastHandled time.Time
}

func (c *Controller) ConfigureAdhaan(path string, due func(time.Time) time.Time, enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.adhaan.recording = stream.Stream{ID: "adhaan", Kind: stream.KindAdhaan, Name: "Adhaan", URL: path}
	c.adhaan.due = due
	c.adhaan.enabled = enabled
	c.notifyLocked()
}

func (c *Controller) SetAdhaanEnabled(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.adhaan.enabled = enabled
	c.notifyLocked()
}

func (c *Controller) playAdhaan(active ActiveSource, volume int, live bool) bool {
	c.mu.Lock()
	schedule := c.adhaan
	c.mu.Unlock()
	if !schedule.enabled || schedule.due == nil {
		return false
	}
	if active == ActiveAdhaan && !live {
		output, ok := c.output.(interface{ AdhaanPlaying() bool })
		return ok && output.AdhaanPlaying()
	}
	due := schedule.due(time.Now())
	if due.IsZero() || !due.After(schedule.lastHandled) {
		return false
	}
	c.mu.Lock()
	c.adhaan.lastHandled = due
	c.mu.Unlock()
	if live {
		return false
	}
	c.activate(ActiveAdhaan, schedule.recording, volume)
	return true
}
