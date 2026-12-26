#!/usr/bin/env bash
# lab.yml (CI only): boot the lab TEST image (with lab/ci/test-hook and a second deployment from
# second-deployment.sh) in QEMU with KVM and check, on one disk, in order:
#   1. lab mode: after a restart a file the student made in home is gone, "My work" and /etc/fstab are kept,
#      and changes to /etc are undone
#   2. a hard power-off in the middle of disk writes (QMP quit), then a cold start: the system and the kiosk
#      come up, with no filesystem errors
#   3. the GRUB rollback entry (khoj-lab boot-once rollback) starts the previous deployment
#   4. (info) the Khoj recovery entry shows the bilingual recovery console
#   5. security review L1-L3 (needs KHOJ_LAB_TEST_GNUPG from test-keys.sh): Khoj recovery on a set-up PC whose
#      khoj-policyd is stopped refuses the key combination and checks the PIN against the disk; the network install
#      refuses an unsigned repo; the USB re-image refuses unsigned, untrusted and changed images and writes a
#      signed one
#   6. (info) a simulated UPS on battery shows a notice; on low battery "Saving your work…" and a clean power-off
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

# ---- fixtures for the security checks (section 5): a USB stick with re-image variants, a spare internal disk, an
# unsigned update repo served to the VM (QEMU's 10.0.2.2 is this runner), and a guardian PIN hash.
FX=$OUT/fixtures EXTRA=() PINHASH="" IMGSUM="" HTTP_PID=""
export MTOOLS_SKIP_CHECK=1
make_fixtures() {
  local G=${KHOJ_LAB_TEST_GNUPG:-} v
  if [ -z "$G" ] || [ ! -d "$G/trusted" ]; then echo "== no KHOJ_LAB_TEST_GNUPG: security fixtures skipped"; return 1; fi
  rm -rf "$FX"; mkdir -p "$FX"/variants/{a,b,c,d} "$FX/lan/khoj-update" "$FX/tree/usr/share"
  truncate -s 4M "$FX/khoj-os-test.img"
  sgdisk -n 1:2048:0 -t 1:8300 "$FX/khoj-os-test.img" >/dev/null || return 1
  IMGSUM=$(sha256sum < "$FX/khoj-os-test.img" | cut -d' ' -f1)
  for v in a b c d; do
    cp "$FX/khoj-os-test.img" "$FX/variants/$v/"
    (cd "$FX/variants/$v" && sha256sum khoj-os-test.img > SHA256SUMS)
  done
  sig() { GNUPGHOME=$G/$1 gpg --batch --yes --armor --detach-sign -o "$FX/variants/$2/SHA256SUMS.asc" "$FX/variants/$2/SHA256SUMS"; }
  sig untrusted b                     # b: signed by a key the image does not trust
  sig trusted c                       # c: signed, but the image changed afterwards
  printf x | dd of="$FX/variants/c/khoj-os-test.img" bs=1 seek=100000 conv=notrunc 2>/dev/null
  sig trusted d                       # d: signed and unchanged: the one that is written
  truncate -s 96M "$FX/stick.img"; mkfs.vfat -n KHOJSTICK "$FX/stick.img" >/dev/null || return 1
  truncate -s 64M "$FX/spare.img"
  # An unsigned "newer version" on the channel khoj-update follows.
  echo lan-test > "$FX/tree/usr/share/khoj-lan-test"
  ostree init --repo="$FX/lan/khoj-update/repo" --mode=archive &&
    ostree commit --repo="$FX/lan/khoj-update/repo" --branch=khoj-os/amd64/stable --tree=dir="$FX/tree" \
      --add-metadata-string=version=99.0 -s "unsigned lan test" >/dev/null &&
    ostree summary --repo="$FX/lan/khoj-update/repo" -u || return 1
  python3 -m http.server 8750 --bind 127.0.0.1 --directory "$FX/lan" > "$OUT/lan-http.log" 2>&1 &
  HTTP_PID=$!
  PINHASH=$(python3 -c 'import base64, hashlib
s = b"0123456789abcdef"
e = lambda b: base64.urlsafe_b64encode(b).rstrip(b"=").decode()
print("pbkdf2-sha256$1000$" + e(s) + "$" + e(hashlib.pbkdf2_hmac("sha256", b"4826", s, 1000, 32)))')
  # shellcheck disable=SC2054 # QEMU options contain commas
  EXTRA=(-device qemu-xhci,id=xhci -drive if=none,id=stick,format=raw,file.locking=off,file="$FX/stick.img"
         -device usb-storage,bus=xhci.0,drive=stick -drive file="$FX/spare.img",format=raw,if=virtio)
}
make_fixtures || { EXTRA=(); PINHASH=""; }

check() { # name required(1|0) status(0 = pass) [detail]
  local r=pass; [ "$3" = 0 ] || r=FAIL
  printf '%s\t%s\t%s\t%s\n' "$1" "$2" "$r" "${4:-}" >> "$OUT/results.tsv"
  echo "== $r $([ "$2" = 1 ] || echo '(info) ')$1 ${4:-}"
  if [ "$r" = FAIL ] && [ "$2" = 1 ]; then fail=1; fi
}
start_vm() {
  run=$((run+1)); SER=$OUT/serial-$run.log
  SER_MARK=0
  qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 4096 \
    -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
    -drive if=pflash,format=raw,file="$OUT/vars.fd" \
    -drive file="$IMG",format=raw,if=virtio -device virtio-vga -display none \
    -serial file:"$SER" -qmp unix:"$OUT/qmp.sock",server,nowait \
    -nic user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:$PORT-:18722 "${EXTRA[@]}" &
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
# A start must never stop at the GRUB menu (a school PC has to start on its own). If one does, the test notes it,
# presses Enter once so the rest of the checks still run, and fails "no start stopped at the GRUB menu" at the end.
GRUB_STALLS=0 SER_MARK=0
wait_up() { # [boot id to differ from] [seconds]
  local old=${1:-} limit=${2:-600} t=0 id nudged=""
  while [ $t -lt "$limit" ]; do
    alive || return 1
    if [ -z "$nudged" ] && [ $t -ge 90 ] &&
       tail -c +"$((SER_MARK + 1))" "$SER" 2>/dev/null | grep -aq 'Press enter to boot the selected OS'; then
      nudged=1; GRUB_STALLS=$((GRUB_STALLS + 1))
      echo "== the GRUB menu is waiting (start $GRUB_STALLS that stopped); pressing Enter"
      shot "grub-stall-$GRUB_STALLS"
      qmp '{"execute":"send-key","arguments":{"keys":[{"type":"qcode","data":"ret"}]}}' >/dev/null
    fi
    id=$(vm 'cat /proc/sys/kernel/random/boot_id' 10 | head -1)
    if [[ $id =~ ^[0-9a-f-]{36}$ ]] && [ "$id" != "$old" ]; then
      BOOT=$id
      if [ -n "$nudged" ]; then
        vm 'f=/boot/grub; [ -f $f/grub.cfg ] || f=/sysroot/boot/grub; cat $f/grub.cfg; echo "--- grubenv"; cat $f/grubenv
  echo "--- ESP"; find /boot/efi/EFI -maxdepth 2 2>/dev/null; cat /boot/efi/EFI/debian/grub.cfg 2>/dev/null' 30 \
          > "$OUT/grub-stall-$GRUB_STALLS.txt"
      fi
      return 0
    fi
    sleep 5; t=$((t+5))
  done
  return 1
}
restart() { # restart the VM from inside and wait for the next start
  local old=$BOOT
  SER_MARK=$(wc -c < "$SER")
  vm 'systemd-run --on-active=2 systemctl reboot' 20 >/dev/null
  wait_up "$old" 600
}
kiosk_up() {
  vm_ok 'for i in $(seq 90); do pgrep -u student -f /opt/khoj/ >/dev/null && exit 0; sleep 2; done; exit 1' 200
}
deployment() { vm 'cat /usr/share/khoj-lab-ci/deployment 2>/dev/null || echo A' 20 | head -1; }
finish() {
  alive && { kill "$QPID"; wait "$QPID" 2>/dev/null; }
  if [ -n "$HTTP_PID" ]; then kill "$HTTP_PID" 2>/dev/null; fi
  rm -rf "$OUT/vars.fd" "$OUT/qmp.sock" "$FX"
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
vm 'journalctl -b --no-pager | grep -i "ordering cycle" | head; systemctl --failed --no-legend | grep khoj-lab' 30 > "$OUT/boot-units.txt"
if grep -qi 'ordering cycle\|khoj-lab' "$OUT/boot-units.txt"; then ok=1; else ok=0; fi
check "first start: no ordering cycle and no failed khoj-lab unit" 1 $ok
kiosk_up; check "kiosk starts" 0 $?
shot start-1

# ---- 1. lab mode
vm_ok 'khoj-lab mode on && install -d /var/lib/khoj-lab-ci && cp /etc/fstab /var/lib/khoj-lab-ci/fstab.before'
check "lab mode turned on" 1 $?
restart; check "restart with lab mode on" 1 $?
# khoj-lab-grub: quick (no waits; a stamp skips the work when nothing changed) and not on the way to the kiosk.
vm 'for i in $(seq 60); do systemctl is-active -q khoj-lab-grub.service && break; sleep 2; done
  s=$(systemctl show -p ExecMainStartTimestampMonotonic --value khoj-lab-grub.service)
  e=$(systemctl show -p ExecMainExitTimestampMonotonic --value khoj-lab-grub.service)
  echo "grub-ms=$(( (e - s) / 1000 ))"
  journalctl -b -u khoj-lab-grub.service -o cat --no-pager | tail -5
  systemd-analyze critical-chain khoj-kiosk.service 2>/dev/null | grep -c khoj-lab-grub | sed "s/^/on-kiosk-path=/"' 150 > "$OUT/grub-timing.txt"
ms=$(sed -n 's/^grub-ms=//p' "$OUT/grub-timing.txt" | head -1)
# (Until khoj-grub-cfg keeps the block, khoj-update's rewrite at every start means the block is written again: that
# must still be quick.)
if [ "${ms:-99999}" -lt 2000 ] &&
   grep -q '^on-kiosk-path=0' "$OUT/grub-timing.txt"; then ok=0; else ok=1; fi
check "khoj-lab-grub: under 2 s at start and off the kiosk path" 1 $ok "${ms:-?} ms"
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

lines=$(wc -l < "$SER")
vm_ok 'khoj-lab boot-once recovery'; check "recovery chosen for the next start" 0 $?
vm 'systemd-run --on-active=2 systemctl reboot' 20 >/dev/null
ok=1
for _ in $(seq 100); do
  if tail -n +"$lines" "$SER" | grep -qa 'khoj-lab: recovery: console on' && tail -n +"$lines" "$SER" | grep -qa 'Khoj रिकवरी'; then ok=0; break; fi
  sleep 3
done
check "Khoj recovery shows its console (English and Hindi)" 0 $ok
sleep 5; shot recovery
old=$BOOT; SER_MARK=$(wc -c < "$SER"); qmp '{"execute":"system_reset"}' >/dev/null
wait_up "$old" 600; check "start after recovery" 1 $?
d=$(deployment); check "the next normal start is the new deployment again (B)" 0 "$(is "$d" B)" "booted $d"

# ---- 5. security review L1-L3
if [ -n "$PINHASH" ]; then
  # L1: khoj-policyd masked for this boot; the console runs on a pseudo terminal. First with a state file that has
  # no readable PIN hash (Ctrl+K Ctrl+R typed: it must end in the limited menu), then with a guardian PIN hash
  # (a wrong PIN, then the right one, checked against the disk).
  l1() { # state-json input-script -> the console's "recovery:" lines
    # khoj-policyd is stopped first: it saves its own state when it stops, which would replace the test file.
    vm 'd=/var/lib/khoj-policyd; systemctl mask --runtime --now khoj-policyd.service >/dev/null 2>&1
  mkdir -p $d; [ -e $d/state.json ] && mv $d/state.json $d/state.json.lab-test
  printf "%s\n" '"'$1'"' > $d/state.json; rm -f /var/lib/khoj-lab/pin-lockout.json
  echo "lab-test: pincheck -probe: $(/usr/lib/khoj-lab/khoj-lab-pincheck -probe 2>&1; echo "rc=$?")"
  { '"$2"'; } | timeout 150 script -qfec /usr/lib/khoj-lab/recovery /dev/null > /run/rec.out 2>&1
  rm -f $d/state.json; [ -e $d/state.json.lab-test ] && mv $d/state.json.lab-test $d/state.json
  rm -f /var/lib/khoj-lab/pin-lockout.json
  systemctl unmask --runtime khoj-policyd.service >/dev/null 2>&1; systemctl start khoj-policyd.service >/dev/null 2>&1
  tr -d "\r" < /run/rec.out | grep -a "recovery:"' 220 | grep -a "recovery:\|lab-test:"
  }
  l1 '{"schema":1,"onboarded":true}' 'sleep 3; printf "\013\022"; sleep 140' > "$OUT/L1-no-hash.txt"
  if grep -q 'limited menu' "$OUT/L1-no-hash.txt" && ! grep -q 'authorized (pin)' "$OUT/L1-no-hash.txt"; then ok=0; else ok=1; fi
  check "L1: set up, khoj-policyd stopped, no readable PIN hash: key combination refused, limited menu" 1 $ok
  l1 '{"schema":1,"onboarded":true,"pin_hash":"'"$PINHASH"'"}' \
    'sleep 3; printf "\013\022"; sleep 55; printf "1111\n"; sleep 5; printf "4826\n"; sleep 20' > "$OUT/L1-offline-pin.txt"
  if grep -q 'PIN checked against the disk' "$OUT/L1-offline-pin.txt" && grep -q 'authorized (pin)' "$OUT/L1-offline-pin.txt" &&
     ! grep -q 'limited menu' "$OUT/L1-offline-pin.txt"; then ok=0; else ok=1; fi
  check "L1: set up, khoj-policyd stopped: the guardian PIN is checked against the disk" 1 $ok

  # L2: an unsigned newer version on a LAN mirror is not installed.
  vm 'before=$(ostree admin status | md5sum)
  khoj-lab lan-update http://10.0.2.2:8750/khoj-update/repo; echo "rc=$?"
  [ "$(ostree admin status | md5sum)" = "$before" ] && echo "deployments unchanged"
  khoj-update status 2>/dev/null | head -c 600; echo
  sed -i "/10\.0\.2\.2/d;/added by khoj-lab lan-update/d" /etc/khoj-update/mirrors 2>/dev/null; true' 400 > "$OUT/L2.txt"
  if grep -q 'deployments unchanged' "$OUT/L2.txt" && ! grep -q 'rc=0' "$OUT/L2.txt"; then ok=0; else ok=1; fi
  check "L2: network install refuses an unsigned repo (nothing deployed)" 1 $ok
  grep -q 'GET /khoj-update/repo' "$OUT/lan-http.log"; check "L2: the VM did ask the LAN mirror" 0 $?

  # L3: re-image from the USB stick, one variant at a time; the spare internal disk is the target.
  l3() { # variant [held] -> the re-image's "reimage:" lines and the spare disk's state
    # held: the real-user path. The stick is plugged in while Khoj OS runs, so the updater (khoj-update-usb@) has it
    # mounted read-only; the re-image must find the image at that mount point.
    # The VM only reads the stick; the variant is put on the stick's image file here, on the runner. (Copying it
    # from inside the VM failed: the stick showed up write-protected there.)
    mdel -i "$FX/stick.img" ::/khoj-os-test.img ::/SHA256SUMS ::/SHA256SUMS.asc >/dev/null 2>&1
    mcopy -o -i "$FX/stick.img" "$FX/variants/$1"/* ::/ || echo "mcopy of variant $1 failed"
    vm 'dev=$(lsblk -dnrpo NAME,TRAN | awk "\$2 == \"usb\" { print \$1; exit }")
  spare=$(lsblk -dnrbpo NAME,SIZE,TRAN | awk "\$2 == 67108864 && \$3 != \"usb\" { print \$1; exit }")
  echo "stick=$dev spare=$spare stick-ro=$(cat "/sys/block/${dev##*/}/ro" 2>/dev/null)"
  echo "diag: mounted in $(grep -l " $dev " /proc/[0-9]*/mountinfo 2>/dev/null | wc -l) mount tables, here at: $(findmnt -rno TARGET --source "$dev" | tr "\n" " ")"
  echo "diag: usb units: $(systemctl list-units --plain --no-legend "khoj-update-usb@*" "khoj-lab-usb-sync@*" | cut -c1-60 | tr "\n" ";")"
  # The runner has just put this variant on the stick (mtools on its image file). The updater looks at every new
  # stick and keeps it mounted while it waits; stop it so the stick is read fresh, then drop what the VM had cached.
  systemctl stop "khoj-update-usb@*" "khoj-lab-usb-sync@*" >/dev/null 2>&1
  for i in $(seq 30); do findmnt -rn --source "$dev" >/dev/null || break; umount "$dev" 2>/dev/null; sleep 2; done
  sync; blockdev --flushbufs "$dev"; echo 3 > /proc/sys/vm/drop_caches
  mkdir -p /run/st; mount -o ro "$dev" /run/st && { echo "diag: stick has: $(ls /run/st | tr "\n" " ")"
    echo "diag: $(gpgv --version 2>&1 | head -1); keys: $(ls /usr/share/khoj-os/updates/keys | tr "\n" " "); date: $(date -u +%FT%TZ)"
    if [ -f /run/st/SHA256SUMS.asc ]; then
      (. /usr/lib/khoj-lab/common.sh; verify_signed /run/st/SHA256SUMS /run/st/SHA256SUMS.asc; echo "diag: verify_signed rc=$?") 2>&1 |
        sed "s/^/diag: /" | head -12
    fi
    umount /run/st; }
  held=""
  if [ "'"${2:-}"'" = held ]; then
    dd if=/dev/zero of="$spare" bs=1M count=8 conv=fsync status=none   # the run before wrote it: start blank
    systemctl start --no-block "khoj-update-usb@${dev##*/}.service"
    u="khoj-update-usb@${dev##*/}.service"
    # Wait for the updater to finish looking at the stick (it may mount it for a moment while it does).
    for i in $(seq 90); do
      st=$(systemctl show -p ActiveState --value "$u"); [ "$i" -gt 3 ] && case $st in inactive|failed) true ;; *) false ;; esac && break
      sleep 2
    done
    held=$(findmnt -rno TARGET --source "$dev" | head -1)
    if [ -n "$held" ]; then echo "held: still mounted by the updater at $held"
    else
      [ "$(systemctl show -p ActiveState --value "$u")" = inactive ] && [ "$(systemctl show -p ExecMainStatus --value "$u")" = 0 ] &&
        echo "released: the updater checked the stick and left it unmounted"
      mkdir -p /run/khoj-held && mount -o ro,nosuid,nodev,noexec "$dev" /run/khoj-held && held=/run/khoj-held &&
        echo "held: read-only by the test at $held (as the desktop or another program would)"
    fi
  fi
  # 1: the only image on the stick; 1: the only disk offered (the spare; the running disk and the stick are not listed)
  { sleep 3; printf "1\n"; sleep 25; printf "1\n"; sleep 3; printf "YES\n"; sleep 30; printf "\n\n"; } |
    timeout 120 script -qfec /usr/lib/khoj-lab/reimage /dev/null > /run/ri.out 2>&1
  tr -d "\r" < /run/ri.out | grep -a "reimage:\|signature:\|Inside this computer\|इस कंप्यूटर के अंदर\|No Khoj OS image\|Choose the Khoj OS\|^  [0-9]  "
  /usr/lib/khoj-lab/reimage --check >/dev/null 2>&1; echo "check=$?"
  [ -n "$held" ] && echo "still mounted after the re-image: $(findmnt -rno TARGET --source "$dev" | head -1)"
  systemctl stop "khoj-update-usb@*" >/dev/null 2>&1; [ "$held" = /run/khoj-held ] && umount /run/khoj-held
  echo "spare-sha=$(head -c 4194304 "$spare" | sha256sum | cut -d" " -f1)"
  echo "spare-nonzero=$(head -c 4194304 "$spare" | tr -d "\000" | wc -c)"' 420
  }
  for v in a b c; do
    l3 $v > "$OUT/L3-$v.txt"
    if grep -q 'reimage: refused' "$OUT/L3-$v.txt" && grep -q 'spare-nonzero=0$' "$OUT/L3-$v.txt"; then ok=0; else ok=1; fi
    case $v in a) n="no signature" ;; b) n="signed by an untrusted key" ;; c) n="changed after signing" ;; esac
    check "L3: re-image refuses an image with $n (target untouched)" 1 $ok
  done
  if grep -q 'check=1' "$OUT/L3-a.txt" && grep -q 'check=1' "$OUT/L3-b.txt"; then ok=0; else ok=1; fi
  check "recovery option 3 shows \"not ready yet\" without a signed image on the stick" 1 $ok
  l3 d > "$OUT/L3-d.txt"
  if grep -q 'signed and checked' "$OUT/L3-d.txt" && grep -q "spare-sha=$IMGSUM" "$OUT/L3-d.txt"; then ok=0; else ok=1; fi
  check "L3: re-image writes a signed image to the chosen disk" 1 $ok
  l3 d held > "$OUT/L3-d-held.txt"
  if grep -q '^held: ' "$OUT/L3-d-held.txt" && grep -q 'signed and checked' "$OUT/L3-d-held.txt" &&
     grep -q "spare-sha=$IMGSUM" "$OUT/L3-d-held.txt"; then ok=0; else ok=1; fi
  check "L3: re-image finds the signed image on a stick that is already mounted read-only" 1 $ok
  grep -q '^released: ' "$OUT/L3-d-held.txt"
  check "khoj-update-usb@ released the stick after checking it" 0 $?
  grep -q 'check=0' "$OUT/L3-d.txt"; check "recovery option 3 is offered with a signed image on the stick" 1 $?
  grep -q 'Inside this computer, 67 MB, \|इस कंप्यूटर के अंदर, 67 MB, ' "$OUT/L3-d.txt"
  check "re-image lists disks by number, size and what is on them" 0 $?
else
  check "security checks L1-L3 (no test keys)" 1 1
fi

# ---- factory reset notice: the recovery console asks khoj-policyd to tell the dashboard and the school first, and
# goes on with the reset whatever the answer (the reset itself is not run here)
vm 'systemctl start khoj-policyd.service >/dev/null 2>&1
  for i in $(seq 30); do [ -S /run/khoj/policyd.sock ] && break; sleep 1; done
  (. /usr/lib/khoj-lab/common.sh; echo "up: $(factory_reset_notify); rc=$?")
  systemctl mask --runtime --now khoj-policyd.service >/dev/null 2>&1
  s=$(date +%s); (. /usr/lib/khoj-lab/common.sh; echo "down: $(factory_reset_notify); rc=$?"); echo "down-seconds=$(( $(date +%s) - s ))"
  systemctl unmask --runtime khoj-policyd.service >/dev/null 2>&1; systemctl start khoj-policyd.service >/dev/null 2>&1' 200 \
  > "$OUT/factory-reset-notify.txt"
grep -Eq '^up: dashboard=(sent|failed|not_supported|none) school=(sent|failed|not_supported|none); rc=0' "$OUT/factory-reset-notify.txt"
check "factory reset: khoj-policyd answers the notice (dashboard and school)" 1 $? \
  "$(sed -n 's/^up: //p' "$OUT/factory-reset-notify.txt" | head -1)"
if grep -q '^down: dashboard=unknown school=unknown; rc=0' "$OUT/factory-reset-notify.txt" &&
   [ "$(sed -n 's/^down-seconds=//p' "$OUT/factory-reset-notify.txt")" -lt 80 ]; then ok=0; else ok=1; fi
check "factory reset: with khoj-policyd down the notice fails quietly and the reset is not held up" 1 $ok

# ---- lab sign-out (info): khoj-lab-wipe.service resets the home without a restart; My work stays
vm 'h=/var/home/student; echo x > $h/signout-test; chown student: $h/signout-test
  mkdir -p "/var/lib/khoj-lab/my-work"; echo keep > "/var/lib/khoj-lab/my-work/signout-keep"
  systemctl start khoj-lab-wipe.service; echo "rc=$?"
  [ -e $h/signout-test ] && echo "home file still there"
  [ -f "/var/lib/khoj-lab/my-work/signout-keep" ] && echo "my work kept"
  rm -f "/var/lib/khoj-lab/my-work/signout-keep"' 120 > "$OUT/signout.txt"
if grep -q 'rc=0' "$OUT/signout.txt" && ! grep -q 'still there' "$OUT/signout.txt" && grep -q 'my work kept' "$OUT/signout.txt"; then ok=0; else ok=1; fi
check "lab sign-out: khoj-lab-wipe.service resets the home, keeps My work" 0 $ok

# ---- 6. UPS (info): a simulated UPS from the test hook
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
check "no start stopped at the GRUB menu" 1 "$([ "$GRUB_STALLS" = 0 ]; echo $?)" "$GRUB_STALLS stopped"
finish
