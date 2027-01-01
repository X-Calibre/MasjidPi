#!/usr/bin/env bash
# Executed only by the independent standalone worker from a verified release.
set -Eeuo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
source "$SCRIPT_DIR/common.sh"
source "$SCRIPT_DIR/os.sh"
source "$SCRIPT_DIR/components.sh"
source "$SCRIPT_DIR/packages.sh"
source "$SCRIPT_DIR/boot.sh"
source "$SCRIPT_DIR/runtime.sh"
source "$SCRIPT_DIR/standalone-display-install.sh"
source "$SCRIPT_DIR/service.sh"
source "$SCRIPT_DIR/selftest.sh"
source "$SCRIPT_DIR/update.sh"
source "$SCRIPT_DIR/preflight.sh"
source "$SCRIPT_DIR/standalone-runtime-transaction.sh"

SOURCE_MODE=false
RELEASE_DIR="$PROJECT_ROOT"
RELEASE_VERSION="${2:-}"

validate_web_update() {
    require_root
    preflight_install
    detect_os
    detect_arch

    [[ "$ARCH" == x86_64 || "$ARCH" == aarch64 ]] || die "Unsupported standalone architecture."
    [[ "$RELEASE_VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "Invalid approved release version."
    [[ -f "$INSTALL_DIR/VERSION" && -x "$INSTALL_DIR/bin/masjidframe" ]] || die "An existing packaged installation is required."
    [[ "$(<"$INSTALL_DIR/VERSION")" != *-image ]] || die "A/B appliances require the signed image updater."
    [[ ! -e /usr/local/sbin/masjidframe-ab && ! -e /usr/local/sbin/masjidframe-update &&
       ! -e /usr/share/masjidframe/update/masjidframe-update.pub ]] || die "A/B appliance markers detected."
    ! mountpoint -q /persistent || die "Persistent appliance partition detected."
    [[ ! -e "$UPDATE_MARKER" && ! -e "$UPDATE_BACKUP" ]] || die "An interrupted runtime update requires recovery before continuing."
    [[ -x /usr/local/sbin/masjidframe-standalone-recover &&
       "$(/usr/local/sbin/masjidframe-standalone-recover --format-version)" == 2 ]] ||
        die "Standalone recovery guard is missing or incompatible."
    systemctl is-active --quiet masjidframe-standalone-recovery.service ||
        die "Standalone recovery guard is not active."
    standalone_tx_preflight || die "Standalone runtime recovery preflight failed."

    [[ "$(<"$RELEASE_DIR/VERSION")" == "$RELEASE_VERSION" &&
       -x "$RELEASE_DIR/masjidframe" ]] || die "Verified application package is incomplete or has the wrong version."
    [[ -f "$RELEASE_DIR/frontend/index.html" &&
       -f "$SCRIPT_DIR/masjidframe.service" ]] || die "Verified application runtime is incomplete."

    # Preserve components. A headless Board is valid; its monitor owns
    # the local renderer and detects connection changes.
    load_existing_components || die "Existing MasjidFrame component profile is missing or invalid."
    if $INSTALL_BOARD; then
        [[ -f "$SCRIPT_DIR/masjidboard-display.sh" &&
           -f "$SCRIPT_DIR/masjidframe-display.service" &&
           -f "$SCRIPT_DIR/standalone-display-monitor.sh" &&
           -f "$SCRIPT_DIR/masjidframe-display-monitor.service" ]] || die "Verified Board display runtime is incomplete."
        if is_raspberry_pi_board; then
            [[ -f "$SCRIPT_DIR/masjidboard-warmup.sh" &&
               -f "$SCRIPT_DIR/masjidframe-display-warmup.service" ]] || die "Verified Board warm-up runtime is incomplete."
        fi
    fi

    # This mode does not write components.env, including on rollback.
    PREVIOUS_COMPONENT_PROFILE=""
}

run_os_stage() {
    local boot_was_readonly=false
    if is_raspberry_pi && mountpoint -q "$BOOT_FIRMWARE_DIR" &&
        findmnt -n -o OPTIONS --mountpoint "$BOOT_FIRMWARE_DIR" | tr ',' '\n' | grep -qx ro; then
        boot_was_readonly=true
    fi

    local status=0
    upgrade_standalone_os || status=$?
    if [[ "$status" == 0 ]]; then
        install_packages standalone-update || status=$?
        local audit
        if ! audit="$(dpkg --audit)" || [[ -n "$audit" ]]; then
            error "Package database requires attention after dependency installation: $audit"
            status=1
        fi
    fi

    # Existing Raspberry Pi APT hooks may temporarily unlock /boot/firmware.
    # Restore its former protection even on an ordinary package-manager error.
    if $boot_was_readonly; then
        sync -f "$BOOT_FIRMWARE_DIR" || status=1
        mount -o remount,ro "$BOOT_FIRMWARE_DIR" || status=1
    fi
    return "$status"
}

main() {
    [[ $# == 2 ]] || die "Usage: standalone-update.sh {preflight|os|application} VERSION"
    validate_web_update
    case "$1" in
        preflight) success "Standalone upgrade preflight passed." ;;
        os) run_os_stage ;;
        application)
            trap cleanup_update EXIT
            prepare_update
            activate_standalone_update "$RELEASE_VERSION"
            ;;
        *) die "Unknown standalone worker stage." ;;
    esac
}

main "$@"
