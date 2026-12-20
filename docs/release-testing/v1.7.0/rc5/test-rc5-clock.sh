#!/bin/bash
# Run interactively on the confirmed RC5 Pi. No persistent unit changes.
set -euo pipefail
fail() { echo "STOP: $*" >&2; exit 1; }
[[ $EUID == 0 && -t 0 ]] || fail "Run with sudo in an interactive terminal"
mode=${1:-}
[[ $mode == retry || $mode == continue ]] || fail "Choose retry or continue"
base=http://127.0.0.1:8080
app=/opt/masjidframe
unit=masjidframe-clock-test
marker=/run/systemd/timesync
get() { curl -fsS --max-time 3 "$base/api/$1"; }
[[ $(get version | jq -r .version) == v1.7.0-rc.5-image ]] || fail "Expected RC5"
masjidframe-ab machine-status | grep -x 'upgrade_available=0' || fail "Not a confirmed boot"
[[ -f $marker/synchronized && ! -e /var/lib/masjidframe/reset-pending ]] || fail "Check time sync or pending reset"
for service in masjidframe masjidframe-display; do systemctl is-active --quiet "$service" || fail "$service inactive"; done
[[ -f /var/lib/masjidframe/catalogue.json ]] || fail "No stream catalogue"
dir=/run/masjidframe-clock-simulation
mkdir -m 700 "$dir" || fail "Test directory already exists. Check for another test or reboot."
cleanup() {
    trap - EXIT INT TERM HUP
    set +e
    systemctl stop masjidframe-display
    systemctl stop "$unit.service" 2>/dev/null
    systemctl start masjidframe
    systemctl start masjidframe-display
    rm -rf --one-file-system -- "$dir"
    echo "Normal services requested. Check the dashboard."
    systemctl is-active masjidframe masjidframe-display
}
trap cleanup EXIT
trap 'exit 1' INT TERM HUP
mkdir "$dir/data" "$dir/clock"
cp /var/lib/masjidframe/catalogue.json "$dir/data/"
systemctl stop masjidframe-display masjidframe
systemd-run --unit="$unit" --collect --property=Type=exec \
    --property=WorkingDirectory="$app" --property=RuntimeDirectory=masjidframe \
    --property=EnvironmentFile=/etc/masjidframe/components.env \
    --setenv=MASJIDFRAME_HOME="$app" --setenv=MASJIDFRAME_APPLIANCE_UPDATES=disabled \
    --property="BindPaths=$dir/data:/var/lib/masjidframe" \
    --property="BindReadOnlyPaths=$dir/clock:$marker" \
    "$app/bin/masjidframe"
for _ in {1..30}; do
    if get setup/clock 2>/dev/null | jq -e '.synchronized == false' >/dev/null; then break; fi
    sleep 1
done
get setup/clock | jq -e '.synchronized == false' >/dev/null || fail "Clock isolation failed"
[[ -f $marker/synchronized ]] || fail "Real clock marker unavailable"
redirect=$(curl -sS --max-time 4 -o /dev/null -w '%{redirect_url}' "$base/appliance")
[[ $redirect == *setup.html*step=location* ]] || fail "Expected location wizard, got $redirect"
systemctl start masjidframe-display
echo "Simulated clock pending. Wait for the 30-second timeout on the touchscreen."
if [[ $mode == retry ]]; then
    echo "Tap Retry once and wait for the SECOND timeout."
    read -r -p "At the second timeout press Enter here to simulate sync. "
    touch "$dir/clock/synchronized"
    get setup/clock | jq -e '.synchronized == true' >/dev/null || fail "Sync signal failed"
    echo "Now tap Retry again. Expect location selection without another timeout."
else
    echo "Tap Continue Anyway at the first timeout. Expect location selection."
fi
read -r -p "Stop at the country list. Press Enter here to restore the dashboard. "
get setup/clock | jq .
get masjidboard/hierarchy | jq '{countries: (.countries | length)}'
