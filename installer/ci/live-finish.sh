#!/bin/sh
# Last step of the live USB build (installer/live.yaml), after the image's install-bootloader.sh: point the stick's
# GRUB at its own root (label khoj-live) and name the entry. That includes the Secure Boot stubs on the ESP
# (secureboot/install-esp.sh), when the image has them. Runs on the build host; $IMAGEMNTDIR is the stick's root.
set -eux
CFG="$IMAGEMNTDIR/boot/grub/grub.cfg"
sed -i -e 's/--label khoj-root/--label khoj-live/' \
       -e "s/^menuentry '[^']*'/menuentry 'Try or install Khoj OS'/" "$CFG"
grep -q -- '--label khoj-live' "$CFG"
grep -q 'khoj\.live' "$CFG"
for stub in "$IMAGEMNTDIR/boot/efi/EFI/debian/grub.cfg" "$IMAGEMNTDIR/boot/efi/EFI/BOOT/grub.cfg"; do
  [ -f "$stub" ] || continue
  sed -i 's/--label khoj-root/--label khoj-live/' "$stub"
  cat "$stub"
done
if grep -rqs -- '--label khoj-root' "$CFG" "$IMAGEMNTDIR/boot/efi/EFI"; then
  echo "live-finish: something on the stick still looks for khoj-root" >&2; exit 1
fi
cat "$CFG"
