#!/bin/sh
# Installs the reading coach into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/lib/khoj-os/reading/khoj-reading            server on 127.0.0.1:8749 (DynamicUser), and libvosk.so beside it
#   /usr/lib/khoj-os/reading/khoj-reading-open       opens the app in the Khoj browser (used by the launcher)
#   /usr/share/khoj-os/apps/reading-coach/www/       pages
#   /usr/share/khoj-os/apps/reading-coach/content/   StoryWeaver stories and word lists (CC BY 4.0), JSON only
#   /usr/share/khoj-os/apps/reading-coach/models/    speech recognition models (models.tsv, use=ship)
#   /usr/share/khoj-os/apps.d/khoj-reading.json      launcher entry for the shell
#   /usr/share/applications/khoj-reading.desktop     launcher entry for the desktop session, icon in hicolor
#   /usr/lib/systemd/system/khoj-reading.socket      enabled for sockets.target: starts the server on the first request
#   /usr/lib/systemd/system/khoj-reading.service     started by the socket, not at boot
# No NCERT text is installed: the "From my school books" shelf reads the books khoj-web has on the computer.
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
# Prebuild output missing: skip, so the image still builds. KHOJ_STRICT=1 makes it fatal.
skip() { echo "apps/reading-coach: $1; not installed" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; exit 0; }
HERE=$(cd "$(dirname "$0")" && pwd)
LIB=$ROOTDIR/usr/lib/khoj-os/reading
SHARE=$ROOTDIR/usr/share/khoj-os/apps/reading-coach

[ -x "$HERE/bin/khoj-reading" ] && [ -f "$HERE/bin/libvosk.so" ] || skip "run apps/reading-coach/ci-prebuild.sh first"
ls "$HERE"/models/*/model.json >/dev/null 2>&1 || echo "apps/reading-coach: no speech models; the coach only reads aloud" >&2

install -d -m 0755 "$LIB" "$ROOTDIR/usr/lib/systemd/system" "$ROOTDIR/usr/share/khoj-os/apps.d" \
  "$ROOTDIR/usr/share/applications" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps"
install -m 0755 "$HERE/bin/khoj-reading" "$LIB/khoj-reading"
install -m 0644 "$HERE/bin/libvosk.so" "$LIB/libvosk.so"
install -m 0755 "$HERE/launcher/khoj-reading-open" "$LIB/khoj-reading-open"
install -m 0644 "$HERE/systemd/khoj-reading.service" "$ROOTDIR/usr/lib/systemd/system/khoj-reading.service"
install -m 0644 "$HERE/systemd/khoj-reading.socket" "$ROOTDIR/usr/lib/systemd/system/khoj-reading.socket"
install -m 0644 "$HERE/launcher/khoj-reading.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-reading.json"
install -m 0644 "$HERE/launcher/khoj-reading.desktop" "$ROOTDIR/usr/share/applications/khoj-reading.desktop"
install -m 0644 "$HERE/launcher/khoj-reading.svg" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-reading.svg"

rm -rf "$SHARE"
install -d -m 0755 "$SHARE/www" "$SHARE/content" "$SHARE/models"
cp -R "$HERE/www/." "$SHARE/www/"
# Content: the JSON the app reads, and the attribution the licence asks for. Not the curation tools.
(cd "$HERE/content" && find . -name '*.json' -o -name 'ATTRIBUTION.md') | while read -r f; do
  install -D -m 0644 "$HERE/content/$f" "$SHARE/content/$f"
done
[ -d "$HERE/models" ] && cp -R "$HERE/models/." "$SHARE/models/"
install -m 0644 "$HERE/LICENSES.md" "$SHARE/LICENSES.md"
find "$SHARE" -name '.*' -prune -exec rm -rf {} +
find "$SHARE" -type d -exec chmod 0755 {} + && find "$SHARE" -type f -exec chmod 0644 {} +

if [ "$ROOTDIR" = / ]; then
  systemctl enable khoj-reading.socket
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-reading.socket
else
  install -d "$ROOTDIR/etc/systemd/system/sockets.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-reading.socket "$ROOTDIR/etc/systemd/system/sockets.target.wants/khoj-reading.socket"
fi
du -sh "$SHARE/www" "$SHARE/content" "$SHARE/models" "$LIB"
