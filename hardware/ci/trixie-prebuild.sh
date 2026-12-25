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
apt_closure() { # archives-dir apt-get-options...
  local archives=$1; shift
  apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$archives" \
    install -y --no-install-recommends "$@" "${pkgs[@]}"
}
apt_closure "$CACHE" -qq --download-only >/dev/null
# The closure's file names, from --print-uris against an empty archive folder, so every package is listed. (Parsing
# --simulate's "Inst" lines misses packages in a dependency loop, which apt prints with a trailing "[]".)
# Each line: 'URI' file-name size hash. The cache may hold older versions from earlier runs; only these are copied.
nocache=$(mktemp -d)
mkdir -p "$nocache/partial"
apt_closure "$nocache" -qq --print-uris | awk -v q="'" 'index($0, q) == 1 { print $2 }' > "$empty/files"
[ -s "$empty/files" ] || { echo "hardware: empty package closure" >&2; exit 1; }
while read -r f; do
  cp "$CACHE/$f" "$OUT/" || { echo "missing $f" >&2; exit 1; }
done < "$empty/files"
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
