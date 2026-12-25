#!/usr/bin/env bash
# Build what safety/ ships, on the GitHub Actions runner (never on a developer machine). Run from the repo root.
#   - safety/dist/blocklists/   the DNS blocklists, from pinned upstream lists (docs/contracts.md, "Safety blocklists")
#   - safety/dist/extension/    the Khoj Safety browser extension, packed and signed (CRX3), and the files installing it
# Options (environment):
#   KHOJ_STRICT=1                 fail when a blocklist source can't be fetched (default: warn, ship without lists)
#   KHOJ_SAFETY_CACHE=dir         download cache for the pinned lists (default safety/.work/sources)
#   KHOJ_SAFETY_EXTENSION_KEY     PEM key that signs the extension, so its id stays the same between builds.
#                                 Without it each build makes a new key (and a new id); nothing else depends on the id.
set -euo pipefail
cd "$(dirname "$0")/.."
S=$PWD/safety
mkdir -p "$S/bin" "$S/dist"

(cd "$S" && CGO_ENABLED=0 go build -trimpath -o bin/khoj-safety-build ./cmd/khoj-safety-build)

# The extension gets the same "Is this real?" code and data as the safety screens.
"$S/extension/prepare.sh"

cache=${KHOJ_SAFETY_CACHE:-$S/.work/sources}
if (cd "$S" && bin/khoj-safety-build lists -sources lists/sources.json -out dist/blocklists -cache "$cache"); then
  (cd "$S" && bin/khoj-safety-build check -dir dist/blocklists -max-total-mib 8 \
    -min gambling=20000,adult=40000,malware=50000,phishing=2000 \
    -blocked 1xbet.com,www.dafabet.com,stake.com -never scholarships.gov.in,ncert.nic.in,cybercrime.gov.in,wikipedia.org)
else
  rm -rf "$S/dist/blocklists"
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then echo "safety: blocklists failed" >&2; exit 1; fi
  echo "warning: safety blocklists could not be built; the image ships without them" >&2
fi

(cd "$S" && bin/khoj-safety-build crx -src extension -out dist/extension)
