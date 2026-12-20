#!/bin/bash
set -euo pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
boot=/boot/firmware
name=bcm2710-rpi-3-b.dtb
orig=f8c5188a8e16ed64455491898fc9292f5a95e849e7e9909856c4198ff1b38a01
legacy=8f0211dde9c2066472e1dd6d3c1d3b981b31256bddf642a6ea24e4128235626a
backup=rc3-original.dtb
fail(){ echo "STOP: $*" >&2; exit 1; }
hash(){ sha256sum "$1" | cut -d' ' -f1; }
[[ $EUID == 0 ]] || fail 'Run with sudo bash'
case ${1:-check} in check|apply|restore|status) ;; *) fail 'Use check, apply, status or restore';; esac
exec 9>/run/lock/masjidframe-update.lock
flock -n 9 || fail 'Update lock busy'
[[ $(findmnt -no SOURCE /) == /dev/mmcblk0p2 && $(findmnt -no SOURCE "$boot") == /dev/mmcblk0p1 ]] || fail 'Unexpected partition layout'
cd "$boot"
[[ $(cat /opt/masjidframe/VERSION) == v1.7.0-rc.3-image && $(uname -r) == 6.18.65+rpt-rpi-v8 ]] || fail 'Expected fresh RC3'
ab=$(masjidframe-ab machine-status)
echo "$ab"
for line in running_slot=a active_slot=a rollback_slot=a upgrade_available=0 bootcount=0; do
 grep -qxF "$line" <<<"$ab" || fail 'Expected stable A'
done
for slot in a b; do
 [[ $(hash "slots/$slot/$name") == "$orig" ]] || fail 'Unexpected slot DTB'
done
[[ $(hash slots/a/kernel8-uboot.img) == 9603efd93e0c1e778463fe69d4461d740aacdda4043471a350d658f583542caf ]] || fail 'Unexpected kernel'
current=$(hash "$name")
echo "Shared DTB: $current"
echo "Live GPU:"
tr '\0' '\n' < /sys/firmware/devicetree/base/soc/v3d@7ec00000/compatible
readlink /sys/bus/platform/devices/3fc00000.v3d/driver || echo 'V3D unbound'
systemctl show masjidframe-display -p ActiveState -p NRestarts -p SubState -p Result
case ${1:-check} in
 status) journalctl -b -u masjidframe-display -n 12 --no-pager; exit;;
 check|apply)
 [[ $current == "$orig" ]] || fail 'Expected original shared DTB'
 [[ $(hash config.txt) == 0d8fb3677f65772580cb95c8310197a1adc6bf887047d2d9bb0b8f9599c55d82 ]] || fail 'Unexpected boot configuration'
 [[ ! -e $backup || $(hash "$backup") == "$orig" ]] || fail 'Unexpected backup'
 if [[ ${1:-check} == check ]]; then echo 'Fresh RC3 checks passed'; exit; fi
 expected=$legacy;;
 restore)
 [[ $current == "$legacy" ]] || fail 'Expected test DTB'
 expected=$orig;;
esac
ro=no
tmp=
cleanup(){
 if [[ -n $tmp ]]; then rm -f -- "$tmp"; fi
 if [[ $ro == yes ]]; then mount -o remount,ro "$boot"; fi
}
trap cleanup EXIT
if [[ ,$(findmnt -no OPTIONS "$boot"), == *,ro,* ]]; then
 mount -o remount,rw "$boot"
 ro=yes
fi
tmp=$(mktemp "$boot/rc3tmp.XXXXXXXX")
if [[ $1 == apply ]]; then
 if [[ ! -e $backup ]]; then cp "$name" "$backup"; fi
 sync -f "$boot"
 [[ $(hash "$backup") == "$orig" ]] || fail 'Backup check failed'
 base64 -d <<'DATA' | gzip -dc >"$tmp"
H4sIAAAAAAACA8U9C5AcR3Wz95fuTj7rZ1uW7bNlW7as8e7s7t2tZAufLPmjWJKFJCO+Gc/Nzt0N
2tld7+zeB4wQYDAfE0gMxHGRCnFVIDEJIQ6hIFTARVEpHArKBZUUgbiKSmIXIYGCIlQRqjDp15+Z
1z09s3s6G2/Vzqf79evXr7tfv+5+/ebZ8Rd/bBgPf8kwjLsNY/UH5H4D+V9M/hMG/Y1/n4Q/Zki/
CUPzy/F7P/nvgoeWEzbnvFZrtenvLZlBo+rVzDljruUGe+fcoFgpzUTwl5D/6EkBP3nCnyxNHoME
k7dHMAOcrhx6n1Te9/L3nFPzndALRdpt5H8gHzbcfOi1fKc2O+MVralCuYBoBpg7FJiCVShgmM3k
f4zCOJ0VjkQAQPwo+b+a4Wh06tUofJD8z0A4wnUF+b+BwlYDx3Qb9XarUat5LYK2UJiR8wV+2hTW
r7cJizrNtppirshTCH5WKfyy03YXq40FAgNlQTBQloDCtOosuiyVZTv5t2l84Pi1ucYKy6ZSQTBb
yP9BCrPQ9BuUY1IewNN3dOEpwDzcpW6A1g8yWgKXIilKtEL8R1B8KSaDxm8l/8dEfL0lQYj0f9wF
/xOM/8WQxpekeODDJ3m8Wwg6K3CflXn9aRFP0lcUXkP6zybSW1L6z2ekh/i/Zzxs+pS+ZPxXcDxh
cEWJ/5oS7yrxz9D4TjhH4vdVZP4Okf838zWvGsZhI+T/bZpmfg63qX+mYe1FrxXwypZ5PU7+z7E+
tuI3vda80g6el/gg979ryf9HCTrhxZq18h5kWvfajLEAfxX5/6+ufebnah2v3Wi0FyX58yL5F8m/
D2SMu9gIvXoUT2RTboihKey3rClSqnoF0X6GxG92G4QEr962m41G7YB1bLJSnCrcXG/ZHafVDg9Y
k2G9ajPpOHWzV3fmap696DnV5mKj7oUHCpPuQqvRadpVP4S4A4EXNFqrCRpnBI0tj1C05FXNGLAX
WQqPlys4b4PAml/vrOx1AycuFx0MwkWnRXIBSQYlQ/nkrhmIYQHFbvRcUPKY5XRT2nkTMd8CRecJ
3GbH5OE4j9sRn+H9teTxh+h9nuPk7TK39Jvf/PoFY+jI/Ur+B2m+Lb8ZGgme3i7yd1t+W8nvXUbu
rz6L3j+E4jeQ98chje8yonEZXcIsv75gBo7IUsrzEIKl8HwIEWONEfpBs+aZc52w53HyUqjbc6JC
OdNn43FdwPzJ05wggMPwCo2HKc/8gI9DJSz/d8ADGvGnzHA1bHuBSeElWZF78pxRwDQQmnOfQXpF
Dv37UHkEz79oXHT7LOL5M7yPVDV8vSNqYytNSnVZHpMuTtBNAI0EvZRrkyhM0DvaIx13Ru2gSZp0
nY7CFhqXtiboYIC47T2LeMHompjgZNGwMgl7DuVr8HuO3/u4fmLwe47f+1Ae/8llPKZ9RNCuVw8i
eS3THxDIBB+/cJ43QcxHQ27DuR9r+HeVoCGpfqTkD4Bq/pRVxueUdtfH20Efx9PHx+k+Xi9Chv1f
TFPfBsQ3eNyG4vagOFJBfbeQ+zDSn6dZXO6jJO6uI4ftU4cPGnA7dNS468SRe4v0WqLXMr1O0es0
vc7Qa4Ve99GrVWA3i91YcoultxgCi2GwGAqL4bAYEothKTIsRYalyLAUGZYiw1JkWIoMS3HGOH7I
OHrwuH3yvuP27ffee9o4dPpUwTgJl9OvPUye4HLqsGUfOnoPux87TO+HD54+WIierOipGD2VjBNn
jhXse+87DQ8Wfbjj9N0U05kjdx7hKAHLoaPkcuzEKco/9kD4eeowgNgn6cOxw+yB5hs/WvFjMX4s
kcdk+4P6y1WbPm1WqN0RWdF3BrVh1Jdo3xriaUeYjDA2cpkxxvWfTeR/EReGF/P2t4W3u21cj7qE
yWnjMi5n0Xjd52j6612ir3hEx6UEF4tI3lN6e8E7rOC9O4G3VFbxXsPnMKCfXUf+15P/7hS8kKah
jJP4j/M+ksi7XFHzhmqxuN5WYvLQmOpSpq2xXHFrZwsMs1z/FPeAgmdAwfM7Eh6L4pnS4Bnsguce
DZ5yMYlnTxc8R3V4ykk8e7vgOSbhKVI805pyDXXBc1yDp1xK4rkpHU/UVjDeewVemE7587h7Crkv
9c8sGq/Q4CpWkrh2ctgsXCc0uDD/RxD/TQXXoILrSoSL1WQxgadP1pG0NL06gadc7oUeVb6cFHje
3HYW1iFf+hW8pwTephtQtFYFzz0oXlU+ZpX3tIqvmMQn6vJKrmNklfu+SDevkglhG0mhtcshldbx
CHfTZ1JoBq9pULy6cSQL52sSOEtTKs5uslrFeQbhZG3ImlbLnzaWZdX9axFeLh0KKl5Yr7yRy76b
Utqqivd1Ai9MuxkTrLJGPohxOKvsr5dxue2QzOQVHowoPMgae96Qiq9UUPHp2ucwgmlwXKp8fGOy
/KWipvygGV/dBb+hGZffpME/rcEv2lhW//rddH5UVHy6tqriszE+a211r5bzfhnXmutexeckaeu5
XlRcc6m09daOVHxukraybkwV/TELVzWVtnJRxbdHM/6r+Dw0hplhzVny8EjR+1ih9sX5xJhWTshf
rNML/T2L1oVo/FkOuOgpqvrOWBeZs5jEUVFxbO5Ch5/AEcvWAVSXWXS8GeHgXamk4hjvguNsEsc+
FceWLmWpJXCULRXHjV3oCJI4plQcZhccdYGDzAltqzLnt2236VQXfTvWQPvZuLam+WHavDBtPpgi
/7S6ciOT5linPKHolC8zrZS2ZpK2iJEXwse1zrOzaHtAT1txrfx6KWlqSTRNJ/h14mXiVxZNoZ6m
iE93v8R8yqKlnaRF2z/Xwqe1tPcs2jqZtMX9sBd+vVQ0LeH11Uan3W1+n1PSL4v0Tq2NdYWdyti5
1jnMCp7D2E2/jvZrxjjuXnFdJOFyQ4RO0kNGZP1AW94JPL+/wPWGVTwf1+DoZU6/PcYRrmeuvCme
2/oNhc8v99re5SLvuXaU83rWhDZK84i4MC/FfGeDpM/KuA2OWzw76Lmh4Nki40El713/z6LzLVF/
7EgV2k1/78bbSWmPMmnq0c/bheG0gr3NWsGyTGfFj9/YU8sPPNer1RL7M6JbSftDfUh/mOB7XCOc
hyNoj4bIvb5V4KdbO2s4zTkblhqVtcp3G9dOXIzq5ePo+W8Qf75U9eadTq2NefYMkjXc1if3TOOs
s6rh0/W0PUumBcn9xnKpXKqYc8oec993jE0TWMY9J/aADckOo+9/lDAow697oG0/rsOkGUzKfiRb
9FLqS2w3J+rrUhT2nFJPOtpIfD/wZmwynkeQMvZvb62Y7RWpDP2Tcjvt3yOXsf9WZT8R72nq6naA
1+24wqebkWxVTIFS9o65EJZ5RJNcq+HHVV32jicETzgdY2g8oLwhjGkpvLlHGUfSyrpJKesNaGxU
zIpSykoAk2WdTeu/2zPaQ5odg7EG/og5+XAGf7L6tdCd+NjV/0akq+T487BGD7iR86zqLc1iftH9
XhYu2Y88qfTHrHJDfXrD4etmlTzfiuoK8rV6zDe3znwfxHKDmWUVkVlWap9wk+3kRFo72fYytBNm
M5J7zyeU8uxEejgtS6VbWaq6Ng8mDcYjmvFpK7/vje14+lbdRsszmv6KV+uFbkrn2yI6Q0bnvqSt
qkJn6BcSdH7Y4Pq0yvOB3tuFZINyKSrrNfye53cLj8nNxVXDC12niUse2cb2LwO59txq2zPoU7Xa
KkZPPdQvjB3v57RfrPBuINaDVDPelDomgBllZry8GtovLWdWW30R2ZPkNCavwk4ykb8JSoxaf1ef
mNXYzuTQXqSgYzOiXzfWdtN1xBixRSnL7nXpNP0PrVen6dZPbpF004T5a2SDnOS3biy7+sT5NfA7
t34ZRctwLkm/e6H0P70G+vteIvrfjtZWqaxyu/U3ApiUqdQi8QZN/7oS9fnHlDAYt/6871c/PY/e
/wHpTN1oPy/rxNi0PLI5VmzcAjehJLu+XJaCkaYjX6kp384eZJ3QeUa76Ml7etQFt6br1pQvecGX
xSXQg8sqX5J1SgATdUpNKO/X8SHXY/28Qx4HZ1Q6tOOgpdLBrDsf0dAx9hKMg7v4vcDvxTWOg1Y0
DlrROGhdwDi4WeHdYGR/SnlXUXmXnO916r7rBEjXJrw7z4a9c+cnDdROSDvs/zoHdwPf0NUxWj/s
/zaSNxm6fcRTk8u9gVjH7VutNY2lZkdb9jGl7GUqjxpiSEU22ZwX1gXxYkLwYmCNvBheBy9uXiMv
1DltKY0XyeMma9Dnz89ie+6XW5/PkmXbu+j8N0XrbonjLZryzhQqJgFU6uLJc48xqs9ReTaB48QY
u0Fjj9FNpjzH1+pFeVYb7QUsz19A6yoEf/9/E9KKJggViWf9vwCSw8Z8O0U2qGv/7+T8sNA5JOhD
BgkrF8t7901Z5QuZS+bkYzgJvJ5bKGThBdrepZ6LyDhClzJnE0dYsB16k0/5adh5VG8T/C7KJHS7
Lfy+ld+38ft2fr+E3y/l98v4fQe/X97lLsZ9G+qPkFwwyMWCSxEuJbiU4TIFl2m4zMClApd9FJgl
oWksmsiiqSyazOTndpxaDbe5gUGZ5wOk/G+fUupgLJIRXY8kivFQqoNp02kFbrtVM31XqYen8DpA
lh29OPN5mSJjRjT6SnRuRH8kMkWXawbqu7lcxfJl4HqFV/vRO5MLVBTktp4zPoHX/IZhTCDoHS5J
xNkDIQ+38fsV/H4Jv29HeymrS6Wq0SRzSNsPnAXPWCxOlw0/bCLeDdyl8GFvdDYscewzpa8QwERf
mZg10NoYlu1XKPmZke4Pys2SU1vy6BRgGvXPy5J8j4ALyXnA/Wm683iPOuNDKTTN9EiTlaSpmUbT
ph5perdy7k05Gqmd583gw3DyPG8ybS0C2dsO2F3WBARtCX3ggtb3zp/4beoDaWP9DlGWJY+VZbpb
WQhgsiz3q2V5jpfjIk35Ll+Djq7aoL1H21YrPbfVYpL21La6sce2+nA096sGoCzv05yXVuZ+Va72
Irn44Umqdpw7fx7TM4HoEWfMNqA22+F1iHXgbRxmG5IBdF2VTaiizKW58oZ4XRD0o+10T9RsrfQ4
p/o6xbpY1dXhYKzXDKzyOfmARo+pRG2xVCVsdNX513jExyW3bIKwhz+uy6cNXZ/KobrEdG3sXq6I
n+p5g/fGtiCdjL7ilnvrmwPv0uic78vUKdgSA25n2xI6Rc0ySdpEf501pPWWtegUgrbL0DqQ4kLg
t74OdKHrPRD0WPZ+a+oc6vKM9aAucxjKvwLVvfx5H+n9qn6/WV4zLu4z5wPHTeJ6Px6T5v1WsEzU
2LMBrENNq33oCtUXSavpmyKNSRIl5OP9qXUygdrvJ1H77SYvPxCt31JxOd19rSwM/AugC7eVPZo1
0T14TRTt5eH2NJDRnrqV85FoXyV23ZCyPp3w7cDGBINNos/9QBoT1P36bnRY2A4rYFs3ka8CsBEn
YWSIrMP0Yw1z8YHP9bAWC2t6X6L2X+Riu6FvV0Nf2fd4RtaTB74ir1fTMuwR+lbBWM9eMcX1Qay/
WcZ69oApvt/T9T8Ed4Pa50S1R7DccUEwX8X8fUY+h0DzGqJrcrWGezbE9oMy/qg/x4C6NVmBc1s0
7rp+Q+2HGK8SL9J/KDp3utIUJ8ojfwdauuRz51nnxsG+867bT9v3HjfOHIXrqdMHT993yj56x2Fx
rtq4+/CxI/bdJw7bx41DB4/ZcPC6ED1ZxokzJ+2j956xj/ei249GvPBb7ZjMlH1IGahbWbLyfRVu
Q83GMvYHsSOt/ShwGt8E6nyc5nWx3leBdH7l+oQuseQu+g+o6g0EJfwXgBy9VeO/oK+HcXVSofXD
2OY28IJ0GYoAkv4MJoyof87JvlqkdczYN4/Ky6y6+/3YH4lwc9WTXP4Dka6+FBF+ob5MGA670W4q
a/TqWM8hUuy+Inn6dA/lflSi33Y7zPRtXXnn0Dw9K+996pqnIhPXykPmT6d21myErrQOO0/mTFUm
SFU5ivXKZZSOzrVz1/5Spbk/pvWsWDJfez7Senfuizs/XlHzuUSSJYuRn6NNfF3ZrDea5orr+Uvy
eP6shs+XRjpMKzCbQTTXuU7Yr7qNVttbMZ2pEo3GQTMiQZf1yQ3YBkXxhTMh8iH/pZnYU44O3ySS
NdinSz/CP4B0/+/H/mY64Rr0CBI38LwkG8OgqeHdRzhuRWcZ+LkbzxkvSvIxVb8ZhXxDoqiZbRAp
WM4N/IbDfTdOOzjBtuuj9yuQrQO85/l+vni/VYE/osC/QdZBBxdlu2ta5msQTxXdas3lzq2h3D94
hcu9C5e7uL5y962h3D98hct9LS53aX3l7l9DuX/6Cpf7OlHuWtF0HXfRU/z/GTRQ0gsHVxHOzXSU
i9+vUmiw0J4PvD+sOb9wtTT+OYFlt7yFTs1pN1qy/IyCTTrKIP1k8FFIZxIAeV1k8ImMMXiM27mO
GrGvLEzXtESTfL6g17Gum+70UZRH4QLLXcgod7f8Pybl//KU8Q9RHna1EwSrdkRwtzJu4mU0aTpT
SpelV02JPG27sURUN7/qhbYt8+jv0PPX0PO30PO/xWdSB5+HcYFywpxveQ90vLq7up/2l13a0Gu1
oddpQ0V+P0F6H9hAXR+2nXZH1gehD+3WhEOd35AMH6S260o4zAFhrWtnHL4HgUQ4Pw12FJq8Pq8P
H+rThJO8hjZ2yQtgQFfZqeVODAPy5aYuMGYPMPt7gLmnCz1buc+DvZ7Tqq2aYgf6NswnmA6ZCj+I
LjoE/kBuproXNE+WyVRhP/YROLQYwcw3Wq5nkonhbWjeONSJ4kmMWfMDv70fz33JWDX0zgim6s11
FqI4AjcE65f5FBoKGbRBuWA90tLU8+NgB1clOvb8XOGAwZ0Id2S+fjKGsdJgnophijqYAwTmy2Dj
FK7WmY+wcD/JkO+04VC6c4EDKgcUu2PA9fX14MrJuEAfL2txlVVc5W50Pb8eXDmpLw/BRG5KqbPL
CTIAm4J0DA97jDMS6YdB95nWpIe51XScflqXnsQMw1rMzFyj0XZaC+EBvlAb+cVteq3QD9kxcrvR
aTc77fBAHecPmlYlKXOGYeK4I9kWh2GhbEdG/yWayzCc/dnXWsZ9dhj8X9ys4NtCwqEv31xv1Mko
FDSWYLS7LYonk+BhOIe5n2Tn1My5qulUqy0vDKGjG/vnnVptziGExBG3HaCk3KJNcEt6gphOGB/2
K3SS+d0wjA/7AwdMxT2vykp8i/Lez9aPhz+G6+StjfqB3dm+ivW+jKuBf8DavbcxP98tfSE1fWH3
22TdYxjOa96KGrgI/4s4vILWFofB3/2tzJcxX5Uz2y1/YQHPwyH9N6BvafB+Nw6X8P4IwjPw8vVy
orVESoxdWir1pN9AH/lVrLuMbDKKr0e2DSPXy++Dj3LEWNd5LIWGqaXCBdJw9J5ZiQbpffBRjhjT
8EfRWix1Sa2ejxv4ueLTGq/RRTyMXY1TGNAZjAU6tkk+yEWej/M0puPi9deRVx08dBq/HybtEumM
IyeDQDpnAWdUXuBr14ZGl7wV0Wc2l1tSXifOnFTxjBqxD1gdDUNAg19vdtrJvA7guZBth6vBXKPG
NVeua48s5tGHEGJ+jjTzsfNyvr4zspzXOAuPZffIg2p8XnYGLuDO5yXH3XnFZTeFI/O4kUfS4fLI
BbfYTxp5PANedaOd9s0FoiuNfIr5n084rOb7zyOfY/EJx9Bcl8ox3/Qah83GS/fdBDKfH/lCMj6v
uJoVPuxHvqqBVdy8RrDfyoItlSXY72XBlit4LBl5QQOruk8VsD9Pg0UuUnk72WBkw5axfRPAb+oC
j+1TCC0bdqbBI7emAveN2bDCdWmEe0YDr7okFbhvz4YtVpRyHs+Gl8p5JYF/vR4euw4V9b7By4It
S21kwwMaWMUFaETD2zSwilvPCPa9GbDY/yrw4lENrMYdZ4T7T3XwsovNqHx/mQXLXGdGsF/Qw2KX
mBHs1/Sw2M1l1I6e1cCqriv72VnMDc+lwibcE0ZpftZLmpJE08bBTJpKRQy7ORt2GtGy8aqeaJFk
z8ZSShoryZ+Ns6mwev4A/tOZ+OOyAn6nF/wKLzuZ+ONzwYD/nb3gLxexXdrGj+n7c8JVIu8fGz+V
1afLUv/Y+JSun8quDSPYL2fCViTYf8qCRf0DYP9FD4tdEkaw/54Ju0+C/UkWbNmSYH+VCRvLiT1E
7RvSj+1pLgOjdFf0mg7J810kXTkznez7DOAPd4UvSvCn0+Cn9firXeGLUrnbmfDp/PpAr+mKkq47
+oR2nI9coIm1udEnNXDC1RnX40b/OmX8UP2METkw+sU0WOSWTOT9jynjP4Z5NmUcFzCXEJjvaWFC
rIuO/od2fJVcgkW8+7EGFjuy4jJm9Bdpcl7xeXUlTJfSZJ4CS3SBsdFUWMmdVoT7Ml0ddpL+znr5
lhmRA8MP9fg9qR6+aTZ2bcY3xyB+Kjs+85tlPXwzbPDFjHhS12N3JuLzktcbAXc8FU76xtnYa9C3
vYrKt70g/k3se3kJxywino29SYcovXy7r5fv0JH6HZvXwaTU7zq/uTbGvs+XdJrQyzfvIP0DXeKX
aXzyAL+Ifyvi54wm/jybCycOj4v4d0vxlho/1Nflm3af7hKf9U06oveMvX8N34J7pb/HSGDGHl3n
NxsvIziYrpdy2A7BPaGDm0muZXT7Xl+3b/JBO/gMjU8euBK0PJWkpaLSAuvqTM9PHjoS+TD9MnmY
hq+HDT0hbw+Juhz7anpdSodO+BrS2DczviUJ8u47mvi8cvZhB4H7V/Z9xNQDDKJcjL/JwwPdvpdI
4sb+C39XUubn2M8yvlm5BfZis+Mzv3kJ+F/M+KblJrCHlMovyeLxjVJcHlk7RvjHd8gwkbU2b7vj
V8nxyFo76nPjuxUc2MCZ75+MF1j7jIyPBf5pzTpfWd43SnwDM+0bsVDmW2k4NS7NK+atUZ53JmAi
M1Sxfj/+as6uvGLfCXGvw3HIJnOQxDl52W/AEAlbzMfGgnztejygYfnI0k+Et+JwC4cvx+FFHP5g
HF7CNL6DhUuWRjxu+KJ80vCH7wGMP5SXDXAEvg/mk0YzIs3H87JBi9gP/2U+aYTC48b/LCWOyIbx
v83rN3hE/Ffy+s2XtO+okn4y/g0alkc7GHHcd+I4vuMQ7wtscBtB02n7YFNGP8Bs7OJbhCY4Wg2N
XaH/Fo8/x+Kv6cA3Sg3+MVN+twzwgcbaLKyqgwcFetRODFdGy6lXG4HBuwPdjzGoRk+vlsF9hcKx
OPK3DLq5AlMNcVrGohf6CN4KC3Cx4FIEI16D8oV0JLGbIOQdAS8aYkAvGLEq1lwkFJGih+0qmbmR
YpEwsYMJ1C54oQEMMFpeh9okGdGWhims9ZtkGICtBcI8Z5WgCEN/yZNDBUFm6NXDRis03IY3P++7
PmFiaLS9gFDptDtEwC3C1y8J+30SvNr0qAsGTgc0o6gGCAp5M9rgm7fcfIhVGBeJkfjcBR9X5HF0
MywexoxdLECpaAyAQmMMnDi2tebXPbPuBOSdm5LU+dN8p+62/Uadh3dqNU4/g5ac+5rgrqC56FcN
tx2a3hLhkbncaJ11WqxlnfWbpl/3CePZrj/HId4KRrQ9bYSLHVKxy3VmyWCo2+OGZmccOE4voiCd
0Fz2q9AuVCsWQ7aXIV0FCDSrji/YH/KMSQM1gaq4thgOZpogCgCDh0n6hwNsg2a0UBfmcuo7YXub
JNlFFH+eF2kdmPX1TkAIaTtmzYFv4xKhTS8cJK5J9r6LKrQUD7PvgVfSNepejdAdniUZIeKEZIDd
PtEW+FdbGRhuNHLL59DVqmssNqucO7rjUIZkG8EbkYiDhUkugUStE1lBmjZlCSkly8WpLTuroUla
HbMNMAMiAhpVg8wqfdezaf+CPcKWV/Oc0KMtwKiyAcWkvV680IYthZCSEzZiWD8B62PYurfSNmuk
NddYKDOGBQ9R8z5pqTwtxKOtdagdQTwR60SumIv+wqJBDTWby1VSFXA+MXplTyDo43CwoyT9y4a2
x7KxgUSbkggOAOEQIgGg9yWXilp7zulUoYlRcSu9yS+AWApYQgBh1Y66C7xQyzMbZD55Acsc1m3I
C7Mno+tFcYoqED1XsOHAOHu20HORPtPBHGyV4ifbrxMUbcpTMmqLyIIuEkSqeKCrfIbQHKIHFhy2
W77L1h2rzFkADCm2f7beWF5eJONnUG0Qac9CIwbEypfdWibFo+Um/cJu1F3Spqu0wZ1t1efa7Bqn
pMtLBqlym1QfI0G8sHZQayxHIcKAhAzuMbh4icFFiACPm1ncUeIwEFeB77YaSw0yxqFw0v/j8Joz
RxqssGSBIUiMkKp1izAz4GYFLTjdBYYBpAPaYrjmd5tt7vMte5tu2TP5YrOzLvCpZVikZeu5sN1s
863E6LlUjp/LFYNtM7M39mLZbB8ZvZSL0hsHLNpskxe9lEusl7D8o8diJX4mqWnXYUvH0SMJhl0S
QW7TDWy+sSEeCRKmBQnS6eou23WMHktTVPGx+UYU6D823/RgC6R8U4u9sF0fAZwIK+FEpSJ+0UFX
mK6Gs7A0WVgYnaXJz8IUSwBlyjCbbj0J9kRcKxuwxWPzraP4uRI/E5ywrWLzrZ34eV/8XLbQ85SR
srWSsnOiboyoGx/qxoa6cZGyMZGy7yC2Fei2QbwvIK3603YnnizxxCPjdXixvo1W0dEiubwGjla4
ARNp/DYZ18MOdEAR0Gw1qh2XBLC12gK/Uy294M9DiahDZoNIDZ9IOfDZylxcgKdP6mXThWgXnoR+
bjQDAzt3wk6VwNEOdlwDzk6oVmfTiQZdT6HKwryB1kyMkAlsur6BztzLB/BFAptrXHStQCwIRJN+
NsVnp3zjCTiaZgNfYEINd5iTkD9MmekUmVwKcLHgUoRLyagVjWhKqsxBo2mnPJdcqlZhyhg9k+kh
febint5hovf/O/L3fruHAAA=
DATA
else
 cp "slots/a/$name" "$tmp"
fi
sync -f "$boot"
[[ $(hash "$tmp") == "$expected" ]] || fail 'Staged file mismatch'
mv -fT "$tmp" "$name"
tmp=
sync -f "$boot"
[[ $(hash "$name") == "$expected" ]] || fail 'Readback mismatch'
echo "Verified $1. Reboot separately to use the new tree."
