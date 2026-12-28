<img src="frontend/masjidframe-logo-horizontal.svg" width="300" alt="MasjidFrame">

# MasjidFrame

Listen to your masjid at home, see the next prayer time and follow community notices. When the masjid goes offline, MasjidFrame can resume your favourite Islamic radio station.

[Quick start (PDF)](docs/MasjidFrame-Quick-Start.pdf) · [Illustrated user guide](docs/USER_GUIDE.md) · [User manual (PDF)](docs/MasjidFrame-User-Manual.pdf) · [Stable downloads](https://github.com/X-Calibre/MasjidPi/releases/latest)

**v1.7.2** · [Recorded Adhaan and clearer reminders](docs/RELEASE_NOTES_v1.7.2.md) · [Hardware validation](docs/RELEASE_CANDIDATE_v1.7.2-rc.2.md)

**v1.7.1** · [Posters and Islamic reminders](docs/RELEASE_NOTES_v1.7.1.md) · [Hardware validation](docs/RELEASE_CANDIDATE_v1.7.1-rc.2.md)

**v1.7.0** · [Release notes](docs/RELEASE_NOTES_v1.7.0.md) · [Hardware validation](docs/RELEASE_CANDIDATE_v1.7.0.md) · [Latest published release](https://github.com/X-Calibre/MasjidPi/releases/latest)

| Daily Times | Display & Audio | First-run setup |
|---|---|---|
| ![Daily Times](docs/images/user-guide/v1.7.1/daily.png) | ![Quick Settings](docs/images/user-guide/v1.7.1/quick.png) | ![Wi-Fi setup](docs/images/user-guide/v1.7.0/wifi.png) |

### New in v1.7.1

| Community poster | Islamic reminder | Board → Display |
|---|---|---|
| <img src="docs/images/user-guide/v1.7.1/poster.png" width="220" alt="Example community breakfast poster"> | <img src="docs/images/user-guide/v1.7.1/reminder.png" width="220" alt="New month Dua with translation"> | <img src="docs/images/user-guide/v1.7.1/controls.png" width="220" alt="Three independent display switches"> |

These examples use sample settings and a fictional event. [Explore posters](docs/USER_GUIDE.md#view-posters) or [learn when reminders appear](docs/USER_GUIDE.md#islamic-reminders).

## Features

Install **Listen**, **Board** or both. With both enabled, you can display one masjid’s timetable and listen to another.

### Listen

- Choose an optional LiveMasjid stream during setup and save it to Favourites automatically
- Search LiveMasjid streams and save favourites
- Play a recorded Adhaan from the first Board timetable when Listening is on
- Give the selected masjid immediate priority over Radio
- Resume Radio after a configurable delay or within a daily schedule
- Use scheduled, immediate or stopped Radio modes
- Set independent Masjid and Radio volumes
- Select MasjidFrame Built-In Audio or External Stereo Output on your MasjidFrame device
- Recover from audio-device interruptions
- Use built-in audio by default when available
- Restore saved settings and unattended playback after reboot

### Board

View prayer times and notices on the MasjidFrame touchscreen.

- Complete first-run setup on the attached touchscreen, including visible or hidden Wi-Fi networks
- Choose the initial location, time zone, and MasjidBoard without another computer
- Defer Board setup when the catalogue is unavailable and resume from Set up MasjidBoard
- Select and order up to three MasjidBoard Live masjids
- Show a separate Sunday or public holiday Dhuhr time when supplied and different from the usual time
- Show prayer times, next-event countdowns, Daily Times and detailed Friday Jumu'ah schedules
- Show supported announcements, programmes, funeral, Nikah, Eid, contribution and other community cards
- View masjid and community posters. Tap to open, double-tap or pinch to zoom, then drag to read the details.
- Hide individual posters and restore them using thumbnail previews under **Board → Display → Hidden posters**.
- Tap the centred navigation dots to choose a card.
- Read 26 Islamic reminders from MasjidBoard Live on relevant dates and at selected times, with Arabic lettering, translations and references where available.
- Choose masjid posters, community posters and Islamic reminders independently under **Board → Display**.
- Show optional Daily Ayah, Hadith, Sunnah, Islamic Economic Indicators and Dua after Adhan
- Highlight the published Zawaal/Istiwaa interval
- Continue with last-known-good timetable data during temporary upstream outages
- Use ten colour themes, a top Quick Settings sheet and a bottom control sheet with Masjid, Radio, Theme, Network and System tabs
- Check enabled Daily Ayah, Hadith and Sunnah content with the normal notice refresh, usually every 30 minutes
- [Reset Settings](docs/USER_GUIDE.md#reset-settings) from the touchscreen or Web UI to run first-time setup again on your MasjidFrame device

Content availability depends on what each upstream masjid publishes.

### Device updates

- Check for signed stable releases automatically, normally once a week, or use Check now
- Approve or postpone offered updates from the touchscreen or Web UI
- Install approved updates in the normal overnight window, with audio and Adhan protection
- On supported A/B appliance images, verify the new system after reboot and roll back automatically if the trial fails

See the [User Guide](docs/USER_GUIDE.md#update-your-masjidframe) for update timing and approval behaviour.

## Getting started

**Already have a MasjidFrame device?** Power it on, join your Wi-Fi network and follow the touchscreen prompts. Swipe down for sound and brightness or up for the main controls. Open the address under **Network** on a phone on the same network for full settings.

**Building your own?** Choose the installation that matches your hardware.

| Hardware | Installation |
|---|---|
| Compatible MasjidFrame device with a spare 16 GB or larger microSD card | [Full appliance image](docs/INSTALL.md#masjidframe-device-image) with two system slots and automatic rollback |
| Existing supported ARM64 or AMD64 Linux system | [Application installer](docs/INSTALL.md) with a choice of profiles |
| Supported older ARMv6 devices | [ARMv6 Listen-only package](docs/INSTALL.md#armv6-listen-only) for v1.7.0, pending physical validation |

See the [hardware guide](docs/HARDWARE.md) for display, audio and platform compatibility.

For installation on an existing supported Linux system, install the latest stable application release:

```bash
curl -fsSL https://raw.githubusercontent.com/X-Calibre/MasjidPi/main/scripts/install-latest.sh | sudo bash
```

The installer prompts for one of three profiles:

1. Listen
2. Board
3. Listen + Board

After installation, open the configuration interface from another device on the same network:

```text
http://<masjidframe-ip-address>:8080
```

See the [Installation Guide](docs/INSTALL.md) for supported systems, installer behavior, updates and troubleshooting. Hardware compatibility and measured performance are documented in the [Hardware Guide](docs/HARDWARE.md).

## Documentation

- [User Guide](docs/USER_GUIDE.md) — illustrated appliance setup, touch controls, Listen, Radio, Board, updates and troubleshooting
- [Installation Guide](docs/INSTALL.md) — installation, updates and component profiles
- [Hardware Guide](docs/HARDWARE.md) — supported platforms and measured performance
- [Roadmap](ROADMAP.md) — current priorities and future work
- [MasjidBoard technical documentation](docs/MasjidBoard/README.md)
- [SD-card write policy](docs/SD_CARD_WRITE_POLICY.md)

## Development

MasjidFrame uses a Go backend and a browser-based frontend.

Run the automated tests:

```bash
make test
```

For source-based development installation:

```bash
git clone https://github.com/X-Calibre/MasjidPi.git MasjidFrame
cd MasjidFrame
sudo ./scripts/install.sh --source
```

Contributions are described in [CONTRIBUTING.md](CONTRIBUTING.md).

## Releases

See [GitHub Releases](https://github.com/X-Calibre/MasjidPi/releases) for signed appliance updates, images, application packages and release notes.

## Data sources and acknowledgements

MasjidFrame was inspired by the [eBilal project](https://github.com/Muslims-in-IT/ebilal).

MasjidFrame uses [LiveMasjid](https://www.livemasjid.com/) for live masjid streams, [MasjidBoard Live](https://masjidboardlive.com/) for timetable and community data, and [Jamiatul Ulama South Africa](https://www.jamiatsa.org/category/islamic-economic-indicators/) for optional Islamic Economic Indicators.

MasjidFrame is independent and is not affiliated with or endorsed by those projects or services.

## Licence

MasjidFrame is licensed under the [GNU Affero General Public License v3.0](LICENSE).
