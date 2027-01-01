package playback

import (
	"errors"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

const maxSoftwareVolume = 150

type softwareVolumePlayer interface {
	SoftwareVolume(volume int) error
}

// ListenOutput adapts the existing endpoint/retry playback manager to the
// higher-level Listen priority controller. The controller decides whether a
// masjid or radio source should be active; Manager continues to own endpoint
// fallback, retries and MPV lifecycle handling.
type ListenOutput struct {
	manager *Manager
}

func NewListenOutput(manager *Manager) *ListenOutput {
	return &ListenOutput{manager: manager}
}

func (o *ListenOutput) Activate(selected stream.Stream, softwareVolume int) error {
	if o == nil || o.manager == nil {
		return errors.New("playback manager is not configured")
	}
	if err := o.SetSoftwareVolume(softwareVolume); err != nil {
		return err
	}
	o.manager.Play(selected)
	return nil
}

func (o *ListenOutput) SetSoftwareVolume(volume int) error {
	if o == nil || o.manager == nil {
		return errors.New("playback manager is not configured")
	}
	if volume < 0 || volume > maxSoftwareVolume {
		return errors.New("source volume must be between 0 and 150")
	}
	player, ok := o.manager.player.(softwareVolumePlayer)
	if !ok {
		return errors.New("player does not support software volume")
	}
	return player.SoftwareVolume(volume)
}

func (o *ListenOutput) Stop() error {
	if o == nil || o.manager == nil {
		return errors.New("playback manager is not configured")
	}
	o.manager.Stop()
	return nil
}

func (o *ListenOutput) AdhaanPlaying() bool {
	status := o.manager.Status()
	return status.Listening && status.StreamID == "adhaan"
}

// MasjidPlaybackViable lets Listen preserve an existing broadcast through a
// status outage, including an already-in-progress endpoint attempt. Once
// Manager has exhausted its endpoints and entered retry backoff, Listen can
// return to the normal radio resume policy without repeatedly probing an
// unconfirmed mount.
func (o *ListenOutput) MasjidPlaybackViable(id string) bool {
	if o == nil || o.manager == nil {
		return false
	}
	status := o.manager.Status()
	if !status.Listening || status.StreamID != id {
		return false
	}
	switch State(status.State) {
	case StateWaiting, StateConnecting, StatePlaying:
		return true
	default:
		return false
	}
}
