#!/bin/sh
# Typing and office skills prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only), with Go.
#   apps/skills-typing/bin/khoj-skills   the local server (Go, linux/amd64, static)
# The pages in www/ need no build step. Nothing is downloaded here; LibreOffice comes from Debian at install time.
set -eu
HERE=apps/skills-typing
if [ -z "${KHOJ_PREBUILD_INNER:-}" ]; then
  if KHOJ_PREBUILD_INNER=1 sh "$0" "$@"; then exit 0; fi
  rm -rf "${HERE:?}/bin"
  [ -n "${KHOJ_STRICT:-}" ] && exit 1
  echo "::warning::skills-typing/ci-prebuild.sh failed; the typing tutor is left out of this image"
  exit 0
fi
mkdir -p "$HERE/bin"
(cd "$HERE/server" && go vet ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o ../bin/khoj-skills .)
ls -l "$HERE/bin/khoj-skills"
