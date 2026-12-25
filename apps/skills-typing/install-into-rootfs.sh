#!/bin/sh
# Installs the typing and office-skills trainer into the image root. Run by the image build with ROOTDIR set, after
# ci-prebuild.sh.
#   /usr/lib/khoj-os/skills/khoj-skills          local server on 127.0.0.1:8741
#   /usr/lib/khoj-os/skills/khoj-skills-open     opens the app in the Khoj browser (used by the launcher)
#   /usr/share/khoj-os/apps/skills/              pages, lessons, office tasks
#   /usr/lib/systemd/system/khoj-skills.socket   enabled for sockets.target: starts the server on the first request
#   /usr/lib/systemd/system/khoj-skills.service  started by the socket, not at boot
#   /usr/share/khoj-os/apps.d/khoj-skills.json   launcher entry for the shell (app id khoj-skills)
#   /usr/share/applications/khoj-skills.desktop  launcher entry for the desktop session, icon in hicolor
# LibreOffice (Writer, Calc, Impress, Hindi language pack) is in the image's package list, recipes/rootfs.yaml; this hook
# only checks that it is there (KHOJ_SKIP_LIBREOFFICE=1 skips the check).
# If the server was not built, or LibreOffice is missing, the image still builds; KHOJ_STRICT=1 makes both fatal.
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
warn() { echo "apps/skills-typing: $1" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; }

# ---------- the app ----------
if [ -x "$HERE/bin/khoj-skills" ]; then
  SHARE=$ROOTDIR/usr/share/khoj-os/apps/skills
  LIB=$ROOTDIR/usr/lib/khoj-os/skills
  install -d -m 0755 "$LIB" "$ROOTDIR/usr/lib/systemd/system" "$ROOTDIR/usr/share/applications" \
    "$ROOTDIR/usr/share/icons/hicolor/scalable/apps" "$ROOTDIR/usr/share/khoj-os/apps.d"
  install -m 0755 "$HERE/bin/khoj-skills" "$LIB/khoj-skills"
  install -m 0755 "$HERE/launcher/khoj-skills-open" "$LIB/khoj-skills-open"
  install -m 0644 "$HERE/systemd/khoj-skills.service" "$ROOTDIR/usr/lib/systemd/system/khoj-skills.service"
  install -m 0644 "$HERE/systemd/khoj-skills.socket" "$ROOTDIR/usr/lib/systemd/system/khoj-skills.socket"
  install -m 0644 "$HERE/launcher/khoj-skills.desktop" "$ROOTDIR/usr/share/applications/khoj-skills.desktop"
  install -m 0644 "$HERE/launcher/khoj-skills.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-skills.json"
  install -m 0644 "$HERE/launcher/khoj-skills.svg" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-skills.svg"
  rm -rf "$SHARE"
  install -d -m 0755 "$SHARE"
  cp -R "$HERE/www/." "$SHARE/"
  find "$SHARE" -type d -exec chmod 0755 {} + && find "$SHARE" -type f -exec chmod 0644 {} +
  if [ "$ROOTDIR" = / ]; then
    systemctl enable khoj-skills.socket
  elif command -v systemctl >/dev/null 2>&1; then
    systemctl --root="$ROOTDIR" enable khoj-skills.socket
  else
    install -d "$ROOTDIR/etc/systemd/system/sockets.target.wants"
    ln -sf /usr/lib/systemd/system/khoj-skills.socket "$ROOTDIR/etc/systemd/system/sockets.target.wants/khoj-skills.socket"
  fi
  du -sh "$SHARE" "$LIB"
else
  warn "run apps/skills-typing/ci-prebuild.sh first; the typing tutor is not installed"
fi

# ---------- LibreOffice ----------
# LibreOffice comes from the image's package list (recipes/rootfs.yaml, cached rootfs stage; `-t office:no` leaves it out),
# not from this hook: install hooks only copy files (docs/contracts.md). Here it is only checked.
if [ -n "${KHOJ_SKIP_LIBREOFFICE:-}" ]; then
  echo "apps/skills-typing: KHOJ_SKIP_LIBREOFFICE is set; not checking for LibreOffice"
elif [ -x "$ROOTDIR/usr/lib/libreoffice/program/soffice" ]; then
  echo "apps/skills-typing: LibreOffice is in the image"
else
  warn "LibreOffice is not in the image (recipes/rootfs.yaml office packages); office tasks will say so"
fi
