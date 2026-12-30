#!/usr/bin/env bash
# Shared by GitHub release and pre-release package validation.
# Builds local archives only; it never creates tags or publishes a release.
set -Eeuo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."

if [[ $# != 1 || ! "$1" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$ ]]; then
    echo "Usage: $0 vX.Y.Z[-rc.N]" >&2
    exit 1
fi
VERSION="$1"
PACKAGE_NAME="masjidframe-$VERSION"

rm -rf dist
mkdir -p dist

build_package() {
  local arch="$1"
  local goarch="$2"
  local package_dir="dist/${PACKAGE_NAME}-linux-${arch}"
  local binary="${package_dir}/masjidframe"

  mkdir -p "$package_dir"

  pushd backend >/dev/null
  CGO_ENABLED=0 GOOS=linux GOARCH="$goarch" GOARM=6 \
    go build -trimpath \
      -ldflags "-X github.com/X-Calibre/MasjidFrame/backend/internal/version.Version=${VERSION}" \
      -o "../$binary" ./cmd/masjidframe
  cp configs/default.yaml "../$package_dir/default.yaml"
  cp data/catalogue.json "../$package_dir/catalogue.json"
  popd >/dev/null

  # The HTTP server serves the release frontend from the directory
  # next to the executable. Keep the complete frontend in every
  # release package so all selected component UIs are available.
  cp -R frontend "$package_dir/frontend"
  cp adhaan.mp3 "$package_dir/adhaan.mp3"

  # Include the complete installer and service definitions so a
  # downloaded release can install Listen, Board, or both without a
  # source checkout.
  mkdir -p "$package_dir/scripts"
  cp scripts/*.sh "$package_dir/scripts/"
  cp scripts/*.service "$package_dir/scripts/"
  cp scripts/*.plymouth "$package_dir/scripts/"
  cp scripts/*.script "$package_dir/scripts/"
  cp scripts/99-masjidframe-boot-firmware "$package_dir/scripts/"

  printf '%s\n' "$VERSION" > "$package_dir/VERSION"

  require_file() {
    local path="$1"
    if [[ ! -f "$path" ]]; then
      echo "::error::Required release file missing: $path"
      return 1
    fi
  }

  test -x "$binary"
  require_file "$package_dir/default.yaml"
  require_file "$package_dir/catalogue.json"
  require_file "$package_dir/adhaan.mp3"
  require_file "$package_dir/VERSION"
  require_file "$package_dir/frontend/index.html"
  require_file "$package_dir/frontend/updates.html"
  require_file "$package_dir/frontend/update-status.js"
  require_file "$package_dir/frontend/app.js"
  require_file "$package_dir/frontend/masjidboard.html"
  require_file "$package_dir/frontend/masjidboard-startup.html"
  require_file "$package_dir/frontend/setup.html"
  require_file "$package_dir/frontend/setup.css"
  require_file "$package_dir/frontend/setup-720.css"
  require_file "$package_dir/frontend/setup.js"
  require_file "$package_dir/frontend/setup-audio.css"
  require_file "$package_dir/frontend/favicon.svg"
  require_file "$package_dir/frontend/reset-settings.js"
  require_file "$package_dir/frontend/reset-settings.css"
  require_file "$package_dir/frontend/masjidboard-touch-controls.js"
  require_file "$package_dir/frontend/masjidboard-appliance-720.css"
  require_file "$package_dir/frontend/masjidframe-splash-logo.png"
  require_file "$package_dir/frontend/masjidframe-splash-logo-portrait.png"
  require_file "$package_dir/scripts/install.sh"
  require_file "$package_dir/scripts/standalone-update.sh"
  require_file "$package_dir/scripts/standalone-runtime-transaction.sh"
  require_file "$package_dir/scripts/standalone-display-monitor.sh"
  require_file "$package_dir/scripts/standalone-display-install.sh"
  require_file "$package_dir/scripts/masjidframe-display-monitor.service"
  require_file "$package_dir/scripts/standalone-recovery-install.sh"
  require_file "$package_dir/scripts/masjidframe-standalone-recovery.service"
  require_file "$package_dir/scripts/install-listen-armv6.sh"
  require_file "$package_dir/scripts/armv6-listen.sh"
  require_file "$package_dir/scripts/masjidboard-display.sh"
  require_file "$package_dir/scripts/masjidboard-warmup.sh"
  require_file "$package_dir/scripts/masjidframe.service"
  require_file "$package_dir/scripts/masjidframe-display.service"
  require_file "$package_dir/scripts/masjidframe-display-warmup.service"
  require_file "$package_dir/scripts/masjidframe-boot-readonly.service"
  require_file "$package_dir/scripts/99-masjidframe-boot-firmware"
  require_file "$package_dir/scripts/masjidframe-splash.plymouth"
  require_file "$package_dir/scripts/masjidframe-splash-standard.script"

  tar -C dist -czf "dist/${PACKAGE_NAME}-linux-${arch}.tar.gz" \
    "${PACKAGE_NAME}-linux-${arch}"
}

# Official release targets:
# - arm64: Raspberry Pi 3A/B, 4, 5 and Zero 2W
# - amd64: 64-bit x86 Linux systems
build_package arm64 arm64
build_package amd64 amd64
# Original Pi Zero/Zero W and other ARMv6 Pis: Listen only.
build_package armv6 arm

(
  cd dist
  sha256sum -- *.tar.gz > SHA256SUMS
)

echo "Release artifacts:"
ls -lh dist/*.tar.gz dist/SHA256SUMS
echo
cat dist/SHA256SUMS
