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
[ "$fail" = 0 ] && echo "$(find en -name '*.md' | wc -l) guides, each in English and Hindi"
exit "$fail"
