#!/usr/bin/env bash
# Prebuild for the desktop session (docs/contracts.md: <folder>/ci-prebuild.sh). GitHub Actions only: run from the
# repo root on the Ubuntu runner, with Docker, Python 3 and Node. Outputs, all under desktop/:
#   bin/khoj-shell     the shell (taskbar, Start, quick settings, notifications, lock screen), built in debian:trixie
#   dist/debs/         labwc, GTK 4, gtk4-layer-shell and the rest of packages.txt with their dependency closure,
#                      a flat apt repository for install-into-rootfs.sh (offline)
#   dist/share/        /usr/share/khoj-os/desktop: shell-{light,dark}.css and tokens.json (from the shared design
#                      tokens), icons/, wallpapers, theme.ini, apps.json, the labwc config
#   dist/themes/       /usr/share/themes/Khoj-{Light,Dark}/labwc (window decorations, from the same tokens)
#   dist/default-session   present when KHOJ_DESKTOP_DEFAULT=1: the image boots the desktop instead of the kiosk
# Environment:
#   KHOJ_STRICT=1           any failure is fatal (desktop.yml). Otherwise the desktop is left out with a warning and
#                           the image keeps the kiosk.
#   KHOJ_DESKTOP_DEFAULT=1  make the desktop the default session (see install-into-rootfs.sh)
#   KHOJ_DESKTOP_TOKENS     the design-token stylesheet, relative to desktop/ (default ../web/www/shared/khoj-os.css)
#   KHOJ_DESKTOP_DESIGN     the mockup folder with os.js (drawn assets), relative to desktop/ (default ../design/desktop/2-abhrak)
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"
TOKENS="${KHOJ_DESKTOP_TOKENS:-../web/www/shared/khoj-os.css}"
DESIGN="${KHOJ_DESKTOP_DESIGN:-../design/desktop/2-abhrak}"

fail() {
  if [ "$STRICT" = 1 ]; then echo "error: desktop: $*" >&2; exit 1; fi
  echo "::warning::desktop: $* (the image is built without the desktop session)"
  rm -rf dist bin
  exit 0
}

rm -rf dist bin
mkdir -p dist/share .work

echo "== theme from $TOKENS"
[ -f "$TOKENS" ] || fail "no design tokens at $TOKENS"
python3 -I theme/gen-theme.py "$TOKENS" .work/theme || fail "theme generation failed"
mv .work/theme/themes dist/themes
cp .work/theme/shell-*.css .work/theme/tokens.json dist/share/
rm -rf .work/theme

echo "== drawn assets from $DESIGN"
[ -f "$DESIGN/os.js" ] || fail "no identity assets at $DESIGN/os.js"
node theme/extract-assets.mjs "$DESIGN" dist/share || fail "asset extraction failed"
for f in icons/tile-browser.svg icons/tile-khoj.svg icons/wifi.svg wallpaper-light.svg wallpaper-dark.svg lock-light.svg lock-dark.svg; do
  [ -s "dist/share/$f" ] || fail "asset extraction left out $f"
done

# The Start button is the one-colour Khoj OS symbol from branding/ (black in light mode, white in dark); the Browser
# keeps the full-colour logo.
LOGO=${KHOJ_BRANDING_LOGO:-../branding/logo}
for v in black white; do
  [ -s "$LOGO/khoj-os-symbol-$v.svg" ] || fail "no Khoj OS symbol at $LOGO/khoj-os-symbol-$v.svg"
  cp "$LOGO/khoj-os-symbol-$v.svg" "dist/share/icons/khoj-os-symbol-$v.svg"
done

cp theme/theme.ini session/apps.json session/fonts.conf dist/share/
python3 -I theme/gen-desktop-entries.py session/apps.json dist/share/icons dist || fail "desktop entries failed"
mkdir -p dist/i18n/shell
cp shell/i18n/*.json dist/i18n/shell/
mkdir -p dist/share/labwc
cp labwc/rc.xml labwc/menu.xml labwc/autostart labwc/environment dist/share/labwc/

echo "== khoj-shell and Debian packages (debian:trixie)"
log=.work/trixie-prebuild.log
docker run --rm -v "$PWD:/desktop" -e OWNER="$(id -u):$(id -g)" debian:trixie \
  bash /desktop/ci/trixie-prebuild.sh 2>&1 | tee "$log" || fail "the debian:trixie build container failed"
grep -q '^SHELL_BUILD=ok' "$log" || fail "khoj-shell did not build"
grep -q '^DEBS=ok' "$log" && [ -s dist/debs/Packages ] || fail "downloading the Debian packages failed"

if [ "${KHOJ_DESKTOP_DEFAULT:-0}" = 1 ]; then
  echo "built with KHOJ_DESKTOP_DEFAULT=1: the desktop is the default session" > dist/default-session
fi
echo "desktop: $(du -sh dist | cut -f1) in dist/, khoj-shell $(du -h bin/khoj-shell | cut -f1)"
