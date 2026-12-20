# MasjidFrame v1.7.0 acceptance record

**Pending stability review and release sign-off.** The latest candidate tested on the Raspberry Pi 3 Model B is RC6, commit `8bc38003533ae3cd67facaca8316658ca363e10b`. The signed update and the fresh image are separate delivery paths. v1.6.9 remains the published stable version.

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

## Test coverage limits

The RC6 rejection test exercised an unrecognised boot selector. The separate display-stop trial in the RC6 plan was exercised on RC4. A repeat on RC6 and a normal reboot after confirmation on the factory-selector path are not recorded here. The 24-hour run uses a fresh installation.

## Before publication

- [ ] Review the [24-hour run](release-testing/v1.7.0/rc6/rc6-stability.sh) for elapsed time, sample gaps, flags, service restarts, memory, temperature, throttling and playback. Record the result here. A playing state alone cannot establish that a station is live.
- [ ] Review PR checks and merge after stability sign-off.
- [ ] Verify final version strings, stable packages, image checksum, signed update and release notes against the release commit. Keep private signing material on the signing host.
