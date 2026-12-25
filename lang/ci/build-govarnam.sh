#!/usr/bin/env bash
# Builds Debian trixie's govarnam with govarnam/exact-pattern-first.patch as <version>+khoj1 (inside the debian:trixie
# container, called by trixie-prebuild.sh). Only libgovarnam1 is kept. usage: build-govarnam.sh <work dir> <output dir>
set -euo pipefail
WORK=$1 OUT=$2
# The upstream release the patch was made for (Debian trixie's). A new Debian govarnam fails the build here instead
# of shipping the patch applied to code it was not written for: refresh the patch, then this.
GOVARNAM_UPSTREAM=1.9.0
export DEBIAN_FRONTEND=noninteractive
apt-get build-dep -y -qq govarnam >/dev/null
rm -rf "$WORK" && mkdir -p "$WORK" && cd "$WORK"
apt-get source -qq govarnam
src=$(find . -maxdepth 1 -mindepth 1 -type d -name 'govarnam-*' | head -1)
cd "$src"
grep -q quilt debian/source/format
cp /lang/govarnam/exact-pattern-first.patch debian/patches/khoj-exact-pattern-first.patch
echo khoj-exact-pattern-first.patch >> debian/patches/series
ver=$(dpkg-parsechangelog -S Version)
upstream=${ver#*:}; upstream=${upstream%-*}
if [ "$upstream" != "$GOVARNAM_UPSTREAM" ]; then
  echo "error: Debian's govarnam is $ver, but govarnam/exact-pattern-first.patch is for $GOVARNAM_UPSTREAM: refresh the patch" >&2
  exit 1
fi
dist=$(dpkg-parsechangelog -S Distribution)
{
  echo "govarnam (${ver}+khoj1) ${dist}; urgency=medium"
  echo
  echo "  * Khoj OS: rank exact pattern matches ahead of longer ones (khoj-exact-pattern-first.patch)."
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
grep -q 'khoj-exact-pattern-first.patch' ../build.log || grep -q 'exact-pattern-first' .pc/applied-patches
cp ../libgovarnam1_*+khoj1_amd64.deb "$OUT/"
# The corresponding source of the modified library (AGPL-3.0): Debian's source package and the patch, for releases.
mkdir -p /lang/out/sources
cp ../govarnam_*.dsc ../govarnam_*.orig.tar.* ../govarnam_*.debian.tar.* /lang/govarnam/exact-pattern-first.patch \
  /lang/out/sources/
ls -l "$OUT"/libgovarnam1_*.deb
