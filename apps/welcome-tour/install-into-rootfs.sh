#!/bin/sh
# Installs the welcome tour into the image root ($ROOTDIR); see docs/contracts.md, "Welcome tour".
#   /usr/share/khoj-os/www/tour/                     the tour, served by khoj-web at http://127.0.0.1:8730/tour/
#   /usr/share/khoj-os/apps.d/khoj-welcome-tour.json  its launcher entry (khoj-web's /api/apps; the home lists it)
#   /usr/share/applications/khoj-welcome-tour.desktop, its hicolor icon and /usr/lib/khoj-os/welcome-tour/ opener,
#     for the desktop session's Start
# Writes only under $ROOTDIR/usr. POSIX sh.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
dest="$ROOTDIR/usr/share/khoj-os/www/tour"
rm -rf "$dest"
mkdir -p "$dest"
cp -R "$here/www/." "$dest/"
find "$dest" -name '.*' -prune -exec rm -rf {} +
chmod -R a+rX,go-w "$dest"
install -Dm644 "$here/launcher/khoj-welcome-tour.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-welcome-tour.json"
install -Dm644 "$here/launcher/khoj-welcome-tour.desktop" "$ROOTDIR/usr/share/applications/khoj-welcome-tour.desktop"
install -Dm644 "$here/launcher/khoj-welcome-tour.svg" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-welcome-tour.svg"
install -Dm755 "$here/launcher/khoj-welcome-tour-open" "$ROOTDIR/usr/lib/khoj-os/welcome-tour/khoj-welcome-tour-open"
if [ "$(id -u)" = 0 ]; then
  chown -R 0:0 "$dest" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-welcome-tour.json" "$ROOTDIR/usr/share/applications/khoj-welcome-tour.desktop" \
    "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-welcome-tour.svg" "$ROOTDIR/usr/lib/khoj-os/welcome-tour"
fi
echo "welcome tour installed: $(du -sh "$dest" | cut -f1)"
