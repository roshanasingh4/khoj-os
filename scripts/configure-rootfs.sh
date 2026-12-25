#!/bin/sh
# Runs inside the image chroot during the build (GitHub Actions only).
set -eux
echo khoj-os > /etc/hostname
printf '127.0.0.1 localhost\n127.0.1.1 khoj-os\n' > /etc/hosts
sed -i 's/^# *en_IN UTF-8/en_IN UTF-8/; s/^# *hi_IN UTF-8/hi_IN UTF-8/; s/^# *en_US.UTF-8/en_US.UTF-8/' /etc/locale.gen
locale-gen
echo 'LANG=en_IN.UTF-8' > /etc/default/locale
ln -sf /usr/share/zoneinfo/Asia/Kolkata /etc/localtime

# The student account (fixed uid so policies and files are stable across updates). No password: kiosk only.
id student 2>/dev/null || useradd --uid 1000 --create-home --home-dir /home/student --shell /bin/sh \
  --groups video,render,input student
passwd -l root

# zram: 50% of RAM, zstd (4 GB lab PCs).
printf 'ALGO=zstd\nPERCENT=50\nPRIORITY=100\n' > /etc/default/zramswap

systemctl enable khoj-kiosk.service NetworkManager.service systemd-resolved.service zramswap.service
systemctl set-default graphical.target
systemctl mask apt-daily.timer apt-daily-upgrade.timer || true

# Initramfs with the OSTree module, so the kernel can find and mount the deployed tree.
dpkg -L ostree-boot | grep -E 'dracut|initramfs|grub' || true
K=$(ls /usr/lib/modules | head -1)
dracut --force --no-hostonly --add ostree /boot/initrd.img-$K $K
ls -l /boot
