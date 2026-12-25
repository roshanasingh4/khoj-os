#!/bin/sh
# Runs on the build host (inside the debos machine) with ROOTDIR set to the image root, before the OSTree commit.
# Every component folder that has install-into-rootfs.sh gets to copy its files in (see docs/contracts.md).
# Folders that do not exist yet are simply skipped.
set -eu
cd "$RECIPEDIR/.."
export ROOTDIR
found=0
for s in */install-into-rootfs.sh; do
  [ -f "$s" ] || continue
  found=1
  echo "== component hook: $s"
  ( cd "$(dirname "$s")" && bash -eu ./install-into-rootfs.sh )
done
[ $found = 1 ] || echo "no component hooks found"
