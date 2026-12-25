#!/usr/bin/env bash
# Build everything web/ ships, on the GitHub Actions runner (never on a developer machine):
#   - the khoj-web binary            -> web/bin/khoj-web
#   - the books runtime              -> web/dist/books/{models,vendor} (bge-small, transformers.js, pdf.js: open licences)
#   - the NCERT books manifest       -> web/dist/books/books-manifest.json (book codes, file names, sizes, sha256; no content)
#
# NCERT books are copyrighted and may not be redistributed, so images never contain them or anything made from them
# (PDFs, text, index, embeddings). Devices download them from ncert.nic.in and index them themselves ("Get books").
# Run from the repo root. Options (environment), for CI tests only; their outputs must never be uploaded or shipped:
#   KHOJ_BOOKS_DEMO=1         index a small made-up demo book (our own text, not NCERT) so the UI can be tested
#   KHOJ_BOOKS_NCERT_TEST=1   index the NCERT PDFs already in the self-hosted runner's cache ($KHOJ_CACHE/ncert/pdf)
#   KHOJ_BOOKS_CLASSES="6 8"  classes for KHOJ_BOOKS_NCERT_TEST (default 6)
#   KHOJ_BOOKS_WORK=dir       scratch folder (default $KHOJ_CACHE/ncert on the self-hosted runner, else web/.work)
#   KHOJ_BOOKS_REQUIRED=1     fail if a test index could not be built
#   KHOJ_SKIP_BOOKS=1         binary only
set -euo pipefail
cd "$(dirname "$0")/.."
WEB=$PWD/web
OUT=$WEB/dist/books
DEFAULT_WORK=$WEB/.work
if [ -n "${KHOJ_CACHE:-}" ]; then DEFAULT_WORK=$KHOJ_CACHE/ncert; fi
WORK=$(mkdir -p "${KHOJ_BOOKS_WORK:-$DEFAULT_WORK}" && cd "${KHOJ_BOOKS_WORK:-$DEFAULT_WORK}" && pwd)
CLASSES=${KHOJ_BOOKS_CLASSES:-"6"}

# Outputs already here and built from these same sources (e.g. the web-prebuild artifact from the self-hosted runner,
# downloaded by the image workflow): keep them.
STAMP_FILE=$WEB/dist/.prebuilt
stamp() {
  { git -C "$WEB/.." ls-tree -r HEAD -- web/cmd web/internal web/go.mod web/books-pipeline web/ci-prebuild.sh 2>/dev/null || echo nogit
    echo "classes=$CLASSES ncert=${KHOJ_BOOKS_NCERT_TEST:-0} demo=${KHOJ_BOOKS_DEMO:-0}"; } | sha256sum | cut -d' ' -f1
}
if [ "${KHOJ_WEB_REBUILD:-0}" != 1 ] && [ -f "$STAMP_FILE" ] && [ -f "$WEB/bin/khoj-web" ] && [ "$(cat "$STAMP_FILE")" = "$(stamp)" ] \
   && [ "$(cut -d' ' -f1 <<<"$(stamp)")" != "" ] && [ -s "$WEB/dist/books/index/manifest.json" ]; then
  chmod +x "$WEB/bin/khoj-web"
  echo "web: reusing prebuilt outputs ($(grep -o '"cls"' "$WEB/dist/books/index/manifest.json" | wc -l) classes of books)"
  exit 0
fi

# Pinned downloads. Hugging Face files by commit and sha256; npm tarballs by their registry sha512 integrity and
# the files used from them by sha256.
HF_MODEL=Xenova/bge-small-en-v1.5
HF_REV=ea104dacec62c0de699686887e3f920caeb4f3e3
HF_FILES=(
  "config.json fa73f90bf92c8cace1fbcb709626306f2bdbc9ea3e5b5f94b440df9b6aa56350"
  "tokenizer.json d241a60d5e8f04cc1b2b3e9ef7a4921b27bf526d9f6050ab90f9267a1f9e5c66"
  "tokenizer_config.json 9261e7d79b44c8195c1cada2b453e55b00aeb81e907a6664974b4d7776172ab3"
  "special_tokens_map.json b6d346be366a7d1d48332dbc9fdf3bf8960b5d879522b7799ddba59e76237ee3"
  "quantize_config.json 0e60fbafb996a0ff2656cf0e41c13fdf81c8f21faf564840c3b9d478c6e78479"
  "onnx/model_quantized.onnx 6c9c6101a956d62dfb5e7190c538226c0c5bb9cb27b651234b6df063ee7dbfe4"
)
# Full-precision model, used only here to embed the passages (not shipped).
HF_BUILD_ONLY="onnx/model.onnx 828e1496d7fabb79cfa4dcd84fa38625c0d3d21da474a00f08db0f559940cf35"

TJS_VERSION=3.8.1
TJS_INTEGRITY=sha512-tsTk4zVjImqdqjS8/AOZg2yNLd1z9S5v+7oUPpXaasDRwEDhB+xnglK1k5cad26lL5/ZIaeREgWWy0bs9y9pPA==
TJS_FILES=(
  "dist/transformers.min.js aa5002b70e789798da263f5f99c62bd3e8fcd0c119258a493c40c180648365fa"
  "dist/ort-wasm-simd-threaded.jsep.mjs 08fb86ec433c78bfb032c5d84a68b8e8e5a8d81268fa39e24314179a5767a5b9"
  "dist/ort-wasm-simd-threaded.jsep.wasm c46655e8a94afc45338d4cb2b840475f88e5012d524509916e505079c00bfa39"
)
PDFJS_VERSION=4.10.38
PDFJS_INTEGRITY=sha512-/Y3fcFrXEAsMjJXeL9J8+ZG9U01LbuWaYypvDW2ycW1jL269L3js3DVBjDJ0Up9Np1uqDXsDrRihHANhZOlwdQ==

PY_PACKAGES=(pymupdf==1.25.5 numpy==2.2.6 onnxruntime==1.22.0 tokenizers==0.21.1)

log() { printf '\n== %s\n' "$*"; }

sha_ok() { echo "$2  $1" | sha256sum -c --quiet - >/dev/null 2>&1; }

fetch_pinned() { # url dest sha256
  if [ -f "$2" ] && sha_ok "$2" "$3"; then return 0; fi
  mkdir -p "$(dirname "$2")"
  curl -fsSL --retry 4 --retry-delay 5 -o "$2.part" "$1"
  if ! sha_ok "$2.part" "$3"; then
    echo "sha256 mismatch for $1: got $(sha256sum "$2.part" | cut -d' ' -f1), want $3" >&2
    rm -f "$2.part"; exit 1
  fi
  mv "$2.part" "$2"
}

fetch_npm() { # package version integrity dest.tgz
  local name=${1##*/}
  if [ ! -f "$4" ] || [ "sha512-$(openssl dgst -sha512 -binary "$4" | base64 -w0)" != "$3" ]; then
    curl -fsSL --retry 4 --retry-delay 5 -o "$4.part" "https://registry.npmjs.org/$1/-/$name-$2.tgz"
    local got
    got="sha512-$(openssl dgst -sha512 -binary "$4.part" | base64 -w0)"
    if [ "$got" != "$3" ]; then echo "integrity mismatch for $1@$2: $got" >&2; rm -f "$4.part"; exit 1; fi
    mv "$4.part" "$4"
  fi
}

log "khoj-web binary"
(cd "$WEB" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-web ./cmd/khoj-web)
ls -l "$WEB/bin/khoj-web"

rm -rf "$OUT" && mkdir -p "$OUT/vendor" "$OUT/models/bge-small" "$OUT/index" "$OUT/pdf"

log "search model ($HF_MODEL @ $HF_REV)"
MODEL_SRC=$WORK/models/bge-small
for entry in "${HF_FILES[@]}" "$HF_BUILD_ONLY"; do
  # entries are "<file> <sha256>", split on purpose
  # shellcheck disable=SC2086
  set -- $entry
  fetch_pinned "https://huggingface.co/$HF_MODEL/resolve/$HF_REV/$1" "$MODEL_SRC/$1" "$2"
done
for entry in "${HF_FILES[@]}"; do
  # entries are "<file> <sha256>", split on purpose
  # shellcheck disable=SC2086
  set -- $entry
  install -Dm644 "$MODEL_SRC/$1" "$OUT/models/bge-small/$1"
done

log "transformers.js $TJS_VERSION"
fetch_npm @huggingface/transformers "$TJS_VERSION" "$TJS_INTEGRITY" "$WORK/transformers.tgz"
rm -rf "$WORK/tjs" && mkdir -p "$WORK/tjs" && tar -xzf "$WORK/transformers.tgz" -C "$WORK/tjs"
for entry in "${TJS_FILES[@]}"; do
  # entries are "<file> <sha256>", split on purpose
  # shellcheck disable=SC2086
  set -- $entry
  f="$WORK/tjs/package/$1"
  sha_ok "$f" "$2" || { echo "sha256 mismatch for transformers.js $1" >&2; exit 1; }
  install -Dm644 "$f" "$OUT/vendor/$(basename "$1")"
done
install -Dm644 "$WORK/tjs/package/LICENSE" "$OUT/vendor/LICENSE.transformers.txt"

log "pdf.js $PDFJS_VERSION"
fetch_npm pdfjs-dist "$PDFJS_VERSION" "$PDFJS_INTEGRITY" "$WORK/pdfjs.tgz"
rm -rf "$WORK/pdfjs" && mkdir -p "$WORK/pdfjs" && tar -xzf "$WORK/pdfjs.tgz" -C "$WORK/pdfjs"
P=$WORK/pdfjs/package
mkdir -p "$OUT/vendor/pdfjs"
cp "$P/build/pdf.min.mjs" "$P/build/pdf.worker.min.mjs" "$OUT/vendor/pdfjs/"
cp -R "$P/cmaps" "$P/standard_fonts" "$OUT/vendor/pdfjs/"
cp "$P/LICENSE" "$OUT/vendor/pdfjs/LICENSE.txt"
(cd "$OUT/vendor" && sha256sum pdfjs/pdf.min.mjs pdfjs/pdf.worker.min.mjs ./*.js ./*.mjs ./*.wasm)

echo '[]' > "$OUT/index/manifest.json"   # no books in the image; replaced only by the CI test modes below
cp "$WEB/books-pipeline/books-manifest.json" "$OUT/books-manifest.json"
if [ "${KHOJ_BOOKS_DEMO:-0}" != 1 ] && [ "${KHOJ_BOOKS_NCERT_TEST:-0}" != 1 ]; then
  log "no books in the image (devices get them themselves)"
  stamp > "$STAMP_FILE"
  du -sh "$OUT"/* "$OUT"
  exit 0
fi

# No books is not a build failure (the books screen then says they aren't installed), unless KHOJ_BOOKS_REQUIRED=1.
no_books() {
  echo "::warning::$1"
  echo '[]' > "$OUT/index/manifest.json"
  if [ "${KHOJ_BOOKS_REQUIRED:-0}" = 1 ]; then exit 1; fi
  log "continuing without books"; exit 0
}

log "Python tools"
python3 -m venv "$WORK/venv"
"$WORK/venv/bin/pip" install -q --disable-pip-version-check --only-binary=:all: "${PY_PACKAGES[@]}"
PY=$WORK/venv/bin/python
P=$WEB/books-pipeline
CATALOG=$P/catalog.json
CHECK_ARGS=""
if [ "${KHOJ_BOOKS_NCERT_TEST:-0}" = 1 ]; then CHECK_ARGS="--any"; fi   # the runner cache holds only some books

if [ "${KHOJ_BOOKS_DEMO:-0}" = 1 ]; then
  # CI only: a tiny made-up book (our own text, not NCERT) that exercises the whole pipeline and the UI.
  log "demo book (KHOJ_BOOKS_DEMO=1)"
  WORK=$WORK/demo && rm -rf "$WORK" && mkdir -p "$WORK/pdf"   # never touches the cached NCERT PDFs
  "$PY" "$P/make_demo_book.py" "$WORK"
  CATALOG=$WORK/catalog_demo.json
  awk '{print}' <<<"demo1 3" > "$WORK/want.txt"
else
  # CI test only: the runner cache's PDFs (an earlier legitimate download). Nothing is downloaded here.
  log "NCERT test index for classes: $CLASSES (from the runner cache)"
  # shellcheck disable=SC2086
  python3 -I -c '
import json, sys
want = {int(c) for c in sys.argv[2:]}
for b in json.load(open(sys.argv[1])):
    if b["cls"] in want: print(b["key"], b["chapters"])
' "$CATALOG" $CLASSES > "$WORK/want.txt"
  n=$(find "$WORK/pdf" -name '*.pdf' 2>/dev/null | wc -l)
  [ "$n" -gt 0 ] || no_books "no NCERT PDFs in $WORK/pdf"
fi

# A built index for exactly these books, pipeline and model is reused from the cache.
INDEX_KEY=$( { cat "$P"/*.py "$CATALOG"; cat "$WORK/want.txt"; echo "$HF_REV"; find "$WORK/pdf" -name '*.pdf' -printf '%P %s\n' | sort; } | sha256sum | cut -c1-16)
INDEX_CACHE=$WORK/built/$INDEX_KEY
if [ -f "$INDEX_CACHE/index/manifest.json" ]; then
  log "reusing the built index $INDEX_KEY"
  cp -a "$INDEX_CACHE/index/." "$OUT/index/"
  cp -a "$INDEX_CACHE/pdf/." "$OUT/pdf/"
  "$PY" "$P/check_index.py" "$OUT" ${CHECK_ARGS:+"$CHECK_ARGS"}
  stamp > "$STAMP_FILE"
  du -sh "$OUT"/* "$OUT"
  exit 0
fi

log "extract, split and index"
rm -f "$WORK/sel/pages.jsonl" "$WORK/sel/chunks.jsonl"
# Only the books asked for, even if the cache holds more.
want=$(awk '{print $1}' "$WORK/want.txt")
mkdir -p "$WORK/sel" && rm -rf "$WORK/sel/pdf" && mkdir -p "$WORK/sel/pdf"
for k in $want; do
  if [ -d "$WORK/pdf/$k" ]; then ln -s "$WORK/pdf/$k" "$WORK/sel/pdf/$k"; fi
done
"$PY" "$P/extract.py" "$CATALOG" "$WORK/sel"
"$PY" "$P/chunk.py" "$WORK/sel"
[ -s "$WORK/sel/chunks.jsonl" ] || no_books "no text could be read from the downloaded books"
"$PY" "$P/build_index.py" "$WORK/sel" "$MODEL_SRC" "$OUT"
"$PY" "$P/set_examples.py" "$OUT/index/manifest.json"

log "book pages (PDFs of the indexed chapters)"
"$PY" - "$WORK/sel" "$OUT" <<'PYEOF'
import json, os, shutil, sys
work, out = sys.argv[1:3]
files = sorted({(c['book'], c['file']) for c in map(json.loads, open(os.path.join(work, 'chunks.jsonl')))})
for book, f in files:
    shutil.copyfile(os.path.join(work, 'pdf', book, f + '.pdf'), os.path.join(out, 'pdf', f + '.pdf'))
print(len(files), 'chapter PDFs')
PYEOF

log "check"
"$PY" "$P/check_index.py" "$OUT" ${CHECK_ARGS:+"$CHECK_ARGS"}
if [ "${KHOJ_BOOKS_DEMO:-0}" != 1 ]; then   # cached on the runner only
  rm -rf "$INDEX_CACHE.part" && mkdir -p "$INDEX_CACHE.part"
  cp -a "$OUT/index" "$OUT/pdf" "$INDEX_CACHE.part/"
  rm -rf "$INDEX_CACHE" && mv "$INDEX_CACHE.part" "$INDEX_CACHE"
fi
stamp > "$STAMP_FILE"
du -sh "$OUT"/* "$OUT"
