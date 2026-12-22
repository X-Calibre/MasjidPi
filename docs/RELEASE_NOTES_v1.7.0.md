# MasjidFrame v1.7.0

Choose which masjid to hear during setup, switch speakers from the touchscreen and start over with Reset Settings. This release also improves prayer time readability and update reliability.

## What’s new

- **Choose a masjid to listen to during setup.** Search by name or town and tap **Save and listen**. Your choice is added to Favourites, even if the masjid is offline. You can listen to a different masjid from the one whose timetable you display, or tap **Set up later**. [#127](https://github.com/X-Calibre/MasjidPi/issues/127)
- **Switch speakers on the touchscreen.** Swipe down and choose **MasjidFrame Built-In Audio** or **External Stereo Output**. A tick shows which output is active. MasjidFrame remembers your choice after a restart. [#128](https://github.com/X-Calibre/MasjidPi/issues/128)
- **Start over with Reset Settings.** Open **System → Reset Settings** on the touchscreen or your phone. Hold for five seconds to confirm, or release early to cancel. This permanently clears saved Wi-Fi networks and passwords, favourites, schedules and personal settings. The installed software stays in place. Finish setup on the touchscreen. [#125](https://github.com/X-Calibre/MasjidPi/issues/125)

## Other improvements

- The welcome screen now shows the MasjidFrame logo. After Wi-Fi connects, MasjidFrame checks the time before looking up nearby masjids. If the clock takes longer than 30 seconds, choose **Retry** or **Continue Anyway**. [#129](https://github.com/X-Calibre/MasjidPi/issues/129)
- Daily Times gives Dhuhr more room. A separate Sunday or public holiday time appears when the masjid provides one that differs from the usual times. [#124](https://github.com/X-Calibre/MasjidPi/issues/124)
- Fixed a timing issue that could delay the start of a broadcast. Updated the software libraries used by MasjidFrame.
- Improved display recovery during upgrades, including on older devices originally set up as MasjidPi. MasjidFrame checks that the display stays running before accepting an update.

## Updating from v1.6.9

Open **Updates → Check now** and follow the prompts when the update is offered. After upgrading, you’ll find updates under **System**. Your saved settings and favourites carry over. You do not need to reset your device.

**Leave the power connected.** The screen may briefly go blank and the device may restart twice. Allow at least ten minutes after the final restart for the checks to finish. If the checks fail, the device can return to its previous software.

[Quick start (PDF)](https://github.com/X-Calibre/MasjidPi/blob/v1.7.0/docs/MasjidFrame-Quick-Start.pdf) · [User manual (PDF)](https://github.com/X-Calibre/MasjidPi/blob/v1.7.0/docs/MasjidFrame-User-Manual.pdf) · [Full changelog](https://github.com/X-Calibre/MasjidPi/compare/v1.6.9...v1.7.0)
