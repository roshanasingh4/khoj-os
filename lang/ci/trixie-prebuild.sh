#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by lang/ci-prebuild.sh with lang/ mounted at /lang.
#   1. builds cage from Debian's own source with cage/ime-relay.patch, as <version>+khoj1 (build-cage.sh;
#      not with SKIP_CAGE=1)
#   2. downloads every package in packages.txt with its whole dependency closure (as if nothing were installed),
#      so the image root can install them offline whatever it already has
#   3. writes /lang/out/debs/{*.deb,Packages,Release,manifest.tsv}: a flat apt repository
# Prints "CAGE_BUILD=ok|failed" so the caller can warn or fail.
set -euo pipefail
OUT=/lang/out/debs
WORK=/lang/.work/trixie
CACHE=/lang/.work/debs-cache
mkdir -p "$OUT" "$WORK" "$CACHE/partial"
rm -f "$OUT"/*.deb "$OUT"/Packages "$OUT"/Release "$OUT"/manifest.tsv
export DEBIAN_FRONTEND=noninteractive

# Source packages too (for cage). The container lists its sources in deb822 form.
sed -i 's/^Types: deb$/Types: deb deb-src/' /etc/apt/sources.list.d/debian.sources
apt-get update -qq
apt-get install -y -qq --no-install-recommends apt-utils dpkg-dev ca-certificates >/dev/null

cage_status=skipped
if [ "${SKIP_CAGE:-0}" != 1 ]; then
  if bash /lang/ci/build-cage.sh "$WORK/cage" "$OUT"; then cage_status=ok; else cage_status=failed; fi
fi
echo "CAGE_BUILD=$cage_status"

# Download the closure of packages.txt against an empty package database.
mapfile -t pkgs < <(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' /lang/packages.txt)
# cage too, for the runtime dependencies of the patched build (apt prefers <version>+khoj1 over Debian's).
pkgs+=(cage)
empty=$(mktemp -d)
touch "$empty/status"
apt_closure() {
  apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$CACHE" \
    install -y --no-install-recommends "$@" "${pkgs[@]}"
}
apt_closure -qq --download-only >/dev/null
# Copy only the files of this closure (the cache may hold older versions from earlier runs).
# "Inst libc6 (2.41-12 Debian:13.2/stable [amd64])" -> libc6_2.41-12_amd64.deb (an epoch "1:" is "1%3a" in file names)
apt_closure --simulate | sed -n 's/^Inst \([^ ]*\) (\([^ ]*\) .*\[\([a-z0-9]*\)\])$/\1 \2 \3/p' |
  while read -r p v a; do
    f="${p}_${v/:/%3a}_${a}.deb"
    cp "$CACHE/$f" "$OUT/" || { echo "missing $f" >&2; exit 1; }
  done

cd "$OUT"
apt-ftparchive packages . > Packages
apt-ftparchive release . > Release
{
  printf 'package\tversion\tsha256\n'
  for d in *.deb; do
    printf '%s\t%s\t%s\n' "$(dpkg-deb -f "$d" Package)" "$(dpkg-deb -f "$d" Version)" "$(sha256sum "$d" | cut -d' ' -f1)"
  done
} > manifest.tsv
echo "debs: $(find . -name '*.deb' | wc -l) packages, $(du -sh . | cut -f1)"
rm -rf "$WORK"   # the cage build tree: rebuilt each time, and not worth caching
[ -z "${OWNER:-}" ] || chown -R "$OWNER" /lang/out /lang/.work
