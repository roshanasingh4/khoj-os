#!/bin/sh
# Reshape the Debian tree into the layout OSTree expects (runs on the build host; $ROOTDIR is the tree).
set -eux
R="${ROOTDIR:?ROOTDIR must be set}"
# kernel version folder names are plain
# shellcheck disable=SC2012
K=$(ls "$R/usr/lib/modules" | sort -V | tail -1)
cp "$R/boot/vmlinuz-$K" "$R/usr/lib/modules/$K/vmlinuz"
cp "$R/boot/initrd.img-$K" "$R/usr/lib/modules/$K/initramfs.img"
rm -rf "${R:?}"/boot/*
# /etc lives in /usr/etc; OSTree merges local changes into /etc at deploy time. The tree must not have both.
mv "$R/etc" "$R/usr/etc"
# The package database moves into /usr (the OS is updated as a whole, never with apt on the device).
mkdir -p "$R/usr/share/dpkg" && mv "$R/var/lib/dpkg" "$R/usr/share/dpkg/database"
# /opt (the Khoj browser) must be part of the read-only OS.
mv "$R/opt" "$R/usr/lib/opt" && ln -s usr/lib/opt "$R/opt"
# Writable places point into /var, which OSTree keeps between updates.
for d in home root srv mnt media; do rm -rf "${R:?}/$d"; done
ln -s var/home "$R/home"; ln -s var/roothome "$R/root"; ln -s var/srv "$R/srv"; ln -s var/mnt "$R/mnt"; ln -s run/media "$R/media"
mkdir -p "$R/sysroot" && ln -s sysroot/ostree "$R/ostree"
rm -rf "${R:?}"/var/* "${R:?}"/tmp/*
ls -la "$R"
