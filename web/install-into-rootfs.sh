#!/bin/sh
# Install khoj-web, the shell UI and the books data into the image root ($ROOTDIR).
# Runs during the image build, after web/ci-prebuild.sh. Writes only under $ROOTDIR/usr. POSIX sh.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
WEB=$(cd "$(dirname "$0")" && pwd)

if [ ! -x "$WEB/bin/khoj-web" ]; then
  if command -v go >/dev/null; then
    (cd "$WEB" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-web ./cmd/khoj-web)
  else
    echo "web/bin/khoj-web is missing: run web/ci-prebuild.sh first" >&2; exit 1
  fi
fi

install -Dm755 "$WEB/bin/khoj-web" "$ROOTDIR/usr/bin/khoj-web"
install -Dm644 "$WEB/systemd/khoj-web.service" "$ROOTDIR/usr/lib/systemd/system/khoj-web.service"
install -Dm644 "$WEB/systemd/50-khoj-web.rules" "$ROOTDIR/usr/share/polkit-1/rules.d/50-khoj-web.rules"
# Enable without touching /etc: a wants link in /usr, plus a preset for preset-all.
mkdir -p "$ROOTDIR/usr/lib/systemd/system/multi-user.target.wants"
ln -sf ../khoj-web.service "$ROOTDIR/usr/lib/systemd/system/multi-user.target.wants/khoj-web.service"
mkdir -p "$ROOTDIR/usr/lib/systemd/system-preset"
echo 'enable khoj-web.service' > "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-web.preset"

# The UI (including the setup, guardian and blocked screens, which live in web/www too).
mkdir -p "$ROOTDIR/usr/share/khoj-os/www"
cp -R "$WEB/www/." "$ROOTDIR/usr/share/khoj-os/www/"
find "$ROOTDIR/usr/share/khoj-os/www" -name '.*' -prune -exec rm -rf {} +
chmod -R a+rX,go-w "$ROOTDIR/usr/share/khoj-os/www"

# Books data from ci-prebuild.sh. Without it the books screen says the books aren't installed.
mkdir -p "$ROOTDIR/usr/share/khoj-os/books"
if [ -d "$WEB/dist/books" ]; then
  cp -R "$WEB/dist/books/." "$ROOTDIR/usr/share/khoj-os/books/"
  chmod -R a+rX,go-w "$ROOTDIR/usr/share/khoj-os/books"
else
  echo "warning: web/dist/books is missing; installing without books" >&2
fi
# Root owns everything (cp -R with no ownership kept; this also drops the CI runner's uid if a copy kept it).
if [ "$(id -u)" = 0 ]; then
  chown -R 0:0 "$ROOTDIR/usr/share/khoj-os/www" "$ROOTDIR/usr/share/khoj-os/books"
fi
echo "khoj-web installed: $(du -sh "$ROOTDIR/usr/share/khoj-os/www" | cut -f1) UI, $(du -sh "$ROOTDIR/usr/share/khoj-os/books" | cut -f1) books"
