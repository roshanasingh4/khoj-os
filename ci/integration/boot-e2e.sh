#!/bin/bash
# Boot the TEST image in QEMU/KVM (CI only) with user-net hostfwd to the test forwards (see rootfs-hook/), wait for the
# kiosk, then run the end-to-end checks in e2e/. Results, screenshots and logs go to test-out/e2e/.
set -u
IMG=$1; OUT=test-out/e2e; mkdir -p "$OUT"
HERE=$(cd "$(dirname "$0")" && pwd)
cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"
qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 4 -m 6144 \
  -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd -drive if=pflash,format=raw,file="$OUT/vars.fd" \
  -drive file="$IMG",format=raw,if=virtio -device virtio-vga -display none \
  -serial file:"$OUT/serial.log" -qmp unix:"$OUT/qmp.sock",server,nowait \
  -nic user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:18730-:18730,hostfwd=tcp:127.0.0.1:18731-:18731,hostfwd=tcp:127.0.0.1:19222-:19222,hostfwd=tcp:127.0.0.1:18799-:18799 &
QPID=$!
shot() {
  printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" \
    | socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
has() { grep -qa "$1" "$OUT/serial.log" 2>/dev/null; }
booted=0
for _ in $(seq 1 90); do   # up to 450 s
  sleep 5
  if has "khoj-os: browser running"; then booted=1; break; fi
  has "khoj-os: browser NOT running" && break
  kill -0 $QPID 2>/dev/null || break
done
echo "booted=$booted"
sleep 15; shot qemu-1-after-boot
rc=1
if [ $booted = 1 ]; then
  ( OUT="$PWD/$OUT" node "$HERE/e2e/e2e.mjs" ); rc=$?
  # node writes $OUT/results.json
fi
shot qemu-2-after-e2e
timeout 30 socat -u TCP:127.0.0.1:18799 - > "$OUT/guest-debug.txt" 2>/dev/null || true
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/vars.fd"
tr -d '\r' < "$OUT/serial.log" | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g' > "$OUT/serial.txt"
echo "----- serial log, last 80 lines"; tail -80 "$OUT/serial.txt"
echo "----- guest debug (failed units, khoj units)"; head -60 "$OUT/guest-debug.txt"
[ -f "$OUT/results.json" ] || echo "{\"booted\": $booted, \"checks\": []}" > "$OUT/results.json"
[ $booted = 1 ] || { echo "E2E: the kiosk did not start"; exit 1; }
exit $rc
