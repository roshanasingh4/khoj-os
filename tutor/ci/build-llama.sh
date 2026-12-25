#!/usr/bin/env bash
# Runs inside debian:trixie (from ci-prebuild.sh). Builds llama-server twice and checks
# the result: glibc is the only shared library, and the baseline build has no AVX code.
set -euo pipefail
apt-get update -qq
apt-get install -y -qq --no-install-recommends build-essential cmake git ca-certificates binutils >/dev/null
git clone -q --depth 1 --branch "$TAG" https://github.com/ggml-org/llama.cpp /src
test "$(git -C /src rev-parse HEAD)" = "$COMMIT" || { echo "tag $TAG is not commit $COMMIT" >&2; exit 1; }

common=(
  -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=OFF -DGGML_NATIVE=OFF -DGGML_OPENMP=OFF -DGGML_CCACHE=OFF
  -DGGML_BACKEND_DL=OFF -DGGML_CPU_ALL_VARIANTS=OFF -DGGML_AVX512=OFF -DGGML_AVX_VNNI=OFF
  -DLLAMA_BUILD_TESTS=OFF -DLLAMA_BUILD_EXAMPLES=OFF -DLLAMA_BUILD_TOOLS=ON -DLLAMA_BUILD_SERVER=ON
  -DLLAMA_BUILD_APP=OFF -DLLAMA_BUILD_UI=OFF -DLLAMA_USE_PREBUILT_UI=OFF -DLLAMA_CONNECT=OFF -DLLAMA_OPENSSL=OFF
  "-DCMAKE_EXE_LINKER_FLAGS=-static-libstdc++ -static-libgcc"
)
declare -A isa=(
  [avx2]="-DGGML_SSE42=ON -DGGML_AVX=ON -DGGML_AVX2=ON -DGGML_FMA=ON -DGGML_F16C=ON -DGGML_BMI2=ON"
  [baseline]="-DGGML_SSE42=OFF -DGGML_AVX=OFF -DGGML_AVX2=OFF -DGGML_FMA=OFF -DGGML_F16C=OFF -DGGML_BMI2=OFF"
)
for v in avx2 baseline; do
  # shellcheck disable=SC2086
  cmake -S /src -B "/build-$v" "${common[@]}" ${isa[$v]} >/dev/null
  cmake --build "/build-$v" --target llama-server -j"$(nproc)" >/dev/null
  install -m0755 "/build-$v/bin/llama-server" "/tutor/bin/llama-server-$v"
  strip "/tutor/bin/llama-server-$v"
  echo "-- llama-server-$v: $(du -h "/tutor/bin/llama-server-$v" | cut -f1)"
  needed=$(readelf -d "/tutor/bin/llama-server-$v" | sed -n 's/.*Shared library: \[\(.*\)\]/\1/p' | sort | tr '\n' ' ')
  echo "   needs: $needed"
  for lib in $needed; do
    case "$lib" in libc.so.6|libm.so.6|ld-linux-x86-64.so.2|libpthread.so.0|libdl.so.2|librt.so.1) ;;
      *) echo "unexpected shared library $lib" >&2; exit 1 ;;
    esac
  done
  echo "   newest glibc symbol: $(objdump -T "/tutor/bin/llama-server-$v" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)"
  ymm=$(objdump -d --no-show-raw-insn "/tutor/bin/llama-server-$v" | grep -c '%[yz]mm' || true)
  echo "   instructions using ymm/zmm registers: $ymm"
  if [ "$v" = baseline ] && [ "$ymm" -gt 0 ]; then echo "baseline build has AVX code" >&2; exit 1; fi
  if [ "$v" = avx2 ] && [ "$ymm" -eq 0 ]; then echo "avx2 build has no AVX code" >&2; exit 1; fi
done
chown -R "$OWNER" /tutor/bin
