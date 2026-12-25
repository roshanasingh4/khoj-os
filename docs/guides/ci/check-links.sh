#!/usr/bin/env bash
# Check the https:// links in the guides. Links between guides are checked by the Go tests (they must name a guide)
# and on the rendered pages by the screenshot job. Government and helpline websites often refuse CI runners, so a
# site that answers 403 or 429 is only a warning; a 404 or a name that does not resolve is an error.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
fail=0
mapfile -t urls < <(grep -ohsE '\]\(https://[^) ]+\)' ./*/*.md | sed -E 's/^\]\((.*)\)$/\1/' | sort -u)
for u in "${urls[@]}"; do
  code=$(curl -sS -o /dev/null -w '%{http_code}' -L --max-time 20 --retry 2 --retry-delay 3 -A 'Mozilla/5.0 (link check)' "$u" 2>/dev/null)
  case $code in
    2?? | 3??) echo "ok    $code $u" ;;
    403 | 429 | 5??) echo "::warning::$u answered $code (sites often refuse CI runners)" ;;
    # Government sites often drop connections from cloud runners: a warning there, an error elsewhere.
    000) case $u in
        https://*.gov.in* | https://*.nic.in*) echo "::warning::$u could not be reached from CI (government sites often refuse runners)" ;;
        *) echo "::error::$u could not be reached (no such name, or no answer)"; fail=1 ;;
      esac ;;
    *) echo "::error::$u answered $code"; fail=1 ;;
  esac
done
echo "${#urls[@]} external links checked"
exit "$fail"
