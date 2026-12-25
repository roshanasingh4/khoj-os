#!/bin/sh
# Sourced by khoj-desktop-session (desktop/) before labwc starts, as the student. Quick, and never fatal.
# 1. The Khoj look for GTK 4 apps: ~/.config/gtk-4.0/gtk.css is a link to the generated stylesheet, unless the
#    student's home already has a stylesheet of its own there (it is left alone).
# 2. The usual folders (Documents, Pictures, Music, Videos, Downloads, Desktop), so Files, Camera and Screenshot have
#    somewhere to save; Camera keeps photos in ~/Pictures/Camera.
khoj_core_apps() {
  css=/usr/share/khoj-os/core-apps/gtk-4.0/gtk.css
  conf=${XDG_CONFIG_HOME:-$HOME/.config}
  mkdir -p "$conf/gtk-4.0" 2>/dev/null || return 0
  if [ -f "$css" ] && { [ -L "$conf/gtk-4.0/gtk.css" ] || [ ! -e "$conf/gtk-4.0/gtk.css" ]; }; then
    ln -sfn "$css" "$conf/gtk-4.0/gtk.css"
  fi
  if command -v xdg-user-dirs-update >/dev/null 2>&1; then
    LC_ALL=C xdg-user-dirs-update 2>/dev/null || true
  fi
  for d in Documents Pictures Pictures/Screenshots Pictures/Camera Music Videos Downloads; do
    mkdir -p "$HOME/$d" 2>/dev/null || true
  done
}
khoj_core_apps
unset -f khoj_core_apps
