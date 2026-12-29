package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/atomicfile"
	"github.com/X-Calibre/MasjidFrame/backend/internal/config"
	"github.com/X-Calibre/MasjidFrame/backend/internal/network"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
)

// Never offer host-wide Wi-Fi removal or reboot on development machines,
// general-purpose Linux installations or Listen-only devices.
func resetSupported(board bool) bool {
	model, err := os.ReadFile("/proc/device-tree/model")
	return board && err == nil && strings.HasPrefix(string(model), "Raspberry Pi") &&
		os.Getenv("MASJIDFRAME_HOME") == "/opt/masjidframe" && os.Geteuid() == 0
}

func resetMarker(p config.Paths) string { return filepath.Join(p.DataRoot, "reset-pending") }

// Coordinate with the standalone installer as well as the in-process controller.
func (a *applianceUpdates) requestReset(p config.Paths) error {
	lock, err := os.OpenFile("/run/lock/masjidframe-update.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return errors.New("Cannot verify the installer lock.")
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return errors.New("An update is running. Try again later.")
	}
	for _, name := range []string{"nmcli", "timedatectl"} {
		if _, err := exec.LookPath(name); err != nil {
			return errors.New("The appliance is missing a required reset tool.")
		}
	}
	_, err = os.Stat("/usr/local/sbin/masjidframe-ab")
	_, mountErr := os.Stat("/persistent")
	return a.scheduleReset(p, !os.IsNotExist(err) || mountErr == nil, updates.CommandRebooter{}.Reboot)
}

func (a *applianceUpdates) scheduleReset(p config.Paths, checkTrial bool, reboot func(context.Context) error) error {
	if !a.installGate.TryLock() {
		return errors.New("An update is running. Try again later.")
	}
	defer a.installGate.Unlock()
	if a.resetPending {
		return errors.New("Reset already requested.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := a.resetAllowed(ctx, checkTrial); err != nil {
		return err
	}
	if err := atomicfile.Write(resetMarker(p), []byte("reset\n"), 0600); err != nil {
		return errors.New("Could not record the reset request.")
	}
	a.resetPending = true
	if err := reboot(ctx); err != nil {
		if _, err := atomicfile.Remove(resetMarker(p)); err != nil {
			return errors.New("Reset pending. Restart the appliance to finish.")
		}
		a.resetPending = false
		return errors.New("Restart failed. Reset cancelled.")
	}
	return nil
}

func (a *applianceUpdates) resetAllowed(ctx context.Context, checkTrial bool) error {
	if a.immediatePending() {
		return errors.New("Wait for the software update and verification to finish.")
	}
	state, err := a.Controller.Status()
	if err != nil {
		return errors.New("Could not verify update status.")
	}
	if state.Installation != nil {
		switch state.Installation.Status {
		case updates.InstallStatusInstalling, updates.InstallStatusRebootPending, updates.InstallStatusProbation:
			return errors.New("Wait for the software update and verification to finish.")
		}
	}
	if checkTrial {
		a.mu.RLock()
		source := a.trial
		a.mu.RUnlock()
		if source == nil {
			return errors.New("Unable to verify the boot slot.")
		}
		trial, err := source.Status(ctx)
		if err != nil || trial.UpgradeAvailable || trial.RunningSlot != trial.ActiveSlot {
			return errors.New("Cannot confirm a stable boot slot. Try again later.")
		}
	}
	return nil
}

// Run before loading any saved settings or starting background writers. All
// steps can run again after a power loss. The last directory sync commits
// the removals before the marker is cleared.
func resumeReset(p config.Paths, resetSystem func(context.Context) error) error {
	marker := resetMarker(p)
	if _, err := os.Stat(marker); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := resetSystem(ctx); err != nil {
		return fmt.Errorf("reset system settings: %w", err)
	}
	for _, path := range []string{
		p.PlaybackState, p.AudioDeviceState, p.VolumeState, p.FavouritesState,
		p.PreferencesState, p.DisplaySettingsState, p.TimezoneState,
		p.MasjidBoardSelection, p.MasjidBoardScope, p.MasjidBoardCatalogue, p.MasjidBoardHierarchy,
	} {
		if _, err := atomicfile.Remove(path); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(p.MasjidBoardCache); err != nil {
		return err
	}
	dir, err := os.Open(p.DataRoot)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := dir.Sync(); err != nil {
		return err
	}
	_, err = atomicfile.Remove(marker)
	return err
}

func resetSystemSettings(ctx context.Context) error {
	if err := exec.CommandContext(ctx, "timedatectl", "set-timezone", "Etc/UTC").Run(); err != nil {
		return err
	}
	return network.NewNetworkManager().ForgetWiFi(ctx)
}
