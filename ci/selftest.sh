#!/usr/bin/env bash
# Self-test for privacy-scan.py and check-files.py: each planted problem must be found, and the clean case must pass.
# Builds throwaway git repos under a temp dir. The fixtures are split with quotes so this file does not match itself.
set -euo pipefail
CI=$(cd "$(dirname "$0")" && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
GOOD_ID=(-c user.name=ci -c "user.email=0+ci@users.noreply.github.com")
fails=0

# new_repo NAME: an empty repo with one clean commit, so ranges have a base.
new_repo() {
  local d=$T/$1
  git init -q "$d"
  echo base > "$d/base.txt"
  git -C "$d" add -A && git -C "$d" "${GOOD_ID[@]}" commit -q -m base
  echo "$d"
}

# expect WANT NAME SCRIPT FILE CONTENT [git -c options...]: commit FILE with CONTENT, run SCRIPT on the new commit.
expect() {
  local want=$1 name=$2 script=$3 file=$4 content=$5; shift 5
  local d; d=$(new_repo "$name")
  mkdir -p "$(dirname "$d/$file")"
  printf '%b' "$content" > "$d/$file"
  git -C "$d" add -A
  if [ $# -gt 0 ]; then git -C "$d" "$@" commit -q -m "add $file"; else git -C "$d" "${GOOD_ID[@]}" commit -q -m "add $file"; fi
  local got=pass
  (cd "$d" && python3 "$CI/$script" --range "HEAD~1..HEAD" > "$T/$name.log" 2>&1) || got=fail
  if [ "$got" = "$want" ]; then
    echo "ok   $name ($want)"
  else
    echo "FAIL $name: wanted $want, got $got"; sed 's/^/     /' "$T/$name.log"; fails=$((fails + 1))
  fi
}

P=privacy-scan.py
expect pass clean            $P docs/ok.md 'getty@tty1.service /home/student /var/home/student 0+x@users.noreply.github.com a@example.com b@x.invalid p@dash.example.in\nsize 8589934592 nofile 65536 65536\n'
expect fail mac-path         $P a.md "path /Us""ers/someone/project\n"
expect fail windows-path     $P a.md 'C:\\Us''ers\\someone\\x\n'
expect fail linux-home       $P a.md "/ho""me/someone/x\n"
expect fail email            $P a.md "mail someone@""real-mail.in\n"
expect fail email-lookalike  $P a.md "mail someone@""examples.in\n"
expect fail phone-in         $P a.md "+91 98""765 43210\n"
expect fail phone-context    $P a.md "mobile: 98""76543210\n"
expect fail ai-name          $P a.md "made with Cla""ude\n"
expect fail ai-trailer       $P a.md "Co-Auth""ored-By: x\n"
expect fail ai-in-path       $P "notes/cla""ude.txt" "x\n"
expect fail author-identity  $P a.md "x\n" -c user.name=ci -c user.email=someone@example.org
expect pass inline-allow     $P a.md "/ho""me/someone/x privacy-scan: allow\n"
# Added and removed again inside the range: only the history scan can see it.
d=$(new_repo history)
printf 'someone@%s\n' "real-mail.in" > "$d/a.md"; git -C "$d" add -A; git -C "$d" "${GOOD_ID[@]}" commit -q -m add
git -C "$d" rm -q a.md; git -C "$d" "${GOOD_ID[@]}" commit -q -m remove
if (cd "$d" && python3 "$CI/$P" --range HEAD~2..HEAD >/dev/null 2>&1); then
  echo "FAIL history: removed email not found"; fails=$((fails + 1))
else
  echo "ok   history (fail)"
fi
d=$(new_repo message)
git -C "$d" "${GOOD_ID[@]}" commit -q --allow-empty -m "x" -m "Co-Auth""ored-By: someone"
if (cd "$d" && python3 "$CI/$P" --range HEAD~1..HEAD >/dev/null 2>&1); then
  echo "FAIL commit-message: trailer not found"; fails=$((fails + 1))
else
  echo "ok   commit-message (fail)"
fi

F=check-files.py
expect pass files-clean      $F src/main.go 'package main\n'
expect fail pdf-ext          $F book.pdf 'x\n'
expect fail pdf-magic        $F book.dat '%PDF-1.4\n'
expect fail elf              $F policyd/bin/x '\x7fELF\x02\x01\x01'
expect fail ncert-name       $F "data/nc""ert-class6.json" '{}\n'
expect fail book-text        $F notes.txt "Not to be re""published\n"
d=$(new_repo big)
head -c $((6 * 1024 * 1024)) /dev/zero | tr '\0' 'a' > "$d/big.dat"; git -C "$d" add -A; git -C "$d" "${GOOD_ID[@]}" commit -q -m big
git -C "$d" rm -q big.dat; git -C "$d" "${GOOD_ID[@]}" commit -q -m remove
if (cd "$d" && python3 "$CI/$F" --range HEAD~2..HEAD >/dev/null 2>&1); then
  echo "FAIL big-in-history: not found"; fails=$((fails + 1))
else
  echo "ok   big-in-history (fail)"
fi

if [ "$fails" -gt 0 ]; then echo "selftest: $fails failure(s)"; exit 1; fi
echo "selftest: all checks behave as expected"
