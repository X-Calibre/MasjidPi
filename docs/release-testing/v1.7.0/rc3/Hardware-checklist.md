# MasjidFrame v1.7.0-rc.3

This test release combines the v1.7.0 features and the follow-up changes tested on a Pi 3B. The previous stable release is v1.6.9. Application archives cannot be flashed to an SD card or installed through the A/B updater.

## Changes since v1.6.9

- #124 — On the portrait display, Dhuhr matches other labels. The Sunday and public holiday subtitle has extra room in a taller row.
- #125 — Reset Settings is available on the touchscreen and Web UI for Pi appliances with Board installed. Hold for five seconds to erase settings and all Wi-Fi profiles. The device restarts into setup.
- #127 — First-run setup offers audio suggestions, search and independent Board and Listen choices. Save and listen adds the chosen stream to Favourites.
- #128 — Switch between built-in and external stereo output from the touchscreen. Only one output plays at a time.
- #129 — The setup screen uses the MasjidFrame logo.
- Go 1.26.12, five dependency updates and a fix for delayed stream startup when status polling coincides with the timer.

## Changes since RC2 and known limitations

RC3 includes the larger Dhuhr row, left-to-right reset progress, reserved error space and clearer hostname guidance. The optional MASJIDFRAME_RESET_HOST setting accepts one exact trusted alias in automated tests. The prototype still rejected the custom DNS name. Use the local IP address for Web UI reset. No device-specific hostname is bundled.

Release the button early to cancel. Sliding off may continue the hold. Keep the appliance on a trusted network. Local Web UI users can erase all Wi-Fi profiles and personal settings without a second confirmation. Reset preserves the installed software. Reverting software cannot restore erased data.

Posters (#126) and simultaneous audio output are deferred.

## Test evidence and remaining checks

The [RC2 trial log](../../../RELEASE_CANDIDATE_v1.7.0-rc.2.md) records the prototype results, including later patches. The trial ran over v1.6.9 with software updates disabled. Repeat the checks below on the packaged candidate. Record the build, model, setup and result for each test.

### Application and playback

- [ ] Check checksums, binary and API versions, Web UI and touchscreen startup on a clean test installation. Expect v1.7.0-rc.3 for the application packages.
- [ ] Compare timetable, catalogue and community content with the same masjid on RC2. Verify 11 rows with special Dhuhr and a masjid without special Dhuhr.
- [ ] Start Radio, verify live Masjid takeover, then Radio resumption after the configured delay.
- [ ] Interrupt Wi-Fi briefly. Confirm cached times remain visible and playback recovers on reconnection.
- [ ] Verify audio switching, Web UI synchronisation, device refresh and persistence across reboot.
- [ ] Run for 12–24 hours on Pi 3B. Record memory, restarts, playback continuity and touch response.

### Setup and reset on a disposable configuration

- [ ] Select a different audio masjid from the timetable. Confirm it appears once in Favourites after restarting, even if offline. Skipping audio should leave favourites unchanged.
- [ ] Verify initial and change-network logos in light and dark modes. Test matching and different audio selections, search, skip, deferred Board, offline catalogue retry and Board-only setup.
- [ ] Verify early release, Cancel, progress and error layout on both interfaces. Verify reset via touchscreen and via local IP, then check setup, cleared preferences, forgotten Wi-Fi profiles and retained version.

### Dedicated A/B test card

- [ ] Use a clean v1.6.9 baseline without trial overrides. Build and verify the signed Pi 3 update and image separately. Keep the signing key outside the source and release archives.
- [ ] Verify the signed upgrade path, slot switch, probation, successful confirmation and configuration retention. Confirm reset is blocked during installation and probation.
- [ ] Exercise rollback on a test card. Verify interrupted reset cleanup resumes after boot.
- [ ] Verify fresh image setup and normal update controls before stable publication.
