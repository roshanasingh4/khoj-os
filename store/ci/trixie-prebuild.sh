#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by store/ci-prebuild.sh with store/ mounted at /store.
#   1. downloads every package in packages.txt with its whole dependency closure (as if nothing were installed), so
#      the image root can install them offline whatever it already has: /store/out/debs/{*.deb,Packages,Release,manifest.tsv}
#   2. installs flatpak here, adds the Khoj Apps remote exactly as the device does (Flathub, filtered to the
#      catalog), and checks the filter: every catalog app is visible and no other app is. Writes the download size
#      of each runtime into /store/out/meta/catalog.json (remote-check.py).
# Prints "DEBS=ok|failed" and "REMOTE=ok|failed|skipped" so the caller can warn or fail.
set -uo pipefail
OUT=/store/out/debs
CACHE=/store/.work/debs-cache
mkdir -p "$OUT" "$CACHE/partial"
rm -f "$OUT"/*.deb "$OUT"/Packages "$OUT"/Release "$OUT"/manifest.tsv
export DEBIAN_FRONTEND=noninteractive

debs() {
  set -e
  apt-get update -qq
  apt-get install -y -qq --no-install-recommends apt-utils dpkg-dev ca-certificates >/dev/null
  mapfile -t pkgs < <(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' /store/packages.txt)
  empty=$(mktemp -d)
  touch "$empty/status"
  closure() {
    apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$CACHE" \
      install -y --no-install-recommends "$@" "${pkgs[@]}"
  }
  closure -qq --download-only >/dev/null
  # "Inst libc6 (2.41-12 Debian:13.2/stable [amd64])" -> libc6_2.41-12_amd64.deb (an epoch "1:" is "1%3a")
  closure --simulate | sed -n 's/^Inst \([^ ]*\) (\([^ ]*\) .*\[\([a-z0-9]*\)\])$/\1 \2 \3/p' |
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
}
if (debs); then echo "DEBS=ok"; else rm -f "${OUT:?}"/*; echo "DEBS=failed"; fi

remote=skipped
if [ -s /store/out/meta/catalog.json ] && [ -s /store/out/filters/khoj-apps.filter ] && [ -s /store/out/flathub.gpg ]; then
  if apt-get install -y -qq --no-install-recommends flatpak python3-gi gir1.2-flatpak-1.0 >/dev/null &&
     python3 -I /store/ci/remote-check.py /store/out/meta/catalog.json /store/out/filters/khoj-apps.filter /store/out/flathub.gpg; then
    remote=ok
  else
    remote=failed
  fi
fi
echo "REMOTE=$remote"
[ -z "${OWNER:-}" ] || chown -R "$OWNER" /store/out /store/.work
