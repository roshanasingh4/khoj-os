#!/bin/sh
# Installs the everyday apps and Khoj Settings into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh
# (docs/contracts.md, "Core apps and Settings").
#   packages   Files, Calculator, Notes, Documents, Photos, Camera, Music, Videos, the screenshot tools and what they
#              need (packages.txt), with apt, offline, from the local repository in dist/debs (as desktop/ does).
#   names      the apps' .desktop files are replaced by plain-named ones in 8 languages (dpkg-divert keeps Debian's
#              aside, so package updates do not bring the GNOME names back)
#   look       /usr/share/khoj-os/core-apps/gtk-4.0/gtk.css (linked into each home by the session hook), the GSettings
#              defaults (fonts, Khoj icons, no command line, no autorun, ...), /usr/share/gtk-4.0/settings.ini and the
#              Khoj icon theme in /usr/share/icons/Khoj
#   shell      /usr/share/khoj-os/desktop.d: the apps for Start and the taskbar, and their tiles; the session hook in
#              /usr/lib/khoj-os/desktop/session.d
#   Settings   /usr/bin/khoj-settings with /usr/share/khoj-os/core-apps/settings (i18n, stylesheet)
#   tools      /usr/bin/khoj-screenshot, /usr/lib/khoj-os/core-apps/khoj-videos (Videos with VA-API decoding), khoj-camera (No camera found)
#   system     the package list and sizes in /usr/share/doc/khoj-os-core-apps
# With no prebuild output nothing is installed (exit 0), unless KHOJ_STRICT=1. ROOTDIR=/ installs into the running
# system (the CI container).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
DIST=$HERE/dist
R=${ROOTDIR%/}
SHARE=$R/usr/share/khoj-os/core-apps
EXTRA=$R/usr/share/khoj-os/desktop.d
export DEBIAN_FRONTEND=noninteractive

if [ ! -s "$DIST/debs/Packages" ] || [ ! -x "$HERE/bin/khoj-settings" ] || [ ! -f "$DIST/theme/gtk.css" ] ||
   [ ! -d "$DIST/applications" ]; then
  echo "core-apps: no prebuild output in core-apps/dist and core-apps/bin (run core-apps/ci-prebuild.sh); not installed" >&2
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
fi

# ---------------------------------------------------------------- run commands in the image
MOUNTED=""
cleanup() {
  for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
  if [ -n "$R" ] && [ -f "$R/usr/sbin/policy-rc.d" ] && grep -q khoj-core-apps "$R/usr/sbin/policy-rc.d"; then
    rm -f "$R/usr/sbin/policy-rc.d"
  fi
  rm -rf "$R/tmp/khoj-core-apps-repo"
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
    printf '#!/bin/sh\n# khoj-core-apps: temporary, removed after the install\nexit 101\n' > "$R/usr/sbin/policy-rc.d"
    chmod 0755 "$R/usr/sbin/policy-rc.d"
  fi
fi

# ---------------------------------------------------------------- packages
echo "== core-apps: Debian packages from the local repository"
REPO=/tmp/khoj-core-apps-repo
rm -rf "$R$REPO" && mkdir -p "$R$REPO/debs" "$R$REPO/lists/partial" "$R$REPO/archives/partial"
cp "$DIST"/debs/*.deb "$DIST/debs/Packages" "$DIST/debs/Release" "$R$REPO/debs/"
printf 'deb [trusted=yes] file:%s/debs ./\n' "$REPO" > "$R$REPO/sources.list"
APT_OPTS="-o Dir::Etc::SourceList=$REPO/sources.list -o Dir::Etc::SourceParts=/nonexistent
 -o Dir::State::Lists=$REPO/lists -o Dir::Cache::Archives=$REPO/archives -o Dir::Cache::pkgcache=
 -o Dir::Cache::srcpkgcache= -o APT::Get::List-Cleanup=0 -o Acquire::Languages=none"
pkgs=$(sed -e 's/#.*//' -e 's/[[:space:]]*$//' -e '/^$/d' "$HERE/packages.txt" | tr '\n' ' ')
# shellcheck disable=SC2086 # word splitting of the option and package lists is intended
inroot apt-get -q $APT_OPTS update
# A repository that cannot satisfy the packages (an old prebuild) leaves the image without the core apps rather than
# stopping the image build; KHOJ_STRICT=1 (core-apps CI) makes it an error.
# shellcheck disable=SC2086
if ! inroot apt-get -q -y $APT_OPTS --simulate install --no-install-recommends $pkgs > /dev/null; then
  echo "core-apps: the local repository cannot install the packages (rebuild core-apps/ci-prebuild.sh); not installed" >&2
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
fi
# shellcheck disable=SC2086
inroot apt-get -q -y $APT_OPTS install --no-install-recommends $pkgs
# Kept out of the image (packages.txt, the khoj-* stand-ins): GNOME's portal backends and Files' network shares.
for p in xdg-desktop-portal-gnome xdg-desktop-portal-gtk gvfs-backends; do
  # shellcheck disable=SC2016 # ${Status} is dpkg-query's field, not the shell's
  st=$(inroot dpkg-query -W -f='${Status}' "$p" 2>/dev/null || true)
  if [ "${st##* }" = installed ]; then
    echo "core-apps: $p is installed, and Khoj OS keeps it out" >&2
    exit 1
  fi
done
rm -rf "$R$REPO"
if [ -n "$R" ]; then
  rm -rf "$R"/var/cache/apt/*.bin "$R"/var/lib/apt/lists/*
fi

# ---------------------------------------------------------------- plain names
echo "== core-apps: plain-named .desktop files"
APPS=$R/usr/share/applications
install -d -m 0755 "$APPS"
for f in "$DIST"/applications/*.desktop; do
  n=$(basename "$f")
  if [ -f "$APPS/$n" ] && ! inroot dpkg-divert --list "/usr/share/applications/$n" | grep -q khoj; then
    inroot dpkg-divert --package khoj-core-apps --rename --divert "/usr/share/applications/$n.debian" \
      --add "/usr/share/applications/$n" >/dev/null
  fi
  install -m 0644 "$f" "$APPS/$n"
done

# ---------------------------------------------------------------- look
echo "== core-apps: the Khoj look for GTK apps"
install -d -m 0755 "$SHARE/gtk-4.0" "$R/usr/share/gtk-4.0" "$R/usr/share/glib-2.0/schemas" "$R/usr/share/icons"
install -m 0644 "$DIST/theme/gtk.css" "$DIST/theme/khoj-light.css" "$DIST/theme/khoj-dark.css" \
  "$DIST/theme/tokens.json" "$SHARE/gtk-4.0/"
install -m 0644 "$HERE/theme/settings.ini" "$R/usr/share/gtk-4.0/settings.ini"
install -m 0644 "$HERE/theme/90_khoj-core-apps.gschema.override" "$R/usr/share/glib-2.0/schemas/"
inroot glib-compile-schemas /usr/share/glib-2.0/schemas
rm -rf "$R/usr/share/icons/Khoj"
cp -R "$DIST/icons/Khoj" "$R/usr/share/icons/Khoj"
chmod -R u+rwX,go+rX,go-w "$R/usr/share/icons/Khoj"
if inroot sh -c 'command -v gtk4-update-icon-cache' >/dev/null 2>&1; then
  inroot gtk4-update-icon-cache -q -t -f /usr/share/icons/Khoj
elif inroot sh -c 'command -v gtk-update-icon-cache' >/dev/null 2>&1; then
  inroot gtk-update-icon-cache -q -t -f /usr/share/icons/Khoj
fi

# ---------------------------------------------------------------- shell
echo "== core-apps: Start and taskbar entries"
rm -rf "$EXTRA/apps/50-core-apps.json" "$EXTRA/icons"
install -d -m 0755 "$EXTRA/apps" "$EXTRA/icons" "$R/usr/lib/khoj-os/desktop/session.d"
install -m 0644 "$DIST/desktop.d/apps/50-core-apps.json" "$EXTRA/apps/50-core-apps.json"
install -m 0644 "$DIST"/desktop.d/icons/*.svg "$EXTRA/icons/"
install -m 0644 "$HERE/session/50-core-apps.sh" "$R/usr/lib/khoj-os/desktop/session.d/50-core-apps.sh"

# ---------------------------------------------------------------- Settings and tools
echo "== core-apps: Khoj Settings and tools"
install -d -m 0755 "$R/usr/bin" "$R/usr/lib/khoj-os/core-apps" "$SHARE/settings/i18n"
install -m 0755 "$HERE/bin/khoj-settings" "$R/usr/bin/khoj-settings"
install -m 0644 "$HERE/settings/settings.css" "$SHARE/settings/settings.css"
install -m 0644 "$HERE"/settings/i18n/*.json "$SHARE/settings/i18n/"
install -m 0755 "$HERE/screenshot/khoj-screenshot" "$R/usr/bin/khoj-screenshot"
install -m 0755 "$HERE/apps/khoj-videos" "$R/usr/lib/khoj-os/core-apps/khoj-videos"
install -m 0755 "$HERE/apps/khoj-camera" "$R/usr/lib/khoj-os/core-apps/khoj-camera"
install -m 0644 "$HERE/LICENSES.md" "$SHARE/LICENSES.md"

# ---------------------------------------------------------------- system
# No polkit rule: "Check for updates" asks policyd (POST /v1/update/check), which keeps the pause and the rate limit.
rm -f "$R/usr/share/polkit-1/rules.d/50-khoj-core-apps.rules"
install -d -m 0755 "$R/usr/share/doc/khoj-os-core-apps"
install -m 0644 "$DIST/debs/manifest.tsv" "$R/usr/share/doc/khoj-os-core-apps/packages.tsv"
[ ! -f "$DIST/sizes.tsv" ] || install -m 0644 "$DIST/sizes.tsv" "$R/usr/share/doc/khoj-os-core-apps/sizes.tsv"
inroot /usr/bin/khoj-settings --version
echo "core-apps: done"
