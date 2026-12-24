# MasjidFrame Raspberry Pi 3 A/B appliance image

## v1.7.1

The signed Pi 3 RC1 bundle was tested from v1.7.0 on slot B to slot A. RC2 passed a direct upgrade from v1.6.9 on slot A to slot B. Allow the automatic second reboot on older cards. Wait for automatic confirmation before rebooting. Check that running, active and rollback slots agree and that upgrade_available and bootcount are both zero. See [RC1 validation](../docs/RELEASE_CANDIDATE_v1.7.1-rc.1.md) for fresh installation and [RC2 validation](../docs/RELEASE_CANDIDATE_v1.7.1-rc.2.md) for confirmation timing and stability testing.

This directory builds a Raspberry Pi 3 Model B appliance image using
[`rpi-image-gen`](https://github.com/raspberrypi/rpi-image-gen).

The image provides two bootable system slots, persistent shared storage,
redundant U-Boot environment storage, boot-attempt counting, automatic health
confirmation, shared Wi-Fi profiles, and rollback to the last confirmed slot.

## Disk layout

| Region | Location | Size | Purpose |
|---|---:|---:|---|
| Primary U-Boot environment | 1 MiB offset | 16 KiB | Active redundant environment record |
| Redundant U-Boot environment | 4 MiB offset | 16 KiB | Alternate environment record |
| `BOOT` | Partition 1 | 256 MiB | Firmware, U-Boot, kernel, initramfs and extlinux configuration |
| `SYSTEM_A` | Partition 2 | 4 GiB | System slot A |
| `SYSTEM_B` | Partition 3 | 4 GiB | System slot B |
| `PERSISTENT` | Partition 4 | 5 GiB | State shared between system slots |

The two environment records are stored in the unpartitioned 8 MiB gap before
`BOOT`. The four visible partitions use an MBR partition table. The resulting
image is 14,235,467,776 bytes (approximately 13.26 GiB), requires a nominal
16 GB or larger microSD card, and leaves approximately 1.5 GiB unused on the
validated 14.8 GiB card.

Both system partitions initially contain the same slot-neutral filesystem.
U-Boot selects the root partition using separate
`extlinux/system_a.conf` and `extlinux/system_b.conf` entries.

## Shared networking state

The appliance uses NetworkManager with `wpa_supplicant`, matching the networking
interface used by current Raspberry Pi OS. Both slots share NetworkManager
connection profiles and runtime state through these bind mounts:

- `/persistent/network-manager/system-connections` at
  `/etc/NetworkManager/system-connections`
- `/persistent/network-manager/state` at `/var/lib/NetworkManager`

The mounts explicitly depend on `/persistent`. Connection-profile files use
mode `0600`, and their parent directories use mode `0700`.

The tracked build configuration contains no Wi-Fi credentials or network names.
A developer may use an ignored local configuration and `nm.cmds` file to
preconfigure a test network.

During first-run setup, the selected IANA time zone is applied to the system and
saved as `/var/lib/masjidframe/timezone.json`. Because `/var/lib/masjidframe` is
shared, either system slot restores the same time zone at application startup.

## U-Boot

The image uses a reproducible custom build of Debian U-Boot source version:

```text
2025.01-3+deb13u1
```

The custom configuration provides:

- Redundant raw MMC environment storage.
- System-slot selection through `active_slot`.
- A remembered confirmed slot through `rollback_slot`.
- Persistent boot counting during trial boots.
- A two-attempt trial boot limit.
- Automatic rollback after the trial limit is exceeded.
- An uncompressed `kernel8-uboot.img` for ARM64 U-Boot booting.

A stable confirmed system has no `bootlimit`. An updater must create
`bootlimit=2` only when arming a trial boot. Successful confirmation and
automatic rollback both remove it.

The U-Boot source tree is not modified. MasjidFrame's configuration and compiled
default environment are stored under `appliance-image/u-boot/`.

## A/B management command

The image installs `/usr/local/sbin/masjidframe-ab` in both system slots.

Display the running slot and boot state:

```bash
sudo masjidframe-ab status
```

Collect detailed boot diagnostics:

```bash
sudo masjidframe-ab diagnostics
```

Arm the other slot for a trial boot:

```bash
sudo masjidframe-ab trial b
sudo reboot
```

A systemd one-shot service automatically evaluates a pending trial after a
10-minute probation period. It confirms the running slot only when:

- The running root partition agrees with `active_slot`.
- The root filesystem is mounted read-write.
- `PERSISTENT` is mounted read-write from `/dev/mmcblk0p4`.
- The local MasjidFrame version endpoint responds successfully.
- No systemd service has failed.

Successful automatic confirmation makes the running slot the new rollback
target and clears `upgrade_available`, `bootcount`, and `bootlimit`.
Ordinary stable boots exit immediately without changing the environment.

Manual confirmation remains available for diagnostics and recovery:

```bash
sudo masjidframe-ab confirm
```

These commands and the confirmation service provide the boot-control foundation
for an updater. Downloading, installing and verifying update bundles remain
separate work.

## Reproducible inputs

The image build is pinned to `rpi-image-gen` commit:

```text
d1021e82dd578b588cc3b4d45cd7b4b86e57b796
```

The build rejects another revision unless
`ALLOW_UNPINNED_RPI_IMAGE_GEN=1` is explicitly set.

The U-Boot helper verifies the Debian source version and SHA-256 checksum of
the hardware-tested default environment before building.

## Build

The default locations are:

- `rpi-image-gen`: `$HOME/rpi-image-gen`
- U-Boot source: `$HOME/masjidframe-u-boot-source/u-boot-2025.01`

From the repository root:

```bash
./appliance-image/build-pi3-ab-prototype.sh
```

Explicit paths can be supplied as follows:

```bash
./appliance-image/build-pi3-ab-prototype.sh \
    "$HOME/rpi-image-gen" \
    "$PWD/appliance-image/config/pi3-ab-prototype.yaml" \
    "$HOME/masjidframe-u-boot-source/u-boot-2025.01"
```

Images use these public factory login credentials:

```text
Username: masjidframe
Password: MasjidFrame786!
```

They are defined in the tracked `pi3-ab-prototype.yaml` image configuration.
After deployment, an operator may change the password normally; signed A/B
updates preserve the installed `masjidframe` password hash instead of restoring
the factory password.

To preload a hardware-test Wi-Fi network, create the ignored file
`appliance-image/config/pi3-ab-local.yaml`:

```yaml
include:
  file: pi3-ab-prototype.yaml

nm:
  cmds: ${@SRCROOT}/config/local/network-manager.cmds
```

The optional `nm.cmds` file contains one `nmcli --offline` command per line.
Keep that file under `appliance-image/config/local/`; the directory is ignored
by Git because connection commands can contain Wi-Fi credentials. Builds
without `nm.cmds` start with no saved Wi-Fi network and use MasjidFrame's first-run
network setup.

Then build with that configuration:

```bash
./appliance-image/build-pi3-ab-prototype.sh \
    "$HOME/rpi-image-gen" \
    "$PWD/appliance-image/config/pi3-ab-local.yaml" \
    "$HOME/masjidframe-u-boot-source/u-boot-2025.01"
```

Never commit Wi-Fi credentials.

Generated images, compressed deployment artefacts, SBOM data and IDP metadata
are written below `work/`.

## v1.6.9 image and signed update

The published v1.6.9 tag identifies source commit `22bc292561ed42b85614108ef15c57f0710509a0`. Its tracked `version.json` still contains v1.6.8. Build this immutable release with an explicit runtime-version override; do not edit the tagged source tree or move the release tag:

```bash
git fetch origin main --tags
git switch --detach v1.6.9
MASJIDFRAME_IMAGE_VERSION=v1.6.9-image ./appliance-image/build-pi3-ab-prototype.sh
./appliance-image/update/build-update-bundle.sh v1.6.9
minisign -Vm work/update-bundles/masjidframe-update-v1.6.9-pi3.tar.zst \
    -p appliance-image/update/masjidframe-update.pub
```

Build from a clean checkout. The bundle builder compares source commit, build version, image metadata and embedded runtime version before signing. The default private key stays local and must never be committed.

The compressed fresh-install image is generated at `work/deploy-v1.6.9/masjidframe-pi3-ab-prototype.img.zst`; the published name is `masjidframe-v1.6.9-pi3-ab.img.zst`, accompanied by its `.sha256` file. The signed update and `.minisig` are generated under `work/update-bundles/`. Application-package `SHA256SUMS` is separate from the image checksum.

See [the v1.6.9 acceptance record](../docs/RELEASE_CANDIDATE_v1.6.9.md) for verified publication and pending hardware validation.

## Hardware validation

The integrated image has been tested on a Raspberry Pi 3 Model B Rev 1.2.

Validated behaviour:

1. An untouched image boots system A from `/dev/mmcblk0p2`.
2. A healthy trial system boots from the alternate root partition.
3. The confirmation service waits for its probation period and automatically
   confirms the healthy running slot.
4. Stable boots leave the confirmed environment unchanged.
5. A deliberately failed systemd service prevents automatic confirmation.
6. The unhealthy candidate receives exactly two permitted boot attempts.
7. U-Boot then automatically restores the confirmed rollback slot.
8. Rollback clears `upgrade_available`, `bootcount`, and `bootlimit`.
9. Both system slots mount `PERSISTENT` at `/persistent`.
10. No power-throttling flags were observed during successful boots.

The NetworkManager-based replacement for the earlier direct-IWD configuration
has passed layer-resolution, filesystem-image, and Raspberry Pi hardware
validation. Automatic Wi-Fi reconnection retained the same DHCP address across
both slots, and NetworkManager state, MasjidBoard selection, audio selection,
and display operation persisted after switching to and confirming system B.
A temporary ARM64 runtime deployed to system B also validated the revised
touchscreen first-run flow: an unconfigured MasjidBoard opened location setup
instead of a blank display, South Africa automatically selected
`Africa/Johannesburg`, the time zone was applied and persisted, the board clock
updated correctly, and the original selection was restored successfully.
The clean expanded-layout image subsequently validated the complete first-run
flow and automatic time-zone selection. After switching to system B, Wi-Fi,
MasjidBoard selection, time zone, touch operation, and USB audio persisted;
system B automatically confirmed and restored `Africa/Johannesburg` from shared
state.

The appliance uses MasjidFrame's branded Plymouth theme throughout early Linux
startup. A clean image built without saved Wi-Fi or application state passed
the complete touchscreen first-run flow: the branded splash appeared without
firmware, kernel, systemd, or login-console text; Wi-Fi was configured on the
device; South Africa selected `Africa/Johannesburg`; and location and
MasjidBoard selection completed successfully. The Board then displayed the
correct local time with working touch and automatically selected USB audio.

After switching to system B, the branded splash appeared again, system B
automatically confirmed, and the touchscreen-created Wi-Fi profile, time zone,
three selected Masjids, and USB audio setting all persisted. Both slots use the
same themed `initramfs8`, suppress the touchscreen getty, retain serial
recovery, and completed validation without failed systemd units.

The first signed laboratory A/B update was built from a clean source tree and
cryptographically bound to provenance embedded in both image slots. The
appliance verified the detached Minisign signature, manifest, payload sizes,
payload hashes, and decompressed root filesystem before writing the inactive
slot. A full 4 GiB readback passed before the new boot files were activated.

Hardware validation installed `v1.6.0-lab.6882b88.1` from system B into system
A. The trial retained system B as rollback, booted successfully, completed the
60-second probation period used by that laboratory image, and automatically
confirmed system A. The production policy now uses a 10-minute probation. The
machine ID, SSH host keys, touchscreen-configured Wi-Fi,
`Africa/Johannesburg` time zone, three selected Masjids, USB audio, splash,
touch operation, and shared state all persisted without failed systemd units.

A second signed update, `v1.6.0-lab.98de917.2`, was installed from system A
into system B for rollback validation. A deliberately failing systemd service
prevented automatic confirmation on both permitted trial boots. On the next
boot, U-Boot automatically restored the confirmed system-A release, cleared
the trial state and boot limit, and left no failed units on the restored
system. The branded splash, Board, machine identity, Wi-Fi, time zone, three
selected Masjids, USB audio, touch operation, and shared state all remained
intact.

## Pi 3 trial boot compatibility

Start with the [RC6 migration checks](../docs/RELEASE_CANDIDATE_v1.7.0-rc.6.md) and [acceptance record](../docs/RELEASE_CANDIDATE_v1.7.0.md). The v1.6.9 build override above applies only to that tag.

The Pi firmware supplies the live device tree. For affected Pi 3 upgrades, the trial installs a per-slot U-Boot hook and restarts. The hook uses the slot DTB to adapt GPU and GPIO properties in memory. Leave the shared firmware DTB intact for rollback. Both stock MasjidPi and MasjidFrame selectors are recognised. Custom selectors require investigation.

Check `sudo masjidframe-ab machine-status` and `sudo journalctl -b -u masjidframe-ab-confirm -o short-monotonic`. During the second boot the trial can be at its boot limit. Avoid a manual reboot during probation. On success the running, active and rollback slots agree, with `upgrade_available=0` and `bootcount=0`.
