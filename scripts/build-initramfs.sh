#!/bin/sh
# Runs inside the image chroot: an initramfs with the OSTree module, so the kernel can find and mount the deployed tree.
set -eux
found=; for m in /usr/lib/dracut/modules.d/*ostree*; do [ -e "$m" ] && found=1 && echo "$m"; done
[ -n "$found" ] || { echo "no ostree dracut module" >&2; exit 1; }
# kernel version folder names are plain
# shellcheck disable=SC2012
K=$(ls /usr/lib/modules | sort -V | tail -1)
dracut --force --no-hostonly --add ostree --kver "$K" "/boot/initrd.img-$K"
lsinitrd "/boot/initrd.img-$K" | grep -E 'ostree-prepare-root|virtio_blk|ext4|plymouth|themes/khoj' | head -20 || true
ls -l /boot
