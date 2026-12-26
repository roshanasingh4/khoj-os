#!/bin/bash
# CI only (updates.yml). Boots the v1 image in QEMU with KVM and checks, from the serial console:
#   1. paused (the guardian's setting): v1 does not update, although the "internet" (the runner, 10.0.2.2:8741) has v2
#   2. unpaused but on a metered connection: v1 still does not download from the internet
#   3. unmetered: v1 downloads v2 over HTTP with a static delta, stages it, restarts on its own (idle), boots v2
#   4. a virtual USB stick with v3 is plugged in: v2 stages v3 and boots it (the internet's older v2 is refused)
#   5. a LAN mirror on the gateway (10.0.2.2:8750) offers v4, whose kiosk cannot start: v3 takes it, v4 fails twice,
#      GRUB falls back to v3, v3 removes v4 and never takes it again
#   6. the EFI partition (secureboot/install-esp.sh, with a stand-in chain) is updated from each version after its
#      boot is confirmed (v1, v2, v3), never from the broken v4, and with firmware variables read-only; afterwards the
#      disk's ESP holds v3's chain and no fbx64.efi; /var/lib/khoj-update/boot-log records the trial, the rollback and
#      the good boots
# Usage: test-update.sh DATA MODE    (DATA from make-test-update.sh plus khoj-os.img; MODE uefi|bios)
set -uo pipefail
DATA=$1 MODE=$2
OUT=test-out/updates-$MODE
mkdir -p "$OUT/ctl" "$OUT/lan/khoj-update"
V1=$(cat "$DATA/v1") V2=$(cat "$DATA/v2") V3=$(cat "$DATA/v3") V4=$(cat "$DATA/v4")
LOG=$OUT/serial.log
cp --sparse=always "$DATA/khoj-os.img" "$OUT/disk.img"
cp --sparse=always "$DATA/stick.img" "$OUT/stick.img"
FW=()
if [ "$MODE" = uefi ]; then
  cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"
  FW=(-drive "if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd"
      -drive "if=pflash,format=raw,file=$OUT/vars.fd")
fi
CTL_M=no CTL_P=yes DIAG=0
ctl() {
  CTL_M=$1 CTL_P=$2
  printf 'metered=%s\npaused=%s\ndiag=%s\n' "$1" "$2" "$DIAG" > "$OUT/ctl/ctl"; echo "ctl: metered=$1 paused=$2"
}
ctl no yes
PIDS=()
python3 -m http.server 8740 --bind 127.0.0.1 --directory "$OUT/ctl" > "$OUT/ctl-http.log" 2>&1 & PIDS+=($!)
python3 -m http.server 8741 --bind 127.0.0.1 --directory "$DATA/internet" > "$OUT/internet-http.log" 2>&1 & PIDS+=($!)
: > "$LOG"
qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 4096 "${FW[@]}" \
  -drive file="$OUT/disk.img",format=raw,if=virtio -device virtio-vga -display none \
  -device qemu-xhci,id=xhci \
  -serial file:"$LOG" -qmp unix:"$OUT/qmp.sock",server,nowait -nic user,model=virtio-net-pci &
QPID=$!
finish() {
  kill "$QPID" "${PIDS[@]}" 2>/dev/null; wait "$QPID" 2>/dev/null
  rm -f "$OUT/disk.img" "$OUT/stick.img" "$OUT/vars.fd"
}
trap finish EXIT

qmp() { printf '{"execute":"qmp_capabilities"}\n%s\n' "$1" | socat -t 3 - UNIX-CONNECT:"$OUT/qmp.sock"; echo; }
shot() {
  qmp '{"execute":"screendump","arguments":{"filename":"'"$PWD/$OUT/$1.ppm"'"}}' >/dev/null
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
clean_log() { tr -d '\r' < "$LOG" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g'; }
# line number of the first line containing $1 after line $2, or nothing
line_of() { clean_log | awk -v from="${2:-0}" -v pat="$1" 'NR > from && index($0, pat) { print NR; exit }'; }
STEP=0 FAILED=0 AT=0
# wait_for TEXT SECONDS [AFTER_LINE]: sets AT to the line number
wait_for() {
  local text=$1 limit=$2 after=${3:-0} t=0 n
  STEP=$((STEP + 1))
  while [ $t -lt "$limit" ]; do
    n=$(line_of "$text" "$after")
    if [ -n "$n" ]; then AT=$n; echo "OK   [$STEP] $text (line $AT, ${t}s)"; return 0; fi
    if ! kill -0 "$QPID" 2>/dev/null; then break; fi
    sleep 5; t=$((t + 5))
  done
  echo "MISS [$STEP] $text (waited ${t}s)"
  FAILED=1
  return 1
}
never_since() { # TEXT LINE: fail if TEXT appears after LINE
  if [ -n "$(line_of "$1" "$2")" ]; then echo "FAIL $1 (it must not happen here)"; FAILED=1; return 1; fi
  echo "OK   no '$1'"
}
report() {
  if [ $FAILED = 1 ] && kill -0 "$QPID" 2>/dev/null; then
    DIAG=1; ctl "$CTL_M" "$CTL_P"; sleep 20
  fi
  echo "----- serial log ($MODE), khoj-update lines"
  clean_log | grep -a -E 'khoj-update|khoj-os:|ostree' | tail -300
  echo "----- serial log ($MODE), last 60 lines"
  clean_log | tail -60
  if [ $FAILED = 0 ]; then echo "UPDATE TEST $MODE: passed"; else echo "UPDATE TEST $MODE: failed"; exit 1; fi
}

echo "v1 $V1"; echo "v2 $V2"; echo "v3 $V3"; echo "v4 $V4"
# 1. Paused: v1 boots and does not update.
wait_for "khoj-update: boot ok $V1" 600 || report
wait_for "khoj-update: esp updated from $V1" 120 "$AT" || report
shot 1-v1
wait_for "khoj-update: updates are paused by the guardian" 300 "$AT" || report
PAUSED_AT=$AT
sleep 90
never_since "khoj-update: staged" "$PAUSED_AT" || report
# Nothing staged: the idle watch and the boot unit are not running (no resident updates services).
A0=$AT
wait_for "khoj-update-ci: units idle=inactive boot=inactive" 60 0 || report
AT=$A0
# 2. Unpaused, metered: still no download from the internet.
ctl yes no
wait_for "khoj-update-ci: metered=yes applied" 120 "$AT" || report
wait_for "khoj-update-ci: paused=no applied" 60 "$AT" || report
wait_for "khoj-update: skipping the internet: the connection is metered" 300 "$AT" || report
METERED_AT=$AT
sleep 70
never_since "khoj-update: staged" "$METERED_AT" || report
if grep -q 'GET /repo/deltas/' "$OUT/internet-http.log"; then echo "FAIL downloaded on a metered connection"; FAILED=1; report; fi
# 3. Unmetered: v2 from the internet, with a static delta.
ctl no no
wait_for "khoj-update-ci: metered=no applied" 120 "$AT" || report
wait_for "khoj-update: staged $V2 (version 2.0-ci) from internet" 900 "$AT" || report
STAGED_AT=$AT
grep -c 'GET /repo/deltas/' "$OUT/internet-http.log" | sed 's/^/static delta requests to the internet server: /'
wait_for "khoj-update: restarting into $V2" 300 "$AT" || report
RESTART_AT=$AT
# A power cut in the middle of the trial boot: GRUB must still count down and start a version on its own (it may never
# stop at the menu), and the counted try is spent: the next boot is the last try of v2, which then confirms.
wait_for "khoj-update: trial boot of $V2 (tries left: 1)" 600 "$AT" || report
qmp '{"execute":"system_reset"}' >/dev/null
echo "== power cut (system_reset) during the trial boot of v2"
wait_for "khoj-update: trial boot of $V2 (tries left: 0)" 600 "$AT" || report
never_since "Press enter to boot the selected OS" "$RESTART_AT" || report
# The staged version started the idle watch (it is what lets the idle restart happen).
A0=$AT
wait_for "khoj-update-ci: units idle=active" 1 "$STAGED_AT" || report
AT=$A0
wait_for "khoj-update: boot ok $V2" 900 "$AT" || report
wait_for "khoj-update: esp updated from $V2 (" 120 "$AT" || report
wait_for "khoj-update: grub theme updated from $V2" 60 "$AT" || report
shot 2-v2
# 4. The USB stick with v3.
qmp '{"execute":"blockdev-add","arguments":{"driver":"raw","node-name":"stick","file":{"driver":"file","filename":"'"$PWD/$OUT/stick.img"'"}}}'
qmp '{"execute":"device_add","arguments":{"driver":"usb-storage","id":"stick0","bus":"xhci.0","drive":"stick","removable":true}}'
wait_for "khoj-update: update stick found" 300 "$AT" || report
wait_for "khoj-update: staged $V3 (version 3.0-ci) from usb" 1800 "$AT" || report
wait_for "khoj-update: restarting into $V3" 300 "$AT" || report
wait_for "khoj-update: boot ok $V3" 900 "$AT" || report
wait_for "khoj-update: boot files: this boot is confirmed, removed the previous copies" 120 "$AT" || report
wait_for "khoj-update: esp updated from $V3" 120 "$AT" || report
wait_for "khoj-update: grub theme updated from $V3" 60 "$AT" || report
shot 3-v3
# The stick is still in after the restart, and khoj-update-usb@ has looked at it again: it must not stay mounted.
t=0
while [ $t -lt 180 ]; do
  last=$(clean_log | grep -a -o 'khoj-update-ci: units .* usb=[0-9]*' | tail -1)
  case $last in *usb=0) break ;; esac
  sleep 5; t=$((t + 5))
done
case $last in
  *usb=0) echo "OK   the checked stick is not held mounted (${t}s)" ;;
  *) echo "FAIL khoj-update still holds the stick mounted: ${last:-no units line}"; FAILED=1; report ;;
esac
qmp '{"execute":"device_del","arguments":{"id":"stick0"}}'
# 5. The LAN mirror offers the broken v4.
ln -sfn "$(cd "$DATA/lan/repo" && pwd)" "$OUT/lan/khoj-update/repo"
python3 -m http.server 8750 --bind 127.0.0.1 --directory "$OUT/lan" > "$OUT/lan-http.log" 2>&1 & PIDS+=($!)
wait_for "khoj-update: staged $V4" 900 "$AT" || report
wait_for "khoj-update: restarting into $V4" 300 "$AT" || report
wait_for "khoj-update: boot of $V4 not confirmed" 600 "$AT" || report
shot 4-v4-broken
wait_for "khoj-update: boot of $V4 not confirmed" 600 "$AT" || report
wait_for "khoj-update: rolled back: $V4 did not boot" 600 "$AT" || report
ROLLED=$AT
wait_for "khoj-update: boot ok $V3" 600 "$AT" || report
shot 5-rolled-back
# The mirror still offers v4: it must be skipped, never staged again.
wait_for "khoj-update: skipping bad update $V4" 300 "$AT" || true
sleep 60
never_since "khoj-update: staged $V4" "$ROLLED" || true
grep -c 'GET /khoj-update/repo/deltas/' "$OUT/lan-http.log" | sed 's/^/static delta requests to the LAN mirror: /'
never_since "khoj-update: esp updated from $V4" 0 || true
never_since "could not update the EFI partition" 0 || true
# 6. The disk's ESP, with the computer off.
kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null
loop=$(sudo losetup -Pf --show "$OUT/disk.img")
sudo udevadm settle || true
esp=$(sudo lsblk -rno PATH,PARTTYPE "$loop" | awk 'tolower($2) == "c12a7328-f81f-11d2-ba4b-00a0c93ec93b" { print $1; exit }')
mkdir -p "$OUT/esp"
if [ -n "$esp" ] && sudo mount -o ro "$esp" "$OUT/esp"; then
  find "$OUT/esp/EFI" -type f | sort
  m=$(cat "$OUT/esp/EFI/debian/khoj-secureboot-manifest.tsv" 2>/dev/null)
  echo "ESP manifest: $m"
  if [ "$m" = "$(printf 'khoj-update-ci-chain\tv3')" ]; then echo "OK   the ESP holds v3's boot chain"
  else echo "FAIL the ESP should hold v3's boot chain"; FAILED=1; fi
  if [ -e "$OUT/esp/EFI/BOOT/fbx64.efi" ]; then echo "FAIL fbx64.efi on the ESP"; FAILED=1; fi
  # Kept until the next confirmed boot: v3's last boot (after the rollback) was confirmed, so they are gone.
  if [ -e "$OUT/esp/EFI/khoj-previous" ]; then echo "FAIL EFI/khoj-previous is still there"; FAILED=1; fi
  if [ -n "$(find "$OUT/esp/EFI" -name '*.khoj-new')" ]; then echo "FAIL a half-written file on the ESP"; FAILED=1; fi
  for f in EFI/BOOT/BOOTX64.EFI EFI/BOOT/grubx64.efi EFI/debian/grub.cfg; do
    if [ -s "$OUT/esp/$f" ]; then echo "OK   $f"; else echo "FAIL no $f"; FAILED=1; fi
  done
  sudo umount "$OUT/esp"
else
  echo "FAIL no EFI system partition on the disk"; FAILED=1
fi
root=$(sudo blkid -L khoj-root 2>/dev/null | grep "^$loop" || true)
mkdir -p "$OUT/root"
if [ -n "$root" ] && sudo mount -o ro,noload "$root" "$OUT/root"; then
  bl=$OUT/root/ostree/deploy/khoj/var/lib/khoj-update/boot-log
  sudo cat "$bl" | tee "$OUT/boot-log" || true
  for want in " trial 4.0-ci-broken stable" " rollback 4.0-ci-broken stable" " good 3.0-ci stable" " good 2.0-ci stable"; do
    if grep -q -- "$want" "$OUT/boot-log"; then echo "OK   boot-log has '$want'"; else echo "FAIL boot-log lacks '$want'"; FAILED=1; fi
  done
  sudo cat "$OUT/root/ostree/deploy/khoj/var/lib/khoj-update/last-check-result" || true
  # The GRUB theme in /boot is v3's, and grub.cfg loads its grub-theme.cfg.
  if [ "$(sudo cat "$OUT/root/boot/grub/themes/khoj/version" 2>/dev/null)" = v3 ]; then echo "OK   /boot has v3's GRUB theme"
  else echo "FAIL /boot/grub/themes/khoj is not v3's"; FAILED=1; fi
  if sudo grep -qx 'set khoj_theme_version=v3' "$OUT/root/boot/grub/grub.cfg"; then echo "OK   grub.cfg uses v3's theme lines"
  else echo "FAIL grub.cfg lacks v3's theme lines"; FAILED=1; fi
  if [ "$(sudo grep -c '^set khoj_theme_version=' "$OUT/root/boot/grub/grub.cfg")" = 1 ]; then echo "OK   one set of theme lines"
  else echo "FAIL theme lines repeated in grub.cfg"; FAILED=1; fi
  # lab/'s recovery entries (khoj-lab grub-block; lab's own units are not in this image): put in by the image build,
  # still there, once, after every khoj-update deploy and rollback, and made from the deployment booted last.
  gc=$OUT/root/boot/grub/grub.cfg
  if [ "$(sudo grep -cx '### BEGIN khoj-lab ###' "$gc")" = 1 ] && [ "$(sudo grep -cx '### END khoj-lab ###' "$gc")" = 1 ]
  then echo "OK   grub.cfg has the khoj-lab recovery block once"
  else echo "FAIL grub.cfg lacks the khoj-lab recovery block (or has it twice)"; FAILED=1; fi
  if sudo grep -q "^menuentry 'Khoj recovery' --unrestricted {" "$gc"; then echo "OK   grub.cfg has the Khoj recovery entry"
  else echo "FAIL grub.cfg has no Khoj recovery entry after the updates"; FAILED=1; fi
  k_first=$(sudo awk '/^menuentry /{m=1} m && /^  linux /{print $2; exit}' "$gc")
  k_rec=$(sudo awk "/^menuentry 'Khoj recovery' /{m=1} m && /^  linux /{print \$2; exit}" "$gc")
  if [ -n "$k_first" ] && [ "$k_first" = "$k_rec" ]; then echo "OK   the recovery entry boots the newest deployment"
  else echo "FAIL the recovery entry boots '$k_rec', the first entry '$k_first'"; FAILED=1; fi
  if sudo test -e "$OUT/root/boot/grub/themes/khoj.previous"; then echo "FAIL khoj.previous is still there"; FAILED=1; fi
  # 32-bit UEFI (secureboot/): once the deployment carries the ia32 chain, the ESP must have BOOTIA32.EFI too.
  if sudo sh -c "ls '$OUT'/root/ostree/deploy/khoj/deploy/*.0/usr/lib/khoj-os/secureboot/shimia32.efi" >/dev/null 2>&1; then
    if [ -n "$esp" ] && sudo mount -o ro "$esp" "$OUT/esp"; then
      if [ -s "$OUT/esp/EFI/BOOT/BOOTIA32.EFI" ]; then echo "OK   EFI/BOOT/BOOTIA32.EFI"; else echo "FAIL no BOOTIA32.EFI"; FAILED=1; fi
      sudo umount "$OUT/esp"
    fi
  fi
  sudo umount "$OUT/root"
else
  echo "FAIL could not mount the root partition"; FAILED=1
fi
sudo losetup -d "$loop"
grep -hE '" (404|500) ' "$OUT"/*-http.log | head -20 || true
report
