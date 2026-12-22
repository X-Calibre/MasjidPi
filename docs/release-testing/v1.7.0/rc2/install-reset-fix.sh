#!/bin/bash
set -euo pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
[[ $EUID == 0 ]]
src=$(dirname "$(realpath "$0")")
base=/opt/masjidframe-rc2-test
dest=/opt/masjidframe-rc2-reset1
conf=/etc/systemd/system/masjidframe.service.d/90-rc2-test.conf
cd "$base"
exec 9>/run/lock/masjidframe-update.lock
flock -n 9
[[ ! -e /var/lib/masjidframe/reset-pending ]]
ab=$(masjidframe-ab machine-status)
for key in running_slot=a active_slot=a upgrade_available=0; do grep -qxF "$key" <<<"$ab"; done
api(){ curl --noproxy '*' -fsS --max-time 4 "http://127.0.0.1:8080/api/$1"; }
switch_to(){
 install -m644 "$1" "$conf.tmp" && mv -T "$conf.tmp" "$conf" &&
 systemctl daemon-reload && systemctl restart masjidframe || return 1
 for i in {1..40}; do
  if api version 2>/dev/null | jq -e --arg v "$2" '.version==$v' >/dev/null; then
   api system/reset | jq -e '.supported==true' >/dev/null && systemctl restart masjidframe-display && echo "Active: $2"
   return $?
  fi
  sleep 1
 done
 return 1
}
case ${1:-install} in
 restore) cmp "$dest/override" "$conf"; switch_to "$base/override" v1.7.0-rc.2; exit;;
 install) ;;
 *) exit 1;;
esac
cmp override "$conf"
api version | jq -e '.version=="v1.7.0-rc.2"' >/dev/null
[[ ! -e $dest ]]
stage=$(mktemp -d /opt/.reset-install.XXXXXXXX)
trap 'if [[ -d $stage ]]; then rm -rf -- "$stage"; fi' EXIT
cp "$src/reset-arm64" "$stage/masjidframe"
chmod 755 "$stage/masjidframe"
cd "$stage"
echo '78448cffdd0c256225fc4eae650b752982675657af198f63f20c1c12d6f71ce8  masjidframe' | sha256sum -c -
cp -a "$base/frontend" .
cd frontend
sha256sum -c <<'CHECK'
89f7bbbc237dd00ce136325dd596c56d6a1521b469d329fbcefa179582fbce41  reset-settings.css
565eb090c2d13a9c75007826798cab4b2e430e6167863e4b7e22096df990b28d  masjidboard.html
967b6cadad543eca3c6f53bd0ed8ee59551d9d8d8ffb0372c668a1af0f2a8adb  updates.html
c4f8b0d6ce4a215e09c8ff19172b1db15c65f083dbbc824ee6ec4eadcb9fd068  reset-settings-live.js
CHECK
mv reset-settings-live.js reset-settings.js
sed -i 's/hold3/hold5/g;s/reset-settings-live.js/reset-settings.js/g' masjidboard.html updates.html
cat >reset-settings.css <<'CSS'
.reset-settings[hidden] { display:none; }
.reset-confirm {
    box-sizing:border-box;
    width:min(32em, 92vw);
    max-height:90vh;
    overflow:auto;
    margin:auto;
    border:0;
    border-radius:18px;
    padding:1.5em;
    background:var(--appliance-panel, var(--card));
    color:var(--appliance-text, var(--text));
    font:inherit;
    line-height:1.45;
    text-align:left;
}
.appliance-720-layout .reset-confirm { font-size:25px; }
.reset-confirm::backdrop { background:rgba(0,0,0,.68); }
.reset-confirm [role=status] {
    height:4.35em;
    overflow:auto;
    overflow-wrap:anywhere;
}
.reset-confirm h2 { margin:0; font-size:1.4em; }
.reset-confirm p { margin:1em 0; }
.reset-confirm button, .reset-settings button[data-reset-open] {
    display:block;
    width:100%;
    border:1px solid currentColor;
    border-radius:12px;
    padding:1em;
    margin:0;
    color:inherit;
    background:transparent;
    font:inherit;
    font-weight:700;
    cursor:pointer;
}
.appliance-720-layout .reset-settings button[data-reset-open] { font-size:21px; }
.reset-settings button[data-reset-open], .reset-confirm button[data-hold] {
    border:0;
    background:#992331;
    color:white;
}
.reset-confirm button[data-hold] {
    touch-action:none;
    transition:none;
    -webkit-touch-callout:none;
    -webkit-user-select:none;
    user-select:none;
    margin-bottom:.75em;
    position:relative;
    overflow:hidden;
    isolation:isolate;
    background-color:#631827;
}
.reset-confirm button[data-hold]::before {
    content:"";
    position:absolute;
    inset:0;
    z-index:-1;
    pointer-events:none;
    background:#ca303e;
    transform-origin:left center;
    transform:scaleX(0);
}
.reset-confirm button[data-hold].holding::before {
    animation:reset-hold-fill 5s linear forwards;
}
@keyframes reset-hold-fill {
    from { transform:scaleX(0); }
    to { transform:scaleX(1); }
}
.reset-confirm button:disabled { opacity:.65; cursor:wait; }
CSS
sha256sum -c <<'CHECK'
44348ba8fd8463abd98aa3ef835c9777f1aa670b420c873a2e0c9c46a4dbd72d  reset-settings.css
c4f8b0d6ce4a215e09c8ff19172b1db15c65f083dbbc824ee6ec4eadcb9fd068  reset-settings.js
37c56fd928fc83651ac9d27f2a2639d4c328072b1c4a28f95ebe4d35e60a77dc  masjidboard.html
9f7329314e01af425f63859752f461d69a444f413c5e9bd545717facc4ba1451  updates.html
CHECK
cd ..
sed "s|$base/|$dest/|g" "$base/override" >override
echo 'Environment=MASJIDFRAME_RESET_HOST=masjidframe.example.invalid' >>override
[[ $(./masjidframe --version) == v1.7.0-rc.2+reset.1 ]]
mv -T "$stage" "$dest"
sync -f "$dest"
if ! switch_to "$dest/override" v1.7.0-rc.2+reset.1; then
 echo 'Startup failed. Restoring RC2.'
 switch_to "$base/override" v1.7.0-rc.2
 exit 1
fi
