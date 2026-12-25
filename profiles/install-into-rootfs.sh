#!/bin/sh
# Installs khoj-profiles into the image root ($ROOTDIR). Copies into $ROOTDIR/usr only
# and enables the unit (docs/contracts.md). Needs profiles/bin/khoj-profiles from
# ci-prebuild.sh.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
bin="$here/bin/khoj-profiles"
[ -x "$bin" ] || { echo "install-into-rootfs: $bin missing; run profiles/ci-prebuild.sh first" >&2; exit 1; }

install -D -m 0755 "$bin" "$ROOTDIR/usr/bin/khoj-profiles"
install -D -m 0755 "$here/dist/khoj-profile-session" "$ROOTDIR/usr/lib/khoj-profiles/khoj-profile-session"
install -D -m 0644 "$here/dist/khoj-profiles.service" "$ROOTDIR/usr/lib/systemd/system/khoj-profiles.service"
install -D -m 0644 "$here/dist/40-khoj-profiles.conf" \
  "$ROOTDIR/usr/lib/systemd/system/khoj-kiosk.service.d/40-khoj-profiles.conf"
install -D -m 0644 "$here/dist/khoj-profiles.sysusers" "$ROOTDIR/usr/lib/sysusers.d/khoj-profiles.conf"
install -D -m 0644 "$here/dist/khoj-profiles.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-profiles.conf"

# The picker and the Parent corner, served by khoj-profiles itself on 127.0.0.1:8736.
mkdir -p "$ROOTDIR/usr/share/khoj-os/profiles"
cp -R "$here/www/." "$ROOTDIR/usr/share/khoj-os/profiles/"
find "$ROOTDIR/usr/share/khoj-os/profiles" -name '.*' -prune -exec rm -rf {} +
chmod -R a+rX,go-w "$ROOTDIR/usr/share/khoj-os/profiles"

# Enable without touching /etc: a wants link in /usr, plus a preset.
mkdir -p "$ROOTDIR/usr/lib/systemd/system/multi-user.target.wants"
ln -sf ../khoj-profiles.service "$ROOTDIR/usr/lib/systemd/system/multi-user.target.wants/khoj-profiles.service"
mkdir -p "$ROOTDIR/usr/lib/systemd/system-preset"
echo 'enable khoj-profiles.service' > "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-profiles.preset"
echo "install-into-rootfs: khoj-profiles installed"
