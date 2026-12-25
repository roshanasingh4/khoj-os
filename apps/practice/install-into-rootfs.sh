#!/bin/sh
# Installs maths practice into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/share/khoj-os/www/practice/              served by khoj-web at http://127.0.0.1:8730/practice/ (static files)
#   /usr/lib/khoj-os/practice/khoj-practice-open  opens it in the Khoj browser (used by the desktop entry)
#   /usr/share/khoj-os/apps.d/khoj-practice.json  launcher entry for the shell (app id khoj-practice)
#   /usr/share/applications/khoj-practice.desktop launcher entry for the desktop session, icon in hicolor
# Only files under /usr. If the prebuild did not run, nothing is installed and the image still builds; KHOJ_STRICT=1
# makes that fatal.
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
skip() { echo "apps/practice: $1; not installed" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; exit 0; }

[ -f "$HERE/www/data/skills.json" ] || skip "run apps/practice/ci-prebuild.sh first"

WWW=$ROOTDIR/usr/share/khoj-os/www/practice
rm -rf "$WWW"
install -d -m 0755 "$WWW" "$ROOTDIR/usr/lib/khoj-os/practice" "$ROOTDIR/usr/share/khoj-os/apps.d" \
  "$ROOTDIR/usr/share/applications" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps"
cp -R "$HERE/www/." "$WWW/"
find "$WWW" -name '.*' -prune -exec rm -rf {} +
find "$WWW" -type d -exec chmod 0755 {} + && find "$WWW" -type f -exec chmod 0644 {} +
install -m 0755 "$HERE/launcher/khoj-practice-open" "$ROOTDIR/usr/lib/khoj-os/practice/khoj-practice-open"
install -m 0644 "$HERE/launcher/khoj-practice.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-practice.json"
install -m 0644 "$HERE/launcher/khoj-practice.desktop" "$ROOTDIR/usr/share/applications/khoj-practice.desktop"
install -m 0644 "$HERE/www/icon.svg" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-practice.svg"
du -sh "$WWW" >&2
