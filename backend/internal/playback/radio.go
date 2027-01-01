package playback

import (
	"context"
	"errors"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/player"
	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

const radioProbeInterval = 5 * time.Minute

type probeResult struct {
	offline bool
	err     error
}

func (m *Manager) startProbe(ctx context.Context, state *runtimeState, selected *stream.Stream, endpoint string) {
	ctx, cancel := context.WithCancel(ctx)
	results := make(chan probeResult, 1)
	state.probeCancel = cancel
	state.probeResults = results
	go func() {
		defer cancel()
		offline, err := m.offlineProbe.Check(ctx, endpoint, selected.OfflineFingerprints)
		results <- probeResult{offline: offline, err: err}
	}()
}

func (m *Manager) handleProbeResult(state *runtimeState, result probeResult) {
	state.probeCancel = nil
	state.probeResults = nil
	selected, listening, _ := m.snapshot()
	if !listening || selected == nil || selected != state.selection {
		return
	}
	endpoint := state.candidates[state.candidateIndex]
	if result.offline {
		m.failRadioEndpoint(state, selected, endpoint, errors.New("confirmed repeated offline announcement"), nil)
		return
	}
	if result.err != nil && !state.active {
		m.failRadioEndpoint(state, selected, endpoint, result.err, nil)
		return
	}
	if result.err != nil && m.log != nil {
		m.log.Warn("Radio offline probe inconclusive", "stream_id", selected.ID, "error", result.err)
	}
	state.preflightPassed = true
	state.nextProbe = time.Now().Add(radioProbeInterval)
	m.notify()
}

func (m *Manager) setRetryState(state *runtimeState, selected *stream.Stream, reason string, status *player.Status) {
	if selected.Kind == stream.KindRadio {
		state.offlineReason = reason
		m.setStateFor(selected, StateOffline, reason, status)
	} else {
		m.setStateFor(selected, StateRetrying, reason, status)
	}
}

func (m *Manager) failRadioEndpoint(state *runtimeState, selected *stream.Stream, endpoint string, err error, status *player.Status) {
	if m.tryNextCandidate(state) {
		m.setStateFor(selected, StateConnecting, "", status)
		m.logEndpointFailure(selected, endpoint, err)
		return
	}
	delay := m.scheduleRetry(state)
	m.setRetryState(state, selected, err.Error(), status)
	m.logRetry(selected, "all radio endpoints unavailable", err, delay)
}
