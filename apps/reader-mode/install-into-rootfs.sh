#!/bin/sh
# Installs the reading layer into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/share/khoj-os/www/reader-mode/          served by khoj-web at /reader-mode/ (JS module, styles, theme,
#                                                eSpeak NG voice, glossary, the contrast extension's id)
#   /usr/share/khoj-os/reader-mode/extension/    the contrast extension (CRX3), its update file, and
#                                                chromium-extension.json, its entry for safety/'s ExtensionSettings
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
WWW=$ROOTDIR/usr/share/khoj-os/www/reader-mode
EXT=$ROOTDIR/usr/share/khoj-os/reader-mode/extension
note() { echo "apps/reader-mode: $1" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; }

[ -f "$HERE/www/espeak/espeak.wasm" ] || note "no eSpeak NG voice (run ci-prebuild.sh); read-aloud needs the local TTS service"
[ -f "$HERE/www/glossary/meta.json" ] || note "no glossary (run ci-prebuild.sh); the word pop-up says so"

rm -rf "$WWW" "$EXT"
install -d -m 0755 "$WWW"
cp -R "$HERE/www/." "$WWW/"
find "$WWW" -name '.*' -prune -exec rm -rf {} +
find "$WWW" -type d -exec chmod 0755 {} + && find "$WWW" -type f -exec chmod 0644 {} +

if [ -f "$HERE/dist/extension/khoj-a11y.crx" ] && [ -f "$HERE/dist/extension/chromium-extension.json" ]; then
  for f in khoj-a11y.crx khoj-a11y-updates.xml chromium-extension.json; do
    install -D -m 0644 "$HERE/dist/extension/$f" "$EXT/$f"
  done
else
  note "no contrast extension (run ci-prebuild.sh); high contrast covers Khoj's own pages only"
fi
du -sh "$WWW" >&2
