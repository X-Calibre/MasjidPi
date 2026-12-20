#!/bin/bash
set -euo pipefail
systemctl is-active --quiet masjidframe-rc2.service
cd /run/masjidframe-rc2-test/frontend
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
systemctl restart masjidframe-display.service
