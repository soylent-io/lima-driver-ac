#!/bin/bash
# B0 task 2.6 (Q5): keep an ac instance under CPU and disk load and probe it every minute.
# Usage: hack/loadtest.sh <instance> <minutes> <logfile>
set -u
inst=$1 minutes=$2 log=$3
echo "# $(date -u +%FT%TZ) start inst=$inst minutes=$minutes container=$(container --version | head -1)" >>"$log"
limactl shell "$inst" -- sudo systemd-run --unit=acload-cpu1 sh -c 'while :; do :; done' >/dev/null
limactl shell "$inst" -- sudo systemd-run --unit=acload-cpu2 sh -c 'while :; do :; done' >/dev/null
limactl shell "$inst" -- sudo systemd-run --unit=acload-disk sh -c 'while :; do dd if=/dev/zero of=/var/tmp/acload bs=1M count=512 conv=fsync status=none; done' >/dev/null
fails=0
for ((i = 1; i <= minutes; i++)); do
	t0=$(perl -MTime::HiRes=time -e 'printf "%.3f", time')
	if timeout 30 limactl shell "$inst" -- true >/dev/null 2>&1; then s=ok; else s=FAIL; fails=$((fails + 1)); fi
	t1=$(perl -MTime::HiRes=time -e 'printf "%.3f", time')
	if timeout 30 container exec "lima-$inst" true >/dev/null 2>&1; then e=ok; else e=FAIL; fails=$((fails + 1)); fi
	t2=$(perl -MTime::HiRes=time -e 'printf "%.3f", time')
	st=$(limactl list --format '{{.Status}}' "$inst" 2>/dev/null)
	printf '%s %d shell=%s %.2fs exec=%s %.2fs status=%s fails=%d\n' "$(date -u +%FT%TZ)" "$i" "$s" "$(echo "$t1 - $t0" | bc)" "$e" "$(echo "$t2 - $t1" | bc)" "$st" "$fails" >>"$log"
	sleep 60
done
limactl shell "$inst" -- sudo systemctl stop acload-cpu1 acload-cpu2 acload-disk >/dev/null 2>&1
echo "# $(date -u +%FT%TZ) end fails=$fails" >>"$log"
