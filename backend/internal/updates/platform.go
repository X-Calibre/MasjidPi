package updates

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	PlatformApplianceAB = "appliance_ab"
	PlatformStandalone  = "standalone"
)

// UpdatePlatform describes the running installation's update capability, not
// persisted approval or download state. It is detected again at each startup.
type UpdatePlatform struct {
	Kind         string `json:"kind"`
	Architecture string `json:"architecture"`
	Supported    bool   `json:"supported"`
	Reason       string `json:"reason,omitempty"`
}

const (
	abHelperPath        = "/usr/local/sbin/masjidframe-ab"
	updateHelperPath    = "/usr/local/sbin/masjidframe-update"
	updatePublicKeyPath = "/usr/share/masjidframe/update/masjidframe-update.pub"
)

var applianceMarkers = []string{
	abHelperPath,
	updateHelperPath,
	updatePublicKeyPath,
	DefaultReleaseRecordPath,
	"/usr/lib/systemd/system/masjidframe-ab-confirm.service",
	"/etc/systemd/system/masjidframe-ab-confirm.service",
}

type platformProbe struct {
	osName string
	arch   string
	stat   func(string) (os.FileInfo, error)
	mount  func(string) (string, error)
}

// DetectUpdatePlatform is read-only. An appliance marker or the image version
// suffix prevents a damaged appliance from falling through to standalone mode.
func DetectUpdatePlatform(version string) UpdatePlatform {
	return detectUpdatePlatform(version, platformProbe{
		osName: runtime.GOOS,
		arch:   runtime.GOARCH,
		stat:   os.Stat,
		mount: func(target string) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			output, err := exec.CommandContext(ctx, "findmnt", "-n", "-o", "SOURCE", "--mountpoint", target).Output()
			return strings.TrimSpace(string(output)), err
		},
	})
}

func detectUpdatePlatform(version string, probe platformProbe) UpdatePlatform {
	platform := UpdatePlatform{Kind: PlatformStandalone, Architecture: probe.arch}
	if strings.HasSuffix(version, "-image") {
		platform.Kind = PlatformApplianceAB
	}
	for _, marker := range applianceMarkers {
		// Permission and other unexpected stat failures are also evidence:
		// do not silently treat an unreadable appliance as standalone.
		if _, err := probe.stat(marker); !os.IsNotExist(err) {
			platform.Kind = PlatformApplianceAB
			break
		}
	}

	if probe.osName != "linux" {
		platform.Reason = "In-app updates require Linux."
		return platform
	}
	if platform.Kind == PlatformStandalone {
		if probe.arch != "arm64" && probe.arch != "amd64" {
			platform.Reason = "In-app updates are not supported for this standalone architecture."
		} else {
			platform.Reason = "Standalone in-app updates are not yet supported. Use the documented standalone installer."
		}
		return platform
	}

	if probe.arch != "arm64" {
		platform.Reason = "The Pi 3 A/B appliance updater requires ARM64."
		return platform
	}
	for _, helper := range []string{abHelperPath, updateHelperPath} {
		info, err := probe.stat(helper)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			platform.Reason = fmt.Sprintf("Appliance update helper is missing or invalid: %s. Repair the appliance installation before updating.", helper)
			return platform
		}
	}
	key, err := probe.stat(updatePublicKeyPath)
	if err != nil || !key.Mode().IsRegular() || key.Size() == 0 {
		platform.Reason = "The appliance update public key is missing or invalid. Repair the appliance installation before updating."
		return platform
	}
	root, rootErr := probe.mount("/")
	persistent, persistentErr := probe.mount("/persistent")
	if rootErr != nil || persistentErr != nil ||
		(root != "/dev/mmcblk0p2" && root != "/dev/mmcblk0p3") ||
		persistent != "/dev/mmcblk0p4" {
		platform.Reason = "The Pi 3 A/B partition layout could not be verified. Repair the appliance installation before updating."
		return platform
	}
	platform.Supported = true
	return platform
}
