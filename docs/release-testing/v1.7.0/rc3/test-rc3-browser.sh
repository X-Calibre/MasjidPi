#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Run with sudo bash"; exit 1; }
exec unshare --mount --propagation private bash -seu <<'TEST'
set -o pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
masjidframe-ab machine-status
[[ $(findmnt -no SOURCE /) == /dev/mmcblk0p3 ]] || { echo "Expected running slot B"; exit 1; }
if findmnt -rn -S /dev/mmcblk0p2 >/dev/null; then echo "Slot A already mounted"; exit 1; fi
for svc in masjidframe-display masjidframe-ab-confirm; do
    case $(systemctl show -p ActiveState --value "$svc") in
        inactive|failed) ;;
        *) echo "Stop: $svc is running"; exit 1;;
    esac
done
if pgrep -x cog >/dev/null; then echo "Cog already running"; exit 1; fi
url='http://127.0.0.1:8080/masjidboard.html?profile=appliance-720'
curl -fsS --max-time 5 "$url" >/dev/null
dir=$(mktemp -d /run/rc3-browser.XXXXXXXX)
cleanup(){
    if mountpoint -q "$dir"; then umount "$dir"; fi
    rmdir "$dir"
}
trap cleanup EXIT
mount -t ext4 -o ro,noload,nosuid,nodev /dev/mmcblk0p2 "$dir"
[[ $(cat "$dir/opt/masjidframe/VERSION") == v1.6.9-image && -x $dir/usr/bin/cog && -f $dir/etc/ld.so.cache ]] || { echo "Unexpected slot A"; exit 1; }
echo "Kernel $(uname -r), dashboard $(cat /opt/masjidframe/VERSION)"
ulimit -c 0
for slot in B A; do
    echo "=== Browser and libraries from slot $slot, up to 60 seconds ==="
    result=0
    unshare --mount --propagation private bash -seu -- "$slot" "$dir" "$url" <<'RUN' || result=$?
slot=$1
dir=$2
url=$3
if [[ $slot == A ]]; then
    mount --bind "$dir/etc/ld.so.cache" /etc/ld.so.cache
    mount --bind "$dir/usr" /usr
    [[ "$dir/usr/bin/cog" -ef /usr/bin/cog ]] || exit 1
fi
findmnt -n -o SOURCE,OPTIONS -T /usr/bin/cog
getconf GNU_LIBC_VERSION
mount -t tmpfs -o size=48M,mode=0700,nosuid,nodev tmpfs /tmp
export HOME=/tmp XDG_CACHE_HOME=/tmp/cache XDG_CONFIG_HOME=/tmp/config XDG_DATA_HOME=/tmp/data
unset LD_LIBRARY_PATH LIBGL_ALWAYS_SOFTWARE GALLIUM_DRIVER
exec timeout -k 5s 60s /usr/bin/cog --platform=drm --platform-params=renderer=gles --bg-color='#050f0d' "$url"
RUN
    echo "Slot $slot test exit: $result"
    case $result in 124|139) ;; *) echo "Unexpected test result; check diagnostics."; exit 1;; esac
    if [[ $slot == B ]]; then echo "Switching to A libraries in 5 seconds"; sleep 5; fi
done
echo "Comparison complete. Display service left stopped."
TEST
