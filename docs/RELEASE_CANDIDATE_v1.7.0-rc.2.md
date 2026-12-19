# MasjidFrame v1.7.0-rc.2 • Hardware test checklist

This local candidate combines #124, #125, #127, #128 and #129 on main at 77b0168. Posters (#126) and simultaneous audio outputs are deferred. The candidate is for testing only. No release has been published.

## Changes since RC1

RC1 (f935fc8) remains the comparison build. Use separate test cards so both builds can be tested with the same hardware and network. RC2 retains the existing audio routing, operating system packages and appliance image inputs.

| Component | RC1 | RC2 |
|---|---|---|
| Go | 1.26.5 | 1.26.12 |
| goquery | 1.12.0 | 1.14.0 |
| Cascadia | 1.3.3 | 1.3.5 |
| Paho MQTT | 1.5.1 | 1.5.2 |
| x/net | 0.55.0 | 0.65.0 |
| x/sync | 0.17.0 | 0.25.0 |

Gorilla WebSocket remains at 1.5.3 and YAML v3 at 3.0.1. The source installers now check for Go 1.26.12 or later. Prebuilt application packages require no local Go installation.

RC2 also fixes a playback timer issue uncovered by the race-test run. If a status check coincided with the end of the startup delay, playback could wait indefinitely for another event. A regression test reproduced the missed start before the fix. Both the regression and the original delayed-start test passed 50 consecutive runs with race detection after the fix.

## Prepare a test Pi

Use a spare card with a supported 64-bit Raspberry Pi OS installation on a Pi 3B or 4, a 720 × 1280 touchscreen, built-in USB adapter and speakers for the external stereo jack. Keep the working card separate. These application archives cannot be flashed as SD images or installed through the signed A/B updater.

Copy the ARM64 archive and SHA256SUMS into the same directory on the test Pi. Run the following from that directory. Stop if checksum or version verification fails.

```sh
sha256sum --ignore-missing -c SHA256SUMS &&
tar -xzf masjidframe-v1.7.0-rc.2-linux-arm64.tar.gz &&
cd masjidframe-v1.7.0-rc.2-linux-arm64 &&
test "$(./masjidframe --version)" = "v1.7.0-rc.2" &&
sudo bash scripts/install.sh
```

Select both Listen and Board. The installer uses the bundled build. Use a trusted test network and keep physical access to the Pi. A saved Wi-Fi profile can bypass the initial wizard. Save the reset tests for a disposable installation.

**Reset Settings permanently removes all saved Wi-Fi profiles and personal settings.** A user on the local network can initiate it from the Web UI without a password or a second confirmation on the Pi. Test only with disposable credentials. Never interrupt a software update.

## Acceptance checks

Record Pi model, OS, display, application version, tester and pass/fail for each check. Complete the following regression checks before resetting the test card.

- [ ] Refresh the audio catalogue, timetable and community notices. Compare names, dates and times with RC1 for the same masjid.
- [ ] With Radio playing, verify that a live masjid takes priority. After it goes offline, check Radio resumes after the configured delay.
- [ ] Interrupt Wi-Fi briefly and restore it. Verify live status and playback recover without rebooting. Confirm cached prayer times remain visible during the interruption.
- [ ] Compare startup time, touchscreen responsiveness and memory usage during extended playback on the Pi 3 with RC1.

- [ ] Verify the Web UI and the installed binary both report v1.7.0-rc.2. Check that System contains the existing update controls.
- [ ] #129 — Confirm the dome logo fits the initial Wi-Fi screen and the change-network screen on light and dark themes.
- [ ] #127 — Choose a Board with a matching audio stream. Verify suggestions and town, search with the keyboard, choose an offline stream and tap Save and listen. Verify the summary, playback when live, and saved selection after restart.
- [ ] #127 — Try a different audio masjid, skip audio, and defer Board independently. Verify retry with an unavailable catalogue. Board-only installations should skip audio selection.
- [ ] #128 — Swipe down and switch between the built-in speaker and external stereo at a low volume. Listen to each, verify Web UI synchronisation, refresh after reconnection and confirm persistence after reboot.
- [ ] #124 — Check an 11-row Daily Times card with Sunday and public holiday Dhuhr. Confirm two lines clear both dividers and all rows fit. Check a second masjid with no extra Dhuhr.
- [ ] #125 — Release before five seconds and test Cancel in both interfaces. Confirm no restart or settings loss.
- [ ] #125 — On the spare card only, complete the hold from the touchscreen. Confirm playback stops, setup returns, all Wi-Fi profiles and preferences are cleared and the software version stays unchanged. Reconfigure and repeat from the Web UI. Expect a disconnect.
- [ ] On a dedicated A/B test image, verify installation and probation block reset and check interrupted cleanup recovery before stable release.

## Local test evidence

The combined source passed Go race tests across 27 packages, go vet, 26 JavaScript test files and 14 shell test files. Prototype results are recorded separately below. Browser previews used simulated device data. The Pi 3 image and signed update bundle require the separate appliance build and signing process.

## Return to the previous version

Power the Pi down and reinstall the untouched original card. A software downgrade cannot restore settings erased by a reset.

## Raspberry Pi 3 Model B trial on v1.6.9-image

- #128 — Switching between built-in audio and external stereo passed on the prototype.
- #124 — Passed on the prototype with the larger Dhuhr patch applied to RC2. The Masjid Taqwa photo shows Dhuhr matching the other labels, the Sunday and public holiday subtitle clear of the divider, and all 11 rows and footer controls visible.
- #125 — Early release and Cancel worked. The revised five-second fill passed in both interfaces. Sliding off can continue the hold. The live touchscreen reset returned to Wi-Fi setup, cleared the previous Masjid selection and retained v1.7.0-rc.2 per the version API. Web UI results follow below.
- #129 — The initial Wi-Fi screen showed the full logo in dark mode.
- #127 — Wi-Fi connection, time zone configuration, cleared prior selection, timetable selection and the audio selection screen with suggestions where available passed. After a normal reboot, Wi-Fi, time zone, timetable and audio selections persisted and setup stayed closed. Live playback was not separately reported.
- #128 — External stereo selection, volume and brightness persisted after reboot.
- #125 — Web reset worked by IP. The prototype's custom DNS alias was rejected. The alias was still rejected after the patch. The tester accepted the IP address workaround.

## Custom LAN name for Reset Settings

For a trusted DNS alias that differs from the Pi hostname and the name supplied by the network, set one exact hostname in a masjidframe.service drop-in. Use a name under your control, without scheme, port, path or wildcard. For example, run `sudo systemctl edit masjidframe` and add

```ini
[Service]
Environment=MASJIDFRAME_RESET_HOST=frame-3.internal.example
```

Restart masjidframe.service. This administrator setting survives Reset Settings. Remove it when moving the device to a different network. The local client, same-origin and five-second hold checks still apply.
