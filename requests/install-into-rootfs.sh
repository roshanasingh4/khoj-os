#!/bin/sh
# Installs the Requests system into the image root ($ROOTDIR), from ci-prebuild.sh's output:
#   /usr/lib/khoj-os/requests/khoj-requests, khoj-requests.service and khoj-requests.socket (enabled, wants link in
#   /usr; it starts the service on the first request)
#   /usr/share/khoj-os/requests/www/ (My requests, rq.js for the Ask buttons, i18n/), served by khoj-web at /requests/
# A missing binary is skipped with a warning, so the image still builds; KHOJ_STRICT=1 makes it fatal.
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/requests
WWW=$R/usr/share/khoj-os/requests/www
UNITS=$R/usr/lib/systemd/system

if [ ! -x "$HERE/bin/khoj-requests" ]; then
  echo "requests: bin/khoj-requests missing (run requests/ci-prebuild.sh first); requests not installed" >&2
  [ -z "${KHOJ_STRICT:-}" ] || [ "${KHOJ_STRICT:-}" = 0 ] || exit 1
  exit 0
fi
install -d -m 0755 "$LIB" "$WWW/i18n" "$UNITS/sockets.target.wants"
install -m 0755 "$HERE/bin/khoj-requests" "$LIB/khoj-requests"
install -m 0644 "$HERE/systemd/khoj-requests.service" "$UNITS/khoj-requests.service"
install -m 0644 "$HERE/systemd/khoj-requests.socket" "$UNITS/khoj-requests.socket"
# Started on the first request, not at boot: only the socket is enabled.
ln -sf ../khoj-requests.socket "$UNITS/sockets.target.wants/khoj-requests.socket"
rm -f "$UNITS/multi-user.target.wants/khoj-requests.service"
install -D -m 0644 /dev/stdin "$R/usr/lib/systemd/system-preset/80-khoj-requests.preset" <<'PRESET'
enable khoj-requests.socket
PRESET
cp "$HERE"/www/*.html "$HERE"/www/*.css "$HERE"/www/*.js "$WWW/"
cp "$HERE"/i18n/*.json "$WWW/i18n/"
chmod -R a+rX,go-w "$WWW" "$LIB"
install -D -m 0644 "$HERE/README.md" "$R/usr/share/doc/khoj-os-requests/README.md"
echo "requests: done"
