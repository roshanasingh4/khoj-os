#!/bin/sh
# Print the whole labwc patch (the KeyboardMonitor source files plus the small hooks into labwc) as one unified diff.
#   make-patch.sh 0.8.3    for Debian trixie's labwc 0.8.3 (hooks-0.8.3.patch)
#   make-patch.sh master   for labwc's main branch at the commit in pin.env (hooks-master.patch)
# The new files are the same for both; only the hooks differ. Apply the result with `patch -p1` in a labwc tree.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
flavour=${1:?usage: make-patch.sh 0.8.3|master}
hooks=$here/hooks-$flavour.patch
[ -f "$hooks" ] || { echo "no hooks for $flavour" >&2; exit 2; }

new_file() { # <source in this folder> <path in the labwc tree>
  n=$(wc -l < "$1" | tr -d ' ')
  printf -- '--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%s @@\n' "$2" "$n"
  sed 's/^/+/' "$1"
}

cat "$hooks"
new_file "$here/include/a11y-keyboard-monitor.h" include/input/a11y-keyboard-monitor.h
new_file "$here/src/a11y-keyboard-monitor.c" src/input/a11y-keyboard-monitor.c
