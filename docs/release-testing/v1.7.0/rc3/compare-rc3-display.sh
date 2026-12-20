#!/bin/bash
set -euo pipefail
[[ $EUID == 0 ]] || { echo "Run with sudo bash"; exit 1; }
exec unshare --mount --propagation private bash -seu <<'CHECK'
set -o pipefail
export LC_ALL=C
masjidframe-ab machine-status
[[ $(findmnt -no SOURCE /) == /dev/mmcblk0p3 ]] || { echo 'Expected slot B'; exit 1; }
if findmnt -rn -S /dev/mmcblk0p2 >/dev/null; then echo 'Slot A already mounted'; exit 1; fi
d=$(mktemp -d /run/compare-rc3.XXXXXXXX)
mkdir "$d/a"
cleanup(){
 if mountpoint -q "$d/a"; then umount "$d/a"; fi
 rm -f "$d/A" "$d/B" "$d/diff"
 rmdir "$d/a" "$d"
}
trap cleanup EXIT
mount -t ext4 -o ro,noload,nodev,nosuid,noexec /dev/mmcblk0p2 "$d/a"
printf 'A: '; cat "$d/a/opt/masjidframe/VERSION"
printf 'B: '; cat /opt/masjidframe/VERSION
uname -r
packages(){
 dpkg-query --admindir="$1/var/lib/dpkg" -W -f='${Package}:${Architecture} ${Version} ${Status}\n' |
 awk '$NF=="installed"{print $1,$2}' | sort -k1,1
}
packages "$d/a" > "$d/A"
packages "" > "$d/B"
test -s "$d/A" && test -s "$d/B"
join -a1 -a2 -e absent -o '0 1.2 2.2' "$d/A" "$d/B" | awk '$2!=$3' > "$d/diff"
echo "Changed packages: $(wc -l < "$d/diff")"
echo "Package | slot A | slot B"
grep -Ei 'wayland|mesa|cog|wpe|webkit|javascriptcore|libdrm|libgbm|egl|gles|libgl|libepoxy|vulkan|llvm|libinput|libxkb|libc6|libstdc|libffi|libglib|libgobject|libpixman|libcairo|linux-image|raspi|firmware|libdisplay|libudev|libsystemd|libpng|libjpeg|gstreamer' "$d/diff" || true
echo "Wayland, Cog and WPE versions on B"
grep -E '^(libwayland|cog:|libwpe)' "$d/B" || true
echo "Crash diagnostics available"
for tool in gdb coredumpctl; do command -v "$tool" || echo "$tool absent"; done
journalctl -k -b --no-pager -o short-monotonic | grep -Ei 'segfault|unhandled fault|cog\[|WPEWebProcess|libwayland' | tail -15 || true
if command -v coredumpctl >/dev/null; then
 coredumpctl --no-pager -1 info cog 2>/dev/null | grep -E 'Timestamp:|Signal:|#[0-9]+ ' | head -14 || true
fi
CHECK
