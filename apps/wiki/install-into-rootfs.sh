#!/bin/sh
# Installs offline Wikipedia into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/lib/khoj-os/wiki/kiwix-serve, khoj-wiki-start   the server and its start script
#   /usr/share/khoj-os/wiki/*.zim, zims.list             the checked ZIM files
#   /usr/lib/systemd/system/khoj-wiki.service            enabled for multi-user.target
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
install -m 0644 "$HERE/systemd/khoj-wiki.service" "$ROOTDIR/usr/lib/systemd/system/khoj-wiki.service"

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
  systemctl enable khoj-wiki.service
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-wiki.service
else
  install -d "$ROOTDIR/etc/systemd/system/multi-user.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-wiki.service "$ROOTDIR/etc/systemd/system/multi-user.target.wants/khoj-wiki.service"
fi
du -sh "$LIB" "$SHARE"
