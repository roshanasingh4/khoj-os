#!/usr/bin/env bash
# Builds khoj-requests for the image (GitHub Actions only, with Go): bin/khoj-requests (linux/amd64, CGO_ENABLED=0).
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-requests ./cmd/khoj-requests
ls -l bin/khoj-requests
