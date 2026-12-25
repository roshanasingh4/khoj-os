#!/bin/sh
# Life-skills prebuild. Runs from the repo root on the Ubuntu runner (GitHub Actions only), with Go installed.
#   apps/life-skills/bin/khoj-lifeskills   the app server and My Documents API (Go, linux/amd64, static)
# Nothing is downloaded: every page, sample image and the PDF maker are in www/.
set -eu

# Never break the image build: if the build fails, leave the app out and exit 0 with a warning.
# KHOJ_STRICT=1 (set by .github/workflows/life-skills.yml) makes failures fatal instead.
if [ -z "${KHOJ_PREBUILD_INNER:-}" ]; then
  if KHOJ_PREBUILD_INNER=1 sh "$0" "$@"; then exit 0; fi
  rm -rf apps/life-skills/bin
  [ -n "${KHOJ_STRICT:-}" ] && exit 1
  echo "::warning::life-skills/ci-prebuild.sh failed; the life-skills app is left out of this image"
  exit 0
fi
HERE=apps/life-skills

mkdir -p "$HERE/bin"
(cd "$HERE/server" && go vet ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o ../bin/khoj-lifeskills .)
ls -l "$HERE/bin/khoj-lifeskills"
du -sh "$HERE/www"
