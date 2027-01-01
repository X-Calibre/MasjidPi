package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
)

// applianceUpdates binds the platform-neutral update controller to live
// appliance safety inputs without introducing playback or Board dependencies
// into the updates package.
type applianceUpdates struct {
	*updates.Controller
	installGate       sync.Mutex
	resetPending      bool
	mu                sync.RWMutex
	playback          updatePlaybackProvider
	board             updateBoardProvider
	trial             updates.TrialStatusSource
	releaseRecordPath string
	immediateRequest  *updates.ImmediateInstallState
	now               func() time.Time
}

func (a *applianceUpdates) SetTrialStatusSource(source updates.TrialStatusSource) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.trial = source
}

func (a *applianceUpdates) SetReleaseRecordPath(path string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.releaseRecordPath = path
}

func (a *applianceUpdates) Status() (updates.State, error) {
	return a.withImmediateRequest(a.reconciledStatus())
}

func (a *applianceUpdates) withImmediateRequest(state updates.State, err error) (updates.State, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if request := a.immediateRequest; request != nil && state.AvailableRelease != nil &&
		request.Version == state.AvailableRelease.Version {
		copy := *request
		state.ImmediateInstall = &copy
	}
	return state, err
}

func (a *applianceUpdates) immediatePending() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.immediateRequest != nil && a.immediateRequest.Status == updates.ImmediateInstallPreparing
}

func (a *applianceUpdates) setImmediateRequest(request *updates.ImmediateInstallState) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.immediateRequest = request
}

func (a *applianceUpdates) reconciledStatus() (updates.State, error) {
	a.mu.RLock()
	source := a.trial
	releaseRecordPath := a.releaseRecordPath
	a.mu.RUnlock()
	if source == nil {
		return a.Controller.Status()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	status, err := source.Status(ctx)
	if err != nil {
		return a.Controller.Status()
	}
	runningReleaseVersion := ""
	if releaseRecordPath != "" {
		version, readErr := updates.ReadInstalledReleaseVersion(
			releaseRecordPath,
		)
		if readErr != nil {
			return a.Controller.Status()
		}
		runningReleaseVersion = version
	}
	return a.Controller.ReconcileTrial(status, runningReleaseVersion)
}

func (a *applianceUpdates) Check(ctx context.Context) (updates.State, error) {
	if !a.installGate.TryLock() {
		return a.Status()
	}
	defer a.installGate.Unlock()
	state, err := a.Status()
	if err != nil {
		return state, err
	}
	if a.immediatePending() {
		return state, nil
	}
	if state.Installation != nil {
		switch state.Installation.Status {
		case updates.InstallStatusInstalling,
			updates.InstallStatusRebootPending,
			updates.InstallStatusProbation:
			return state, nil
		}
	}
	return a.withImmediateRequest(a.Controller.Check(ctx))
}

func newApplianceUpdates(controller *updates.Controller) *applianceUpdates {
	return &applianceUpdates{Controller: controller, now: time.Now}
}

func (a *applianceUpdates) SetSafetyProviders(
	playback updatePlaybackProvider,
	board updateBoardProvider,
) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.playback = playback
	a.board = board
}

func (a *applianceUpdates) Install(
	ctx context.Context,
	immediate bool,
	interruptPlayback bool,
) (updates.State, error) {
	a.installGate.Lock()
	defer a.installGate.Unlock()
	if a.resetPending {
		return updates.State{}, errors.New("reset pending")
	}
	if a.immediatePending() {
		return updates.State{}, errors.New("an Install Now request is already preparing")
	}

	a.mu.RLock()
	playbackProvider := a.playback
	boardProvider := a.board
	now := a.now()
	a.mu.RUnlock()
	conditions := currentInstallConditions(
		now,
		immediate,
		interruptPlayback,
		playbackProvider,
		boardProvider,
	)
	state, err := a.Status()
	if err != nil {
		return state, err
	}
	if !updates.EvaluateInstall(state, conditions).Allowed {
		return a.Controller.Install(ctx, conditions)
	}
	if conditions.PlaybackActive && immediate && interruptPlayback {
		playbackProvider.Stop()
	}
	return a.Controller.Install(ctx, conditions)
}

// Postpone also withdraws an interactive installation request. A download
// may finish for later scheduled use, but the cancelled request cannot stage it.
func (a *applianceUpdates) Postpone(until time.Time) (updates.State, error) {
	if !a.installGate.TryLock() {
		return updates.State{}, errors.New("an update operation is active; try again later")
	}
	defer a.installGate.Unlock()
	state, err := a.Status()
	if err != nil {
		return state, err
	}
	if a.resetPending {
		return state, errors.New("reset pending")
	}
	if state.Installation != nil {
		switch state.Installation.Status {
		case updates.InstallStatusInstalling, updates.InstallStatusRebootPending, updates.InstallStatusProbation:
			return state, errors.New("the update is already being installed")
		}
	}
	state, err = a.Controller.Postpone(until)
	if err != nil {
		return a.withImmediateRequest(state, err)
	}
	a.setImmediateRequest(nil)
	return state, nil
}

func (a *applianceUpdates) StartInstall(immediate bool, interruptPlayback bool) (updates.State, error) {
	if !a.installGate.TryLock() {
		return updates.State{}, errors.New("an update operation is active; try again later")
	}
	defer a.installGate.Unlock()
	if a.resetPending {
		return updates.State{}, errors.New("reset pending")
	}
	state, err := a.Status()
	if err != nil {
		return state, err
	}
	if a.immediatePending() {
		return state, errors.New("an Install Now request is already preparing")
	}

	a.mu.RLock()
	now := a.now()
	a.mu.RUnlock()
	conditions := updates.InstallConditions{
		Now:             now,
		Immediate:       immediate,
		RequireApproval: immediate,
	}
	if decision := updates.EvaluateInstallRequest(state, conditions); !decision.Allowed {
		return state, fmt.Errorf("updates: installation blocked: %s", decision.Reason)
	}
	version := state.AvailableRelease.Version
	if !immediate || (state.Download != nil && state.Download.Version == version &&
		state.Download.Status == updates.DownloadStatusVerified) {
		return a.startVerifiedInstall(version, immediate, interruptPlayback)
	}

	request := &updates.ImmediateInstallState{Version: version, Status: updates.ImmediateInstallPreparing}
	a.setImmediateRequest(request)
	go a.runImmediateInstall(request, interruptPlayback)
	return a.withImmediateRequest(state, nil)
}

// startVerifiedInstall runs under installGate. Recompute live safety conditions
// immediately before reserving the installation and stop audio only after that
// reservation succeeds (never merely for downloading or verifying an update).
func (a *applianceUpdates) startVerifiedInstall(version string, immediate bool, interruptPlayback bool) (updates.State, error) {
	a.mu.RLock()
	playbackProvider := a.playback
	boardProvider := a.board
	now := a.now()
	a.mu.RUnlock()
	conditions := currentInstallConditions(now, immediate, interruptPlayback, playbackProvider, boardProvider)
	conditions.ExpectedVersion = version
	conditions.RequireApproval = immediate

	state, err := a.Controller.StartInstallWithBeforeStage(conditions, func() {
		if conditions.PlaybackActive && immediate && interruptPlayback {
			playbackProvider.Stop()
		}
	})
	if err == nil {
		a.setImmediateRequest(nil)
	}
	return state, err
}

func (a *applianceUpdates) runImmediateInstall(request *updates.ImmediateInstallState, interruptPlayback bool) {
	// The user may close the Web UI during a large download. The install
	// request is scoped to this process and not to the HTTP connection.
	ctx := context.Background()
	_, prepareErr := a.Controller.PrepareForVersion(ctx, request.Version)

	a.installGate.Lock()
	defer a.installGate.Unlock()

	a.mu.RLock()
	current := a.immediateRequest
	a.mu.RUnlock()
	if current != request {
		// Postponed or replaced while the artifact was being prepared.
		return
	}
	if prepareErr != nil {
		a.setImmediateRequest(&updates.ImmediateInstallState{
			Version: request.Version, Status: updates.ImmediateInstallFailed, LastError: prepareErr.Error(),
		})
		return
	}
	if a.resetPending {
		a.setImmediateRequest(nil)
		return
	}
	if _, err := a.startVerifiedInstall(request.Version, true, interruptPlayback); err != nil {
		a.setImmediateRequest(&updates.ImmediateInstallState{
			Version: request.Version, Status: updates.ImmediateInstallBlocked, LastError: err.Error(),
		})
	}
}

// RestartStandalone is the explicit UI action for a completed OS update
// requiring a restart. It does not stage another package or alter A/B state.
func (a *applianceUpdates) RestartStandalone(interruptPlayback bool) (updates.State, error) {
	if !a.installGate.TryLock() {
		return updates.State{}, errors.New("an update operation is active; try again later")
	}
	defer a.installGate.Unlock()
	if a.resetPending || a.immediatePending() {
		return updates.State{}, errors.New("another maintenance operation is active")
	}

	a.mu.RLock()
	playbackProvider := a.playback
	boardProvider := a.board
	now := a.now()
	a.mu.RUnlock()
	conditions := currentInstallConditions(now, true, interruptPlayback, playbackProvider, boardProvider)
	return a.Controller.RequestStandaloneReboot(conditions, func() {
		if conditions.PlaybackActive && interruptPlayback {
			playbackProvider.Stop()
		}
	})
}

func (a *applianceUpdates) InstallAutomatic(
	ctx context.Context,
	now time.Time,
) (updates.State, bool, error) {
	a.installGate.Lock()
	defer a.installGate.Unlock()
	if a.resetPending {
		return updates.State{}, false, errors.New("reset pending")
	}
	if a.immediatePending() {
		return updates.State{}, false, nil
	}

	state, err := a.Status()
	if err != nil {
		return state, false, err
	}

	a.mu.RLock()
	playbackProvider := a.playback
	boardProvider := a.board
	a.mu.RUnlock()
	conditions := currentInstallConditions(
		now,
		false,
		false,
		playbackProvider,
		boardProvider,
	)
	if updates.EvaluateStandaloneReboot(state, conditions).Allowed {
		state, err := a.Controller.RequestStandaloneReboot(conditions, nil)
		return state, true, err
	}

	if !updates.AutomaticInstallDue(state, now) || !updates.EvaluateInstall(state, conditions).Allowed {
		return state, false, nil
	}

	// A fresh scheduled attempt supersedes any previous interactive error.
	a.setImmediateRequest(nil)
	state, err = a.Controller.Install(ctx, conditions)
	return state, true, err
}
