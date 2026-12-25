#!/bin/sh
# Installs khoj-policyd into the image root ($ROOTDIR). Copies into
# $ROOTDIR/usr only and enables the unit (docs/contracts.md).
# Needs policyd/bin/khoj-policyd from ci-prebuild.sh.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
bin="$here/bin/khoj-policyd"
[ -x "$bin" ] || { echo "install-into-rootfs: $bin missing; run policyd/ci-prebuild.sh first" >&2; exit 1; }

install -D -m 0755 "$bin" "$ROOTDIR/usr/bin/khoj-policyd"
install -D -m 0644 "$here/dist/khoj-policyd.service" "$ROOTDIR/usr/lib/systemd/system/khoj-policyd.service"
install -D -m 0644 "$here/dist/khoj-kiosk-policyd.conf" \
  "$ROOTDIR/usr/lib/systemd/system/khoj-kiosk.service.d/50-khoj-policyd.conf"
install -D -m 0644 "$here/dist/khoj-policyd.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-policyd.conf"
install -D -m 0644 "$here/dist/60-khoj-install-lock.rules" \
  "$ROOTDIR/usr/share/polkit-1/rules.d/60-khoj-install-lock.rules"

systemctl --root="$ROOTDIR" enable khoj-policyd.service
echo "install-into-rootfs: khoj-policyd installed"
