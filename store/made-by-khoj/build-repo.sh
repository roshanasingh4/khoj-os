#!/usr/bin/env bash
# Builds Made by Khoj, the Flatpak repository of Khoj's own optional apps (the scholarship tracker, the career
# explorer, ...), and signs it with the OS key. GitHub Actions only (store.yml, job made-by-khoj).
#   build-repo.sh OUT
# Every app is apps/<app id>/<app id>.yml, a flatpak-builder manifest, and must have an entry in ../catalog.json with
# "remote": "made-by-khoj" (only catalog apps are installable: the remote's filter is made from the catalog).
# Needs GPG_KEY_ID (and GNUPGHOME) with the private key of a public key in updates/keys/; without it the repository
# is built unsigned, for the test run only, and must not be published.
# OUT/repo is the repository (collection io.github.roshanasingh4.KhojOS.Apps, branch stable), served from
# https://roshanasingh4.github.io/khoj-os/apps/repo/ (docs/contracts.md, "Khoj Apps").
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=${1:?usage: build-repo.sh OUT}
COLLECTION=io.github.roshanasingh4.KhojOS.Apps
mkdir -p "$OUT"
REPO=$OUT/repo
sign=()
if [ -n "${GPG_KEY_ID:-}" ]; then
  sign=(--gpg-sign="$GPG_KEY_ID" --gpg-homedir="${GNUPGHOME:?}")
else
  echo "::warning::GPG_KEY_ID not set: the repository is unsigned (test only)"
fi

shopt -s nullglob
manifests=("$HERE"/apps/*/*.yml)
if [ ${#manifests[@]} -eq 0 ]; then
  echo "Made by Khoj: no apps yet (apps/<id>/<id>.yml)"
  echo "APPS=0"
  exit 0
fi

flatpak remote-add --user --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
n=0
for m in "${manifests[@]}"; do
  id=$(basename "$m" .yml)
  [ "$(basename "$(dirname "$m")")" = "$id" ] || { echo "error: $m: the folder must be named after the app id" >&2; exit 1; }
  python3 -I - "$HERE/../catalog.json" "$id" <<'PY'
import json, sys
c = json.load(open(sys.argv[1]))
if not any(a["id"] == sys.argv[2] and a.get("remote") == "made-by-khoj" for a in c["apps"]):
    sys.exit(f"error: {sys.argv[2]} has no catalog entry with \"remote\": \"made-by-khoj\"")
PY
  echo "== $id"
  flatpak-builder --user --install-deps-from=flathub --force-clean --disable-rofiles-fuse --ccache \
    --default-branch=stable --collection-id="$COLLECTION" --repo="$REPO" "${sign[@]}" \
    --state-dir="$OUT/.state" "$OUT/build/$id" "$m"
  n=$((n + 1))
done
flatpak build-update-repo --generate-static-deltas --prune --prune-depth=3 --title="Made by Khoj" \
  --collection-id="$COLLECTION" "${sign[@]}" "$REPO"
ostree --repo="$REPO" refs
echo "APPS=$n"
