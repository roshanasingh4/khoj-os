#!/usr/bin/env bash
# Builds Debian trixie's cage with cage/ime-relay.patch as <version>+khoj1 (inside the debian:trixie container,
# called by trixie-prebuild.sh). usage: build-cage.sh <work dir> <output dir>
set -euo pipefail
WORK=$1 OUT=$2
export DEBIAN_FRONTEND=noninteractive
apt-get build-dep -y -qq cage >/dev/null
rm -rf "$WORK" && mkdir -p "$WORK" && cd "$WORK"
apt-get source -qq cage
src=$(find . -maxdepth 1 -mindepth 1 -type d -name 'cage-*' | head -1)
cd "$src"
grep -q quilt debian/source/format
mkdir -p debian/patches
cp /lang/cage/ime-relay.patch debian/patches/khoj-ime-relay.patch
echo khoj-ime-relay.patch >> debian/patches/series
ver=$(dpkg-parsechangelog -S Version)
dist=$(dpkg-parsechangelog -S Distribution)
{
  echo "cage (${ver}+khoj1) ${dist}; urgency=medium"
  echo
  echo "  * Khoj OS: relay text-input-v3 and input-method-v2, so input methods (Fcitx5) work in Chromium."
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
