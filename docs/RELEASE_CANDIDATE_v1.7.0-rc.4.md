# MasjidFrame v1.7.0-rc.4 on Raspberry Pi 3 Model B

Internal hardware candidate. Keep v1.6.9 as the stable release.

## Why this build exists

On a fresh RC3 card, changing only the GPU identifier to the legacy value prevented the V3D driver from binding. Cog crashed repeatedly while the backlight stayed on. Restoring the RC3 device tree restored the display.

RC4 preserves the firmware's live tree, including touchscreen overlays. For the reviewed v1.6.9 to RC4 transition, U-Boot reads the selected slot's GPU identifier and applies that identifier and the matching GPIO interrupt list to a RAM copy. The shared DTB stays unchanged. The selector and per-slot commands persist in the redundant U-Boot environment. This supports only the reviewed Pi 3 device trees. Review any new DTB before changing the hash checks.

## Hardware acceptance

1. Keep the original working card offline. Flash the spare with stock v1.6.9. Record settings, shared DTB checksum, boot environment and slot A status.
2. Verify, plan and install the signed RC4 bundle using the v1.6.9 updater. Confirm B is armed with A as rollback. Reboot once and allow the first trial to prepare the slot and restart automatically. The panel may briefly stay blank. Do not manually confirm.
3. On the second trial check that the live GPU reports `brcm,bcm2835-v3d`, driver `vc4_v3d` is bound, and the shared DTB checksum is unchanged. Verify touch, dashboard, saved settings and both audio outputs individually.
4. Wait for ten minutes of stable Cog operation. Check `sudo masjidframe-ab machine-status` for running and active B, upgrade_available=0 and bootcount=0. Reboot and repeat the display checks.
5. In a separate trial from stock v1.6.9 on the spare, stop the display service during second-boot probation. Verify automatic rollback to A, a working display and retained settings. If migration rejects an unknown tree or boot environment, capture the confirmation journal. The trial remains unconfirmed and may need a manual reboot.
6. Test a fresh RC4 image and repeat the [RC3 feature checks](RELEASE_CANDIDATE_v1.7.0-rc.3.md) using the RC4 version. Check that setup adds the chosen stream to favourites.

The process checks cannot verify actual pixels or touch response. Record those observations separately.
