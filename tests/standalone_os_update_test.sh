#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
source "$ROOT/scripts/packages.sh"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
LOG="$TMP/commands"
AUDIT_OUTPUT=""
AUDIT_FAIL=false
UPDATE_FAIL=false
UPGRADE_FAIL=false
POST_AUDIT_OUTPUT=""
AUDIT_COUNT="$TMP/audit-count"

info() { :; }
success() { :; }
error() { printf '%s\n' "$*" >&2; }

# No test invokes the real package manager.
dpkg() {
    [[ "$*" == "--audit" ]] || return 1
    printf 'dpkg %s\n' "$*" >> "$LOG"
    if $AUDIT_FAIL; then return 1; fi
    if [[ -f "$AUDIT_COUNT" ]]; then
        printf '%s' "$POST_AUDIT_OUTPUT"
    else
        touch "$AUDIT_COUNT"
        printf '%s' "$AUDIT_OUTPUT"
    fi
}

apt-get() {
    printf 'apt-get %s\n' "$*" >> "$LOG"
    case "${*: -1}" in
        update) ! $UPDATE_FAIL ;;
        upgrade)
            [[ "${DEBIAN_FRONTEND:-}" == noninteractive ]] || return 1
            [[ "${NEEDRESTART_MODE:-}" == l ]] || return 1
            [[ "${UCF_FORCE_CONFFOLD:-}" == 1 ]] || return 1
            ! $UPGRADE_FAIL
            ;;
        *) return 1 ;;
    esac
}

reset_log() {
    : > "$LOG"
    rm -f "$AUDIT_COUNT"
}

reset_log
upgrade_standalone_os
[[ "$(grep -c '^dpkg --audit$' "$LOG")" == 2 ]]
grep -q 'APT::Get::AllowUnauthenticated=false' "$LOG"
grep -q 'APT::Update::Error-Mode=any update$' "$LOG"
grep -q 'Dpkg::Options::=--force-confold -y --no-remove --with-new-pkgs upgrade$' "$LOG"
grep -q 'DPkg::Lock::Timeout=120' "$LOG"
[[ "$(grep -c '^apt-get ' "$LOG")" == 2 ]]

reset_log
AUDIT_OUTPUT="Half-configured package"
if upgrade_standalone_os; then exit 1; fi
if grep -q '^apt-get ' "$LOG"; then exit 1; fi
AUDIT_OUTPUT=""

reset_log
AUDIT_FAIL=true
if upgrade_standalone_os; then exit 1; fi
if grep -q '^apt-get ' "$LOG"; then exit 1; fi
AUDIT_FAIL=false

reset_log
UPDATE_FAIL=true
if upgrade_standalone_os; then exit 1; fi
if grep -q ' upgrade$' "$LOG"; then exit 1; fi
UPDATE_FAIL=false

reset_log
UPGRADE_FAIL=true
if upgrade_standalone_os; then exit 1; fi
[[ "$(grep -c '^dpkg --audit$' "$LOG")" == 1 ]]
UPGRADE_FAIL=false

reset_log
POST_AUDIT_OUTPUT="Unconfigured package"
if upgrade_standalone_os; then exit 1; fi

printf '[PASS] Standalone OS upgrades preserve configurations, refuse removals and fail closed\n'
