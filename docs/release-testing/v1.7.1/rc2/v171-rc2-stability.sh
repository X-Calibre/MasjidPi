#!/bin/bash
# MasjidFrame v1.7.1 RC2, read-only diagnostics apart from this monitor's own files.
set -euo pipefail
umask 077
export PATH=/usr/local/sbin:/usr/sbin:/sbin:$PATH
root=/persistent/v171-rc2-stability
unit=masjidframe-v171-rc2-stability
expected=v1.7.1-rc.2-image
duration=86400
interval=60
die(){ echo "STOP: $*" >&2; exit 1; }
up(){ local u rest; read -r u rest </proc/uptime; echo "${u%.*}"; }
boot(){ cat /proc/sys/kernel/random/boot_id; }
api(){ curl -fsS --max-time 4 "http://127.0.0.1:8080/api/$1"; }
version(){ api version | jq -er .version; }
service(){
    systemctl show "$1" -p ActiveState -p InvocationID -p NRestarts -p MemoryCurrent |
    awk -F= '{v[$1]=$2} END{
      if(!v["InvocationID"] || v["NRestarts"] !~ /^[0-9]+$/) exit 1
      print v["ActiveState"],v["InvocationID"],v["NRestarts"],(v["MemoryCurrent"]~/^[0-9]+$/?int(v["MemoryCurrent"]/1048576):"NA")}'
}
gpu(){ readlink /sys/bus/platform/devices/3fc00000.v3d/driver | grep -q '/vc4_v3d$'; }
failed(){ systemctl --failed --type=service --no-legend --plain --no-pager | awk 'END{print NR}'; }
posters(){
    api masjidboard/display | jq -er '[.boards[].posters[]? | select(.url != null and .url != "")] | length'
}
hidden(){
    api masjidboard/hidden-posters | jq -cer '{count, urls: ([.posters[].url] | sort)} | select(.count > 0)'
}
playback(){
    api listen/status | jq -er '.playback_state | select(type=="string" and length>0) | gsub("[[:space:]]";"_")'
}
summary(){
    if [[ -s $dir/audio.tsv ]]; then
        awk '{n++;if($3!="playing")bad++;if(n>1 && $1-last>15)gap++;last=$1}
             END{printf "Audio checks %d | non-playing or unknown %d | gaps >15 s %d\n",n,bad,gap}' "$dir/audio.tsv"
        awk '$3!="playing"' "$dir/audio.tsv" | tail -5
    fi
    awk 'NR>1{
      n++; if(n==1){first=$1;min=$3;start=$3}
      if(n>1 && $1-last>90) gaps++
      last=$1; if($3<min)min=$3; if($4+0>peak)peak=$4
      if($15!="ok")issues++
      if($16+0>0)seen++; states[$13]++; final=$0
    } END{
      if(!n){print "Waiting for first sample";exit}
      printf "Elapsed %.2f h | %d samples | %d flagged | %d gaps >90 s\n",(last-first)/3600,n,issues,gaps
      printf "Available MiB start/min/latest %d/%d/%d | peak %.1f C\n",start,min,$3,peak
      print "Samples with posters available",seen+0,"of",n
      for(k in states)print "Playback",k,states[k]
      print "Latest",final
    }' "$dir/samples.tsv"
}
sample(){
    local elapsed=$1 flags="" a d t p mem ver clock play failcount
    a=$(service masjidframe) || a="unknown - - NA"
    d=$(service masjidframe-display) || d="unknown - - NA"
    [[ ${a% *} == "$app0" ]] || flags+=app,
    [[ ${d% *} == "$display0" ]] || flags+=display,
    gpu || flags+=gpu,
    mem=$(awk '/^MemAvailable:/{print int($2/1024)}' /proc/meminfo)
    t=$(awk '{printf "%.1f",$1/1000}' /sys/class/thermal/thermal_zone0/temp) || t=NA
    p=$(timeout 3 vcgencmd get_throttled) || p=unknown
    [[ $p == throttled=0x0 ]] || flags+=power,
    [[ $t != NA ]] || flags+=temp,
    ver=$(version 2>/dev/null) || ver=error
    [[ $ver == "$expected" ]] || flags+=version,
    clock=$(api setup/clock 2>/dev/null | jq -r '.synchronized') || clock=error
    [[ $clock == true ]] || flags+=clock,
    play=$2
    [[ $play == playing ]] || flags+=playback,
    local count
    count=$(posters 2>/dev/null) || count=error
    [[ $count =~ ^[1-9][0-9]*$ ]] || flags+=posters,
    local hidden_now
    hidden_now=$(hidden 2>/dev/null) || hidden_now=error
    [[ "$hidden_now" == "$hidden0" ]] || flags+=hidden,
    failcount=$(failed) || failcount=unknown
    [[ $failcount == 0 ]] || flags+=failed,
    printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n'         "$elapsed" "$(date -u +%FT%TZ)" "$mem" "$t" "${p#throttled=}"         "$(awk '{print $3}' <<<"$a")" "${a##* }" "$(awk '{print $3}' <<<"$d")" "${d##* }"         "$ver" "$clock" "$(cut -d' ' -f1 /proc/loadavg)" "$play" "$failcount" "${flags:-ok}" "$count" >>"$dir/samples.tsv"
}
[[ $EUID == 0 ]] || die "Run with sudo"
mountpoint -q /persistent || die "/persistent is not mounted"
case ${1:-status} in
 start)
    [[ $(version) == "$expected" ]] || die "Expected v1.7.1 RC2"
    [[ $(playback) == playing ]] || die "Start playback first"
    count=$(posters) || die "Check Board connection"
    (( count > 0 )) || die "No posters available. Check Fawkner and poster switches"
    echo "Posters available: $count"
    hidden0=$(hidden) || die "Hide at least one poster first"
    echo "Hidden poster baseline: $hidden0"
    gpu || die "V3D driver missing"
    [[ $(failed) == 0 ]] || die "Inspect failed services"
    api setup/clock | jq -e '.synchronized == true' >/dev/null || die "Wait for clock sync"
    state=$(masjidframe-ab machine-status)
    slot=$(sed -n "s/^running_slot=//p" <<<"$state")
    [[ $slot == a || $slot == b ]] || die "Unknown running slot"
    for line in "running_slot=$slot" "active_slot=$slot" "rollback_slot=$slot" upgrade_available=0 bootcount=0; do
        grep -qx "$line" <<<"$state" || die "Expected confirmed running slot"
    done
    ! systemctl is-active --quiet masjidframe-v171-rc1-stability.service || die "Stop RC1 monitor first"
    ! systemctl is-active --quiet "$unit" || die "RC2 monitor already running"
    [[ ! -L $root ]] || die "Unexpected symlink"
    install -d -m 0700 "$root"
    dir=$(mktemp -d "$root/run.XXXXXXXX")
    for svc in masjidframe masjidframe-display; do
        info=$(service "$svc")
        [[ $info == active\ * ]] || die "$svc inactive"
        echo "${info% *}" >"$dir/$svc"
    done
    echo "$state" >"$dir/initial-ab"
    echo "$hidden0" >"$dir/initial-hidden"
    boot >"$dir/boot"
    install -m 0600 "$0" "$dir/run.sh"
    systemd-run --collect --unit="$unit" /bin/bash "$dir/run.sh" collect
    ln -sfn "$dir" "$root/latest"
    echo "Results: $dir"
    date -d "+24 hours" "+Expected finish %F %T %Z"
    ;;
 collect)
    dir=$(dirname "$0")
    app0=$(cat "$dir/masjidframe")
    display0=$(cat "$dir/masjidframe-display")
    hidden0=$(cat "$dir/initial-hidden")
    begin=$(up)
    date -u +%s >"$dir/epoch"
    printf 'seconds\tUTC\tavailable_MiB\tC\tthrottle\tapp_restarts\tapp_MiB\tdisplay_restarts\tdisplay_MiB\tversion\tsync\tload1\tplayback\tfailed\tflags\tposters\n' >"$dir/samples.tsv"
    due=0
    while :; do
        elapsed=$(( $(up) - begin ))
        play=$(playback 2>/dev/null) || play=error
        printf '%s\t%s\t%s\n' "$elapsed" "$(date -u +%FT%TZ)" "$play" >>"$dir/audio.tsv"
        if (( elapsed >= due )); then
            sample "$elapsed" "$play"
            due=$(( (elapsed/interval+1)*interval ))
        fi
        if (( elapsed >= duration )); then break; fi
        next=$(( (elapsed/10+1)*10 ))
        wait_s=$(( begin+next-$(up) ))
        if (( wait_s>0 )); then sleep "$wait_s"; fi
    done
    masjidframe-ab machine-status >"$dir/final-ab"
    hidden >"$dir/final-hidden" || echo error >"$dir/final-hidden"
    summary >"$dir/summary"
    touch "$dir/complete"
    ;;
 status)
    dir=$(readlink -e "$root/latest") || die "No run found"
    echo "$dir"
    if [[ -f $dir/complete ]]; then
        echo "24-hour collection complete"
        diff -u "$dir/initial-ab" "$dir/final-ab" || echo "A/B state changed"
        diff -u "$dir/initial-hidden" "$dir/final-hidden" || echo "Hidden poster availability changed"
    elif [[ $(cat "$dir/boot") != "$(boot)" ]]; then echo "INTERRUPTED: reboot detected"
    elif systemctl is-active --quiet "$unit"; then echo "Running"
    else echo "INTERRUPTED: inspect journalctl -u $unit"; fi
    if [[ -s $dir/samples.tsv ]]; then
        summary
        awk 'NR>1 && $15!="ok"' "$dir/samples.tsv" | tail -5
    fi
    ;;
 *) die "Use start or status";;
esac
