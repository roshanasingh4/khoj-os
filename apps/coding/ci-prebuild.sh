#!/bin/sh
# Offline coding prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only), with Go installed.
#   apps/coding/bin/khoj-coding        the static file server (Go, linux/amd64, static)
#   apps/coding/www/vendor/pyodide/    Pyodide core, pinned and checked by sha256 (Python runs in the browser, offline)
#   apps/coding/www/vendor/blockly/    Blockly, pinned and checked by the npm sha512 integrity
set -eu

# Never break the image build: if anything below fails (a download, a checksum), leave offline coding out of the image
# and exit 0 with a warning. KHOJ_STRICT=1 (set by .github/workflows/apps.yml) makes failures fatal instead.
if [ -z "${KHOJ_PREBUILD_INNER:-}" ]; then
  if KHOJ_PREBUILD_INNER=1 sh "$0" "$@"; then exit 0; fi
  rm -rf apps/coding/bin apps/coding/www/vendor
  [ -n "${KHOJ_STRICT:-}" ] && exit 1
  echo "::warning::coding/ci-prebuild.sh failed; offline coding is left out of this image"
  exit 0
fi
HERE=apps/coding

PYODIDE_VERSION=314.0.8
PYODIDE_SHA256=ff3e5f9d9bc8e98ff30b99515535fc24d375994f47a978c61975d653e162ca37
PYODIDE_URL=https://github.com/pyodide/pyodide/releases/download/$PYODIDE_VERSION/pyodide-core-$PYODIDE_VERSION.tar.bz2

BLOCKLY_VERSION=13.5.1
BLOCKLY_SHA512=rZ2ZT2y3D6LUyt2ZdmgWQ95FQBBWPObnl/kyZVT2UPdInc6ZJioyn4+nWbU90fjKCW296Qug5g+GletnvXBavA==
BLOCKLY_URL=https://registry.npmjs.org/blockly/-/blockly-$BLOCKLY_VERSION.tgz

fetch() { curl -fL --retry 5 --retry-delay 5 --connect-timeout 30 -o "$2" "$1"; }

# --- server ------------------------------------------------------------------------------------------------
mkdir -p "$HERE/bin"
(cd "$HERE/server" && go vet ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o ../bin/khoj-coding .)
ls -l "$HERE/bin/khoj-coding"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
VENDOR=$HERE/www/vendor
rm -rf "$VENDOR"
mkdir -p "$VENDOR/pyodide" "$VENDOR/blockly"

# --- Pyodide core ------------------------------------------------------------------------------------------
fetch "$PYODIDE_URL" "$tmp/pyodide.tar.bz2"
echo "$PYODIDE_SHA256  $tmp/pyodide.tar.bz2" | sha256sum -c -
mkdir "$tmp/py"
tar -xjf "$tmp/pyodide.tar.bz2" -C "$tmp/py"
src=$(dirname "$(find "$tmp/py" -name pyodide.mjs | head -1)")
for f in pyodide.mjs pyodide.asm.mjs pyodide.asm.wasm python_stdlib.zip pyodide-lock.json package.json; do
  [ -f "$src/$f" ] || { echo "Pyodide $PYODIDE_VERSION has no $f" >&2; ls -l "$src" >&2; exit 1; }
  cp "$src/$f" "$VENDOR/pyodide/"
done
[ -f "$src/LICENSE" ] && cp "$src/LICENSE" "$VENDOR/pyodide/" || true

# --- Blockly -----------------------------------------------------------------------------------------------
fetch "$BLOCKLY_URL" "$tmp/blockly.tgz"
got=$(openssl dgst -sha512 -binary "$tmp/blockly.tgz" | base64 -w0)
[ "$got" = "$BLOCKLY_SHA512" ] || { echo "Blockly sha512 is $got, expected $BLOCKLY_SHA512" >&2; exit 1; }
mkdir "$tmp/bl"
tar -xzf "$tmp/blockly.tgz" -C "$tmp/bl"
b=$tmp/bl/package
cp "$b/blockly_compressed.js" "$b/blocks_compressed.js" "$b/python_compressed.js" "$b/LICENSE" "$VENDOR/blockly/"
mkdir -p "$VENDOR/blockly/msg"
# Block words in every Khoj OS language Blockly has (docs/i18n.md); the app falls back along the language's chain.
for l in en hi mr bn ta te gu kn; do
  if [ -f "$b/msg/$l.js" ]; then cp "$b/msg/$l.js" "$VENDOR/blockly/msg/"; fi
done
cp -R "$b/media" "$VENDOR/blockly/media"

# The shared string loader (docs/i18n.md), so the app's catalogs load on its own port too.
mkdir -p "$VENDOR/khoj-i18n"
cp web/www/shared/i18n/i18n.js "$VENDOR/khoj-i18n/i18n.js"

printf 'pyodide %s\nblockly %s\n' "$PYODIDE_VERSION" "$BLOCKLY_VERSION" > "$VENDOR/VERSIONS"
du -sh "$VENDOR/pyodide" "$VENDOR/blockly" "$HERE/www"
