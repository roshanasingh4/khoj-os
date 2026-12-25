#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by desktop/ci-prebuild.sh with desktop/ mounted at /desktop.
#   1. builds khoj-shell (desktop/shell/) against trixie's GTK 4 and gtk4-layer-shell -> /desktop/bin/khoj-shell
#   2. downloads every package in packages.txt with its whole dependency closure (as if nothing were installed)
#      -> /desktop/dist/debs/{*.deb,Packages,Release,manifest.tsv}, a flat apt repository
# Prints "SHELL_BUILD=ok|failed" and "DEBS=ok|failed" so the caller can warn or fail.
set -uo pipefail
export DEBIAN_FRONTEND=noninteractive
OUT=/desktop/dist/debs
CACHE=/desktop/.work/debs-cache
mkdir -p "$OUT" "$CACHE/partial" /desktop/bin
rm -f "$OUT"/*.deb "$OUT"/Packages "$OUT"/Release "$OUT"/manifest.tsv /desktop/bin/khoj-shell
apt-get update -qq || exit 1

if apt-get install -y -qq --no-install-recommends build-essential pkg-config libgtk-4-dev libgtk4-layer-shell-dev \
     libjson-glib-dev librsvg2-dev libasound2-dev libwayland-dev libwayland-bin >/dev/null &&
   rm -rf /tmp/shell && mkdir -p /tmp/shell && cp -R /desktop/shell/. /tmp/shell/ && make -C /tmp/shell -j"$(nproc)" &&
   install -m 0755 /tmp/shell/build/khoj-shell /desktop/bin/khoj-shell; then
  echo "khoj-shell: $(du -h /desktop/bin/khoj-shell | cut -f1)"
  echo "SHELL_BUILD=ok"
else
  echo "SHELL_BUILD=failed"
fi

debs() {
  apt-get install -y -qq --no-install-recommends apt-utils dpkg-dev ca-certificates >/dev/null || return 1
  mapfile -t pkgs < <(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' /desktop/packages.txt)
  local empty
  empty=$(mktemp -d)
  touch "$empty/status"
  apt_closure() {
    apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$CACHE" \
      install -y --no-install-recommends "$@" "${pkgs[@]}"
  }
  apt_closure -qq --download-only >/dev/null || return 1
  # "Inst libc6 (2.41-12 Debian:13.2/stable [amd64])" -> libc6_2.41-12_amd64.deb (epoch "1:" is "1%3a" in file names).
  # apt may append " [other packages]" (the ones it breaks for a moment) after the closing parenthesis.
  apt_closure --simulate > /tmp/simulate || return 1
  sed -n 's/^Inst \([^ ]*\) (\([^ ]*\) .*\[\([a-z0-9]*\)\]).*$/\1 \2 \3/p' /tmp/simulate > /tmp/closure
  [ "$(grep -c '^Inst ' /tmp/simulate)" = "$(wc -l < /tmp/closure)" ] ||
    { echo "closure: some Inst lines were not understood" >&2; grep '^Inst ' /tmp/simulate | head >&2; return 1; }
  while read -r p v a; do
    cp "$CACHE/${p}_${v/:/%3a}_${a}.deb" "$OUT/" || { echo "missing ${p}_${v}_${a}.deb" >&2; return 1; }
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
[ -z "${OWNER:-}" ] || chown -R "$OWNER" /desktop/dist /desktop/bin /desktop/.work
