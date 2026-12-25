#!/usr/bin/env bash
# The real khoj-web for the overflow pass (CI only): the home and Books screens as the device serves them, on
# 127.0.0.1:8750, with policyd answered by the mock server on 8730 (web/tests-setup/mock-server.js). The demo book is
# installed, so Books shows a shelf. Needs web/bin/khoj-web (built by i18n.yml).
set -euo pipefail
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
mkdir -p "$tmp/state" "$tmp/apps.d"
# The demo book from web/ci-prebuild.sh (KHOJ_BOOKS_DEMO=1, the i18n.yml web job), so Books shows a shelf.
books=$PWD/web/dist/books
[ -s "$books/index/manifest.json" ] || { echo "khoj-web.sh: no web/dist/books (run web/ci-prebuild.sh with KHOJ_BOOKS_DEMO=1)" >&2; exit 1; }
exec web/bin/khoj-web -addr 127.0.0.1:8750 -www "$PWD/web/www" -books "$books" -books-state "$tmp/state" \
  -policyd http://127.0.0.1:8730/api/policyd -life-skills "" -a11y "" -classroom "" -apps-dir "$tmp/apps.d" -no-system
