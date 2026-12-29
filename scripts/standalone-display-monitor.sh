#!/usr/bin/env bash
# Standalone Board only: debounce DRM hotplug and manage the local renderer.
# The backend and Board web interface are independent of the renderer.
set -Eeuo pipefail

DRM_ROOT="${MASJIDFRAME_DRM_SYSFS_ROOT:-/sys/class/drm}"
DISPLAY_HEALTH_DIR="${MASJIDFRAME_DISPLAY_HEALTH_DIR:-/run/masjidframe-display-monitor}"
DISPLAY_UNIT=masjidframe-display.service
MONITOR_UNIT=masjidframe-display-monitor.service
POLL_SECONDS=2
DEBOUNCE_SAMPLES=2
CONNECTED_HEALTH_SAMPLES=5
START_RETRY_SECONDS=60

display_connection() {
    local status value unknown=false
    # No DRM class or connectors is normal in a headless virtual machine.
    # DRM "unknown" is not a positive connection indication. A failed read
    # is different: preserve the last state until a reliable sample returns.
    for status in "$DRM_ROOT"/card*-*/status; do
        [[ -e "$status" || -L "$status" ]] || continue
        if ! value="$(cat "$status" 2>/dev/null)"; then
            unknown=true
            continue
        fi
        case "$value" in
            connected) printf 'connected\n'; return 0 ;;
            disconnected|unknown) ;;
            *) unknown=true ;;
        esac
    done
    if $unknown; then
        printf 'unknown\n'
    else
        printf 'disconnected\n'
    fi
}

display_snapshot() {
    local output key value active="" restarts=""
    output="$(systemctl show --property=ActiveState --property=NRestarts "$DISPLAY_UNIT")" || return 1
    while IFS='=' read -r key value; do
        case "$key" in
            ActiveState) active="$value" ;;
            NRestarts) restarts="$value" ;;
        esac
    done <<< "$output"
    [[ -n "$active" && "$restarts" =~ ^[0-9]+$ ]] || return 1
    printf '%s:%s\n' "$active" "$restarts"
}

display_invalidate_health() {
    rm -f -- "$DISPLAY_HEALTH_DIR/health"
    healthy_signature=""
    healthy_samples=0
}

display_monitor_init() {
    candidate=""
    candidate_samples=0
    desired=""
    healthy_signature=""
    healthy_samples=0
    last_start=-$START_RETRY_SECONDS
    display_invalidate_health
}

display_monitor_tick() {
    local connection snapshot active signature required
    connection="$(display_connection)"
    if [[ "$connection" != "$candidate" ]]; then
        candidate="$connection"
        candidate_samples=1
        display_invalidate_health
    elif ((candidate_samples < DEBOUNCE_SAMPLES)); then
        candidate_samples=$((candidate_samples + 1))
    fi
    if [[ "$connection" == unknown ]] || ((candidate_samples < DEBOUNCE_SAMPLES)); then
        return 0
    fi
    if [[ "$connection" != "$desired" ]]; then
        desired="$connection"
        last_start=-$START_RETRY_SECONDS
        printf 'Display connection: %s\n' "$desired"
    fi
    if ! snapshot="$(display_snapshot)"; then
        display_invalidate_health
        return 0
    fi
    active="${snapshot%%:*}"
    case "$desired:$active" in
        connected:active|disconnected:inactive)
            signature="$desired:$snapshot"
            required=$DEBOUNCE_SAMPLES
            [[ "$desired" != connected ]] || required=$CONNECTED_HEALTH_SAMPLES
            if [[ "$healthy_signature" != "$signature" ]]; then
                display_invalidate_health
                healthy_signature="$signature"
            fi
            if ((healthy_samples < required)); then
                healthy_samples=$((healthy_samples + 1))
            fi
            if ((healthy_samples >= required)) && [[ ! -f "$DISPLAY_HEALTH_DIR/health" ]]; then
                printf '%s\n' "$signature" > "$DISPLAY_HEALTH_DIR/.health"
                mv -f -- "$DISPLAY_HEALTH_DIR/.health" "$DISPLAY_HEALTH_DIR/health"
            fi
            ;;
        connected:inactive|connected:failed)
            display_invalidate_health
            # systemd handles ordinary crashes. Rate-limit new start requests
            # after a terminal failure; a new connection permits a fresh try.
            if ((SECONDS - last_start >= START_RETRY_SECONDS)); then
                last_start=$SECONDS
                if [[ "$active" == failed ]]; then
                    systemctl reset-failed "$DISPLAY_UNIT" || return 0
                fi
                systemctl start --no-block "$DISPLAY_UNIT" || true
            fi
            ;;
        disconnected:failed)
            display_invalidate_health
            systemctl reset-failed "$DISPLAY_UNIT" || true
            ;;
        disconnected:deactivating)
            display_invalidate_health
            ;;
        disconnected:*)
            display_invalidate_health
            systemctl stop --no-block "$DISPLAY_UNIT" || true
            ;;
        *)
            display_invalidate_health
            ;;
    esac
}

display_monitor_health() {
    local connection snapshot recorded
    systemctl is-active --quiet "$MONITOR_UNIT" || {
        printf 'Display monitor is not running.\n' >&2
        return 1
    }
    connection="$(display_connection)"
    snapshot="$(display_snapshot)" || return 1
    recorded="$(cat "$DISPLAY_HEALTH_DIR/health" 2>/dev/null || true)"
    if [[ "$recorded" == "$connection:$snapshot" ]]; then
        case "$recorded" in
            connected:active:*) printf 'Connected display service is stable.\n'; return 0 ;;
            disconnected:inactive:*) printf 'No display connected; local display service is stopped.\n'; return 0 ;;
        esac
    fi
    printf 'Display connection or service is not yet stable (%s, %s).\n' "$connection" "$snapshot" >&2
    return 1
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
    case "${1:-}" in
        --connection) display_connection ;;
        --health) display_monitor_health ;;
        --monitor)
            [[ -d "$DISPLAY_HEALTH_DIR" ]] || exit 1
            display_monitor_init
            while true; do
                display_monitor_tick
                sleep "$POLL_SECONDS"
            done
            ;;
        *) printf 'Expected --monitor, --connection or --health.\n' >&2; exit 2 ;;
    esac
fi
