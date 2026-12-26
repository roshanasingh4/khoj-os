#!/bin/sh
# Unit test for device/khoj-grub-cfg (no VM): boot counting is written, the GRUB menu lock is always there
# (docs/security-review.md, I1), and a header from an older grub.cfg without the lock gets it on the next run.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
gen=$here/../device/khoj-grub-cfg
t=$(mktemp -d)
trap 'rm -rf "$t"' EXIT
fail() { echo "FAIL: $*" >&2; cat "$t/boot/grub/grub.cfg" >&2 2>/dev/null || true; exit 1; }
mkdir -p "$t/boot/grub" "$t/boot/loader/entries"
for n in 1 2; do
  printf 'title Khoj OS %s\nlinux /ostree/khoj-%s/vmlinuz\ninitrd /ostree/khoj-%s/initramfs.img\noptions root=LABEL=khoj-root ostree=/ostree/boot.1/khoj/%s/0\n' \
    "$n" "$n" "$n" "$n" > "$t/boot/loader/entries/ostree-$n-khoj.conf"
done
check() {
  cfg=$t/boot/grub/grub.cfg
  [ "$(grep -cx 'set superusers="khoj"' "$cfg")" = 1 ] || fail "$1: want exactly one superusers line"
  ! grep -Eq '^[[:space:]]*password' "$cfg" || fail "$1: grub.cfg defines a password"
  [ "$(grep -c '^menuentry ' "$cfg")" = 2 ] || fail "$1: want 2 entries"
  [ "$(grep -c "^menuentry '.*' --unrestricted {\$" "$cfg")" = 2 ] || fail "$1: every entry must be --unrestricted"
  sed -n '/^menuentry /q; p' "$cfg" | grep -qx 'set superusers="khoj"' || fail "$1: the lock must come before the entries"
  grep -q '^# >>> khoj-update boot counting' "$cfg" || fail "$1: no boot counting block"
  sed -n '/^# >>> khoj-update/,/^# <<< khoj-update/p' "$cfg" | grep -qx '  set timeout=1' || fail "$1: no 1 s Esc window"
  # The window comes after the header's own timeout, so it wins.
  t1=$(grep -n 'set timeout=1$' "$cfg" | tail -1 | cut -d: -f1)
  t0=$(grep -n 'set timeout=0$' "$cfg" | tail -1 | cut -d: -f1)
  [ "${t1:-0}" -gt "${t0:-0}" ] || fail "$1: the Esc window must come after the header's timeout"
  grep -m1 '^menuentry ' "$cfg" | grep -q "Khoj OS 2" || fail "$1: newest entry must be first"
  # Never a wait without a countdown: an empty or -1 timeout becomes 10 s, after the header and before the entries.
  b=$(sed -n '/^# >>> khoj-update boot counting/,/^# <<< khoj-update/p' "$cfg")
  # shellcheck disable=SC2016  # ${timeout} is GRUB's variable
  printf '%s\n' "$b" | grep -qx 'if \[ -z "${timeout}" \]; then set timeout=10; set timeout_style=menu; fi' ||
    fail "$1: no countdown for an empty timeout"
  # shellcheck disable=SC2016  # ${timeout} is GRUB's variable
  printf '%s\n' "$b" | grep -qx 'if \[ "${timeout}" = "-1" \]; then set timeout=10; set timeout_style=menu; fi' ||
    fail "$1: no countdown for timeout=-1"
  ! grep -q 'set timeout=-1' "$cfg" || fail "$1: grub.cfg still sets timeout=-1"
  printf '%s\n' "$b" | grep -q 'set fallback=1' || fail "$1: no fallback to the other version"
  for n in 3 2 1; do
    printf '%s\n' "$b" | grep -qx "elif \[ \"\${khoj_trial}\" = \"$n\" \]; then" || fail "$1: no countdown from khoj_trial=$n"
  done
  for f in "$t"/boot/grub/.grub.cfg.*; do [ ! -e "$f" ] || fail "$1: a temporary file was left ($f)"; done
}
# 1. No grub.cfg yet: the default header.
sh "$gen" --boot "$t/boot" >/dev/null
check "fresh"
# 2. Running again changes nothing.
sh "$gen" --boot "$t/boot" --check || fail "second run would change grub.cfg"
# 3. An older grub.cfg (before the lock) keeps its header and gains the lock.
printf "insmod part_gpt\nsearch --no-floppy --label khoj-root --set root\nset timeout=0\nmenuentry 'old' {\n  linux /boot/x\n}\n" \
  > "$t/boot/grub/grub.cfg"
sh "$gen" --boot "$t/boot" >/dev/null
check "upgrade"
grep -qx 'set timeout=0' "$t/boot/grub/grub.cfg" || fail "upgrade: the old header was not kept"
# 4. A header that already has the lock (the image's own) does not get a second one.
sh "$gen" --boot "$t/boot" >/dev/null
check "rerun"
# 5. A theme in /boot: its lines replace the header's theme lines, once.
mkdir -p "$t/boot/grub/themes/khoj"
# shellcheck disable=SC2016 # $root is GRUB's variable
printf 'loadfont ($root)/boot/grub/themes/khoj/a.pf2\nset theme=($root)/boot/grub/themes/khoj/theme.txt\nset khoj_theme_version=v2\n' \
  > "$t/boot/grub/themes/khoj/grub-theme.cfg"
printf "insmod part_gpt\nsearch --no-floppy --label khoj-root --set root\nloadfont old.pf2\nif [ x != y ]; then loadfont old2.pf2; fi\nset theme=old.txt\nset timeout=0\nmenuentry 'old' {\n  linux /boot/x\n}\n" > "$t/boot/grub/grub.cfg"
sh "$gen" --boot "$t/boot" >/dev/null
check "theme"
cfg=$t/boot/grub/grub.cfg
! grep -q 'old.pf2\|old2.pf2\|old.txt' "$cfg" || fail "theme: the old theme lines are still there"
[ "$(grep -c '^set khoj_theme_version=v2$' "$cfg")" = 1 ] || fail "theme: want the theme lines once"
sh "$gen" --boot "$t/boot" >/dev/null
[ "$(grep -c '^set khoj_theme_version=v2$' "$cfg")" = 1 ] || fail "theme: repeated after a second run"
sh "$gen" --boot "$t/boot" --check || fail "theme: a third run would change grub.cfg"
# 6. A damaged grub.cfg (NUL bytes in the header, as two writers sharing one temporary file once left): the default
#    header is used, so the timeout is there again.
{ printf 'insmod part_gpt\n'; head -c 64 /dev/zero; printf "\nset timeout=0\nmenuentry 'old' --unrestricted {\n  linux /boot/x\n}\n"; } \
  > "$t/boot/grub/grub.cfg"
rm -rf "$t/boot/grub/themes"
sh "$gen" --boot "$t/boot" 2>/dev/null >/dev/null
check "damaged"
grep -qx 'search --no-floppy --label khoj-root --set root' "$cfg" || fail "damaged: the default header was not used"
[ "$(LC_ALL=C tr -d '\11\12\40-\176' < "$cfg" | wc -c)" -eq 0 ] || fail "damaged: grub.cfg still holds binary bytes"
# 7. An old header whose held Shift waited for ever (timeout=-1) now counts down.
printf "insmod part_gpt\nsearch --no-floppy --label khoj-root --set root\nset timeout=0\nif keystatus --shift; then set timeout_style=menu; set timeout=-1; fi\nmenuentry 'old' {\n  linux /boot/x\n}\n" \
  > "$t/boot/grub/grub.cfg"
sh "$gen" --boot "$t/boot" >/dev/null
check "shift"
grep -q 'if keystatus --shift; then set timeout_style=menu; set timeout=10; fi' "$t/boot/grub/grub.cfg" ||
  fail "shift: the held-Shift menu must count down from 10 s"
# 8. Writers at the same time (khoj-update and khoj-lab at boot): one at a time, the result is whole.
KHOJ_GRUB_LOCK="$t/grub.lock"
export KHOJ_GRUB_LOCK
for _ in 1 2 3 4 5 6; do sh "$gen" --boot "$t/boot" >/dev/null 2>&1 & done
wait
unset KHOJ_GRUB_LOCK
check "parallel"
# 9. lab/'s recovery block (khoj-lab grub-block) goes after our entries, once, on every rewrite; a khoj-lab that fails
#    or prints something else adds nothing.
cat > "$t/khoj-lab" <<'EOF2'
#!/bin/sh
[ "$1" = grub-block ] && [ "$2" = "$KHOJ_TEST_BOOT" ] || exit 2
case ${KHOJ_TEST_LAB:-ok} in fail) echo "### BEGIN khoj-lab ###"; exit 1 ;; junk) echo "half a block"; exit 0 ;; esac
printf "### BEGIN khoj-lab ###\nmenuentry 'Khoj recovery' --unrestricted {\n  linux /boot/x systemd.unit=khoj-recovery.target\n}\n### END khoj-lab ###\n"
EOF2
chmod +x "$t/khoj-lab"
KHOJ_LAB=$t/khoj-lab KHOJ_TEST_BOOT=$t/boot
export KHOJ_LAB KHOJ_TEST_BOOT
lab() { # name: the block is there exactly once, after the two khoj-update entries
  [ "$(grep -cx '### BEGIN khoj-lab ###' "$cfg")" = 1 ] && [ "$(grep -cx '### END khoj-lab ###' "$cfg")" = 1 ] ||
    fail "$1: want the khoj-lab block once"
  [ "$(grep -c "^menuentry 'Khoj recovery' --unrestricted {\$" "$cfg")" = 1 ] || fail "$1: no recovery entry"
  [ "$(sed -n '/^### BEGIN khoj-lab ###$/q; p' "$cfg" | grep -c '^menuentry ')" = 2 ] ||
    fail "$1: the khoj-lab block must come after the khoj-update entries"
  [ "$(tail -1 "$cfg")" = '### END khoj-lab ###' ] || fail "$1: the khoj-lab block must end grub.cfg"
}
sh "$gen" --boot "$t/boot" >/dev/null
lab "lab"
sh "$gen" --boot "$t/boot" --check || fail "lab: a second run would change grub.cfg"
# A new deployment (what khoj-update deploy does): the block is still there, once.
printf 'title Khoj OS 3\nlinux /ostree/khoj-3/vmlinuz\ninitrd /ostree/khoj-3/initramfs.img\noptions root=LABEL=khoj-root ostree=/ostree/boot.1/khoj/3/0\n' \
  > "$t/boot/loader/entries/ostree-3-khoj.conf"
rm "$t/boot/loader/entries/ostree-1-khoj.conf"
sh "$gen" --boot "$t/boot" >/dev/null
lab "lab deploy"
grep -m1 '^menuentry ' "$cfg" | grep -q "Khoj OS 3" || fail "lab deploy: newest entry must be first"
for bad in fail junk; do
  KHOJ_TEST_LAB=$bad sh "$gen" --boot "$t/boot" 2>/dev/null >/dev/null
  ! grep -q 'khoj-lab ###\|Khoj recovery' "$cfg" || fail "lab $bad: a broken khoj-lab block was written"
  [ "$(grep -c '^menuentry ' "$cfg")" = 2 ] || fail "lab $bad: want the 2 khoj-update entries"
done
sh "$gen" --boot "$t/boot" >/dev/null
lab "lab again"
unset KHOJ_LAB KHOJ_TEST_BOOT
echo "khoj-grub-cfg: ok"
