#!/bin/sh
# Boot the image in QEMU (CI only), wait for the kiosk, save serial log + screenshots.
# Passes only if the serial console shows: the kiosk started, `ostree admin status` worked, the computer made its own
# TLS key (khoj-ssl-cert.service) and the browser is running.
set -u
IMG=$1; MODE=$2; OUT=test-out/$MODE; mkdir -p "$OUT"
cp --sparse=always "$IMG" "$OUT/disk.img"   # a throwaway copy, so the two boot modes don't share state
FW=""
if [ "$MODE" = uefi ]; then
  cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"
  FW="-drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd -drive if=pflash,format=raw,file=$OUT/vars.fd"
fi
# $FW is a list of firmware options, split on purpose
# shellcheck disable=SC2086
qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 4096 $FW \
  -drive file="$OUT/disk.img",format=raw,if=virtio -device virtio-vga -display none \
  -serial file:"$OUT/serial.log" -qmp unix:"$OUT/qmp.sock",server,nowait -nic user,model=virtio-net-pci &
QPID=$!
shot() {
  printf '{"execute":"qmp_capabilities"}\n{"execute":"screendump","arguments":{"filename":"%s"}}\n' "$PWD/$OUT/$1.ppm" \
    | socat - UNIX-CONNECT:"$OUT/qmp.sock" >/dev/null 2>&1
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
has() { grep -qa "$1" "$OUT/serial.log" 2>/dev/null; }
n=0
while [ $n -lt 80 ]; do   # up to 400 s
  sleep 5; n=$((n+1))
  [ $n = 1 ] && shot boot-05s; [ $n = 2 ] && shot boot-10s; [ $n = 3 ] && shot boot-15s
  if has "khoj-os: browser running" || has "khoj-os: browser NOT running"; then break; fi
  kill -0 $QPID 2>/dev/null || break
done
sleep 10; shot screen-1; sleep 20; shot screen-2
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
rm -f "$OUT/disk.img" "$OUT/vars.fd"
echo "----- serial log ($MODE), last 150 lines"
tail -150 "$OUT/serial.log" | tr -d '\r' | sed 's/\x1b\[[0-9;?]*[a-zA-Z]//g'
fail=0
# A fresh image starts the first-boot setup (desktop/'s khoj-desktop-setup.service on labwc) when the desktop session is
# in the image, and the kiosk otherwise; either is the session starting.
if has "khoj-os: kiosk starting"; then echo "OK   khoj-os: kiosk starting"
elif has "khoj-os: setup starting"; then echo "OK   khoj-os: setup starting (first-boot setup)"
else echo "MISS khoj-os: kiosk starting or khoj-os: setup starting"; fail=1; fi
for want in "khoj-os: ostree-status ok" "khoj-os: lockdown ok" "khoj-os: tls-key ok" "khoj-os: browser running"; do
  if has "$want"; then echo "OK   $want"; else echo "MISS $want"; fail=1; fi
done
# The key's fingerprint, for the check that two boots of one image made different keys (build.yml, tls-key-unique).
tr -d '\r' < "$OUT/serial.log" | sed -n 's/.*khoj-os: tls-key ok \([0-9A-Fa-f]*\).*/\1/p' | tail -1 > "$OUT/tls-key.txt"
if [ $fail = 0 ]; then echo "BOOT TEST $MODE: passed"; else echo "BOOT TEST $MODE: failed"; exit 1; fi
