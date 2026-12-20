#!/bin/bash
set -euo pipefail
trap 'echo "STOP at line $LINENO. Do not reboot. Inspect the trial state." >&2' ERR
[[ $EUID == 0 ]]
echo '25cb7a71373b4fee1d46d1ad3f597f6e24423ed01f9529f36267eb34d32f20a9  /usr/local/sbin/pi3-slot-tree.sh' | sha256sum -c -
# shellcheck source=/dev/null
source /usr/local/sbin/pi3-slot-tree.sh
trial() {
    [[ $(findmnt -no SOURCE /) == /dev/mmcblk0p3 ]]
    [[ $(fw_printenv -n active_slot) == b ]]
    [[ $(fw_printenv -n rollback_slot) == a ]]
    [[ $(fw_printenv -n upgrade_available) == 1 ]]
    [[ $(fw_printenv -n bootcount) == 1 ]]
    [[ $(fw_printenv -n bootlimit) == 2 ]]
}
trial
[[ $(cat /opt/masjidframe/VERSION) == v1.7.0-rc.5-image ]]
[[ $(tree_hash "$boot/$tree_file") == "$legacy_tree" ]]
[[ $(tree_hash "$boot/slots/a/$tree_file") == "$legacy_tree" ]]
check_trial_tree b
[[ -z $(fw_printenv -n mf_dt_a 2>/dev/null || true) ]]
# Change only the expected banner in this shell. RC5 verifies the full command.
selector=${selector/MasjidFrame/MasjidPi}
prepare_slot_tree b
trial
echo "PASS: Slot B hook and selector verified. Trial still armed. No reboot requested."
