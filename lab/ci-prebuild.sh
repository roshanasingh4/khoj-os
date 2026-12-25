#!/usr/bin/env bash
# Image prebuild (on the Ubuntu runner, before debos): download Network UPS Tools and zstd for Debian trixie
# into lab/debs/, verified against the signed Debian archive (InRelease -> Packages -> .deb sha256).
# The image's rootfs does not have them; lab/install-into-rootfs.sh unpacks them into /usr.
# A failed download leaves lab/debs/ empty and the image builds without UPS support; KHOJ_STRICT=1 makes it fatal.
set -euo pipefail
cd "$(dirname "$0")"
fail() {
  echo "::warning::lab prebuild: $1" >&2
  if [ "${KHOJ_STRICT:-0}" != 0 ]; then exit 1; fi
  exit 0
}
keyring=/usr/share/keyrings/debian-archive-keyring.gpg
if [ ! -f "$keyring" ] || ! command -v gpgv >/dev/null; then
  sudo -n apt-get install -y -qq --no-install-recommends debian-archive-keyring gpgv >/dev/null 2>&1 || true
fi
[ -f "$keyring" ] || fail "no Debian archive keyring"
rm -rf debs; mkdir -p debs
python3 ci/fetch-debs.py --keyring "$keyring" --suite trixie --out debs nut-server nut-client zstd ||
  { rm -rf debs; mkdir -p debs; fail "could not fetch the Debian packages"; }
ls -l debs
