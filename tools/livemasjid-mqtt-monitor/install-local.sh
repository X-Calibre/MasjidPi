#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if (( EUID != 0 )); then echo "Run with sudo: sudo bash install-local.sh"; exit 1; fi
case "$(uname -m)" in
 x86_64) arch=amd64 ;;
 aarch64|arm64) arch=arm64 ;;
 *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac
worker="bin/livemasjid-mqtt-probe-$arch"
if [[ ! -x "$worker" ]]; then echo "Missing prebuilt worker: $worker" >&2; exit 1; fi
command -v python3 >/dev/null || { echo "Install python3 first: apt install python3" >&2; exit 1; }
python3 -c 'import sqlite3' || { echo "Python SQLite3 support is required" >&2; exit 1; }
command -v systemctl >/dev/null || { echo "systemd required" >&2; exit 1; }
getent passwd livemasjid-monitor >/dev/null || useradd --system --user-group --home-dir /var/lib/livemasjid-mqtt-monitor --shell /usr/sbin/nologin livemasjid-monitor
install -d -m 0755 /opt/livemasjid-mqtt-monitor
install -d -m 0700 -o livemasjid-monitor -g livemasjid-monitor /var/lib/livemasjid-mqtt-monitor
# Stop the existing instance before updating files. Preserve config and SQLite history.
if systemctl is-active --quiet livemasjid-mqtt-monitor.service; then systemctl stop livemasjid-mqtt-monitor.service; fi
install -m 0755 "$worker" /opt/livemasjid-mqtt-monitor/mqtt-worker
install -m 0644 monitor.py index.html /opt/livemasjid-mqtt-monitor/
if [[ ! -e /etc/default/livemasjid-mqtt-monitor ]]; then
 cat >/etc/default/livemasjid-mqtt-monitor <<'CONF'
# Use a descriptive site name. Quote values with spaces.
# Defaults to the container hostname if MONITOR_SITE is not set.
# MONITOR_SITE="Remote site"
# Trusted LAN only. For remote use, set 127.0.0.1 and use an SSH tunnel.
MONITOR_BIND=0.0.0.0
MONITOR_WEB_PORT=8765
MONITOR_RETENTION_DAYS=90
# Independent HTTPS lookup every 300 seconds (0 disables).
MONITOR_IP_INTERVAL=300
MONITOR_IP_URL=https://api64.ipify.org
CONF
 chmod 0644 /etc/default/livemasjid-mqtt-monitor
fi
install -m 0644 livemasjid-mqtt-monitor.service /etc/systemd/system/livemasjid-mqtt-monitor.service
systemctl daemon-reload
systemctl enable --now livemasjid-mqtt-monitor.service
systemctl status livemasjid-mqtt-monitor.service --no-pager
echo "Dashboard: http://$(hostname -I | awk '{print $1}'):8765 (default port)"
echo "Settings: /etc/default/livemasjid-mqtt-monitor"
