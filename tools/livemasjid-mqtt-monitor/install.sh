#!/usr/bin/env bash
# Fresh Debian 13 LXC installer: no Git, Go or compilation required.
set -euo pipefail

if (( EUID != 0 )); then
    echo "Run this installer as root: sudo bash install.sh" >&2
    exit 1
fi
if [[ ! -r /etc/os-release ]]; then
    echo "Cannot identify the operating system" >&2
    exit 1
fi
# shellcheck disable=SC1091
. /etc/os-release
if [[ "${ID:-}" != debian || "${VERSION_ID:-}" != 13 ]]; then
    echo "This installer is intended for Debian 13 (Trixie)." >&2
    exit 1
fi
if [[ "$(cat /proc/1/comm)" != systemd ]]; then
    echo "A running systemd instance is required." >&2
    exit 1
fi

case "$(uname -m)" in
    x86_64)
        arch=amd64
        checksum=d9d62a86d9d95306928e40916de8766cae2fba57638dbda2f4aaed13fd751527
        ;;
    aarch64|arm64)
        arch=arm64
        checksum=fd1be68518c229589dee472ded7c91d8b24cba97ef18e5b692fa252de16559cf
        ;;
    *)
        echo "Unsupported architecture: $(uname -m)" >&2
        exit 1
        ;;
esac

export DEBIAN_FRONTEND=noninteractive
export NEEDRESTART_MODE=a
echo "========== DEBIAN PACKAGE UPDATES =========="
apt-get update
# Upgrade all available packages (including new dependencies), while aborting
# rather than automatically removing any existing packages. Retain config edits.
apt-get -y --no-remove -o Dpkg::Options::="--force-confold" dist-upgrade

echo "========== REQUIRED PACKAGES =========="
apt-get -y --no-install-recommends install python3 ca-certificates curl passwd
python3 -c 'import sqlite3'

echo "========== DOWNLOAD VERIFIED PREBUILT MONITOR =========="
version=1.0.0
package="livemasjid-mqtt-monitor-$version-linux-$arch.tar.gz"
base="https://raw.githubusercontent.com/X-Calibre/MasjidPi/main/tools/livemasjid-mqtt-monitor/dist"
work="$(mktemp -d -t livemasjid-monitor.XXXXXXXX)"
trap 'rm -rf -- "$work"' EXIT
curl --fail --show-error --silent --location --retry 3 --connect-timeout 15 --max-time 300 \
    "$base/$package" -o "$work/$package"
(
    cd "$work"
    printf '%s  %s\n' "$checksum" "$package" | sha256sum --check --strict
    mkdir unpacked
    tar -xzf "$package" -C unpacked
    cd unpacked
    echo "========== INSTALL AND ENABLE SERVICE =========="
    bash install-local.sh
)

echo "========== SERVICE VERIFICATION =========="
systemctl is-enabled livemasjid-mqtt-monitor.service
systemctl is-active livemasjid-mqtt-monitor.service
journalctl -u livemasjid-mqtt-monitor.service -n 15 --no-pager
echo
echo "Installation complete. Dashboard defaults to http://$(hostname -I | awk '{print $1}'):8765"
echo "Configuration: /etc/default/livemasjid-mqtt-monitor"
echo "Persistent data: /var/lib/livemasjid-mqtt-monitor"
echo "Keep the web interface on a trusted LAN or VPN, not the public Internet."
if [[ -e /run/reboot-required ]]; then
    echo "Debian indicates a reboot is required. The installer has not rebooted this container."
    echo "Arrange a reboot before starting an uninterrupted monitoring study."
fi
