#!/usr/bin/env bash
# No new installer choices. Only standalone Board gets hotplug management.
DISPLAY_SYSTEMD_DIR=/etc/systemd/system

standalone_display_allowed() {
    local marker
    for marker in /usr/local/sbin/masjidframe-ab /usr/local/sbin/masjidframe-update \
        /usr/share/masjidframe/update/masjidframe-update.pub \
        /usr/share/masjidframe/update/release.json \
        /usr/lib/systemd/system/masjidframe-ab-confirm.service \
        /etc/systemd/system/masjidframe-ab-confirm.service; do
        [[ ! -e "$marker" && ! -L "$marker" ]] || return 1
    done
    if [[ -f "$INSTALL_DIR/VERSION" && "$(<"$INSTALL_DIR/VERSION")" == *-image ]]; then
        return 1
    fi
    ! mountpoint -q /persistent
}

standalone_display_monitor_installed() {
    standalone_display_allowed || return 1
    [[ -f "$DISPLAY_SYSTEMD_DIR/masjidframe-display-monitor.service" &&
       -x "$INSTALL_DIR/bin/masjidframe-display-monitor" ]]
}

stop_standalone_display() {
    standalone_display_allowed || return 0
    local unit
    # Stop the monitor first so it cannot race the runtime replacement.
    for unit in masjidframe-display-monitor.service masjidframe-display.service masjidframe-display-warmup.service; do
        if [[ -f "$DISPLAY_SYSTEMD_DIR/$unit" ]]; then
            systemctl stop "$unit" || return 1
        fi
    done
}

install_standalone_display_monitor() {
    local script_dir="$1" unit
    standalone_display_allowed || return 1
    [[ -f "$script_dir/standalone-display-monitor.sh" &&
       -f "$script_dir/masjidframe-display-monitor.service" ]] || return 1
    install -m 0755 "$script_dir/standalone-display-monitor.sh" "$INSTALL_DIR/bin/masjidframe-display-monitor" || return 1
    install -m 0644 "$script_dir/masjidframe-display-monitor.service" "$DISPLAY_SYSTEMD_DIR/masjidframe-display-monitor.service" || return 1
    systemctl daemon-reload || return 1
    # Only the monitor starts automatically. Warm-up is an optional boot
    # optimization for the dedicated appliance, not a standalone requirement.
    for unit in masjidframe-display.service masjidframe-display-warmup.service; do
        if [[ -f "$DISPLAY_SYSTEMD_DIR/$unit" ]]; then
            systemctl disable --now "$unit" || return 1
            systemctl reset-failed "$unit" 2>/dev/null || true
        fi
    done
    systemctl enable masjidframe-display-monitor.service || return 1
    success "Standalone Board display monitor installed and enabled."
}

remove_standalone_display_monitor() {
    standalone_display_allowed || return 0
    if [[ -f "$DISPLAY_SYSTEMD_DIR/masjidframe-display-monitor.service" ]]; then
        systemctl disable --now masjidframe-display-monitor.service || return 1
        rm -f "$DISPLAY_SYSTEMD_DIR/masjidframe-display-monitor.service" || return 1
        systemctl daemon-reload || return 1
        systemctl reset-failed masjidframe-display-monitor.service 2>/dev/null || true
    fi
    rm -f "$INSTALL_DIR/bin/masjidframe-display-monitor"
}

standalone_legacy_display_required() {
    # During Web updater rollback the restored unit enablement is authoritative.
    # A legacy Board running headless must not be forced into its DRM loop.
    [[ "${STANDALONE_RESTORING:-false}" == true ]] || return 0
    systemctl is-enabled --quiet masjidframe-display.service || return 1
    [[ "$(bash "$PROJECT_ROOT/scripts/standalone-display-monitor.sh" --connection)" != disconnected ]]
}
