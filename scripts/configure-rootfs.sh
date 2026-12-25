#!/bin/sh
# Runs inside the image chroot during the build (GitHub Actions only).
set -eux
echo khoj-os > /etc/hostname
printf '127.0.0.1 localhost\n127.0.1.1 khoj-os\n::1 localhost ip6-localhost ip6-loopback\n' > /etc/hosts
# The Khoj browser's own update check (khoj-browser ADR 0011) fetches update.json and the .deb from GitHub Releases,
# which redirect to these hosts. On Khoj OS the browser is updated with the OS (OSTree), and a .deb can't be installed,
# so the check is cut off here: no "update available" notice on the new tab page, no download. The browser has no
# setting for this on Linux; the fix in the browser is asked of khoj-browser (docs/ci-status.md).
printf '0.0.0.0 release-assets.githubusercontent.com objects.githubusercontent.com github-releases.githubusercontent.com\n' >> /etc/hosts
# The eight Khoj languages (docs/i18n.md), each as <code>_IN.UTF-8, plus en_US for tools that expect it.
for loc in en_IN hi_IN mr_IN bn_IN ta_IN te_IN gu_IN kn_IN; do
  if grep -q "^# *$loc UTF-8" /etc/locale.gen; then sed -i "s/^# *$loc UTF-8/$loc UTF-8/" /etc/locale.gen
  elif ! grep -q "^$loc UTF-8" /etc/locale.gen; then echo "$loc UTF-8" >> /etc/locale.gen; fi
done
sed -i 's/^# *en_US.UTF-8/en_US.UTF-8/' /etc/locale.gen
locale-gen
echo 'LANG=en_IN.UTF-8' > /etc/default/locale
ln -sf /usr/share/zoneinfo/Asia/Kolkata /etc/localtime

# The student account (fixed uid so policies and files are stable across updates). No password: kiosk only.
# Its home is under /var (kept across updates); tmpfiles.d creates it at boot.
id student 2>/dev/null || useradd --uid 1000 --no-create-home --home-dir /var/home/student --shell /bin/sh \
  --groups video,render,input,audio student
passwd -l root

# zram: 50% of RAM, zstd (4 GB lab PCs).
printf 'ALGO=zstd\nPERCENT=50\nPRIORITY=100\n' > /etc/default/zramswap

systemctl enable khoj-kiosk.service khoj-boot-report.service NetworkManager.service systemd-resolved.service zramswap.service
systemctl set-default graphical.target
systemctl mask apt-daily.timer apt-daily-upgrade.timer || true
# Nothing on tty1 but the kiosk, and no text logins on other VTs (see also logind.conf.d/khoj-os.conf).
systemctl mask getty@tty1.service autovt@.service
printf 'Khoj OS\n\n' > /etc/issue
# Boot splash (placeholder theme until the visual identity is chosen). The initramfs is built later, with it.
plymouth-set-default-theme khoj
# No login prompt on the serial console: ttyS0 carries only the boot report (and a getty there would hang it up).
systemctl mask serial-getty@ttyS0.service

# A fresh machine id on every installed PC (first boot generates it).
: > /etc/machine-id
rm -f /var/lib/dbus/machine-id
