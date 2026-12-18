# MasjidFrame v1.7.0-rc.1 • Hardware test checklist

This local candidate combines #124, #125, #127, #128 and #129 on main at 77b0168. Posters (#126) and simultaneous audio outputs are deferred. The candidate is for testing only. No release has been published.

## Prepare a test Pi

Use a spare card with a supported 64-bit Raspberry Pi OS installation on a Pi 3B or 4, a 720 × 1280 touchscreen, built-in USB adapter and speakers for the external stereo jack. Keep the working card separate. These application archives cannot be flashed as SD images or installed through the signed A/B updater.

Copy the ARM64 archive and SHA256SUMS into the same directory on the test Pi. Run the following from that directory. Stop if checksum or version verification fails.

```sh
sha256sum --ignore-missing -c SHA256SUMS &&
tar -xzf masjidframe-v1.7.0-rc.1-linux-arm64.tar.gz &&
cd masjidframe-v1.7.0-rc.1-linux-arm64 &&
test "$(./masjidframe --version)" = "v1.7.0-rc.1" &&
sudo bash scripts/install.sh
```

Select both Listen and Board. The installer uses the bundled build. Use a trusted test network and keep physical access to the Pi. A saved Wi-Fi profile can bypass the initial wizard. Save the reset tests for a disposable installation.

**Reset Settings permanently removes all saved Wi-Fi profiles and personal settings.** A user on the local network can initiate it from the Web UI without a password or a second confirmation on the Pi. Test only with disposable credentials. Never interrupt a software update.

## Acceptance checks

Record Pi model, OS, display, application version, tester and pass/fail for each check.

- [ ] Verify the Web UI and the installed binary both report v1.7.0-rc.1. Check that System contains the existing update controls.
- [ ] #129 — Confirm the dome logo fits the initial Wi-Fi screen and the change-network screen on light and dark themes.
- [ ] #127 — Choose a Board with a matching audio stream. Verify suggestions and town, search with the keyboard, choose an offline stream and tap Save and listen. Verify the summary, playback when live, and saved selection after restart.
- [ ] #127 — Try a different audio masjid, skip audio, and defer Board independently. Verify retry with an unavailable catalogue. Board-only installations should skip audio selection.
- [ ] #128 — Swipe down and switch between the built-in speaker and external stereo at a low volume. Listen to each, verify Web UI synchronisation, refresh after reconnection and confirm persistence after reboot.
- [ ] #124 — Check an 11-row Daily Times card with Sunday and public holiday Dhuhr. Confirm two lines clear both dividers and all rows fit. Check a second masjid with no extra Dhuhr.
- [ ] #125 — Release before five seconds, move off the button, and cancel in both interfaces. Confirm no restart or settings loss.
- [ ] #125 — On the spare card only, complete the hold from the touchscreen. Confirm playback stops, setup returns, all Wi-Fi profiles and preferences are cleared and the software version stays unchanged. Reconfigure and repeat from the Web UI. Expect a disconnect.
- [ ] On a dedicated A/B test image, verify installation and probation block reset and check interrupted cleanup recovery before stable release.

## Local test evidence

The combined source passed Go race tests across 27 packages, go vet, 26 JavaScript test files and 14 shell test files. No physical hardware checks are claimed. Browser previews used simulated device data. The Pi 3 image and signed update bundle require the separate appliance build and signing process.

## Return to the previous version

Power the Pi down and reinstall the untouched original card. A software downgrade cannot restore settings erased by a reset.
