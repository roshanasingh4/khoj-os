#!/bin/sh
# Installs the life-skills app into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/lib/khoj-os/life-skills/khoj-lifeskills      server on 127.0.0.1:8739 (runs as the student)
#   /usr/share/khoj-os/apps/life-skills/              pages, missions, sample images
#   /usr/share/khoj-os/apps.d/khoj-lifeskills.json    launcher entry for the shell
#   /usr/lib/tmpfiles.d/khoj-lifeskills.conf          creates ~/Documents/My Documents for the student
#   /usr/lib/systemd/system/khoj-lifeskills.socket    enabled for sockets.target: starts the server on the first request
#   /usr/lib/systemd/system/khoj-lifeskills.service   started by the socket, not at boot
#   /usr/lib/systemd/system/khoj-lifeskills-dirs.service  makes ~/Documents/My Documents before each start
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
# Prebuild output missing: skip, so the image still builds. KHOJ_STRICT=1 makes it fatal.
skip() { echo "apps/life-skills: $1; not installed" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; exit 0; }
HERE=$(cd "$(dirname "$0")" && pwd)
SHARE=$ROOTDIR/usr/share/khoj-os/apps/life-skills

[ -x "$HERE/bin/khoj-lifeskills" ] || skip "run apps/life-skills/ci-prebuild.sh first"

install -d -m 0755 "$ROOTDIR/usr/lib/khoj-os/life-skills" "$ROOTDIR/usr/lib/systemd/system" \
  "$ROOTDIR/usr/lib/tmpfiles.d" "$ROOTDIR/usr/share/khoj-os/apps.d"
install -m 0755 "$HERE/bin/khoj-lifeskills" "$ROOTDIR/usr/lib/khoj-os/life-skills/khoj-lifeskills"
install -m 0644 "$HERE/systemd/khoj-lifeskills.service" "$ROOTDIR/usr/lib/systemd/system/khoj-lifeskills.service"
install -m 0644 "$HERE/systemd/khoj-lifeskills.socket" "$ROOTDIR/usr/lib/systemd/system/khoj-lifeskills.socket"
install -m 0644 "$HERE/systemd/khoj-lifeskills-dirs.service" "$ROOTDIR/usr/lib/systemd/system/khoj-lifeskills-dirs.service"
install -m 0644 "$HERE/systemd/khoj-lifeskills.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-lifeskills.conf"
install -m 0644 "$HERE/launcher/khoj-lifeskills.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-lifeskills.json"
rm -rf "$SHARE"
install -d -m 0755 "$SHARE"
cp -R "$HERE/www/." "$SHARE/"
find "$SHARE" -name '.*' -prune -exec rm -rf {} +
find "$SHARE" -type d -exec chmod 0755 {} + && find "$SHARE" -type f -exec chmod 0644 {} +

if [ "$ROOTDIR" = / ]; then
  systemctl enable khoj-lifeskills.socket
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-lifeskills.socket
else
  install -d "$ROOTDIR/etc/systemd/system/sockets.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-lifeskills.socket "$ROOTDIR/etc/systemd/system/sockets.target.wants/khoj-lifeskills.socket"
fi
du -sh "$SHARE" "$ROOTDIR/usr/lib/khoj-os/life-skills"
