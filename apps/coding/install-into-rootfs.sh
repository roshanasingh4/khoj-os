#!/bin/sh
# Installs the offline coding apps into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/lib/khoj-os/coding/khoj-coding          static server on 127.0.0.1:8735
#   /usr/share/khoj-os/apps/coding/              pages, lessons, vendor/pyodide, vendor/blockly
#   /usr/lib/systemd/system/khoj-coding.socket   enabled for sockets.target: starts the server on the first request
#   /usr/lib/systemd/system/khoj-coding.service  started by the socket, not at boot
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
# Prebuild outputs missing (a failed download): skip, so the image still builds. KHOJ_STRICT=1 makes it fatal.
skip() { echo "apps/coding: $1; not installed" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; exit 0; }
HERE=$(cd "$(dirname "$0")" && pwd)
SHARE=$ROOTDIR/usr/share/khoj-os/apps/coding

[ -x "$HERE/bin/khoj-coding" ] && [ -f "$HERE/www/vendor/pyodide/pyodide.mjs" ] && [ -f "$HERE/www/vendor/blockly/blockly_compressed.js" ] ||
  skip "run apps/coding/ci-prebuild.sh first"

install -d -m 0755 "$ROOTDIR/usr/lib/khoj-os/coding" "$ROOTDIR/usr/lib/systemd/system"
install -m 0755 "$HERE/bin/khoj-coding" "$ROOTDIR/usr/lib/khoj-os/coding/khoj-coding"
install -m 0644 "$HERE/systemd/khoj-coding.service" "$ROOTDIR/usr/lib/systemd/system/khoj-coding.service"
install -m 0644 "$HERE/systemd/khoj-coding.socket" "$ROOTDIR/usr/lib/systemd/system/khoj-coding.socket"
rm -rf "$SHARE"
install -d -m 0755 "$SHARE"
cp -R "$HERE/www/." "$SHARE/"
find "$SHARE" -type d -exec chmod 0755 {} + && find "$SHARE" -type f -exec chmod 0644 {} +

if [ "$ROOTDIR" = / ]; then
  systemctl enable khoj-coding.socket
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-coding.socket
else
  install -d "$ROOTDIR/etc/systemd/system/sockets.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-coding.socket "$ROOTDIR/etc/systemd/system/sockets.target.wants/khoj-coding.socket"
fi
du -sh "$SHARE" "$ROOTDIR/usr/lib/khoj-os/coding"
