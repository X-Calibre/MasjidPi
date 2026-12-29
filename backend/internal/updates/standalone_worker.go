package updates

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/atomicfile"
)

const (
	StandaloneUpdateDirectory = "/var/lib/masjidframe/update-downloads"
	standaloneStatePath       = "/var/lib/masjidframe/update_state.json"
	standaloneWorkerUnit      = "masjidframe-standalone-update.service"
	standaloneWorkerBinary    = "/opt/masjidframe/bin/masjidframe"
	standaloneWorkerLock      = "/run/lock/masjidframe-update.lock"
	standaloneBootIDPath      = "/proc/sys/kernel/random/boot_id"

	StandalonePhaseQueued     = "queued"
	StandalonePhaseVerifying  = "verifying"
	StandalonePhaseOS         = "updating_os"
	StandalonePhaseApp        = "updating_application"
	StandalonePhaseSucceeded  = "succeeded"
	StandalonePhaseFailed     = "failed"
)

// StandaloneJob pins the exact approved artifact and attempt. The worker has
// no authority to discover or select a different release by itself.
type StandaloneJob struct {
	ID             string    `json:"id"`
	Release        Release   `json:"release"`
	StartedAt      time.Time `json:"started_at"`
	CurrentVersion string    `json:"current_version"`
}

// StandaloneProgress is stored separately from update_state.json. The worker
// can survive backend restarts without two processes writing the same state.
type StandaloneProgress struct {
	AttemptID      string    `json:"attempt_id"`
	Version        string    `json:"version"`
	StartedAt      time.Time `json:"started_at"`
	Phase          string    `json:"phase"`
	UpdatedAt      time.Time `json:"updated_at"`
	OSEntered      bool      `json:"os_entered,omitempty"`
	OSUpdated      bool      `json:"os_updated,omitempty"`
	RebootRequired bool      `json:"reboot_required,omitempty"`
	BootID         string    `json:"boot_id,omitempty"`
	Error          string    `json:"error,omitempty"`
}

func (p StandaloneProgress) terminal() bool {
	return p.Phase == StandalonePhaseSucceeded || p.Phase == StandalonePhaseFailed
}

func (p StandaloneProgress) matches(job StandaloneJob) bool {
	return p.AttemptID == job.ID && p.Version == job.Release.Version && p.StartedAt.Equal(job.StartedAt)
}

func (job StandaloneJob) identifier() string {
	return job.ID
}

func validStandaloneID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func newStandaloneJob(release Release, startedAt time.Time, currentVersion string) (StandaloneJob, error) {
	var randomID [16]byte
	if _, err := rand.Read(randomID[:]); err != nil {
		return StandaloneJob{}, err
	}
	job := StandaloneJob{ID: hex.EncodeToString(randomID[:]), Release: release, StartedAt: startedAt, CurrentVersion: currentVersion}
	return job, job.validate()
}

func (job StandaloneJob) validate() error {
	if err := validateStandaloneRelease(job.Release); err != nil {
		return err
	}
	if job.StartedAt.IsZero() || !validStandaloneID(job.ID) {
		return fmt.Errorf("updates: standalone installation attempt is invalid")
	}
	target, err := ParseStableVersion(job.Release.Version)
	if err != nil {
		return err
	}
	newer, err := IsNewerThanInstalled(target, job.CurrentVersion)
	if err != nil || !newer || strings.HasSuffix(job.CurrentVersion, "-image") {
		return fmt.Errorf("updates: standalone target is not newer than the running standalone version")
	}
	return nil
}

// StandaloneWorker launches an independent transient systemd service. Only
// unit startup is awaited, never the OS package transaction or runtime swap.
type StandaloneWorker struct {
	Directory string
	command   func(context.Context, string, ...string) ([]byte, error)
}

func (w StandaloneWorker) run(ctx context.Context, binary string, args ...string) ([]byte, error) {
	if w.command != nil {
		return w.command(ctx, binary, args...)
	}
	return exec.CommandContext(ctx, binary, args...).CombinedOutput()
}

func (w StandaloneWorker) jobPath(id string) string {
	return filepath.Join(w.Directory, "standalone-"+id+".job.json")
}

func (w StandaloneWorker) progressPath(id string) string {
	return filepath.Join(w.Directory, "standalone-"+id+".progress.json")
}

func (w StandaloneWorker) privateDirectory() error {
	if w.Directory == "" {
		return fmt.Errorf("updates: standalone worker directory is required")
	}
	info, err := os.Lstat(w.Directory)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 || !ok || stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("updates: standalone worker directory is not private and owned by the running user")
	}
	return nil
}

func (w StandaloneWorker) CurrentBootID() (string, error) {
	data, err := os.ReadFile(standaloneBootIDPath)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(data))
	if id == "" {
		return "", fmt.Errorf("updates: cannot identify current boot")
	}
	return id, nil
}

func (w StandaloneWorker) Start(ctx context.Context, job StandaloneJob) error {
	if err := job.validate(); err != nil {
		return err
	}
	if w.Directory == "" {
		return fmt.Errorf("updates: standalone worker directory is required")
	}
	if err := os.MkdirAll(w.Directory, 0700); err != nil {
		return err
	}
	if err := w.privateDirectory(); err != nil {
		return err
	}
	active, err := w.Active(ctx)
	if err != nil {
		return err
	}
	if active {
		return fmt.Errorf("updates: standalone worker is already active")
	}

	if _, err := os.Lstat(w.jobPath(job.identifier())); !os.IsNotExist(err) {
		return fmt.Errorf("updates: standalone attempt identifier already exists or cannot be checked")
	}
	if err := atomicfile.WriteJSON(w.jobPath(job.identifier()), job, 0600); err != nil {
		return err
	}
	progress := StandaloneProgress{
		AttemptID: job.ID,
		Version:   job.Release.Version,
		StartedAt: job.StartedAt,
		Phase:     StandalonePhaseQueued,
		UpdatedAt: time.Now().UTC(),
	}
	if err := atomicfile.WriteJSON(w.progressPath(job.identifier()), progress, 0600); err != nil {
		return err
	}

	output, err := w.run(ctx, "/usr/bin/systemd-run",
		"--unit="+standaloneWorkerUnit, "--collect", "--property=Type=exec",
		"--property=WorkingDirectory=/", "--property=UMask=0022",
		"--", standaloneWorkerBinary, "--standalone-update-worker", job.identifier(),
	)
	if err != nil {
		// A lost startup reply does not prove the unit failed to start. The
		// reconciler reads the independent result and unit state before retrying.
		return fmt.Errorf("updates: launch standalone worker: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// Active treats an unknown manager response as an error rather than proof
// that the worker has stopped.
func (w StandaloneWorker) Active(ctx context.Context) (bool, error) {
	output, err := w.run(ctx, "/usr/bin/systemctl", "show", "--property=LoadState", "--property=ActiveState", standaloneWorkerUnit)
	var loadState, activeState string
	for _, line := range strings.Split(string(output), "\n") {
		if value, ok := strings.CutPrefix(line, "LoadState="); ok {
			loadState = value
		}
		if value, ok := strings.CutPrefix(line, "ActiveState="); ok {
			activeState = value
		}
	}
	// Some systemd versions return a nonzero exit for a collected/not-found
	// unit even when the manager provided its explicit inactive state.
	if loadState == "not-found" && activeState == "inactive" {
		return false, nil
	}
	if err != nil || loadState != "loaded" {
		return false, fmt.Errorf("updates: query standalone worker: load state %q, error %v", loadState, err)
	}
	switch activeState {
	case "active", "activating", "reloading", "deactivating", "refreshing":
		return true, nil
	case "inactive", "failed":
		return false, nil
	default:
		return false, fmt.Errorf("updates: unknown standalone worker state")
	}
}

func (w StandaloneWorker) Progress(job StandaloneJob) (StandaloneProgress, error) {
	var progress StandaloneProgress
	if err := w.privateDirectory(); err != nil {
		return progress, err
	}
	if err := readStandaloneJSON(w.progressPath(job.identifier()), &progress); err != nil {
		return progress, err
	}
	if !progress.matches(job) {
		return StandaloneProgress{}, fmt.Errorf("updates: standalone progress does not match the installation attempt")
	}
	switch progress.Phase {
	case StandalonePhaseQueued, StandalonePhaseVerifying, StandalonePhaseOS, StandalonePhaseApp,
		StandalonePhaseSucceeded, StandalonePhaseFailed:
	default:
		return StandaloneProgress{}, fmt.Errorf("updates: invalid standalone worker phase")
	}
	if progress.UpdatedAt.IsZero() || (progress.Phase == StandalonePhaseSucceeded &&
		(!progress.OSEntered || !progress.OSUpdated || progress.BootID == "" || progress.Error != "")) {
		return StandaloneProgress{}, fmt.Errorf("updates: incomplete standalone result")
	}
	return progress, nil
}

func readStandaloneJSON(name string, destination any) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	const maxBytes = 64 << 10
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxBytes {
		return fmt.Errorf("updates: standalone worker record is too large")
	}
	return json.Unmarshal(data, destination)
}

func validateStandaloneWorkerJob(job StandaloneJob, state State, runningVersion, architecture string) error {
	if err := job.validate(); err != nil {
		return err
	}
	if job.CurrentVersion != runningVersion || job.Release.Architecture != architecture ||
		state.AvailableRelease == nil || !sameArtifact(job.Release, *state.AvailableRelease) ||
		state.Download == nil || state.Download.Version != job.Release.Version ||
		state.Download.Status != DownloadStatusVerified ||
		state.Installation == nil || state.Installation.Version != job.Release.Version ||
		state.Installation.Status != InstallStatusInstalling ||
		state.Installation.StandaloneID != job.ID || state.Installation.PreviousVersion != job.CurrentVersion ||
		state.Installation.StartedAt == nil || !state.Installation.StartedAt.Equal(job.StartedAt) {
		return fmt.Errorf("updates: standalone worker has no matching reserved and verified installation")
	}
	if (state.ApprovedAt == nil || job.StartedAt.Before(*state.ApprovedAt)) &&
		(state.ApprovalDeadline == nil || job.StartedAt.Before(*state.ApprovalDeadline)) {
		return fmt.Errorf("updates: standalone worker installation was not approved")
	}
	return nil
}

// RunStandaloneWorker is the privileged local CLI entry point. It is not an
// HTTP endpoint, and accepts only an identifier for a reserved update.
func RunStandaloneWorker(id, runningVersion string) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("updates: standalone worker requires root")
	}
	if !validStandaloneID(id) {
		return fmt.Errorf("updates: invalid standalone worker identifier")
	}
	platform := DetectUpdatePlatform(runningVersion)
	if platform.Kind != PlatformStandalone || runtime.GOOS != "linux" || !supportedStandaloneArchitecture(runtime.GOARCH) {
		return fmt.Errorf("updates: standalone worker cannot run on this installation")
	}
	// Same lock used by the reset and appliance update paths. Never delete
	// an existing lock (the inode must remain stable while it is locked).
	lock, err := os.OpenFile(standaloneWorkerLock, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("updates: another maintenance operation is active: %w", err)
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)

	worker := StandaloneWorker{Directory: StandaloneUpdateDirectory}
	if err := worker.privateDirectory(); err != nil {
		return err
	}
	var job StandaloneJob
	if err := readStandaloneJSON(worker.jobPath(id), &job); err != nil {
		return err
	}
	if job.identifier() != id {
		return fmt.Errorf("updates: standalone worker job identifier mismatch")
	}
	state, err := NewStore(standaloneStatePath).Load()
	if err != nil {
		return err
	}
	if err := validateStandaloneWorkerJob(job, state, runningVersion, runtime.GOARCH); err != nil {
		return err
	}
	if existing, err := worker.Progress(job); err != nil || existing.Phase != StandalonePhaseQueued {
		return fmt.Errorf("updates: standalone job was already started or is invalid")
	}
	bootID, err := worker.CurrentBootID()
	if err != nil {
		return err
	}
	downloader := StandaloneDownloader{Directory: worker.Directory, Architecture: job.Release.Architecture}
	archive, manifest, err := downloader.paths(job.Release.Version)
	if err != nil {
		return err
	}
	workspace, err := os.MkdirTemp(worker.Directory, ".standalone-work-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workspace)

	return executeStandaloneJob(job, bootID, standaloneExecution{
		write: func(progress StandaloneProgress) error {
			return atomicfile.WriteJSON(worker.progressPath(id), progress, 0600)
		},
		extract: func() (string, error) {
			return extractStandaloneArchive(job.Release, archive, manifest, workspace)
		},
		runStage: func(root, stage string) error {
			command := exec.Command("/bin/bash", filepath.Join(root, "scripts", "standalone-update.sh"), stage, job.Release.Version)
			command.Dir = root
			command.Stdout = os.Stdout
			command.Stderr = os.Stderr
			return command.Run()
		},
		kernelPackages: installedKernelPackages,
		rebootMarker: func() bool {
			_, err := os.Stat("/run/reboot-required")
			return err == nil
		},
	})
}

type standaloneExecution struct {
	write          func(StandaloneProgress) error
	extract        func() (string, error)
	runStage       func(string, string) error
	kernelPackages func() (string, error)
	rebootMarker   func() bool
}

func executeStandaloneJob(job StandaloneJob, bootID string, execution standaloneExecution) error {
	progress := StandaloneProgress{AttemptID: job.ID, Version: job.Release.Version, StartedAt: job.StartedAt, BootID: bootID}
	write := func(phase string) error {
		progress.Phase = phase
		progress.UpdatedAt = time.Now().UTC()
		return execution.write(progress)
	}
	fail := func(err error) error {
		progress.Error = err.Error()
		return errors.Join(err, write(StandalonePhaseFailed))
	}

	if err := write(StandalonePhaseVerifying); err != nil {
		return err
	}
	root, err := execution.extract()
	if err != nil {
		return fail(fmt.Errorf("updates: verify and extract standalone package: %w", err))
	}
	// Preflight is separate from package-manager and runtime mutations.
	if err := execution.runStage(root, "preflight"); err != nil {
		return fail(fmt.Errorf("updates: standalone preflight failed: %w (see journalctl -u %s)", err, standaloneWorkerUnit))
	}
	before, err := execution.kernelPackages()
	if err != nil {
		return fail(fmt.Errorf("updates: inspect installed kernel packages: %w", err))
	}
	progress.OSEntered = true
	if err := write(StandalonePhaseOS); err != nil {
		return err
	}
	osErr := execution.runStage(root, "os")
	after, snapshotErr := execution.kernelPackages()
	progress.RebootRequired = execution.rebootMarker() || snapshotErr != nil || before != after
	if osErr != nil {
		return fail(fmt.Errorf("updates: OS package upgrade failed: %w (see journalctl -u %s and APT/dpkg logs)", osErr, standaloneWorkerUnit))
	}
	progress.OSUpdated = true
	if err := write(StandalonePhaseApp); err != nil {
		return err
	}
	if err := execution.runStage(root, "application"); err != nil {
		return fail(fmt.Errorf("updates: application upgrade failed: %w (see journalctl -u %s); OS packages have already been updated", err, standaloneWorkerUnit))
	}
	return write(StandalonePhaseSucceeded)
}

// Compare kernel and firmware package identities before/after the OS stage,
// because Debian/Raspberry Pi OS may not create Ubuntu's reboot-required file.
func installedKernelPackages() (string, error) {
	output, err := exec.Command("/usr/bin/dpkg-query", "-W", "-f=${Package}\t${Version}\t${db:Status-Abbrev}\n").Output()
	if err != nil {
		return "", err
	}
	var entries []string
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || !strings.HasPrefix(fields[2], "ii") {
			continue
		}
		name := fields[0]
		if strings.HasPrefix(name, "linux-image") || strings.HasPrefix(name, "linux-modules") ||
			strings.HasPrefix(name, "raspberrypi-kernel") || strings.HasPrefix(name, "raspberrypi-bootloader") ||
			strings.HasPrefix(name, "raspi-firmware") || strings.HasPrefix(name, "firmware-") {
			entries = append(entries, fields[0]+"="+fields[1])
		}
	}
	sort.Strings(entries)
	return strings.Join(entries, "\n"), nil
}
