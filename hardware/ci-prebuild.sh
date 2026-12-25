#!/usr/bin/env bash
# Prepares the hardware support packages for the image (GitHub Actions only, on the Ubuntu runner, with Docker).
# Output: hardware/out/debs/, a flat apt repository with the Debian trixie packages in packages.txt and their whole
# dependency closure (manifest.tsv lists each package, version and sha256). Downloads are cached in hardware/.work/.
# install-into-rootfs.sh installs from it, offline.
# Environment:
#   KHOJ_STRICT=1    a failure is fatal (hardware.yml). Otherwise it is a warning, out/debs is left out, and the
#                    image builds without the extra firmware.
#   KHOJ_APT_PROXY   an apt proxy (the self-hosted runner's apt-cacher-ng), used if set.
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"

warn_or_die() {
  if [ "$STRICT" = 1 ]; then echo "error: hardware: $*" >&2; exit 1; fi
  echo "::warning::hardware: $* (the image will be built without the extra firmware and drivers)"
}

mkdir -p out .work
rm -rf out/debs
net=()
if [ -n "${KHOJ_APT_PROXY:-}" ]; then net=(--network host -e "http_proxy=$KHOJ_APT_PROXY"); fi

echo "== hardware: Debian packages (debian:trixie)"
if ! docker run --rm "${net[@]}" -v "$PWD:/hw" -e OWNER="$(id -u):$(id -g)" \
    debian:trixie bash /hw/ci/trixie-prebuild.sh; then
  rm -rf out/debs
  warn_or_die "downloading the Debian packages failed"
fi
du -sh out/debs 2>/dev/null || true
