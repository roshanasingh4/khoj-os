#!/bin/sh
# 32-bit UEFI boot test (CI only, ubuntu-24.04 with KVM): cheap Atom laptops have a 64-bit CPU and 32-bit UEFI.
# Usage: boot-test-ia32.sh <image>. Boots the image on q35 with OVMF's ia32 build (package ovmf-ia32), so the firmware
# starts EFI/BOOT/BOOTIA32.EFI (shim ia32 -> Debian's ia32 GRUB -> the amd64 kernel in EFI mixed mode). Secure Boot is
# off here (the ia32 OVMF has no Microsoft keys enrolled). Passes if the kiosk starts. Writes test-out/secureboot-ia32/.
# Skips (exit 0) when the image has no BOOTIA32.EFI or the runner has no ia32 OVMF.
set -u
IMG=$1; OUT=test-out/secureboot-ia32; mkdir -p "$OUT"
CODE=""; VARS=""
for c in /usr/share/OVMF/OVMF32_CODE_4M.secboot.fd /usr/share/OVMF/OVMF32_CODE_4M.fd /usr/share/OVMF/OVMF32_CODE.fd; do
  if [ -f "$c" ]; then CODE=$c; break; fi
done
for v in /usr/share/OVMF/OVMF32_VARS_4M.fd /usr/share/OVMF/OVMF32_VARS.fd; do
  if [ -f "$v" ]; then VARS=$v; break; fi
done
if [ -z "$CODE" ] || [ -z "$VARS" ]; then
  echo "::warning::no ia32 OVMF on this runner (ovmf-ia32); 32-bit UEFI boot test skipped"; ls /usr/share/OVMF; exit 0
fi
LOOP=$(sudo losetup -Prf --show "$IMG")
M=$(mktemp -d)
has32=0
if sudo mount -o ro "${LOOP}p2" "$M"; then
  sudo find "$M/EFI" -type f | sort | tee "$OUT/esp.txt"
  if sudo test -s "$M/EFI/BOOT/BOOTIA32.EFI"; then has32=1; fi
  sudo umount "$M"
fi
sudo losetup -d "$LOOP"
if [ $has32 = 0 ]; then
  echo "::warning::the image has no EFI/BOOT/BOOTIA32.EFI (no ia32 chain from Debian); 32-bit UEFI boot test skipped"; exit 0
fi
cp --sparse=always "$IMG" "$OUT/disk.img"
cp "$VARS" "$OUT/vars.fd"
SMM=""
case $CODE in *secboot*) SMM="-machine q35,smm=on -global driver=cfi.pflash01,property=secure,value=on" ;; *) SMM="-machine q35" ;; esac
echo "firmware: $CODE"
# shellcheck disable=SC2086  # $SMM is a list of options
qemu-system-x86_64 $SMM -enable-kvm -cpu host -smp 2 -m 4096 \
  -drive if=pflash,format=raw,unit=0,readonly=on,file="$CODE" -drive if=pflash,format=raw,unit=1,file="$OUT/vars.fd" \
  -drive file="$OUT/disk.img",format=raw,if=virtio -device virtio-vga -display none \
  -serial file:"$OUT/serial.log" -nic user,model=virtio-net-pci &
QPID=$!
has() { grep -qa "$1" "$OUT/serial.log" 2>/dev/null; }
n=0
while [ $n -lt 80 ]; do   # up to 400 s
  sleep 5; n=$((n+1))
  if has "khoj-os: browser running" || has "khoj-os: browser NOT running"; then break; fi
  kill -0 $QPID 2>/dev/null || break
done
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/disk.img" "$OUT/vars.fd"
tr -d '\r' < "$OUT/serial.log" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g' > "$OUT/serial.txt"
echo "----- serial log, last 80 lines"; tail -80 "$OUT/serial.txt"
grep -a -i -E 'mixed|ia32|efi: ' "$OUT/serial.txt" | head -20
if has "khoj-os: kiosk starting" || has "khoj-os: setup starting"; then echo "IA32 UEFI TEST: passed"; else echo "IA32 UEFI TEST: failed (no kiosk)"; exit 1; fi
