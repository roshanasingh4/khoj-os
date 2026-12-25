#!/bin/bash
# CI only (branding.yml, boot-shots job), inside debian:trixie as root, from the repo root:
#   bash branding/ci/make-test-boot.sh out
# Builds what boot-shots.py boots in QEMU: Debian's kernel, a dracut initramfs with the Khoj OS splash installed the
# way the image installs it (install-into-rootfs.sh) plus a test driver (khojshot), and a GRUB ISO with the menu theme.
set -euxo pipefail
OUT=$(realpath "$1")
mkdir -p "$OUT"
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends dracut systemd systemd-sysv udev plymouth plymouth-label kbd procps \
  linux-image-amd64 grub-pc-bin grub-common xorriso mtools >/dev/null

ROOTDIR=/ bash branding/install-into-rootfs.sh
# What the image's initramfs build will see.
cat /etc/plymouth/plymouthd.conf 2>/dev/null || echo "no /etc/plymouth/plymouthd.conf"
plymouth-set-default-theme
ls /usr/lib/x86_64-linux-gnu/plymouth/ /usr/lib/x86_64-linux-gnu/plymouth/renderers/ || true
dpkg-query -W plymouth dracut linux-image-amd64 | tee "$OUT/versions.txt"

cp -R branding/ci/khojshot /usr/lib/dracut/modules.d/99khojshot
chmod 0755 /usr/lib/dracut/modules.d/99khojshot/*.sh
# kernel version folder names are plain
# shellcheck disable=SC2012
K=$(ls /usr/lib/modules | sort -V | tail -1)
dracut --force --no-hostonly --add "plymouth khojshot" --kver "$K" "$OUT/initrd.img"
lsinitrd "$OUT/initrd.img" | grep -E 'plymouth/themes|khojshot|plymouth/.*\.so|khoj-wait-display' | tee "$OUT/initrd-files.txt"
grep -q 'themes/khoj/symbol-100.png' "$OUT/initrd-files.txt"
grep -q 'themes/khoj-light/khoj-light.script' "$OUT/initrd-files.txt"
grep -q 'usr/lib/khoj-os/khoj-wait-display' "$OUT/initrd-files.txt"
grep -q 'plymouth-start.service.d/50-khoj-wait-display.conf' "$OUT/initrd-files.txt"
cp "/boot/vmlinuz-$K" "$OUT/vmlinuz"

# GRUB: an ISO that shows the menu with the theme, as it looks when someone presses Esc at start-up.
G=$(mktemp -d)
mkdir -p "$G/boot/grub/themes"
cp -R /usr/share/grub/themes/khoj "$G/boot/grub/themes/khoj"
{
  echo 'search --no-floppy --file /boot/grub/themes/khoj/theme.txt --set root'
  sed -e 's/^set timeout_style=hidden/set timeout_style=menu/' -e 's/^set timeout=0/set timeout=30/' \
    -e 's/^set gfxmode=auto/set gfxmode=1366x768,1280x800,1024x768,auto/' /usr/share/khoj-os/branding/grub-theme.cfg
  printf "menuentry 'Khoj OS' { true }\n"
  printf "menuentry 'Khoj OS (previous version)' { true }\n"
  printf "menuentry 'Khoj OS (safe graphics)' { true }\n"
} > "$G/boot/grub/grub.cfg"
cat "$G/boot/grub/grub.cfg"
grub-mkrescue -o "$OUT/grub.iso" "$G" 2>&1 | tail -3
chmod -R a+rX "$OUT"
