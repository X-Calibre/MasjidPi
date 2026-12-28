# MasjidFrame v1.7.2-rc.1 validation

- [x] The temporary build from 7a530c6 passed simulated Fajr on MasjidFrame-3. The first board was Masjid us Salaam. The Adhaan started at 20:54:00, one minute after the simulated time. Radio Islam International resumed in Play Now mode after the 204-second recording. The operator confirmed restoration of v1.7.1.
- [ ] Verify the Pi 3 image, recording, signed bundle and checksums.
- [ ] Upgrade from v1.7.1 and confirm the trial slot automatically. Check that recorded Adhaan starts off and existing settings survive.
- [ ] Enable recorded Adhaan and reboot after confirmation. Check the setting, board order, Radio hours and audio output.
- [ ] In scheduled mode, verify the local start and stop times. During an allowed window, verify the Adhaan starts one minute after the first board’s prayer time and Radio resumes after playback.
- [ ] Verify a live Masjid broadcast takes priority when already online at the scheduled time or when it begins during the recording.
- [ ] Verify the first Jumuah replaces Dhuhr on Friday.
