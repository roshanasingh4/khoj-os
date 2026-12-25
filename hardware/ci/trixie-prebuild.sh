#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by hardware/ci-prebuild.sh with hardware/ mounted at /hw.
# Downloads every package in packages.txt with its whole dependency closure (as if nothing were installed), so the
# image root can install them offline whatever it already has, and writes /hw/out/debs/{*.deb,Packages,Release,
# manifest.tsv}: a flat apt repository.
set -euo pipefail
OUT=/hw/out/debs
CACHE=/hw/.work/debs-cache
mkdir -p "$OUT" "$CACHE/partial"
rm -f "$OUT"/*.deb "$OUT"/Packages "$OUT"/Release "$OUT"/manifest.tsv
export DEBIAN_FRONTEND=noninteractive

# The firmware is in non-free-firmware. The container lists only main, in deb822 form.
sed -i 's/^Components: main$/Components: main non-free-firmware/' /etc/apt/sources.list.d/debian.sources
grep -q non-free-firmware /etc/apt/sources.list.d/debian.sources
apt-get update -qq
apt-get install -y -qq --no-install-recommends apt-utils dpkg-dev ca-certificates >/dev/null

mapfile -t pkgs < <(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' /hw/packages.txt)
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
# Every listed package must be in the repository (a renamed package would otherwise go missing quietly).
for p in "${pkgs[@]}"; do
  compgen -G "$OUT/${p}_*.deb" >/dev/null || { echo "hardware: $p is not in the closure" >&2; exit 1; }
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
[ -z "${OWNER:-}" ] || chown -R "$OWNER" /hw/out /hw/.work
