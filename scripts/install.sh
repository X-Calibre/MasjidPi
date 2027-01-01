#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

source "$SCRIPT_DIR/common.sh"
source "$SCRIPT_DIR/os.sh"
source "$SCRIPT_DIR/version.sh"
source "$SCRIPT_DIR/components.sh"
source "$SCRIPT_DIR/packages.sh"
source "$SCRIPT_DIR/network.sh"
source "$SCRIPT_DIR/boot.sh"
source "$SCRIPT_DIR/go.sh"
source "$SCRIPT_DIR/github.sh"
source "$SCRIPT_DIR/runtime.sh"
source "$SCRIPT_DIR/build.sh"
source "$SCRIPT_DIR/install_mode.sh"
source "$SCRIPT_DIR/standalone-display-install.sh"
source "$SCRIPT_DIR/service.sh"
source "$SCRIPT_DIR/selftest.sh"
source "$SCRIPT_DIR/update.sh"
source "$SCRIPT_DIR/preflight.sh"
source "$SCRIPT_DIR/standalone-recovery-install.sh"

# The dedicated entry point opts into ARMv6 support; the general installer
# retains its existing supported architectures and component selection.
if [[ "${MASJIDFRAME_ARMV6_LISTEN:-0}" == "1" ]]; then
    source "$SCRIPT_DIR/armv6-listen.sh"
fi

SOURCE_MODE=false
INSTALL_SUCCEEDED=false

usage() {
    cat <<EOF
MasjidFrame installer

Usage:
  sudo $0              Install the latest pre-built release
  sudo $0 --source     Install from the local Git source tree
EOF
}

parse_args() {
    case "${1:-}" in
        "") ;;
        --source)
            SOURCE_MODE=true
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            usage
            die "Unknown option: $1"
            ;;
    esac
}

cleanup_failed_install() {
    local status=$?

    if [[ "$status" -ne 0 ]]; then
        # An existing installation's DPKG pre-hook may already have opened the
        # boot filesystem before a package or installer failure.
        protect_boot_firmware || true
    fi

    if [[ "$status" -ne 0 && "${INSTALL_MODE:-}" == "install" && "$INSTALL_SUCCEEDED" != true ]]; then
        warn "Installation did not complete. Cleaning up the application runtime..."

        if systemctl is-active --quiet masjidframe-display.service 2>/dev/null; then
            systemctl stop masjidframe-display.service || true
        fi

        stop_service || true
        remove_standalone_display_monitor || true
        rm -rf "$INSTALL_DIR"
        rm -rf "$UPDATE_STAGING" "$UPDATE_BACKUP"
        rm -f "$UPDATE_MARKER"
    fi

    return "$status"
}

main() {
    require_root
    parse_args "${1:-}"
    preflight_install

    detect_os
    detect_arch
    if supports_standalone_recovery; then
        lock_standalone_installer
    fi
    detect_install_mode
    select_components
    migrate_legacy_preferences
    migrate_catalogue_refresh_interval
    migrate_runtime_socket_path

    if [ "$INSTALL_MODE" = "install" ]; then
        info "Fresh installation detected."
    else
        info "Existing installation detected."
    fi

    if $SOURCE_MODE; then
        info "Source installation selected."
        install_packages source
        install_go
        update_repository
        build_project
        RELEASE_VERSION="$("$PROJECT_ROOT/backend/build/masjidframe" --version)"
    else
        info "Release installation selected."
        install_packages release
        prepare_release
    fi

    if supports_standalone_recovery && ! $SOURCE_MODE; then
        if [[ -f "$RELEASE_DIR/scripts/standalone-runtime-transaction.sh" ||
              -f "$RELEASE_DIR/scripts/masjidframe-standalone-recovery.service" ]]; then
            install_standalone_recovery_guard "$RELEASE_DIR/scripts"
        else
            warn "This older release does not include standalone Web UI recovery support."
        fi
    fi

    configure_raspberry_pi_wifi
    prepare_boot_firmware_update
    configure_quiet_boot
    configure_boot_splash
    configure_boot_firmware_protection

    save_components

    if [ "$INSTALL_MODE" = "update" ]; then
        trap cleanup_update EXIT
        prepare_update
        activate_update "$RELEASE_VERSION"
    else
        stop_service
        install_runtime
        install_service
        install_component_services
        start_service
        run_selftest "$RELEASE_VERSION"
    fi

    INSTALL_SUCCEEDED=true
    success "Installation completed."
    print_summary
}

trap cleanup_failed_install EXIT

main "$@"
