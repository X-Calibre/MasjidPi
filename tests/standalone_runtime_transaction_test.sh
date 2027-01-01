#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
source "$ROOT/scripts/standalone-runtime-transaction.sh"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

STANDALONE_RUNTIME_TX="$TMP/transaction"
STANDALONE_RUNTIME="$TMP/runtime"
STANDALONE_SYSTEMD_DIR="$TMP/systemd"
UPDATE_STAGING="$TMP/staging"
STATE="$TMP/unit-states"
SETTINGS="$TMP/settings"
SELFTEST_NEW=true

systemctl() {
    local action="$1" unit
    shift
    case "$action" in
        is-enabled)
            unit="$1"
            if [[ -f "$STATE/$unit" ]]; then
                cat "$STATE/$unit"
            else
                printf 'not-found\n'
                return 1
            fi
            ;;
        enable|disable)
            unit="${*: -1}"
            if [[ "$action" == enable ]]; then
                printf 'enabled\n' > "$STATE/$unit"
            else
                printf 'disabled\n' > "$STATE/$unit"
            fi
            ;;
        daemon-reload|stop) : ;;
        is-active) return 1 ;;
        *) printf 'Unexpected systemctl invocation: %s\n' "$action" >&2; return 1 ;;
    esac
}

make_runtime() {
    mkdir -p "$1/bin"
    printf '%s\n' "$2" > "$1/VERSION"
    printf 'runtime %s\n' "$2" > "$1/bin/masjidframe"
    chmod +x "$1/bin/masjidframe"
}

reset_fixture() {
    rm -rf "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX"         "${STANDALONE_RUNTIME_TX}.finished" "${STANDALONE_RUNTIME_TX}.prepare"         "$UPDATE_STAGING" "$STANDALONE_SYSTEMD_DIR" "$STATE"
    mkdir -p "$STANDALONE_SYSTEMD_DIR" "$STATE"
    make_runtime "$STANDALONE_RUNTIME" v1.7.2
    make_runtime "$UPDATE_STAGING" v1.7.3
    printf 'old main unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe.service"
    printf 'old display unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display.service"
    printf 'enabled\n' > "$STATE/masjidframe.service"
    printf 'disabled\n' > "$STATE/masjidframe-display.service"
    printf 'favourites and configuration\n' > "$SETTINGS"
}

assert_recovered() {
    [[ "$(standalone_tx_version "$STANDALONE_RUNTIME")" == v1.7.2 ]]
    [[ "$(<"$STANDALONE_SYSTEMD_DIR/masjidframe.service")" == "old main unit" ]]
    [[ "$(<"$STANDALONE_SYSTEMD_DIR/masjidframe-display.service")" == "old display unit" ]]
    [[ "$(<"$STATE/masjidframe-display.service")" == disabled ]]
    [[ ! -e "$STANDALONE_SYSTEMD_DIR/masjidframe-display-monitor.service" ]]
    [[ "$(<"$SETTINGS")" == "favourites and configuration" ]]
    [[ ! -e "$STANDALONE_RUNTIME_TX" ]]
}

# Power loss before either rename: only a durable recovery snapshot exists.
reset_fixture
standalone_tx_begin v1.7.3
standalone_tx_restore
assert_recovered

# Power loss with no runtime at the official path.
reset_fixture
standalone_tx_begin v1.7.3
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/previous-runtime"
standalone_tx_restore
assert_recovered

# Power loss after publishing the new runtime and service definitions.
reset_fixture
standalone_tx_begin v1.7.3
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/previous-runtime"
mv "$UPDATE_STAGING" "$STANDALONE_RUNTIME"
printf 'new main unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe.service"
printf 'new display unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display.service"
printf 'enabled\n' > "$STATE/masjidframe-display.service"
printf 'new monitor unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display-monitor.service"
printf 'enabled\n' > "$STATE/masjidframe-display-monitor.service"
standalone_tx_restore
assert_recovered

# The next release must preserve a previously installed monitor and its
# enablement, not roll back to unconditional display auto-start.
reset_fixture
printf 'old monitor unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display-monitor.service"
printf 'enabled\n' > "$STATE/masjidframe-display-monitor.service"
standalone_tx_begin v1.7.3
printf 'changed monitor unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display-monitor.service"
printf 'disabled\n' > "$STATE/masjidframe-display-monitor.service"
standalone_tx_restore
[[ "$(<"$STANDALONE_SYSTEMD_DIR/masjidframe-display-monitor.service")" == "old monitor unit" ]]
[[ "$(<"$STATE/masjidframe-display-monitor.service")" == enabled ]]

# Interrupted recovery after quarantine, then after restoration of the backup.
reset_fixture
standalone_tx_begin v1.7.3
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/previous-runtime"
mv "$UPDATE_STAGING" "$STANDALONE_RUNTIME"
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/interrupted-runtime"
standalone_tx_restore
assert_recovered

reset_fixture
standalone_tx_begin v1.7.3
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/previous-runtime"
mv "$UPDATE_STAGING" "$STANDALONE_RUNTIME"
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/interrupted-runtime"
mv "$STANDALONE_RUNTIME_TX/previous-runtime" "$STANDALONE_RUNTIME"
standalone_tx_restore
assert_recovered

# A committed transaction must not be rolled back even if cleanup was
# interrupted immediately after the transaction marker was renamed.
reset_fixture
standalone_tx_begin v1.7.3
mv "$STANDALONE_RUNTIME" "$STANDALONE_RUNTIME_TX/previous-runtime"
mv "$UPDATE_STAGING" "$STANDALONE_RUNTIME"
mv "$STANDALONE_RUNTIME_TX" "${STANDALONE_RUNTIME_TX}.finished"
[[ ! -e "$STANDALONE_RUNTIME_TX" ]]
[[ "$(standalone_tx_version "$STANDALONE_RUNTIME")" == v1.7.3 ]]

# Do not destroy a current runtime when the sole backup is missing.
reset_fixture
standalone_tx_begin v1.7.3
rm -rf "$STANDALONE_RUNTIME"
mv "$UPDATE_STAGING" "$STANDALONE_RUNTIME"
if standalone_tx_restore; then exit 1; fi
[[ "$(standalone_tx_version "$STANDALONE_RUNTIME")" == v1.7.3 ]]
[[ -d "$STANDALONE_RUNTIME_TX" ]]

install_service() { printf 'new main unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe.service"; }
install_component_services() {
    printf 'new display unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display.service"
    printf 'disabled\n' > "$STATE/masjidframe-display.service"
    printf 'new monitor unit\n' > "$STANDALONE_SYSTEMD_DIR/masjidframe-display-monitor.service"
    printf 'enabled\n' > "$STATE/masjidframe-display-monitor.service"
}
start_service() { :; }
run_selftest() { [[ "$1" == v1.7.2 ]] || $SELFTEST_NEW; }

reset_fixture
activate_standalone_update v1.7.3
[[ "$(standalone_tx_version "$STANDALONE_RUNTIME")" == v1.7.3 ]]
[[ ! -e "$STANDALONE_RUNTIME_TX" ]]
[[ "$(<"$STATE/masjidframe-display-monitor.service")" == enabled ]]
[[ "$(<"$STATE/masjidframe-display.service")" == disabled ]]

reset_fixture
SELFTEST_NEW=false
if activate_standalone_update v1.7.3; then exit 1; fi
assert_recovered

printf '[PASS] Standalone runtime transaction survives interruption, restores old units and commits safely\n'
