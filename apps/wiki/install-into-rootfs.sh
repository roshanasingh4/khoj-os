#!/bin/sh
# Installs offline Wikipedia into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/lib/khoj-os/wiki/kiwix-serve, khoj-wiki-start   the server and its start script
#   /usr/share/khoj-os/wiki/*.zim, zims.list             the checked ZIM files
#   /usr/lib/systemd/system/khoj-wiki.socket             enabled for sockets.target: 127.0.0.1:8734, on first use
#   /usr/lib/systemd/system/khoj-wiki-proxy.service      started by the socket; passes connections to kiwix-serve
#   /usr/lib/systemd/system/khoj-wiki.service            kiwix-serve, started by the proxy, not at boot
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
# Prebuild outputs missing (a failed download): skip, so the image still builds. KHOJ_STRICT=1 makes it fatal.
skip() { echo "apps/wiki: $1; not installed" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; exit 0; }
HERE=$(cd "$(dirname "$0")" && pwd)
LIB=$ROOTDIR/usr/lib/khoj-os/wiki
SHARE=$ROOTDIR/usr/share/khoj-os/wiki

[ -x "$HERE/bin/kiwix-serve" ] || skip "run apps/wiki/ci-prebuild.sh first"
[ -s "$HERE/zim/zims.list" ] || skip "no ZIM files: run apps/wiki/ci-prebuild.sh first"

install -d -m 0755 "$LIB" "$SHARE" "$ROOTDIR/usr/lib/systemd/system"
install -m 0755 "$HERE/bin/kiwix-serve" "$LIB/kiwix-serve"
install -m 0755 "$HERE/khoj-wiki-start" "$LIB/khoj-wiki-start"
for u in khoj-wiki.service khoj-wiki-proxy.service khoj-wiki.socket; do
  install -m 0644 "$HERE/systemd/$u" "$ROOTDIR/usr/lib/systemd/system/$u"
done

# Only ZIM files that are in the manifest and match its sha256 go into the image.
install -m 0644 /dev/null "$SHARE/zims.list"
while read -r file; do
  sha=$(awk -F'\t' -v f="$file" '$2 == f { print $3 }' "$HERE/zims.tsv")
  [ -n "$sha" ] || { echo "refusing $file: not in zims.tsv" >&2; exit 1; }
  echo "$sha  $HERE/zim/$file" | sha256sum -c --quiet -
  # A hard link when on the same filesystem (no extra copy of large files), otherwise a copy.
  rm -f "$SHARE/$file"
  ln "$(realpath "$HERE/zim/$file")" "$SHARE/$file" 2>/dev/null || cp "$HERE/zim/$file" "$SHARE/$file"
  chmod 0644 "$SHARE/$file"
  echo "$file" >> "$SHARE/zims.list"
done < "$HERE/zim/zims.list"

if [ "$ROOTDIR" = / ]; then
  systemctl enable khoj-wiki.socket
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-wiki.socket
else
  install -d "$ROOTDIR/etc/systemd/system/sockets.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-wiki.socket "$ROOTDIR/etc/systemd/system/sockets.target.wants/khoj-wiki.socket"
fi
du -sh "$LIB" "$SHARE"
