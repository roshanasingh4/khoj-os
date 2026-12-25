#!/usr/bin/env bash
# Runs inside debian:trixie (from ci-prebuild.sh). Builds llama-server three times and checks
# the result: glibc is the only shared library, the AVX build has no AVX2, FMA or F16C code
# in ggml, and the baseline build has no AVX code in ggml.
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
  [avx]="-DGGML_SSE42=ON -DGGML_AVX=ON -DGGML_AVX2=OFF -DGGML_FMA=OFF -DGGML_F16C=OFF -DGGML_BMI2=OFF"
  [baseline]="-DGGML_SSE42=OFF -DGGML_AVX=OFF -DGGML_AVX2=OFF -DGGML_FMA=OFF -DGGML_F16C=OFF -DGGML_BMI2=OFF"
)
for v in avx2 avx baseline; do
  # shellcheck disable=SC2086
  cmake -S /src -B "/build-$v" "${common[@]}" ${isa[$v]} >/dev/null
  cmake --build "/build-$v" --target llama-server -j"$(nproc)" >/dev/null
  bin="/build-$v/bin/llama-server"
  install -m0755 "$bin" "/tutor/bin/llama-server-$v"
  strip "/tutor/bin/llama-server-$v"
  echo "-- llama-server-$v: $(du -h "/tutor/bin/llama-server-$v" | cut -f1)"
  needed=$(readelf -d "$bin" | sed -n 's/.*Shared library: \[\(.*\)\]/\1/p' | sort | tr '\n' ' ')
  echo "   needs: $needed"
  for lib in $needed; do
    case "$lib" in libc.so.6|libm.so.6|ld-linux-x86-64.so.2|libpthread.so.0|libdl.so.2|librt.so.1) ;;
      *) echo "unexpected shared library $lib" >&2; exit 1 ;;
    esac
  done
  echo "   newest glibc symbol: $(objdump -T "$bin" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)"
  # Functions (from the unstripped binary) that use AVX registers, with instruction counts.
  objdump -d --no-show-raw-insn -C "$bin" | awk '/^[0-9a-f]+ <.*>:$/ {fn=$0; sub(/^[0-9a-f]+ </,"",fn); sub(/>:$/,"",fn)} /%[yz]mm/ {n[fn]++} END {for (f in n) print n[f] "\t" f}' | sort -rn > "/tmp/avx-$v.txt"
  echo "   instructions using ymm/zmm: $(awk '{s+=$1} END {print s+0}' "/tmp/avx-$v.txt") in $(wc -l < "/tmp/avx-$v.txt") functions"
  head -n 15 "/tmp/avx-$v.txt" | sed 's/^/     /'
  if [ "$v" = avx ]; then
    # AVX2, FMA and F16C instructions, and 256-bit integer ops (AVX2 only), in ggml/llama functions.
    objdump -d --no-show-raw-insn -C "$bin" | awk '
      /^[0-9a-f]+ <.*>:$/ {fn=$0; sub(/^[0-9a-f]+ </,"",fn); sub(/>:$/,"",fn); next}
      fn !~ /ggml|llama|gguf/ {next}
      /\t(vfn?m(add|sub)|vperm2i128|vpermq|vpermd|vinserti128|vextracti128|vpbroadcast|vp?gather|vpmaskmov|vps[lr]lv|vpsrav|vpblendd|vcvtph2ps|vcvtps2ph)/ {n[fn]++; next}
      /%ymm/ && /\tvp/ && !/\tvp(test|ermil|erm2f128)/ {n[fn]++}
      END {for (f in n) print n[f] "\t" f}' | sort -rn > "/tmp/avx2-in-avx.txt"
    if [ -s /tmp/avx2-in-avx.txt ]; then
      echo "AVX build has AVX2/FMA/F16C code in ggml:" >&2; head /tmp/avx2-in-avx.txt >&2; exit 1
    fi
  fi
  if [ "$v" = baseline ]; then
    # Vendored libraries may carry AVX paths behind runtime CPU checks; ggml and llama code must not.
    if grep -E -i 'ggml|llama|gguf' "/tmp/avx-$v.txt"; then echo "baseline build has AVX code in ggml/llama" >&2; exit 1; fi
  elif [ ! -s "/tmp/avx-$v.txt" ]; then
    echo "avx2 build has no AVX code" >&2; exit 1
  fi
done
chown -R "$OWNER" /tutor/bin
