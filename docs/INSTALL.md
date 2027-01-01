# MasjidFrame Installation Guide

## MasjidFrame device image

**Already using your MasjidFrame?** Choose the update option below to keep your settings. Writing a new card erases everything on that card.

**Setting up a new card?** Check the [supported model and download instructions](HARDWARE.md#device-image-compatibility) first. You’ll need a spare microSD card of at least 16 GB. Follow the instructions to verify and write the image, then [set up your MasjidFrame](USER_GUIDE.md#set-up-your-masjidframe).

### Update your MasjidFrame

Open **Updates → Check now** on v1.6.9 or **System → Check now** on v1.7.0 and v1.7.1 RC1. Only install an offered stable release. Follow the [update instructions](USER_GUIDE.md#update-your-masjidframe). Keep the device plugged in. The screen may go blank and the device may restart twice. Allow at least ten minutes after the last restart for the checks to finish. If they fail, your device can return to its previous software.

The installation instructions below are for existing Linux systems.

## Recommended: official release

For a supported 64-bit Linux system, install the latest official release with:

```bash
(
  set -e
  curl -fsSL \
    https://raw.githubusercontent.com/X-Calibre/MasjidPi/3d43180c2776c1595155f0483214fbdad0a33167/scripts/install-latest.sh \
    -o /tmp/masjidframe-install-latest.sh
  sudo bash /tmp/masjidframe-install-latest.sh
)
```

On an interactive terminal, the production installer prompts for the appliance profile:

1. Listen
2. Board
3. Listen + Board

The bootstrap installer:

1. Detects the CPU architecture.
2. Retrieves the latest GitHub release.
3. Downloads the matching release archive and `SHA256SUMS`.
4. Verifies the release checksum before extraction.
5. Validates required release contents.
6. Reconnects the bundled installer to the controlling terminal when available so component selection remains interactive.
7. Runs the bundled production installer.

If no controlling terminal is available, the installer uses its documented non-interactive default profile.

No Git checkout or Go installation is required for an official release.

## Supported production systems

MasjidFrame production releases currently provide binaries for:

- Linux `x86_64` / AMD64
- Linux `aarch64` / ARM64

The production installer expects:

- Debian, Ubuntu, Linux Mint or a [supported device operating system](HARDWARE.md)
- `systemd` running as PID 1
- `apt-get`

Component-specific requirements are installed only when needed:

- **Listen** installs MPV, FFmpeg and ALSA tools and requires an ALSA-compatible audio device for playback.
- **Board** installs Cog and WPE WebKit and uses a DRM/KMS display runtime for the appliance touchscreen.
- **Listen + Board** installs both dependency sets.

See [HARDWARE.md](HARDWARE.md) for platform status and measured performance.

The general installer does not support ARMv6. A separate Listen-only installer
is provided below. ARMv7 still requires the source installer.

## ARMv6 Listen only

Check the [supported models and operating system](HARDWARE.md#legacy-audio-device-requirements) before using this installer. It supports only the listed devices.

The v1.6.9 release now includes `masjidframe-v1.6.9-linux-armv6.tar.gz` as an
ARMv6 supplement. Download and run the dedicated bootstrap:

```bash
curl -fsSL https://raw.githubusercontent.com/X-Calibre/MasjidPi/87ef0e4d851baeef2f6e8a0660157dd902da336d/scripts/install-listen-armv6-latest.sh -o /tmp/masjidframe-listen-armv6.sh
sudo bash /tmp/masjidframe-listen-armv6.sh
```

The download installer verifies the release checksum and installs without Go.
For source development, use a checkout containing these installer changes:

```bash
sudo ./scripts/install-listen-armv6.sh --source
```

Source installation downloads a suitable Go toolchain when needed and compiles
with `GOARM=6`, one build worker and CGO disabled. Compilation on older hardware can be slow and may still need swap; the pre-built package avoids this.

The dedicated installer:

- Rejects unsupported devices.
- Always selects Listen, including unattended installations and updates.
- Installs MPV, FFmpeg and ALSA tools; skips Board, Cog, WPE and splash packages.
- Preserves existing settings and reuses application update validation and rollback.
- Disables full device update checks and Web UI installation actions.

Update by rerunning the dedicated installer. It updates the application only. Do not use the full device image or signed device update bundles on these older models.

The v1.6.9 ARMv6 package uses the v1.6.9 source plus the installer and updater
safeguards from PR #123. `BUILD_INFO.txt` records both source revisions.

ARMv6 cross-compilation is supported, but playback and reliability still require
validation on physical hardware.

## What the installer changes

Application files are installed under:

```text
/opt/masjidframe
```

Persistent configuration is stored under:

```text
/etc/masjidframe/config.yaml
```

The installed component profile is stored under:

```text
/etc/masjidframe/components.env
```

Persistent runtime data is stored under:

```text
/var/lib/masjidframe
```

The main application service is:

```text
masjidframe.service
```

On a standalone installation with Board, v1.7.3 installs and enables
`masjidframe-display-monitor.service`. There are no additional installation
questions or headless-mode options. The monitor starts
`masjidframe-display.service` when Linux DRM reports a connected display and
stops it when all displays are disconnected. Changes are debounced; plugging in
or unplugging a display does not require a reboot. The Board Web UI and, if
installed, Listen remain available regardless of whether a display is connected.
A headless installation does not start the local display or WebKit warm-up
service. For hardware that cannot report its connection status, automatic
detection depends on the kernel's DRM connector reporting.

The dedicated Raspberry Pi 3B appliance image retains its existing
`masjidframe-display.service`, warm-up and boot-splash behaviour. The installer
also installs boot-splash and read-only boot-firmware protection assets where
applicable.

When Board is removed from the selected profile, the display monitor, service
and launcher are removed and stale systemd failure state is cleared.

The Web UI listens on port `8080`.

Existing configuration and runtime data are preserved when upgrading an existing installation or changing component profile.

## First-run appliance setup

On a new MasjidFrame device with Board with no saved Wi-Fi profile, the attached display opens the MasjidFrame setup wizard automatically. The wizard is designed for the constrained Cog/WPE renderer and portrait touchscreen; it does not require a desktop environment or a separate operating-system keyboard.

The wizard can:

1. Scan for nearby 2.4 GHz Wi-Fi networks.
2. Connect to a visible network using the on-screen keyboard.
3. Add a hidden password-protected or open network by entering its SSID manually.
4. On v1.7.0 and later, wait for clock synchronisation. After 30 seconds use **Retry** or **Continue Anyway**. Select the initial country, province/region, town/city and MasjidBoard.
5. Optionally search for a LiveMasjid stream and start Listen when installed. The audio choice is independent of Board setup. **Save and listen** adds the stream to Favourites.
6. Review the saved choices and start MasjidFrame.

After Wi-Fi connects, the wizard displays the appliance IPv4 URL and, when supplied by DHCP or network DNS, its FQDN URL. It does not invent a `.local` hostname. From a phone, tablet or computer on the same network, use either displayed address to configure Listen, audio, additional masjids and display preferences.

The normal appliance startup bypasses the wizard once NetworkManager has a saved Wi-Fi profile. Use **Network → Change Wi-Fi network** to reconnect. [Reset Settings](USER_GUIDE.md#reset-settings) erases all Wi-Fi profiles and application preferences.

## Installation validation

The installer does not consider installation successful merely because the systemd service starts.

Every profile validates:

- the main systemd service is running
- the HTTP interface responds
- the `/api/version` endpoint responds
- the running version matches the expected release version

Listen profiles additionally validate:

- `/api/player/status` responds
- an audio device is reported when one is exposed by the system

Board profiles additionally validate:

- `/api/masjidboard/status` responds
- on standalone installations, the monitor reports a stable local display service when connected, or a stopped local display service when headless
- on the dedicated appliance, `masjidframe-display.service` reaches the running state

The self-test is component-aware, so APIs and hardware belonging to an uninstalled component are not required.

If a fresh installation fails, the installer removes the incomplete application runtime rather than leaving a partially installed `/opt/masjidframe` tree behind.

For an existing installation, the safe update workflow stages the new runtime, applies the selected component profile, validates the result and automatically restores the previous runtime/profile if validation fails.

## Changing component profile

Re-run the installer on an existing installation to change between:

- Listen
- Board
- Listen + Board

The current profile is shown as the default selection. Profile changes are transactional and preserve persistent configuration/data.

For example, changing from Board to Listen removes the Cog display service and starts the MPV playback subsystem. Changing from Listen to Board removes the MPV runtime subsystem and installs the display service.

## Source installation

Source installation is intended for development and testing rather than normal production deployment:

```bash
git clone https://github.com/X-Calibre/MasjidPi.git MasjidFrame
cd MasjidFrame
sudo ./scripts/install.sh --source
```

It builds MasjidFrame locally and then uses the same component selection, service installation and validation workflow as a release installation.

## Troubleshooting

Check the main service:

```bash
sudo systemctl status masjidframe --no-pager
```

Check the Board display service when Board is installed:

```bash
sudo systemctl status masjidframe-display --no-pager
```

On standalone Board installations the local display unit is normally disabled
from boot-time startup, and inactive if no screen is connected. Check the
monitor and its connection-aware health instead:

```bash
sudo systemctl status masjidframe-display-monitor --no-pager
sudo /opt/masjidframe/bin/masjidframe-display-monitor --health
```

View recent logs:

```bash
sudo journalctl -u masjidframe --no-pager -n 100
```

Follow Board display logs:

```bash
sudo journalctl -u masjidframe-display -f
```

Check installed components:

```bash
curl -s http://127.0.0.1:8080/api/components
```

For Listen:

```bash
curl -s http://127.0.0.1:8080/api/player/status
```

For Board:

```bash
curl -s http://127.0.0.1:8080/api/masjidboard/status
```

If installation stops before MasjidFrame is running, correct the reported prerequisite or systemd problem and run the installer again.
