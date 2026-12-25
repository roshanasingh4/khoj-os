#!/usr/bin/env bash
# Pull the guides' screenshots from the latest successful runs on main of the workflows that take them, and copy
# them to <out>/<id>.<lang>.png, as listed in docs/guides/shots.tsv. Needs the GitHub CLI (GH_TOKEN with
# actions: read). A missing run or expired artifact is a warning: that screenshot stays a placeholder.
#
#   docs/guides/ci/pull-shots.sh <out-dir>
set -euo pipefail
out=${1:?usage: pull-shots.sh <out-dir>}
repo=${GITHUB_REPOSITORY:-roshanasingh4/khoj-os}
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$out"

# Which workflow uploads each artifact.
declare -A workflow=(
  [dashboard-screenshots]=dashboard.yml
  [screenshots]=web.yml
  [hub-screenshots]=hub.yml
  [setup-screenshots]=ui-setup.yml
)
for art in "${!workflow[@]}"; do
  wf=${workflow[$art]}
  # The newest successful run on main that still has this artifact (artifacts expire).
  found=
  for id in $(gh run list -R "$repo" --workflow "$wf" --branch main --status success -L 10 --json databaseId -q '.[].databaseId'); do
    if gh run download "$id" -R "$repo" -n "$art" -D "$tmp/$art" >/dev/null 2>&1; then found=$id; break; fi
  done
  if [ -n "$found" ]; then echo "$art: from $wf run $found"; else echo "::warning::no $art artifact in the last 10 successful $wf runs"; fi
done

copied=0 missing=0 nosource=0
while IFS=$'\t' read -r id art path; do
  case $id in '' | '#'*) continue ;; esac
  if [ "$art" = - ]; then nosource=$((nosource + 1)); continue; fi
  for lang in en hi; do
    f="$tmp/$art/${path//\{lang\}/$lang}"
    # Only real PNG files are copied.
    if [ -f "$f" ] && [ "$(head -c 4 "$f" | od -An -tx1 | tr -d ' \n')" = 89504e47 ]; then
      cp "$f" "$out/$id.$lang.png"
      copied=$((copied + 1))
    elif [ "$lang" = en ]; then
      echo "::warning::screenshot $id: $art/${path//\{lang\}/$lang} not found"
      missing=$((missing + 1))
    fi
  done
done < "$here/shots.tsv"
echo "screenshots: $copied files copied, $missing not found, $nosource with no CI source yet (placeholders)"
