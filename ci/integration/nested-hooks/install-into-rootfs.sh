#!/bin/sh
# The image's run-component-hooks.sh only runs */install-into-rootfs.sh (one level). Components that keep their hooks one
# level deeper (apps/wiki/, apps/coding/) and have no top-level hook are run from here. The integration workflow copies
# this folder to a top-level `zy-nested-hooks/` in both the release and the test build.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
cd "$(dirname "$0")/.."
for s in */*/install-into-rootfs.sh; do
  [ -f "$s" ] || continue
  top=${s%%/*}
  case $top in zz-*|zy-*|ci|.*) continue ;; esac
  [ -f "$top/install-into-rootfs.sh" ] && continue
  echo "== nested component hook: $s"
  ( cd "$(dirname "$s")" && bash -eu ./install-into-rootfs.sh )
done
