#!/bin/sh
# Welcome tour prebuild (docs/contracts.md: <folder>/ci-prebuild.sh). The tour is static files. This
#   - writes www/data/store.json, the optional apps the help hub lists ("More apps"), from store/catalog.json
#     (khoj-web's CSP keeps the page from reading the store's own API on another port)
#   - checks the rules every khoj-web page must follow, so a bad file fails here and not on a device:
#     no inline scripts, no remote resources, every installed file present, valid JSON.
# Run from the repo root. POSIX sh.
set -eu
dir=apps/welcome-tour
[ -d "$dir/www" ] || dir=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$dir/../.." && pwd)
fail=0
for f in www/index.html www/tour.js www/tour.css www/hook.js www/tips.js www/tips.css www/empty.js www/signal.js www/today.js \
         www/news.json www/cards.html www/cards.js www/cards.css www/app.svg www/i18n/en.json www/i18n/hi.json \
         launcher/khoj-welcome-tour.json launcher/khoj-welcome-tour.desktop launcher/khoj-welcome-tour.svg launcher/khoj-welcome-tour-open; do
  [ -f "$dir/$f" ] || { echo "missing: $dir/$f" >&2; fail=1; }
done
# <script> tags must have a src (no inline code).
if grep -n '<script' "$dir"/www/*.html | grep -v 'src=' >&2; then echo "inline <script> in $dir/www" >&2; fail=1; fi
if grep -nE '\son[a-z]+="' "$dir"/www/*.html >&2; then echo "inline event handler in $dir/www" >&2; fail=1; fi
# Nothing may load from the internet. Loopback addresses (khoj-tts, the typing trainer, the store) are fine.
if grep -rnoE '(src|href)="https?://[^"]*' "$dir/www" | grep -vE '="https?://(127\.0\.0\.1|localhost)[:/]' | grep -v 'xmlns' >&2; then
  echo "remote resource in $dir/www" >&2; fail=1
fi
if command -v python3 >/dev/null; then
  python3 - "$dir" "$root/store/catalog.json" <<'PY' || fail=1
import json, os, re, sys
d, cat = sys.argv[1], sys.argv[2]
for f in ['launcher/khoj-welcome-tour.json', 'www/news.json'] + ['www/i18n/' + x for x in os.listdir(os.path.join(d, 'www/i18n'))]:
    json.load(open(os.path.join(d, f), encoding='utf-8'))
# The catalogue has no display names yet; these are the apps' own spellings.
NAMES = {'GeoGebra': 'GeoGebra', 'kbruch': 'KBruch', 'kmplot': 'KmPlot', 'kalgebra': 'KAlgebra', 'kig': 'Kig',
         'gcompris': 'GCompris', 'kgeography': 'KGeography', 'kwordquiz': 'KWordQuiz', 'khangman': 'KHangMan',
         'kanagram': 'Kanagram', 'klettres': 'KLettres', 'Tuxpaint': 'Tux Paint', 'kturtle': 'KTurtle',
         'TurboWarp': 'TurboWarp', 'xournalpp': 'Xournal++', 'ktouch': 'KTouch'}
apps = []
if os.path.exists(cat):
    c = json.load(open(cat, encoding='utf-8'))
    for a in c.get('apps', []):
        if a.get('offline') not in ('yes', True):
            continue
        last = a['id'].split('.')[-1]
        name = a.get('name') or NAMES.get(last) or (last[:1].upper() + last[1:])
        if isinstance(name, dict):
            name = name.get('en') or last
        apps.append({'id': a['id'], 'name': name, 'summary': a.get('summary', {}), 'categories': a.get('categories', []), 'ages': a.get('ages')})
os.makedirs(os.path.join(d, 'www/data'), exist_ok=True)
with open(os.path.join(d, 'www/data/store.json'), 'w', encoding='utf-8') as f:
    json.dump({'apps': apps}, f, ensure_ascii=False, indent=1)
print(f'welcome tour: {len(apps)} optional apps for the help hub')
PY
fi
[ "$fail" = 0 ] || exit 1
echo "welcome tour: $(find "$dir/www" -type f | wc -l | tr -d ' ') files checked"
