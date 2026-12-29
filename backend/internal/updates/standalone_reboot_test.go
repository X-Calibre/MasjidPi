package updates

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestStandaloneRestartSafetyAndRetry(t *testing.T) {
	job := testStandaloneJob(t)
	now := job.StartedAt
	controller, store := newTestController(t, job.CurrentVersion, &sequenceReleaseSource{
		results: []sourceResult{{release: job.Release, found: true}},
	}, now)
	platform := UpdatePlatform{Kind: PlatformStandalone, Architecture: "arm64", Supported: true}
	controller.SetPlatform(platform)
	worker := &fakeStandaloneInstallWorker{bootID: "first-boot"}
	controller.SetStandaloneWorker(worker)
	controller.SetBundlePreparer(&fakeBundlePreparer{artifact: PreparedArtifact{BundleBytes: 7, ChecksumBytes: 8}})
	if _, err := controller.Check(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Approve(); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Install(t.Context(), InstallConditions{Immediate: true}); err != nil {
		t.Fatal(err)
	}

	worker.active = false
	worker.progress.Phase = StandalonePhaseSucceeded
	worker.progress.OSUpdated = true
	worker.progress.RebootRequired = true
	restarted := NewController(store, nil, job.Release.Version)
	restarted.now = func() time.Time { return now }
	restarted.SetPlatform(platform)
	restarted.SetStandaloneWorker(worker)
	calls := 0
	stops := 0
	rebootErr := errors.New("systemd restart failed")
	restarted.SetStandaloneRebooter(rebooterFunc(func(context.Context) error {
		calls++
		return rebootErr
	}))
	stop := func() { stops++ }
	for _, conditions := range []InstallConditions{
		{Now: now, Immediate: true, PlaybackActive: true},
		{Now: now, Immediate: true, AdhanTimes: []time.Time{now.Add(5 * time.Minute)}},
		{Now: now},
	} {
		if _, err := restarted.RequestStandaloneReboot(conditions, stop); err == nil {
			t.Fatalf("unsafe restart allowed: %+v", conditions)
		}
	}
	if calls != 0 || stops != 0 {
		t.Fatal("blocked restart affected playback or system")
	}

	conditions := InstallConditions{Now: now, Immediate: true, PlaybackActive: true, InterruptPlayback: true}
	state, err := restarted.RequestStandaloneReboot(conditions, stop)
	if err == nil || state.Installation.RebootError == "" || state.Installation.RebootRequestedAt != nil {
		t.Fatalf("failed request not retryable: %+v, %v", state, err)
	}
	rebootErr = nil
	state, err = restarted.RequestStandaloneReboot(conditions, stop)
	if err != nil || state.Installation.RebootRequestedAt == nil || state.Installation.RebootError != "" {
		t.Fatalf("restart not recorded: %+v, %v", state, err)
	}
	if _, err := restarted.RequestStandaloneReboot(conditions, stop); err == nil || calls != 2 || stops != 2 {
		t.Fatal("duplicate restart permitted")
	}
	worker.bootID = "next-boot"
	state, err = restarted.Status()
	if err != nil || state.Installation.Status != InstallStatusInstalled || state.Installation.RebootRequestedAt != nil {
		t.Fatalf("new boot not confirmed: %+v, %v", state, err)
	}
}
