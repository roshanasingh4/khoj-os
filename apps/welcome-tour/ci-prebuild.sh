#!/bin/sh
# Welcome tour prebuild (docs/contracts.md: <folder>/ci-prebuild.sh). The tour is static files, so there is nothing
# to build: this checks the rules every khoj-web page must follow, so a bad file fails here and not on a device.
#   - no inline scripts (khoj-web's CSP refuses them) and no remote resources
#   - every file the install copies exists, and the launcher entry is valid JSON
# Run from the repo root. POSIX sh.
set -eu
dir=apps/welcome-tour
[ -d "$dir/www" ] || dir=$(cd "$(dirname "$0")" && pwd)
fail=0
for f in www/index.html www/tour.js www/tour.css www/hook.js www/app.svg launcher/khoj-welcome-tour.json launcher/khoj-welcome-tour.desktop launcher/khoj-welcome-tour.svg launcher/khoj-welcome-tour-open; do
  [ -f "$dir/$f" ] || { echo "missing: $dir/$f" >&2; fail=1; }
done
# <script> tags must have a src (no inline code).
if grep -n '<script' "$dir"/www/*.html | grep -v 'src=' >&2; then echo "inline <script> in $dir/www" >&2; fail=1; fi
if grep -nE '\son[a-z]+="' "$dir"/www/*.html >&2; then echo "inline event handler in $dir/www" >&2; fail=1; fi
# Nothing may load from the internet. Loopback addresses (khoj-tts, the typing trainer) are fine.
if grep -rnoE '(src|href)="https?://[^"]*' "$dir/www" | grep -vE '="https?://(127\.0\.0\.1|localhost)[:/]' | grep -v 'xmlns' >&2; then
  echo "remote resource in $dir/www" >&2; fail=1
fi
if command -v python3 >/dev/null; then
  python3 -c 'import json,sys; json.load(open(sys.argv[1]))' "$dir/launcher/khoj-welcome-tour.json" || fail=1
fi
[ "$fail" = 0 ] || exit 1
echo "welcome tour: $(find "$dir/www" -type f | wc -l | tr -d ' ') files checked"
