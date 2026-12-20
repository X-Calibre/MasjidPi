#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Use sudo bash $0"; exit 1; }
exec unshare --mount --propagation private bash -seu <<'TEST'
set -o pipefail
[[ $(findmnt -no SOURCE /) == /dev/mmcblk0p3 ]] || { echo "Expected slot B"; exit 1; }
if findmnt -rn -S /dev/mmcblk0p2 >/dev/null; then echo "Slot A is already mounted"; exit 1; fi
for svc in masjidframe-display masjidframe-ab-confirm; do
  case $(systemctl show -p ActiveState --value "$svc") in
    inactive|failed) ;;
    *) echo "Stop: $svc is still running"; exit 1;;
  esac
done
dir=$(mktemp -d /run/rc3-graphics.XXXXXXXX)
mkdir "$dir/a" "$dir/lib"
trap 'cd /; if mountpoint -q "$dir/a"; then umount "$dir/a"; fi; rm -f "$dir/lib/"*.so*; rmdir "$dir/lib" "$dir/a" "$dir"' EXIT
mount -t ext4 -o ro,noload,nosuid,nodev /dev/mmcblk0p2 "$dir/a"
[[ $(cat "$dir/a/opt/masjidframe/VERSION") == v1.6.9-image ]] || { echo 'Unexpected slot A version'; exit 1; }
lib=/usr/lib/aarch64-linux-gnu
old=$dir/a$lib
for name in libgbm.so.1 libEGL_mesa.so.0 libGLX_mesa.so.0 libgallium-26.2.2-1~bpo13+0~rpt1.so; do
  test -f "$old/$name" || { echo "Missing $name"; exit 1; }
  ln -s "$old/$name" "$dir/lib/$name"
done
for sub in gbm dri; do
 mount --bind "$old/$sub" "$lib/$sub"
done
url='http://127.0.0.1:8080/masjidboard.html?profile=appliance-720'
curl -fsS --max-time 5 "$url" >/dev/null
echo 'Testing RC3 dashboard with slot A Mesa for up to 60 seconds.'
timeout -k 5s 60s env LD_LIBRARY_PATH="$dir/lib" cog --platform=drm --platform-params=renderer=gles --bg-color='#050f0d' "$url" &
job=$!
sleep 1
pid=$(pgrep -P "$job" -x cog || true)
if [[ -n $pid && -r /proc/$pid/maps ]]; then
 awk '/libgallium|libEGL_mesa|libgbm|dri_gbm|libdril/ {print $NF}' "/proc/$pid/maps" | sort -u || true
fi
rc=0
wait "$job" || rc=$?
echo "Cog exit code: $rc"
case "$rc" in
 124) echo "Timer elapsed. Check visually for dashboard and touch response.";;
 *) exit "$rc";;
esac
TEST
