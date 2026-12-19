#!/bin/bash
# Shell stubs and variables are used by sourced fixtures. Keep fixture expressions literal.
# shellcheck disable=SC2317,SC2016,SC2154
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck source=appliance-image/u-boot/pi3-slot-tree.sh
source appliance-image/u-boot/pi3-slot-tree.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
boot=$tmp
tree_hash() { cat "$1"; }
fw_printenv() { if (( $# == 0 )); then return 0; fi; cat "$tmp/$2"; }
fw_setenv() { printf '%s\n' "$2" > "$tmp/$1"; }
mkdir -p "$tmp/slots/"{a,b}
echo "$legacy_tree" > "$tmp/$tree_file"
echo "$legacy_tree" > "$tmp/slots/a/$tree_file"
echo "$current_tree" > "$tmp/slots/b/$tree_file"
echo 0x02400000 > "$tmp/scriptaddr"
echo 0x02600000 > "$tmp/fdt_addr_r"
echo custom > "$tmp/boot_selected_slot"
if prepare_slot_tree b; then exit 1; fi
[[ ! -e $tmp/mf_dt_b ]]
echo "$selector" > "$tmp/boot_selected_slot"
prepare_slot_tree b
prepare_slot_tree b
[[ $(cat "$tmp/mf_dt_b") == "$prepare" && ! -e $tmp/mf_dt_a ]]
[[ $(cat "$tmp/boot_selected_slot") == "$dispatch$selector" ]]
[[ $(cat "$tmp/$tree_file") == "$legacy_tree" ]]
legacy_selector=${selector/MasjidFrame/MasjidPi}
echo "$legacy_selector" > "$tmp/boot_selected_slot"
rm "$tmp/mf_dt_b"
prepare_slot_tree b
prepare_slot_tree b
[[ $(cat "$tmp/boot_selected_slot") == "$dispatch$legacy_selector" ]]
[[ $(cat "$tmp/mf_dt_b") == "$prepare" && ! -e $tmp/mf_dt_a ]]
for invalid in "$dispatch$dispatch$legacy_selector" "${legacy_selector/mmc 0:1/mmc 0:2}"; do
    echo "$invalid" > "$tmp/boot_selected_slot"
    if prepare_slot_tree b; then exit 1; fi
    [[ $(cat "$tmp/boot_selected_slot") == "$invalid" ]]
done
if prepare_slot_tree a; then exit 1; fi
echo unknown > "$tmp/$tree_file"
if prepare_slot_tree b; then exit 1; fi
echo "$current_tree" > "$tmp/$tree_file"
echo "$current_tree" > "$tmp/slots/a/$tree_file"
prepare_slot_tree a
[[ ! -e $tmp/mf_dt_a ]]
echo 'Passed slot isolation, repeat migration, unknown tree and selector checks'

# Exercise the real service decision path with fake hardware, time and commands.
# The fixture never invokes the host boot environment, reboot or service manager.
sed -e '/^if \[\[ "\$EUID"/,/^fi$/d' \
    -e 's|source /usr/local/sbin/pi3-slot-tree.sh|source "$tmp/fixture"|' \
    appliance-image/u-boot/masjidframe-ab > "$tmp/ab"
cat >"$tmp/fixture" <<'FIXTURE'
live=$tmp
tree_hash(){ cat "$1"; }
boot=$tmp
check_trial_tree(){ [[ $scenario != mismatched ]]; }
prepare_slot_tree(){
    if [[ $scenario == changed ]]; then echo 0 > "$tmp/upgrade_available"; return 1; fi
    [[ $scenario != rejected ]] || return 1
    echo "$1" >"$tmp/prepared"; }
gpu_ready(){ [[ $scenario != no_gpu ]]; }
FIXTURE
sed 's|/proc/\$pid/comm|$tmp/comm|' appliance-image/u-boot/pi3-slot-tree.sh > "$tmp/lib"
# shellcheck source=/dev/null
source "$tmp/lib"
sleep(){ if [[ $1 == 10 ]]; then ticks=$((ticks+1)); fi; }
systemctl(){
    case "$*" in
        '--no-block reboot') touch "$tmp/reboot";;
        --failed*) return 0;;
        *ActiveState*) echo active;;
        *MainPID*) if [[ $scenario == replaced && $ticks -ge 5 ]]; then echo 123; else echo 100; fi;;
        *NRestarts*) if [[ $scenario == crashing ]]; then echo 3; else echo 0; fi;;
        *) exit 2;;
    esac
}
curl(){ return 0; }
findmnt(){
    case "$*" in
        *OPTIONS*) echo rw;;
        */persistent) echo /dev/mmcblk0p4;;
        *) echo /dev/mmcblk0p3;;
    esac
}
fw_setenv(){ echo "$*" >> "$tmp/writes"; }
echo cog > "$tmp/comm"
echo b > "$tmp/active_slot"
echo a > "$tmp/rollback_slot"
echo 2 > "$tmp/bootlimit"
echo "$legacy_tree" > "$tmp/$tree_file"
for scenario in stable legacy rejected changed no_gpu crashing replaced mismatched healthy; do
    rm -f "$tmp/reboot" "$tmp/writes" "$tmp/prepared"
    ticks=0
    echo 1 > "$tmp/upgrade_available"
    echo 2 > "$tmp/bootcount"
    echo brcm,bcm2835-v3d > "$tmp/compatible"
    case $scenario in
        stable) echo 0 > "$tmp/upgrade_available";;
        legacy|rejected|changed) echo 1 > "$tmp/bootcount"; echo brcm,vc4-v3d > "$tmp/compatible";;
    esac
    # Avoid running a production script with privileges or real commands.
    # shellcheck source=/dev/null
    (set -e; source "$tmp/ab" auto-confirm) > "$tmp/log" 2>&1 &
    pid=$!
    result=0
    wait "$pid" || result=$?
    case $scenario in
        stable) [[ $result == 0 && ! -e $tmp/reboot && ! -e $tmp/writes ]];;
        legacy) [[ $result == 0 && -e $tmp/reboot && $(cat "$tmp/prepared") == b && ! -e $tmp/writes ]];;
        healthy) [[ $result == 0 && ! -e $tmp/reboot ]]; grep -qx 'upgrade_available 0' "$tmp/writes";;
        changed) [[ $result != 0 && ! -e $tmp/reboot && ! -e $tmp/writes ]];;
        *) [[ $result != 0 && -e $tmp/reboot && ! -e $tmp/writes ]];;
    esac
    echo "Passed: $scenario"
done
