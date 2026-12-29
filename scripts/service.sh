# shellcheck shell=bash

install_service() {

    if [[ ! -f "$PROJECT_ROOT/scripts/masjidframe.service" ]]; then
        die "MasjidFrame systemd service template is missing."
    fi

    cp "$PROJECT_ROOT/scripts/masjidframe.service" \
       /etc/systemd/system/ || return 1

    systemctl daemon-reload || return 1

    systemctl enable masjidframe || return 1

    success "Systemd service installed and enabled."
}

install_component_services() {
    if $INSTALL_BOARD; then
        if [[ ! -f "$PROJECT_ROOT/scripts/masjidboard-display.sh" || ! -f "$PROJECT_ROOT/scripts/masjidframe-display.service" ]]; then
            die "MasjidBoard display runtime files are missing."
        fi

        install -m 0755 "$PROJECT_ROOT/scripts/masjidboard-display.sh" \
            /opt/masjidframe/bin/masjidboard-display || return 1
        install -m 0644 "$PROJECT_ROOT/scripts/masjidframe-display.service" \
            /etc/systemd/system/masjidframe-display.service || return 1

        if is_raspberry_pi_board; then
            if [[ ! -f "$PROJECT_ROOT/scripts/masjidboard-warmup.sh" || ! -f "$PROJECT_ROOT/scripts/masjidframe-display-warmup.service" ]]; then
                die "MasjidBoard Raspberry Pi warm-up runtime files are missing."
            fi

            install -m 0755 "$PROJECT_ROOT/scripts/masjidboard-warmup.sh" \
                /opt/masjidframe/bin/masjidboard-warmup || return 1
            install -m 0644 "$PROJECT_ROOT/scripts/masjidframe-display-warmup.service" \
                /etc/systemd/system/masjidframe-display-warmup.service || return 1
        else
            systemctl disable --now masjidframe-display-warmup.service >/dev/null 2>&1 || true
            rm -f /etc/systemd/system/masjidframe-display-warmup.service
            rm -f /opt/masjidframe/bin/masjidboard-warmup
        fi

        # Remove the calibration rule used by the retired rotated Waveshare profile.
        rm -f /etc/udev/rules.d/99-masjidframe-appliance-touchscreen.rules
        udevadm control --reload-rules 2>/dev/null || true

        systemctl daemon-reload || return 1
        if standalone_display_allowed; then
            local monitor_scripts="$PROJECT_ROOT/scripts"
            if [[ "${SOURCE_MODE:-false}" == false && -n "${RELEASE_DIR:-}" ]]; then
                monitor_scripts="$RELEASE_DIR/scripts"
            fi
            if [[ -f "$monitor_scripts/standalone-display-monitor.sh" ||
                  -f "$monitor_scripts/masjidframe-display-monitor.service" ]]; then
                install_standalone_display_monitor "$monitor_scripts" || return 1
                return 0
            fi
            # Older official releases do not contain a monitor.
            remove_standalone_display_monitor || return 1
        fi
        systemctl enable masjidframe-display.service || return 1
        if is_raspberry_pi_board; then
            systemctl enable masjidframe-display-warmup.service || return 1
            success "MasjidBoard Raspberry Pi WebKit warm-up service installed and enabled."
        fi
        success "MasjidBoard display service installed and enabled."
    else
        remove_standalone_display_monitor || return 1
        if systemctl list-unit-files masjidframe-display.service >/dev/null 2>&1; then
            systemctl disable --now masjidframe-display.service || true
        fi
        systemctl disable --now masjidframe-display-warmup.service >/dev/null 2>&1 || true
        rm -f /etc/systemd/system/masjidframe-display.service
        rm -f /etc/systemd/system/masjidframe-display-warmup.service
        rm -f /opt/masjidframe/bin/masjidboard-display
        rm -f /opt/masjidframe/bin/masjidboard-warmup
        rm -f /etc/udev/rules.d/99-masjidframe-appliance-touchscreen.rules
        udevadm control --reload-rules 2>/dev/null || true
        systemctl daemon-reload || return 1
        systemctl reset-failed masjidframe-display.service 2>/dev/null || true
        systemctl reset-failed masjidframe-display-warmup.service 2>/dev/null || true
    fi
}

stop_service() {

    stop_standalone_display || return 1
    if systemctl is-active --quiet masjidframe; then
        info "Stopping MasjidFrame service..."
        systemctl stop masjidframe || return 1
        success "MasjidFrame service stopped."
    fi
}

start_service() {

    info "Starting MasjidFrame service..."

    systemctl start masjidframe || return 1

    if systemctl is-active --quiet masjidframe; then
        success "MasjidFrame service is running."
    else
        error "MasjidFrame failed to start."
        journalctl -u masjidframe --no-pager -n 20
        return 1
    fi

    if $INSTALL_BOARD; then
        if standalone_display_monitor_installed; then
            info "Starting standalone Board display monitor..."
            systemctl start masjidframe-display-monitor.service || return 1
            systemctl is-active --quiet masjidframe-display-monitor.service || return 1
            success "MasjidFrame service and standalone display monitor started."
            return 0
        elif ! standalone_legacy_display_required; then
            info "Leaving the restored legacy local display service stopped."
            return 0
        fi
        info "Starting MasjidBoard display service..."
        if ! systemctl restart masjidframe-display.service; then
            error "MasjidBoard display service failed to start."
            journalctl -u masjidframe-display.service --no-pager -n 20 || true
            return 1
        fi
    fi

    success "MasjidFrame service started."
}
