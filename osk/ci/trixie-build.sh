#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by osk/ci-prebuild.sh with osk/ mounted at /osk.
#   1. builds khoj-osk (osk/src/) -> /osk/bin/khoj-osk
#   2. builds the khojosk Fcitx5 module (osk/fcitx5/) -> /osk/dist/fcitx5/libkhojosk.so
# Prints "OSK_BUILD=ok|failed" and "FCITX_BUILD=ok|failed".
set -uo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq || exit 1
apt-get install -y -qq --no-install-recommends build-essential pkg-config libgtk-4-dev libgtk4-layer-shell-dev \
  libjson-glib-dev librsvg2-dev libasound2-dev libwayland-dev libwayland-bin libfcitx5core-dev libfcitx5utils-dev \
  libfcitx5config-dev fcitx5-modules-dev >/dev/null || { echo "OSK_BUILD=failed"; echo "FCITX_BUILD=failed"; exit 1; }

rm -rf /tmp/osk && mkdir -p /tmp/osk && cp -R /osk/src/. /tmp/osk/
if make -C /tmp/osk -j"$(nproc)" && install -m 0755 /tmp/osk/build/khoj-osk /osk/bin/khoj-osk; then
  echo "khoj-osk: $(du -h /osk/bin/khoj-osk | cut -f1)"
  echo "OSK_BUILD=ok"
else
  echo "OSK_BUILD=failed"
fi

rm -rf /tmp/khojosk && mkdir -p /tmp/khojosk && cp -R /osk/fcitx5/. /tmp/khojosk/
if make -C /tmp/khojosk && install -m 0644 /tmp/khojosk/build/libkhojosk.so /osk/dist/fcitx5/libkhojosk.so; then
  echo "libkhojosk: $(du -h /osk/dist/fcitx5/libkhojosk.so | cut -f1), fcitx5 $(dpkg-query -W -f '${Version}' libfcitx5core-dev)"
  echo "FCITX_BUILD=ok"
else
  echo "FCITX_BUILD=failed"
fi
[ -z "${OWNER:-}" ] || chown -R "$OWNER" /osk/dist /osk/bin
