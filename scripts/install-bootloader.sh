#!/bin/sh
# Install GRUB for UEFI and BIOS from the deployed tree, and write grub.cfg from OSTree's boot entries.
# Runs on the build host after ostree-deploy. $IMAGEMNTDIR = mounted root partition (with the ESP at boot/efi),
# $IMAGE = the disk device.
set -eux
M="$IMAGEMNTDIR"
DEP=; for d in "$M"/ostree/deploy/khoj/deploy/*.0; do [ -d "$d" ] && DEP=$d && break; done
[ -n "$DEP" ] || { echo "no OSTree deployment found" >&2; exit 1; }
cat "$DEP/etc/fstab"
ls -la "$M/boot" "$M"/boot/loader/entries
cat "$M"/boot/loader/entries/*.conf
for d in dev proc sys; do mount --bind /$d "$DEP/$d"; done
mount --bind "$M/boot" "$DEP/boot"
cleanup() {
  umount "$DEP/boot/efi" 2>/dev/null || true
  umount "$DEP/boot" 2>/dev/null || true
  for d in sys proc dev; do umount "$DEP/$d" 2>/dev/null || true; done
}
trap cleanup EXIT
mkdir -p "$DEP/boot/efi"
mountpoint -q "$DEP/boot/efi" || mount --bind "$M/boot/efi" "$DEP/boot/efi"
chroot "$DEP" grub-install --target=x86_64-efi --efi-directory=/boot/efi --boot-directory=/boot \
  --removable --no-nvram --no-uefi-secure-boot
chroot "$DEP" grub-install --target=i386-pc --boot-directory=/boot "$IMAGE"
# grub.cfg from the Boot Loader Spec entries OSTree wrote (paths in them are relative to /boot on the root partition).
CFG="$M/boot/grub/grub.cfg"
THEME_CFG="$DEP/usr/share/khoj-os/branding/grub-theme.cfg"
if [ -f "$THEME_CFG" ] && [ -f "$DEP/usr/share/grub/themes/khoj/theme.txt" ]; then
  # GRUB reads the theme from /boot, which is not in the OSTree deployment.
  mkdir -p "$M/boot/grub/themes"
  rm -rf "$M/boot/grub/themes/khoj"
  cp -R "$DEP/usr/share/grub/themes/khoj" "$M/boot/grub/themes/khoj"
fi
{
  echo 'insmod part_gpt'
  echo 'insmod ext2'
  # Debian's signed EFI GRUB (secureboot/) has efi_gop built in but not all_video, and loads no modules from disk.
  # shellcheck disable=SC2016 # $grub_platform is GRUB's variable
  echo 'if [ "$grub_platform" = efi ]; then insmod efi_gop; else insmod all_video; fi'
  echo 'insmod keystatus'
  echo 'search --no-floppy --label khoj-root --set root'
  # Locked menu (docs/security-review.md, I1): a superuser with no password means nobody can edit an entry or open
  # the GRUB shell, so the kernel command line can't be changed at the keyboard. --unrestricted entries still boot.
  echo 'set superusers="khoj"'
  echo 'serial --unit=0 --speed=115200'
  echo 'terminal_input console serial'
  # The Khoj GRUB look (branding/grub/grub-theme.cfg, docs/contracts.md "Branding and boot"), when branding/ is in the
  # image: its lines except its own terminal_output and timeouts, which stay ours (gfxterm and the serial console for the
  # boot test; the hidden menu below). Built-in commands of Debian's signed GRUB only (secureboot/README.md).
  if [ -f "$THEME_CFG" ] && [ -f "$DEP/usr/share/grub/themes/khoj/theme.txt" ]; then
    grep -Ev '^[[:space:]]*(#|$|terminal_output|set timeout)' "$THEME_CFG"
    echo 'terminal_output gfxterm serial'
  else
    echo 'terminal_output console serial'
  fi
  # Hidden menu: boot at once, unless Shift is held.
  echo 'set timeout_style=hidden'
  echo 'set timeout=0'
  echo 'if keystatus --shift; then set timeout_style=menu; set timeout=-1; fi'
  echo 'set gfxpayload=keep'
  # Newest entry first: ostree-<n>-khoj.conf with the highest n is the default deployment.
  # entry names are ostree-<n>-<os>.conf, no spaces
  # shellcheck disable=SC2045,SC2012
  for e in $(ls -r "$M"/boot/loader/entries/*.conf); do
    title=$(sed -n 's/^title //p' "$e"); linux=$(sed -n 's/^linux //p' "$e")
    initrd=$(sed -n 's/^initrd //p' "$e"); opts=$(sed -n 's/^options //p' "$e")
    echo "menuentry '$title' --unrestricted {"
    echo "  linux /boot$linux $opts"
    echo "  initrd /boot$initrd"
    echo "}"
  done
} > "$CFG"
# lab/'s recovery entries in the very first boot menu (docs/contracts.md, "Asked of the image build"), as
# updates/device/khoj-grub-cfg adds them on every later rewrite: only a whole block, BEGIN to END.
if [ -x "$DEP/usr/sbin/khoj-lab" ]; then
  LAB_BLOCK="$M/boot/grub/.khoj-lab-block"
  if chroot "$DEP" /usr/sbin/khoj-lab grub-block /boot > "$LAB_BLOCK" &&
     [ "$(head -1 "$LAB_BLOCK")" = '### BEGIN khoj-lab ###' ] && [ "$(tail -1 "$LAB_BLOCK")" = '### END khoj-lab ###' ]; then
    cat "$LAB_BLOCK" >> "$CFG"
  else
    echo "install-bootloader: khoj-lab grub-block gave no block; the recovery entries come with the first start" >&2
  fi
  rm -f "$LAB_BLOCK"
fi
cat "$CFG"
# Check the lock: a superuser is set, no password is defined, and every entry is --unrestricted.
grep -qx 'set superusers="khoj"' "$CFG"
if grep -Eq '^[[:space:]]*password(_pbkdf2)?[[:space:]]' "$CFG"; then echo "grub.cfg must not define a password" >&2; exit 1; fi
[ "$(grep -c '^menuentry ' "$CFG")" -ge 1 ]
[ "$(grep -c '^menuentry ' "$CFG")" = "$(grep -c '^menuentry .* --unrestricted {$' "$CFG")" ]
# Secure Boot: replace the unsigned EFI GRUB with Debian's signed shim -> GRUB chain (secureboot/README.md).
SB="${RECIPEDIR:-}/../secureboot/install-esp.sh"
[ ! -f "$SB" ] || sh "$SB" "$DEP" "$M/boot/efi"
find "$M/boot/efi" | head -20
