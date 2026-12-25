#!/bin/sh
# Beta programme prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only), with Go installed.
#   beta/bin/khoj-beta   the service on 127.0.0.1:8756 (Send feedback, Software updates, health counts), linux/amd64
# The feedback receiver (beta/server/) runs on a server, not in the image; beta.yml builds and tests it.
set -eu
# Never break the image build: if the build fails, leave the app out and exit 0 with a warning.
# KHOJ_STRICT=1 (set by .github/workflows/beta.yml) makes failures fatal instead.
if [ -z "${KHOJ_PREBUILD_INNER:-}" ]; then
  if KHOJ_PREBUILD_INNER=1 sh "$0" "$@"; then exit 0; fi
  rm -rf beta/bin
  [ -n "${KHOJ_STRICT:-}" ] && exit 1
  echo "::warning::beta/ci-prebuild.sh failed; Send feedback and Software updates are left out of this image"
  exit 0
fi
mkdir -p beta/bin
(cd beta && go vet ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-beta ./device)
ls -l beta/bin/khoj-beta
