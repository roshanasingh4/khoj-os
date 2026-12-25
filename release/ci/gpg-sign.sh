#!/usr/bin/env bash
# Sign a release's SHA256SUMS with the Khoj OS key (docs/contracts.md, "Signing"): a detached, ASCII-armored
# SHA256SUMS.asc next to it, which Khoj recovery and khoj-lab-imaging check with gpgv against the public keys in
# updates/keys/ (installed as /usr/share/khoj-os/updates/keys/).
#
#   KHOJ_SIGNING_KEY=<armored private key> release/ci/gpg-sign.sh path/to/SHA256SUMS
#
# Exit 0 signed and verified; 2 no key in KHOJ_SIGNING_KEY (the caller decides whether that is an error); 1 anything
# else (the key is not one of updates/keys/, or the signature does not verify). The key lives only in a temporary
# GNUPGHOME that is removed afterwards.
set -euo pipefail
sums=${1:?SHA256SUMS path}
here=$(cd "$(dirname "$0")/../.." && pwd)
if [ -z "${KHOJ_SIGNING_KEY:-}" ]; then
  echo "gpg-sign: KHOJ_SIGNING_KEY is not set"; exit 2
fi
g=$(mktemp -d); trap 'rm -rf "$g"' EXIT
export GNUPGHOME=$g/home
mkdir -m 0700 "$GNUPGHOME"
printf '%s\n' "$KHOJ_SIGNING_KEY" | gpg --batch --quiet --import
fpr=$(gpg --list-secret-keys --with-colons | awk -F: '/^fpr/ { print $10; exit }')
[ -n "$fpr" ] || { echo "::error::KHOJ_SIGNING_KEY holds no private key"; exit 1; }
: > "$g/trusted.gpg"
found=false
for k in "$here"/updates/keys/*.asc; do
  [ -f "$k" ] || continue
  if grep -qx "$fpr" <<<"$(gpg --show-keys --with-colons "$k" | awk -F: '/^fpr/ { print $10 }')"; then found=true; fi
  gpg --dearmor < "$k" >> "$g/trusted.gpg"
done
if [ "$found" != true ]; then
  echo "::error::the signing key $fpr is not in updates/keys/; Khoj recovery would refuse the signature"; exit 1
fi
gpg --batch --yes --armor --local-user "$fpr" --detach-sign -o "$sums.asc" "$sums"
# Check it the way recovery does: gpgv with only the public keys from updates/keys/.
gpgv --keyring "$g/trusted.gpg" "$sums.asc" "$sums"
echo "gpg-sign: $sums.asc signed by $fpr"
