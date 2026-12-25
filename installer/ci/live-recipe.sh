#!/usr/bin/env bash
# Write installer/live.yaml, the live USB recipe, from the image's own recipes/khoj-os.yaml (never edited), so the
# stick always carries exactly the OS the image build makes. Three changes, each checked:
#   - the stick's root partition is labelled khoj-live, not khoj-root (an installed disk's GRUB looks for khoj-root);
#   - the live kernel command line gets khoj.live (the installer and the in-memory /var start only with it) and
#     khoj.session=kiosk (the installer screens are a kiosk page, even in an image whose default is the desktop);
#   - a last step rewrites the stick's GRUB menu (installer/ci/live-finish.sh).
# The recipe sits one folder below the repo root, like recipes/, so its ../ paths and the component hooks work.
set -euo pipefail
cd "$(dirname "$0")/../.."
src=recipes/khoj-os.yaml
dst=installer/live.yaml
LIVE_ARGS="khoj.live khoj.session=kiosk"
# append-kernel-cmdline is either one quoted line or a folded block (">-"); for a block, the live arguments become
# its last line (folded into the same command line).
sed -e 's/fslabel: khoj-root/fslabel: khoj-live/' \
    -e 's#"out/khoj-os.img"#"out/khoj-os-live.img"#' "$src" |
  awk -v args="$LIVE_ARGS" '
    function ind(s) { match(s, /^[ ]*/); return RLENGTH }
    inblock && (NF == 0 || ind($0) <= keyind) { print pad args; inblock = 0 }
    inblock { pad = substr($0, 1, ind($0)) }
    /^[ ]*append-kernel-cmdline: *[>|]-? *$/ { inblock = 1; keyind = ind($0); print; next }
    /^[ ]*append-kernel-cmdline: *"/ { sub(/" *$/, " " args "\""); print; next }
    { print }
    END { if (inblock) print pad args }' > "$dst"
cat >> "$dst" <<'YAML'

  - action: run
    description: Live USB boot menu (installer/ci/live-finish.sh)
    chroot: false
    script: ../installer/ci/live-finish.sh
YAML
fail=0
check() { if grep -qE -- "$1" "$dst"; then echo "ok: $2"; else echo "live-recipe: $2 not found in $src" >&2; fail=1; fi; }
check 'fslabel: khoj-live' "root partition label"
check '(append-kernel-cmdline: ".* |^[ ]+)khoj\.live khoj\.session=kiosk"?$' "kernel command line"
check 'out/khoj-os-live\.img' "image name"
check 'script: \.\./scripts/install-bootloader\.sh' "bootloader step"
if grep -q 'khoj-root' "$dst"; then echo "live-recipe: khoj-root still in $dst" >&2; fail=1; fi
# The bootloader step must be the image recipe's last action, so live-finish.sh runs right after it.
last=$(grep -E '^  - action:' "$src" | tail -1)
tail5=$(tail -5 "$src")
if [ "$last" != "  - action: run" ] || [[ $tail5 != *install-bootloader.sh* ]]; then
  echo "live-recipe: $src no longer ends with the bootloader step" >&2; fail=1
fi
exit $fail
