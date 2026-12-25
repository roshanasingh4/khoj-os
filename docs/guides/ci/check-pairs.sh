#!/usr/bin/env bash
# Every English guide has a Hindi version and the other way round. (The Go tests check much more: the same steps,
# screenshots and links in both. This check names the missing file plainly.)
set -euo pipefail
cd "$(dirname "$0")/.."
fail=0
for f in en/*.md; do
  [ -f "hi/${f#en/}" ] || { echo "::error file=docs/guides/$f::no Hindi version: add docs/guides/hi/${f#en/}"; fail=1; }
done
for f in hi/*.md; do
  [ -f "en/${f#hi/}" ] || { echo "::error file=docs/guides/$f::no English version: add docs/guides/en/${f#hi/}"; fail=1; }
done
# Languages being translated (docs/guides/locales.go) may have only some guides, but each one needs an English one.
for loc in mr gu bn ta te kn; do
  [ -d "$loc" ] || { echo "::error::docs/guides/$loc/ is missing (keep its labels.tsv)"; fail=1; continue; }
  n=0
  for f in "$loc"/*.md; do
    [ -e "$f" ] || continue
    n=$((n + 1))
    [ -f "en/${f#"$loc"/}" ] || { echo "::error file=docs/guides/$f::no English version: en/${f#"$loc"/} does not exist"; fail=1; }
  done
  echo "$loc: $n of $(find en -name '*.md' | wc -l | tr -d ' ') guides translated (the rest fall back)"
done
[ "$fail" = 0 ] && echo "$(find en -name '*.md' | wc -l) guides, each in English and Hindi"
exit "$fail"
