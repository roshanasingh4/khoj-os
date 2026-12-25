#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by secureboot/ci-prebuild.sh with secureboot/ mounted at /sb.
# Downloads the signed shim, MokManager and GRUB, checks who signed them, and builds a local apt repository with
# mokutil (used by the boot report). Writes /sb/out (see ci-prebuild.sh).
set -euo pipefail
OUT=/sb/out
WORK=$(mktemp -d)
mkdir -p "$OUT/efi" "$OUT/debs"
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends sbsigntool binutils apt-utils dpkg-dev ca-certificates >/dev/null

echo "== signed boot chain"
cd "$WORK"
apt-get download -q shim-signed shim-helpers-amd64-signed grub-efi-amd64-signed
for d in ./*.deb; do dpkg-deb -x "$d" x; done
find x -name '*.efi*' | sort
pick() { # first candidate that is a regular file inside the unpacked packages
  for f in "$@"; do if [ -f "x/$f" ] && [ ! -L "x/$f" ]; then echo "x/$f"; return 0; fi; done
  echo "missing: $*" >&2; return 1
}
# shim-signed may ship the current shim as .latest (and an older one as .previous); take the current one.
shim=$(pick usr/lib/shim/shimx64.efi.signed.latest usr/lib/shim/shimx64.efi.signed)
mm=$(pick usr/lib/shim/mmx64.efi.signed.latest usr/lib/shim/mmx64.efi.signed)
grub=$(pick usr/lib/grub/x86_64-efi-signed/grubx64.efi.signed)
cp "$shim" "$OUT/efi/shimx64.efi"
cp "$mm" "$OUT/efi/mmx64.efi"
cp "$grub" "$OUT/efi/grubx64.efi"

: > "$OUT/efi/signers.txt"; : > "$OUT/efi/sbat.txt"
for b in shimx64 mmx64 grubx64; do
  { echo "== $b.efi"; sbverify --list "$OUT/efi/$b.efi"; } | tee -a "$OUT/efi/signers.txt"
  { echo "== $b.efi"; objcopy -O binary --only-section=.sbat "$OUT/efi/$b.efi" /dev/stdout | tr -d '\0'; } \
    >> "$OUT/efi/sbat.txt" || true
done
cat "$OUT/efi/sbat.txt"
# Firmware with the standard keys trusts the Microsoft UEFI CA (third-party CA); shim trusts Debian's CA.
grep -q 'Microsoft.*UEFI CA' <<<"$(sbverify --list "$OUT/efi/shimx64.efi")" ||
  { echo "shimx64.efi is not signed by the Microsoft UEFI CA" >&2; exit 1; }
for b in mmx64 grubx64; do
  grep -qi 'Debian Secure Boot' <<<"$(sbverify --list "$OUT/efi/$b.efi")" ||
    { echo "$b.efi is not signed by Debian" >&2; exit 1; }
done

echo "== mokutil (local apt repository)"
empty=$(mktemp -d); touch "$empty/status"
CACHE=$WORK/cache; mkdir -p "$CACHE/partial"
closure() { apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$CACHE" \
  install -y --no-install-recommends "$@" mokutil; }
closure -qq --download-only >/dev/null
# "Inst libc6 (2.41-12 Debian:13.2/stable [amd64])" -> libc6_2.41-12_amd64.deb (an epoch "1:" is "1%3a")
closure --simulate | sed -n 's/^Inst \([^ ]*\) (\([^ ]*\) .*\[\([a-z0-9]*\)\])$/\1 \2 \3/p' |
  while read -r p v a; do cp "$CACHE/${p}_${v/:/%3a}_${a}.deb" "$OUT/debs/"; done
(cd "$OUT/debs" && apt-ftparchive packages . > Packages && apt-ftparchive release . > Release)

{
  printf 'item\tversion\tsha256\n'
  for d in ./*.deb "$OUT"/debs/*.deb; do
    printf '%s\t%s\t%s\n' "$(dpkg-deb -f "$d" Package)" "$(dpkg-deb -f "$d" Version)" "$(sha256sum "$d" | cut -d' ' -f1)"
  done
  for b in shimx64 mmx64 grubx64; do printf '%s.efi\t-\t%s\n' "$b" "$(sha256sum "$OUT/efi/$b.efi" | cut -d' ' -f1)"; done
} > "$OUT/manifest.tsv"
cp "$OUT/manifest.tsv" "$OUT/efi/manifest.tsv"
[ -z "${OWNER:-}" ] || chown -R "$OWNER" "$OUT"
