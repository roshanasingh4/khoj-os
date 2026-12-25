#!/bin/sh
# Maths practice prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only).
#   apps/practice/www/data/skills.json   the skill graph, checked and merged from apps/practice/skills/*.json
# Never breaks the image build: on a failure the app is left out (exit 0, with a warning). KHOJ_STRICT=1 makes it fatal.
set -eu
HERE=apps/practice
if python3 "$HERE/tools/build-skills.py" "$HERE"; then exit 0; fi
rm -rf "$HERE/www/data"
[ -n "${KHOJ_STRICT:-}" ] && exit 1
echo "::warning::practice/ci-prebuild.sh failed; maths practice is left out of this image"
exit 0
