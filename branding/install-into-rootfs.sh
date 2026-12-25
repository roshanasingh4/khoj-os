#!/bin/bash
# Khoj OS branding into the image root (see docs/contracts.md, "Branding and boot"). The image build runs this with
# ROOTDIR set, before the initramfs is built, so dracut picks up the splash. Copies files into $ROOTDIR/usr only:
# everything here is pre-built and committed (branding/tools/build-all.sh makes it in CI).
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be the image root}"
B=$(cd "$(dirname "$0")" && pwd)
U="$ROOTDIR/usr"
if [ ! -f "$B/plymouth/khoj/khoj.script" ]; then echo "branding: generated files not committed yet, skipping"; exit 0; fi
put() { install -D -m 0644 "$1" "$2"; }
putdir() { mkdir -p "$2" && cp -R "$1"/. "$2"/ && find "$2" -type f -exec chmod 0644 {} + && find "$2" -type d -exec chmod 0755 {} +; }

# Boot splash: dark by default, light with plymouth.splash=khoj-light. Both go into the initramfs.
putdir "$B/plymouth/khoj" "$U/share/plymouth/themes/khoj"
putdir "$B/plymouth/khoj-light" "$U/share/plymouth/themes/khoj-light"
put "$B/plymouth/plymouthd.defaults" "$U/share/plymouth/plymouthd.defaults"
put "$B/plymouth/dracut-khoj-plymouth.conf" "$U/lib/dracut/dracut.conf.d/50-khoj-plymouth.conf"
install -D -m 0755 "$B/plymouth/khoj-wait-display" "$U/lib/khoj-os/khoj-wait-display"
put "$B/plymouth/plymouth-start-khoj.conf" "$U/lib/systemd/system/plymouth-start.service.d/50-khoj-wait-display.conf"

# GRUB theme. GRUB reads it from /boot, so the bootloader step copies it there (grub-theme.cfg says how).
putdir "$B/grub/khoj" "$U/share/grub/themes/khoj"
put "$B/grub/grub-theme.cfg" "$U/share/khoj-os/branding/grub-theme.cfg"
put "$B/boot/cmdline.txt" "$U/share/khoj-os/branding/cmdline.txt"

# Logo files for other components (setup, web, the desktop), and the app icon.
putdir "$B/logo" "$U/share/khoj-os/branding/logo"
for f in favicon.svg favicon.ico apple-touch-icon.png; do put "$B/icons/$f" "$U/share/khoj-os/branding/$f"; done
putdir "$B/icons/hicolor" "$U/share/icons/hicolor"
put "$B/icons/hicolor/scalable/apps/khoj-os.svg" "$U/share/pixmaps/khoj-os.svg"

# Sound theme "khoj", with the freedesktop names; a few more names point at the same files.
putdir "$B/sounds/khoj" "$U/share/sounds/khoj"
S="$U/share/sounds/khoj/stereo"
ln -sf message-new-instant.oga "$S/message.oga"
ln -sf message-new-instant.oga "$S/dialog-information.oga"
ln -sf dialog-error.oga "$S/dialog-warning.oga"
ln -sf screen-capture.oga "$S/camera-shutter.oga"

# Wallpapers (the Abhrak design's Sahyadri pair, light and dark, and the lock screen's rings).
mkdir -p "$U/share/backgrounds/khoj-os"
for f in "$B"/wallpapers/*.svg "$B"/wallpapers/*.jpg; do put "$f" "$U/share/backgrounds/khoj-os/$(basename "$f")"; done
put "$B/wallpapers/khoj-os.xml" "$U/share/gnome-background-properties/khoj-os.xml"

# Pointer theme for every user session (systemd's user environment generator reads environment.d).
put "$B/cursors.conf" "$U/lib/environment.d/60-khoj-cursor.conf"
echo "branding: splash, GRUB theme, logo, icons, sounds, wallpapers and cursor settings installed"
