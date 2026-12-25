#!/bin/sh
# Rebuild Debian trixie's labwc with the KeyboardMonitor patch: labwc_<version>+khoj1_amd64.deb in <output dir>.
# CI only: runs as root in a debian:trixie container (a11y/ci-prebuild.sh, .github/workflows/a11y.yml).
#   build-deb.sh <output dir>
# KHOJ_STRICT=1 fails if trixie's labwc is no longer the version in pin.env (a11y.yml sets it, so a Debian update
# gets looked at); otherwise it warns and builds the newer one with the same patch.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1"
out=$(cd "$1" && pwd)
# shellcheck source=SCRIPTDIR/pin.env
. "$here/pin.env"
export DEBIAN_FRONTEND=noninteractive

sed -i 's/^Types: deb$/Types: deb deb-src/' /etc/apt/sources.list.d/debian.sources
apt-get update -qq
apt-get install -y -qq --no-install-recommends build-essential dpkg-dev fakeroot quilt ca-certificates >/dev/null

# The newest labwc source in trixie (and trixie-updates/security, if a stable update comes).
version=
for v in $(apt-cache showsrc labwc | sed -n 's/^Version: //p'); do
  if [ -z "$version" ] || dpkg --compare-versions "$v" gt "$version"; then version=$v; fi
done
[ -n "$version" ] || { echo "no labwc source package in trixie" >&2; exit 1; }
if [ "$version" != "$LABWC_DEBIAN_VERSION" ]; then
  echo "::warning::trixie's labwc is now $version; the patch was made for $LABWC_DEBIAN_VERSION (a11y/labwc/pin.env)"
  [ "${KHOJ_STRICT:-0}" = 1 ] && exit 1
fi
upstream=${version%-*}
flavour=0.8.3
case $upstream in 0.8.*) ;; *) echo "::warning::no hooks for labwc $upstream yet; trying the 0.8.3 ones" ;; esac

work=$(mktemp -d)
cd "$work"
apt-get source -qq "labwc=$version" >/dev/null
apt-get build-dep -y -qq "labwc=$version" >/dev/null
apt-get install -y -qq --no-install-recommends libsystemd-dev >/dev/null
cd "labwc-$upstream"

# The patch goes in through quilt, as one more Debian patch, so the source package stays consistent.
export QUILT_PATCHES=debian/patches QUILT_PATCH_OPTS="--fuzz=0"
"$here/make-patch.sh" "$flavour" > "$work/khoj-a11y-keyboard-monitor.patch"
mkdir -p debian/patches
quilt import -P khoj-a11y-keyboard-monitor.patch "$work/khoj-a11y-keyboard-monitor.patch"
quilt push -a
grep -q '^Build-Depends:.*libsystemd-dev' debian/control ||
  sed -i '0,/^Build-Depends:/s//Build-Depends: libsystemd-dev,/' debian/control

newversion=$version$KHOJ_SUFFIX
{
  printf 'labwc (%s) trixie; urgency=medium\n\n' "$newversion"
  printf '  * Offer org.freedesktop.a11y.KeyboardMonitor on the session bus, so the\n'
  printf '    Orca screen reader can use its keyboard commands (Khoj OS, a11y/labwc).\n\n'
  printf ' -- Khoj OS builds <noreply@github.com>  %s\n\n' "$(date -R)"
  cat debian/changelog
} > debian/changelog.new
mv debian/changelog.new debian/changelog

dpkg-buildpackage -b -uc -us -j"$(nproc)"
# The meson option is "auto": make sure it really was on.
grep -rqs --include=config.h "HAVE_A11Y_KEYBOARD_MONITOR 1" .

deb=
for f in "$work"/labwc_"$newversion"_*.deb; do deb=$f; done
[ -f "$deb" ] || { echo "no labwc .deb was built" >&2; exit 1; }
check=$(mktemp -d)
dpkg-deb -x "$deb" "$check"
grep -qF org.freedesktop.a11y.KeyboardMonitor "$check/usr/bin/labwc"
cp "$deb" "$out/"
printf 'LABWC_BUILT_VERSION=%s\n' "$newversion" > "$out/labwc.env"
echo "built $(basename "$deb")"
