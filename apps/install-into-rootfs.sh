#!/bin/sh
# Installs every offline app into the image root ($ROOTDIR); see docs/contracts.md. The image build only looks one
# folder deep, so this runs every apps/<app>/install-into-rootfs.sh (wiki and coding first, then the rest by name).
# An app whose prebuild outputs are missing is skipped by its own script.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
for app in wiki coding $(cd "$here" && for d in */install-into-rootfs.sh; do echo "${d%%/*}"; done); do
  case " ${done_apps:-} " in *" $app "*) continue ;; esac
  done_apps="${done_apps:-} $app"
  [ -f "$here/$app/install-into-rootfs.sh" ] || continue
  echo "== apps/$app/install-into-rootfs.sh"
  ( cd "$here/$app" && bash -eu ./install-into-rootfs.sh )
done
