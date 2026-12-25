#!/usr/bin/env bash
# Pull the guides' screenshots from the newest artifacts on main of the workflows that take them, and copy
# them to <out>/<id>.<lang>.png, as listed in docs/guides/shots.tsv. Needs the GitHub CLI (GH_TOKEN with
# actions: read). A missing or expired artifact is a warning: the steps that use it show no picture.
#
#   docs/guides/ci/pull-shots.sh <out-dir>
set -euo pipefail
out=${1:?usage: pull-shots.sh <out-dir>}
repo=${GITHUB_REPOSITORY:-roshanasingh4/khoj-os}
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$out"

# Every artifact shots.tsv names: the newest one from main that has not expired, whatever its run's result (a run
# that failed in an unrelated job still took its screenshots, and the last fully green run can be weeks old).
# shellcheck disable=SC2013 # artifact names have no spaces
for art in $(awk -F'\t' '$1 !~ /^#/ && $2 != "" && $2 != "-" {print $2}' "$here/shots.tsv" | sort -u); do
  id=$(gh api "repos/$repo/actions/artifacts?name=$art&per_page=30" \
    -q '[.artifacts[] | select(.expired | not) | select(.workflow_run.head_branch == "main")][0].id // empty' || true)
  if [ -n "$id" ] && gh api "repos/$repo/actions/artifacts/$id/zip" >"$tmp/$art.zip" &&
    mkdir -p "$tmp/$art" && unzip -q -o "$tmp/$art.zip" -d "$tmp/$art"; then
    echo "$art: artifact $id"
  else
    echo "::warning::no $art artifact from main"
  fi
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
echo "screenshots: $copied files copied, $missing not found, $nosource with no CI source yet (not shown)"
