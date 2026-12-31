#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin
export CGO_ENABLED=0
for arch in amd64 arm64; do
 GOOS=linux GOARCH="$arch" go build -buildvcs=false -trimpath -ldflags="-s -w" -o "bin/livemasjid-mqtt-probe-$arch" .
done
