#!/bin/sh
# Prebuild for every offline app (docs/contracts.md: <folder>/ci-prebuild.sh). The image build only looks one folder
# deep, so this runs apps/wiki/ and apps/coding/. Run from the repo root. Each app's own script already leaves that
# app out (exit 0, with a warning) when a download fails, unless KHOJ_STRICT=1.
set -eu
for app in wiki coding; do
  echo "== apps/$app/ci-prebuild.sh"
  sh -eu "apps/$app/ci-prebuild.sh"
done
