package updates

import (
	"fmt"
	"time"
)

const StateSchemaVersion = 1

const (
	DownloadStatusDownloading = "downloading"
	DownloadStatusVerified    = "verified"
	DownloadStatusFailed      = "failed"
)

const (
	InstallStatusInstalling    = "installing"
	InstallStatusRebootPending = "reboot_pending"
	InstallStatusProbation     = "probation"
	InstallStatusInstalled     = "installed"
	InstallStatusRolledBack    = "rolled_back"
	InstallStatusFailed        = "failed"
	FailureHistoryRetention    = 90 * 24 * time.Hour
)

// Release identifies a stable update and the integrity material required for
// its platform. Existing A/B state has no Architecture and uses a minisign
// signature; standalone application packages have an architecture and digests.
type Release struct {
	Version        string    `json:"version"`
	PublishedAt    time.Time `json:"published_at"`
	PageURL        string    `json:"page_url"`
	BundleURL      string    `json:"bundle_url"`
	SignatureURL   string    `json:"signature_url,omitempty"`
	Architecture   string    `json:"architecture,omitempty"`
	ArchiveSHA256  string    `json:"archive_sha256,omitempty"`
	ChecksumURL    string    `json:"checksum_url,omitempty"`
	ChecksumSHA256 string    `json:"checksum_sha256,omitempty"`
}

type DownloadState struct {
	Version        string     `json:"version"`
	Status         string     `json:"status"`
	BundleBytes    int64      `json:"bundle_bytes,omitempty"`
	SignatureBytes int64      `json:"signature_bytes,omitempty"`
	ChecksumBytes  int64      `json:"checksum_bytes,omitempty"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	VerifiedAt     *time.Time `json:"verified_at,omitempty"`
	LastError      string     `json:"last_error,omitempty"`
}

type InstallAttempt struct {
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Immediate  bool       `json:"immediate,omitempty"`
	Succeeded  bool       `json:"succeeded,omitempty"`
	Error      string     `json:"error,omitempty"`
}

type InstallationState struct {
	Version           string              `json:"version"`
	Status            string              `json:"status"`
	StartedAt         *time.Time          `json:"started_at,omitempty"`
	StagedAt          *time.Time          `json:"staged_at,omitempty"`
	ConfirmedAt       *time.Time          `json:"confirmed_at,omitempty"`
	RolledBackAt      *time.Time          `json:"rolled_back_at,omitempty"`
	LastError         string              `json:"last_error,omitempty"`
	Attempts          []InstallAttempt    `json:"attempts,omitempty"`
	PreviousVersion   string              `json:"previous_version,omitempty"`
	StandaloneID      string              `json:"standalone_id,omitempty"`
	Standalone        *StandaloneProgress `json:"standalone,omitempty"`
	RebootRequestedAt *time.Time          `json:"reboot_requested_at,omitempty"`
	RebootError       string              `json:"reboot_error,omitempty"`
	PostBootStartedAt *time.Time          `json:"post_boot_started_at,omitempty"`
}

const (
	ImmediateInstallPreparing = "preparing"
	ImmediateInstallBlocked   = "blocked"
	ImmediateInstallFailed    = "failed"
)

// ImmediateInstallState describes a live user's request to install after
// verification. It is never persisted: a process restart must not resume an
// interactive request to interrupt playback and reboot without fresh consent.
type ImmediateInstallState struct {
	Version   string `json:"version"`
	Status    string `json:"status"`
	LastError string `json:"last_error,omitempty"`
}

// State is persisted in shared appliance storage. Later orchestration stages
// can extend this versioned schema with download and installation state.
type State struct {
	SchemaVersion    int                    `json:"schema_version"`
	CurrentVersion   string                 `json:"current_version,omitempty"`
	Platform         *UpdatePlatform        `json:"platform,omitempty"`
	ImmediateInstall *ImmediateInstallState `json:"immediate_install,omitempty"`
	AvailableRelease *Release               `json:"available_release,omitempty"`
	FirstDetectedAt  *time.Time             `json:"first_detected_at,omitempty"`
	ApprovalDeadline *time.Time             `json:"approval_deadline,omitempty"`
	ApprovedAt       *time.Time             `json:"approved_at,omitempty"`
	PostponedUntil   *time.Time             `json:"postponed_until,omitempty"`
	Download         *DownloadState         `json:"download,omitempty"`
	Installation     *InstallationState     `json:"installation,omitempty"`
	LastCheckedAt    *time.Time             `json:"last_checked_at,omitempty"`
	LastCheckError   string                 `json:"last_check_error,omitempty"`
}

func DefaultState(currentVersion string) State {
	return State{
		SchemaVersion:  StateSchemaVersion,
		CurrentVersion: currentVersion,
	}
}

func (s State) normalized() State {
	if s.SchemaVersion == 0 {
		s.SchemaVersion = StateSchemaVersion
	}
	return cloneState(s)
}

func (s State) Validate() error {
	if s.SchemaVersion != StateSchemaVersion {
		return fmt.Errorf(
			"updates: unsupported state schema version %d",
			s.SchemaVersion,
		)
	}

	if s.AvailableRelease == nil {
		if s.FirstDetectedAt != nil || s.ApprovalDeadline != nil ||
			s.ApprovedAt != nil || s.PostponedUntil != nil {
			return fmt.Errorf(
				"updates: detection dates require an available release",
			)
		}
		if s.Download != nil {
			return fmt.Errorf("updates: download requires an available release")
		}
		if s.Installation != nil {
			return fmt.Errorf("updates: installation requires an available release")
		}
		return nil
	}

	release := s.AvailableRelease
	if release.Version == "" {
		return fmt.Errorf(
			"updates: available release version is required",
		)
	}
	if release.PublishedAt.IsZero() {
		return fmt.Errorf(
			"updates: available release publication time is required",
		)
	}
	if release.PageURL == "" || release.BundleURL == "" {
		return fmt.Errorf("updates: available release URLs are required")
	}
	if release.Architecture != "" {
		if err := validateStandaloneRelease(*release); err != nil {
			return err
		}
	} else if release.SignatureURL == "" {
		return fmt.Errorf("updates: available release URLs are required")
	}
	if s.FirstDetectedAt == nil {
		return fmt.Errorf(
			"updates: available release detection time is required",
		)
	}
	if s.ApprovalDeadline == nil {
		return fmt.Errorf(
			"updates: available release approval deadline is required",
		)
	}
	if s.ApprovalDeadline.Before(*s.FirstDetectedAt) {
		return fmt.Errorf(
			"updates: approval deadline precedes detection time",
		)
	}
	if s.ApprovedAt != nil && s.PostponedUntil != nil {
		return fmt.Errorf("updates: release cannot be approved and postponed")
	}
	if s.ApprovedAt != nil && s.ApprovedAt.Before(*s.FirstDetectedAt) {
		return fmt.Errorf("updates: approval precedes detection time")
	}
	if s.PostponedUntil != nil {
		if s.PostponedUntil.Before(*s.FirstDetectedAt) {
			return fmt.Errorf("updates: postponement precedes detection time")
		}
		if s.PostponedUntil.After(*s.ApprovalDeadline) {
			return fmt.Errorf("updates: postponement exceeds approval deadline")
		}
	}
	if s.Download != nil {
		download := s.Download
		if download.Version != release.Version {
			return fmt.Errorf("updates: download version does not match available release")
		}
		switch download.Status {
		case DownloadStatusDownloading, DownloadStatusVerified, DownloadStatusFailed:
		default:
			return fmt.Errorf("updates: invalid download status %q", download.Status)
		}
		if download.Status == DownloadStatusVerified && download.VerifiedAt == nil {
			return fmt.Errorf("updates: verified download requires verification time")
		}
	}
	if s.Installation != nil {
		installation := s.Installation
		if installation.Version != release.Version {
			return fmt.Errorf("updates: installation version does not match available release")
		}
		switch installation.Status {
		case InstallStatusInstalling, InstallStatusRebootPending,
			InstallStatusProbation, InstallStatusInstalled,
			InstallStatusRolledBack, InstallStatusFailed:
		default:
			return fmt.Errorf("updates: invalid installation status %q", installation.Status)
		}
		if installation.StartedAt == nil {
			return fmt.Errorf("updates: installation start time is required")
		}
		if installation.PreviousVersion != "" || installation.StandaloneID != "" {
			if release.Architecture == "" || installation.PreviousVersion == "" || !validStandaloneID(installation.StandaloneID) {
				return fmt.Errorf("updates: invalid standalone installation reservation")
			}
		}
		if installation.Standalone != nil {
			if release.Architecture == "" || installation.PreviousVersion == "" ||
				installation.Standalone.Version != installation.Version ||
				installation.Standalone.AttemptID != installation.StandaloneID ||
				!installation.Standalone.StartedAt.Equal(*installation.StartedAt) {
				return fmt.Errorf("updates: standalone progress does not match installation")
			}
		}
		if len(installation.Attempts) == 0 {
			return fmt.Errorf("updates: installation attempt is required")
		}
		if installation.Status == InstallStatusRebootPending && installation.StagedAt == nil {
			return fmt.Errorf("updates: staged installation time is required")
		}
		if installation.Status == InstallStatusInstalled && installation.ConfirmedAt == nil {
			return fmt.Errorf("updates: installed update requires confirmation time")
		}
		if installation.Status == InstallStatusRolledBack && installation.RolledBackAt == nil {
			return fmt.Errorf("updates: rolled-back update requires rollback time")
		}
	}

	return nil
}

func cloneState(state State) State {
	cloned := state

	if state.ImmediateInstall != nil {
		request := *state.ImmediateInstall
		cloned.ImmediateInstall = &request
	}

	if state.Platform != nil {
		platform := *state.Platform
		cloned.Platform = &platform
	}

	if state.AvailableRelease != nil {
		release := *state.AvailableRelease
		cloned.AvailableRelease = &release
	}
	if state.FirstDetectedAt != nil {
		value := *state.FirstDetectedAt
		cloned.FirstDetectedAt = &value
	}
	if state.ApprovalDeadline != nil {
		value := *state.ApprovalDeadline
		cloned.ApprovalDeadline = &value
	}
	if state.LastCheckedAt != nil {
		value := *state.LastCheckedAt
		cloned.LastCheckedAt = &value
	}
	if state.ApprovedAt != nil {
		value := *state.ApprovedAt
		cloned.ApprovedAt = &value
	}
	if state.PostponedUntil != nil {
		value := *state.PostponedUntil
		cloned.PostponedUntil = &value
	}
	if state.Download != nil {
		download := *state.Download
		cloned.Download = &download
		if state.Download.StartedAt != nil {
			value := *state.Download.StartedAt
			cloned.Download.StartedAt = &value
		}
		if state.Download.VerifiedAt != nil {
			value := *state.Download.VerifiedAt
			cloned.Download.VerifiedAt = &value
		}
	}
	if state.Installation != nil {
		installation := *state.Installation
		cloned.Installation = &installation
		if state.Installation.Standalone != nil {
			progress := *state.Installation.Standalone
			cloned.Installation.Standalone = &progress
		}
		if state.Installation.RebootRequestedAt != nil {
			value := *state.Installation.RebootRequestedAt
			cloned.Installation.RebootRequestedAt = &value
		}
		if state.Installation.PostBootStartedAt != nil {
			value := *state.Installation.PostBootStartedAt
			cloned.Installation.PostBootStartedAt = &value
		}
		cloned.Installation.Attempts = append([]InstallAttempt(nil), state.Installation.Attempts...)
		if state.Installation.StartedAt != nil {
			value := *state.Installation.StartedAt
			cloned.Installation.StartedAt = &value
		}
		if state.Installation.StagedAt != nil {
			value := *state.Installation.StagedAt
			cloned.Installation.StagedAt = &value
		}
		if state.Installation.ConfirmedAt != nil {
			value := *state.Installation.ConfirmedAt
			cloned.Installation.ConfirmedAt = &value
		}
		if state.Installation.RolledBackAt != nil {
			value := *state.Installation.RolledBackAt
			cloned.Installation.RolledBackAt = &value
		}
		for index := range cloned.Installation.Attempts {
			if state.Installation.Attempts[index].FinishedAt != nil {
				value := *state.Installation.Attempts[index].FinishedAt
				cloned.Installation.Attempts[index].FinishedAt = &value
			}
		}
	}

	return cloned
}
