#!/bin/bash
# Builds eSpeak NG as WebAssembly for the reader's offline voice: www/espeak/espeak.{mjs,wasm,data}.
# Only the Hindi and English voices are packed. Runs on the GitHub Actions Ubuntu runner (needs cmake, a C compiler
# and Docker); never on a developer machine. The result is cached in .work/ by eSpeak NG and emsdk version.
set -euo pipefail
HERE=$(cd "$(dirname "$0")/.." && pwd)
WORK=$HERE/.work/espeak
OUT=$HERE/www/espeak
ESPEAK_VERSION=1.52.0
ESPEAK_SHA256=bb4338102ff3b49a81423da8a1a158b420124b055b60fa76cfb4b18677130a23
EMSDK_IMAGE=emscripten/emsdk:4.0.10
CACHE=$WORK/out-$ESPEAK_VERSION-${EMSDK_IMAGE##*:}-$(sha256sum "$HERE/espeak/glue.c" "$0" | sha256sum | cut -c1-12)

log() { echo "== espeak: $*" >&2; }

if [ ! -f "$CACHE/espeak.wasm" ]; then
  mkdir -p "$WORK"
  tarball=$WORK/espeak-ng-$ESPEAK_VERSION.tar.gz
  if [ ! -f "$tarball" ]; then
    log "download eSpeak NG $ESPEAK_VERSION"
    curl -fsSL --retry 3 -o "$tarball.part" "https://github.com/espeak-ng/espeak-ng/archive/refs/tags/$ESPEAK_VERSION.tar.gz"
    mv "$tarball.part" "$tarball"
  fi
  echo "$ESPEAK_SHA256  $tarball" | sha256sum -c -
  src=$WORK/src
  rm -rf "$src" && mkdir -p "$src"
  tar -xzf "$tarball" -C "$src" --strip-components=1

  # 1. Native build: the voice data (phoneme tables, dictionaries) is compiled by the native espeak-ng program.
  log "native build (voice data)"
  cmake -S "$src" -B "$WORK/native" -DCMAKE_BUILD_TYPE=Release -DBUILD_TESTING=OFF \
    -DUSE_MBROLA=OFF -DUSE_LIBSONIC=OFF -DUSE_LIBPCAUDIO=OFF -DUSE_SPEECHPLAYER=OFF -DUSE_ASYNC=OFF >/dev/null
  cmake --build "$WORK/native" -j "$(nproc)" >/dev/null
  data=$WORK/native/espeak-ng-data
  stage=$WORK/stage/espeak-ng-data
  rm -rf "$WORK/stage" && mkdir -p "$stage"
  cp "$data/phondata" "$data/phonindex" "$data/phontab" "$data/intonations" "$data/hi_dict" "$data/en_dict" "$stage/"
  cp -R "$data/lang" "$stage/lang"
  du -sh "$stage" >&2

  # 2. The library and the glue, compiled to WebAssembly with a pinned emsdk image.
  # musl's <wchar.h> (emscripten) declares iswalpha() and friends, which eSpeak NG's compat <wctype.h> has already
  # renamed to its ucd_ functions by macro. Including <wchar.h> before those macros keeps the system declarations.
  compat=$src/src/include/compat/wctype.h
  grep -q '#include_next <wctype.h>' "$compat"
  sed -i 's|^#include_next <wctype.h>|#include_next <wctype.h>\n#include <wchar.h>|' "$compat"
  log "WebAssembly build with $EMSDK_IMAGE"
  mkdir -p "$WORK/emcache" "$CACHE"
  cp "$HERE/espeak/glue.c" "$WORK/glue.c"
  docker run --rm -u "$(id -u):$(id -g)" -e EM_CACHE=/w/emcache -v "$WORK:/w" -w /w "$EMSDK_IMAGE" bash -euc '
    emcmake cmake -S src -B wasm -DCMAKE_BUILD_TYPE=Release -DBUILD_TESTING=OFF -DBUILD_SHARED_LIBS=OFF \
      -DUSE_MBROLA=OFF -DUSE_LIBSONIC=OFF -DUSE_LIBPCAUDIO=OFF -DUSE_SPEECHPLAYER=OFF -DUSE_ASYNC=OFF -DUSE_KLATT=OFF >/dev/null
    cmake --build wasm --target espeak-ng -j "$(nproc)" >/dev/null
    libs=$(find wasm -name "*.a" | sort | tr "\n" " ")
    echo "libraries: $libs"
    mkdir -p out
    emcc -O3 glue.c $libs -I src/src/include -o out/espeak.mjs \
      -sMODULARIZE=1 -sEXPORT_ES6=1 -sENVIRONMENT=worker -sALLOW_MEMORY_GROWTH=1 -sSTACK_SIZE=1048576 \
      -sEXPORTED_FUNCTIONS=_kh_init,_kh_voice,_kh_rate,_kh_synth,_kh_samples,_kh_events,_kh_nevents \
      -sEXPORTED_RUNTIME_METHODS=ccall,HEAP16,HEAP32 \
      --preload-file stage/espeak-ng-data@/espeak-ng-data
  '
  cp "$WORK/out/espeak.mjs" "$WORK/out/espeak.wasm" "$WORK/out/espeak.data" "$CACHE/"
  cp "$src/COPYING" "$CACHE/LICENSE.espeak-ng.txt"
fi

mkdir -p "$OUT"
cp "$CACHE/espeak.mjs" "$CACHE/espeak.wasm" "$CACHE/espeak.data" "$CACHE/LICENSE.espeak-ng.txt" "$OUT/"
cat > "$OUT/SOURCE.txt" <<EOF
eSpeak NG $ESPEAK_VERSION, compiled to WebAssembly for the Khoj OS reader (offline read-aloud voice).
Licence: GNU General Public License, version 3 or later (LICENSE.espeak-ng.txt).
Source: https://github.com/espeak-ng/espeak-ng/archive/refs/tags/$ESPEAK_VERSION.tar.gz (sha256 $ESPEAK_SHA256)
Changed for WebAssembly: src/include/compat/wctype.h includes <wchar.h> before its macros (build-espeak.sh).
Glue code and build script: apps/reader-mode/espeak/ in https://github.com/roshanasingh4/khoj-os
Voices included: Hindi (hi) and English (en). Built with $EMSDK_IMAGE.
EOF
ls -l "$OUT" >&2
