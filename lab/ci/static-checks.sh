#!/usr/bin/env bash
# lab.yml (CI only), before the image is built: the signature checks of Khoj recovery, run on the runner.
#   L3: verify_signed (common.sh) takes SHA256SUMS signed by a trusted key, and refuses a missing, untrusted or
#       stale signature, and changed checksums; its own key reader (dearmor) gives what gpg exports.
#   L2: nothing in lab/ turns OSTree signature checks off; the network install goes through khoj-update.
# The patterns are single-quoted on purpose.
# shellcheck disable=SC2016
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1
fail=0
refused() { if "$@" 2>/dev/null; then return 1; fi; return 0; }
check() { if [ "$2" = 0 ]; then echo "== pass $1"; else echo "== FAIL $1"; fail=1; fi; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
lab/ci/test-keys.sh "$t/gnupg" "$t/trusted.asc" >/dev/null

# shellcheck source=lab/files/usr/lib/khoj-lab/common.sh
. lab/files/usr/lib/khoj-lab/common.sh
say() { echo "$*"; }
KEYS_DIR=$t/keys; mkdir -p "$KEYS_DIR"; cp "$t/trusted.asc" "$KEYS_DIR/"

GNUPGHOME=$t/gnupg/trusted gpg --batch --export > "$t/trusted.gpg"
dearmor < "$t/trusted.asc" > "$t/dearmored.gpg"
cmp -s "$t/trusted.gpg" "$t/dearmored.gpg"; check "dearmor gives the same key as gpg --dearmor" $?

# The real release key (updates/keys/, installed to /usr/share/khoj-os/updates/keys/, the KEYS_DIR recovery reads).
for k in updates/keys/*.asc; do
  [ -f "$k" ] || continue
  gpg --batch --dearmor < "$k" > "$t/release.gpg" 2>/dev/null && dearmor < "$k" > "$t/release-ours.gpg"
  cmp -s "$t/release.gpg" "$t/release-ours.gpg"; check "release key $k: read the same as gpg --dearmor" $?
  gpg --batch --show-keys --with-colons "$k" 2>/dev/null | awk -F: '$1 == "fpr" { print "   fingerprint " $10; exit }'
done
grep -q '^KEYS_DIR=/usr/share/khoj-os/updates/keys$' lab/files/usr/lib/khoj-lab/common.sh
check "re-image reads the keys updates/ installs (/usr/share/khoj-os/updates/keys)" $?

printf 'abc' > "$t/khoj-os-test.img"
(cd "$t" && sha256sum khoj-os-test.img > SHA256SUMS)
sign() { GNUPGHOME=$t/gnupg/$1 gpg --batch --yes --armor --detach-sign -o "$t/SHA256SUMS.asc" "$t/SHA256SUMS"; }
sign trusted
verify_signed "$t/SHA256SUMS" "$t/SHA256SUMS.asc" 2>/dev/null; check "L3: signed by the trusted key: accepted" $?
echo "0000  other.img" >> "$t/SHA256SUMS"
refused verify_signed "$t/SHA256SUMS" "$t/SHA256SUMS.asc"; check "L3: SHA256SUMS changed after signing: refused" $?
sign untrusted
refused verify_signed "$t/SHA256SUMS" "$t/SHA256SUMS.asc"; check "L3: signed by an untrusted key: refused" $?
: > "$t/empty.asc"
refused verify_signed "$t/SHA256SUMS" "$t/empty.asc"; check "L3: empty signature: refused" $?
KEYS_DIR=$t/nokeys; mkdir -p "$KEYS_DIR"; sign trusted
refused verify_signed "$t/SHA256SUMS" "$t/SHA256SUMS.asc"; check "L3: no trusted key in the image: refused" $?

refused grep -rn -- '--no-gpg-verify\|gpg-verify=false\|gpg-verify false' lab/files lab/imaging; check "L2: no OSTree signature check turned off in lab/" $?
grep -q '/usr/bin/khoj-update check --wait --no-usb --no-internet' lab/files/usr/sbin/khoj-lab
check "L2: the network install runs khoj-update check" $?
refused grep -n 'ostree admin deploy\|ostree pull ' lab/files/usr/sbin/khoj-lab; check "L2: khoj-lab itself never pulls or deploys" $?
grep -q 'verify_signed "$dir/SHA256SUMS" "$sig"' lab/files/usr/lib/khoj-lab/reimage; check "L3: reimage checks the signature" $?
# The recovery factory reset tells the dashboard and the school first, and goes on whatever the answer.
n=$(grep -n 'told=$(factory_reset_notify)' lab/files/usr/lib/khoj-lab/recovery | cut -d: -f1 | head -1)
r=$(grep -n '/usr/sbin/khoj-lab factory-reset --yes' lab/files/usr/lib/khoj-lab/recovery | cut -d: -f1 | head -1)
if [ -n "$n" ] && [ -n "$r" ] && [ "$n" -lt "$r" ]; then ok=0; else ok=1; fi
check "factory reset: the notice is sent before the reset" $ok
# System notices: every key a script passes to notify is in the catalogs, and a notice carries every language the
# catalogs have (lab/i18n; en and hi are required, i18n.yml checks the rest).
missing=""
while read -r k; do
  for l in en hi; do
    python3 -I -c 'import json,sys; m=json.load(open(sys.argv[1])); sys.exit(0 if m.get(sys.argv[2]+".title") and m.get(sys.argv[2]+".body") else 1)' \
      "lab/i18n/$l.json" "$k" || missing="$missing $l:$k"
  done
done < <(grep -rhoE 'notify [a-z-]+ (info|warn|error) notice\.[a-z-]+' lab/files | awk '{print $4}' | sort -u)
if [ -z "$missing" ]; then ok=0; else ok=1; fi
check "notices: every key is in en and hi${missing:+:$missing}" $ok
NOTIFY_DIR=$t/notify KL_I18N=lab/i18n notify ups-power warn notice.ups-power >/dev/null 2>&1
want=$(find lab/i18n -name '*.json' -printf '%f\n' | sed 's|\.json$||' | sort | tr '\n' ' ')
got=$(python3 -I -c 'import json,sys; n=json.load(open(sys.argv[1])); print(" ".join(sorted(n["title"]))+" " if n["id"]=="ups-power" and n["kind"]=="warn" and set(n["title"])==set(n["body"]) else "bad")' \
  "$t/notify/ups-power.json" 2>/dev/null)
if [ "$got" = "$want" ]; then ok=0; else ok=1; fi
check "notices: a notice carries every catalog language (${got:-none})" $ok
grep -qF -- '-path "$MYWORK_STORE/My Documents" -prune' lab/files/usr/sbin/khoj-lab
check "hub copy of My work leaves out My Documents" $?
# Every script under lab/files and lab/imaging is executable in git (a 0644 /usr/sbin/khoj-lab once failed every unit).
bad=$(git ls-files -s lab/files lab/imaging | while read -r mode _ _ f; do
  if [ "$(head -c 2 "$f")" = '#!' ] && [ "$mode" != 100755 ]; then echo "$f"; fi; done)
[ -z "$bad" ]; check "scripts are executable in git${bad:+: $bad}" $?
exit $fail
