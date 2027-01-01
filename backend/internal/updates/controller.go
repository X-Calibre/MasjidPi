package updates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

const ApprovalPeriod = 30 * 24 * time.Hour

type ReleaseSource interface {
	Latest(context.Context) (Release, bool, error)
}

type StateStore interface {
	Load() (State, error)
	Save(State) error
}

type BundlePreparer interface {
	Prepare(context.Context, Release) (PreparedArtifact, error)
}

type PreparedArtifactCleaner interface {
	Cleanup(string) error
}

type UpdateInstaller interface {
	Install(context.Context, string) error
}

type DeviceRebooter interface {
	Reboot(context.Context) error
}

type Controller struct {
	mu              sync.Mutex
	store           StateStore
	source          ReleaseSource
	currentVersion  string
	now             func() time.Time
	preparer        BundlePreparer
	artifactCleaner PreparedArtifactCleaner
	preparing       *preparationJob
	installer       UpdateInstaller
	standalone      StandaloneInstallWorker
	rebooter        DeviceRebooter
	installing      bool
	platform        *UpdatePlatform
}

// SetPlatform must be called before starting the production update controller.
// The capability is derived from the local system, never from persisted state.
func (c *Controller) SetPlatform(platform UpdatePlatform) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.platform = &platform
}

// viewState is called with c.mu held. Retain incompatible persisted state for
// diagnostics and recovery, but do not present its stale release as installable.
func (c *Controller) viewState(state State) State {
	state.CurrentVersion = c.currentVersion
	state.Platform = c.platform
	state.ImmediateInstall = nil
	if c.platform != nil && (!c.platform.Supported || !c.releaseMatchesPlatform(state.AvailableRelease)) {
		clearAvailableRelease(&state)
		state.LastCheckError = ""
		if c.platform.Supported {
			state.LastCheckedAt = nil
		}
	}
	return cloneState(state)
}

func (c *Controller) platformError() error {
	if c.platform != nil && !c.platform.Supported {
		return fmt.Errorf("updates: %s", c.platform.Reason)
	}
	return nil
}

func (c *Controller) releaseMatchesPlatform(release *Release) bool {
	if release == nil || c.platform == nil {
		return true
	}
	if c.platform.Kind == PlatformStandalone {
		return release.Architecture == c.platform.Architecture
	}
	return release.Architecture == ""
}

func (c *Controller) SetStandaloneWorker(worker StandaloneInstallWorker) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.standalone = worker
}

func (c *Controller) SetStandaloneRebooter(rebooter DeviceRebooter) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rebooter = rebooter
}

func (c *Controller) SetInstaller(
	installer UpdateInstaller,
	rebooter DeviceRebooter,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.installer = installer
	c.rebooter = rebooter
}

func (c *Controller) SetBundlePreparer(preparer BundlePreparer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.preparer = preparer
	if cleaner, ok := preparer.(PreparedArtifactCleaner); ok {
		c.artifactCleaner = cleaner
	}
}

func NewController(
	store StateStore,
	source ReleaseSource,
	currentVersion string,
) *Controller {
	return &Controller{
		store:          store,
		source:         source,
		currentVersion: currentVersion,
		now:            time.Now,
	}
}

// Status returns the persisted state with the running version refreshed from
// the current binary. It performs no network request and no disk write.
func (c *Controller) Status() (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, err := c.store.Load()
	if err != nil {
		return State{}, err
	}
	state.CurrentVersion = c.currentVersion
	state, err = c.reconcileStandaloneLocked(state)
	return c.viewState(state), err
}

func (c *Controller) EvaluateInstall(
	conditions InstallConditions,
) (InstallEvaluation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, err := c.store.Load()
	if err != nil {
		return InstallEvaluation{}, err
	}
	state.CurrentVersion = c.currentVersion
	return EvaluateInstall(c.viewState(state), conditions), nil
}

// Check discovers the latest complete stable release and atomically records
// the result. The first detection time and approval deadline remain unchanged
// while the same release stays available.
func (c *Controller) Check(
	ctx context.Context,
) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, err := c.store.Load()
	if err != nil {
		return State{}, err
	}

	if c.platformError() != nil {
		return c.viewState(state), nil
	}

	if !c.releaseMatchesPlatform(state.AvailableRelease) {
		clearAvailableRelease(&state)
	} else {
		state, err = c.reconcileStandaloneLocked(state)
		if err != nil {
			return c.viewState(state), err
		}
	}

	// Never allow discovery to discard an install that was reserved while a
	// status/check request was in flight.
	if state.Installation != nil {
		switch state.Installation.Status {
		case InstallStatusInstalling, InstallStatusRebootPending, InstallStatusProbation:
			return c.viewState(state), nil
		}
	}

	now := c.now().UTC()
	state.CurrentVersion = c.currentVersion
	state.LastCheckedAt = timePointer(now)

	release, found, checkErr := c.source.Latest(ctx)
	if checkErr != nil {
		return c.recordCheckError(
			state,
			fmt.Errorf(
				"updates: discover latest release: %w",
				checkErr,
			),
		)
	}

	if !found {
		if !standaloneFailureAtRunningVersion(state, c.currentVersion) {
			clearAvailableRelease(&state)
		}
		state.LastCheckError = ""
		return c.saveState(state)
	}

	if !c.releaseMatchesPlatform(&release) {
		return c.recordCheckError(state, fmt.Errorf("updates: release source returned an incompatible update"))
	}

	candidateVersion, err := ParseStableVersion(
		release.Version,
	)
	if err != nil {
		return c.recordCheckError(state, err)
	}

	newer, err := IsNewerThanInstalled(
		candidateVersion,
		c.currentVersion,
	)
	if err != nil {
		return c.recordCheckError(state, err)
	}

	if !newer {
		if !standaloneFailureAtRunningVersion(state, c.currentVersion) {
			clearAvailableRelease(&state)
		}
		state.LastCheckError = ""
		return c.saveState(state)
	}

	if state.AvailableRelease == nil ||
		!sameArtifact(*state.AvailableRelease, release) {
		detected := now
		deadline := now.Add(ApprovalPeriod)
		state.FirstDetectedAt = &detected
		state.ApprovalDeadline = &deadline
		state.ApprovedAt = nil
		state.PostponedUntil = nil
		state.Download = nil
		state.Installation = nil
	}

	releaseCopy := release
	state.AvailableRelease = &releaseCopy
	state.LastCheckError = ""

	return c.saveState(state)
}

type preparationJob struct {
	release Release
	done    chan struct{}
	err     error
}

// Prepare downloads and verifies the currently available release. It never
// installs the bundle or changes boot state. Concurrent callers join the
// existing preparation instead of starting another download.
func (c *Controller) Prepare(ctx context.Context) (State, error) {
	return c.PrepareForVersion(ctx, "")
}

// PrepareForVersion pins an interactive request to the release the user
// approved. A changed release cannot be prepared on behalf of that request.
func (c *Controller) PrepareForVersion(ctx context.Context, expectedVersion string) (result State, resultErr error) {
	c.mu.Lock()

	state, err := c.store.Load()
	if err != nil {
		c.mu.Unlock()
		return State{}, err
	}
	state.CurrentVersion = c.currentVersion
	if err := c.platformError(); err != nil {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, err
	}
	if state.AvailableRelease == nil || !c.releaseMatchesPlatform(state.AvailableRelease) {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, fmt.Errorf("updates: no release is available to prepare")
	}
	if expectedVersion != "" && state.AvailableRelease.Version != expectedVersion {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, fmt.Errorf("updates: available release changed before download")
	}
	if state.Download != nil && state.Download.Status == DownloadStatusVerified &&
		state.Download.Version == state.AvailableRelease.Version {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, nil
	}
	if job := c.preparing; job != nil {
		view := c.viewState(state)
		release := *state.AvailableRelease
		c.mu.Unlock()
		if !sameArtifact(job.release, release) {
			return view, fmt.Errorf("updates: another release is being downloaded; try again later")
		}
		select {
		case <-ctx.Done():
			return view, ctx.Err()
		case <-job.done:
			latest, err := c.Status()
			return latest, errors.Join(job.err, err)
		}
	}
	if c.preparer == nil {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, fmt.Errorf("updates: bundle preparer is unavailable")
	}

	now := c.now().UTC()
	state.Download = &DownloadState{
		Version:   state.AvailableRelease.Version,
		Status:    DownloadStatusDownloading,
		StartedAt: &now,
	}
	if _, err := c.saveState(state); err != nil {
		view := c.viewState(state)
		c.mu.Unlock()
		return view, err
	}
	release := *state.AvailableRelease
	preparer := c.preparer
	job := &preparationJob{release: release, done: make(chan struct{})}
	c.preparing = job
	c.mu.Unlock()

	artifact, prepareErr := preparer.Prepare(ctx, release)

	c.mu.Lock()
	defer func() {
		job.err = resultErr
		c.preparing = nil
		close(job.done)
		c.mu.Unlock()
	}()
	state, loadErr := c.store.Load()
	if loadErr != nil {
		return State{}, loadErr
	}
	state.CurrentVersion = c.currentVersion
	if state.AvailableRelease == nil ||
		!sameArtifact(*state.AvailableRelease, release) {
		_ = os.Remove(artifact.BundlePath)
		_ = os.Remove(artifact.SignaturePath)
		_ = os.Remove(artifact.ChecksumPath)
		return c.viewState(state), fmt.Errorf("updates: available release changed during download")
	}
	if prepareErr != nil {
		if state.Download == nil {
			state.Download = &DownloadState{Version: release.Version}
		}
		state.Download.Status = DownloadStatusFailed
		state.Download.LastError = prepareErr.Error()
		saved, saveErr := c.saveState(state)
		if saveErr != nil {
			return saved, errors.Join(prepareErr, saveErr)
		}
		return saved, prepareErr
	}

	verified := c.now().UTC()
	state.Download.Status = DownloadStatusVerified
	state.Download.BundleBytes = artifact.BundleBytes
	state.Download.SignatureBytes = artifact.SignatureBytes
	state.Download.ChecksumBytes = artifact.ChecksumBytes
	state.Download.VerifiedAt = &verified
	state.Download.LastError = ""
	return c.saveState(state)
}

// Approve records consent to install the currently available release.
func (c *Controller) Approve() (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, err := c.store.Load()
	if err != nil {
		return State{}, err
	}
	state.CurrentVersion = c.currentVersion
	if err := c.platformError(); err != nil {
		return c.viewState(state), err
	}
	if state.AvailableRelease == nil || !c.releaseMatchesPlatform(state.AvailableRelease) {
		return c.viewState(state), fmt.Errorf("updates: no compatible release is available for approval")
	}

	now := c.now().UTC()
	state.ApprovedAt = &now
	state.PostponedUntil = nil
	return c.saveState(state)
}

// Postpone defers approval until a time no later than the original deadline.
func (c *Controller) Postpone(until time.Time) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	state, err := c.store.Load()
	if err != nil {
		return State{}, err
	}
	state.CurrentVersion = c.currentVersion
	if err := c.platformError(); err != nil {
		return c.viewState(state), err
	}
	if state.AvailableRelease == nil || state.ApprovalDeadline == nil || !c.releaseMatchesPlatform(state.AvailableRelease) {
		return c.viewState(state), fmt.Errorf("updates: no release is available to postpone")
	}

	now := c.now().UTC()
	until = until.UTC()
	if !until.After(now) {
		return c.viewState(state), fmt.Errorf("updates: postponement must be in the future")
	}
	if until.After(*state.ApprovalDeadline) {
		return c.viewState(state), fmt.Errorf("updates: postponement exceeds approval deadline")
	}

	state.ApprovedAt = nil
	state.PostponedUntil = &until
	return c.saveState(state)
}

func (c *Controller) recordCheckError(
	state State,
	checkErr error,
) (State, error) {
	state.LastCheckError = checkErr.Error()

	saved, saveErr := c.saveState(state)
	if saveErr != nil {
		return saved, errors.Join(checkErr, saveErr)
	}
	return saved, checkErr
}

func (c *Controller) saveState(
	state State,
) (State, error) {
	// Platform capability is runtime-only; never persist it.
	state.Platform = nil
	state.ImmediateInstall = nil
	if err := c.store.Save(state); err != nil {
		return c.viewState(state), err
	}
	return c.viewState(state), nil
}

func clearAvailableRelease(state *State) {
	state.AvailableRelease = nil
	state.FirstDetectedAt = nil
	state.ApprovalDeadline = nil
	state.ApprovedAt = nil
	state.PostponedUntil = nil
	state.Download = nil
	state.Installation = nil
}

func timePointer(value time.Time) *time.Time {
	return &value
}
