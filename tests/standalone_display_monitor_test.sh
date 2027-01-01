#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
source "$ROOT/scripts/standalone-display-monitor.sh"

DRM_ROOT="$TMP/drm"
DISPLAY_HEALTH_DIR="$TMP/health"
mkdir -p "$DRM_ROOT" "$DISPLAY_HEALTH_DIR"
STATE="$TMP/state"
RESTARTS="$TMP/restarts"
CALLS="$TMP/calls"
printf 'inactive\n' > "$STATE"
printf '0\n' > "$RESTARTS"
: > "$CALLS"

systemctl() {
    local action="$1"
    shift
    case "$action" in
        show)
            printf 'ActiveState=%s\nNRestarts=%s\n' "$(<"$STATE")" "$(<"$RESTARTS")"
            ;;
        is-active)
            [[ "${*: -1}" == "$MONITOR_UNIT" || "${*: -1}" == masjidframe || "$(<"$STATE")" == active ]]
            ;;
        start)
            printf 'start %s\n' "${*: -1}" >> "$CALLS"
            if [[ "${*: -1}" == "$DISPLAY_UNIT" ]]; then
                printf 'active\n' > "$STATE"
            fi
            ;;
        stop)
            printf 'stop %s\n' "${*: -1}" >> "$CALLS"
            printf 'inactive\n' > "$STATE"
            ;;
        reset-failed)
            printf 'reset-failed %s\n' "${*: -1}" >> "$CALLS"
            printf 'inactive\n' > "$STATE"
            ;;
        *) printf '%s %s\n' "$action" "$*" >> "$CALLS" ;;
    esac
}

connector() {
    mkdir -p "$DRM_ROOT/$1"
    printf '%s\n' "$2" > "$DRM_ROOT/$1/status"
}

ticks() {
    local i
    for ((i=0; i<$1; i++)); do display_monitor_tick; done
}

display_monitor_init
[[ "$(display_connection)" == disconnected ]]
ticks 3
display_monitor_health
[[ ! -s "$CALLS" ]]

# Board remains available without graphics (including no DRM connectors).
connector card0-HDMI-A-1 disconnected
connector card0-HDMI-A-2 unknown
[[ "$(display_connection)" == disconnected ]]
ticks 3
[[ ! -s "$CALLS" ]]
display_monitor_health

# A connected connector wins over an indeterminate/disconnected one.
connector card0-HDMI-A-1 connected
ticks 1
[[ ! -s "$CALLS" ]]
ticks 1
[[ "$(<"$CALLS")" == 'start masjidframe-display.service' ]]
if display_monitor_health; then exit 1; fi
ticks "$CONNECTED_HEALTH_SAMPLES"
display_monitor_health

# Connecting a second screen or briefly disconnecting one does not restart.
connector card0-HDMI-A-2 connected
connector card0-HDMI-A-1 disconnected
ticks 3
[[ "$(wc -l < "$CALLS")" == 1 ]]
connector card0-HDMI-A-2 disconnected
ticks 1
connector card0-HDMI-A-2 connected
ticks 3
[[ "$(wc -l < "$CALLS")" == 1 ]]

# A failed status read is not a disconnection: preserve the display
# until a definitive sample is available, and do not confirm health.
rm "$DRM_ROOT/card0-HDMI-A-2/status"
mkdir "$DRM_ROOT/card0-HDMI-A-2/status"
ticks 3
[[ "$(wc -l < "$CALLS")" == 1 ]]
if display_monitor_health; then exit 1; fi
rmdir "$DRM_ROOT/card0-HDMI-A-2/status"

# Unplugging every screen stops the renderer exactly once; hotplug starts it.
connector card0-HDMI-A-2 unknown
ticks 4
[[ "$(tail -1 "$CALLS")" == 'stop masjidframe-display.service' ]]
display_monitor_health
ticks 5
[[ "$(wc -l < "$CALLS")" == 2 ]]
connector card0-HDMI-A-1 connected
ticks 2
[[ "$(tail -1 "$CALLS")" == 'start masjidframe-display.service' ]]
ticks "$CONNECTED_HEALTH_SAMPLES"
display_monitor_health

# Connected-screen health cannot pass simply because a crash-looping unit
# happens to be active on each check; its restart count must be stable.
for ((n=1; n<=10; n++)); do
    printf '%s\n' "$n" > "$RESTARTS"
    display_monitor_tick
    if display_monitor_health; then exit 1; fi
done
ticks "$CONNECTED_HEALTH_SAMPLES"
display_monitor_health

# Retrying terminal failures is rate-limited, not an every-poll restart storm.
printf 'failed\n' > "$STATE"
last_start=-$START_RETRY_SECONDS
ticks 1
[[ "$(tail -2 "$CALLS")" == $'reset-failed masjidframe-display.service\nstart masjidframe-display.service' ]]
before="$(wc -l < "$CALLS")"
printf 'failed\n' > "$STATE"
ticks 5
[[ "$(wc -l < "$CALLS")" == "$before" ]]
if display_monitor_health; then exit 1; fi

# Once disconnected, terminal failures are cleared and no local unit runs.
connector card0-HDMI-A-1 disconnected
ticks 4
display_monitor_health
[[ "$(tail -1 "$CALLS")" == 'reset-failed masjidframe-display.service' ]]

printf '[PASS] Standalone display detector handles headless boot, unknown status, multiple connectors, debounce, hotplug and unstable display health\n'

# Mock the installer to validate display ownership and appliance isolation.
source "$ROOT/scripts/standalone-display-install.sh"
INSTALL_DIR="$TMP/runtime"
DISPLAY_SYSTEMD_DIR="$TMP/systemd"
mkdir -p "$INSTALL_DIR/bin" "$DISPLAY_SYSTEMD_DIR"
printf 'v1.7.3\n' > "$INSTALL_DIR/VERSION"
touch "$DISPLAY_SYSTEMD_DIR/masjidframe-display.service" "$DISPLAY_SYSTEMD_DIR/masjidframe-display-warmup.service"
success() { :; }
mountpoint() { return 1; }
: > "$CALLS"
standalone_display_allowed
install_standalone_display_monitor "$ROOT/scripts"
standalone_display_monitor_installed
grep -Fxq 'enable masjidframe-display-monitor.service' "$CALLS"
grep -Fxq 'disable --now masjidframe-display.service' "$CALLS"
grep -Fxq 'disable --now masjidframe-display-warmup.service' "$CALLS"
if grep -Fxq 'enable masjidframe-display.service' "$CALLS"; then exit 1; fi

# The existing installer start and validation path requires the Board API
# and the monitor, rather than an active local renderer when headless.
source "$ROOT/scripts/service.sh"
source "$ROOT/scripts/selftest.sh"
INSTALL_LISTEN=false
INSTALL_BOARD=true
info() { :; }
error() { printf '%s\n' "$*" >&2; }
warn() { :; }
journalctl() { :; }
is_raspberry_pi() { return 1; }
sleep() { :; }
curl() {
    printf 'curl %s\n' "${*: -1}" >> "$CALLS"
    if [[ "${*: -1}" == */api/version ]]; then
        printf '{"version":"v1.7.3"}\n'
    fi
}
cat > "$INSTALL_DIR/bin/masjidframe-display-monitor" <<'MONITOR'
#!/usr/bin/env bash
[[ "$1" == --health ]] || exit 1
printf 'No display connected; local display service is stopped.\n'
MONITOR
chmod +x "$INSTALL_DIR/bin/masjidframe-display-monitor"
: > "$CALLS"
start_service
run_selftest v1.7.3
grep -Fxq 'start masjidframe-display-monitor.service' "$CALLS"
grep -Fxq 'curl http://localhost:8080/api/masjidboard/status' "$CALLS"
if grep -Fxq 'start masjidframe-display.service' "$CALLS"; then exit 1; fi
if grep -Fxq 'restart masjidframe-display.service' "$CALLS"; then exit 1; fi

: > "$CALLS"
stop_standalone_display
[[ "$(head -1 "$CALLS")" == 'stop masjidframe-display-monitor.service' ]]
remove_standalone_display_monitor
[[ ! -e "$DISPLAY_SYSTEMD_DIR/masjidframe-display-monitor.service" ]]
[[ ! -e "$INSTALL_DIR/bin/masjidframe-display-monitor" ]]

# An image marker excludes the appliance even without other A/B files.
printf 'v1.7.3-image\n' > "$INSTALL_DIR/VERSION"
: > "$CALLS"
if standalone_display_allowed; then exit 1; fi
stop_standalone_display
remove_standalone_display_monitor
[[ ! -s "$CALLS" ]]
printf '[PASS] Monitor owns only standalone display services and is removed with Board; appliance display is unchanged\n'
