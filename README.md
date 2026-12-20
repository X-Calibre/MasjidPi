<img src="frontend/masjidframe-logo-horizontal.svg" width="300" alt="MasjidFrame">

# MasjidFrame

Listen to your masjid at home, see the next prayer time and follow community notices. When the masjid goes offline, MasjidFrame can resume your favourite Islamic radio station.

[Quick start (PDF)](docs/MasjidFrame-Quick-Start.pdf) · [Illustrated user guide](docs/USER_GUIDE.md) · [User manual (PDF)](docs/MasjidFrame-User-Manual.pdf) · [Stable downloads](https://github.com/X-Calibre/MasjidPi/releases/latest)

**Stable release** [v1.6.9](https://github.com/X-Calibre/MasjidPi/releases/tag/v1.6.9) · **In testing** [v1.7.0](docs/RELEASE_CANDIDATE_v1.7.0.md). The previews and manuals here show the upcoming version.

| Daily Times | Display & Audio | First-run setup |
|---|---|---|
| ![Daily Times](docs/images/user-guide/v1.7.0/daily.png) | ![Quick Settings](docs/images/user-guide/v1.7.0/quick.png) | ![Wi-Fi setup](docs/images/user-guide/v1.7.0/wifi.png) |

## Features

Install **Listen**, **Board** or both. With both enabled, you can display one masjid’s timetable and listen to another.

### Listen

- Choose an optional LiveMasjid stream during setup and save it to Favourites automatically
- Search LiveMasjid streams and save favourites
- Give the selected masjid immediate priority over Radio
- Resume Radio after a configurable delay or within a daily schedule
- Use scheduled, immediate or stopped Radio modes
- Set independent Masjid and Radio volumes
- Select MasjidFrame Built-In Audio or External Stereo Output on appliances; other installations retain their ALSA output choices
- Recover from audio-device interruptions
- Automatically select MasjidFrame Built-In Audio on first run when the supported built-in USB audio device is detected
- Restore saved settings and unattended playback after reboot

### Board

Use the upright Raspberry Pi Touch Display 2 or a landscape TV or monitor.

- Complete first-run setup on the attached touchscreen, including visible or hidden Wi-Fi networks
- Choose the initial location, time zone, and MasjidBoard without another computer
- Defer Board setup when the catalogue is unavailable and resume from Set up MasjidBoard
- Select and order up to three MasjidBoard Live masjids
- Show a separate Sunday or public holiday Dhuhr time when supplied and different from the usual time
- Show prayer times, next-event countdowns, Daily Times and detailed Friday Jumu'ah schedules
- Show supported announcements, programmes, funeral, Nikah, Eid, contribution and other community cards
- Show optional Daily Ayah, Hadith, Sunnah, Islamic Economic Indicators and Dua after Adhan
- Highlight the published Zawaal/Istiwaa interval
- Continue with last-known-good timetable data during temporary upstream outages
- Use ten colour themes, a top Quick Settings sheet and a bottom control sheet with Masjid, Radio, Theme, Network and System tabs
- Check enabled Daily Ayah, Hadith and Sunnah content with the normal notice refresh, usually every 30 minutes
- [Reset Settings](docs/USER_GUIDE.md#reset-settings) from the touchscreen or Web UI to run first-time setup again on a Raspberry Pi appliance

Content availability depends on what each upstream masjid publishes.

### Appliance updates

- Check for signed stable releases automatically, normally once a week, or use Check now
- Approve or postpone offered updates from the touchscreen or Web UI
- Install approved updates in the normal overnight window, with audio and Adhan protection
- On supported A/B appliance images, verify the new system after reboot and roll back automatically if the trial fails

See the [User Guide](docs/USER_GUIDE.md#update-the-appliance) for update timing and approval behaviour.

## Getting started

**Already have an appliance?** Power it on, join your Wi-Fi network and follow the touchscreen prompts. Swipe down for sound and brightness or up for the main controls. Open the address under **Network** on a phone on the same network for full settings.

**Building your own?** Choose the installation that matches your hardware.

| Hardware | Installation |
|---|---|
| Raspberry Pi 3 Model B with a spare 16 GB or larger microSD card | [Full appliance image](docs/INSTALL.md#raspberry-pi-3-ab-appliance-image) with two system slots and automatic rollback |
| Existing supported ARM64 or AMD64 Linux system | [Application installer](docs/INSTALL.md) with a choice of profiles |
| Original Pi Zero or Zero W | [ARMv6 Listen-only supplement](docs/INSTALL.md#armv6-raspberry-pi-listen-only) for v1.6.9, pending physical validation |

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

See the [Installation Guide](docs/INSTALL.md) for supported systems, installer behavior, updates and troubleshooting. Hardware compatibility and measured Raspberry Pi performance are documented in the [Hardware Guide](docs/HARDWARE.md).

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
