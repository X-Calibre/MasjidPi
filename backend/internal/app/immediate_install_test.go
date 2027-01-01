package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/playback"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
)

type immediateTestPreparer struct {
	started chan struct{}
	finish  chan struct{}
	once    sync.Once
	calls   atomic.Int32
	err     error
}

func (p *immediateTestPreparer) Prepare(context.Context, updates.Release) (updates.PreparedArtifact, error) {
	p.calls.Add(1)
	p.once.Do(func() { close(p.started) })
	<-p.finish
	return updates.PreparedArtifact{BundleBytes: 100, SignatureBytes: 10}, p.err
}

type immediateTestPlayback struct {
	stops atomic.Int32
}

func (p *immediateTestPlayback) Status() playback.Status {
	return playback.Status{Listening: true}
}

func (p *immediateTestPlayback) Stop() {
	p.stops.Add(1)
}

type immediateTestInstaller struct {
	calls atomic.Int32
}

func (i *immediateTestInstaller) Install(context.Context, string) error {
	i.calls.Add(1)
	return nil
}

type immediateTestRebooter struct {
	called chan struct{}
	calls  atomic.Int32
}

func (r *immediateTestRebooter) Reboot(context.Context) error {
	if r.calls.Add(1) == 1 {
		close(r.called)
	}
	return nil
}

type immediateTestFixture struct {
	app       *applianceUpdates
	preparer  *immediateTestPreparer
	playback  *immediateTestPlayback
	installer *immediateTestInstaller
	rebooter  *immediateTestRebooter
	now       time.Time
	finish    func()
}

func newImmediateFixture(t *testing.T, approved bool, verified bool, prepareErr error) immediateTestFixture {
	t.Helper()
	now := time.Now()
	controllerStore := updates.NewStore(filepath.Join(t.TempDir(), "update_state.json"))
	state := updates.DefaultState("v1.7.2-image")
	state.AvailableRelease = &updates.Release{
		Version:      "v1.7.3",
		PublishedAt:  now.Add(-time.Hour),
		PageURL:      "https://example.test/releases/v1.7.3",
		BundleURL:    "https://example.test/update.tar.zst",
		SignatureURL: "https://example.test/update.tar.zst.minisig",
	}
	detected := now.Add(-time.Hour)
	deadline := now.Add(30 * 24 * time.Hour)
	state.FirstDetectedAt = &detected
	state.ApprovalDeadline = &deadline
	if approved {
		state.ApprovedAt = &detected
	}
	if verified {
		state.Download = &updates.DownloadState{
			Version:    state.AvailableRelease.Version,
			Status:     updates.DownloadStatusVerified,
			VerifiedAt: &detected,
		}
	}
	if err := controllerStore.Save(state); err != nil {
		t.Fatal(err)
	}

	controller := updates.NewController(controllerStore, nil, state.CurrentVersion)
	controller.SetPlatform(updates.UpdatePlatform{Kind: updates.PlatformApplianceAB, Architecture: "arm64", Supported: true})
	preparer := &immediateTestPreparer{
		started: make(chan struct{}),
		finish:  make(chan struct{}),
		err:     prepareErr,
	}
	var once sync.Once
	finish := func() { once.Do(func() { close(preparer.finish) }) }
	t.Cleanup(finish)
	installer := &immediateTestInstaller{}
	rebooter := &immediateTestRebooter{called: make(chan struct{})}
	player := &immediateTestPlayback{}
	controller.SetBundlePreparer(preparer)
	controller.SetInstaller(installer, rebooter)
	app := newApplianceUpdates(controller)
	app.now = func() time.Time { return now }
	app.SetSafetyProviders(player, nil)
	return immediateTestFixture{app, preparer, player, installer, rebooter, now, finish}
}

func waitImmediateSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for update operation")
	}
}

func waitImmediateState(t *testing.T, app *applianceUpdates, predicate func(updates.State) bool) updates.State {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		state, err := app.Status()
		if err != nil {
			t.Fatal(err)
		}
		if predicate(state) {
			return state
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for update state: %+v", state)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (f immediateTestFixture) assertNoStage(t *testing.T) {
	t.Helper()
	if f.playback.stops.Load() != 0 || f.installer.calls.Load() != 0 || f.rebooter.calls.Load() != 0 {
		t.Fatalf("unexpected playback stop, staging or reboot: %d/%d/%d",
			f.playback.stops.Load(), f.installer.calls.Load(), f.rebooter.calls.Load())
	}
}

func TestInstallNowPreparesApprovedReleaseBeforeStaging(t *testing.T) {
	f := newImmediateFixture(t, true, false, nil)
	state, err := f.app.StartInstall(true, true)
	if err != nil || state.ImmediateInstall == nil || state.ImmediateInstall.Status != updates.ImmediateInstallPreparing {
		t.Fatalf("initial request = %+v, err = %v", state.ImmediateInstall, err)
	}
	waitImmediateSignal(t, f.preparer.started)
	f.assertNoStage(t)
	if _, err := f.app.StartInstall(true, true); err == nil {
		t.Fatal("duplicate Install Now request was accepted")
	}
	if _, attempted, err := f.app.InstallAutomatic(t.Context(), f.now); err != nil || attempted {
		t.Fatalf("automatic install during interactive preparation: attempted=%t err=%v", attempted, err)
	}
	if err := f.app.resetAllowed(t.Context(), false); err == nil {
		t.Fatal("settings reset was allowed during immediate preparation")
	}
	state, err = f.app.Check(t.Context())
	if err != nil || state.ImmediateInstall == nil || state.Download == nil ||
		state.Download.Status != updates.DownloadStatusDownloading {
		t.Fatalf("check during preparation = %+v, err = %v", state, err)
	}
	f.finish()
	waitImmediateSignal(t, f.rebooter.called)
	state = waitImmediateState(t, f.app, func(state updates.State) bool {
		return state.ImmediateInstall == nil && state.Installation != nil &&
			state.Installation.Status == updates.InstallStatusRebootPending
	})
	if state.Download.Status != updates.DownloadStatusVerified || f.preparer.calls.Load() != 1 ||
		f.installer.calls.Load() != 1 || f.rebooter.calls.Load() != 1 || f.playback.stops.Load() != 1 {
		t.Fatalf("unexpected final state: %+v", state)
	}
}

func TestInstallNowJoinsBackgroundDownload(t *testing.T) {
	f := newImmediateFixture(t, true, false, nil)
	background := make(chan error, 1)
	go func() {
		_, err := f.app.Prepare(t.Context())
		background <- err
	}()
	waitImmediateSignal(t, f.preparer.started)
	if _, err := f.app.StartInstall(true, true); err != nil {
		t.Fatal(err)
	}
	f.assertNoStage(t)
	f.finish()
	select {
	case err := <-background:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("background preparation did not complete")
	}
	waitImmediateSignal(t, f.rebooter.called)
	if f.preparer.calls.Load() != 1 || f.installer.calls.Load() != 1 {
		t.Fatal("preparation or installation ran more than once")
	}
}

func TestInstallNowDoesNotStageAfterFailedVerification(t *testing.T) {
	f := newImmediateFixture(t, true, false, errors.New("signature verification failed"))
	if _, err := f.app.StartInstall(true, true); err != nil {
		t.Fatal(err)
	}
	waitImmediateSignal(t, f.preparer.started)
	f.finish()
	state := waitImmediateState(t, f.app, func(state updates.State) bool {
		return state.ImmediateInstall != nil && state.ImmediateInstall.Status == updates.ImmediateInstallFailed
	})
	if state.Download.Status != updates.DownloadStatusFailed ||
		!strings.Contains(state.ImmediateInstall.LastError, "signature") {
		t.Fatalf("failure state = %+v", state)
	}
	f.assertNoStage(t)
}

func TestInstallNowRechecksAdhanAfterDownload(t *testing.T) {
	f := newImmediateFixture(t, true, false, nil)
	if _, err := f.app.StartInstall(true, true); err != nil {
		t.Fatal(err)
	}
	waitImmediateSignal(t, f.preparer.started)
	f.app.SetSafetyProviders(f.playback, boardAtAdhan(f.now))
	f.finish()
	state := waitImmediateState(t, f.app, func(state updates.State) bool {
		return state.ImmediateInstall != nil && state.ImmediateInstall.Status == updates.ImmediateInstallBlocked
	})
	if state.Download.Status != updates.DownloadStatusVerified ||
		!strings.Contains(state.ImmediateInstall.LastError, "Adhan") {
		t.Fatalf("blocked state = %+v", state)
	}
	f.assertNoStage(t)
	// The verified package stays ready for a later explicit retry.
	f.app.SetSafetyProviders(f.playback, nil)
	// Wait until the first worker has released its installation gate.
	f.app.installGate.Lock()
	f.app.installGate.Unlock()
	if _, err := f.app.StartInstall(true, true); err != nil {
		t.Fatal(err)
	}
	waitImmediateSignal(t, f.rebooter.called)
	if f.preparer.calls.Load() != 1 {
		t.Fatal("verified artifact was downloaded again")
	}
}

func TestInstallNowRechecksPlaybackConsentAfterDownload(t *testing.T) {
	f := newImmediateFixture(t, true, false, nil)
	if _, err := f.app.StartInstall(true, false); err != nil {
		t.Fatal(err)
	}
	waitImmediateSignal(t, f.preparer.started)
	f.finish()
	state := waitImmediateState(t, f.app, func(state updates.State) bool {
		return state.ImmediateInstall != nil && state.ImmediateInstall.Status == updates.ImmediateInstallBlocked
	})
	if !strings.Contains(state.ImmediateInstall.LastError, "audio playback") {
		t.Fatalf("blocked state = %+v", state)
	}
	f.assertNoStage(t)
}

func TestPostponementWithdrawsImmediateRequest(t *testing.T) {
	f := newImmediateFixture(t, true, false, nil)
	if _, err := f.app.StartInstall(true, true); err != nil {
		t.Fatal(err)
	}
	waitImmediateSignal(t, f.preparer.started)
	f.app.mu.RLock()
	request := f.app.immediateRequest
	f.app.mu.RUnlock()
	if _, err := f.app.Postpone(f.now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	f.finish()
	state := waitImmediateState(t, f.app, func(state updates.State) bool {
		return state.Download != nil && state.Download.Status == updates.DownloadStatusVerified
	})
	// Even a worker that completes after the cancellation cannot stage the
	// downloaded package on behalf of the withdrawn request.
	f.app.runImmediateInstall(request, true)
	if state.ImmediateInstall != nil || state.ApprovedAt != nil || state.PostponedUntil == nil {
		t.Fatalf("postponed state = %+v", state)
	}
	f.assertNoStage(t)
}

func TestInstallNowRequiresApprovalWithOrWithoutVerifiedBundle(t *testing.T) {
	for _, verified := range []bool{false, true} {
		f := newImmediateFixture(t, false, verified, nil)
		if _, err := f.app.StartInstall(true, true); err == nil || !strings.Contains(err.Error(), "approval") {
			t.Fatalf("unapproved request accepted: verified=%t, err=%v", verified, err)
		}
		if f.preparer.calls.Load() != 0 {
			t.Fatal("an unapproved request prepared a package")
		}
		f.assertNoStage(t)
	}
}

func TestInstallNowUsesAlreadyVerifiedPackage(t *testing.T) {
	f := newImmediateFixture(t, true, true, nil)
	if _, err := f.app.StartInstall(true, true); err != nil {
		t.Fatal(err)
	}
	waitImmediateSignal(t, f.rebooter.called)
	if f.preparer.calls.Load() != 0 || f.playback.stops.Load() != 1 || f.installer.calls.Load() != 1 {
		t.Fatal("verified package was not staged directly")
	}
}
