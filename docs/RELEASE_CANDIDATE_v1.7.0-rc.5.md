# MasjidFrame v1.7.0-rc.5 hardware checklist

Use the spare Raspberry Pi 3 card for these tests. Record the installed version and the selected masjid and audio stream. Keep the original working card separate.

## First boot

1. Flash the verified RC5 image. Join Wi-Fi promptly, before the first clock sync. Confirm the wizard shows “Preparing MasjidFrame” and advances automatically when time synchronises. A prompt sync can make this screen very brief.
2. Check the order of events using the monotonic journal below. Confirm that the country list loads without skipping Board setup. Select a location, masjid and audio stream. Verify the saved favourite and reboot.
3. Repeat on a fresh boot using a test network without NTP. After 30 seconds, check Retry and Continue Anyway. Restore NTP and verify recovery without repeating Wi-Fi setup. The synchronisation marker lasts for the current boot. Reset Settings alone may leave the clock correct.
4. Test a temporary MasjidBoard outage. Expect retries after 2, 5 and 10 seconds. After exhaustion, check manual retry and Set up Board later. Verify location choices survive a failed catalogue lookup.
5. Repeat the [A/B checks](RELEASE_CANDIDATE_v1.7.0-rc.4.md), including the upgrade from stock v1.6.9. Check touchscreen, audio switching, reset from both interfaces and extended playback.

```sh
curl -fsS http://127.0.0.1:8080/api/setup/clock
curl -fsS http://127.0.0.1:8080/api/favourites
sudo journalctl -b -o short-monotonic -u systemd-timesyncd -u masjidframe --no-pager
sudo masjidframe-ab machine-status
systemctl show masjidframe-display -p ActiveState -p NRestarts
```

The clock endpoint reports whether systemd-timesyncd has synchronised this boot. Continuing without sync keeps certificate verification enabled. Scheduled location and update workers wait for DNS and a network route to their respective hosts, allowing another 30 seconds for clock sync before attempting work.
