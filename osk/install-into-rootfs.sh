#!/bin/sh
# Installs the on-screen keyboard into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh.
#   /usr/bin/khoj-osk
#   /usr/lib/khoj-os/osk/khoj-osk-autostart     started by the desktop session (desktop/session/khoj-desktop-autostart)
#   /usr/share/khoj-os/osk                      layouts, stylesheets, icons, strings
#   /usr/share/khoj-os/desktop.d/icons/osk.svg  the taskbar button's icon (docs/contracts.md, "Extra apps")
#   /usr/lib/<arch>/fcitx5/libkhojosk.so and /usr/share/fcitx5/addon/khojosk.conf   the Fcitx5 module
# Its libraries come with desktop/ (GTK 4, gtk4-layer-shell, json-glib, librsvg, ALSA) and lang/ (Fcitx5), which
# install before it. With no prebuild output it is left out (exit 0), unless KHOJ_STRICT=1. ROOTDIR=/ installs into
# the running system (CI containers).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
DIST=$HERE/dist
R=${ROOTDIR%/}

if [ ! -x "$HERE/bin/khoj-osk" ] || [ ! -f "$DIST/share/layouts/index.json" ]; then
  echo "osk: no prebuild output in osk/bin and osk/dist (run osk/ci-prebuild.sh); not installed" >&2
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
fi

install -D -m 0755 "$HERE/bin/khoj-osk" "$R/usr/bin/khoj-osk"
install -D -m 0755 "$HERE/session/khoj-osk-autostart" "$R/usr/lib/khoj-os/osk/khoj-osk-autostart"
rm -rf "$R/usr/share/khoj-os/osk"
mkdir -p "$R/usr/share/khoj-os/osk"
cp -R "$DIST/share/." "$R/usr/share/khoj-os/osk/"
find "$R/usr/share/khoj-os/osk" -type d -exec chmod 0755 {} + -o -type f -exec chmod 0644 {} +
# The taskbar button's and the quick-settings tile's icon, where the shell looks for icons of other components.
install -D -m 0644 "$DIST/share/icons/osk.svg" "$R/usr/share/khoj-os/desktop.d/icons/osk.svg"

if [ -f "$DIST/fcitx5/libkhojosk.so" ]; then
  # Fcitx5's addon directory: /usr/lib/<multiarch>/fcitx5, where trixie's fcitx5 keeps its own modules.
  dir=""
  for d in "$R"/usr/lib/*-linux-gnu*/fcitx5; do [ -d "$d" ] && dir=$d && break; done
  if [ -z "$dir" ]; then
    arch=$(gcc -dumpmachine 2>/dev/null || echo x86_64-linux-gnu)
    dir=$R/usr/lib/$arch/fcitx5
    echo "osk: Fcitx5 is not installed yet; the module goes to ${dir#"$R"}" >&2
  fi
  install -D -m 0644 "$DIST/fcitx5/libkhojosk.so" "$dir/libkhojosk.so"
  install -D -m 0644 "$DIST/fcitx5/khojosk.conf" "$R/usr/share/fcitx5/addon/khojosk.conf"
else
  echo "osk: no Fcitx5 module in the prebuild; the keyboard types through the virtual keyboard only" >&2
  [ "${KHOJ_STRICT:-0}" != 1 ] || exit 1
fi
echo "osk: installed khoj-osk, $(find "$R/usr/share/khoj-os/osk/layouts" -name '*.json' | wc -l) layout files"
