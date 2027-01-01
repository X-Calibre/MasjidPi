#!/usr/bin/env bash
# Standalone runtime transaction format v2. Installed outside /opt/masjidframe
# so the boot recovery unit can run even if the runtime directory is absent.
# This file is also sourced by the verified standalone update script.

STANDALONE_RUNTIME_TX=/opt/.masjidframe-standalone-transaction
STANDALONE_RUNTIME=/opt/masjidframe
STANDALONE_SYSTEMD_DIR=/etc/systemd/system
STANDALONE_MAINTENANCE_LOCK=/run/lock/masjidframe-update.lock
STANDALONE_UNITS=(masjidframe.service masjidframe-display.service masjidframe-display-warmup.service masjidframe-display-monitor.service)

standalone_tx_error() {
    printf 'MasjidFrame standalone recovery: %s\n' "$*" >&2
}

standalone_tx_version() {
    local directory="$1" version
    [[ -d "$directory" && ! -L "$directory" && -f "$directory/VERSION" &&
       -x "$directory/bin/masjidframe" ]] || return 1
    version="$(<"$directory/VERSION")"
    [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$ ]] || return 1
    printf '%s\n' "$version"
}

standalone_tx_unit_state() {
    local unit="$1" state
    state="$(systemctl is-enabled "$unit" 2>/dev/null || true)"
    case "$state" in
        enabled|disabled|not-found) printf '%s\n' "$state" ;;
        "") # Not installed (older systemd may omit its state entirely).
            [[ ! -e "$STANDALONE_SYSTEMD_DIR/$unit" && ! -L "$STANDALONE_SYSTEMD_DIR/$unit" ]] || return 1
            printf 'not-found\n'
            ;;
        *) standalone_tx_error "Unsupported service enablement state for $unit: $state"; return 1 ;;
    esac
}

standalone_tx_preflight() {
    local unit file state
    [[ ! -e "$STANDALONE_RUNTIME_TX" && ! -L "$STANDALONE_RUNTIME_TX" ]] || {
        standalone_tx_error "An interrupted transaction must be recovered first."
        return 1
    }
    standalone_tx_version "$STANDALONE_RUNTIME" >/dev/null || return 1
    for unit in "${STANDALONE_UNITS[@]}"; do
        file="$STANDALONE_SYSTEMD_DIR/$unit"
        state="$(standalone_tx_unit_state "$unit")" || return 1
        if [[ -e "$file" || -L "$file" ]]; then
            [[ -f "$file" && ! -L "$file" && "$state" != not-found ]] || return 1
        else
            [[ "$state" == not-found ]] || return 1
        fi
        if [[ "$unit" == masjidframe.service && "$state" != enabled ]]; then
            standalone_tx_error "The existing backend service is not enabled."
            return 1
        fi
    done
}

standalone_tx_begin() {
    local target="$1" prepared="${STANDALONE_RUNTIME_TX}.prepare" unit state
    local previous
    standalone_tx_preflight || return 1
    previous="$(standalone_tx_version "$STANDALONE_RUNTIME")" || return 1
    [[ "$target" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && "$target" != "$previous" ]] || return 1

    # Only the .prepare directory can be abandoned before the transaction is
    # published. It never contains a runtime or any unique recovery data.
    rm -rf -- "$prepared" || return 1
    install -d -m 0700 "$prepared" "$prepared/units" || return 1
    printf '2\n' > "$prepared/format" || return 1
    printf '%s\n' "$previous" > "$prepared/previous-version" || return 1
    printf '%s\n' "$target" > "$prepared/target-version" || return 1
    for unit in "${STANDALONE_UNITS[@]}"; do
        state="$(standalone_tx_unit_state "$unit")" || return 1
        printf '%s\n' "$state" > "$prepared/units/$unit.state" || return 1
        if [[ "$state" != not-found ]]; then
            cp -p -- "$STANDALONE_SYSTEMD_DIR/$unit" "$prepared/units/$unit" || return 1
        fi
    done
    # Flush the complete snapshot before making the recovery marker visible.
    sync -f "$prepared" || return 1
    mv -T -- "$prepared" "$STANDALONE_RUNTIME_TX" || return 1
    sync -f "$(dirname "$STANDALONE_RUNTIME_TX")"
}

standalone_tx_finish() {
    local finished="${STANDALONE_RUNTIME_TX}.finished"
    # Once the validated runtime or restored previous runtime is durable,
    # atomically remove the active recovery marker before deleting its backup.
    sync -f "$STANDALONE_RUNTIME_TX" || return 1
    sync -f "$STANDALONE_SYSTEMD_DIR" || return 1
    rm -rf -- "$finished" || return 1
    mv -T -- "$STANDALONE_RUNTIME_TX" "$finished" || return 1
    sync -f "$(dirname "$STANDALONE_RUNTIME_TX")" || return 1
    # A power loss after the durable rename leaves harmless disposable files.
    rm -rf -- "$finished" || printf 'Could not remove finished standalone transaction.\n' >&2
}

standalone_tx_restore() {
    local tx="$STANDALONE_RUNTIME_TX" previous target current="" backup_version
    local unit state file temporary
    [[ -d "$tx" && ! -L "$tx" && -f "$tx/format" && "$(<"$tx/format")" == 2 ]] || return 1
    [[ -f "$tx/previous-version" && -f "$tx/target-version" ]] || return 1
    previous="$(<"$tx/previous-version")"
    target="$(<"$tx/target-version")"
    [[ "$previous" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$ &&
       "$target" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && "$previous" != "$target" ]] || return 1

    # Inspect the complete snapshot before moving anything. An absent backup
    # is safe only if the original version is already in its normal location.
    for unit in "${STANDALONE_UNITS[@]}"; do
        [[ -f "$tx/units/$unit.state" ]] || return 1
        state="$(<"$tx/units/$unit.state")"
        case "$state" in
            enabled|disabled) [[ -f "$tx/units/$unit" && ! -L "$tx/units/$unit" ]] || return 1 ;;
            not-found) ;;
            *) return 1 ;;
        esac
    done
    current="$(standalone_tx_version "$STANDALONE_RUNTIME" 2>/dev/null || true)"
    if [[ -e "$tx/previous-runtime" || -L "$tx/previous-runtime" ]]; then
        backup_version="$(standalone_tx_version "$tx/previous-runtime")" || return 1
        [[ "$backup_version" == "$previous" ]] || return 1
        if [[ -e "$STANDALONE_RUNTIME" || -L "$STANDALONE_RUNTIME" ]]; then
            [[ ! -e "$tx/interrupted-runtime" && ! -L "$tx/interrupted-runtime" ]] || return 1
            mv -T -- "$STANDALONE_RUNTIME" "$tx/interrupted-runtime" || return 1
            sync -f "$tx" || return 1
        fi
        mv -T -- "$tx/previous-runtime" "$STANDALONE_RUNTIME" || return 1
        sync -f "$STANDALONE_RUNTIME" || return 1
    elif [[ "$current" != "$previous" ]]; then
        standalone_tx_error "Previous runtime is missing; leaving the current runtime intact."
        return 1
    fi

    # Restore exact old unit files. The administrator's separate drop-ins and
    # application configuration are never written by this transaction.
    for unit in "${STANDALONE_UNITS[@]}"; do
        state="$(<"$tx/units/$unit.state")"
        file="$STANDALONE_SYSTEMD_DIR/$unit"
        if [[ "$state" == not-found ]]; then
            if [[ -e "$file" || -L "$file" ]]; then
                systemctl disable --no-reload "$unit" || return 1
                rm -f -- "$file" || return 1
            fi
        else
            temporary="$(mktemp "$STANDALONE_SYSTEMD_DIR/.masjidframe-unit.XXXXXX")" || return 1
            cp -p -- "$tx/units/$unit" "$temporary" || { rm -f -- "$temporary"; return 1; }
            mv -T -- "$temporary" "$file" || { rm -f -- "$temporary"; return 1; }
            if [[ "$state" == enabled ]]; then
                systemctl enable --no-reload "$unit" || return 1
            else
                systemctl disable --no-reload "$unit" || return 1
            fi
        fi
    done
    sync -f "$STANDALONE_SYSTEMD_DIR" || return 1
    systemctl daemon-reload || return 1
    standalone_tx_finish || return 1
    printf 'Recovered previous MasjidFrame runtime %s; OS packages have not been rolled back.\n' "$previous"
}

standalone_tx_stop_services() {
    local unit
    # Stop screen-related processes first without changing enablement.
    for unit in masjidframe-display-monitor.service masjidframe-display.service masjidframe-display-warmup.service masjidframe.service; do
        if [[ -f "$STANDALONE_SYSTEMD_DIR/$unit" ]] || systemctl is-active --quiet "$unit"; then
            systemctl stop "$unit" || return 1
        fi
    done
}

activate_standalone_update() {
    local expected="$1" previous
    previous="$(standalone_tx_version "$STANDALONE_RUNTIME")" || return 1
    [[ "$(standalone_tx_version "$UPDATE_STAGING")" == "$expected" ]] || return 1
    sync -f "$UPDATE_STAGING" || return 1
    standalone_tx_begin "$expected" || return 1

    if standalone_tx_stop_services &&
        mv -T -- "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/previous-runtime" &&
        sync -f "$STANDALONE_RUNTIME_TX" &&
        mv -T -- "$UPDATE_STAGING" "$STANDALONE_RUNTIME" &&
        sync -f "$STANDALONE_RUNTIME" &&
        install_service && install_component_services && start_service && run_selftest "$expected"; then
        standalone_tx_finish || return 1
        printf 'Standalone runtime %s installed and validated.\n' "$expected"
        return 0
    fi

    standalone_tx_error "Application update failed; restoring previous runtime and service definitions."
    if standalone_tx_stop_services && standalone_tx_restore &&
        STANDALONE_RESTORING=true start_service && STANDALONE_RESTORING=true run_selftest "$previous"; then
        printf 'Previous application runtime validated. Operating-system packages were not rolled back.\n'
    else
        standalone_tx_error "Automatic runtime recovery could not be validated. Inspect the recovery unit journal."
    fi
    return 1
}

standalone_recover_at_boot() {
    [[ "$EUID" == 0 ]] || return 1
    # No transaction: do not acquire the lock (the initial installer may
    # already hold it when starting the guard for the first time).
    [[ -e "$STANDALONE_RUNTIME_TX" || -L "$STANDALONE_RUNTIME_TX" ]] || return 0
    [[ ! -e /usr/local/sbin/masjidframe-ab && ! -e /usr/local/sbin/masjidframe-update ]] || return 1
    exec 9>"$STANDALONE_MAINTENANCE_LOCK"
    flock -n 9 || return 1
    # The systemd recovery unit is ordered before every runtime service. It
    # must not stop or start those dependent units from inside its boot job.
    standalone_tx_restore
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
    set -Eeuo pipefail
    case "${1:-}" in
        --format-version) printf '2\n' ;;
        --boot) standalone_recover_at_boot ;;
        *) standalone_tx_error "Expected --boot or --format-version."; exit 1 ;;
    esac
fi
