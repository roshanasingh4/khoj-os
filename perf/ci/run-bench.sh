#!/bin/bash
# Boot the PERF TEST image in QEMU/KVM (CI only) as a low-end school PC: 4 GiB of RAM, 2 vCPUs, and a disk throttled
# with a QEMU throttle group (default about 100 MB/s and 400 IOPS, like an old HDD or eMMC; host page cache bypassed).
# Then run bench.mjs and report.py. Results go to perf-out/: raw.json, report.json, summary.md, serial.txt.
# Usage: run-bench.sh <image>   (env: PERF_DISK_BPS, PERF_DISK_IOPS, PERF_CPU_QUOTA as a percent of one core per vCPU)
set -u
IMG=$1
OUT=${OUT:-perf-out}; mkdir -p "$OUT"
HERE=$(cd "$(dirname "$0")" && pwd)
BPS=${PERF_DISK_BPS:-104857600}
IOPS=${PERF_DISK_IOPS:-400}
QUOTA=${PERF_CPU_QUOTA:-}
cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"

run=()
if [ -n "$QUOTA" ]; then
  # Slower CPUs than the runner's: cap the whole VM at QUOTA% of a core per vCPU.
  run=(sudo systemd-run --scope --quiet -p "CPUQuota=$((QUOTA * 2))%" --uid "$(id -u)" --gid "$(id -g)" --)
fi
"${run[@]}" qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 4096 \
  -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
  -drive if=pflash,format=raw,file="$OUT/vars.fd" \
  -object throttle-group,id=slowdisk,x-bps-total="$BPS",x-iops-total="$IOPS" \
  -blockdev driver=file,node-name=disk-file,filename="$IMG",cache.direct=on,cache.no-flush=off \
  -blockdev driver=raw,node-name=disk-raw,file=disk-file \
  -blockdev driver=throttle,node-name=disk,throttle-group=slowdisk,file=disk-raw \
  -device virtio-blk-pci,drive=disk,bootindex=1 \
  -device virtio-vga -display none \
  -serial file:"$OUT/serial.log" -qmp unix:"$OUT/qmp.sock",server,nowait \
  -nic user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:18730-:18730,hostfwd=tcp:127.0.0.1:18731-:18731,hostfwd=tcp:127.0.0.1:19222-:19222,hostfwd=tcp:127.0.0.1:18733-:18733,hostfwd=tcp:127.0.0.1:18798-:18798,hostfwd=tcp:127.0.0.1:18799-:18799 &
QPID=$!
QEMU_START_MS=$(date +%s%3N)
export QEMU_START_MS OUT
export SERIAL="$OUT/serial.log"
shot() {
  printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" \
    | socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
sleep 5
kill -0 $QPID 2>/dev/null || { echo "QEMU did not start"; exit 1; }
node "$HERE/bench.mjs"
# The bench leaves the kiosk on the home screen; this picture has no book content.
shot screen-final
timeout 30 socat -u TCP:127.0.0.1:18799 - > "$OUT/guest-debug.txt" 2>/dev/null || true
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/vars.fd" "$OUT/qmp.sock"
tr -d '\r' < "$OUT/serial.log" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g' > "$OUT/serial.txt" && rm -f "$OUT/serial.log"
echo "----- serial log, last 40 lines"; tail -40 "$OUT/serial.txt"
python3 "$HERE/report.py" "$OUT/raw.json" --out "$OUT" \
  --vm "mem_mib=4096,cpus=2,disk_bps=$BPS,disk_iops=$IOPS,cpu_quota=${QUOTA:-none}" --label "${PERF_LABEL:-}" \
  --components "${PERF_COMPONENTS:-components.txt}" --failed-hooks out/perf-failed-hooks.txt
