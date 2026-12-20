#!/bin/bash
set -Eeuo pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
fail(){ echo "STOP: $*" >&2; exit 1; }
[[ $EUID == 0 ]] || fail "Run with sudo bash."
mode=${1:-check}
case "$mode" in check|install|restore) ;; *) fail "Use check, install or restore";; esac
home=/opt/masjidframe
root=/opt/masjidframe-rc2-test
conf=/etc/systemd/system/masjidframe.service.d/90-rc2-test.conf
data=/var/lib/masjidframe
pkg=masjidframe-v1.7.0-rc.2-linux-arm64
archive=$(dirname "$(realpath "$0")")/$pkg.tar.gz
api(){ curl --noproxy '*' -fsS --max-time 4 "http://127.0.0.1:8080/api/$1"; }
waitfor(){
 for i in {1..40}; do
   if api version 2>/dev/null | jq -e --arg ver "$1" '.version==$ver' >/dev/null; then return 0; fi
   sleep 1
 done
 return 1
}
stable(){
 local ab
 ab=$(masjidframe-ab machine-status) || return 1
 for key in running_slot=a active_slot=a upgrade_available=0; do grep -Fxq "$key" <<<"$ab" || return 1; done
 [[ ! -e $data/reset-pending ]]
}
restore(){
 systemctl stop masjidframe-display masjidframe || return 1
 rm -- "$conf" || return 1
 systemctl daemon-reload && systemctl start masjidframe && waitfor v1.6.9-image && systemctl start masjidframe-display && echo "Original application restored. RC2 files retained in $root."
}
exec 8>/run/masjidframe-rc2-test.lock
flock -n 8 || fail "Trial script busy"
exec 9>/run/lock/masjidframe-update.lock
flock -n 9 || fail "Update busy"
[[ $(findmnt -no SOURCE /) == /dev/mmcblk0p2 && $(findmnt -no SOURCE /persistent) == /dev/mmcblk0p4 ]] && mountpoint -q "$data" || fail "Unexpected partitions"
stable || fail "Slot unstable or reset pending"
[[ $("$home/bin/masjidframe" --version) == v1.6.9-image ]] || fail "Unexpected base"
if [[ $mode == restore ]]; then
 cmp "$root/override" "$conf" || fail "Override absent or changed"
 restore
 exit 0
fi
[[ ! -e $conf && ! -e $root ]] || fail "RC2 files already present"
[[ $(uname -m) == aarch64 ]] && grep -aq 'Raspberry Pi 3 Model B Rev 1.2' /proc/device-tree/model || fail "Unexpected hardware"
for svc in masjidframe masjidframe-display; do
 systemctl is-enabled --quiet "$svc" && systemctl is-active --quiet "$svc" || fail "Stop temporary trial first and check $svc"
done
grep -Fxq 'MASJIDPI_COMPONENTS=listen,board' /etc/masjidframe/components.env
for cmd in nmcli timedatectl jq; do command -v "$cmd" >/dev/null; done
waitfor v1.6.9-image || fail "Expected original app running"
api update/status | jq -e '(.installation.status // "") as $s | (["installing","reboot_pending","probation"] | index($s)) == null' >/dev/null || fail "Check update status"
(( $(df -Pk /opt | awk 'END{print $4}') > 131072 )) || fail "Low space"
tmp=$(mktemp -d /opt/.rc2-stage.XXXXXXXX)
rollback=no
finish(){
 result=$?
 trap - EXIT
 if [[ $rollback == yes ]]; then
   if [[ -e $conf ]]; then restore || echo "Recovery failed. Inspect systemctl status masjidframe."
   else systemctl start masjidframe masjidframe-display; fi
 fi
 if [[ -d $tmp ]]; then rm -rf --one-file-system -- "$tmp"; fi
 exit "$result"
}
trap finish EXIT
cp "$archive" "$tmp/package.tgz"
cd "$tmp"
echo '0e4c587cb0b5c93cb6dd42121d93800ec662814d5ddf43df7371bf5a10da98ff  package.tgz' | sha256sum -c -
tar --no-same-owner -xzf package.tgz --strip-components=1 "$pkg/masjidframe" "$pkg/frontend"
rm package.tgz
chmod 755 masjidframe
[[ $(./masjidframe --version) == v1.7.0-rc.2 ]] || fail "Wrong build"
(
cd frontend
stage=$(mktemp -d ./.dhuhr.XXXXXX)
trap 'rm -f "$stage/masjidboard.html" "$stage/masjidboard-appliance-720.css"; rmdir "$stage"' EXIT
echo '74cd43c441849a811fb262ee145974a97e7de116a8c7732cb0e5ab809e3ae340  masjidboard-appliance-720.css' | sha256sum -c -
{
head -n 57 masjidboard-appliance-720.css
cat <<'END_CHANGE'
/* The 11-row card has 22px spare above the footer. Use 16px for Dhuhr. */
.appliance-720-layout .appliance-daily-row:has(> .appliance-special-dhuhr) {
    height:80px;
}
.appliance-720-layout .appliance-special-dhuhr {
    font-size:inherit;
    line-height:40px;
END_CHANGE
tail -n 743 masjidboard-appliance-720.css
} > "$stage/masjidboard-appliance-720.css"
chmod --reference=masjidboard-appliance-720.css "$stage/masjidboard-appliance-720.css"
echo "4c510c267e5ddac4c9627d4f7e260e5f3f81ae82901f8a47355175e8919eebef  $stage/masjidboard-appliance-720.css" | sha256sum -c -
echo 'f748f570aa70e41b589fdc7195ae0ad1193e45f3c75fdc5948c1a3cb4b0726d8  masjidboard.html' | sha256sum -c -
{
head -n 13 masjidboard.html
cat <<'END_CHANGE'
    <link rel="stylesheet" href="masjidboard-appliance-720.css?v=20261218-dhuhr-large">
END_CHANGE
tail -n 259 masjidboard.html
} > "$stage/masjidboard.html"
chmod --reference=masjidboard.html "$stage/masjidboard.html"
echo "1474740fc5b93b61ea7cbb5351dd6d5b8039f23e92a1bea41239b9c50290da65  $stage/masjidboard.html" | sha256sum -c -
mv "$stage/masjidboard-appliance-720.css" .
mv "$stage/masjidboard.html" .
)
cat > override <<'UNIT'
[Service]
ExecStart=
ExecStart=/opt/masjidframe-rc2-test/masjidframe
BindReadOnlyPaths=/opt/masjidframe-rc2-test/frontend:/opt/masjidframe/frontend
Environment=MASJIDFRAME_APPLIANCE_UPDATES=disabled
UNIT
echo "Preflight passed, including larger Dhuhr."
[[ $mode == install ]] || exit 0
mkdir -p "$(dirname "$conf")"
mv -T "$tmp" "$root"
sync -f "$root"
rollback=yes
systemctl stop masjidframe-display masjidframe
stable || fail "Slot changed or reset pending"
pending=$(mktemp "$conf.XXXXXXXX")
install -m 644 "$root/override" "$pending"
mv -T "$pending" "$conf"
systemctl daemon-reload
systemctl start masjidframe
waitfor v1.7.0-rc.2 || fail "RC2 startup failed"
pid=$(systemctl show -p MainPID --value masjidframe)
[[ $root/frontend -ef /proc/$pid/root$home/frontend ]] || fail "Wrong frontend"
api system/reset | jq -e '.supported==true' || fail "Reset unavailable"
systemctl start masjidframe-display
sleep 3
systemctl is-active --quiet masjidframe-display
sync
rollback=no
echo "Persistent RC2 active. Reset supported. No reset requested."
