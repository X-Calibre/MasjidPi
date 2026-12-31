#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
for arch in amd64 arm64; do
 [[ -x "bin/livemasjid-mqtt-probe-$arch" ]] || { echo "Run ./build.sh first" >&2; exit 1; }
 tar -czf "livemasjid-mqtt-monitor-1.0.0-linux-$arch.tar.gz" \
   "bin/livemasjid-mqtt-probe-$arch" monitor.py index.html install.sh livemasjid-mqtt-monitor.service INSTALL.md README.md
 sha256sum "livemasjid-mqtt-monitor-1.0.0-linux-$arch.tar.gz"
done
