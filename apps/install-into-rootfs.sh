#!/bin/sh
# Installs every offline app into the image root ($ROOTDIR); see docs/contracts.md. The image build only looks one
# folder deep, so this runs apps/wiki/ and apps/coding/. An app whose prebuild outputs are missing is skipped.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
for app in wiki coding; do
  echo "== apps/$app/install-into-rootfs.sh"
  ( cd "$here/$app" && sh -eu ./install-into-rootfs.sh )
done
