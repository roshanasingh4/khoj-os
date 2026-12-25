#!/usr/bin/env bash
# Install the i18n pieces into the image root ($ROOTDIR) (docs/i18n.md). Writes only under $ROOTDIR/usr; /etc is
# reached through tmpfiles.d.
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
S=$(cd "$(dirname "$0")" && pwd)
R=$(cd "$S/.." && pwd)

# Catalogs for programs that read them from disk (the desktop shell, in C): /usr/share/khoj-os/i18n/<name>/<locale>.json.
# Web screens get theirs with their own files, at the same URL as the screen.
share=$ROOTDIR/usr/share/khoj-os/i18n
install -d "$share/shell"
install -m644 "$R"/desktop/shell/i18n/*.json "$share/shell/"
install -m644 "$R/web/www/shared/i18n/i18n.js" "$share/i18n.js"

# Folder names stay English in every language: the browser saves to ~/Downloads, and xdg-user-dirs never renames it.
install -Dm644 "$S/dist/chromium-policy.json" "$share/chromium-policy.json"
install -Dm644 "$S/dist/user-dirs.conf" "$share/user-dirs.conf"
install -Dm644 /dev/stdin "$ROOTDIR/usr/lib/tmpfiles.d/khoj-i18n.conf" <<'CONF'
# Khoj i18n (docs/i18n.md, "Folder names"): Downloads keeps its English name in every language.
d /etc/khoj/policies/managed 0755 root root -
L+ /etc/khoj/policies/managed/30-khoj-i18n.json - - - - /usr/share/khoj-os/i18n/chromium-policy.json
d /etc/xdg 0755 root root -
L+ /etc/xdg/user-dirs.conf - - - - /usr/share/khoj-os/i18n/user-dirs.conf
CONF
