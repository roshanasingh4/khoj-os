#!/bin/sh
# Secure Boot boot test (CI only, ubuntu-24.04 with KVM). Usage: boot-test-sb.sh <image>
#  1. Static checks on a read-only loop mount: the ESP holds the signed chain, and the OSTree kernel is still signed.
#  2. Boots the image with OVMF's Secure Boot build (OVMF_CODE_4M.secboot.fd + OVMF_VARS_4M.ms.fd, Microsoft keys
#     enrolled, Secure Boot on) on q35 with SMM, and reads the serial log.
# Passes if the kiosk (or the first-boot setup) starts, GRUB prints no "prohibited", and mokutil in the guest
# reports "SecureBoot enabled". Writes test-out/secureboot/.
set -u
IMG=$1; OUT=test-out/secureboot; mkdir -p "$OUT"
CODE=/usr/share/OVMF/OVMF_CODE_4M.secboot.fd; VARS=/usr/share/OVMF/OVMF_VARS_4M.ms.fd
fail=0
ok() { echo "OK   $*"; }
bad() { echo "FAIL $*"; fail=1; }

echo "== static checks"
LOOP=$(sudo losetup -Prf --show "$IMG")
MNT=$(mktemp -d); sudo mkdir -p "$MNT/esp" "$MNT/root"
if ! sudo mount -o ro "${LOOP}p2" "$MNT/esp" || ! sudo mount -o ro "${LOOP}p3" "$MNT/root"; then bad "mount the image partitions"; fi
: > "$OUT/signers.txt"
signed_by() { # file pattern: sbverify --list shows a signer matching pattern
  { echo "== $1"; sudo sbverify --list "$1" 2>&1; } >> "$OUT/signers.txt"
  sudo sbverify --list "$1" 2>/dev/null | grep -qi "$2"
}
check() { # description command...
  d=$1; shift
  if "$@"; then ok "$d"; else bad "$d"; fi
}
absent() { ! sudo test -e "$1"; }
sudo find "$MNT/esp" -type f -exec ls -l {} + | tee "$OUT/esp.txt"
check "BOOTX64.EFI is shim, signed by the Microsoft UEFI CA" signed_by "$MNT/esp/EFI/BOOT/BOOTX64.EFI" 'Microsoft.*UEFI CA'
check "grubx64.efi signed by Debian" signed_by "$MNT/esp/EFI/BOOT/grubx64.efi" 'Debian Secure Boot'
check "mmx64.efi signed by Debian" signed_by "$MNT/esp/EFI/BOOT/mmx64.efi" 'Debian Secure Boot'
check "no fbx64.efi (it would write a firmware boot entry)" absent "$MNT/esp/EFI/BOOT/fbx64.efi"
check "EFI/debian/grub.cfg stub" sudo grep -q configfile "$MNT/esp/EFI/debian/grub.cfg"
n=0
for k in "$MNT"/root/boot/ostree/*/vmlinuz-*; do
  [ -e "$k" ] || continue; n=$((n+1))
  check "kernel ${k#"$MNT"/root} signed by Debian" signed_by "$k" 'Debian Secure Boot'
done
[ $n -gt 0 ] || bad "no kernel under /boot/ostree"
if sudo cp "$MNT/root/boot/grub/grub.cfg" "$OUT/grub.cfg"; then sudo chmod a+r "$OUT/grub.cfg"; else bad "no /boot/grub/grub.cfg"; fi
sudo umount "$MNT/esp" "$MNT/root" 2>/dev/null; sudo losetup -d "$LOOP"

echo "== boot with Secure Boot on"
cp --sparse=always "$IMG" "$OUT/disk.img"
cp "$VARS" "$OUT/vars.fd"
qemu-system-x86_64 -machine q35,smm=on -global driver=cfi.pflash01,property=secure,value=on \
  -enable-kvm -cpu host -smp 2 -m 4096 \
  -drive if=pflash,format=raw,unit=0,readonly=on,file="$CODE" -drive if=pflash,format=raw,unit=1,file="$OUT/vars.fd" \
  -drive file="$OUT/disk.img",format=raw,if=virtio -device virtio-vga -display none \
  -serial file:"$OUT/serial.log" -qmp unix:"$OUT/qmp.sock",server,nowait -nic user,model=virtio-net-pci &
QPID=$!
shot() {
  printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" \
    | socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
has() { grep -qa "$1" "$OUT/serial.log" 2>/dev/null; }
n=0
while [ $n -lt 80 ]; do   # up to 400 s
  sleep 5; n=$((n+1))
  [ $n = 4 ] && shot early
  if has "khoj-os: browser running" || has "khoj-os: browser NOT running"; then break; fi
  kill -0 $QPID 2>/dev/null || break
done
sleep 5; shot screen
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/disk.img" "$OUT/vars.fd"
tr -d '\r' < "$OUT/serial.log" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g' > "$OUT/serial.txt"
echo "----- serial log, last 150 lines"; tail -150 "$OUT/serial.txt"
echo "----- Secure Boot lines"
grep -a -i -E 'secure ?boot|lockdown|shim|sbat|prohibited|verification|signature' "$OUT/serial.txt" | head -40
# The session starting: the kiosk, or on a fresh image with the desktop session the first-boot setup (as in
# scripts/boot-test.sh).
if has "khoj-os: kiosk starting"; then ok "khoj-os: kiosk starting"
elif has "khoj-os: setup starting"; then ok "khoj-os: setup starting (first-boot setup)"
else bad "missing: khoj-os: kiosk starting or khoj-os: setup starting"; fi
if has "khoj-os: secureboot: SecureBoot enabled"; then ok "khoj-os: secureboot: SecureBoot enabled"
else bad "missing: khoj-os: secureboot: SecureBoot enabled"; fi
# GRUB under Secure Boot refuses modules and fonts from disk; any such message means grub.cfg asks for one.
if grep -qa -i 'prohibited by secure boot policy' "$OUT/serial.txt"; then bad "GRUB tried to load a module or font from disk"; fi
for info in "khoj-os: secureboot: lockdown" "Secure boot enabled" "khoj-os: browser running"; do
  if has "$info"; then echo "INFO $info: seen"; else echo "INFO $info: not seen"; fi
done
if [ $fail = 0 ]; then echo "SECURE BOOT TEST: passed"; else echo "SECURE BOOT TEST: failed"; exit 1; fi
