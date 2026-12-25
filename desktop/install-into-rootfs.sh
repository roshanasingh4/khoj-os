#!/bin/sh
# Installs the desktop session into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh (docs/contracts.md).
#   packages   labwc, GTK 4, gtk4-layer-shell and the rest of packages.txt, with apt, offline, from the local
#              repository in dist/debs (as lang/ does). Their own files land where Debian puts them.
#   shell      /usr/bin/khoj-shell, /usr/lib/khoj-os/desktop/{khoj-desktop-session,khoj-desktop-autostart}
#   theme      /usr/share/khoj-os/desktop (stylesheets, tokens, icons, wallpapers, apps.json, the labwc config)
#              and /usr/share/themes/Khoj-{Light,Dark}/labwc (window decorations)
#   session    khoj-desktop.service. Not enabled, and a khoj-kiosk.service drop-in makes the two exclusive on tty1,
#              unless the prebuild ran with KHOJ_DESKTOP_DEFAULT=1 (dist/default-session): then graphical.target
#              wants the desktop and the kiosk only starts with khoj.session=kiosk on the kernel command line.
# With no prebuild output the desktop is left out (exit 0, the image keeps the kiosk), unless KHOJ_STRICT=1.
# ROOTDIR=/ installs into the running system (the CI container).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
DIST=$HERE/dist
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/desktop
SHARE=$R/usr/share/khoj-os/desktop
UNITS=$R/usr/lib/systemd/system
export DEBIAN_FRONTEND=noninteractive

if [ ! -s "$DIST/debs/Packages" ] || [ ! -x "$HERE/bin/khoj-shell" ] || [ ! -f "$DIST/share/shell-light.css" ]; then
  echo "desktop: no prebuild output in desktop/dist and desktop/bin (run desktop/ci-prebuild.sh); not installed" >&2
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
fi

# ---------------------------------------------------------------- run commands in the image
MOUNTED=""
cleanup() {
  for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
  if [ -n "$R" ] && [ -f "$R/usr/sbin/policy-rc.d" ] && grep -q khoj-desktop "$R/usr/sbin/policy-rc.d"; then
    rm -f "$R/usr/sbin/policy-rc.d"
  fi
  rm -rf "$R/tmp/khoj-desktop-repo"
}
trap cleanup EXIT INT TERM
if [ -z "$R" ]; then
  inroot() { "$@"; }
else
  for d in proc sys dev dev/pts; do
    if [ -d "/$d" ] && [ -d "$R/$d" ] && ! mountpoint -q "$R/$d"; then
      mount --bind "/$d" "$R/$d" && MOUNTED="$R/$d $MOUNTED"
    fi
  done
  inroot() { chroot "$R" "$@"; }
  if [ ! -e "$R/usr/sbin/policy-rc.d" ]; then
    printf '#!/bin/sh\n# khoj-desktop: temporary, removed after the install\nexit 101\n' > "$R/usr/sbin/policy-rc.d"
    chmod 0755 "$R/usr/sbin/policy-rc.d"
  fi
fi

# ---------------------------------------------------------------- packages
echo "== desktop: Debian packages from the local repository"
REPO=/tmp/khoj-desktop-repo
rm -rf "$R$REPO" && mkdir -p "$R$REPO/debs" "$R$REPO/lists/partial" "$R$REPO/archives/partial"
cp "$DIST"/debs/*.deb "$DIST/debs/Packages" "$DIST/debs/Release" "$R$REPO/debs/"
printf 'deb [trusted=yes] file:%s/debs ./\n' "$REPO" > "$R$REPO/sources.list"
APT_OPTS="-o Dir::Etc::SourceList=$REPO/sources.list -o Dir::Etc::SourceParts=/nonexistent
 -o Dir::State::Lists=$REPO/lists -o Dir::Cache::Archives=$REPO/archives -o Dir::Cache::pkgcache=
 -o Dir::Cache::srcpkgcache= -o APT::Get::List-Cleanup=0 -o Acquire::Languages=none"
pkgs=$(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' "$HERE/packages.txt" | tr '\n' ' ')
# a11y/ installs labwc rebuilt with the screen reader's KeyboardMonitor (version "+khoj1", above trixie's). Keep it:
# leave labwc out here when that build is already in, and check afterwards that it is still the one installed.
# shellcheck disable=SC2016 # dpkg-query's own format, not a shell expansion
labwc_was=$(inroot dpkg-query -W -f '${Version}' labwc 2>/dev/null || true)
# shellcheck disable=SC2086 # $pkgs is split into one package per line on purpose
case $labwc_was in
  *+khoj*) pkgs=$(printf '%s\n' $pkgs | grep -vx labwc | tr '\n' ' '); echo "desktop: keeping labwc $labwc_was" ;;
esac
# shellcheck disable=SC2086 # word splitting of the option and package lists is intended
inroot apt-get -q $APT_OPTS update
# shellcheck disable=SC2086
inroot apt-get -q -y $APT_OPTS install --no-install-recommends $pkgs
rm -rf "$R$REPO"
# shellcheck disable=SC2016
labwc_now=$(inroot dpkg-query -W -f '${Version}' labwc 2>/dev/null || true)
case $labwc_was in
  *+khoj*) [ "$labwc_now" = "$labwc_was" ] || { echo "desktop: labwc $labwc_was was replaced by $labwc_now" >&2; exit 1; } ;;
esac
if [ -n "$R" ]; then
  rm -rf "$R"/var/cache/apt/*.bin "$R"/var/lib/apt/lists/*
fi

# ---------------------------------------------------------------- shell, theme, session
echo "== desktop: khoj-shell and the Khoj theme"
install -d -m 0755 "$R/usr/bin" "$LIB" "$SHARE" "$R/usr/share/themes" "$UNITS"
install -m 0755 "$HERE/bin/khoj-shell" "$R/usr/bin/khoj-shell"
install -m 0755 "$HERE/session/khoj-desktop-session" "$HERE/session/khoj-desktop-autostart" "$LIB/"
rm -rf "$SHARE" && mkdir -p "$SHARE"
cp -R "$DIST/share/." "$SHARE/"
for t in Khoj-Light Khoj-Dark; do
  rm -rf "$R/usr/share/themes/$t"
  cp -R "$DIST/themes/$t" "$R/usr/share/themes/$t"
done
# The shell's strings, one catalog per language (docs/i18n.md).
install -d -m 0755 "$R/usr/share/khoj-os/i18n/shell"
install -m 0644 "$DIST"/i18n/shell/*.json "$R/usr/share/khoj-os/i18n/shell/"
# Title-bar icons: desktop entries per app window (StartupWMClass = the window's app id) and the tiles as icons.
install -d -m 0755 "$R/usr/share/applications" "$R/usr/share/icons/hicolor/scalable/apps"
rm -f "$R"/usr/share/applications/khoj-desktop-*.desktop
for f in "$DIST"/applications/*.desktop; do
  install -m 0644 "$f" "$R/usr/share/applications/khoj-desktop-$(basename "$f" | sed 's/^khoj-//')"
done
# khoj://app/<id> links from app windows (the browser hands them to xdg-open): khoj-shell --open-url
install -m 0644 "$HERE/session/khoj-desktop-links.desktop" "$R/usr/share/applications/khoj-desktop-links.desktop"
# xdg-desktop-portal: screen sharing from xdg-desktop-portal-wlr, Settings from khoj-shell (session/portal/)
install -d "$R/usr/share/xdg-desktop-portal/portals" "$R/usr/share/khoj-os/desktop/xdg/xdg-desktop-portal-wlr"
install -m 0644 "$HERE/session/portal/khoj-portals.conf" "$R/usr/share/xdg-desktop-portal/khoj-portals.conf"
install -m 0644 "$HERE/session/portal/khoj.portal" "$R/usr/share/xdg-desktop-portal/portals/khoj.portal"
install -m 0644 "$HERE/session/portal/xdg-desktop-portal-wlr/config" "$R/usr/share/khoj-os/desktop/xdg/xdg-desktop-portal-wlr/config"
if [ -x "$R/usr/bin/update-desktop-database" ]; then inroot update-desktop-database -q /usr/share/applications || true; fi
install -m 0644 "$DIST"/icons/hicolor/scalable/apps/*.svg "$R/usr/share/icons/hicolor/scalable/apps/"
if [ -x "$R/usr/bin/gtk-update-icon-cache" ] && [ -f "$R/usr/share/icons/hicolor/index.theme" ]; then
  inroot gtk-update-icon-cache -q -f /usr/share/icons/hicolor || true
fi
chmod -R u+rwX,go+rX,go-w "$SHARE" "$R/usr/share/themes/Khoj-Light" "$R/usr/share/themes/Khoj-Dark"
install -m 0644 "$HERE/session/khoj-desktop.service" "$UNITS/khoj-desktop.service"
install -d -m 0755 "$UNITS/khoj-kiosk.service.d"
rm -f "$UNITS/khoj-kiosk.service.d/60-khoj-desktop.conf" "$UNITS/graphical.target.wants/khoj-desktop.service"
if [ -f "$DIST/default-session" ]; then
  echo "desktop: the default session (KHOJ_DESKTOP_DEFAULT=1); boot with khoj.session=kiosk for the kiosk"
  install -m 0644 "$HERE/session/kiosk-default-desktop.conf" "$UNITS/khoj-kiosk.service.d/60-khoj-desktop.conf"
  install -d -m 0755 "$UNITS/graphical.target.wants"
  ln -sf ../khoj-desktop.service "$UNITS/graphical.target.wants/khoj-desktop.service"
else
  echo "desktop: installed, not enabled (the kiosk stays the session)"
  install -m 0644 "$HERE/session/kiosk-manual.conf" "$UNITS/khoj-kiosk.service.d/60-khoj-desktop.conf"
fi
# Hindi typing (lang/), when the image has it, runs with the desktop as with the kiosk.
# First-boot setup on labwc, for the screen reader (khoj-desktop-setup.service); the kiosk and the desktop wait for it.
install -m 0755 "$HERE/session/khoj-setup-pending" "$LIB/khoj-setup-pending"
install -m 0644 "$HERE/session/khoj-desktop-setup.service" "$UNITS/khoj-desktop-setup.service"
install -m 0644 "$HERE/session/khoj-session-choice.service" "$UNITS/khoj-session-choice.service"
ln -sf ../khoj-session-choice.service "$UNITS/graphical.target.wants/khoj-session-choice.service"
install -d -m 0755 "$UNITS/khoj-desktop.service.d" "$UNITS/graphical.target.wants"
install -m 0644 "$HERE/session/setup-condition.conf" "$UNITS/khoj-kiosk.service.d/61-khoj-setup.conf"
install -m 0644 "$HERE/session/setup-condition.conf" "$UNITS/khoj-desktop.service.d/61-khoj-setup.conf"
ln -sf ../khoj-desktop-setup.service "$UNITS/graphical.target.wants/khoj-desktop-setup.service"
if [ -f "$UNITS/khoj-ime.service" ]; then
  install -d -m 0755 "$UNITS/khoj-desktop.service.wants"
  ln -sf ../khoj-ime.service "$UNITS/khoj-desktop.service.wants/khoj-ime.service"
fi
install -d -m 0755 "$R/usr/share/doc/khoj-os-desktop"
install -m 0644 "$DIST/debs/manifest.tsv" "$R/usr/share/doc/khoj-os-desktop/packages.tsv"
inroot /usr/bin/khoj-shell --version
echo "desktop: done ($(du -sh "$SHARE" | cut -f1) of theme and assets)"
