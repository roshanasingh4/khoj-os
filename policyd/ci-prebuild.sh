#!/bin/sh
# Builds policyd/bin/khoj-policyd for the image (linux/amd64, static, no cgo).
# Run from the repository root on the CI runner, with Go installed.
set -eu
cd "$(dirname "$0")"
version=$(git describe --always --dirty 2>/dev/null || echo dev)
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.version=$version" -o bin/khoj-policyd ./cmd/khoj-policyd
ls -l bin/khoj-policyd
