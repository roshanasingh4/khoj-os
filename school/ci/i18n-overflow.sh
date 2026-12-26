#!/usr/bin/env bash
# The school dashboard in one language, for i18n.yml's overflow pass (GitHub Actions only): the demo school on
# khoj-school, then every page as admin, teacher and head teacher on a phone and a desktop (ci/e2e/shots.mjs with
# SHOTS_PAGES_ONLY=1). Fails on a page wider than the screen, clipped text, a page error, or, once the language has
# translations, a page with no text in its script. Needs bin/khoj-school (ci-prebuild.sh).
#   school/ci/i18n-overflow.sh <locale>
set -euo pipefail
locale=${1:?locale}
cd "$(dirname "$0")/.."
out=$PWD/out/i18n-$locale
rm -rf "$out" && mkdir -p "$out"
work=$(mktemp -d)
port=8753
base=http://127.0.0.1:$port
export KHOJ_DEMO_EMAIL=admin@school.example.org
KHOJ_DEMO_PASSWORD=$(head -c 18 /dev/urandom | base64 | tr -d '/+=')
export KHOJ_DEMO_PASSWORD
./bin/khoj-school -hub -no-mdns -fast-hash -listen 127.0.0.1:$port -base-url "$base" -db "$work/school.db" \
  -mail-dir "$work/mail" -impact-config "$work/impact.json" -demo "$out/demo.json" > "$out/server.log" 2>&1 &
server=$!
trap 'kill $server 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do curl -fsS -o /dev/null "$base/login" && break; sleep 0.2; done
curl -fsS -o /dev/null "$base/login"
(cd ci/e2e && SHOTS_LANGS=$locale SHOTS_PAGES_ONLY=1 node shots.mjs "$out/demo.json" "$out/shots")
grep -qi "panic" "$out/server.log" && { echo "server panicked"; cat "$out/server.log"; exit 1; }
echo "ok: school, $locale: $(find "$out/shots" -name "*.png" | wc -l) pages, no overflow"
