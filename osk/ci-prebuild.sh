#!/usr/bin/env bash
# Prebuild for the on-screen keyboard (docs/contracts.md: <folder>/ci-prebuild.sh). GitHub Actions only: run from the
# repo root on the Ubuntu runner, with Docker, Python 3 and Node. Outputs, all under osk/:
#   bin/khoj-osk           the keyboard, built in debian:trixie against trixie's GTK 4 and gtk4-layer-shell
#   dist/fcitx5/           libkhojosk.so and khojosk.conf, the Fcitx5 module that commits the keyboard's text
#   dist/share/            /usr/share/khoj-os/osk: layouts/ (generated), theme/osk-{light,dark,contrast}.css (from
#                          the shared design tokens), icons/ (the identity's, plus the keyboard's own), i18n/
# The keyboard needs no packages of its own: GTK 4, gtk4-layer-shell, json-glib, librsvg and ALSA come with the
# desktop (desktop/packages.txt), Fcitx5 with lang/.
# Environment:
#   KHOJ_STRICT=1      any failure is fatal (osk.yml). Otherwise the keyboard is left out with a warning.
#   KHOJ_OSK_TOKENS    the design-token stylesheet, relative to osk/ (default ../web/www/shared/khoj-os.css)
#   KHOJ_OSK_DESIGN    the identity's folder with the designers' exported shared/icons.svg (default ../design/desktop/2-abhrak)
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"
TOKENS="${KHOJ_OSK_TOKENS:-../web/www/shared/khoj-os.css}"
CONTRAST=../apps/reader-mode/www/theme/tokens.css
DESIGN="${KHOJ_OSK_DESIGN:-../design/desktop/2-abhrak}"

fail() {
  if [ "$STRICT" = 1 ]; then echo "error: osk: $*" >&2; exit 1; fi
  echo "::warning::osk: $* (the image is built without the on-screen keyboard)"
  rm -rf dist bin
  exit 0
}

rm -rf dist bin .work/assets
mkdir -p dist/share/theme dist/share/icons dist/fcitx5 bin .work

echo "== layouts"
python3 -I layouts/gen-layouts.py dist/share/layouts || fail "layout generation failed"

echo "== theme from $TOKENS"
if [ ! -f "$TOKENS" ] || [ ! -f "$CONTRAST" ]; then fail "no design tokens at $TOKENS or $CONTRAST"; fi
python3 -I theme/gen-css.py "$TOKENS" "$CONTRAST" ../desktop/theme/gen-theme.py dist/share/theme ||
  fail "stylesheet generation failed"

echo "== icons from $DESIGN"
[ -f "$DESIGN/shared/icons.svg" ] || fail "no identity icons at $DESIGN/shared/icons.svg"
node ../desktop/theme/extract-assets.mjs "$DESIGN" .work/assets || fail "asset extraction failed"
for i in globe gear left right keyboard chevron-down; do
  cp ".work/assets/icons/$i.svg" dist/share/icons/ || fail "the identity has no $i icon"
done
cp theme/icons/*.svg dist/share/icons/

mkdir -p dist/share/i18n
cp i18n/*.json dist/share/i18n/
cp fcitx5/khojosk.conf dist/fcitx5/

echo "== khoj-osk and libkhojosk (debian:trixie)"
log=.work/trixie-build.log
docker run --rm -v "$PWD:/osk" -e OWNER="$(id -u):$(id -g)" debian:trixie \
  bash /osk/ci/trixie-build.sh 2>&1 | tee "$log" || fail "the debian:trixie build container failed"
grep -q '^OSK_BUILD=ok' "$log" || fail "khoj-osk did not build"
grep -q '^FCITX_BUILD=ok' "$log" || fail "the khojosk Fcitx5 module did not build"
echo "osk: $(du -sh dist | cut -f1) in dist/, khoj-osk $(du -h bin/khoj-osk | cut -f1)"
