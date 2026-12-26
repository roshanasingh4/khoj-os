#!/bin/sh
# TEST BUILDS ONLY. .github/workflows/updates.yml copies this folder to a top-level zz-updates-test/ (with the
# workflow's throwaway public key as ci-key.asc) before debos runs, so the image's own run-component-hooks.sh runs
# it after updates/install-into-rootfs.sh. Release images never contain it. It changes, under /usr only:
#   - the trusted update key: only the CI run's throwaway key
#   - shorter waits (idle 1 minute, boot confirmation 150 s, checks every minute)
#   - the "internet" is the CI runner (http://10.0.2.2:8741/repo), and updates start paused
#   - khoj-update-ci-agent: the test switches metered and paused through it (see that file)
#   - every khoj-update log line also on the serial console
#   - a stand-in boot chain for secureboot/install-esp.sh (copied here by the workflow): an unsigned GRUB built like
#     Debian's signed one (prefix /EFI/debian), as shimx64/grubx64/mmx64.efi, plus manifest.tsv naming the version.
#     The real chain needs the secureboot/ prebuild, which this test leaves out. It tests the ESP update path, and
#     UEFI boots go through it.
#   - a stand-in GRUB theme (/usr/share/grub/themes/khoj/version, grub-theme.cfg), to test the theme copy into /boot
#   - lab/'s khoj-lab and its common.sh (copied here by the workflow), without lab's units: only for
#     `khoj-lab grub-block`, so the recovery entries in grub.cfg can only come from the image build and khoj-grub-cfg
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
K=$ROOTDIR/usr/share/khoj-os/updates/keys
U=$ROOTDIR/usr/lib/systemd/system
[ -f "$here/ci-key.asc" ] || { echo "zz-updates-test: ci-key.asc missing" >&2; exit 1; }
rm -f "$K"/*.asc
install -m 0644 "$here/ci-key.asc" "$K/ci-test-key.asc"

mkdir -p "$ROOTDIR/usr/lib/khoj-os/updates/update.conf.d" "$U/khoj-update.timer.d" "$U/khoj-update-apply.timer.d"
cat > "$ROOTDIR/usr/lib/khoj-os/updates/update.conf.d/50-ci-test.conf" <<'CONF'
# updates.yml test build only.
INTERNET_URL=http://10.0.2.2:8741/repo
PAUSED=1
IDLE_MINUTES=1
BOOT_CONFIRM_SECONDS=150
SERIAL_LOG_ALL=1
GRUB_DEBUG=1
CONF
cat > "$U/khoj-update.timer.d/50-ci-test.conf" <<'UNIT'
# updates.yml test build only.
[Timer]
# One empty assignment resets every trigger of the timer (a second one would drop OnBootSec again).
OnBootSec=
OnBootSec=60s
OnUnitActiveSec=60s
RandomizedDelaySec=0
AccuracySec=1s
UNIT
cat > "$U/khoj-update-apply.timer.d/50-ci-test.conf" <<'UNIT'
# updates.yml test build only.
[Timer]
OnBootSec=
OnBootSec=30s
OnCalendar=*:*:0/30
AccuracySec=1s
UNIT
install -D -m 0755 "$here/khoj-update-ci-agent" "$ROOTDIR/usr/lib/khoj-os-test/khoj-update-ci-agent"
cat > "$U/khoj-update-ci-agent.service" <<'UNIT'
# updates.yml test build only.
[Unit]
Description=Khoj OS updates CI test agent (test builds only)
After=NetworkManager.service

[Service]
ExecStart=/usr/lib/khoj-os-test/khoj-update-ci-agent
Restart=always

[Install]
WantedBy=multi-user.target
UNIT
systemctl --root="$ROOTDIR" enable khoj-update-ci-agent.service
if [ -f "$here/khoj-lab" ]; then
  install -D -m 0755 "$here/khoj-lab" "$ROOTDIR/usr/sbin/khoj-lab"
  install -D -m 0644 "$here/khoj-lab-common.sh" "$ROOTDIR/usr/lib/khoj-lab/common.sh"
fi
SB=$ROOTDIR/usr/lib/khoj-os/secureboot
if [ ! -s "$SB/shimx64.efi" ]; then
  install -D -m 0644 "$here/install-esp.sh" "$SB/install-esp.sh"
  chroot "$ROOTDIR" grub-mkimage -O x86_64-efi -p /EFI/debian -o /usr/lib/khoj-os/secureboot/grubx64.efi \
    part_gpt part_msdos fat ext2 search search_label search_fs_uuid configfile normal linux echo test loadenv \
    keystatus serial terminal efi_gop gfxterm sleep boot password_pbkdf2 cat ls
  cp "$SB/grubx64.efi" "$SB/shimx64.efi"
  cp "$SB/grubx64.efi" "$SB/mmx64.efi"
  printf 'khoj-update-ci-chain\tv1\n' > "$SB/manifest.tsv"
fi
# A stand-in GRUB theme (branding/ is left out of this test): a version file and a grub-theme.cfg of plain commands.
if [ ! -d "$ROOTDIR/usr/share/grub/themes/khoj" ]; then
  mkdir -p "$ROOTDIR/usr/share/grub/themes/khoj" "$ROOTDIR/usr/share/khoj-os/branding"
  echo v1 > "$ROOTDIR/usr/share/grub/themes/khoj/version"
  printf 'set menu_color_normal=light-gray/black\nset khoj_theme_version=v1\n' > "$ROOTDIR/usr/share/khoj-os/branding/grub-theme.cfg"
fi
echo "zz-updates-test: test key, short timers, the test agent, a stand-in boot chain and theme installed"
