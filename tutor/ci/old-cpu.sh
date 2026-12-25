#!/usr/bin/env bash
# Runs a llama-server build on an emulated older CPU (qemu-user, CI only) and asks it for a
# few tokens. This shows that a build has no instructions the CPU lacks: an AVX2 build on
# SandyBridge must die with SIGILL, the AVX build must run there.
# usage: old-cpu.sh BUILD QEMU_CPU ok|sigill
set -uo pipefail
build=$1 cpu=$2 expect=$3
bin=tutor/bin/llama-server-$build
model=tutor/models/Qwen3-0.6B-Q4_K_M.gguf
out=${OUT:-$PWD/tutor-out}
mkdir -p "$out"
sock=$(mktemp -u /tmp/oldcpu.XXXXXX.sock)
log="$out/oldcpu-$build-$cpu.log"
start=$(date +%s)
qemu-x86_64 -cpu "$cpu" "$bin" -m "$model" --host "$sock" -c 256 -np 1 -t 2 \
  --no-webui --offline --no-warmup --cache-ram 0 > "$log" 2>&1 &
pid=$!
ready=0
for _ in $(seq 900); do
  kill -0 "$pid" 2>/dev/null || break
  if curl -fs --unix-socket "$sock" http://llama/health >/dev/null 2>&1; then ready=1; break; fi
  sleep 1
done
result=died
if [ $ready = 1 ]; then
  reply=$(curl -fs --max-time 1200 --unix-socket "$sock" http://llama/completion \
    -d '{"prompt":"Green plants make their food by","n_predict":4,"temperature":0}' || true)
  if jq -e '(.content | length) > 0' >/dev/null 2>&1 <<<"$reply"; then
    result=ok
    echo "reply: $(jq -c '{content, tokens_per_second: .timings.predicted_per_second}' <<<"$reply")"
  fi
fi
kill "$pid" 2>/dev/null
wait "$pid" 2>/dev/null
status=$?
[ $ready = 1 ] || tail -n 5 "$log"
echo "llama-server-$build on emulated $cpu: $result (exit status $status, $(( $(date +%s) - start )) s)"
echo "| $build | $cpu | $result | $status | expected $expect |" >> "$out/oldcpu.md"
case $expect in
  ok) [ $result = ok ] ;;
  sigill) [ $result = died ] && [ $status = 132 ] ;;
esac
