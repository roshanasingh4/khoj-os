#!/usr/bin/env bash
# Image prebuild (on the Ubuntu runner, before debos): download Network UPS Tools and zstd for Debian trixie
# into lab/debs/, verified against the signed Debian archive (InRelease -> Packages -> .deb sha256).
# The image's rootfs does not have them; lab/install-into-rootfs.sh unpacks them into /usr.
# A failed download leaves lab/debs/ empty and the image builds without UPS support; KHOJ_STRICT=1 makes it fatal.
set -euo pipefail
cd "$(dirname "$0")"
# The offline PIN check for Khoj recovery (pincheck/, Go, static). Without it recovery can still check the PIN
# through khoj-policyd, and never falls back to anything weaker when that fails.
rm -rf bin; mkdir -p bin
if command -v go >/dev/null; then
  (cd pincheck && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../bin/khoj-lab-pincheck .) ||
    { echo "::warning::lab prebuild: could not build khoj-lab-pincheck" >&2; [ "${KHOJ_STRICT:-0}" = 0 ] || exit 1; }
else
  echo "::warning::lab prebuild: no Go; khoj-lab-pincheck not built" >&2
  [ "${KHOJ_STRICT:-0}" = 0 ] || exit 1
fi
fail() {
  echo "::warning::lab prebuild: $1" >&2
  if [ "${KHOJ_STRICT:-0}" != 0 ]; then exit 1; fi
  exit 0
}
# The Debian archive keyring from the debian:trixie image (as the other components' prebuilds use): the runner's own
# (Ubuntu's) copy can be too old for the trixie archive key.
keyring=$PWD/bin/debian-archive-keyring.gpg
if ! { command -v docker >/dev/null &&
       docker run --rm debian:trixie cat /usr/share/keyrings/debian-archive-keyring.gpg > "$keyring" 2>/dev/null &&
       [ -s "$keyring" ]; }; then
  keyring=/usr/share/keyrings/debian-archive-keyring.gpg
fi
if ! command -v gpgv >/dev/null; then
  sudo -n apt-get install -y -qq --no-install-recommends gpgv >/dev/null 2>&1 || true
fi
[ -f "$keyring" ] || fail "no Debian archive keyring"
echo "Debian archive keyring: $keyring"
rm -rf debs; mkdir -p debs
python3 ci/fetch-debs.py --keyring "$keyring" --suite trixie --out debs nut-server nut-client zstd gpgv ||
  { rm -rf debs; mkdir -p debs; fail "could not fetch the Debian packages"; }
ls -l debs
