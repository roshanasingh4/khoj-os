#!/bin/sh
# Installs the signed boot chain onto the EFI system partition. Called at the end of scripts/install-bootloader.sh
# (build host, after grub-install), and meant for the installer and on-device ESP updates too.
#   $1  the deployed OSTree tree (ostree/deploy/khoj/deploy/<hash>.0), which holds /usr/lib/khoj-os/secureboot
#   $2  the mounted ESP
# Result (removable-media path, so no firmware boot entry is needed):
#   EFI/BOOT/BOOTX64.EFI   shim (Microsoft-signed)        EFI/BOOT/grubx64.efi   GRUB (Debian-signed)
#   EFI/BOOT/mmx64.efi     MokManager (Debian-signed)     EFI/debian/grub.cfg    stub -> /boot/grub/grub.cfg
#   EFI/BOOT/grub.cfg      the same stub
#   EFI/BOOT/BOOTIA32.EFI  ia32 shim, EFI/BOOT/grubia32.efi and mmia32.efi: only when the tree has the 32-bit chain
#                          (Atom laptops with 32-bit UEFI; Debian's ia32 GRUB starts the amd64 kernel in EFI mixed mode)
# Debian's signed GRUB has its prefix built in as /EFI/debian on the device it was started from, so it reads
# EFI/debian/grub.cfg from the ESP; the stub finds the root partition and loads the real grub.cfg there.
# fbx64.efi (shim's fallback) is deliberately left out: it would write a firmware boot entry and reset the PC.
# This script writes no firmware variables.
set -eu
DEP=${1:?deployment dir}; ESP=${2:?ESP mount}
SRC=$DEP/usr/lib/khoj-os/secureboot
if [ ! -s "$SRC/shimx64.efi" ] || [ ! -s "$SRC/grubx64.efi" ] || [ ! -s "$SRC/mmx64.efi" ]; then
  echo "secureboot: no signed chain in the deployment; keeping the unsigned GRUB (boots only with Secure Boot off)" >&2
  exit 0
fi
mkdir -p "$ESP/EFI/BOOT" "$ESP/EFI/debian"
cp "$SRC/shimx64.efi" "$ESP/EFI/BOOT/BOOTX64.EFI.new" && mv "$ESP/EFI/BOOT/BOOTX64.EFI.new" "$ESP/EFI/BOOT/BOOTX64.EFI"
cp "$SRC/grubx64.efi" "$ESP/EFI/BOOT/grubx64.efi"
cp "$SRC/mmx64.efi" "$ESP/EFI/BOOT/mmx64.efi"
if [ -s "$SRC/shimia32.efi" ] && [ -s "$SRC/grubia32.efi" ] && [ -s "$SRC/mmia32.efi" ]; then
  cp "$SRC/grubia32.efi" "$ESP/EFI/BOOT/grubia32.efi"
  cp "$SRC/mmia32.efi" "$ESP/EFI/BOOT/mmia32.efi"
  cp "$SRC/shimia32.efi" "$ESP/EFI/BOOT/BOOTIA32.EFI.new" && mv "$ESP/EFI/BOOT/BOOTIA32.EFI.new" "$ESP/EFI/BOOT/BOOTIA32.EFI"
fi
rm -f "$ESP/EFI/BOOT/fbx64.efi" "$ESP/EFI/BOOT/fbia32.efi" "$ESP/EFI/BOOT/BOOTX64.CSV" "$ESP/EFI/BOOT/BOOTIA32.CSV"
# Only commands built into Debian's signed GRUB (search, configfile); it cannot load modules from disk under Secure Boot.
# The superuser with no password locks the GRUB shell here too, if the root partition is not found (as /boot/grub does).
stub() {
  cat <<'CFG'
set superusers="khoj"
search --no-floppy --label khoj-root --set root
set prefix=($root)/boot/grub
configfile $prefix/grub.cfg
CFG
}
stub > "$ESP/EFI/debian/grub.cfg"
stub > "$ESP/EFI/BOOT/grub.cfg"
cp "$SRC/manifest.tsv" "$ESP/EFI/debian/khoj-secureboot-manifest.tsv" 2>/dev/null || true
find "$ESP/EFI" -type f -exec ls -l {} +
