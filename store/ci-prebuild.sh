#!/usr/bin/env bash
# Prepares Khoj Apps for the image (GitHub Actions only, on the Ubuntu runner, with Go and Docker). Outputs:
#   bin/khoj-store          the store backend (linux/amd64, CGO_ENABLED=0)
#   out/filters/            the Flatpak remote filters made from catalog.json (<remote>.filter): only catalog apps
#                           and their runtimes
#   out/flathub.gpg         Flathub's signing key (pinned sha256)
#   out/meta/               catalog.json with Flathub's metadata (sizes, runtime, version, description), icons/, shots/
#   out/debs/               a flat apt repository: packages.txt with its whole dependency closure (debian:trixie)
# The trixie container also adds the filtered remote and checks that it shows exactly the catalog's apps.
# KHOJ_STRICT=1: any failure is fatal (store.yml). Otherwise a failed part is a warning and install-into-rootfs.sh
# installs what is there.
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"
FLATHUB_KEY_URL=https://dl.flathub.org/repo/flathub.flatpakrepo
FLATHUB_KEY_SHA256=8bdc20abc4e19c0796460beb5bfe0e7aa4138716999e19c6f2dbdd78cc41aeaa  # gitleaks:allow (sha256 of the public Flathub repo file)

warn_or_die() {
  if [ "$STRICT" = 1 ]; then echo "error: store: $*" >&2; exit 1; fi
  echo "::warning::store: $* (the image will be built without it)"
}

mkdir -p out .work bin
rm -rf out/debs out/meta out/filters out/flathub.gpg

echo "== khoj-store"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-store ./cmd/khoj-store
ls -l bin/khoj-store
bin/khoj-store filter -catalog catalog.json -out out/filters
for f in out/filters/*.filter; do echo "$(basename "$f"): $(grep -c '^allow' "$f") allow rules"; done

echo "== Flathub signing key"
if curl -fsSL --retry 5 "$FLATHUB_KEY_URL" -o .work/flathub.flatpakrepo &&
   sed -n 's/^GPGKey=//p' .work/flathub.flatpakrepo | base64 -d > out/flathub.gpg &&
   echo "$FLATHUB_KEY_SHA256  out/flathub.gpg" | sha256sum -c --quiet -; then
  echo "flathub.gpg: ok"
else
  rm -f out/flathub.gpg
  warn_or_die "Flathub's key could not be fetched or its sha256 changed"
fi

echo "== Flathub metadata, icons and screenshots"
if ! python3 -I ci/flathub.py meta catalog.json out/meta; then
  rm -rf out/meta
  warn_or_die "fetching app metadata from Flathub failed; the store will show the catalog without pictures"
fi

echo "== Debian packages and the filtered remote (debian:trixie)"
log=.work/trixie-prebuild.log
docker run --rm -v "$PWD:/store" -e OWNER="$(id -u):$(id -g)" debian:trixie bash /store/ci/trixie-prebuild.sh 2>&1 | tee "$log" || true
grep -q '^DEBS=ok' "$log" || { rm -rf out/debs; warn_or_die "downloading the Debian packages failed"; }
if grep -q '^REMOTE=failed' "$log"; then warn_or_die "the filtered Khoj Apps remote check failed"; fi

if [ "$STRICT" = 1 ]; then
  echo "== Licence check"
  python3 -I ci/flathub.py licences catalog.json
fi
du -sh out/* 2>/dev/null || true
