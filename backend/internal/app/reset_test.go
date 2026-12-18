package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/config"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
)

func TestSettingsResetResumesBeforeLoadingState(t *testing.T) {
	p := config.NewPaths(t.TempDir())
	removed := []string{p.PreferencesState, p.VolumeState, p.PlaybackState, p.AudioDeviceState, p.FavouritesState, p.TimezoneState, p.DisplaySettingsState, p.MasjidBoardSelection, p.MasjidBoardScope, p.MasjidBoardCatalogue, p.MasjidBoardHierarchy, filepath.Join(p.MasjidBoardCache, "board", "day.json")}
	kept := []string{p.Catalogue, p.UpdateState, p.Config, filepath.Join(p.UpdateDownloads, "bundle")}
	for _, file := range append(removed, kept...) {
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a, _, reboot := installReadyController(t, time.Now())
	if err := a.scheduleReset(p, false, reboot.Reboot); err != nil {
		t.Fatal(err)
	}
	if reboot.calls != 1 {
		t.Fatal("reboot not requested")
	}
	if err := a.scheduleReset(p, false, reboot.Reboot); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := a.StartInstall(true, true); err == nil {
		t.Fatal("simultaneous update accepted")
	}
	if _, _, err := a.InstallAutomatic(t.Context(), time.Now()); err == nil {
		t.Fatal("automatic install accepted")
	}
	if err := resumeReset(p, func(context.Context) error { return errors.New("interrupted") }); err == nil {
		t.Fatal("failure ignored")
	}
	if _, err := os.Stat(resetMarker(p)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p.VolumeState); err != nil {
		t.Fatal(err)
	}
	calls := 0
	for range 2 {
		if err := resumeReset(p, func(context.Context) error { calls++; return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatal("duplicate cleanup")
	}
	for _, file := range append(removed, resetMarker(p)) {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Errorf("not removed: %s", file)
		}
	}
	for _, file := range kept {
		if b, err := os.ReadFile(file); err != nil || string(b) != "original" {
			t.Errorf("changed: %s", file)
		}
	}
}

func TestSettingsResetBlockedAndFailed(t *testing.T) {
	p := config.NewPaths(t.TempDir())
	a, _, reboot := installReadyController(t, time.Now())
	a.SetTrialStatusSource(fixedTrialStatusSource{status: updates.TrialStatus{RunningSlot: "b", ActiveSlot: "a", UpgradeAvailable: true}})
	if err := a.scheduleReset(p, true, reboot.Reboot); err == nil {
		t.Fatal("trial reset allowed")
	}
	a.installGate.Lock()
	if err := a.scheduleReset(p, false, reboot.Reboot); err == nil {
		t.Fatal("concurrent reset allowed")
	}
	a.installGate.Unlock()
	if reboot.calls != 0 {
		t.Fatal("unexpected reboot")
	}
	if err := a.scheduleReset(p, false, func(context.Context) error { return errors.New("failed") }); err == nil {
		t.Fatal("failed restart")
	}
	if _, err := os.Stat(resetMarker(p)); !os.IsNotExist(err) || a.resetPending {
		t.Fatal("unexpected pending reset")
	}
	if _, err := a.Install(t.Context(), true, true); err != nil {
		t.Fatal(err)
	}
	if err := a.scheduleReset(p, false, reboot.Reboot); err == nil {
		t.Fatal("reboot pending reset allowed")
	}
}
