#!/usr/bin/env bash
# The on-screen keyboard in the desktop session, in a debian:trixie container, on labwc's headless backend (osk.yml).
# Run as root from the repo root, after desktop/ci-prebuild.sh and osk/ci-prebuild.sh, with the Khoj browser package
# at osk/.work/khoj-browser.deb (or Chromium is used):
#   docker run --rm --shm-size=1g -v "$PWD:/src" -w /src debian:trixie bash osk/ci/headless-test.sh
# 1. installs the desktop (desktop/install-into-rootfs.sh) and the keyboard (osk/install-into-rootfs.sh), ROOTDIR=/,
#    with Fcitx5 and GoVarnam as lang/ installs them, and Khoj's Fcitx5 defaults (lang/ime/fcitx5)
# 2. runs the session as "student" (osk/ci/session-test.sh): types into a GTK field and the browser, screenshots
#    into osk/.work/shots
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
SRC=$PWD
OUT=$SRC/osk/.work/shots
rm -rf "$OUT" && mkdir -p "$OUT"
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl dbus dbus-daemon python3 python3-gi \
  python3-websocket gir1.2-gtk-4.0 gir1.2-atspi-2.0 at-spi2-core grim wlr-randr fonts-noto-core fonts-noto-ui-core \
  fcitx5 fcitx5-modules fcitx5-varnam libgovarnam1 varnam-schemes-hi varnam-schemes-ta xkb-data libxkbcommon0 \
  procps psmisc libglib2.0-bin wayland-utils >/dev/null
KHOJ_STRICT=1 ROOTDIR=/ sh -eu desktop/install-into-rootfs.sh
KHOJ_STRICT=1 ROOTDIR=/ sh -eu osk/install-into-rootfs.sh
if [ -s osk/.work/khoj-browser.deb ]; then
  apt-get install -y -qq --no-install-recommends ./osk/.work/khoj-browser.deb >/dev/null
else
  echo "no Khoj browser package: using Chromium"
  apt-get install -y -qq --no-install-recommends chromium >/dev/null
fi
khoj-shell --version
khoj-osk --version
labwc --version | head -1
dpkg-query -W fcitx5 libfcitx5core7 2>/dev/null || dpkg-query -W fcitx5
ls -l /usr/lib/*/fcitx5/libkhojosk.so /usr/share/fcitx5/addon/khojosk.conf

# Khoj's Fcitx5 defaults, as lang/install-into-rootfs.sh puts them.
install -d /usr/share/khoj-os/lang/xdg/fcitx5
cp -R lang/ime/fcitx5/. /usr/share/khoj-os/lang/xdg/fcitx5/

id student >/dev/null 2>&1 || useradd -m -u 1000 -s /bin/sh student
export XDG_RUNTIME_DIR=/run/user/1000
install -d -m 0700 -o student -g student "$XDG_RUNTIME_DIR"
cp desktop/ci/policy-state.json /tmp/policy.json
chmod 0666 /tmp/policy.json
python3 -I desktop/ci/mock-policyd.py /tmp/policy.json > "$OUT/mock-policyd.log" 2>&1 &
for _ in $(seq 40); do curl -fsS -o /dev/null http://127.0.0.1:8731/v1/state && break; sleep 0.5; done

BROWSER=""
for b in /opt/khoj/khoj-browser /usr/bin/khoj-browser-stable /opt/khoj/chrome /usr/bin/chromium; do
  if [ -x "$b" ]; then BROWSER=$b; break; fi
done
cat > /usr/local/bin/khoj-test-browser <<SH
#!/bin/sh
exec $BROWSER --ozone-platform=wayland --no-sandbox --disable-gpu --disable-dev-shm-usage --no-first-run \
  --password-store=basic --user-data-dir=/tmp/khoj-browser \
  --disable-features=DisableLoadExtensionCommandLineSwitch --load-extension=/tmp/osk-test/ext "\$@"
SH
chmod 0755 /usr/local/bin/khoj-test-browser
install -d -o student /tmp/osk-test
cp osk/tests/field.html osk/tests/gtk-field.py /tmp/osk-test/
# The browser keeps the focused field in view with a content script that ships in the reading layer's extension
# (apps/reader-mode/extension/keep-in-view.js). Loaded here on its own, unpacked, over an http page as on Khoj OS.
install -d -o student /tmp/osk-test/ext
cp apps/reader-mode/extension/keep-in-view.js /tmp/osk-test/ext/
cat > /tmp/osk-test/ext/manifest.json <<'JSON'
{ "manifest_version": 3, "name": "keep-in-view (osk test)", "version": "1.0",
  "content_scripts": [ { "matches": ["<all_urls>"], "js": ["keep-in-view.js"], "run_at": "document_start",
                         "all_frames": true } ] }
JSON
python3 -I -m http.server 8740 --bind 127.0.0.1 --directory /tmp/osk-test > "$OUT/http.log" 2>&1 &

chown -R student "$OUT"
status=0
# Khoj's Fcitx5 defaults for everything on the session bus: a Fcitx5 that D-Bus starts on its own (the first
# fcitx5-remote call) must not write a profile with English only.
runuser -u student -- env XDG_RUNTIME_DIR="$XDG_RUNTIME_DIR" HOME=/home/student OUT="$OUT" SRC="$SRC" \
  XDG_CONFIG_DIRS=/usr/share/khoj-os/lang/xdg:/etc/xdg dbus-run-session -- bash "$SRC/osk/ci/session-test.sh" || status=$?
ls -l "$OUT"
exit "$status"
