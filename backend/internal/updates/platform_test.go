package updates

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDetectUpdatePlatform(t *testing.T) {
	dir := t.TempDir()
	helper := filepath.Join(dir, "helper")
	key := filepath.Join(dir, "key")
	if err := os.WriteFile(helper, []byte("helper"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, []byte("public key"), 0644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		version    string
		arch       string
		markers    bool
		noUpdater  bool
		wrongMount bool
		kind       string
		supported  bool
		reason     string
	}{
		{"Pi 3 A/B", "v1.7.2-image", "arm64", true, false, false, PlatformApplianceAB, true, ""},
		{"A/B marker with non-image version", "v1.7.2", "arm64", true, false, false, PlatformApplianceAB, true, ""},
		{"missing updater", "v1.7.2-image", "arm64", true, true, false, PlatformApplianceAB, false, "helper"},
		{"all markers missing", "v1.7.2-image", "arm64", false, false, false, PlatformApplianceAB, false, "helper"},
		{"wrong partition", "v1.7.2-image", "arm64", true, false, true, PlatformApplianceAB, false, "partition layout"},
		{"wrong appliance arch", "v1.7.2-image", "amd64", true, false, false, PlatformApplianceAB, false, "ARM64"},
		{"standalone ARM64", "v1.7.2", "arm64", false, false, false, PlatformStandalone, false, "Standalone"},
		{"standalone AMD64", "v1.7.2", "amd64", false, false, false, PlatformStandalone, false, "Standalone"},
		{"standalone ARMv6", "v1.7.2", "arm", false, false, false, PlatformStandalone, false, "architecture"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			probe := platformProbe{
				osName: "linux",
				arch:   tc.arch,
				stat: func(path string) (os.FileInfo, error) {
					if tc.markers {
						switch path {
						case abHelperPath:
							return os.Stat(helper)
						case updateHelperPath:
							if !tc.noUpdater {
								return os.Stat(helper)
							}
						case updatePublicKeyPath:
							return os.Stat(key)
						}
					}
					return nil, os.ErrNotExist
				},
				mount: func(path string) (string, error) {
					if tc.wrongMount {
						return "/dev/sda1", nil
					}
					if path == "/" {
						return "/dev/mmcblk0p2", nil
					}
					return "/dev/mmcblk0p4", nil
				},
			}
			got := detectUpdatePlatform(tc.version, probe)
			if got.Kind != tc.kind || got.Architecture != tc.arch || got.Supported != tc.supported ||
				!strings.Contains(got.Reason, tc.reason) {
				t.Fatalf("unexpected platform: %+v", got)
			}
		})
	}
}

func TestUnsupportedPlatformDoesNotOfferOrApplyPersistedApplianceUpdate(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	source := &sequenceReleaseSource{results: []sourceResult{{release: testRelease("v1.7.3"), found: true}}}
	controller, store := newTestController(t, "v1.7.2", source, now)
	release := testRelease("v1.7.3")
	deadline := now.Add(ApprovalPeriod)
	state := DefaultState("v1.7.2")
	state.AvailableRelease = &release
	state.FirstDetectedAt = &now
	state.ApprovalDeadline = &deadline
	state.ApprovedAt = &now
	state.Download = &DownloadState{
		Version:    release.Version,
		Status:     DownloadStatusVerified,
		VerifiedAt: &now,
	}
	if err := store.Save(state); err != nil {
		t.Fatal(err)
	}
	persisted, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	controller.SetPlatform(UpdatePlatform{Kind: PlatformStandalone, Architecture: "amd64", Reason: "Standalone updates unavailable"})

	for _, read := range []func() (State, error){
		controller.Status,
		func() (State, error) { return controller.Check(t.Context()) },
	} {
		got, err := read()
		if err != nil || got.Platform == nil || got.Platform.Supported || got.AvailableRelease != nil || got.Download != nil {
			t.Fatalf("unsupported status = %+v, err = %v", got, err)
		}
	}
	for _, mutate := range []func() (State, error){
		controller.Approve,
		func() (State, error) { return controller.Postpone(now.Add(time.Hour)) },
		func() (State, error) { return controller.Prepare(t.Context()) },
		func() (State, error) { return controller.StartInstall(InstallConditions{Immediate: true}) },
		func() (State, error) { return controller.Install(t.Context(), InstallConditions{Immediate: true}) },
	} {
		if _, err := mutate(); err == nil || !strings.Contains(err.Error(), "Standalone updates unavailable") {
			t.Fatalf("expected platform rejection, got %v", err)
		}
	}
	if source.calls != 0 {
		t.Fatalf("unsupported platform checked GitHub %d times", source.calls)
	}
	after, err := store.Load()
	if err != nil || !reflect.DeepEqual(persisted, after) {
		t.Fatalf("persisted state changed: %+v, err = %v", after, err)
	}
}

func TestSupportedApplianceStillDiscoversSignedRelease(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	release := testRelease("v1.7.3")
	source := &sequenceReleaseSource{results: []sourceResult{{release: release, found: true}}}
	controller, store := newTestController(t, "v1.7.2-image", source, now)
	controller.SetPlatform(UpdatePlatform{Kind: PlatformApplianceAB, Architecture: "arm64", Supported: true})
	state, err := controller.Check(t.Context())
	if err != nil || state.Platform == nil || !state.Platform.Supported || state.AvailableRelease == nil ||
		*state.AvailableRelease != release || source.calls != 1 {
		t.Fatalf("appliance check = %+v, err = %v, calls = %d", state, err, source.calls)
	}
	persisted, err := store.Load()
	if err != nil || persisted.Platform != nil || persisted.AvailableRelease == nil {
		t.Fatalf("persisted state = %+v, err = %v", persisted, err)
	}
}
