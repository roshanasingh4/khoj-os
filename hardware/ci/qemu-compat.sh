#!/usr/bin/env bash
# shellcheck disable=SC2054 # the commas belong to QEMU's option syntax, not to the arrays
# Boots a Khoj OS image in QEMU with one emulated device set from device-sets.tsv (CI only, with KVM) and checks:
#   the kiosk starts and the browser runs, the display mode is set (and matches the QMP screenshot), the network
#   device has its driver and gets DHCP, the HDA sound card has a playback device, the USB tablet and keyboard are
#   there, and khoj-hwreport's report holds none of the serial numbers, UUIDs or MAC address QEMU was given.
# Usage: qemu-compat.sh <image> <set name>. Results go to test-out/compat/<set>/ (serial.log, screen.png, report.md,
# results.json and summary.md). Exits 1 if a required check fails.
set -uo pipefail
IMG=$1; SET=$2
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=test-out/compat/$SET
mkdir -p "$OUT"
row=$(awk -F'\t' -v s="$SET" '$1 == s' "$HERE/device-sets.tsv")
[ -n "$row" ] || { echo "unknown device set $SET" >&2; exit 2; }
IFS=$'\t' read -r _ MACHINE FW CPU MEM NIC AUDIO VGA USB DISK EXPECT_NET EXPECT_GPU WHAT <<< "$row"
echo "== $SET: $WHAT"
[ -w /dev/kvm ] || { echo "no KVM on this runner" >&2; exit 2; }

# Made-up identifiers that must never appear in the report.
MAC=52:54:00:4b:48:4a
UUID=4b484f4a-0000-4000-8000-000000000001
args=(
  -machine "$MACHINE" -enable-kvm -cpu "$CPU" -smp 2 -m "$MEM" -display none
  -name khoj-compat
  -serial file:"$OUT/serial.log" -qmp unix:"$OUT/qmp.sock",server,nowait
  -fw_cfg name=opt/khoj/hwcheck,string=1
  -smbios "type=1,manufacturer=KhojTest,product=CompatPC,version=$SET,serial=KHOJSERIAL0001,uuid=$UUID,sku=KHOJSKU1,family=KhojTestFamily"
  -smbios type=2,manufacturer=KhojTest,product=CompatBoard,serial=KHOJSERIAL0002,asset=KHOJASSET0003
  -smbios type=3,manufacturer=KhojTest,serial=KHOJSERIAL0004,asset=KHOJASSET0005
  -netdev user,id=n0 -device "$NIC,netdev=n0,mac=$MAC"
  -audiodev none,id=snd0 -device "$AUDIO" -device hda-duplex,audiodev=snd0
  -device "$VGA"
)
cp --sparse=always "$IMG" "$OUT/disk.img"
case $DISK in
  ide) args+=(-drive if=none,id=d0,format=raw,file="$OUT/disk.img" -device ide-hd,drive=d0,bus=ide.0,serial=KHOJSERIAL0006) ;;
  virtio) args+=(-drive if=none,id=d0,format=raw,file="$OUT/disk.img" -device virtio-blk-pci,drive=d0,serial=KHOJSERIAL0006) ;;
  *) echo "unknown disk $DISK" >&2; exit 2 ;;
esac
case $USB in
  xhci) args+=(-device qemu-xhci,id=usb) ;;
  uhci) args+=(-device piix3-usb-uhci,id=usb) ;;
  ich9) args+=(-device ich9-usb-ehci1,id=usb,addr=1d.7,multifunction=on
               -device ich9-usb-uhci1,masterbus=usb.0,firstport=0,addr=1d.0,multifunction=on
               -device ich9-usb-uhci2,masterbus=usb.0,firstport=2,addr=1d.1
               -device ich9-usb-uhci3,masterbus=usb.0,firstport=4,addr=1d.2) ;;
  *) echo "unknown usb $USB" >&2; exit 2 ;;
esac
args+=(-device usb-tablet,bus=usb.0,serial=KHOJSERIAL0007 -device usb-kbd,bus=usb.0,serial=KHOJSERIAL0008)
if [ "$FW" = uefi ]; then
  cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"
  args+=(-drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd
         -drive if=pflash,format=raw,file="$OUT/vars.fd")
fi
printf '%q ' qemu-system-x86_64 "${args[@]}" > "$OUT/qemu-command.txt"; echo >> "$OUT/qemu-command.txt"
qemu-system-x86_64 "${args[@]}" 2> "$OUT/qemu-stderr.log" &
QPID=$!

shot() {
  printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" |
    socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
log() { tr -d '\r' < "$OUT/serial.log" 2>/dev/null | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g'; }
# grep reads the file itself: "log | grep -q" would fail under pipefail when grep stops early.
has() { grep -qa -- "$1" "$OUT/serial.log" 2>/dev/null; }
n=0
while [ $n -lt 140 ]; do   # up to 700 s: boot, the kiosk, the boot report (up to 180 s), then the hardware check
  sleep 5; n=$((n+1))
  [ $n = 8 ] && shot early
  # Both reports: the boot report's browser line can come after the hardware check, now that less starts at boot.
  has "khoj-hw: done" && has "khoj-os: browser " && break
  kill -0 $QPID 2>/dev/null || { echo "QEMU exited early"; break; }
done
shot screen
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/disk.img" "$OUT/vars.fd"
log > "$OUT/serial.txt"
log | sed -n 's/.*khoj-hwr| //p' > "$OUT/report.md"

# ---------------------------------------------------------------- checks
results=()
check() { # name required(1/0) ok(1/0) detail
  local ok=false req=false
  [ "$3" = 1 ] && ok=true; [ "$2" = 1 ] && req=true
  results+=("$(jq -cn --arg n "$1" --argjson r "$req" --argjson o "$ok" --arg d "$4" '{name:$n, required:$r, ok:$o, detail:$d}')")
  local word=FAIL; [ "$3" = 1 ] && word=OK
  printf '%-5s %s  %s\n' "$word" "$1" "$4"
}
line() { grep -a -m1 -- "$1" "$OUT/serial.txt" | sed 's/.*\(khoj-[a-z]*: \)/\1/'; }
yes_if() { if "$@"; then echo 1; else echo 0; fi; }

check "kiosk starts" 1 "$(yes_if has 'khoj-os: kiosk starting')" "$(line 'khoj-os: kiosk starting')"
check "browser runs" 1 "$(yes_if has 'khoj-os: browser running')" "$(line 'khoj-os: browser ')"
check "hardware check ran" 1 "$(yes_if has 'khoj-hw: done')" "$(line 'khoj-hw: start')"
check "cage running" 1 "$(yes_if has 'khoj-hw: kiosk cage running')" "$(line 'khoj-hw: kiosk ')"

d=$(line 'khoj-hw: display ')
gdrv=$(sed -n 's/.* driver=\([^ ]*\).*/\1/p' <<< "$d")
mode=$(sed -n 's/.* mode=\([0-9]*x[0-9]*\).*/\1/p' <<< "$d")
check "display mode set" 1 "$(yes_if grep -q 'display ok' <<< "$d")" "$d"
check "display driver ($EXPECT_GPU)" 1 "$(yes_if grep -Eq "$EXPECT_GPU" <<< "$gdrv")" "driver=${gdrv:-none}"
size=$(identify -format '%wx%h' "$OUT/screen.png" 2>/dev/null)
same=0; if [ -n "$mode" ] && [ "$size" = "$mode" ]; then same=1; fi
check "screenshot matches the mode" 1 "$same" "screenshot ${size:-none}, mode ${mode:-none}"
sd=$(convert "$OUT/screen.png" -colorspace gray -format '%[fx:standard_deviation]' info: 2>/dev/null || echo 0)
check "screen is not blank" 0 "$(yes_if awk -v s="$sd" 'BEGIN { exit !(s > 0.005) }')" "grey standard deviation $sd"

net=$(line 'khoj-hw: net ok')
ndrv=$(sed -n 's/.* driver=\([^ ]*\).*/\1/p' <<< "$net")
check "network up (DHCP)" 1 "$(yes_if test -n "$net")" "${net:-$(line 'khoj-hw: net ')}"
check "network driver ($EXPECT_NET)" 1 "$(yes_if grep -Eq "$EXPECT_NET" <<< "$ndrv")" "driver=${ndrv:-none}"

a=$(line 'khoj-hw: audio ')
check "audio device ($AUDIO)" 1 "$(yes_if grep -q 'audio ok driver=snd_hda_intel' <<< "$a")" "$a"
i=$(line 'khoj-hw: input ')
check "USB tablet and keyboard ($USB)" 1 "$(yes_if grep -q 'input ok' <<< "$i")" "$i"

leaks=$(grep -aoiE 'KHOJSERIAL[0-9]+|KHOJASSET[0-9]+|KHOJSKU[0-9]+|4b484f4a-0000|52:54:00:4b:48:4a|52-54-00-4b-48-4a' "$OUT/report.md" | sort -u | tr '\n' ' ')
lines=$(wc -l < "$OUT/report.md")
check "report written" 1 "$(yes_if grep -q 'CompatPC' "$OUT/report.md")" "$lines lines"
clean=0; if [ -z "$leaks" ] && [ "$lines" -gt 20 ]; then clean=1; fi
check "report is anonymised" 1 "$clean" "${leaks:-no serials, UUIDs or MAC address}"
sumj=$(log | sed -n 's/.*khoj-hw: summary \({.*}\)$/\1/p' | head -1)
sumok=0
if [ -n "$sumj" ] && jq -e '.ram_gb > 0 and .cores > 0 and (.cpu_class | startswith("x86-64")) and .graphics_vendor != null' \
     <<< "$sumj" >/dev/null 2>&1 && ! grep -qiE 'KHOJSERIAL|KHOJASSET|4b484f4a-0000|52:54:00:4b:48:4a' <<< "$sumj"; then sumok=1; fi
check "summary --json without root" 1 "$sumok" "${sumj:0:150}"
check "missing firmware (info)" 0 "$(yes_if grep -q '^## Missing firmware' "$OUT/report.md")" \
  "$(sed -n '/^## Missing firmware/,/^## /p' "$OUT/report.md" | sed -n '3p')"
check "image facts (info)" 0 1 "$(line 'khoj-hw: firmware ')"

printf '%s\n' "${results[@]}" | jq -s --arg set "$SET" --arg what "$WHAT" \
  '{set:$set, what:$what, passed:(map(select(.required and (.ok|not))) | length == 0), checks:.}' > "$OUT/results.json"
{
  echo "#### $SET"; echo; echo "$WHAT"; echo
  echo "| Check | Result | Detail |"; echo "|---|---|---|"
  jq -r '.checks[] | "| \(.name)\(if .required then "" else " (info)" end) | \(if .ok then "pass" else "FAIL" end) | \(.detail | gsub("\\|"; "/") | .[0:150]) |"' "$OUT/results.json"
} > "$OUT/summary.md"
echo "----- serial log ($SET), last 80 lines"; tail -80 "$OUT/serial.txt"
if jq -e .passed "$OUT/results.json" >/dev/null; then echo "COMPAT $SET: passed"; else echo "COMPAT $SET: failed"; exit 1; fi
