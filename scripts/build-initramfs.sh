#!/bin/sh
# Runs inside the image chroot: an initramfs with the OSTree module, so the kernel can find and mount the deployed tree.
set -eux
ls /usr/lib/dracut/modules.d | grep -i ostree
K=$(ls /usr/lib/modules | sort -V | tail -1)
dracut --force --no-hostonly --add ostree --kver "$K" /boot/initrd.img-$K
lsinitrd /boot/initrd.img-$K | grep -E 'ostree-prepare-root|virtio_blk|ext4' | head -20 || true
ls -l /boot
