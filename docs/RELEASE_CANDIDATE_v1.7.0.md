# MasjidFrame v1.7.0 acceptance record

**RC6 hardware and stability checks passed. Stable artifacts require separate verification.** The latest candidate tested on the Raspberry Pi 3 Model B is RC6, commit `8bc38003533ae3cd67facaca8316658ca363e10b`. The signed update and the fresh image are separate delivery paths.

## Evidence by candidate

| Candidate | Result and scope |
|---|---|
| [RC1](RELEASE_CANDIDATE_v1.7.0-rc.1.md) | Combined the five feature changes for testing. |
| [RC2](RELEASE_CANDIDATE_v1.7.0-rc.2.md) | Application trials on v1.6.9 verified the larger Dhuhr row, output switching and reset from both interfaces after UI refinements. |
| [RC3](RELEASE_CANDIDATE_v1.7.0-rc.3.md) | Fresh setup saved the selected stream. On upgrade, the old live GPU compatible string left V3D unbound and Cog crashed. Rollback restored the display and settings. |
| [RC4](RELEASE_CANDIDATE_v1.7.0-rc.4.md) | Slot-specific device-tree adaptation restored the display on upgrade with a MasjidFrame selector. First-run Board selection could still fail before time synchronised. |
| [RC5](RELEASE_CANDIDATE_v1.7.0-rc.5.md) | Clock synchronisation preceded successful Board setup. Simulated timeout, retry and continue paths passed. Reset, skip and reboot checks passed. The older MasjidPi selector required manual repair, so unattended migration failed. |
| [RC6](RELEASE_CANDIDATE_v1.7.0-rc.6.md) | Fresh installation passed. Signed upgrades from v1.6.9 passed with the factory selector and a reproduced legacy selector. A deliberately unrecognised selector trial returned to confirmed v1.6.9 with favourites intact. |

## RC6 upgrade observations

The signed bundle passed manifest, payload and decompressed filesystem verification. Both selector paths reached slot B with the correct live GPU property (`brcm,bcm2835-v3d`), bound VC4 V3D driver and unchanged shared DTB. All three favourites survived. Both trials confirmed automatically after ten minutes with zero reported application and display restarts. The legacy test also verified a subsequent reboot and return to slot A.

## Stability and recovery

The first run ended at a reboot during power and internet outages. Its 397 samples over 6.60 hours had no flags. The tester confirmed automatic recovery of display, touch, network, timetables, audio, saved choices and clock without intervention.

The replacement run on a fresh RC6 installation completed on 22 December 2026 at 07:50:39 SAST. The monitor reported an unchanged A/B state.

| Check | Result |
|---|---|
| Duration and samples | 86,400 seconds, 1,441 samples, zero flags, zero gaps over 90 seconds |
| Application and display | Zero restarts and zero failed services reported |
| Available memory | 610 MiB initially, 543 MiB minimum, 561 MiB at completion |
| Temperature | 77.9 °C peak, 58.0 °C at completion, no throttling reported |
| Playback | 720 playing and 721 idle samples |
| Clock | Synchronised throughout sampling |

Playback state measures player activity. It cannot distinguish live programming from a station’s recorded offline message. The interrupted run is separate from the completed 24 hours.

## Test coverage limits

The RC6 rejection test exercised an unrecognised boot selector. The separate display-stop trial in the RC6 plan was exercised on RC4. A repeat on RC6 and a normal reboot after confirmation on the factory-selector path are not recorded here. The 24-hour run uses a fresh installation.

## Before publication

- [x] Review the [24-hour monitor](release-testing/v1.7.0/rc6/rc6-stability.sh) results and confirm automatic recovery.
- [ ] Review PR checks and merge after stability sign-off.
- [ ] Verify final version strings, stable packages, image checksum, signed update and release notes against the release commit. Keep private signing material on the signing host.
