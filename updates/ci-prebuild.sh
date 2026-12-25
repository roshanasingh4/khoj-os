#!/bin/sh
# Builds updates/bin/khoj-update-serve (the LAN mirror server) for the image: linux/amd64, static, no cgo.
# Run from the repository root on the CI runner, with Go installed (docs/contracts.md).
set -eu
cd "$(dirname "$0")"
mkdir -p bin
(cd serve && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../bin/khoj-update-serve .)
ls -l bin/khoj-update-serve
