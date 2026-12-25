#!/bin/sh
# Installs the typing and office-skills trainer into the image root. Run by the image build with ROOTDIR set, after
# ci-prebuild.sh.
#   /usr/lib/khoj-os/skills/khoj-skills          local server on 127.0.0.1:8741
#   /usr/lib/khoj-os/skills/khoj-skills-open     opens the app in the Khoj browser (used by the launcher)
#   /usr/share/khoj-os/apps/skills/              pages, lessons, office tasks
#   /usr/lib/systemd/system/khoj-skills.service  enabled for multi-user.target
#   /usr/share/khoj-os/apps.d/khoj-skills.json   launcher entry for the shell (app id khoj-skills)
#   /usr/share/applications/khoj-skills.desktop  launcher entry for the desktop session, icon in hicolor
# and LibreOffice Writer, Calc and Impress with the Hindi language pack, from Debian, in a chroot (see
# docs/contracts.md: this is the one hook that installs packages). Skip LibreOffice with KHOJ_SKIP_LIBREOFFICE=1.
# If the server was not built, or LibreOffice cannot be installed, the image still builds; KHOJ_STRICT=1 makes both fatal.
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
  install -m 0644 "$HERE/launcher/khoj-skills.desktop" "$ROOTDIR/usr/share/applications/khoj-skills.desktop"
  install -m 0644 "$HERE/launcher/khoj-skills.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-skills.json"
  install -m 0644 "$HERE/launcher/khoj-skills.svg" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-skills.svg"
  rm -rf "$SHARE"
  install -d -m 0755 "$SHARE"
  cp -R "$HERE/www/." "$SHARE/"
  find "$SHARE" -type d -exec chmod 0755 {} + && find "$SHARE" -type f -exec chmod 0644 {} +
  if [ "$ROOTDIR" = / ]; then
    systemctl enable khoj-skills.service
  elif command -v systemctl >/dev/null 2>&1; then
    systemctl --root="$ROOTDIR" enable khoj-skills.service
  else
    install -d "$ROOTDIR/etc/systemd/system/multi-user.target.wants"
    ln -sf /usr/lib/systemd/system/khoj-skills.service "$ROOTDIR/etc/systemd/system/multi-user.target.wants/khoj-skills.service"
  fi
  du -sh "$SHARE" "$LIB"
else
  warn "run apps/skills-typing/ci-prebuild.sh first; the typing tutor is not installed"
fi

# ---------- LibreOffice ----------
PKGS="libreoffice-writer libreoffice-calc libreoffice-impress libreoffice-l10n-hi libreoffice-gtk3 fonts-crosextra-carlito fonts-crosextra-caladea"
if [ -n "${KHOJ_SKIP_LIBREOFFICE:-}" ]; then
  echo "apps/skills-typing: KHOJ_SKIP_LIBREOFFICE is set; LibreOffice is not installed"
  exit 0
fi
if [ -x "$ROOTDIR/usr/lib/libreoffice/program/soffice" ]; then
  echo "apps/skills-typing: LibreOffice is already in the image"
  exit 0
fi

if [ "$ROOTDIR" = / ]; then
  export DEBIAN_FRONTEND=noninteractive
  # shellcheck disable=SC2086 # the package list is meant to split
  if apt-get update -qq && apt-get install -y -qq --no-install-recommends $PKGS; then
    echo "apps/skills-typing: LibreOffice installed"
  else
    warn "LibreOffice could not be installed"
  fi
  exit 0
fi

# Into the image tree: apt in a chroot, with /proc, /sys and /dev, a working resolv.conf and no service starts.
# Everything temporary is put back on exit.
mounted=""
resolv_saved=""
cleanup() {
  rm -f "$ROOTDIR/usr/sbin/policy-rc.d"
  rm -f "$ROOTDIR/etc/resolv.conf"
  if [ -n "$resolv_saved" ]; then mv "$resolv_saved" "$ROOTDIR/etc/resolv.conf"; fi
  for m in $mounted; do umount -l "$ROOTDIR/$m" 2>/dev/null || true; done
}
trap cleanup EXIT
for m in proc sys dev; do
  if ! mountpoint -q "$ROOTDIR/$m" 2>/dev/null; then
    mkdir -p "$ROOTDIR/$m"
    case $m in
      proc) mount -t proc proc "$ROOTDIR/proc" ;;
      sys) mount -t sysfs sys "$ROOTDIR/sys" ;;
      dev) mount --bind /dev "$ROOTDIR/dev" ;;
    esac && mounted="$m $mounted"
  fi
done
if [ -e "$ROOTDIR/etc/resolv.conf" ] || [ -L "$ROOTDIR/etc/resolv.conf" ]; then
  resolv_saved="$ROOTDIR/etc/resolv.conf.khoj-skills"
  mv "$ROOTDIR/etc/resolv.conf" "$resolv_saved"
fi
cat /etc/resolv.conf > "$ROOTDIR/etc/resolv.conf"
printf '#!/bin/sh\nexit 101\n' > "$ROOTDIR/usr/sbin/policy-rc.d" && chmod 0755 "$ROOTDIR/usr/sbin/policy-rc.d"

# shellcheck disable=SC2086 # the package list is meant to split
if chroot "$ROOTDIR" /usr/bin/env DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8 sh -c \
    "apt-get update -qq && apt-get install -y -qq --no-install-recommends $PKGS"; then
  chroot "$ROOTDIR" /usr/bin/env LC_ALL=C.UTF-8 sh -c 'apt-get clean; rm -rf /var/lib/apt/lists/*' || true
  # ${Version} is a dpkg-query field, not a shell variable.
  # shellcheck disable=SC2016
  echo "apps/skills-typing: LibreOffice installed: $(chroot "$ROOTDIR" dpkg-query -W -f='${Version}' libreoffice-writer 2>/dev/null)"
  du -sh "$ROOTDIR/usr/lib/libreoffice" 2>/dev/null || true
else
  chroot "$ROOTDIR" sh -c 'apt-get clean; rm -rf /var/lib/apt/lists/*' 2>/dev/null || true
  warn "LibreOffice could not be installed; office tasks will say so"
fi
