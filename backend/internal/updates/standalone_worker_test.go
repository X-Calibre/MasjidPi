package updates

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func testStandaloneJob(t *testing.T) StandaloneJob {
	t.Helper()
	release, found := standaloneRelease(standaloneTestCandidate("v1.7.3", "arm64", "archive", "manifest"), "arm64")
	if !found {
		t.Fatal("test candidate not accepted")
	}
	return StandaloneJob{
		ID:             "0123456789abcdef0123456789abcdef",
		Release:        release,
		StartedAt:      time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
		CurrentVersion: "v1.7.2",
	}
}

func TestStandaloneWorkerLaunchesIndependentSystemdUnit(t *testing.T) {
	job := testStandaloneJob(t)
	var args []string
	worker := StandaloneWorker{
		Directory: t.TempDir(),
		command: func(_ context.Context, binary string, arguments ...string) ([]byte, error) {
			if binary == "/usr/bin/systemctl" {
				return []byte("LoadState=not-found\nActiveState=inactive\n"), nil
			}
			if binary != "/usr/bin/systemd-run" {
				t.Fatalf("unexpected command %s", binary)
			}
			args = arguments
			return nil, nil
		},
	}
	if err := os.Chmod(worker.Directory, 0700); err != nil {
		t.Fatal(err)
	}
	if err := worker.Start(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"--unit=" + standaloneWorkerUnit, "--collect", "--property=Type=exec",
		"--property=WorkingDirectory=/", "--property=UMask=0022", "--",
		standaloneWorkerBinary, "--standalone-update-worker", job.identifier(),
	}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("systemd-run args = %v, want %v", args, want)
	}
	var stored StandaloneJob
	if err := readStandaloneJSON(worker.jobPath(job.identifier()), &stored); err != nil ||
		!sameArtifact(job.Release, stored.Release) || stored.identifier() != job.identifier() {
		t.Fatalf("persisted job = %+v, err=%v", stored, err)
	}
	progress, err := worker.Progress(job)
	if err != nil || progress.Phase != StandalonePhaseQueued {
		t.Fatalf("progress=%+v, err=%v", progress, err)
	}
	info, err := os.Stat(worker.jobPath(job.identifier()))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("job permissions=%v err=%v", info, err)
	}
	worker.command = func(_ context.Context, binary string, _ ...string) ([]byte, error) {
		if binary == "/usr/bin/systemctl" {
			return []byte("LoadState=loaded\nActiveState=active\n"), nil
		}
		t.Fatal("duplicate launch")
		return nil, nil
	}
	if err := worker.Start(t.Context(), job); err == nil {
		t.Fatal("duplicate worker start accepted")
	}
}

func TestStandaloneWorkerStageOrderAndFailure(t *testing.T) {
	cases := []struct {
		name      string
		failStage string
		reboot    bool
		want      []string
		osUpdated bool
	}{
		{"success", "", false, []string{"extract", "preflight", "os", "application"}, true},
		{"kernel changed", "", true, []string{"extract", "preflight", "os", "application"}, true},
		{"verification failure", "extract", false, []string{"extract"}, false},
		{"preflight failure", "preflight", false, []string{"extract", "preflight"}, false},
		{"OS failure", "os", true, []string{"extract", "preflight", "os"}, false},
		{"application failure", "application", true, []string{"extract", "preflight", "os", "application"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var progress []StandaloneProgress
			var stages []string
			snapshot := "kernel-old"
			stage := func(name string) error {
				stages = append(stages, name)
				if name == "os" && tc.reboot {
					snapshot = "kernel-new"
				}
				if name == tc.failStage {
					return errors.New("stage error")
				}
				return nil
			}
			err := executeStandaloneJob(testStandaloneJob(t), "boot-id", standaloneExecution{
				write: func(p StandaloneProgress) error {
					progress = append(progress, p)
					return nil
				},
				extract: func() (string, error) { return "/test/package", stage("extract") },
				runStage: func(root, name string) error {
					if root != "/test/package" {
						t.Fatal("lost extracted root")
					}
					return stage(name)
				},
				kernelPackages: func() (string, error) { return snapshot, nil },
				rebootMarker:   func() bool { return false },
			})
			if (err != nil) != (tc.failStage != "") || !reflect.DeepEqual(stages, tc.want) {
				t.Fatalf("stages=%v err=%v", stages, err)
			}
			last := progress[len(progress)-1]
			phase := StandalonePhaseSucceeded
			if tc.failStage != "" {
				phase = StandalonePhaseFailed
			}
			if last.Phase != phase || last.OSUpdated != tc.osUpdated || last.RebootRequired != tc.reboot ||
				progress[0].Phase != StandalonePhaseVerifying {
				t.Fatalf("unexpected progress: %+v", progress)
			}
		})
	}
}

type fakeStandaloneInstallWorker struct {
	job       StandaloneJob
	progress  StandaloneProgress
	active    bool
	bootID    string
	healthErr error
}

func (w *fakeStandaloneInstallWorker) Start(_ context.Context, job StandaloneJob) error {
	w.job = job
	w.active = true
	w.progress = StandaloneProgress{
		AttemptID: job.ID,
		Version:   job.Release.Version,
		StartedAt: job.StartedAt,
		UpdatedAt: job.StartedAt,
		Phase:     StandalonePhaseOS,
		OSEntered: true,
		BootID:    w.bootID,
	}
	return nil
}

func (w *fakeStandaloneInstallWorker) Active(context.Context) (bool, error) {
	return w.active, nil
}

func (w *fakeStandaloneInstallWorker) Progress(_ StandaloneJob) (StandaloneProgress, error) {
	return w.progress, nil
}

func (w *fakeStandaloneInstallWorker) CurrentBootID() (string, error) {
	return w.bootID, nil
}

func (w *fakeStandaloneInstallWorker) PostBootHealth(context.Context, string) error {
	return w.healthErr
}

func TestStandaloneControllerReconcilesAfterBackendRestart(t *testing.T) {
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
	if _, err := controller.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Install(t.Context(), InstallConditions{Immediate: true}); err == nil {
		t.Fatal("unapproved standalone installation started")
	}
	if _, err := controller.Approve(); err != nil {
		t.Fatal(err)
	}
	state, err := controller.Install(t.Context(), InstallConditions{Immediate: true})
	if err != nil || state.Installation.Status != InstallStatusInstalling || state.Installation.Standalone.Phase != StandalonePhaseOS {
		t.Fatalf("worker not running: %+v, %v", state, err)
	}

	// New backend reads the reservation and independent record, not the old
	// process's in-memory job. The worker is still doing its job.
	restarted := NewController(store, nil, job.Release.Version)
	restarted.SetPlatform(platform)
	restarted.SetStandaloneWorker(worker)
	state, err = restarted.Status()
	if err != nil || state.Installation.Status != InstallStatusInstalling {
		t.Fatalf("restart lost running worker: %+v, %v", state, err)
	}
	if _, err := restarted.Install(t.Context(), InstallConditions{Immediate: true}); err == nil {
		t.Fatal("duplicate standalone installation accepted")
	}

	worker.active = false
	worker.progress.Phase = StandalonePhaseSucceeded
	worker.progress.OSUpdated = true
	worker.progress.RebootRequired = true
	state, err = restarted.Status()
	if err != nil || state.Installation.Status != InstallStatusRebootPending {
		t.Fatalf("kernel update must require reboot: %+v, %v", state, err)
	}

	worker.bootID = "new-boot"
	worker.healthErr = errors.New("Board not ready yet")
	state, err = restarted.Status()
	if err != nil || state.Installation.Status != InstallStatusProbation {
		t.Fatalf("post-boot component health not checked: %+v, %v", state, err)
	}
	worker.healthErr = nil
	state, err = restarted.Status()
	if err != nil || state.Installation.Status != InstallStatusInstalled ||
		state.Installation.Standalone.RebootRequired || !state.Installation.Attempts[0].Succeeded {
		t.Fatalf("reboot confirmation failed: %+v, %v", state, err)
	}
}

func TestStandaloneControllerMarksInterruptedWorkerFailed(t *testing.T) {
	job := testStandaloneJob(t)
	controller, _ := newTestController(t, job.CurrentVersion, &sequenceReleaseSource{
		results: []sourceResult{{release: job.Release, found: true}},
	}, job.StartedAt)
	worker := &fakeStandaloneInstallWorker{bootID: "first"}
	controller.SetStandaloneWorker(worker)
	controller.SetBundlePreparer(&fakeBundlePreparer{artifact: PreparedArtifact{BundleBytes: 1, ChecksumBytes: 1}})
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
	state, err := controller.Status()
	if err != nil || state.Installation.Status != InstallStatusFailed ||
		!strings.Contains(state.Installation.LastError, "stopped without") || state.Installation.Attempts[0].Succeeded {
		t.Fatalf("interruption not recorded: %+v, %v", state, err)
	}
}
