package updates

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

type CommandInstaller struct {
	Directory string
	Command   string
}

func (i CommandInstaller) Install(ctx context.Context, version string) error {
	if _, err := ParseStableVersion(version); err != nil {
		return err
	}
	if i.Directory == "" {
		return fmt.Errorf("updates: download directory is required")
	}
	command := i.Command
	if command == "" {
		command = "/usr/local/sbin/masjidframe-update"
	}
	bundle := filepath.Join(
		i.Directory,
		fmt.Sprintf("masjidframe-update-%s-pi3.tar.zst", version),
	)
	output, err := exec.CommandContext(
		ctx,
		command,
		"install",
		bundle,
		bundle+".minisig",
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("updates: install bundle: %w: %s", err, string(output))
	}
	return nil
}

type CommandRebooter struct {
	Command string
}

func (r CommandRebooter) Reboot(ctx context.Context) error {
	command := r.Command
	if command == "" {
		command = "/usr/bin/systemctl"
	}
	if output, err := exec.CommandContext(ctx, command, "reboot").CombinedOutput(); err != nil {
		return fmt.Errorf("updates: request reboot: %w: %s", err, string(output))
	}
	return nil
}

type installJob struct {
	version       string
	installer     UpdateInstaller
	standalone    StandaloneInstallWorker
	standaloneJob StandaloneJob
	rebooter      DeviceRebooter
}

// StartInstall records the install attempt synchronously and performs the
// staging and reboot work independently of the HTTP request that started it.
func (c *Controller) StartInstall(
	conditions InstallConditions,
) (State, error) {
	return c.StartInstallWithBeforeStage(conditions, nil)
}

// StartInstallWithBeforeStage reserves the verified installation first, then
// runs the application-side playback interruption before staging begins.
func (c *Controller) StartInstallWithBeforeStage(conditions InstallConditions, beforeStage func()) (State, error) {
	state, job, err := c.beginInstall(conditions)
	if err != nil {
		return state, err
	}
	if beforeStage != nil {
		beforeStage()
	}
	go func() {
		_, _ = c.runInstall(context.Background(), job)
	}()
	return state, nil
}

func (c *Controller) Install(
	ctx context.Context,
	conditions InstallConditions,
) (State, error) {
	state, job, err := c.beginInstall(conditions)
	if err != nil {
		return state, err
	}
	return c.runInstall(ctx, job)
}

func (c *Controller) beginInstall(
	conditions InstallConditions,
) (State, installJob, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, err := c.store.Load()
	if err != nil {
		return State{}, installJob{}, err
	}
	state.CurrentVersion = c.currentVersion
	if err := c.platformError(); err != nil {
		return c.viewState(state), installJob{}, err
	}
	if !c.releaseMatchesPlatform(state.AvailableRelease) {
		return c.viewState(state), installJob{}, fmt.Errorf("updates: available release does not match installation platform")
	}
	state, err = c.reconcileStandaloneLocked(state)
	if err != nil {
		return c.viewState(state), installJob{}, err
	}
	if state.Installation != nil &&
		(state.Installation.Status == InstallStatusInstalling ||
			state.Installation.Status == InstallStatusRebootPending ||
			state.Installation.Status == InstallStatusProbation ||
			state.Installation.Status == InstallStatusInstalled) {
		return cloneState(state), installJob{}, fmt.Errorf(
			"updates: installation state is %s",
			state.Installation.Status,
		)
	}
	decision := EvaluateInstall(state, conditions)
	if !decision.Allowed {
		return cloneState(state), installJob{}, fmt.Errorf(
			"updates: installation blocked: %s",
			decision.Reason,
		)
	}
	if c.installing {
		return cloneState(state), installJob{}, fmt.Errorf(
			"updates: installation is already running",
		)
	}
	standalone := state.AvailableRelease.Architecture != ""
	if (standalone && c.standalone == nil) || (!standalone && (c.installer == nil || c.rebooter == nil)) {
		return cloneState(state), installJob{}, fmt.Errorf(
			"updates: installer is unavailable",
		)
	}

	now := c.now().UTC()
	version := state.AvailableRelease.Version
	var workerJob StandaloneJob
	if standalone {
		workerJob, err = newStandaloneJob(*state.AvailableRelease, now, c.currentVersion)
		if err != nil {
			return c.viewState(state), installJob{}, err
		}
		// Unlike the legacy direct appliance installer API, the worker always
		// requires persisted explicit or deadline-based approval.
		if state.ApprovedAt == nil && (state.ApprovalDeadline == nil || now.Before(*state.ApprovalDeadline)) {
			return c.viewState(state), installJob{}, fmt.Errorf("updates: standalone installation requires approval")
		}
	}
	attempts := retainedAttempts(state.Installation, now)
	attempts = append(attempts, InstallAttempt{
		StartedAt: now,
		Immediate: conditions.Immediate,
	})
	state.Installation = &InstallationState{
		Version:   version,
		Status:    InstallStatusInstalling,
		StartedAt: &now,
		Attempts:  attempts,
	}
	if standalone {
		state.Installation.PreviousVersion = c.currentVersion
		state.Installation.StandaloneID = workerJob.ID
	}
	saved, err := c.saveState(state)
	if err != nil {
		return saved, installJob{}, err
	}
	c.installing = true
	if standalone {
		return saved, installJob{version: version, standalone: c.standalone, standaloneJob: workerJob}, nil
	}
	return saved, installJob{
		version:   version,
		installer: c.installer,
		rebooter:  c.rebooter,
	}, nil
}

func (c *Controller) runInstall(
	ctx context.Context,
	job installJob,
) (State, error) {
	if job.standalone != nil {
		return c.startStandalone(job)
	}
	installErr := job.installer.Install(ctx, job.version)

	c.mu.Lock()
	c.installing = false
	state, loadErr := c.store.Load()
	if loadErr != nil {
		c.mu.Unlock()
		return State{}, loadErr
	}
	state.CurrentVersion = c.currentVersion
	finished := c.now().UTC()
	if state.Installation == nil || state.Installation.Version != job.version {
		c.mu.Unlock()
		return cloneState(state), fmt.Errorf(
			"updates: installation state changed while staging",
		)
	}
	if len(state.Installation.Attempts) == 0 {
		c.mu.Unlock()
		return cloneState(state), fmt.Errorf(
			"updates: installation attempt disappeared while staging",
		)
	}
	attempt := &state.Installation.Attempts[len(state.Installation.Attempts)-1]
	attempt.FinishedAt = &finished
	if installErr != nil {
		attempt.Error = installErr.Error()
		state.Installation.Status = InstallStatusFailed
		state.Installation.LastError = installErr.Error()
		saved, saveErr := c.saveState(state)
		c.mu.Unlock()
		if saveErr != nil {
			return saved, errors.Join(installErr, saveErr)
		}
		return saved, installErr
	}

	attempt.Succeeded = true
	state.Installation.Status = InstallStatusRebootPending
	state.Installation.StagedAt = &finished
	state.Installation.LastError = ""
	saved, saveErr := c.saveState(state)
	c.mu.Unlock()
	if saveErr != nil {
		return saved, saveErr
	}

	if rebootErr := job.rebooter.Reboot(ctx); rebootErr != nil {
		c.mu.Lock()
		latest, loadErr := c.store.Load()
		if loadErr == nil && latest.Installation != nil &&
			latest.Installation.Version == job.version {
			latest.Installation.LastError = rebootErr.Error()
			latest, loadErr = c.saveState(latest)
		}
		c.mu.Unlock()
		if loadErr != nil {
			return latest, errors.Join(rebootErr, loadErr)
		}
		return latest, rebootErr
	}
	return saved, nil
}

func retainedAttempts(
	installation *InstallationState,
	now time.Time,
) []InstallAttempt {
	if installation == nil {
		return nil
	}
	cutoff := now.Add(-FailureHistoryRetention)
	attempts := make([]InstallAttempt, 0, len(installation.Attempts))
	for _, attempt := range installation.Attempts {
		if !attempt.StartedAt.Before(cutoff) {
			attempts = append(attempts, attempt)
		}
	}
	return attempts
}
