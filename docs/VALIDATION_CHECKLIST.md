# MasjidFrame Validation Checklist

## v1.7.1 release review

Use the [RC2 validation record](RELEASE_CANDIDATE_v1.7.1-rc.2.md) and the [RC1 results](RELEASE_CANDIDATE_v1.7.1-rc.1.md). Record the final stability run summary, then test the direct signed v1.6.9 → v1.7.1-rc.2 upgrade on the spare microSD card. Verify the final signed artifacts against the stable commit. Keep preview results separate from signed-image tests.

## v1.7.0 release review

See the [candidate validation matrix](RELEASE_CANDIDATE_v1.7.0.md). RC6 passed the 24-hour stability and outage recovery checks. Record stable artifact verification separately before publication.

This living checklist records completed v1.5.2 hardware evidence and validation that remains useful for later releases. Release-specific sign-off belongs in the matching release acceptance record.

## v1.6.9 release review

See [RELEASE_CANDIDATE_v1.6.9.md](RELEASE_CANDIDATE_v1.6.9.md) for the release-specific evidence and remaining checks.

- [x] Automated backend, JavaScript, GitHub tests and code analysis passed.
- [x] Pi 4 portrait and landscape browser previews were reviewed and accepted.
- [x] Full HD and 4K text-sizing checks passed.
- [x] Pi 3 image provenance and update signature were verified and release assets published.
- [ ] Visually verify native 4K rendering at 100% browser zoom.
- [ ] Verify both appliance audio outputs on physical hardware.
- [ ] Install v1.6.9 through the Pi 3 updater and verify probation, persistence and a normal reboot.
- [ ] Complete v1.6.9 hardware soak validation.

## Historical planned checks for v1.6.1

These unchecked entries preserve the original plan; they are not a current v1.6.9 acceptance verdict.

### Product identity

- [ ] Confirm the Web UI, appliance display, splash screen, services, executables and persistent paths use MasjidFrame naming on a fresh image.
- [ ] Confirm an update from v1.6.0 preserves appliance identity and migrates persistent state without data loss.

### Wi-Fi robustness

- [ ] Reject non-empty WPA-PSK credentials unless they are 8–63 characters or exactly 64 hexadecimal characters.
- [ ] Confirm invalid credentials are rejected before invoking NetworkManager.
- [ ] Re-test visible Wi-Fi replacement from the appliance touchscreen with a valid WPA2-Personal password.
- [ ] Reboot after replacement and confirm NetworkManager automatically reconnects to the saved SSID.
- [ ] If a malformed or stale NetworkManager profile is encountered, preserve evidence before deleting and recreating the profile; do not automatically delete a known-good profile after an authentication failure.

### Appliance update lifecycle

- [ ] Start Install Now from the appliance display and confirm closing or navigating away from the initiating page does not cancel installation.
- [ ] Confirm the API persists the installing state before returning HTTP 202 and the display polls through installation, reboot and probation.
- [ ] Confirm technical failure detail is bounded in both the appliance display and Web UI.
- [ ] Confirm downloaded bundle and signature files remain available during the trial and rollback window.
- [ ] Confirm those files are removed only after the new A/B slot is healthy and committed.
- [ ] Confirm a failed or rolled-back trial retains the files for retry and diagnosis.

## Completed for v1.6.0-rc.10

### Raspberry Pi 3 A/B appliance update and recovery

- [x] The published Pi 3 image, checksum, signed update bundle and Minisign signature are present in the RC10 prerelease.
- [x] The published bundle and signature match their recorded SHA-256 hashes and pass complete verification.
- [x] The RC9 `SYSTEM_B` to RC10 `SYSTEM_A` installation writes and verifies the inactive root filesystem and BOOT payloads before arming the trial.
- [x] Machine identity, SSH host keys, account credentials, enabled components and Board selection survive the update.
- [x] RC10 confirms automatically after the ten-minute healthy probation and remains committed after a normal reboot.
- [x] The Board appears automatically and audio playback works through the selected USB ALSA device.
- [x] Both application services remain active with no failed units or power throttling.
- [x] The RC10 updater rejects a concurrent installer before cleanup or A/B mutation.
- [x] Pre-verification recovery removes a controlled orphaned `install.*` workspace and safely rejects reinstalling the running release.
- [x] Cleanup leaves the committed slot unchanged and restores persistent-storage usage after validation.

## Completed for v1.6.0-rc.9

### Raspberry Pi 3 A/B appliance update

- [x] The published update bundle and signature match their recorded hashes and verify without a `TMPDIR` override.
- [x] Verification and installation workspaces use persistent storage; ordinary exits remove them automatically.
- [x] The updater writes and verifies the inactive root filesystem and boot payloads before arming a trial.
- [x] Machine identity, SSH host keys, account credentials, enabled components and Board selection survive the slot update.
- [x] RC9 boots from `SYSTEM_B` and confirms automatically after a ten-minute healthy probation.
- [x] The confirmed slot survives a normal reboot with the Board, Listen, live Radio audio and both services healthy.
- [x] Two unconfirmed trial boots exhaust the configured attempts and the following boot automatically returns to the confirmed slot.
- [x] Rollback clears `upgrade_available`, resets `bootcount`, removes `bootlimit` and retains persistent configuration.
- [x] The Pi reports no failed units or throttling after installation, confirmation, reboot and rollback testing.
- [x] A physical power interruption during the inactive-rootfs write leaves the confirmed slot bootable and unarmed; retrying the signed update succeeds and confirms normally.
- [x] The interruption exposes a 372 MB orphaned installation workspace, requiring pre-stable recovery cleanup.

## Completed for v1.6.0-rc.3

### Raspberry Pi Touch Display 2

- [x] The connected 7-inch DSI panel reports its native 720 × 1280 mode.
- [x] Hardware detection selects `appliance-720` without applying Cog rotation.
- [x] The dedicated portrait Board fills the screen and retains usable typography and spacing.
- [x] Touch gestures and directions operate correctly.
- [x] First-run and Change Wi-Fi screens fit the display.
- [x] The on-screen keyboard fits without horizontal clipping.
- [x] The retired 600 × 1024 profile falls back to the standard layout and no longer enables rotation or touch controls.

### Screen controls

- [x] The standard kernel backlight interface reports `panel_backlight@1` with range 0–31.
- [x] Backlight brightness can be changed from the appliance Display tab.
- [x] Brightness persists and is restored when MasjidFrame starts.
- [x] Off, Mild, Medium and Strong cool-white corrections apply correctly.
- [x] Colour correction also applies to the 720 × 1280 Wi-Fi setup flow.
- [x] Display controls remain unavailable outside the `appliance-720` profile.

## Completed for v1.6.0-rc.2

### Appliance network and controls

- [x] Network setup can be reopened from the configured Appliance Display.
- [x] The current Wi-Fi connection remains active until a replacement connection succeeds.
- [x] Visible and hidden replacement Wi-Fi networks connect successfully.
- [x] The Network tab shows the current IPv4 address and genuine network-issued FQDN.
- [x] The installer summary uses the genuine network-issued FQDN rather than an assumed `.local` address.
- [x] A downward drag from the control-sheet handle/header closes the sheet under Cog/WPE.
- [x] The control sheet opens without an initial focus highlight on the close button.
- [x] Highlighted controls use readable text in light themes.

### Board themes

- [x] Light Gold, Ivory, Sage, Sky and Rose render correctly.
- [x] All ten themes can be selected and persist across display refreshes.
- [x] The compact theme selector remains usable on the 7-inch Appliance Display.

### Published ARM64 package

- [x] The published archive checksum matches `SHA256SUMS`.
- [x] Release installation and the built-in self-test pass on the Pi 4 appliance.
- [x] `/api/version` reports `v1.6.0-rc.2`.
- [x] Listen + Board components and all saved display settings survive the upgrade.
- [x] All configured masjids return current data without cache fallback or update errors.
- [x] The display service starts Cog with the Appliance profile.
- [x] The WebKit warm-up oneshot completes successfully.
- [x] `/boot/firmware` returns to read-only mode after installation.

## Completed for v1.6.0-rc.1

### First-run MasjidFrame setup

- [x] A clean Pi 4 with no saved Wi-Fi profile opens setup automatically.
- [x] Nearby 2.4 GHz networks scan and render correctly in Cog/WPE on DRM.
- [x] The embedded keyboard accepts letters, numbers and symbols and supports password visibility.
- [x] A visible password-protected network connects successfully.
- [x] A hidden password-protected network connects successfully after manual SSID entry.
- [x] Touch-native location and masjid pickers work without unsupported browser dropdown popups.
- [x] Location scoping, primary-masjid selection and initial timetable retrieval complete successfully.
- [x] The completion screen shows the current IPv4 address and DHCP/network-issued FQDN without inventing `.local`.
- [x] The normal Board opens after setup and opens directly on subsequent appliance startup.
- [x] Setup controls fit the 1024 × 600 portrait touchscreen, including the masjid save action.

## Completed for v1.5.2

### Boot and display

- [x] Portrait 7-inch appliance boots through correctly oriented Plymouth and Cog stages.
- [x] Landscape HDMI displays use the standard responsive profile.
- [x] Cog/WPE warm-up and Plymouth-to-Cog DRM handoff complete without persistent mode-setting failures.
- [x] Touch input is correctly calibrated in the portrait appliance profile.
- [x] Multiple cold boots and an abrupt-power recovery completed normally.
- [x] /boot/firmware remains read-only during normal operation and returns to read-only after installer/package write windows.

### Persistence and recovery

- [x] Atomic JSON state remains valid across service restarts and abrupt power loss.
- [x] Source update, staged activation, self-test and rollback behavior were exercised.
- [x] The mpv IPC socket is created under /run/masjidframe/mpv.sock.
- [x] Board preferences, Listen settings and component profile survive upgrades and restarts.
- [x] Last-known-good Board and daily-content caches survive upstream failures without being overwritten.

### Audio

- [x] A USB audio device connected after boot is discovered without restarting MasjidFrame.
- [x] Playback falls back safely when the selected USB device is removed.
- [x] The saved device is restored automatically after reconnection.
- [x] Playback and services remain healthy throughout device loss and recovery.

### MasjidBoard

- [x] Detailed Jumu'ah schedules render in standard and appliance profiles.
- [x] Supported structured community cards render in both profiles.
- [x] Daily Ayah, Hadith and Sunnah preferences default correctly, persist and fall back to cache.
- [x] Dua after Adhan takes priority for five minutes and then releases the display.
- [x] Zawaal/Istiwaa warning behavior is correct at both interval boundaries.
- [x] Special-day Dhuhr is shown in Daily Times only when distinct from normal Dhuhr.
- [x] Eleven Daily Times entries fit on one landscape row.
- [x] Community content follows selected-masjid and priority ordering.

## Release artifact verification

For every stable release:

- [ ] Verify the release page contains ARM64 and AMD64 archives plus SHA256SUMS.
- [ ] Verify archive checksums before installation.
- [ ] Install the published ARM64 archive on a Raspberry Pi test appliance.
- [ ] Confirm /api/version reports the expected stable version.
- [ ] Confirm the installed component profile and persistent settings survive.
- [ ] Reboot and verify applicable boot, Listen and Board services.
- [ ] Confirm /boot/firmware returns to read-only where protection is enabled.

## Future platform validation

- [ ] Run a fresh long-duration soak of the final feature set on Raspberry Pi 3B.
- [ ] Validate Listen and Board memory headroom on Raspberry Pi Zero 2 W.
- [ ] Validate Listen and Board memory headroom on Raspberry Pi 3A+.
- [ ] Test HDMI disconnect/reconnect behavior.
- [ ] Test HDMI-CEC behavior on intended displays.

The original ARMv6 Raspberry Pi Zero W and Raspberry Pi 1 are not current release targets and should not be listed as pending stable-release validation.

## Notes

- Do not remove `console=tty1`; physical testing showed that configuration caused a failed boot/display state.
- Do not mask `getty@tty1.service`; disabling it is sufficient for the dedicated Board boot experience.
- Cog must start only after Plymouth releases DRM.
- Approved MasjidFrame logo and favicon branding shipped in v1.6.8; retain historical splash-validation evidence separately.
