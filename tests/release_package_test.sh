#!/usr/bin/env bash

set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORKFLOW="$ROOT/.github/workflows/release.yml"
TEST_WORKFLOW="$ROOT/.github/workflows/test.yml"
BUILDER="$ROOT/.github/scripts/build-release-packages.sh"

# Both build paths must use the same release packager.
# shellcheck disable=SC2016
grep -Fq 'bash .github/scripts/build-release-packages.sh "$VERSION"' "$WORKFLOW"
# shellcheck disable=SC2016
grep -Fq 'bash .github/scripts/build-release-packages.sh "$MASJIDFRAME_TEST_RELEASE_VERSION"' "$TEST_WORKFLOW"
grep -Fq 'TestBuiltStandaloneReleaseArchives' "$WORKFLOW"
grep -Fq 'TestBuiltStandaloneReleaseArchives' "$TEST_WORKFLOW"

# shellcheck disable=SC2016
grep -Fq 'cp scripts/99-masjidframe-boot-firmware "$package_dir/scripts/"' "$BUILDER"
# shellcheck disable=SC2016
grep -Fq 'require_file "$package_dir/scripts/masjidframe-boot-readonly.service"' "$BUILDER"
# shellcheck disable=SC2016
grep -Fq 'require_file "$package_dir/scripts/99-masjidframe-boot-firmware"' "$BUILDER"
# shellcheck disable=SC2016
grep -Fq 'require_file "$package_dir/frontend/updates.html"' "$BUILDER"
# shellcheck disable=SC2016
grep -Fq 'require_file "$package_dir/frontend/update-status.js"' "$BUILDER"

printf '[PASS] release workflow validates boot protection and update Web UI assets\n'
