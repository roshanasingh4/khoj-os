#!/bin/sh
# Boot the image in QEMU (CI only), wait for the kiosk, save serial log + screenshots. Fails if the kiosk never starts.
set -u
IMG=$1; MODE=$2; OUT=test-out/$MODE; mkdir -p "$OUT"
cp "$IMG" "$OUT/disk.img"   # a throwaway copy, so the two boot modes don't share state
FW=""; [ "$MODE" = uefi ] && FW="-drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd"
qemu-system-x86_64 -enable-kvm -cpu host -smp 2 -m 4096 $FW \
  -drive file="$OUT/disk.img",format=raw,if=virtio -device virtio-vga -display none \
  -serial file:"$OUT/serial.log" -qmp unix:"$OUT/qmp.sock",server,nowait -nic user,model=virtio-net-pci &
QPID=$!
shot() { printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" | socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1; sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"; }
ok=1
for i in $(seq 1 36); do
  sleep 5
  if grep -q "khoj-os: kiosk starting" "$OUT/serial.log" 2>/dev/null; then ok=0; break; fi
done
sleep 25; shot screen-1; sleep 20; shot screen-2
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/disk.img"
tail -60 "$OUT/serial.log"
[ $ok = 0 ] && echo "BOOT TEST $MODE: kiosk started" || { echo "BOOT TEST $MODE: kiosk did not start"; exit 1; }
