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

- [ ] Superseded by RC2 at user request. The incomplete [continuous playback run](RC_SOAK_MONITORING.md#v171-rc1) will be retained as partial evidence. Run `run.7BMXhzYz` began 23 December 2026 at 07:16:13 SAST. The first sample showed 13 available posters, 541 MiB available memory, 61.2 °C and no throttling. Save final counts, memory trend, peak temperature, service restarts, playback gaps and observed rotation.
- [ ] Check the viewer’s 60-second idle close and observe Dua interruption and return to rotation on the device. Keep any physical offline check separate from continuous playback.
- [ ] Record the release decision, build the stable image and signed update from the final stable commit, then verify provenance, signature, payloads and checksums before publication.

## Isolated simulations

These passed on archived RC1 source (63f405f) and the local Hide and Restore working tree using the same test files. No device settings, network connections or system clocks were changed on MasjidFrame-3.

- [x] [Reminder scheduling](MasjidBoard/ISLAMIC-REMINDERS.md). All 26 cards were reachable without duplicates per time window. Checked Friday and Islamic date cutovers, Fajr, Dhuhr fallback, Ramadan, Iftaar, Eid and Dhul Hijjah. The first board determined eligibility. Missing date or sunset suppressed reminders until recovery.
- [x] Portrait priority. With simulated time and display elements, the production slide and clock functions replaced a poster and a reminder in separate runs with the Dua at Adhaan. It remained alone at 4 minutes 59 seconds. Both card types returned at 5 minutes. Disabling the Dua prevented interruption.
- [x] [Poster cache and withdrawal](MasjidBoard/POSTERS.md). A simulated image source populated a temporary disk cache. A new handler served identical JPEG bytes offline without another request. An expired image with a fresh board returned 502 offline and refreshed on recovery. Stale board data and a refreshed board without the poster returned 404 even with a cached file present.
- [x] After RC1 only, the hidden poster test also verified that withdrawal removes its preview and Restore all cannot bring it back.

To repeat from the repository root with these tests present, run `node tests/masjidboard_reminder_priority_test.js` and then `cd backend && go test -race -count=1 -run 'Reminder|Poster' ./internal/masjidboard/display ./internal/api ./internal/masjidboard/service`.
