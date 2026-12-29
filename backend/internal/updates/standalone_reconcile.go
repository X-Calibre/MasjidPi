package updates

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"
)

// StandaloneInstallWorker is independent of the lifetime of the backend.
type StandaloneInstallWorker interface {
	Start(context.Context, StandaloneJob) error
	Active(context.Context) (bool, error)
	Progress(StandaloneJob) (StandaloneProgress, error)
	CurrentBootID() (string, error)
	PostBootHealth(context.Context, string) error
}

func (c *Controller) startStandalone(job installJob) (State, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	startErr := job.standalone.Start(ctx, job.standaloneJob)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.installing = false
	state, err := c.store.Load()
	if err != nil {
		return State{}, errors.Join(startErr, err)
	}
	state.CurrentVersion = c.currentVersion
	if startErr != nil && state.Installation != nil {
		state.Installation.LastError = startErr.Error()
	}
	state, err = c.reconcileStandaloneLocked(state)
	return c.viewState(state), errors.Join(startErr, err)
}

// reconcileStandaloneLocked is called with the controller mutex held. The
// unit's state is used only to identify a disappeared worker; a successful
// installation always requires the matching durable result and running version.
func (c *Controller) reconcileStandaloneLocked(state State) (State, error) {
	installation := state.Installation
	if c.standalone == nil || c.installing || installation == nil ||
		installation.PreviousVersion == "" || installation.StartedAt == nil ||
		state.AvailableRelease == nil || state.AvailableRelease.Architecture == "" ||
		(installation.Status != InstallStatusInstalling && installation.Status != InstallStatusRebootPending && installation.Status != InstallStatusProbation) {
		return state, nil
	}
	original := cloneState(state)
	job := StandaloneJob{
		ID:             installation.StandaloneID,
		Release:        *state.AvailableRelease,
		StartedAt:      *installation.StartedAt,
		CurrentVersion: installation.PreviousVersion,
	}
	progress, progressErr := c.standalone.Progress(job)
	if progressErr == nil && progress.matches(job) {
		installation.Standalone = &progress
	} else if progressErr == nil {
		progressErr = fmt.Errorf("updates: progress belongs to another standalone installation attempt")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	active, activeErr := c.standalone.Active(ctx)
	if activeErr != nil {
		// Do not turn an unknown worker state into a failed installation or
		// permit another update while the unit may still be running.
		return state, activeErr
	}
	if active {
		if progressErr == nil {
			installation.LastError = ""
		}
		return c.persistStandaloneChange(original, state)
	}

	attempt := &installation.Attempts[len(installation.Attempts)-1]
	finished := c.now().UTC()
	fail := func(message string) {
		installation.Status = InstallStatusFailed
		installation.LastError = message
		attempt.FinishedAt = &finished
		attempt.Succeeded = false
		attempt.Error = message
	}
	switch {
	case progressErr != nil || !progress.terminal():
		message := installation.LastError
		if message == "" {
			message = "Standalone update worker stopped without a matching completion record. Inspect journalctl -u " + standaloneWorkerUnit + " and the APT/dpkg logs."
		}
		fail(message)
	case progress.Phase == StandalonePhaseFailed:
		message := progress.Error
		if message == "" {
			message = "Standalone update worker failed. Inspect journalctl -u " + standaloneWorkerUnit + "."
		}
		fail(message)
	case c.currentVersion != job.Release.Version:
		fail("Standalone worker reported success, but the running application version does not match the approved release.")
	default:
		attempt.FinishedAt = &progress.UpdatedAt
		attempt.Succeeded = true
		attempt.Error = ""
		installation.LastError = ""
		installation.StagedAt = &progress.UpdatedAt
		if progress.RebootRequired {
			bootID, err := c.standalone.CurrentBootID()
			if err != nil || bootID == "" || bootID == progress.BootID {
				installation.Status = InstallStatusRebootPending
				return c.persistStandaloneChange(original, state)
			}
			// A different boot is necessary, but not sufficient: validate
			// the new backend and all installed components after boot.
			installation.Standalone.RebootRequired = false
			installation.RebootRequestedAt = nil
			installation.RebootError = ""
			if installation.PostBootStartedAt == nil {
				installation.PostBootStartedAt = &finished
			}
			healthCtx, healthCancel := context.WithTimeout(context.Background(), 5*time.Second)
			healthErr := c.standalone.PostBootHealth(healthCtx, job.Release.Version)
			healthCancel()
			if healthErr != nil {
				if finished.Sub(*installation.PostBootStartedAt) >= 10*time.Minute {
					fail("Standalone post-reboot health checks failed: " + healthErr.Error() + ". OS packages have not been rolled back.")
				} else {
					installation.Status = InstallStatusProbation
				}
				return c.persistStandaloneChange(original, state)
			}
		}
		installation.Status = InstallStatusInstalled
		installation.RebootRequestedAt = nil
		installation.RebootError = ""
		installation.ConfirmedAt = &finished
	}
	return c.persistStandaloneChange(original, state)
}

func (c *Controller) persistStandaloneChange(original, state State) (State, error) {
	if reflect.DeepEqual(original, state) {
		return state, nil
	}
	state.Platform = nil
	state.ImmediateInstall = nil
	if err := c.store.Save(state); err != nil {
		return original, err
	}
	return state, nil
}

func standaloneFailureAtRunningVersion(state State, currentVersion string) bool {
	return state.AvailableRelease != nil && state.AvailableRelease.Architecture != "" &&
		state.Installation != nil && state.Installation.Status == InstallStatusFailed &&
		state.Installation.Version == currentVersion
}
