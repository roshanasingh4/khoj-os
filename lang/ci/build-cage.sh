#!/usr/bin/env bash
# Builds Debian trixie's cage with cage/ime-relay.patch and cage/touchpad-tap.patch as <version>+khoj1 (inside the debian:trixie container,
# called by trixie-prebuild.sh). usage: build-cage.sh <work dir> <output dir>
set -euo pipefail
WORK=$1 OUT=$2
# The upstream cage release cage/ime-relay.patch was made for (Debian trixie's). A new Debian cage release fails the
# build here instead of shipping a relay patch applied to code it was not written for: refresh the patch, then this.
CAGE_UPSTREAM=0.2.0
export DEBIAN_FRONTEND=noninteractive
apt-get build-dep -y -qq cage >/dev/null
apt-get install -y -qq --no-install-recommends libinput-dev >/dev/null   # touchpad-tap.patch calls libinput
rm -rf "$WORK" && mkdir -p "$WORK" && cd "$WORK"
apt-get source -qq cage
src=$(find . -maxdepth 1 -mindepth 1 -type d -name 'cage-*' | head -1)
cd "$src"
grep -q quilt debian/source/format
mkdir -p debian/patches
cp /lang/cage/ime-relay.patch debian/patches/khoj-ime-relay.patch
echo khoj-ime-relay.patch >> debian/patches/series
cp /lang/cage/touchpad-tap.patch debian/patches/khoj-touchpad-tap.patch
echo khoj-touchpad-tap.patch >> debian/patches/series
ver=$(dpkg-parsechangelog -S Version)
upstream=${ver#*:}; upstream=${upstream%-*}
if [ "$upstream" != "$CAGE_UPSTREAM" ]; then
  echo "error: Debian's cage is $ver, but cage/ime-relay.patch is for $CAGE_UPSTREAM: refresh the patch" >&2
  exit 1
fi
dist=$(dpkg-parsechangelog -S Distribution)
{
  echo "cage (${ver}+khoj1) ${dist}; urgency=medium"
  echo
  echo "  * Khoj OS: relay text-input-v3 and input-method-v2, so input methods (Fcitx5) work in Chromium."
  echo "  * Khoj OS: touchpads tap to click, tap and drag, and scroll naturally (as the desktop session)."
  echo
  echo " -- Khoj OS builders <build@khoj-os.invalid>  $(date -R)"
  echo
  cat debian/changelog
} > debian/changelog.new
mv debian/changelog.new debian/changelog
if ! DEB_BUILD_OPTIONS="nocheck parallel=$(nproc)" dpkg-buildpackage -b -us -uc > ../build.log 2>&1; then
  tail -80 ../build.log
  exit 1
fi
grep -E 'warning: |error: ' ../build.log | grep -v '^dpkg' | head -20 || true
cp ../cage_*+khoj1_amd64.deb "$OUT/"
ls -l "$OUT"/cage_*.deb
