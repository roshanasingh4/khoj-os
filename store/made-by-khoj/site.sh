#!/usr/bin/env bash
# Puts the latest Made by Khoj release into the Pages site: OUT/repo, served at
# https://roshanasingh4.github.io/khoj-os/apps/repo/. Called by updates/publish/publish.sh when it assembles the site
# (GitHub Actions only; needs GH_TOKEN and GITHUB_REPOSITORY).
#   site.sh OUT
# Checks the release's SHA256SUMS, and that the repository's summary is signed by a key in updates/keys/, before it
# copies anything. No release yet: nothing is added (exit 0).
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=${1:?usage: site.sh OUT}
: "${GITHUB_REPOSITORY:?}"
tag=$(gh release list -R "$GITHUB_REPOSITORY" -L 100 --json tagName,createdAt -q '.[] | "\(.createdAt) \(.tagName)"' |
  { grep ' made-by-khoj-' || true; } | sort -r | head -n 1 | cut -d' ' -f2)
if [ -z "$tag" ]; then echo "Made by Khoj: no release yet; apps/ not published"; exit 0; fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
gh release download "$tag" -R "$GITHUB_REPOSITORY" -D "$work" -p 'made-by-khoj-repo.tar.zst' -p SHA256SUMS
(cd "$work" && sha256sum -c SHA256SUMS)
mkdir -p "$work/x"
zstd -dc "$work/made-by-khoj-repo.tar.zst" | tar -C "$work/x" --no-same-owner --no-same-permissions -xf -
repo=$work/x/repo
[ -f "$repo/summary" ] && [ -f "$repo/summary.sig" ] || { echo "error: $tag: the repository has no signed summary" >&2; exit 1; }
# The summary must verify with the OS keys computers trust.
export GNUPGHOME=$work/gnupg
mkdir -m 0700 "$GNUPGHOME"
ostree --repo="$repo" remote add --set=gpg-verify-summary=true --set=gpg-verify=true check "file://$repo"
for k in "$HERE"/../../updates/keys/*.asc; do ostree --repo="$repo" remote gpg-import --keyring="$k" check; done
ostree --repo="$repo" remote summary check >/dev/null || { echo "error: $tag: the summary is not signed by a key in updates/keys/" >&2; exit 1; }
ostree --repo="$repo" remote delete check
mkdir -p "$OUT"
rm -rf "$OUT/repo"
cp -a "$repo" "$OUT/repo"
echo "Made by Khoj: $tag published at apps/repo/"
