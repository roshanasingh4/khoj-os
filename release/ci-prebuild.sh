#!/bin/bash
# Prebuild for release/ (GitHub Actions only; run from the repo root before debos, see docs/contracts.md).
#   release/out/version.env      the version the image hook writes into /usr/lib/os-release
#   release/out/third-party.tsv  release/third-party.tsv with the pinned versions filled in
#   release/out/licenses/        the licence texts of the non-Debian parts (fetched from the pinned upstream tags)
# Environment (set by .github/workflows/release.yml through integration.yml): KHOJ_VERSION (YYYY.MM.patch) and
# KHOJ_CHANNEL (dev|beta|stable). Without KHOJ_VERSION this is an unreleased development build.
# A release build (KHOJ_VERSION set) fails if a version or licence text cannot be found.
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=release/out
rm -rf "$OUT"
mkdir -p "$OUT/licenses"

sha=${GITHUB_SHA:-$(git rev-parse HEAD 2>/dev/null || echo unknown)}
short=${sha:0:12}
stamp=$(date -u +%Y%m%d%H%M)
channel=${KHOJ_CHANNEL:-dev}
version=${KHOJ_VERSION:-}
if [ -n "$version" ]; then
  python3 release/version.py check "$version" "$channel" || {
    echo "release/ci-prebuild.sh: bad KHOJ_VERSION '$version' or KHOJ_CHANNEL '$channel'" >&2; exit 1; }
  released=1
  if [ "$channel" = stable ]; then image_version=$version; else image_version=$version-$channel; fi
else
  released=0
  channel=dev
  version=$(date -u +%Y.%m).0
  image_version=$version-unreleased.${sha:0:7}
fi

cat > "$OUT/version.env" <<EOF
KHOJ_VERSION=$version
KHOJ_CHANNEL=$channel
KHOJ_IMAGE_VERSION=$image_version
KHOJ_BUILD_ID=$stamp.$short
KHOJ_COMMIT=$sha
KHOJ_RELEASED=$released
EOF
cat "$OUT/version.env"

# The browser's version, for its licence text (the image installs the latest khoj-browser release).
browser=""
if url=$(curl -fsSIL -o /dev/null -w '%{url_effective}' https://github.com/roshanasingh4/khoj-browser/releases/latest); then
  browser=$(printf '%s' "$url" | sed -n 's|.*/releases/tag/v\{0,1\}\([^/]*\)$|\1|p')
fi
echo "khoj-browser latest release: ${browser:-unknown}"

strict=()
[ "$released" = 1 ] && strict=(--strict)
python3 release/thirdparty.py resolve --repo . --out "$OUT/third-party.tsv" --licences "$OUT/licenses" \
  --version "$version" --browser-version "$browser" "${strict[@]}"
cut -f1,3,5,8 "$OUT/third-party.tsv"
ls -l "$OUT/licenses"
