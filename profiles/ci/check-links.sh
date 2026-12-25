#!/bin/sh
# The government schemes page may link only to official portals: every host must end in .gov.in or .nic.in.
set -eu
cd "$(dirname "$0")/.."
bad=0
hosts=$(grep -ho "https://[^'\" ]*" www/p/schemes.js www/parent/letters.html | sed -E 's#https://([^/]+).*#\1#' | sort -u)
[ -n "$hosts" ] || { echo "no links found"; exit 1; }
for h in $hosts; do
  case "$h" in
    *.gov.in|*.nic.in) echo "ok   $h" ;;
    *) echo "NOT AN OFFICIAL PORTAL: $h"; bad=1 ;;
  esac
done
exit "$bad"
