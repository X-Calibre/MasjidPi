#!/usr/bin/env bash

run_selftest() {

    local expected_version="${1:-}"

    info "Running self test..."

    if ! systemctl is-active --quiet masjidframe; then
        error "MasjidFrame service is not running."
        return 1
    fi

    success "MasjidFrame service is running."

    info "Checking HTTP interface..."

    local http_attempts=50
    if [[ "${MASJIDFRAME_ARMV6_LISTEN:-0}" == "1" ]]; then
        http_attempts=300
    fi
    for ((i=0; i<http_attempts; i++)); do
        if curl -fs --max-time 2 http://localhost:8080 >/dev/null 2>&1; then
            success "HTTP interface is responding."
            break
        fi
        sleep 0.2
    done

    if ! curl -fs --max-time 2 http://localhost:8080 >/dev/null 2>&1; then
        error "HTTP interface failed to respond."
        journalctl -u masjidframe.service --no-pager -n 20 || true
        return 1
    fi

    info "Checking application version..."

    local version_response
    version_response="$(curl -fsS http://localhost:8080/api/version)" || {
        error "Version endpoint failed to respond."
        return 1
    }

    if [[ -n "$expected_version" ]] && \
       ! grep -Eq '"version"[[:space:]]*:[[:space:]]*"'"$expected_version"'"' <<<"$version_response"; then
        error "Running application version does not match expected version ${expected_version}."
        return 1
    fi

    success "Application version verified."

    if $INSTALL_LISTEN; then
        info "Checking player status endpoint..."

        if ! curl -fs http://localhost:8080/api/player/status >/dev/null 2>&1; then
            error "Player status endpoint failed."
            return 1
        fi

        success "Player status endpoint is responding."

        if aplay -l >/dev/null 2>&1; then
            success "Audio device detected."
        else
            warn "No audio device found."
        fi
    fi

    if $INSTALL_BOARD; then
        info "Checking MasjidBoard status endpoint..."

        if ! curl -fs http://localhost:8080/api/masjidboard/status >/dev/null 2>&1; then
            error "MasjidBoard status endpoint failed."
            return 1
        fi

        success "MasjidBoard status endpoint is responding."

        if standalone_display_monitor_installed; then
            info "Checking automatic local display management..."
            local display_health="" display_ok=false
            for i in {1..30}; do
                if display_health="$("$INSTALL_DIR/bin/masjidframe-display-monitor" --health 2>&1)"; then
                    display_ok=true
                    break
                fi
                sleep 1
            done
            if ! $display_ok; then
                error "Standalone display health check failed: $display_health"
                journalctl -u masjidframe-display-monitor.service -u masjidframe-display.service \
                    --no-pager -n 20 || true
                return 1
            fi
            success "$display_health"
        elif standalone_legacy_display_required; then
            info "Checking MasjidBoard display service..."

            for i in {1..50}; do
                if systemctl is-active --quiet masjidframe-display.service; then
                    success "MasjidBoard display service is running."
                    break
                fi
                sleep 0.2
            done

            if ! systemctl is-active --quiet masjidframe-display.service; then
                error "MasjidBoard display service is not running."
                journalctl -u masjidframe-display.service --no-pager -n 20 || true
                return 1
            fi
        else
            info "Restored legacy Board is operating without a local renderer."
        fi
    fi

    if is_raspberry_pi && mountpoint -q "$BOOT_FIRMWARE_DIR"; then
        info "Checking Raspberry Pi boot firmware protection..."

        if ! findmnt -n -o OPTIONS --target "$BOOT_FIRMWARE_DIR" | \
            tr ',' '\n' | grep -qx 'ro'; then
            error "Raspberry Pi boot firmware filesystem is not read-only."
            return 1
        fi

        if ! systemctl is-enabled --quiet masjidframe-boot-readonly.service; then
            error "Raspberry Pi boot firmware protection service is not enabled."
            return 1
        fi

        success "Raspberry Pi boot firmware is protected read-only."
    fi

    success "Self test passed."
}
