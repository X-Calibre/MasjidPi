# MasjidFrame v1.7.3 — release validation record

Status: development, not a published release. Draft PR #140 contains the
implementation. The hardware target remains Raspberry Pi 3 Model B **v1.2**.
Do not infer a passed hardware test from CI or from results on released v1.7.2.

## Release scope

| Issue | Development status | Remaining evidence |
|---|---|---|
| #133 | Install Now, standalone transaction/OS update, guarded reboot and recovery implemented | Actual archives accepted by updater, disposable AMD64 and ARM64 standalone upgrade/recovery, Pi 3 signed A/B regression |
| #134 | Standalone display monitor implemented without new installer prompts | Real headless and connected-display boot, hotplug, upgrade and recovery |
| #131 | Radio endpoint failover, retry and opt-in reference detection implemented | Pi 3 resource and playback checks with controlled fixtures; maintainer-signed catalogue; Cii fingerprint/independent source unavailable |
| #141 | MQTT outage handling and optional HTTP fallback implemented | Pi 3 playback and recovery; provider approval required before enabling HTTP fallback |

Bluetooth has been abandoned. Do not include Bluetooth dependencies,
services or test scripts. Wi-Fi reconnect troubleshooting was concluded on
v1.7.2 and is not a feature change for this release.

## 1. Automated preflight

- [ ] Latest commit passes full GitHub CI including race tests, shell and UI tests.
- [ ] CI builds the actual ARM64, AMD64 and ARMv6 archives using the same
  packager as the release workflow. It checks SHA256SUMS, validates actual
  ARM64 and AMD64 archives with the production standalone extractor (version,
  architecture, permissions, structure and bounded size), and checks the
  native binary's reported version. The test uses a local `v0.0.1` fixture,
  never a tag or published release.
- [ ] Confirm the production standalone route remains disabled until the
  real-host acceptance criteria pass.
- [ ] Confirm LiveMasjid HTTP fallback remains off by default and no automated
  validation targets LiveMasjid.

The actual-package check can be repeated on the development machine in a
clean checkout (it replaces the local `dist/` build output):

```bash
bash .github/scripts/build-release-packages.sh v0.0.1
(cd dist && sha256sum -c SHA256SUMS)
ROOT="$(pwd)"
(
    cd backend
    MASJIDFRAME_TEST_RELEASE_DIR="$ROOT/dist" \
    MASJIDFRAME_TEST_RELEASE_VERSION=v0.0.1 \
        go test ./internal/updates -run '^TestBuiltStandaloneReleaseArchives$' -count=1 -v
)
```

This verifies package compatibility, not release authenticity or an actual
systemd/APT transaction. The stable release workflow also runs the same
extractor check before publication. RC packages are not stable auto-update
offers and are not run through that stable-only extractor.

## 2. Raspberry Pi 3B v1.2 appliance baseline

Use the spare SD card for candidate testing; retain a bootable confirmed
v1.7.2 card. No additional Pi or Ethernet connection is assumed. Back up
candidate-card state before an upgrade; ensure Wi-Fi is connected and that
local display interaction is available if SSH is unavailable. Do not copy
Wi-Fi passwords, private signing keys or raw credential-containing config files
into an acceptance record.

Run the following read-only checks on the test appliance at baseline, after
candidate installation, after automatic confirmation, and after a normal
reboot. Do not reboot a pending A/B trial just to collect this output:

```bash
echo "========== VERSION / HARDWARE =========="
cat /opt/masjidframe/VERSION
tr -d '\0' </proc/device-tree/model; echo
uname -a
curl -fsS http://127.0.0.1:8080/api/version; echo

echo "========== SLOT / UPTIME =========="
sudo masjidframe-ab status
uptime
findmnt /
findmnt /persistent

echo "========== SERVICES AND RESOURCES =========="
systemctl show masjidframe.service masjidframe-display.service \
    -p Id -p ActiveState -p SubState -p NRestarts
systemctl --failed --no-pager
free -m
df -h / /persistent /boot/firmware
vcgencmd measure_temp
vcgencmd get_throttled

echo "========== TIME AND AUDIO =========="
timedatectl show -p Timezone -p NTPSynchronized
aplay -l
curl -fsS http://127.0.0.1:8080/api/listen/status |
    python3 -m json.tool
```

Review the output before sharing. Listen status can identify selected
sources; redact any private details or custom stream URLs.

- [ ] Confirm expected hardware, baseline version, healthy services, time zone
  and preferred audio output; record board order, favourites, selected sources,
  volumes, schedule and recorded Adhaan setting for comparison.

## 3. Signed Pi 3 candidate and upgrade

Only after development preflight passes, use the existing clean-checkout
image/bundle workflow documented in [appliance-image/README.md](../../../appliance-image/README.md)
on the release build/signing machine. Record exact candidate commit, version,
image checksum and bundle signature verification. Never substitute the standalone
archive for the signed Pi 3 image; never disclose or upload the private signing
key. Do not publish a stable release to make it testable.

- [ ] Verify the fresh image and signed bundle provenance and checksums.
- [ ] Upgrade the expendable v1.7.2 card using the supported signed update path.
  Stable-only automatic discovery does not offer a prerelease; use the
  documented manually staged signed RC process for the initial candidate.
- [ ] Wait for automatic ten-minute confirmation. Confirm running, active and
  rollback slots agree; upgrade_available=0 and bootcount=0. Confirm the UI
  ends probation and that the service is healthy with no unexpected restarts.
- [ ] Confirm selected components, identity, audio device, favourites, board
  order, radio settings, timezone and Adhaan settings survive. Reboot once
  after confirmation and verify persistence.
- [ ] Test fresh candidate boot on the spare card after retaining recovery
  media. Test failed trial rollback as a separate, controlled operation
  only when an expendable card and recovery media are available.
- [ ] Test Install Now and normal scheduling on a candidate whose updater
  contains the new code, with an approved, verified newer test release in a
  controlled environment. An upgrade initiated by released v1.7.2 does not
  demonstrate the new Install Now implementation. Do not override production
  release selection or approval policy to force the test.

## 4. Pi 3 Listen regression (#131 and #141)

- [ ] Normal radio playback through the existing selected USB output; verify
  schedule boundaries and volume settings, stop/play, and source switching.
- [ ] Reproduce radio endpoint failure/recovery and a known reference repeat
  using **local** controlled test feeds. Verify recognition only with an
  enrolled test signature, no false match on silence or nonmatching speech,
  healthy alternate selection, offline status on both UIs, bounded retry,
  and cancellation on stop/source switch.
- [ ] Confirm an active masjid takes priority over radio or recorded Adhaan,
  and confirmed masjid stop preserves the configured radio resume delay.
- [ ] In a local MQTT fixture test, verify unknown vs confirmed offline,
  cold start, stale status invalidation, ongoing healthy masjid retention,
  radio continuity, and automatic reconnection.
- [ ] Check CPU/RAM, temperature, no throttling, and uninterrupted playback
  during representative tests and a 24-hour soak. Record actual evidence.
- [ ] After provider connectivity is restored, validate real Takbeer Audio
  playing via fresh received MQTT status (not direct HTTP probing).
- [ ] Only after LiveMasjid approval, validate the explicitly enabled
  consolidated HTTP fallback and return to MQTT. Test rate-limit/suspension,
  malformed responses and expiry using local fixtures, not provider traffic.
  Do not remove a hold to bypass a restriction.
- [ ] Review authenticated catalogue publication procedure. A real Cii
  reference and independent alternate endpoint are still unavailable;
  leave Cii unenrolled rather than infer its announcement from timings.

## 5. Standalone validation (#133 and #134)

Use disposable snapshot-backed AMD64 Linux VM and ARM64 standalone test
installation (the same Pi 3B may be used later with separate SD media).
Do not change the production A/B installation, enable support for Pi 4 as a
new appliance target, or run destructive OS/rollback tests on the deployed
card. Use the existing component selection and no new display settings.

A controlled end-to-end standalone test route must be prepared before
enabling the production capability. The production application currently
rejects standalone in-app updates; a stable-shaped CI fixture is not a
production release and must not be made discoverable. A test-only route must
exercise the real worker, archive verification and approval policy using
controlled release metadata without weakening production trust.

- [ ] Run verified archive preparation and independent worker with a real
  authenticated APT transaction on the disposable installation. Verify
  progress during backend restart, no package removals, local configuration
  preservation, correct final application version and duplicate rejection.
- [ ] Test failed verification, missing recovery helper, repository refresh or
  package-manager lock failure, OS-stage failure and application rollback.
- [ ] Test interrupted activation recovery and unexpected power loss only in
  disposable media/VM snapshots. Distinguish application rollback from OS
  failure; do not claim APT was rolled back.
- [ ] Test kernel/package reboot requirement and post-reboot validation.
- [ ] Test Listen-only, Board-only and combined profiles. Board must work on
  the Web UI without a display; verify monitor detection, hotplug, debounce,
  reconnect, connected upgrade, manually disabled display on old standalone
  upgrade and renderer crash-loop rejection. Verify settings/favourites
  survive. Listen-only must not install a monitor.
- [ ] Only after real-host evidence review, decide on production standalone
  support enablement and rerun the complete validation suite.

## Sign-off

Record per-test date, candidate commit/version, platform, result and sanitized
evidence. Keep issues open while their outstanding acceptance criteria are
unverified. Do not merge PR #140 or publish stable v1.7.3 until the maintainer
has reviewed remaining release blockers and hardware results.
