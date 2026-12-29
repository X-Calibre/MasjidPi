package app

import (
	"context"
	"os"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/network"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
)

const updateCheckPollInterval = time.Hour

type updateChecker interface {
	Status() (updates.State, error)
	Check(context.Context) (updates.State, error)
	Prepare(context.Context) (updates.State, error)
	InstallAutomatic(context.Context, time.Time) (updates.State, bool, error)
}

type updateCheckLogger interface {
	Info(string, ...any)
	Warn(string, ...any)
}

func monitorUpdateChecks(
	ctx context.Context,
	checker updateChecker,
	log updateCheckLogger,
) {
	if applianceUpdatesDisabled() {
		return
	}
	if !network.WaitForStartup(ctx, "api.github.com") {
		return
	}
	checkUpdatesIfDue(
		ctx,
		checker,
		time.Now(),
		log,
	)

	ticker := time.NewTicker(
		updateCheckPollInterval,
	)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			checkUpdatesIfDue(
				ctx,
				checker,
				now,
				log,
			)
		}
	}
}

func applianceUpdatesDisabled() bool {
	return os.Getenv("MASJIDFRAME_APPLIANCE_UPDATES") == "disabled"
}

func persistedReleaseNeedsRefresh(state updates.State) bool {
	if state.AvailableRelease == nil {
		return false
	}

	candidate, err := updates.ParseStableVersion(
		state.AvailableRelease.Version,
	)
	if err != nil {
		return true
	}

	newer, err := updates.IsNewerThanInstalled(
		candidate,
		state.CurrentVersion,
	)
	return err != nil || !newer
}

func checkUpdatesIfDue(
	ctx context.Context,
	checker updateChecker,
	now time.Time,
	log updateCheckLogger,
) {
	state, err := checker.Status()
	if err != nil {
		log.Warn(
			"Could not load automatic update state",
			"error",
			err,
		)
		return
	}

	if state.Platform != nil && !state.Platform.Supported {
		return
	}

	if updates.CheckDue(state, now) ||
		persistedReleaseNeedsRefresh(state) {
		state, err = checker.Check(ctx)
		if err != nil {
			log.Warn(
				"Automatic update check failed",
				"error",
				err,
			)
			return
		}
	}

	if state.AvailableRelease != nil {
		log.Info(
			"Stable appliance update available",
			"version",
			state.AvailableRelease.Version,
			"approval_deadline",
			state.ApprovalDeadline,
		)
		if state.Download == nil ||
			state.Download.Status != updates.DownloadStatusVerified {
			state, err = checker.Prepare(ctx)
			if err != nil {
				log.Warn(
					"Automatic update preparation failed",
					"error",
					err,
				)
				return
			}
			log.Info(
				"Signed appliance update is ready",
				"version",
				state.AvailableRelease.Version,
			)
		}
		if state.Download != nil &&
			state.Download.Status == updates.DownloadStatusVerified {
			state, attempted, installErr := checker.InstallAutomatic(ctx, now)
			if installErr != nil {
				log.Warn(
					"Automatic update installation failed",
					"error",
					installErr,
				)
				return
			}
			if attempted {
				log.Info(
					"Automatic update installation staged",
					"version",
					state.AvailableRelease.Version,
				)
			}
		}
		return
	}

	log.Info(
		"Automatic update check completed",
		"current_version",
		state.CurrentVersion,
	)
}
