#!/usr/bin/env bash
# Install the safety component into the image root ($ROOTDIR). Runs during the image build, after
# safety/ci-prebuild.sh. Writes only under $ROOTDIR/usr (the browser policy reaches /etc through tmpfiles.d).
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
S=$(cd "$(dirname "$0")" && pwd)

# Safety screens, served by khoj-web at /safety/.
www=$ROOTDIR/usr/share/khoj-os/www/safety
mkdir -p "$www"
cp -a "$S/www/." "$www/"
chmod -R a+rX,go-w "$www"

# DNS blocklists for khoj-policyd. They change only with an OS update (OSTree, also from USB or a LAN mirror).
lists=$ROOTDIR/usr/share/khoj/safety/blocklists
if [ -f "$S/dist/blocklists/manifest.json" ]; then
  mkdir -p "$lists"
  cp -a "$S/dist/blocklists/." "$lists/"
  chmod -R a+rX,go-w "$lists"
else
  echo "warning: safety/dist/blocklists is missing; installing without blocklists" >&2
fi

# The browser extension, force-installed from local files by Chromium policy.
ext=$S/dist/extension
if [ -f "$ext/khoj-safety.crx" ]; then
  d=$ROOTDIR/usr/share/khoj/extensions
  install -Dm644 "$ext/khoj-safety.crx" "$d/khoj-safety.crx"
  install -Dm644 "$ext/khoj-safety-updates.xml" "$d/khoj-safety-updates.xml"
  install -Dm644 "$ext/chromium-policy.json" "$ROOTDIR/usr/share/khoj/safety/chromium-policy.json"
  install -Dm644 /dev/stdin "$ROOTDIR/usr/lib/tmpfiles.d/khoj-safety.conf" <<'CONF'
# Khoj Safety browser extension: its Chromium policy file (docs/contracts.md, safety).
d /etc/khoj/policies/managed 0755 root root -
L+ /etc/khoj/policies/managed/20-khoj-safety.json - - - - /usr/share/khoj/safety/chromium-policy.json
CONF
  # Only this policy may set ExtensionSettings, so other components' force-installed extensions are merged in here.
  # The reading layer's contrast extension (apps/reader-mode, docs/contracts.md "Reading layer"): its entry is in the
  # image root when apps/reader-mode installed first, else in its build folder (the component hooks run in folder
  # order, and apps/reader-mode is a nested hook that runs after this one; it installs whenever that folder has both).
  for e in "$ROOTDIR/usr/share/khoj-os/reader-mode/extension/chromium-extension.json" \
    "$S/../apps/reader-mode/dist/extension/chromium-extension.json"; do
    if [ ! -f "$e" ] || [ ! -f "$(dirname "$e")/khoj-a11y.crx" ]; then continue; fi
    pol=$ROOTDIR/usr/share/khoj/safety/chromium-policy.json
    prog=$(cat "$S/merge-policy.py")
    # Python from the build host, else the image's own.
    if command -v python3 >/dev/null; then py=(python3 -I -c "$prog")
    elif [ -x "$ROOTDIR/usr/bin/python3" ]; then py=(chroot "$ROOTDIR" /usr/bin/python3 -I -c "$prog")
    else echo "warning: no python3 to merge $e into the browser policy; the contrast extension is left out" >&2; break; fi
    { cat "$pol"; printf '\0'; cat "$e"; } | "${py[@]}" > "$pol.new"
    mv "$pol.new" "$pol" && chmod 644 "$pol"
    break
  done
else
  echo "warning: safety/dist/extension is missing; installing without the browser extension" >&2
fi

# Licences of the bundled lists.
doc=$ROOTDIR/usr/share/doc/khoj-safety
install -Dm644 "$S/LICENSES.md" "$doc/LICENSES.md"
if [ -f "$lists/manifest.json" ]; then install -Dm644 "$lists/manifest.json" "$doc/blocklist-sources.json"; fi
echo "safety installed: $(du -sh "$ROOTDIR/usr/share/khoj/safety" 2>/dev/null | cut -f1) lists and policy, screens at /safety/"
