#!/bin/bash
set -euo pipefail
export PATH="/usr/local/sbin:/usr/sbin:/sbin:$PATH"
cd "$(dirname "$(realpath "$0")")/source"
v=v1.7.0-rc.4
mode=${1:-check}
case "$mode" in check|image|sign|all) ;; *) echo "Use check, image, sign or all"; exit 2;; esac
gen=${IMAGE_GEN_DIR:-$HOME/rpi-image-gen}
ub=${UBOOT_DIR:-$HOME/masjidframe-u-boot-source/u-boot-2025.01}
key=${SIGNING_KEY:-$PWD/appliance-image/update/masjidframe-update-private.key}
fail(){ echo "STOP: $*" >&2; exit 1; }
[[ $(git rev-parse HEAD) == fbc6564e5ac994cb1f1c62a9b4ebb8149978fa0c && $(git describe --tags --always --dirty) == "$v" && -z $(git status --porcelain) ]] || fail "Expected clean RC4 source"
[[ $(jq -r .version version.json) == "$v" ]] || fail "Incorrect version"
echo "Verified $v source"
unset ALLOW_UNPINNED_RPI_IMAGE_GEN
if [[ $mode != sign ]]; then
 [[ -x "$gen/rpi-image-gen" && $(git -C "$gen" rev-parse HEAD) == d1021e82dd578b588cc3b4d45cd7b4b86e57b796 ]] || fail "Set IMAGE_GEN_DIR to the pinned rpi-image-gen checkout"
 [[ -f "$ub/debian/changelog" && $(cd "$ub" && dpkg-parsechangelog -S Version) == 2025.01-3+deb13u1 ]] || fail "Set UBOOT_DIR to the expected Debian U-Boot source"
 for cmd in go qemu-aarch64 aarch64-linux-gnu-gcc file zstd; do command -v "$cmd" >/dev/null || fail "Missing $cmd"; done
 (cd backend && go version && go mod verify)
fi
if [[ $mode != image ]]; then
 for cmd in mcopy debugfs zstd minisign; do command -v "$cmd" >/dev/null || fail "Missing $cmd"; done
 [[ -f "$key" && -r "$key" ]] || fail "Set SIGNING_KEY to the existing local signing key path"
fi
df -h .
if [[ $mode == check ]]; then echo "Build inputs found"; exit 0; fi
out="$PWD/../artifacts"
mkdir -p "$out" work
name="masjidframe-$v-pi3-ab.img.zst"
if [[ $mode != sign ]]; then
 [[ ! -e "$out/$name" ]] || fail "Image already staged"
 MASJIDFRAME_IMAGE_VERSION="$v-image" ./appliance-image/build-pi3-ab-prototype.sh "$gen" "$PWD/appliance-image/config/pi3-ab-prototype.yaml" "$ub"
fi
img="work/deploy-$v/masjidframe-pi3-ab-prototype.img.zst"
[[ -s "$img" ]] || fail "Missing $img"
zstd -t "$img"
size=$(zstd -dc "$img" | wc -c)
[[ $size == 14235467776 ]] || fail "Unexpected image size $size"
if [[ ! -e "$out/$name" ]]; then cp --reflink=auto "$img" "$out/$name"; fi
cmp "$img" "$out/$name"
(cd "$out" && sha256sum "$name" >"$name.sha256" && sha256sum -c "$name.sha256")
root=work/image-masjidframe-pi3-ab-prototype
for f in pi3-slot-tree.sh masjidframe-ab; do
 debugfs -R "cat /usr/local/sbin/$f" "$root/system_a.ext4" 2>/dev/null | cmp - "appliance-image/u-boot/$f" || fail "Check installed $f"
done
for path in / /slots/a/ /slots/b/; do
 mcopy -i "$root/boot.vfat" "::${path}bcm2710-rpi-3-b.dtb" - | sha256sum | grep -q '^f8c5188a8e16ed64455491898fc9292f5a95e849e7e9909856c4198ff1b38a01 ' || fail "Unexpected device tree in $path"
done
if [[ $mode == image ]]; then exit 0; fi
bundle="masjidframe-update-$v-pi3.tar.zst"
[[ ! -e "$out/$bundle" && ! -e "$out/$bundle.minisig" ]] || fail "Release files already staged"
root=work/image-masjidframe-pi3-ab-prototype
debugfs -R 'cat /usr/share/masjidframe/update/release.json' "$root/system_a.ext4" 2>/dev/null | jq -e --arg v "$v" '.runtime_version==($v+"-image") and .release_version==$v' >/dev/null
./appliance-image/update/build-update-bundle.sh "$v" "$root" "$key"
minisign -Vm "work/update-bundles/$bundle" -p appliance-image/update/masjidframe-update.pub
zstd -t "work/update-bundles/$bundle"
MASJIDFRAME_UPDATE_PUBLIC_KEY="$PWD/appliance-image/update/masjidframe-update.pub" ./appliance-image/update/masjidframe-update verify "work/update-bundles/$bundle" "work/update-bundles/$bundle.minisig"
cp "work/update-bundles/$bundle"{,.minisig} "$out/"
(cd "$out" && sha256sum "$name" "$name.sha256" "$bundle" "$bundle.minisig" > SHA256SUMS && sha256sum -c SHA256SUMS)
echo "Verified files in $out"
