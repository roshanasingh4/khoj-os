#!/usr/bin/env bash
# The real khoj-web for the overflow pass (CI only): the home and Books screens as the device serves them, on
# 127.0.0.1:8750, with policyd answered by the mock server on 8730 (web/tests-setup/mock-server.js). No books are
# installed, as on a fresh image, so Books shows its "get books" screen. Needs web/bin/khoj-web (built by i18n.yml).
set -euo pipefail
cd "$(dirname "$0")/../.."
books=$(mktemp -d)
mkdir -p "$books/index" "$books/state" "$books/apps.d"
echo '[]' > "$books/index/manifest.json"
cp web/books-pipeline/books-manifest.json "$books/books-manifest.json"
exec web/bin/khoj-web -addr 127.0.0.1:8750 -www "$PWD/web/www" -books "$books" -books-state "$books/state" \
  -policyd http://127.0.0.1:8730/api/policyd -life-skills "" -a11y "" -classroom "" -apps-dir "$books/apps.d" -no-system
