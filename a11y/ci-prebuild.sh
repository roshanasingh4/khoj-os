#!/usr/bin/env bash
# Image build, before debos (GitHub Actions only, from the repo root on the Ubuntu runner; docs/contracts.md).
# In a debian:trixie container: rebuilds labwc with org.freedesktop.a11y.KeyboardMonitor (see a11y/README.md), then
# downloads Orca, speech-dispatcher, eSpeak NG and the rest of packages.txt with their dependency closure into
# a11y/dist/debs/, a flat apt repository for install-into-rootfs.sh. If that fails the image is built without the
# screen reader, unless KHOJ_STRICT=1.
set -euo pipefail
cd "$(dirname "$0")"
rm -rf dist
mkdir -p dist/debs .work

fail() {
  echo "::warning::a11y: $1 (the image is built without the screen reader)"
  rm -rf dist
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
}

command -v docker >/dev/null || fail "docker is not available"
log=.work/trixie-prebuild.log
docker run --rm -v "$PWD:/a11y" -e OWNER="$(id -u):$(id -g)" -e KHOJ_STRICT="${KHOJ_STRICT:-0}" debian:trixie \
  bash /a11y/ci/trixie-prebuild.sh 2>&1 | tee "$log" || fail "the debian:trixie build container failed"
grep -q '^LABWC_BUILD=ok' "$log" || fail "the patched labwc did not build"
if ! grep -q '^DEBS=ok' "$log" || [ ! -s dist/debs/Packages ]; then fail "downloading the Debian packages failed"; fi
rm -rf .work
echo "a11y: $(du -sh dist | cut -f1) in dist/"
