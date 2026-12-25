#!/bin/sh
# Reading coach prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only), with Go and a C compiler.
#   apps/reading-coach/bin/khoj-reading     the server (Go with cgo, linux/amd64), linked to libvosk.so ($ORIGIN)
#   apps/reading-coach/bin/libvosk.so       Vosk (Kaldi), Apache-2.0
#   apps/reading-coach/models/<lang>/       the models the image ships: model.json and model/ (models.tsv, use=ship)
#   apps/reading-coach/.work/eval/<name>/   the models CI only compares (use=eval), in the same layout
# Every download is pinned by sha256 in models.tsv. KHOJ_CACHE (the self-hosted runner) keeps them in
# $KHOJ_CACHE/models/vosk/<sha256>-<file>; elsewhere they are kept in apps/reading-coach/.work/dl/ (cacheable).
# KHOJ_READING_EVAL=1 also fetches the use=eval rows. KHOJ_READING_FETCH_ONLY=1 only fills the download cache.
set -eu

# Never break the image build: if anything fails, leave the app out and exit 0 with a warning.
# KHOJ_STRICT=1 (set by .github/workflows/reading-coach.yml) makes failures fatal instead.
if [ -z "${KHOJ_PREBUILD_INNER:-}" ]; then
  if KHOJ_PREBUILD_INNER=1 sh "$0" "$@"; then exit 0; fi
  rm -rf apps/reading-coach/bin apps/reading-coach/models
  [ -n "${KHOJ_STRICT:-}" ] && exit 1
  echo "::warning::reading-coach/ci-prebuild.sh failed; the reading coach is left out of this image"
  exit 0
fi
HERE=apps/reading-coach
WORK=$HERE/.work
if [ -n "${KHOJ_CACHE:-}" ] && [ -d "$KHOJ_CACHE" ]; then DL=$KHOJ_CACHE/models/vosk; else DL=$WORK/dl; fi
mkdir -p "$DL" "$WORK/unpacked" "$HERE/bin"
UNPINNED=0000000000000000000000000000000000000000000000000000000000000000
rm -f "$WORK/unpinned"

# fetch <url> <sha256> <bytes>: prints the path of the checked download.
fetch() {
  f=$DL/$2-$(basename "$1")
  if [ -f "$f" ] && echo "$2  $f" | sha256sum -c --quiet - >/dev/null 2>&1; then echo "$f"; return 0; fi
  tmp=$(mktemp "$DL/.part.XXXXXX")
  echo "downloading $1 ($3 bytes)" >&2
  curl -fsSL --retry 4 --retry-delay 5 --connect-timeout 30 --max-time 1800 -o "$tmp" "$1"
  got=$(sha256sum "$tmp" | cut -d' ' -f1)
  if [ "$2" = "$UNPINNED" ]; then
    # A new row: report the hash to pin, use the file for this run, and fail at the end.
    echo "::error::models.tsv: pin $(basename "$1") as $got ($(wc -c < "$tmp") bytes)" >&2
    echo "$1 $got" >> "$WORK/unpinned"
    mv "$tmp" "$DL/unpinned-$got-$(basename "$1")"
    echo "$DL/unpinned-$got-$(basename "$1")"
    return 0
  fi
  if [ "$got" != "$2" ]; then
    rm -f "$tmp"
    echo "::error::$1: sha256 $got, models.tsv pins $2" >&2
    return 1
  fi
  chmod 0644 "$tmp" && mv "$tmp" "$f"
  echo "$f"
}

# unpack <zip> <name>: prints the folder that holds the unpacked files.
unpack() {
  d=$WORK/unpacked/$2
  if [ ! -f "$d/.done" ]; then
    rm -rf "$d" "$d.tmp"
    # Unzip; archives hold one top folder, so use what is inside it.
    python3 -I - "$1" "$d.tmp" "$d" <<'PY'
import os, sys, zipfile
zipfile.ZipFile(sys.argv[1]).extractall(sys.argv[2])
top = os.listdir(sys.argv[2])
if len(top) == 1 and os.path.isdir(os.path.join(sys.argv[2], top[0])):
    os.rename(os.path.join(sys.argv[2], top[0]), sys.argv[3])
    os.rmdir(sys.argv[2])
else:
    os.rename(sys.argv[2], sys.argv[3])
PY
    touch "$d/.done"
  fi
  echo "$d"
}

# place <dir> <lang> <name> <licence> <quality> <unpacked>: a model in the server's layout.
place() {
  rm -rf "${1:?}/${2:?}" && mkdir -p "$1/$2"
  for f in graph/HCLr.fst graph/Gr.fst am/final.mdl; do
    [ -f "$6/$f" ] || { echo "::error::$3 has no $f: runtime grammars need the lookahead graph" >&2; return 1; }
  done
  cp -R "$6" "$1/$2/model" && rm -f "$1/$2/model/.done"
  printf '{"lang":"%s","engine":"vosk","name":"%s","licence":"%s","quality":"%s"}\n' "$2" "$3" "$4" "$5" > "$1/$2/model.json"
}

rm -rf "$HERE/models" "$WORK/eval"
grep -v '^#' "$HERE/models.tsv" | while IFS="$(printf '\t')" read -r lang use name url sha bytes licence quality; do
  [ -n "$lang" ] || continue
  if [ "$use" = eval ] && [ -z "${KHOJ_READING_EVAL:-}" ]; then continue; fi
  zip=$(fetch "$url" "$sha" "$bytes")
  [ -z "${KHOJ_READING_FETCH_ONLY:-}" ] || continue
  dir=$(unpack "$zip" "$name")
  case "$lang:$use" in
    lib:*) ln -sfn "$(cd "$dir" && pwd)" "$WORK/vosk" ;;
    *:ship) place "$HERE/models" "$lang" "$name" "$licence" "$quality" "$dir"
            mkdir -p "$WORK/eval/$name" && place "$WORK/eval/$name" "$lang" "$name" "$licence" "$quality" "$dir" ;;
    *:eval) mkdir -p "$WORK/eval/$name" && place "$WORK/eval/$name" "$lang" "$name" "$licence" "$quality" "$dir" ;;
  esac
done

if [ -n "${KHOJ_READING_FETCH_ONLY:-}" ]; then ls -l "$DL"; [ ! -f "$WORK/unpinned" ]; exit; fi
VOSK=$(cd "$WORK/vosk" && pwd)
[ -f "$VOSK/libvosk.so" ] && [ -f "$VOSK/vosk_api.h" ] || { echo "::error::no libvosk.so or vosk_api.h in $VOSK"; exit 1; }
cp "$VOSK/libvosk.so" "$HERE/bin/libvosk.so"
(cd "$HERE/server" && go vet ./... &&
  CGO_ENABLED=1 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-I$VOSK" CGO_LDFLAGS="-L$VOSK -Wl,-rpath,\$ORIGIN" \
  go vet -tags vosk ./... &&
  CGO_ENABLED=1 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-I$VOSK" CGO_LDFLAGS="-L$VOSK -Wl,-rpath,\$ORIGIN" \
  go build -tags vosk -trimpath -ldflags='-s -w' -o ../bin/khoj-reading .)
ls -l "$HERE/bin"
for m in "$HERE"/models/*/model.json; do [ -f "$m" ] && echo "model: $(basename "$(dirname "$m")")"; done
du -sh "$HERE/models" "$HERE/www" "$HERE/content" 2>/dev/null || true
# Unpinned rows fail the prebuild (after building, so one CI run reports every hash), unless the run allows them.
if [ -f "$WORK/unpinned" ]; then
  echo "::error::unpinned downloads in models.tsv:"; cat "$WORK/unpinned"
  [ -n "${KHOJ_READING_ALLOW_UNPINNED:-}" ] || exit 1
fi
