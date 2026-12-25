#!/usr/bin/env bash
# Builds the tutor's outputs into tutor/bin/ and tutor/models/ (GitHub Actions only):
#   bin/khoj-tutor              Go service (CGO_ENABLED=0, static)
#   bin/llama-server-avx2       llama.cpp at the tag pinned in models.json, AVX/AVX2/FMA/F16C/BMI2
#   bin/llama-server-avx        AVX and SSE4.2 only (no AVX2/FMA/F16C), for 2011-2013 PCs such as Sandy Bridge
#   bin/llama-server-baseline   the same with no SIMD beyond x86-64 SSE2, for older school PCs
#   models/*.gguf               downloaded from Hugging Face at the pinned revision, sha256 checked
#
# llama-server is built in a debian:trixie container (the image's own base), with
# GGML_NATIVE=OFF, libstdc++ and libgcc linked statically and OpenMP off. Its only runtime
# dependency is glibc (libc.so.6, libm.so.6, ld-linux-x86-64.so.2), checked below.
#
# Environment:
#   KHOJ_TUTOR_MODELS   model ids to download, space separated, or "all" (default all)
#   KHOJ_TUTOR_STRICT   1: fail on any error. Otherwise (the image build) a failed llama.cpp
#                       build or download is a warning, and install-into-rootfs.sh skips the tutor.
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_TUTOR_STRICT:-0}"
WANT="${KHOJ_TUTOR_MODELS:-all}"
mkdir -p bin models

warn_or_die() {
  if [ "$STRICT" = 1 ]; then echo "error: $*" >&2; exit 1; fi
  echo "::warning::khoj-tutor: $* (the image will be built without the tutor)"
}

echo "== khoj-tutor (Go)"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.version=$(git rev-parse --short HEAD 2>/dev/null || echo dev)" \
  -o bin/khoj-tutor ./cmd/khoj-tutor || { rm -f bin/khoj-tutor; warn_or_die "Go build failed"; }

TAG=$(jq -r .llama_cpp.tag models.json)
COMMIT=$(jq -r .llama_cpp.commit models.json)
STAMP="$TAG $COMMIT $(sha256sum ci/build-llama.sh | cut -c1-16)"
if [ -x bin/llama-server-avx2 ] && [ -x bin/llama-server-avx ] && [ -x bin/llama-server-baseline ] && [ "$(cat bin/llama.stamp 2>/dev/null)" = "$STAMP" ]; then
  echo "== llama.cpp $TAG already built"
else
  echo "== llama.cpp $TAG ($COMMIT), in debian:trixie"
  rm -f bin/llama-server-avx2 bin/llama-server-avx bin/llama-server-baseline bin/llama.stamp
  if docker run --rm -v "$PWD:/tutor" -e TAG="$TAG" -e COMMIT="$COMMIT" -e OWNER="$(id -u):$(id -g)" \
      debian:trixie bash /tutor/ci/build-llama.sh; then
    echo "$STAMP" > bin/llama.stamp
  else
    warn_or_die "llama.cpp build failed"
  fi
fi

echo "== models"
: > models/SHA256SUMS
for id in $(jq -r '.models[].id' models.json); do
  if [ "$WANT" != all ] && ! grep -qw -- "$id" <<<"$WANT"; then continue; fi
  read -r repo rev file sha < <(jq -r --arg id "$id" '.models[] | select(.id==$id) | "\(.repo) \(.revision) \(.file) \(.sha256)"' models.json)
  if [ -f "models/$file" ] && echo "$sha  models/$file" | sha256sum -c --quiet 2>/dev/null; then
    echo "$id: models/$file ok"; echo "$sha  $file" >> models/SHA256SUMS; continue
  fi
  url="https://huggingface.co/$repo/resolve/$rev/$file"
  echo "$id: $url"
  if curl -fL --retry 5 --retry-delay 5 -sS -o "models/$file.part" "$url" &&
     echo "$sha  models/$file.part" | sha256sum -c --quiet; then
    mv "models/$file.part" "models/$file"
    echo "$sha  $file" >> models/SHA256SUMS
  else
    rm -f "models/$file.part"
    warn_or_die "download or sha256 check failed for $id"
  fi
done
ls -l bin models
