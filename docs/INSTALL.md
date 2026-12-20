# MasjidFrame Installation Guide

## Raspberry Pi 3 A/B appliance image

The [v1.6.9 release](https://github.com/X-Calibre/MasjidPi/releases/tag/v1.6.9) includes `masjidframe-v1.6.9-pi3-ab.img.zst` and its `.sha256` checksum for a fresh SD-card installation. Verify the checksum before flashing. Flashing replaces the destination card contents; use the correct card. Existing A/B appliances can use **Updates → Check now** on v1.6.9 or **System → Check now** on v1.7.0 and the signed update flow described in the [User Guide](USER_GUIDE.md#update-the-appliance), subject to rollout eligibility. The fresh image reports `v1.6.9-image`.

The application-package installer below is for an existing supported Linux installation; it is separate from the full A/B image and signed appliance updater.

### Write a fresh card

1. Download the image and matching checksum into the same folder. On Linux run `sha256sum -c masjidframe-v1.6.9-pi3-ab.img.zst.sha256` for the stable image above. Stop if verification fails.
2. Use a spare microSD card of at least 16 GB. Back up its contents. Decompress the image with `zstd -d masjidframe-v1.6.9-pi3-ab.img.zst`.
3. In Raspberry Pi Imager choose a custom image, select the resulting `.img` and check the destination card carefully. Skip OS customisation. Write and verify the card.
4. Insert it with the Pi powered off. Connect the display and audio hardware, power on and complete [first-run setup](USER_GUIDE.md#get-started-on-the-appliance).

### Upgrade an existing Pi 3 A/B appliance

Use the signed update offered on the device to retain settings. The v1.7.0 upgrade from v1.6.9 can restart twice while adapting the display driver configuration. A temporary blank screen is possible. Keep power connected through both boots and the ten-minute health check. A failed trial can return to the previous version. Check the installed version and favourites afterwards. See [Pi 3 validation](RELEASE_CANDIDATE_v1.7.0.md).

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

- Debian, Ubuntu, Linux Mint or Raspberry Pi OS
- `systemd` running as PID 1
- `apt-get`

Component-specific requirements are installed only when needed:

- **Listen** installs MPV, FFmpeg and ALSA tools and requires an ALSA-compatible audio device for playback.
- **Board** installs Cog and WPE WebKit and uses a DRM/KMS display runtime for the dedicated HDMI board.
- **Listen + Board** installs both dependency sets.

Raspberry Pi 3B and Raspberry Pi 4 have been validated with 64-bit Raspberry Pi OS. Board has also been validated as a dedicated Raspberry Pi OS Lite HDMI appliance using Cog/WPE directly on DRM/KMS. See [HARDWARE.md](HARDWARE.md) for platform status and measured performance.

The general installer does not support ARMv6. A separate Listen-only installer
is provided below. ARMv7 still requires the source installer.

## ARMv6 Raspberry Pi: Listen only

The original Raspberry Pi Zero, Zero W and other Raspberry Pis reporting
`armv6l` have a dedicated installer. Use Raspberry Pi OS Lite **32-bit** with
network access configured and an ALSA-compatible audio device attached.
Configure Listen from a phone or computer at `http://<pi-ip-address>:8080`.
The original Zero needs a network adapter; Zero W has built-in Wi-Fi.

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
with `GOARM=6`, one build worker and CGO disabled. Compilation on the original
Zero can be slow and may still need swap; the pre-built package avoids this.

The dedicated installer:

- Rejects non-ARMv6 and non-Raspberry Pi devices.
- Always selects Listen, including unattended installations and updates.
- Installs MPV, FFmpeg and ALSA tools; skips Board, Cog, WPE and splash packages.
- Preserves existing settings and reuses application update validation and rollback.
- Disables Pi 3 appliance update checks and Web UI installation actions.

Update by rerunning the dedicated installer. This is an application installation,
not a Pi Zero A/B image; it does not provide automatic OS updates. The existing
Pi 3 image and signed update bundles cannot be used on an original Zero.

The v1.6.9 ARMv6 package uses the v1.6.9 source plus the installer and updater
safeguards from PR #123. `BUILD_INFO.txt` records both source revisions.

ARMv6 cross-compilation is supported, but playback and reliability still require
validation on physical hardware. Zero 2 W is a different, ARM64-capable model
and should use the general installer with a supported 64-bit OS.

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

When Board is installed, the installer also installs and enables:

```text
masjidframe-display-warmup.service
masjidframe-display.service
```

It also installs the boot-splash and read-only boot-firmware protection assets used on Raspberry Pi Board appliances.

When Board is removed from the selected profile, the display service and launcher are removed and stale systemd failure state is cleared.

The Web UI listens on port `8080`.

Existing configuration and runtime data are preserved when upgrading an existing installation or changing component profile.

## First-run appliance setup

On a fresh Raspberry Pi Board appliance with no saved Wi-Fi profile, the attached display opens the MasjidFrame setup wizard automatically. The wizard is designed for the constrained Cog/WPE renderer and portrait touchscreen; it does not require a desktop environment or a separate operating-system keyboard.

The wizard can:

1. Scan for nearby 2.4 GHz Wi-Fi networks.
2. Connect to a visible network using the on-screen keyboard.
3. Add a hidden password-protected or open network by entering its SSID manually.
4. On v1.7.0 wait for clock synchronisation. After 30 seconds use **Retry** or **Continue Anyway**. Select the initial country, province/region, town/city and MasjidBoard.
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
- `masjidframe-display.service` reaches the running state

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
