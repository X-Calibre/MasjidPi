#!/usr/bin/env bash
# Maintainer-only: create the prebuilt distributable archives.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p dist
for arch in amd64 arm64; do
 [[ -x "bin/livemasjid-mqtt-probe-$arch" ]] || { echo "Run ./build.sh first" >&2; exit 1; }
 tar -czf "dist/livemasjid-mqtt-monitor-1.0.0-linux-$arch.tar.gz" \
   "bin/livemasjid-mqtt-probe-$arch" monitor.py index.html install-local.sh livemasjid-mqtt-monitor.service
done
(cd dist && sha256sum livemasjid-mqtt-monitor-1.0.0-linux-*.tar.gz > SHA256SUMS && cat SHA256SUMS)
