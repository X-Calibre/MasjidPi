#!/usr/bin/env bash
# Temporary Pi 3B application trial. No installer, slot switch or service enablement.
set -Eeuo pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
umask 077
base=v1.6.9-image
rc=v1.7.0-rc.2
pkg=masjidframe-$rc-linux-arm64
digest=0e4c587cb0b5c93cb6dd42121d93800ec662814d5ddf43df7371bf5a10da98ff
dir=/run/masjidframe-rc2-test
data=/var/lib/masjidframe
unit=masjidframe-rc2.service
archive="$(dirname "$(realpath "$0")")/$pkg.tar.gz"
fail() { echo "STOP: $*" >&2; exit 1; }
api() { curl --noproxy '*' --max-time 4 -fsS "http://127.0.0.1:8080/api/$1"; }
version() { api version | jq -er .version; }
wait_version() {
    for i in {1..30}; do
        if [[ $(version 2>/dev/null) == "$1" ]]; then return 0; fi
        sleep 1
    done
    echo "Could not confirm $1 on port 8080." >&2
    return 1
}
stable() {
    local ab
    ab=$(masjidframe-ab machine-status) || return 1
    for line in running_slot=a active_slot=a upgrade_available=0; do
        grep -Fxq "$line" <<<"$ab" || return 1
    done
}
restore() {
    echo "Returning to installed software..."
    systemctl stop masjidframe-display || return 1
    systemctl stop "$unit" 2>/dev/null || true
    if systemctl is-active --quiet "$unit"; then return 1; fi
    systemctl start masjidframe || return 1
    systemctl start masjidframe-display || return 1
    wait_version "$base" || return 1
    systemctl is-active --quiet masjidframe-display || return 1
    echo "Restored $base."
}
[[ $EUID == 0 ]] || fail "Use sudo bash test-rc2-v2.sh check, start, status or stop."
exec 8>/run/masjidframe-rc2-test.lock
flock -n 8 || fail "Another trial command is running."
case ${1:-check} in
    status)
        version
        systemctl is-active masjidframe "$unit" masjidframe-display || true
        exit 0 ;;
    stop)
        [[ -f "$dir/trial" ]] || fail "No trial marker. Check status."
        restore || fail "Reboot to restore the installed services."
        rm -rf --one-file-system -- "$dir"
        exit 0 ;;
    check|start) ;;
    *) fail "Use check, start, status or stop." ;;
esac
[[ $(uname -m) == aarch64 ]] && grep -aq 'Raspberry Pi 3 Model B Rev 1.2' /proc/device-tree/model || fail "Unexpected Pi model or architecture."
[[ ! -e "$dir" ]] || fail "Trial directory exists. Check status or reboot."
[[ $(findmnt -n -o SOURCE /) == /dev/mmcblk0p2 ]] || fail "Unexpected root partition."
[[ $(findmnt -n -o SOURCE /persistent) == /dev/mmcblk0p4 ]] && mountpoint -q "$data" || fail "Unexpected persistent storage."
[[ $(findmnt -n -o FSTYPE -T /run) == tmpfs ]] || fail "/run must be temporary."
for svc in masjidframe masjidframe-display; do
    systemctl is-enabled --quiet "$svc" && systemctl is-active --quiet "$svc" || fail "$svc must be enabled and active."
done
[[ $(version) == "$base" && $(/opt/masjidframe/bin/masjidframe --version) == "$base" ]] || fail "Expected $base."
[[ ! -e "$data/reset-pending" ]] || fail "Reset pending."
stable || fail "Unexpected slot or pending trial."
api update/status | jq -e '(.installation.status // "") as $s | (["installing","reboot_pending","probation"] | index($s)) == null' >/dev/null || fail "Update active or status unknown."
[[ -f "$archive" ]] || fail "Put $pkg.tar.gz next to this script."
[[ $(sha256sum "$archive" | cut -d' ' -f1) == "$digest" ]] || fail "RC2 checksum failed."
# Reserve space for extraction and temporary state, excluding update downloads.
size=$(du -sk --exclude=update-downloads "$data" | cut -f1)
(( size < 65536 )) || fail "App state exceeds 64 MiB. Review before copying."
(( $(df -Pk /run | awk 'END{print $4}') > size + 65536 )) || fail "Insufficient /run space."
(( $(awk '/MemAvailable:/{print $2}' /proc/meminfo) > size + 196608 )) || fail "Insufficient available memory."
echo "Preflight passed: $base, slot A, RC2 checksum OK, app data ${size} KiB."
[[ ${1:-check} == start ]] || exit 0
mkdir -m 700 "$dir"
binary=""
undo() {
    local result=$?
    trap - EXIT
    if [[ -n "$binary" ]]; then rm -f -- "$binary"; fi
    if [[ -f "$dir/trial" ]]; then
        restore || { echo "Recovery incomplete. Reboot the Pi." >&2; exit 1; }
    fi
    rm -rf --one-file-system -- "$dir"
    exit "$result"
}
trap undo EXIT
trap 'exit 1' HUP INT TERM
cp "$archive" "$dir/package.tgz"
[[ $(sha256sum "$dir/package.tgz" | cut -d' ' -f1) == "$digest" ]] || fail "Staged archive mismatch."
tar --no-same-owner -xzf "$dir/package.tgz" -C "$dir" --strip-components=1 "$pkg/masjidframe" "$pkg/frontend"
rm "$dir/package.tgz"
# /run can be mounted noexec. Stage only the verified executable on the
# installed application's filesystem. Unlink it once the trial process starts.
(( $(df -Pk /opt | awk 'END{print $4}') > 32768 )) || fail "Insufficient space in /opt."
binary=$(mktemp /opt/.masjidframe-rc2.XXXXXXXX)
cat "$dir/masjidframe" > "$binary"
chmod 700 "$binary"
cmp "$dir/masjidframe" "$binary"
rm "$dir/masjidframe"
[[ $("$binary" --version) == "$rc" ]] || fail "Cannot execute verified RC2 binary from /opt."
exec 9>/run/lock/masjidframe-update.lock
flock -n 9 || fail "Installer busy."
stable || fail "Slot status changed."
touch "$dir/trial"
systemctl stop masjidframe-display
systemctl stop masjidframe
stable || fail "Slot status changed."
mkdir "$dir/state"
rsync -a --exclude=/update-downloads/ "$data/" "$dir/state/"
[[ ! -e "$dir/state/reset-pending" ]] || fail "Reset pending."
systemd-run --unit="$unit" --collect --property=Type=exec \
    --property=RuntimeDirectory=masjidframe \
    --property=WorkingDirectory="$dir" \
    --property=EnvironmentFile=/etc/masjidframe/components.env \
    --setenv=MASJIDFRAME_HOME="$dir" \
    --setenv=MASJIDFRAME_APPLIANCE_UPDATES=disabled \
    --property="BindPaths=$dir/state:$data" \
    --property=ReadOnlyPaths=/persistent \
    "$binary"
wait_version "$rc"
rm -f -- "$binary"
binary=""
pid=$(systemctl show --value -p MainPID "$unit")
[[ $pid -gt 1 && "$dir/state" -ef "/proc/$pid/root$data" && ! "$data" -ef "/proc/$pid/root$data" ]] || fail "App data isolation check failed."
api system/reset | jq -e '.supported == false' >/dev/null || fail "Reset is not disabled."
[[ $(curl --noproxy '*' -sS --max-time 5 -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/api/update/status) == 503 ]] || fail "Update service is not disabled."
systemctl start masjidframe-display
sleep 3
systemctl is-active --quiet masjidframe-display
[[ $(version) == "$rc" ]] || fail "RC2 not responding."
trap - EXIT HUP INT TERM
echo "RC2 active. Test display and audio only. Avoid network and time-zone changes."
echo "To restore v1.6.9-image, reboot or use: sudo bash test-rc2-v2.sh stop"
