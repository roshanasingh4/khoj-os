#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by a11y/ci-prebuild.sh with a11y/ mounted at /a11y.
#   1. rebuilds trixie's labwc with the KeyboardMonitor patch (labwc/build-deb.sh)
#   2. downloads every package in packages.txt with its whole dependency closure (as if nothing were installed),
#      taking labwc from step 1 -> /a11y/dist/debs/{*.deb,Packages,Release,manifest.tsv}, a flat apt repository
# Prints "LABWC_BUILD=ok|failed" and "DEBS=ok|failed" so the caller can warn or fail.
set -uo pipefail
export DEBIAN_FRONTEND=noninteractive
OUT=/a11y/dist/debs
LOCAL=/tmp/khoj-a11y-local
CACHE=/tmp/khoj-a11y-cache
mkdir -p "$OUT" "$LOCAL" "$CACHE/partial"
rm -f "${OUT:?}"/*
trap '[ -z "${OWNER:-}" ] || chown -R "$OWNER" /a11y/dist' EXIT

if sh /a11y/labwc/build-deb.sh "$LOCAL"; then
  echo "LABWC_BUILD=ok"
else
  echo "LABWC_BUILD=failed"
  exit 0
fi

debs() {
  apt-get install -y -qq --no-install-recommends apt-utils dpkg-dev ca-certificates >/dev/null || return 1
  (cd "$LOCAL" && apt-ftparchive packages . > Packages) || return 1
  echo "deb [trusted=yes] file:$LOCAL ./" > /etc/apt/sources.list.d/khoj-a11y-local.list
  apt-get update -qq || return 1
  mapfile -t pkgs < <(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' /a11y/packages.txt)
  local empty
  empty=$(mktemp -d)
  touch "$empty/status"
  apt_closure() {
    apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$CACHE" \
      install -y --no-install-recommends "$@" "${pkgs[@]}"
  }
  apt_closure -qq --download-only >/dev/null || return 1
  # "Inst libc6 (2.41-12 Debian:13.2/stable [amd64])" -> libc6_2.41-12_amd64.deb (epoch "1:" is "1%3a" in file names)
  apt_closure --simulate | sed -n 's/^Inst \([^ ]*\) (\([^ ]*\) .*\[\([a-z0-9]*\)\])$/\1 \2 \3/p' > /tmp/closure
  grep -q '^labwc .*+khoj' /tmp/closure || { echo "apt did not pick the patched labwc" >&2; return 1; }
  while read -r p v a; do
    f=${p}_${v/:/%3a}_${a}.deb
    if [ -f "$LOCAL/$f" ]; then cp "$LOCAL/$f" "$OUT/"
    else cp "$CACHE/$f" "$OUT/" || { echo "missing $f" >&2; return 1; }
    fi
  done < /tmp/closure
  (cd "$OUT" &&
    apt-ftparchive packages . > Packages &&
    apt-ftparchive release . > Release &&
    { printf 'package\tversion\tsha256\n'
      for d in *.deb; do
        printf '%s\t%s\t%s\n' "$(dpkg-deb -f "$d" Package)" "$(dpkg-deb -f "$d" Version)" "$(sha256sum "$d" | cut -d' ' -f1)"
      done; } > manifest.tsv) || return 1
  echo "debs: $(find "$OUT" -name '*.deb' | wc -l) packages, $(du -sh "$OUT" | cut -f1)"
}
if debs; then echo "DEBS=ok"; else rm -f "${OUT:?}"/*; echo "DEBS=failed"; fi
