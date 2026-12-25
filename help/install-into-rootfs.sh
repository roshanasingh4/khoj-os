#!/bin/sh
# Install the OS Help app into the image root ($ROOTDIR): static pages that khoj-web serves at /help/.
# Runs during the image build, after help/ci-prebuild.sh. Writes only under $ROOTDIR/usr. POSIX sh.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HELP=$(cd "$(dirname "$0")" && pwd)

if [ ! -f "$HELP/dist/www/help/index.html" ]; then
  if command -v go >/dev/null && [ -d "$HELP/../docs/guides" ]; then
    (cd "$HELP" && go run ./cmd/khoj-help-build -out "$HELP/dist/www/help")
  else
    # Help is not needed to boot: the image still builds without it.
    echo "warning: help/dist is missing (run help/ci-prebuild.sh); installing without the Help app" >&2
    exit 0
  fi
fi
DEST="$ROOTDIR/usr/share/khoj-os/www/help"
mkdir -p "$DEST"
cp -R "$HELP/dist/www/help/." "$DEST/"
chmod -R a+rX,go-w "$DEST"
if [ "$(id -u)" = 0 ]; then chown -R 0:0 "$DEST"; fi
echo "khoj help installed: $(find "$DEST" -name '*.html' | wc -l) pages, $(du -sh "$DEST" | cut -f1)"
