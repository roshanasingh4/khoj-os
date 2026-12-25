#!/usr/bin/env bash
# Fetches Debian trixie's signed boot chain for the image (GitHub Actions only, on the Ubuntu runner, with Docker).
# Outputs, all under secureboot/out/:
#   efi/shimx64.efi   shim, signed by Microsoft (UEFI CA), from shim-signed
#   efi/mmx64.efi     MokManager, signed by Debian, from shim-helpers-amd64-signed
#   efi/grubx64.efi   monolithic GRUB, signed by Debian, from grub-efi-amd64-signed
#   efi/signers.txt   sbverify --list of each binary, efi/sbat.txt their SBAT sections
#   debs/             a flat apt repository with mokutil and its dependency closure
#   manifest.tsv      package, version and sha256 of everything above
# The packages come from deb.debian.org through apt, so their hashes are checked against Debian's signed Release.
# Environment: KHOJ_STRICT=1 makes any failure fatal (secureboot.yml). Otherwise the image is built without the
# signed chain (it then boots only with Secure Boot off, as before) and a warning is printed.
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"
rm -rf out
mkdir -p out
if docker run --rm -v "$PWD:/sb" -e OWNER="$(id -u):$(id -g)" debian:trixie bash /sb/ci/trixie-fetch.sh; then
  cat out/manifest.tsv
else
  rm -rf out
  if [ "$STRICT" = 1 ]; then echo "error: secureboot: fetching the signed boot chain failed" >&2; exit 1; fi
  echo "::warning::secureboot: fetching the signed boot chain failed (the image will boot only with Secure Boot off)"
fi
