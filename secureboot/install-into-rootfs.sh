#!/bin/sh
# Puts the signed boot chain and the Secure Boot report into the image root ($ROOTDIR), before the OSTree commit.
#   /usr/lib/khoj-os/secureboot/install-esp.sh                the ESP tool (always; the updater runs it too)
#   /usr/lib/khoj-os/secureboot/{shim,mm,grub}ia32.efi        the 32-bit UEFI chain, when the prebuild found it
#   /usr/lib/khoj-os/secureboot/{shimx64,mmx64,grubx64}.efi   from ci-prebuild.sh (out/efi); install-esp.sh copies
#                                                             them from the deployed tree onto the ESP
#   mokutil                                                   Debian package, with apt from the local repository
#                                                             in out/debs (offline), like lang/
#   khoj-secureboot-report.service                            prints "khoj-os: secureboot: <mokutil --sb-state>"
#                                                             on ttyS0 (the CI boot test reads it)
# Without the prebuild outputs nothing is installed and the image keeps the unsigned GRUB (warning; fatal with
# KHOJ_STRICT=1). Writes nothing outside /usr except what dpkg itself records for mokutil.
set -eu
export DEBIAN_FRONTEND=noninteractive
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=$HERE/out
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/secureboot
UNITS=$R/usr/lib/systemd/system

# The ESP tool goes in always: the updater (khoj-update) runs it from the booted tree after each confirmed boot, and it
# changes nothing when the tree has no signed chain.
install -D -m 0755 "$HERE/install-esp.sh" "$R/usr/lib/khoj-os/secureboot/install-esp.sh"

if [ ! -s "$OUT/efi/shimx64.efi" ] || [ ! -s "$OUT/efi/grubx64.efi" ] || [ ! -s "$OUT/efi/mmx64.efi" ]; then
  echo "secureboot: no signed boot chain in secureboot/out/efi (run secureboot/ci-prebuild.sh); image keeps unsigned GRUB" >&2
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
fi

install -d -m 0755 "$LIB" "$UNITS/multi-user.target.wants"
for b in shimx64 mmx64 grubx64; do install -m 0644 "$OUT/efi/$b.efi" "$LIB/$b.efi"; done
# The 32-bit UEFI chain (Atom laptops), when the prebuild found it: all three or none.
if [ -s "$OUT/efi/shimia32.efi" ] && [ -s "$OUT/efi/mmia32.efi" ] && [ -s "$OUT/efi/grubia32.efi" ]; then
  for b in shimia32 mmia32 grubia32; do install -m 0644 "$OUT/efi/$b.efi" "$LIB/$b.efi"; done
fi
install -m 0644 "$OUT/efi/manifest.tsv" "$OUT/efi/signers.txt" "$LIB/"
install -m 0755 "$HERE/rootfs/sb-report" "$LIB/sb-report"
install -m 0644 "$HERE/rootfs/khoj-secureboot-report.service" "$UNITS/"
ln -sf ../khoj-secureboot-report.service "$UNITS/multi-user.target.wants/khoj-secureboot-report.service"

if [ ! -s "$OUT/debs/Packages" ]; then
  echo "secureboot: no mokutil package in out/debs; the report falls back to the SecureBoot EFI variable" >&2
  exit 0
fi
echo "== secureboot: mokutil from the local repository"
MOUNTED=""
REPO=/tmp/khoj-secureboot-repo
cleanup() {
  for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
  rm -rf "$R$REPO"
}
trap cleanup EXIT INT TERM
if [ -z "$R" ]; then
  inroot() { "$@"; }   # ROOTDIR=/ installs into the running system (CI containers)
else
  for d in proc sys dev; do
    if [ -d "$R/$d" ] && ! mountpoint -q "$R/$d"; then mount --bind "/$d" "$R/$d" && MOUNTED="$R/$d $MOUNTED"; fi
  done
  inroot() { chroot "$R" "$@"; }
fi
mkdir -p "$R$REPO/debs" "$R$REPO/lists/partial" "$R$REPO/archives/partial"
cp "$OUT"/debs/*.deb "$OUT/debs/Packages" "$OUT/debs/Release" "$R$REPO/debs/"
printf 'deb [trusted=yes] file:%s/debs ./\n' "$REPO" > "$R$REPO/sources.list"
APT_OPTS="-o Dir::Etc::SourceList=$REPO/sources.list -o Dir::Etc::SourceParts=/nonexistent
 -o Dir::State::Lists=$REPO/lists -o Dir::Cache::Archives=$REPO/archives -o Dir::Cache::pkgcache=
 -o Dir::Cache::srcpkgcache= -o APT::Get::List-Cleanup=0 -o Acquire::Languages=none"
# shellcheck disable=SC2086 # the option list is split on purpose
inroot apt-get -q $APT_OPTS update
# shellcheck disable=SC2086
inroot apt-get -q -y $APT_OPTS install --no-install-recommends mokutil
inroot mokutil --version || true
