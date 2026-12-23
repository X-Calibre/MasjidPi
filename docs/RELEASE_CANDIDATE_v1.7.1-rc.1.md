# MasjidFrame v1.7.1-rc.1 · Pi 3 validation

Candidate source [63f405f](https://github.com/X-Calibre/MasjidPi/commit/63f405f7d05d2f7ff5906ad26a4c735e314ce774) on MasjidFrame-3. These results apply to RC1. Stable artifacts still require separate verification.

## Completed checks

- [x] The build host signed the bundle and all four checksums passed. The appliance verified the commit, signature, manifest, boot payloads and decompressed root filesystem.
- [x] Upgraded v1.7.0 on confirmed slot B to RC1 on slot A. The dashboard, touchscreen, audio playback and all four favourites survived. The GPU driver bound and both services ran without restarts.
- [x] The first reboot interrupted probation after about 450 seconds. On the second trial boot, slot A confirmed automatically at 635.86 seconds of uptime. A further reboot showed no pending trial, all three slot fields set to A, zero boot count and no failed services. This exercised a second trial boot, not a forced rollback.
- [x] Fawkner posters appeared. Touch gestures and the three independent switches worked. Masjid posters on, community posters off, reminders off and a 15-second duration survived reboot.
- [x] Fresh setup passed on a spare card, including clock sync, first-attempt board selection, favourite creation and all three switches enabled by default.
- [x] Separate feature previews on MasjidFrame-3 confirmed poster highlight behaviour and readability of all 26 reminder cards in both themes, including Arabic vowel marks and (SAW).

## Still to record

- [ ] Review the [continuous playback run](RC_SOAK_MONITORING.md#v171-rc1) after 24 hours. Run `run.7BMXhzYz` began 23 December 2026 at 07:16:13 SAST. The first sample showed 13 available posters, 541 MiB available memory, 61.2 °C and no throttling. Save final counts, memory trend, peak temperature, service restarts, playback gaps and observed rotation.
- [ ] Record [poster checks](MasjidBoard/POSTERS.md) for idle close, cached artwork offline and withdrawal after refresh. Use a controlled fixture for withdrawal. Keep network interruption tests separate from the continuous run.
- [ ] Record [reminder checks](MasjidBoard/ISLAMIC-REMINDERS.md) for calendar boundaries, missing date or sunset and Dua priority. Review signed-image behaviour separately from the forced preview.
- [ ] Record the release decision, build the stable image and signed update from the final stable commit, then verify provenance, signature, payloads and checksums before publication.
