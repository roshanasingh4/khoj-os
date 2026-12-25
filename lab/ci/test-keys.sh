#!/usr/bin/env bash
# lab.yml (CI only): make two throw-away signing keys for the signature tests (L2, L3). DIR/trusted signs as the
# Khoj OS key would (its public key, written to PUBKEY, goes into the test image's trusted keys); DIR/untrusted is a
# key the image does not trust. Both live only in this job.
set -euo pipefail
dir=${1:?usage: test-keys.sh DIR PUBKEY}; pub=${2:?usage: test-keys.sh DIR PUBKEY}
for k in trusted untrusted; do
  install -d -m 0700 "$dir/$k"
  GNUPGHOME=$dir/$k gpg --batch --quiet --pinentry-mode loopback --passphrase '' --quick-gen-key "Khoj lab CI $k" ed25519 sign never
done
GNUPGHOME=$dir/trusted gpg --batch --armor --export > "$pub"
grep -q 'BEGIN PGP PUBLIC KEY BLOCK' "$pub"
echo "test keys in $dir; trusted public key in $pub"
