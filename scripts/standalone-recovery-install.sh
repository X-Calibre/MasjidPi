#!/usr/bin/env bash
# Called by the ordinary standalone installer before replacing any runtime.

supports_standalone_recovery() {
    [[ "$ARCH" == aarch64 || "$ARCH" == x86_64 ]] || return 1
    [[ ! -e /usr/local/sbin/masjidframe-ab &&
       ! -e /usr/local/sbin/masjidframe-update &&
       ! -e /usr/share/masjidframe/update/masjidframe-update.pub ]] || return 1
    mountpoint -q /persistent && return 1
    if [[ -f "$INSTALL_DIR/VERSION" && "$(<"$INSTALL_DIR/VERSION")" == *-image ]]; then
        return 1
    fi
    return 0
}

lock_standalone_installer() {
    command_exists flock || die "flock is required for standalone maintenance locking."
    exec 8>/run/lock/masjidframe-update.lock
    flock -n 8 || die "Another MasjidFrame maintenance operation is active."
    [[ ! -e /opt/.masjidframe-standalone-transaction &&
       ! -L /opt/.masjidframe-standalone-transaction ]] ||
        die "An interrupted standalone runtime update requires boot recovery. Reboot before rerunning the installer."
}

install_standalone_recovery_guard() {
    local scripts="$1" unit dropin
    [[ -f "$scripts/standalone-runtime-transaction.sh" &&
       -f "$scripts/masjidframe-standalone-recovery.service" ]] ||
        die "Standalone recovery assets are missing."
    install -D -m 0755 "$scripts/standalone-runtime-transaction.sh" /usr/local/sbin/masjidframe-standalone-recover
    install -D -m 0644 "$scripts/masjidframe-standalone-recovery.service" /etc/systemd/system/masjidframe-standalone-recovery.service
    # Dependencies live in drop-ins so old and new runtime service templates
    # always retain the recovery ordering, including after a failed update.
    for unit in masjidframe.service masjidframe-display.service masjidframe-display-warmup.service masjidframe-display-monitor.service; do
        dropin="/etc/systemd/system/$unit.d/90-masjidframe-standalone-recovery.conf"
        install -d -m 0755 "$(dirname "$dropin")"
        cat > "$dropin" <<'CONF'
[Unit]
Requires=masjidframe-standalone-recovery.service
After=masjidframe-standalone-recovery.service
CONF
        chmod 0644 "$dropin"
    done
    sync -f /usr/local/sbin
    sync -f /etc/systemd/system
    systemctl daemon-reload
    systemctl start masjidframe-standalone-recovery.service
}
