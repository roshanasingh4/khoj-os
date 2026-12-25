#!/bin/sh
# Prebuild for every offline app (docs/contracts.md: <folder>/ci-prebuild.sh). The image build only looks one folder
# deep, so this runs every apps/<app>/ci-prebuild.sh (wiki and coding first, then the rest by name). Run from the repo
# root. Each app's own script leaves that app out (exit 0, with a warning) when a download fails, unless KHOJ_STRICT=1.
# integration.yml runs the apps/<app>/ hooks as their own jobs and skips this file.
set -eu
for app in wiki coding $(cd apps && for d in */ci-prebuild.sh; do echo "${d%%/*}"; done); do
  case " ${done_apps:-} " in *" $app "*) continue ;; esac
  done_apps="${done_apps:-} $app"
  [ -f "apps/$app/ci-prebuild.sh" ] || continue
  echo "== apps/$app/ci-prebuild.sh"
  bash -eu "apps/$app/ci-prebuild.sh"
done
