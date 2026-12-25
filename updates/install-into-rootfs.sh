#!/bin/sh
# Installs khoj-update (offline OS updates) into the image root ($ROOTDIR). Copies into $ROOTDIR/usr only and
# enables systemd units (docs/contracts.md). Uses updates/bin/khoj-update-serve from ci-prebuild.sh if it is there.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
U=$ROOTDIR/usr/lib/systemd/system

install -D -m 0755 "$here/device/khoj-update" "$ROOTDIR/usr/bin/khoj-update"
install -D -m 0755 "$here/stick/khoj-update-stick" "$ROOTDIR/usr/bin/khoj-update-stick"
install -D -m 0755 "$here/device/khoj-grub-cfg" "$ROOTDIR/usr/lib/khoj-os/updates/khoj-grub-cfg"
install -D -m 0644 "$here/device/update.conf" "$ROOTDIR/usr/lib/khoj-os/updates/update.conf"
install -d "$ROOTDIR/usr/lib/khoj-os/updates/update.conf.d"
install -D -m 0644 "$here/device/90-khoj-update-usb.rules" "$ROOTDIR/usr/lib/udev/rules.d/90-khoj-update-usb.rules"
install -D -m 0644 "$here/device/khoj-update.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-update.conf"
for f in "$here"/device/systemd/*; do
  install -D -m 0644 "$f" "$U/${f##*/}"
done

# Trusted update keys (public, ASCII-armored). Without one, the computer refuses every update (fail closed).
install -d "$ROOTDIR/usr/share/khoj-os/updates/keys"
found=0
for k in "$here"/keys/*.asc; do
  [ -f "$k" ] || continue
  install -m 0644 "$k" "$ROOTDIR/usr/share/khoj-os/updates/keys/"
  found=1
done
[ $found = 1 ] || echo "install-into-rootfs: WARNING no updates/keys/*.asc; this image will refuse all updates" >&2

if [ -x "$here/bin/khoj-update-serve" ]; then
  install -D -m 0755 "$here/bin/khoj-update-serve" "$ROOTDIR/usr/bin/khoj-update-serve"
else
  echo "install-into-rootfs: no updates/bin/khoj-update-serve (run updates/ci-prebuild.sh); hubs cannot serve a mirror" >&2
fi

systemctl --root="$ROOTDIR" enable khoj-update-boot.service khoj-update.timer khoj-update-apply.timer \
  khoj-update-idle.service khoj-update-grub.path
echo "install-into-rootfs: khoj-update installed"
