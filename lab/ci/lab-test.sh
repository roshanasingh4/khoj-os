#!/usr/bin/env bash
# lab.yml (CI only): boot the lab TEST image (with lab/ci/test-hook and a second deployment from
# second-deployment.sh) in QEMU with KVM and check, on one disk, in order:
#   1. lab mode: after a restart a file the student made in home is gone, "My work" and /etc/fstab are kept,
#      and changes to /etc are undone
#   2. a hard power-off in the middle of disk writes (QMP quit), then a cold start: the system and the kiosk
#      come up, with no filesystem errors
#   3. the GRUB rollback entry (khoj-lab boot-once rollback) starts the previous deployment
#   4. (info) the Khoj recovery entry shows the bilingual recovery console
#   5. (info) a simulated UPS on battery shows a notice; on low battery "Saving your work…" and a clean power-off
# Results: $OUT/results.tsv, serial logs, command logs and screenshots.
# The commands sent to the VM are single-quoted on purpose: they expand inside the VM.
# shellcheck disable=SC2016
set -u
IMG=$(realpath "$1"); OUT=${2:-test-out/lab}
mkdir -p "$OUT"; OUT=$(realpath "$OUT")
PORT=18722
cp /usr/share/OVMF/OVMF_VARS_4M.fd "$OUT/vars.fd"
: > "$OUT/results.tsv"; : > "$OUT/commands.log"
run=0 QPID="" BOOT="" fail=0

check() { # name required(1|0) status(0 = pass) [detail]
  local r=pass; [ "$3" = 0 ] || r=FAIL
  printf '%s\t%s\t%s\t%s\n' "$1" "$2" "$r" "${4:-}" >> "$OUT/results.tsv"
  echo "== $r $([ "$2" = 1 ] || echo '(info) ')$1 ${4:-}"
  if [ "$r" = FAIL ] && [ "$2" = 1 ]; then fail=1; fi
}
start_vm() {
  run=$((run+1)); SER=$OUT/serial-$run.log
  qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 4096 \
    -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
    -drive if=pflash,format=raw,file="$OUT/vars.fd" \
    -drive file="$IMG",format=raw,if=virtio -device virtio-vga -display none \
    -serial file:"$SER" -qmp unix:"$OUT/qmp.sock",server,nowait \
    -nic user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:$PORT-:18722 &
  QPID=$!
  echo "== QEMU run $run (pid $QPID)"
}
is() { if [ "$1" = "$2" ]; then echo 0; else echo 1; fi; }
alive() { [ -n "$QPID" ] && kill -0 "$QPID" 2>/dev/null; }
qmp() { printf '{"execute":"qmp_capabilities"}\n%s\n' "$1" | socat -t 5 - UNIX-CONNECT:"$OUT/qmp.sock" 2>/dev/null; }
shot() {
  qmp "{\"execute\":\"screendump\",\"arguments\":{\"filename\":\"$OUT/$1.ppm\"}}" >/dev/null
  sleep 1; convert "$OUT/$1.ppm" "$OUT/$1.png" 2>/dev/null && rm -f "$OUT/$1.ppm"
}
vm() { # command [seconds]: run as root in the VM, print its output (last line EXIT=<status>)
  local o
  o=$(printf '%s\n' "$1" | timeout "${2:-120}" socat -t "${2:-120}" - TCP:127.0.0.1:$PORT 2>/dev/null)
  printf '$ %s\n%s\n' "$1" "$o" >> "$OUT/commands.log"
  printf '%s\n' "$o"
}
vm_ok() { [[ $(vm "$@") == *EXIT=0* ]]; }
wait_up() { # [boot id to differ from] [seconds]
  local old=${1:-} limit=${2:-600} t=0 id
  while [ $t -lt "$limit" ]; do
    alive || return 1
    id=$(vm 'cat /proc/sys/kernel/random/boot_id' 10 | head -1)
    if [[ $id =~ ^[0-9a-f-]{36}$ ]] && [ "$id" != "$old" ]; then BOOT=$id; return 0; fi
    sleep 5; t=$((t+5))
  done
  return 1
}
restart() { # restart the VM from inside and wait for the next start
  local old=$BOOT
  vm 'systemd-run --on-active=2 systemctl reboot' 20 >/dev/null
  wait_up "$old" 600
}
kiosk_up() {
  vm_ok 'for i in $(seq 90); do pgrep -u student -f /opt/khoj/ >/dev/null && exit 0; sleep 2; done; exit 1' 200
}
deployment() { vm 'cat /usr/share/khoj-lab-ci/deployment 2>/dev/null || echo A' 20 | head -1; }
finish() {
  alive && { kill "$QPID"; wait "$QPID" 2>/dev/null; }
  rm -f "$OUT/vars.fd" "$OUT/qmp.sock"
  echo "----- results"; column -t -s "$(printf '\t')" "$OUT/results.tsv" || cat "$OUT/results.tsv"
  if [ $fail = 0 ]; then echo "LAB TEST: passed"; else echo "LAB TEST: failed"; fi
  exit $fail
}

# ---- first start: deployment B is the default; khoj-lab adds its GRUB entries
start_vm
if ! wait_up "" 600; then check "first start (test channel up)" 1 1; finish; fi
check "first start (test channel up)" 1 0
vm 'ostree admin status; cat /proc/cmdline; khoj-lab status' 60 > "$OUT/start-1.txt"
d=$(deployment); check "the default start is the new deployment (B)" 1 "$(is "$d" B)" "booted $d"
vm_ok 'for i in $(seq 60); do f=/boot/grub/grub.cfg; [ -f $f ] || f=/sysroot/boot/grub/grub.cfg
  grep -q "^menuentry .Khoj recovery. --unrestricted" "$f" && grep -q "khoj_next}\" = \"rollback\"" "$f" && exit 0; sleep 2; done
  cat "$f"; exit 1' 150
check "GRUB has the Khoj recovery entries and the rollback choice" 1 $?
kiosk_up; check "kiosk starts" 0 $?
shot start-1

# ---- 1. lab mode
vm_ok 'khoj-lab mode on && install -d /var/lib/khoj-lab-ci && cp /etc/fstab /var/lib/khoj-lab-ci/fstab.before'
check "lab mode turned on" 1 $?
restart; check "restart with lab mode on" 1 $?
vm_ok 'mountpoint -q "/var/home/student/My work"'; check "lab mode: My work is mounted" 1 $?
vm_ok 'set -e
  runuser -u student -- bash -c "echo virus > /var/home/student/virus.txt; mkdir -p /var/home/student/.config/autostart; echo x > /var/home/student/.config/autostart/bad.desktop"
  runuser -u student -- bash -c "echo keep > \"/var/home/student/My work/keep.txt\"; echo junk > /var/tmp/student-junk"
  echo drift > /etc/khoj-lab-ci-drift; echo changed >> /etc/issue
  if [ -e /etc/issue.net ]; then rm /etc/issue.net; fi
  khoj-lab etc-diff; sync'
check "lab mode: test files written" 1 $?
restart; check "restart (lab mode reset)" 1 $?
vm_ok '[ ! -e /var/home/student/virus.txt ] && [ ! -e /var/home/student/.config/autostart/bad.desktop ]'
check "lab mode wipes a file in home after a restart" 1 $?
vm_ok '[ "$(cat "/var/home/student/My work/keep.txt")" = keep ]'; check "lab mode keeps My work" 1 $?
vm_ok '[ ! -e /var/tmp/student-junk ]'; check "lab mode removes student files elsewhere in /var" 1 $?
vm_ok '[ ! -e /etc/khoj-lab-ci-drift ] && cmp -s /etc/issue /usr/etc/issue && { [ ! -e /usr/etc/issue.net ] || cmp -s /etc/issue.net /usr/etc/issue.net; }'
check "lab mode undoes /etc changes" 1 $?
vm_ok 'cmp -s /etc/fstab /var/lib/khoj-lab-ci/fstab.before && grep -qx LAB_MODE=on /var/lib/khoj-lab/lab.conf'
check "lab mode keeps fstab and its own setting" 1 $?
kiosk_up; check "lab mode: kiosk starts" 1 $?
vm 'journalctl -b -o cat -u khoj-lab-etc.service -u khoj-lab-boot.service' 60 > "$OUT/lab-mode-journal.txt"

# ---- 2. hard power-off in the middle of writes
vm_ok 'systemd-run --unit=khoj-lab-ci-w1 --uid=student bash -c "i=0; while :; do dd if=/dev/urandom of=\"/var/home/student/My work/w\$((i%3)).bin\" bs=1M count=8 conv=fsync status=none; i=\$((i+1)); done"
  systemd-run --unit=khoj-lab-ci-w2 bash -c "while :; do date >> /var/lib/khoj-lab-ci/writes.log; cp /etc/os-release /etc/khoj-lab-ci-tmp; sync -f /var/lib/khoj-lab-ci/writes.log; done"
  sleep 2; systemctl is-active khoj-lab-ci-w1 khoj-lab-ci-w2'
check "power cut: writers running" 1 $?
sleep 6
shot before-power-cut
qmp '{"execute":"quit"}' >/dev/null
for _ in $(seq 30); do alive || break; sleep 1; done
alive && kill -9 "$QPID"; wait "$QPID" 2>/dev/null; QPID=""
check "power cut: QEMU quit mid-write" 1 0
start_vm
wait_up "" 900; check "power cut: the computer starts again" 1 $?
kiosk_up; check "power cut: the kiosk comes up" 1 $?
shot after-power-cut
vm_ok 'dev=$(findmnt -no SOURCE /sysroot | sed "s/\[.*//"); ! dmesg | grep -E "EXT4-fs error|EXT4-fs \(.*\): (error|corrupt)" && ! tune2fs -l "$dev" | grep -q "^FS Error count"'
check "power cut: no filesystem errors" 1 $?
vm_ok '[ "$(cat "/var/home/student/My work/keep.txt")" = keep ] && grep -qx LAB_MODE=on /var/lib/khoj-lab/lab.conf && [ ! -e /etc/khoj-lab-ci-tmp ]'
check "power cut: My work and lab mode intact, /etc reset" 1 $?
vm_ok 'state=$(systemctl is-system-running --wait); echo "$state"; systemctl --failed --no-legend; [ "$state" = running ]' 300
check "power cut: no failed units" 0 $?
vm 'cat /proc/cmdline; journalctl -b -o cat -u systemd-fsck-root.service; dmesg | grep -i "ext4"; khoj-lab status' 60 > "$OUT/after-power-cut.txt"
grep -q 'fsck.repair=yes' "$OUT/after-power-cut.txt"; check "power cut: the kernel arguments have fsck.repair=yes" 0 $?

# ---- 3. rollback
vm_ok 'khoj-lab boot-once rollback'; check "rollback chosen for the next start" 1 $?
restart; check "restart into the rollback entry" 1 $?
d=$(deployment); check "the rollback entry boots the previous deployment (A)" 1 "$(is "$d" A)" "booted $d"
vm 'ostree admin status; cat /proc/cmdline' 30 > "$OUT/rollback.txt"
kiosk_up; check "rollback: kiosk starts" 0 $?

# ---- 4. recovery console (info)
# L1: a PC that was set up (khoj-policyd state on the disk) whose khoj-policyd cannot answer must not take the key
# combination. The console runs on a pseudo terminal, khoj-policyd is masked for this boot only, and Ctrl+K Ctrl+R is
# typed; it must end in the limited menu, never "authorized (pin)".
vm 'made=""; d=/var/lib/khoj-policyd; mkdir -p $d
  if [ ! -e $d/state.json ]; then echo "{}" > $d/state.json; made=1; fi
  systemctl mask --runtime --now khoj-policyd.service >/dev/null 2>&1
  { sleep 3; printf "\013\022"; sleep 165; } | timeout 170 script -qfec /usr/lib/khoj-lab/recovery /dev/null > /run/rec.out 2>&1
  [ -n "$made" ] && rm -f $d/state.json
  systemctl unmask --runtime khoj-policyd.service >/dev/null 2>&1; systemctl start khoj-policyd.service >/dev/null 2>&1
  tr -d "\r" < /run/rec.out | grep -a "recovery:"' 240 > "$OUT/recovery-locked.txt"
if grep -q 'limited menu' "$OUT/recovery-locked.txt" && ! grep -q 'authorized (pin)' "$OUT/recovery-locked.txt"; then ok=0; else ok=1; fi
check "recovery: a set-up PC whose khoj-policyd is stopped does not accept the key combination" 0 $ok

lines=$(wc -l < "$SER")
vm_ok 'khoj-lab boot-once recovery'; check "recovery chosen for the next start" 0 $?
vm 'systemd-run --on-active=2 systemctl reboot' 20 >/dev/null
ok=1
for _ in $(seq 100); do
  if tail -n +"$lines" "$SER" | grep -qa 'khoj-lab: recovery: console on' && tail -n +"$lines" "$SER" | grep -qa 'खोज रिकवरी'; then ok=0; break; fi
  sleep 3
done
check "Khoj recovery shows its console (English and Hindi)" 0 $ok
sleep 5; shot recovery
old=$BOOT; qmp '{"execute":"system_reset"}' >/dev/null
wait_up "$old" 600; check "start after recovery" 1 $?
d=$(deployment); check "the next normal start is the new deployment again (B)" 0 "$(is "$d" B)" "booted $d"

# ---- 5. UPS (info): a simulated UPS from the test hook
vm_ok 'for i in $(seq 30); do [ -f /run/khoj-lab/nut/driver ] && exit 0; sleep 2; done; systemctl status khoj-ups --no-pager; exit 1' 90
check "UPS: Network UPS Tools monitors the (simulated) UPS" 0 $?
vm_ok 'printf "ups.status: OB\nbattery.charge: 40\n" > /run/khoj-lab/nut/test-ups.dev
  for i in $(seq 40); do [ -f /run/khoj-notify/ups-power.json ] && cat /run/khoj-notify/ups-power.json && exit 0; sleep 1; done; exit 1' 90
check "UPS on battery: a notice for the shell" 0 $?
lines=$(wc -l < "$SER")
vm 'printf "ups.status: OB LB\nbattery.charge: 3\n" > /run/khoj-lab/nut/test-ups.dev' 20 >/dev/null
ok=1
for _ in $(seq 60); do alive || { ok=0; break; }; sleep 3; done
if [ $ok = 0 ] && tail -n +"$lines" "$SER" | grep -qa 'notice saving-work'; then ok=0; else ok=1; fi
check "UPS low battery: \"Saving your work…\", then a clean power-off" 0 $ok
finish
