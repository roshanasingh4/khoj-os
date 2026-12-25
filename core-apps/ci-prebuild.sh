#!/usr/bin/env bash
# Prebuild for the everyday apps and Khoj Settings (docs/contracts.md: <folder>/ci-prebuild.sh). GitHub Actions only:
# run from the repo root on the Ubuntu runner, with Docker and Python 3. Outputs, all under core-apps/:
#   bin/khoj-settings   the Settings app, built in debian:trixie
#   dist/debs/          the apps of packages.txt with their dependency closure, a flat apt repository (offline install)
#   dist/applications/  the apps' .desktop files with plain names in 8 languages (gen-desktop.py, from the debs)
#   dist/theme/         gtk.css, khoj-light.css, khoj-dark.css and tokens.json (gen-gtk-css.py, from the shared tokens)
#   dist/icons/Khoj/    the Khoj icon theme; dist/desktop.d/ the shell's extra apps and tiles (gen-icons.py)
#   dist/sizes.tsv      what each app adds on top of the desktop session, when desktop/dist/debs exists
# Environment:
#   KHOJ_STRICT=1   any failure is fatal (core-apps.yml). Otherwise the apps are left out with a warning.
#   KHOJ_DESKTOP_TOKENS / KHOJ_DESKTOP_DESIGN   as in desktop/ci-prebuild.sh
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"
TOKENS="${KHOJ_DESKTOP_TOKENS:-../web/www/shared/khoj-os.css}"
DESIGN="${KHOJ_DESKTOP_DESIGN:-../design/desktop/2-abhrak}"

fail() {
  if [ "$STRICT" = 1 ]; then echo "error: core-apps: $*" >&2; exit 1; fi
  echo "::warning::core-apps: $* (the image is built without the core apps)"
  rm -rf dist bin
  exit 0
}

rm -rf dist bin .work/trixie-prebuild.log .work/desktop-manifest.tsv .work/desktop-packages.txt
mkdir -p dist .work   # .work/debs-cache is kept (the CI cache)

echo "== GTK theme from $TOKENS"
[ -f "$TOKENS" ] || fail "no design tokens at $TOKENS"
python3 -I theme/gen-gtk-css.py "$TOKENS" dist/theme || fail "gtk.css generation failed"

echo "== Khoj icon theme and tiles from $DESIGN"
[ -f "$DESIGN/os.js" ] || fail "no identity assets at $DESIGN/os.js"
python3 -I icons/gen-icons.py dist || fail "icon generation failed"
[ -s dist/icons/Khoj/index.theme ] && [ -s dist/desktop.d/icons/tile-core-camera.svg ] || fail "icons are missing"
mkdir -p dist/desktop.d/apps
cp apps/core-apps.json dist/desktop.d/apps/50-core-apps.json

# Sizes are measured on top of the desktop session's packages, when its prebuild ran first (core-apps.yml).
if [ -s ../desktop/dist/debs/manifest.tsv ]; then cp ../desktop/dist/debs/manifest.tsv .work/desktop-manifest.tsv; fi

echo "== khoj-settings, Debian packages and .desktop files (debian:trixie)"
log=.work/trixie-prebuild.log
docker run --rm -v "$PWD:/core" -e OWNER="$(id -u):$(id -g)" debian:trixie \
  bash /core/ci/trixie-prebuild.sh 2>&1 | tee "$log" || fail "the debian:trixie build container failed"
grep -q '^SETTINGS_BUILD=ok' "$log" || fail "khoj-settings did not build"
grep -q '^DEBS=ok' "$log" && [ -s dist/debs/Packages ] || fail "downloading the Debian packages failed"
grep -q '^DESKTOP_FILES=ok' "$log" || fail "the .desktop files were not generated"
echo "core-apps: $(du -sh dist | cut -f1) in dist/, khoj-settings $(du -h bin/khoj-settings | cut -f1)"
