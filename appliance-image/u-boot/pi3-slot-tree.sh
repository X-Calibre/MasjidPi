# shellcheck shell=bash
# Sourced by the Pi 3 installer and trial confirmation service.
# Only these two base DTBs have been compared property by property.
legacy_tree=cd922193672e391b6194d6d94e34ffab6fc154205375fcfb362cad191f7f8aae
current_tree=f8c5188a8e16ed64455491898fc9292f5a95e849e7e9909856c4198ff1b38a01
tree_file=bcm2710-rpi-3-b.dtb
boot=/boot/firmware
live=/sys/firmware/devicetree/base/soc/v3d@7ec00000
gpu=/sys/bus/platform/devices/3fc00000.v3d
# Literal U-Boot variables. Never expand these in Linux.
# shellcheck disable=SC2016
selector='echo Booting MasjidFrame system ${active_slot}; sysboot mmc 0:1 any ${pxefile_addr_r} /extlinux/system_${active_slot}.conf; echo Slot boot failed; reset'
# shellcheck disable=SC2016
dispatch='if env exists mf_dt_${active_slot}; then run mf_dt_${active_slot}; fi; '
# Keep the firmware tree (panel, memory, MACs, overlays). Read the slot GPU
# identifier and apply the two reviewed property changes to a RAM copy.
# sysboot uses fdt_addr, not the fdt command's fdtaddr. Publish it last.
# shellcheck disable=SC2016
prepare='if env exists fdt_addr; then setenv mf_src ${fdt_addr}; else setenv mf_src ${fdtcontroladdr}; fi; fatload mmc 0:1 ${scriptaddr} /slots/${active_slot}/bcm2710-rpi-3-b.dtb 0x80000 && fdt addr ${scriptaddr} && fdt get value mf_gpu /soc/v3d@7ec00000 compatible && test "${mf_gpu}" = "brcm,bcm2835-v3d" && fdt move ${mf_src} ${fdt_addr_r} 0x80000 && fdt set /soc/v3d@7ec00000 compatible ${mf_gpu} && fdt set /soc/gpio@7e200000 interrupts <2 17 2 18 2 19 2 20> && setenv fdt_addr ${fdt_addr_r}'

tree_hash() { sha256sum "$1" | cut -d' ' -f1; }

validate_tree_pair() {
    local base
    base=$(tree_hash "$boot/$tree_file") || return 1
    if [[ $1 != "$current_tree" || ($base != "$current_tree" && $base != "$legacy_tree") ]]; then
        echo "Unreviewed Pi 3 device tree: firmware=$base slot=$1" >&2
        return 1
    fi
}

prepare_slot_tree() {
    local slot=$1 hash original hook stock base
    [[ $slot == a || $slot == b ]] || return 1
    hash=$(tree_hash "$boot/slots/$slot/$tree_file") || return 1
    validate_tree_pair "$hash" || return 1
    base=$(tree_hash "$boot/$tree_file") || return 1
    if [[ $base == "$hash" ]]; then return 0; fi
    original=$(fw_printenv -n boot_selected_slot) || return 1
    # Older cards retain the pre-rename banner across signed upgrades.
    # Accept exactly one optional dispatcher and preserve the original command.
    stock=${original#"$dispatch"}
    if [[ $stock != "$selector" && $stock != "${selector/MasjidFrame/MasjidPi}" ]]; then
        echo "Unrecognised boot_selected_slot. Refusing to change U-Boot." >&2
        return 1
    fi
    [[ $(fw_printenv -n scriptaddr) == 0x02400000 &&
       $(fw_printenv -n fdt_addr_r) == 0x02600000 ]] || { echo "Unexpected scriptaddr or fdt_addr_r" >&2; return 1; }
    hook=$(fw_printenv -n "mf_dt_$slot" 2>/dev/null || true)
    [[ -z $hook || $hook == "$prepare" ]] || { echo "Unexpected mf_dt_$slot value" >&2; return 1; }
    # Redundant environment writes, in this order so interruption leaves
    # the original selector usable. Never change the rollback slot's hook.
    if [[ -z $hook ]]; then
        fw_setenv "mf_dt_$slot" "$prepare" || return 1
    fi
    [[ $(fw_printenv -n "mf_dt_$slot") == "$prepare" ]] || { echo "Unexpected mf_dt_$slot value" >&2; return 1; }
    if [[ $original == "$stock" ]]; then
        fw_setenv boot_selected_slot "$dispatch$stock" || return 1
    fi
    [[ $(fw_printenv -n boot_selected_slot) == "$dispatch$stock" ]] || { echo "Selector readback failed" >&2; return 1; }
}

gpu_ready() {
    [[ $(tr -d '\0' < "$live/compatible") == brcm,bcm2835-v3d &&
       $(readlink -f "$gpu/driver") == /sys/bus/platform/drivers/vc4_v3d ]]
}

display_sample() {
    local pid restarts state
    gpu_ready || return 1
    state=$(systemctl show --value -p ActiveState masjidframe-display.service) || return 1
    pid=$(systemctl show --value -p MainPID masjidframe-display.service) || return 1
    restarts=$(systemctl show --value -p NRestarts masjidframe-display.service) || return 1
    [[ $state == active && $pid =~ ^[1-9][0-9]*$ && $restarts == 0 &&
       $(cat "/proc/$pid/comm") == cog ]] || return 1
    printf '%s\n' "$pid"
}

display_probation() {
    local initial sample i
    probation_pid=
    # Allow initial launcher startup. Never accept an automatic restart.
    for ((i=0; i<30; i++)); do
        if initial=$(display_sample); then break; fi
        sleep 1
    done
    [[ -n $initial ]] || return 1
    for ((i=0; i<60; i++)); do
        sleep 10
        sample=$(display_sample) || return 1
        [[ $sample == "$initial" ]] || return 1
    done
    probation_pid=$initial
}

# Refuse unreviewed boot payloads even when the legacy installer predates
# validate_tree_pair. Its signed manifest is copied into the target root.
check_trial_tree() {
    local actual expected
    actual=$(tree_hash "$boot/slots/$1/$tree_file") || return 1
    expected=$(jq -er '.boot.dtb.sha256' /usr/share/masjidframe/update/release.json) || return 1
    [[ $actual == "$expected" ]] && validate_tree_pair "$actual"
}
