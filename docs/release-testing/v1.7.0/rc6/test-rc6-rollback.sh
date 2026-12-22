#!/bin/bash
# Only for the spare Pi 3 card after a successful RC6 legacy upgrade.
set -euo pipefail
umask 077
trap 'echo "STOP at line $LINENO. Do not reboot. Check sudo masjidframe-ab machine-status and sudo fw_printenv boot_selected_slot." >&2' ERR
[[ $EUID == 0 ]]
backup=/root/rc6-rollback-test
# shellcheck disable=SC2016
selector='echo Booting MasjidFrame system ${active_slot}; sysboot mmc 0:1 any ${pxefile_addr_r} /extlinux/system_${active_slot}.conf; echo Slot boot failed; reset'
# shellcheck disable=SC2016
dispatch='if env exists mf_dt_${active_slot}; then run mf_dt_${active_slot}; fi; '
# shellcheck disable=SC2016
prepare='if env exists fdt_addr; then setenv mf_src ${fdt_addr}; else setenv mf_src ${fdtcontroladdr}; fi; fatload mmc 0:1 ${scriptaddr} /slots/${active_slot}/bcm2710-rpi-3-b.dtb 0x80000 && fdt addr ${scriptaddr} && fdt get value mf_gpu /soc/v3d@7ec00000 compatible && test "${mf_gpu}" = "brcm,bcm2835-v3d" && fdt move ${mf_src} ${fdt_addr_r} 0x80000 && fdt set /soc/v3d@7ec00000 compatible ${mf_gpu} && fdt set /soc/gpio@7e200000 interrupts <2 17 2 18 2 19 2 20> && setenv fdt_addr ${fdt_addr_r}'
working="$dispatch${selector/MasjidFrame/MasjidPi}"
test_selector=${selector/MasjidFrame/RC6RollbackTest}
get() { fw_printenv -n "$1"; }
[[ $(findmnt -no SOURCE /) == /dev/mmcblk0p2 ]]
[[ $(cat /opt/masjidframe/VERSION) == v1.6.9-image ]]
[[ $(get active_slot) == a && $(get rollback_slot) == a ]]
[[ $(get upgrade_available) == 0 && $(get bootcount) == 0 ]]
[[ $(get bootcmd) == 'run boot_selected_slot' ]]
[[ $(get mf_dt_b) == "$prepare" ]]
current=$(get boot_selected_slot)
case ${1:-} in
arm)
    [[ $current == "$working" ]]
    [[ $(get altbootcmd) == 'echo Boot limit exceeded - rolling back to system ${rollback_slot}; setenv active_slot ${rollback_slot}; setenv upgrade_available 0; setenv bootcount 0; setenv bootlimit; saveenv; run boot_selected_slot' ]]
    cd /boot/firmware
    sha256sum -c - <<'HASHES'
cd922193672e391b6194d6d94e34ffab6fc154205375fcfb362cad191f7f8aae  bcm2710-rpi-3-b.dtb
f8c5188a8e16ed64455491898fc9292f5a95e849e7e9909856c4198ff1b38a01  slots/b/bcm2710-rpi-3-b.dtb
HASHES
    mkdir "$backup"
    printf '%s\n' "$current" > "$backup/selector"
    get mf_dt_b > "$backup/hook"
    cat /proc/sys/kernel/random/boot_id > "$backup/boot-id"
    sync
    fw_setenv boot_selected_slot "$test_selector"
    [[ $(get boot_selected_slot) == "$test_selector" ]]
    masjidframe-ab trial b
    [[ $(get active_slot) == b && $(get rollback_slot) == a ]]
    [[ $(get upgrade_available) == 1 && $(get bootcount) == 0 && $(get bootlimit) == 2 ]]
    [[ $(get boot_selected_slot) == "$test_selector" && $(get mf_dt_b) == "$prepare" ]]
    echo "PASS: RC6 rejection trial armed. Reboot once."
    ;;
restore)
    [[ $current == "$test_selector" ]]
    [[ $(cat "$backup/selector") == "$working" && $(cat "$backup/hook") == "$prepare" ]]
    [[ $(cat "$backup/boot-id") != "$(cat /proc/sys/kernel/random/boot_id)" ]]
    fw_setenv boot_selected_slot "$working"
    [[ $(get boot_selected_slot) == "$working" && $(get mf_dt_b) == "$prepare" ]]
    echo "PASS: Original selector restored on confirmed A."
    ;;
*) echo "Use arm or restore"; exit 2;;
esac
masjidframe-ab machine-status
fw_printenv boot_selected_slot
