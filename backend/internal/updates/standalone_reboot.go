package updates

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const standaloneRebootRetryDelay = 2 * time.Minute

// EvaluateStandaloneReboot deliberately shares the installation playback,
// Adhan and maintenance-window protections. Only a successful standalone
// worker result requesting a reboot can reach the reboot command.
func EvaluateStandaloneReboot(state State, conditions InstallConditions) InstallEvaluation {
	if state.Platform == nil || !state.Platform.Supported || state.Platform.Kind != PlatformStandalone {
		return blockedInstall("standalone updates are not supported")
	}
	installation := state.Installation
	if installation == nil || installation.Status != InstallStatusRebootPending ||
		installation.Standalone == nil || installation.Standalone.Phase != StandalonePhaseSucceeded ||
		!installation.Standalone.RebootRequired || !installation.Standalone.OSUpdated ||
		installation.Version != state.CurrentVersion {
		return blockedInstall("no completed standalone update requires a restart")
	}
	now := conditions.Now
	if now.IsZero() {
		now = time.Now()
	}
	if installation.RebootRequestedAt != nil {
		elapsed := now.Sub(*installation.RebootRequestedAt)
		if elapsed >= 0 && elapsed < standaloneRebootRetryDelay {
			return blockedInstall("a restart has already been requested")
		}
	}
	if conditions.PlaybackActive && (!conditions.Immediate || !conditions.InterruptPlayback) {
		return blockedInstall("audio playback is active")
	}
	if withinAdhanGuard(now, conditions.AdhanTimes) {
		return blockedInstall("an Adhan is within 15 minutes")
	}
	if !conditions.Immediate {
		if _, withinWindow := installationWindow(now); !withinWindow {
			return blockedInstall("outside the 23:00–03:00 maintenance window")
		}
	}
	return InstallEvaluation{Allowed: true}
}

// RequestStandaloneReboot records the decision before calling systemd.
// Duplicate requests remain blocked across a backend restart. A failed or
// unfulfilled request can be retried without reinstalling any OS packages.
func (c *Controller) RequestStandaloneReboot(conditions InstallConditions, beforeReboot func()) (State, error) {
	c.mu.Lock()
	state, err := c.store.Load()
	if err != nil {
		c.mu.Unlock()
		return State{}, err
	}
	state.CurrentVersion = c.currentVersion
	state, err = c.reconcileStandaloneLocked(state)
	if err != nil {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, err
	}
	view := c.viewState(state)
	decision := EvaluateStandaloneReboot(view, conditions)
	if !decision.Allowed || c.rebooter == nil || c.standalone == nil {
		c.mu.Unlock()
		if !decision.Allowed {
			return view, fmt.Errorf("updates: standalone restart blocked: %s", decision.Reason)
		}
		return view, fmt.Errorf("updates: standalone restart is unavailable")
	}
	// Reconciliation must have completed with an inactive unit. Verify again
	// before interrupting audio or requesting a system restart.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	active, activeErr := c.standalone.Active(ctx)
	cancel()
	if active || activeErr != nil {
		c.mu.Unlock()
		return view, fmt.Errorf("updates: cannot restart while the standalone worker may be active")
	}
	now := c.now().UTC()
	state.Installation.RebootRequestedAt = &now
	state.Installation.RebootError = ""
	attemptID := state.Installation.StandaloneID
	rebooter := c.rebooter
	saved, err := c.saveState(state)
	c.mu.Unlock()
	if err != nil {
		return saved, err
	}
	if beforeReboot != nil {
		beforeReboot()
	}
	rebootCtx, rebootCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer rebootCancel()
	if rebootErr := rebooter.Reboot(rebootCtx); rebootErr != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		latest, loadErr := c.store.Load()
		if loadErr != nil {
			return saved, errors.Join(rebootErr, loadErr)
		}
		if latest.Installation != nil && latest.Installation.StandaloneID == attemptID &&
			latest.Installation.Status == InstallStatusRebootPending {
			latest.Installation.RebootRequestedAt = nil
			latest.Installation.RebootError = rebootErr.Error()
			latest, loadErr = c.saveState(latest)
		}
		return latest, errors.Join(rebootErr, loadErr)
	}
	return saved, nil
}
