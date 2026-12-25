#!/bin/sh
# Offline Wikipedia prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only).
#
# 1. Downloads the kiwix-tools static release (pinned version and sha256) into apps/wiki/bin/.
# 2. Downloads the ZIM files of the selected sets from zims.tsv (pinned date and sha256) into apps/wiki/zim/.
# 3. Checks every ZIM is safe to serve (SAFETY below) and writes apps/wiki/zim/zims.list.
#
# Sets: KHOJ_WIKI_SETS is a comma-separated list. Default "default": Hindi Wikipedia mini (about 440 MB).
#   KHOJ_WIKI_SETS=default,english                  adds Simple English Wikipedia without pictures (about 1.1 GB).
#   KHOJ_WIKI_SETS=hindi-pictures,english,schools   Hindi with pictures (replaces mini), Simple English, and the
#                                                   school subject selections (maths, science, geography, history).
# KHOJ_WIKI_CACHE moves the ZIM download folder (for CI caches). Files already there are checked, not downloaded again.
set -eu

# Never break the image build: if anything below fails (a download, a checksum), leave offline Wikipedia out of the image
# and exit 0 with a warning. KHOJ_STRICT=1 (set by .github/workflows/apps.yml) makes failures fatal instead.
if [ -z "${KHOJ_PREBUILD_INNER:-}" ]; then
  if KHOJ_PREBUILD_INNER=1 sh "$0" "$@"; then exit 0; fi
  rm -rf apps/wiki/bin apps/wiki/zim
  [ -n "${KHOJ_STRICT:-}" ] && exit 1
  echo "::warning::wiki/ci-prebuild.sh failed; offline Wikipedia is left out of this image"
  exit 0
fi

HERE=apps/wiki
SETS=${KHOJ_WIKI_SETS:-default}
ZIMDIR=${KHOJ_WIKI_CACHE:-$HERE/zim}

KIWIX_TOOLS_VERSION=3.8.2
KIWIX_TOOLS_SHA256=b0ae98dd344aa0469a15ab42feff6d5aafb79541a82fb4e2647c74b073123815
KIWIX_TOOLS_URL=https://download.kiwix.org/release/kiwix-tools/kiwix-tools_linux-x86_64-$KIWIX_TOOLS_VERSION.tar.gz

ZIM_BASE=https://download.kiwix.org/zim/wikipedia
ZIM_ARCHIVE=https://archive.download.kiwix.org/zim/wikipedia

fetch() { # url out (progress hidden, errors shown)
  curl -fsSL --retry 5 --retry-delay 10 --connect-timeout 30 -C - -o "$2" "$1"
}

check_sha() { # file sha256
  echo "$2  $1" | sha256sum -c --quiet -
}

selected() { # set -> 0 if in SETS
  case ",$SETS," in *",$1,"*) return 0 ;; esac
  return 1
}

# --- kiwix-tools -------------------------------------------------------------------------------------------
mkdir -p "$HERE/bin"
tgz=$HERE/bin/kiwix-tools.tar.gz
if [ ! -x "$HERE/bin/kiwix-serve" ]; then
  fetch "$KIWIX_TOOLS_URL" "$tgz"
  got=$(sha256sum "$tgz" | cut -d' ' -f1)
  if [ "$got" != "$KIWIX_TOOLS_SHA256" ]; then
    echo "kiwix-tools $KIWIX_TOOLS_VERSION: sha256 is $got, expected $KIWIX_TOOLS_SHA256" >&2
    exit 1
  fi
  tar -xzf "$tgz" -C "$HERE/bin" --strip-components=1 --wildcards '*/kiwix-serve' '*/kiwix-manage'
  rm -f "$tgz"
fi
"$HERE/bin/kiwix-serve" --version | head -3

# --- ZIM files ---------------------------------------------------------------------------------------------
mkdir -p "$ZIMDIR"
list=$(mktemp)
grep -v '^#' "$HERE/zims.tsv" | while IFS="$(printf '\t')" read -r set file sha bytes replaced_by; do
  [ -n "$set" ] || continue
  selected "$set" || continue
  if [ "$replaced_by" != "-" ] && selected "$replaced_by"; then
    echo "skip $file (replaced by set $replaced_by)"
    continue
  fi
  # SAFETY 1: only Wikipedia selections in Hindi, English or Simple English, with a dated Kiwix name.
  echo "$file" | grep -Eq '^wikipedia_(hi|en|en-simple)_[a-z0-9-]+_(mini|nopic|maxi)_[0-9]{4}-[0-9]{2}\.zim$' || {
    echo "refusing $file: not an allowed Wikipedia selection" >&2; exit 1; }
  out=$ZIMDIR/$file
  if [ -f "$out" ] && check_sha "$out" "$sha" 2>/dev/null; then
    echo "have $file"
  else
    echo "download $file ($((bytes / 1000000)) MB)"
    fetch "$ZIM_BASE/$file" "$out" || { rm -f "$out"; fetch "$ZIM_ARCHIVE/$file" "$out"; }
    check_sha "$out" "$sha"
  fi
  echo "$file" >> "$list"
done

# SAFETY 2: read each ZIM's own metadata and refuse anything tagged as explicit content.
lib=$(mktemp -d)/library.xml
while read -r file; do
  "$HERE/bin/kiwix-manage" "$lib" add "$ZIMDIR/$file" >/dev/null
done < "$list"
if grep -Eio 'tags="[^"]*(nsfw|adult|porn|explicit|_sexual)[^"]*"' "$lib"; then
  echo "refusing: a ZIM is tagged as explicit content" >&2
  exit 1
fi
grep -Eo '(name|title|language|tags)="[^"]*"' "$lib" | sed 's/^/  /'

sort -u "$list" > "$ZIMDIR/zims.list"
rm -f "$list"
if [ "$ZIMDIR" != "$HERE/zim" ]; then
  mkdir -p "$HERE/zim"
  cp "$ZIMDIR/zims.list" "$HERE/zim/zims.list"
  while read -r file; do ln -sf "$(realpath "$ZIMDIR/$file")" "$HERE/zim/$file"; done < "$ZIMDIR/zims.list"
fi
echo "ZIM files for the image:"
while read -r file; do ls -lhL "$HERE/zim/$file"; done < "$HERE/zim/zims.list"
