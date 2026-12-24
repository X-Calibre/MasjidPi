# MasjidFrame v1.7.1-rc.2 validation

RC2 includes the RC1 poster and reminder features, individual poster hiding and restoration, and the centred portrait navigation dots. The RC2 stability run ended after 21.32 hours with the full 24-hour duration waived. See the [RC1 validation record](RELEASE_CANDIDATE_v1.7.1-rc.1.md) for previous results.

- [x] Built and verified signed RC2 artifacts from commit 4d3828dae52d2582710efce27d48f5d3439449fe. Signature, manifest, boot payloads, root filesystem and all four checksums passed.
- [x] Upgraded RC1 slot A to RC2 slot B. Both services active with no restarts or failed services. Slot B automatically confirmed at 638.47 seconds.
- [x] The direct upgrade from v1.6.9 retained all settings and all six favourites.
- [x] User confirmed all physical checks including Hide, individual Restore, Restore all, reboot persistence, centred dots, swipe-up controls and idle close.
- [x] Physical checks passed for rotation and playback. Local simulations covered Dua priority and recovery.
- [x] Reviewed the shortened poster rotation and continuous audio run. The user waived the full 24-hour duration. The final 21.32-hour summary had no flagged samples or playback gaps.
- [x] The direct signed v1.6.9 → v1.7.1-rc.2 upgrade passed on the spare microSD card.
- [ ] Verify stable release artifacts before publication.

## Continuous playback and poster rotation

Run `run.W0TEUlRx` started on MasjidFrame-3 on 23 December 2026 at 11:00:38 UTC (13:00 SAST). Expected completion is 24 December at approximately 13:00 SAST. The initial configuration had 3 visible and 9 hidden posters. Available memory was 587 MiB, temperature 67.1 °C, both service restart counts zero, no throttling and no flagged samples. The initial three audio checks reported playing with no gaps. The user approved ending collection early. The final sample was recorded on 24 December 2026 at 08:19:39 UTC. The monitor was then stopped.

- Elapsed 21.32 hours, with 1,280 health samples, zero flagged samples and zero gaps over 90 seconds.
- All 7,680 audio checks reported playing, with zero gaps over 15 seconds.
- Posters were available in every sample. The final sample reported 3 visible posters. No changes to the hidden-poster baseline were flagged.
- Available memory started at 587 MiB, reached a minimum of 516 MiB and ended at 550 MiB. Peak temperature was 77.9 °C.
- Both services reported zero restarts, with no power or throttling flags.

## Direct upgrade from v1.6.9 (passed)

MasjidFrame-3 booted a clean v1.6.9 image on the spare card. The direct RC2 upgrade triggered an automatic second reboot. The display recovered and the user confirmed that all six favourites survived. The original RC2 stability card was kept separately.

- [x] Baseline v1.6.9-image on confirmed slot A, upgrade_available=0, bootcount=0. Shared DTB SHA-256 cd922193672e391b6194d6d94e34ffab6fc154205375fcfb362cad191f7f8aae. Favourites in order were salaamlaudium, taqwabrits, activestream, activetakbeer, annoor-relay and sautunnoor2.
- [x] Used the factory MasjidFrame selector. The earlier v1.7.0 RC6 test also covered the legacy MasjidPi selector.
- [x] User reported successful direct installation of the RC2 update on the spare card.
- [x] After the automatic second reboot, v1.7.1-rc.2-image ran on kernel 6.18.65+rpt-rpi-v8. The display worked, V3D bound to vc4_v3d, both services were active with zero restarts and no units failed.
- [x] The confirmation journal recorded CONFIRMED SYSTEM b at 636.85 seconds of uptime. Running, active and rollback slots were B, upgrade_available=0, bootcount=0 and bootlimit empty. The shared DTB SHA-256 matched the v1.6.9 baseline.
- [x] The user confirmed touchscreen operation, Wi-Fi and saved preferences, default poster and reminder switches, and Hide and Restore.
- [x] The normal reboot retained v1.7.1-rc.2-image on confirmed slot B with no pending trial, zero boot count and no failed units. All six favourites matched the baseline in order. The device reported Masjid us Salaam, Masjid Al Noor (CIS) and Masjid Taqwa, the Ivory theme, a 15-second slide duration and audio output `alsa/plughw:CARD=Device,DEV=0`.
- [x] All settings matched the pre-upgrade choices. Audio playback and card rotation passed on the spare card.

This upgrade test covered the Pi 3 A/B appliance with the factory MasjidFrame selector. The legacy MasjidPi selector was tested during v1.7.0 RC6.
