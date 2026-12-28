# MasjidFrame v1.7.2-rc.2 validation

RC2 includes the recorded Adhaan and scheduled Radio time zone changes from RC1. It also restores the MasjidBoard Live wording and honorifics, updates Arabic line breaks, and centres the body text of the reminders, daily readings and Dua after Adhaan.

- [x] The temporary preview from 381f6bd passed visual review on MasjidFrame-3 in light and dark themes. The review covered 26 reminders, the Dua after Adhaan and all three daily cards.
- [x] The Pi 3 image from 407bfcf passed checksum verification. The recording and six card assets matched the source in both slots. The signed update and all four artifact checksums passed.
- [x] MasjidFrame-3 upgraded from RC1 on slot B to RC2 on slot A. Automatic confirmation completed at 638.32 seconds of uptime.
- [x] The saved settings, board order, six favourites and audio selection matched RC1 after confirmation and a normal reboot. Slot A remained confirmed. Both services were active with zero restarts and no failed units. The installed MP3 and six card assets passed both checks.
- [ ] Check the installed card layouts, including the Arabic text and the separate Ashura advice.
- [x] Radio Islam International started automatically at 08:00 SAST on 28 December 2026 while Masjid Taqwa was offline.
- [x] On 28 December 2026, MasjidFrame selected the recording at 12:31:00 SAST, one minute after Masjid us Salaam’s listed Dhuhr time. Playback ran from 12:31:01 to 12:34:25. Scheduled Radio resumed at 12:34:29.
- Live Masjid priority during a broadcast was deferred unless an issue arises. Masjid Taqwa stayed offline throughout the Dhuhr test.

The RC1 Fajr test on 28 December 2026 used Masjid us Salaam’s 04:25 timetable with Masjid Taqwa offline. The recording started at 04:26:02 SAST and ended at 04:29:26. Radio remained silent outside its scheduled hours.
