#!/usr/bin/env bash
# CI only (GitHub Actions, ubuntu-24.04 with KVM). Install Khoj OS from the live USB image onto a blank virtual disk,
# unattended, then boot the installed disk on its own in UEFI and in BIOS mode.
#   installer/ci/vm-install-test.sh <live.img> <uefi|bios> <answer.json> [out dir]
# Phase 1: the stick is a USB mass-storage device on an xHCI controller, the target a blank 20 GB virtio disk with a
#          known serial. A throwaway copy of the stick gets the signed answer file (made by installer.yml's USB build;
#          it names the disk serial and the language) and khoj.installer.test on its GRUB line, and the installer
#          screens walk themselves through every step, saying on the serial port which screen is showing;
#          each one is screenshotted (QMP screendump). The guest reboots when done; QEMU runs with -no-reboot, so it exits.
# Phase 2: the image's own scripts/boot-test.sh boots the installed disk alone, in both firmware modes.
# Phase 3 (security review N1): the installed disk, with khoj.live and khoj.installer.test added to its kernel command
#          line, must still start the normal kiosk and never the installer.
set -euo pipefail
LIVE=$1; MODE=$2; ANSWER=$3; OUT=${4:-test-out/install-$MODE}
SERIAL=KHOJTEST01
mkdir -p "$OUT"
log=$OUT/serial-live.log

echo "== the stick (a throwaway copy, with the unattended-test flag)"
cp --sparse=always "$LIVE" "$OUT/usb.img"
loop=$(sudo losetup --find --show --partscan "$OUT/usb.img")
mnt=$(mktemp -d)
sudo mount "${loop}p3" "$mnt"
sudo sed -i "s|^\(  linux .*khoj\.live\)|\1 khoj.installer.test|" "$mnt/boot/grub/grub.cfg"
sudo install -m 0644 "$ANSWER" "$mnt/khoj-installer-answer.json"
sudo grep -n 'linux \|search' "$mnt/boot/grub/grub.cfg"
grub_ok=0; sudo grep -q "khoj.installer.test" "$mnt/boot/grub/grub.cfg" && grub_ok=1
sudo umount "$mnt"; sudo losetup -d "$loop"; rmdir "$mnt"
[ $grub_ok = 1 ] || { echo "could not add the test flag to the stick's grub.cfg"; exit 1; }

echo "== a blank 20 GB target disk"
rm -f "$OUT/target.img"; truncate -s 20G "$OUT/target.img"

FW=()
if [ "$MODE" = uefi ]; then
  cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"
  FW=(-drive "if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd" -drive "if=pflash,format=raw,file=$OUT/vars.fd")
fi
qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 4096 "${FW[@]}" -no-reboot \
  -device qemu-xhci,id=xhci \
  -drive "if=none,id=stick,file=$OUT/usb.img,format=raw" -device usb-storage,bus=xhci.0,drive=stick,removable=on,bootindex=0 \
  -drive "if=none,id=tgt,file=$OUT/target.img,format=raw" -device "virtio-blk-pci,drive=tgt,serial=$SERIAL,bootindex=1" \
  -device virtio-vga -display none -nic none \
  -serial "file:$log" -qmp "unix:$OUT/qmp.sock,server,nowait" &
QPID=$!

shot() {
  printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" \
    | socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1 || true
  sleep 1
  if convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null; then rm -f "$OUT/$1.ppm"; echo "screenshot $1"; fi
}
has() { grep -qa -- "$1" "$log" 2>/dev/null; }

echo "== phase 1: install (up to 50 min)"
n=0; seen=""; i=0; booted=0
while kill -0 $QPID 2>/dev/null && [ $n -lt 1500 ]; do
  sleep 2; n=$((n+1))
  if [ $booted = 0 ] && has "khoj-os: kiosk starting"; then booted=1; fi
  [ $n = 45 ] && shot 00-boot
  # One screenshot per screen the installer announces ("khoj-installer: screen <name>").
  while IFS= read -r s; do
    case " $seen " in *" $s "*) continue ;; esac
    seen="$seen $s"; i=$((i+1))
    sleep 1.5; shot "$(printf '%02d' "$i")-$s"
  done < <(tr -d '\r' < "$log" 2>/dev/null | sed -n 's/.*khoj-installer: screen \([a-z0-9-]*\).*/\1/p')
  if has "khoj-installer: install FAILED"; then sleep 8; shot failed; break; fi
done
if kill -0 $QPID 2>/dev/null; then
  echo "QEMU still running after the install phase; stopping it"
  kill $QPID 2>/dev/null || true
fi
wait $QPID 2>/dev/null || true
rm -f "$OUT/usb.img"

echo "----- serial log (live session), installer lines and the last 80 lines"
tr -d '\r' < "$log" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g' | grep -a 'khoj-installer:\|khoj-live\|khoj-os:' || true
echo "-----"
tr -d '\r' < "$log" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g' | tail -80
fail=0
want() { if has "$1"; then echo "OK   $2"; else echo "MISS $2 ($1)"; fail=1; fi; }
want "khoj-os: kiosk starting" "the live session started the kiosk"
want "khoj-installer: running from the live stick" "the installer checked it runs from the stick"
want "khoj-installer: unattended test accepted for disk serial $SERIAL" "the signed answer file was accepted"
if grep -qaE "khoj-installer: disk /dev/sd[a-z]+ serial=[^ ]* installer_media" "$log"; then
  echo "OK   the USB stick is refused (installer_media)"
else
  echo "MISS the USB stick is refused"; fail=1
fi
want "khoj-installer: disk /dev/vda serial=$SERIAL ok" "the blank target disk is offered"
want "khoj-installer: install starting on /dev/vda" "the install started on the target only"
want "khoj-installer: install done" "the install finished"
want "khoj-installer: power reboot" "the done screen restarted the computer"
if [ "$MODE" = uefi ]; then want "khoj-installer: boot entry Boot" "a UEFI boot entry was added"; fi
others=$(grep -aE "khoj-installer: install starting on" "$log" | grep -av "/dev/vda" || true)
if [ -n "$others" ]; then echo "FAIL an install started on another disk: $others"; fail=1; fi
[ $fail = 0 ] || { echo "INSTALL TEST $MODE: failed"; exit 1; }

echo "== phase 2: boot the installed disk alone (scripts/boot-test.sh, unchanged)"
other=uefi; [ "$MODE" = uefi ] && other=bios
for m in "$MODE" "$other"; do
  rm -rf "test-out/$m"
  ok=1; ./scripts/boot-test.sh "$OUT/target.img" "$m" || ok=0
  rm -rf "$OUT/boot-$m"; mv "test-out/$m" "$OUT/boot-$m"
  if grep -qa "Command line:.*khoj\.live" "$OUT/boot-$m/serial.log"; then echo "FAIL the installed disk booted with khoj.live"; ok=0; fi
  if grep -qa "khoj-installer:" "$OUT/boot-$m/serial.log"; then echo "FAIL the installer ran on the installed disk"; ok=0; fi
  grep -a "Command line:" "$OUT/boot-$m/serial.log" | head -1 || true
  [ $ok = 1 ] || fail=1
  if [ $ok = 1 ]; then echo "installed disk, $m boot: passed"; else echo "installed disk, $m boot: FAILED"; fi
done
echo "== phase 3 (N1): the installed disk with khoj.live and khoj.installer.test on its command line"
loop=$(sudo losetup --find --show --partscan "$OUT/target.img")
mnt=$(mktemp -d)
sudo mount "${loop}p3" "$mnt"
sudo sed -i 's|^\(  linux .*\)$|\1 khoj.live khoj.session=kiosk khoj.installer.test|' "$mnt/boot/grub/grub.cfg"
sudo install -m 0644 "$ANSWER" "$mnt/khoj-installer-answer.json"   # even with a valid answer file on the disk
sudo grep -n '  linux ' "$mnt/boot/grub/grub.cfg"
sudo umount "$mnt"; sudo losetup -d "$loop"; rmdir "$mnt"
rm -rf "test-out/$MODE"
ok=1; ./scripts/boot-test.sh "$OUT/target.img" "$MODE" || ok=0
rm -rf "$OUT/n1-$MODE"; mv "test-out/$MODE" "$OUT/n1-$MODE"
if grep -qa "khoj-installer:" "$OUT/n1-$MODE/serial.log"; then echo "FAIL N1: the installer ran on the installed disk"; ok=0; fi
if [ $ok = 1 ]; then echo "N1: the installed disk ignores the live arguments: passed"; else echo "N1: FAILED"; fail=1; fi

rm -f "$OUT/target.img" "$OUT/vars.fd"
if [ $fail = 0 ]; then echo "INSTALL TEST $MODE: passed"; else echo "INSTALL TEST $MODE: failed"; exit 1; fi
