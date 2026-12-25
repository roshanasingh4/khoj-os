#!/bin/sh
# CI only, inside a privileged container: open every exported task file in the LibreOffice that the install hook put
# into <rootdir>, save it again in LibreOffice's own way, and render the starter files to PNG for review.
#   lo-roundtrip.sh <rootdir> <files dir> <out dir>
set -eu
R=$1 IN=$2 OUT=$3
mkdir -p "$R/tmp/rt/in" "$R/tmp/rt/out" "$R/tmp/rt/png" "$OUT" "$OUT/../shots"
cp "$IN"/* "$R/tmp/rt/in/"
mount -t proc proc "$R/proc"
mount --bind /dev "$R/dev"
trap 'umount -l "$R/proc" "$R/dev" 2>/dev/null || true' EXIT
lo() { chroot "$R" /usr/bin/env HOME=/tmp/rt/home LC_ALL=C.UTF-8 SAL_USE_VCLPLUGIN=svp /usr/lib/libreoffice/program/soffice --headless --norestore "$@"; }
for ext in odt ods odp; do
  for f in "$R"/tmp/rt/in/*."$ext"; do
    [ -e "$f" ] || continue
    lo --convert-to "$ext" --outdir /tmp/rt/out "/tmp/rt/in/${f##*/}"
  done
done
for f in "$R"/tmp/rt/in/*.starter.* "$R"/tmp/rt/in/*.solved.*; do
  lo --convert-to png --outdir /tmp/rt/png "/tmp/rt/in/${f##*/}" >/dev/null 2>&1 || echo "no png for ${f##*/}"
done
cp "$R"/tmp/rt/out/* "$OUT/"
for p in "$R"/tmp/rt/png/*.png; do cp "$p" "$OUT/../shots/libreoffice-$(basename "$p")"; done
ls -l "$OUT"
n_in=$(find "$IN" -type f | wc -l); n_out=$(find "$OUT" -type f | wc -l)
echo "LibreOffice re-saved $n_out of $n_in files"
[ "$n_in" = "$n_out" ]
