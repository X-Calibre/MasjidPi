# MasjidFrame v1.7.0-rc.6 • Pi 3 Model B

Internal candidate for unattended upgrades from v1.6.9. RC5 rejected the original MasjidPi banner before it could prepare the GPU changes. RC6 recognises both stock banner names and preserves the original command. It rejects other changes and duplicate dispatchers. A failed preparation requests a reboot only while the same two-attempt trial remains armed. If trial state is inconsistent, inspect it before intervening.

## Establish the starting state

Leave the repaired RC5 card available for stability testing. Use a separate card. An ordinary fresh v1.6.9 image may already have the MasjidFrame banner. Prefer a pre-repair backup for the legacy case. If unavailable, reproduce the original selector on a disposable test card and record the test as a simulation.

Run these read-only checks before installing.

```bash
curl -fsS http://127.0.0.1:8080/api/version
sudo masjidframe-ab machine-status
sudo fw_printenv boot_selected_slot scriptaddr fdt_addr_r
sudo fw_printenv mf_dt_a mf_dt_b
sudo sha256sum /boot/firmware/{,slots/a/}bcm2710-rpi-3-b.dtb
curl -fsS http://127.0.0.1:8080/api/favourites
```

For the legacy case, require confirmed A, no pending update, empty or absent hooks and a selector beginning with `echo Booting MasjidPi system`. Both checksums must match the reviewed legacy tree in `appliance-image/u-boot/pi3-slot-tree.sh`. A selector starting with `if env exists` already has the dispatcher.

## Acceptance

1. Verify the image checksum and signed bundle against the trusted appliance key. Confirm version and source commit. Plan the update and check that the target is inactive B.
2. Install and reboot once. Allow the migration to trigger its own reboot. Do not run the RC5 repair script or manually confirm. Check that B reaches its second trial with a working dashboard, touchscreen and audio. Verify the live GPU identifier is `brcm,bcm2835-v3d`, the driver is `vc4_v3d` and the shared DTB remains unchanged.
3. After probation verify confirmed B, zero boot counter, no pending upgrade, zero display restarts and retained settings. Reboot normally and check the dispatcher occurs exactly once.
4. Repeat from the stock MasjidFrame baseline. On a separate trial stop the display service during second-boot probation. Verify automatic recovery to confirmed A, the legacy GPU binding, working touch and retained favourites.
5. Smoke-test a fresh RC6 image using the [RC5 setup checklist](RELEASE_CANDIDATE_v1.7.0-rc.5.md). Record versions, elapsed times, display behaviour and any failed services. Run extended playback before stable promotion.

Use `sudo journalctl -b -u masjidframe-ab-confirm -o short-monotonic --no-pager` to check probation. If an unexpected selector is reported, retain the complete boot command for diagnosis.
