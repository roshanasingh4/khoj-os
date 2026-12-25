#!/usr/bin/env bash
# Download the English-medium NCERT textbooks for the given classes from ncert.nic.in into <work>/pdf/<book>/.
# Tries each book's full zip first; if NCERT no longer serves it, falls back to the per-chapter PDFs.
#   fetch_books.sh <work dir> <class> [<class> ...]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
work=$1; shift
mkdir -p "$work/pdf" "$work/zip"
python3 -I -c '
import json, sys
want = {int(c) for c in sys.argv[2:]}
for b in json.load(open(sys.argv[1])):
    if b["cls"] in want: print(b["key"], b["chapters"])
' "$here/catalog.json" "$@" > "$work/want.txt"
echo "books to fetch: $(wc -l < "$work/want.txt")"

fetch() {
  work=$1 k=$2 n=$3
  base=${KHOJ_BOOKS_MIRROR:-https://ncert.nic.in/textbook/pdf}
  base=${base%/}
  d="$work/pdf/$k"
  if [ -f "$d/.done" ]; then echo "have $k"; return 0; fi
  mkdir -p "$d"
  ua="Mozilla/5.0 (X11; Linux x86_64) KhojOS-build"
  z="$work/zip/$k.zip"
  for _ in 1 2 3; do
    if curl -sfL -A "$ua" --retry 3 --connect-timeout 20 --max-time 900 -o "$z.part" "$base/${k}dd.zip" \
       && unzip_pdfs "$z.part" "$d"; then
      rm -f "$z.part"; touch "$d/.done"; echo "zip $k"; return 0
    fi
    [ "$(head -c 2 "$z.part" 2>/dev/null)" = PK ] || break   # not a zip at all: NCERT has no zip for this book
    sleep 5
  done
  rm -f "$z.part"
  got=0
  for i in $(seq 1 "$n"); do
    f=$(printf '%s/%s%02d.pdf' "$d" "$k" "$i")
    [ -s "$f" ] && { got=$((got+1)); continue; }
    curl -sfL -A "$ua" --retry 3 --connect-timeout 20 --max-time 300 -o "$f.part" "$base/$(basename "$f")" || true
    # Written to a temp name and moved into place, so a cancelled job never leaves half a file in the cache.
    if [ "$(head -c 4 "$f.part" 2>/dev/null)" = '%PDF' ]; then mv "$f.part" "$f"; got=$((got+1)); else rm -f "$f.part"; fi
  done
  echo "chapters $k $got/$n"
  [ "$got" -gt 0 ] && touch "$d/.done" || true
}
# Check a zip and extract its PDFs (flat) into a folder, each through a temp name. Python, so unzip isn't needed.
unzip_pdfs() {
  python3 -I - "$1" "$2" <<'PY'
import os, sys, zipfile
z, d = sys.argv[1:3]
try:
    zf = zipfile.ZipFile(z)
    if zf.testzip() is not None:
        sys.exit(1)
except zipfile.BadZipFile:
    sys.exit(1)
for n in zf.namelist():
    b = os.path.basename(n)
    if b.lower().endswith('.pdf') and b and not b.startswith('.'):
        with open(os.path.join(d, b + '.part'), 'wb') as f:
            f.write(zf.read(n))
        os.replace(os.path.join(d, b + '.part'), os.path.join(d, b))
PY
}
export -f fetch unzip_pdfs
xargs -P 12 -L 1 bash -c 'fetch "$0" $1 $2' "$work" < "$work/want.txt"
echo "fetched: $(find "$work/pdf" -name '*.pdf' | wc -l) PDFs, $(du -sh "$work/pdf" | cut -f1)"
