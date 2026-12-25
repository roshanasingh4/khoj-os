#!/bin/sh
# Builds khoj-impact into impact/bin/ for the image (run from the repo root by the image workflow, with Go installed).
set -eu
HERE=$(cd "$(dirname "$0")" && pwd)
cd "$HERE"
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-impact ./cmd/khoj-impact
ls -l bin/khoj-impact
