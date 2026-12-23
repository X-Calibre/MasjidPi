# MasjidFrame v1.7.1-rc.2 validation

RC2 includes the RC1 poster and reminder features, individual poster hiding and restoration, and the centred portrait navigation dots. The RC1 stability run is superseded by a new 24-hour run on RC2. See the [RC1 validation record](RELEASE_CANDIDATE_v1.7.1-rc.1.md) for previous results.

- [x] Built and verified signed RC2 artifacts from commit 4d3828dae52d2582710efce27d48f5d3439449fe. Signature, manifest, boot payloads, root filesystem and all four checksums passed.
- [x] Upgraded RC1 slot A to RC2 slot B. Both services active with no restarts or failed services. Slot B automatically confirmed at 638.47 seconds.
- [ ] Verify all existing settings and favourites survived.
- [x] User confirmed all physical checks including Hide, individual Restore, Restore all, reboot persistence, centred dots, swipe-up controls and idle close.
- [ ] Observe poster rotation, Dua priority and recovery, and audio playback.
- [ ] Complete 24 hours with poster rotation and continuous audio. Record available memory, service restarts, playback gaps, temperatures and power flags.
- [ ] Perform the direct signed v1.6.9 → v1.7.1-rc.2 upgrade on the spare microSD card after the RC2 stability test.
- [ ] Verify stable release artifacts before publication.

## Continuous playback and poster rotation

Run `run.W0TEUlRx` started on MasjidFrame-3 on 23 December 2026 at 11:00:38 UTC (13:00 SAST). Expected completion is 24 December at approximately 13:00 SAST. The initial configuration had 3 visible and 9 hidden posters. Available memory was 587 MiB, temperature 67.1 °C, both service restart counts zero, no throttling and no flagged samples. The initial three audio checks reported playing with no gaps. Final results remain pending.

## Direct upgrade from v1.6.9 (pending)

After the RC2 stability collection finishes, save its results and use the spare microSD card on MasjidFrame-3. Preserve the card used for continuous playback.

- [ ] Establish a confirmed stock v1.6.9 A/B baseline with saved Wi-Fi, masjids, favourites, audio and display preferences. Record the boot selector, shared DTB checksum, live GPU driver and slot state.
- [ ] Prefer the legacy MasjidPi selector with the original v1.6.9 shared DTB to exercise the older compatibility path. The stock MasjidFrame selector is also supported and was tested during v1.7.0 RC6. Record which selector is tested.
- [ ] Verify and plan the signed RC2 bundle from commit 4d3828dae52d2582710efce27d48f5d3439449fe using the v1.6.9 updater, then install to the inactive slot.
- [ ] Reboot and allow automatic device-tree migration and any automatic second reboot. Verify the V3D driver binds, the display and touchscreen recover, and both services stay active with zero restarts.
- [ ] Wait for automatic trial confirmation. Confirm running, active and rollback slots agree, upgrade_available and bootcount are zero, and the shared DTB checksum is unchanged.
- [ ] Verify existing Wi-Fi, masjid selections, favourites, audio and display preferences survived. Confirm posters and reminders are enabled by default and Hide/Restore works.
- [ ] Reboot after confirmation and verify persistent settings, audio playback, poster rotation, reminders and no failed services.

Record exact version, selector, boot counts, confirmation journal, observed behaviour and the final result here. Treat any failure as an outstanding release issue. This check applies to supported Pi 3 A/B appliances. Standalone installations use a separate update path.
