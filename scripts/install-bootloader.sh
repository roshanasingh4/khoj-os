#!/bin/sh
# Install GRUB for UEFI and BIOS from the deployed tree, and write grub.cfg from OSTree's boot entries.
# Runs on the build host after ostree-deploy. $IMAGEMNTDIR = mounted root partition, $IMAGE = the disk.
set -eux
M="$IMAGEMNTDIR"
DEP=$(ls -d "$M"/ostree/deploy/khoj/deploy/*.0 | head -1)
for d in dev proc sys; do mount --bind /$d "$DEP/$d"; done
mount --bind "$M/boot" "$DEP/boot"
mkdir -p "$DEP/boot/efi"; mountpoint -q "$DEP/boot/efi" || mount --bind "$M/boot/efi" "$DEP/boot/efi" || true
chroot "$DEP" grub-install --target=x86_64-efi --efi-directory=/boot/efi --boot-directory=/boot --removable --no-nvram
chroot "$DEP" grub-install --target=i386-pc --boot-directory=/boot "$IMAGE"
# grub.cfg from the Boot Loader Spec entries OSTree wrote (paths are relative to /boot on the root partition).
CFG="$M/boot/grub/grub.cfg"
{
  echo 'set timeout=2'
  echo 'search --no-floppy --label khoj-root --set root'
  for e in $(ls -r "$M"/boot/loader/entries/*.conf); do
    title=$(sed -n 's/^title //p' "$e"); linux=$(sed -n 's/^linux //p' "$e")
    initrd=$(sed -n 's/^initrd //p' "$e"); opts=$(sed -n 's/^options //p' "$e")
    echo "menuentry '$title' {"
    echo "  linux /boot$linux $opts"
    echo "  initrd /boot$initrd"
    echo "}"
  done
} > "$CFG"
cat "$CFG"
umount "$DEP/boot/efi" 2>/dev/null || true
umount "$DEP/boot"; for d in sys proc dev; do umount "$DEP/$d"; done
