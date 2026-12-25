#!/usr/bin/env bash
# Builds the classroom binaries into classroom/bin/ (GitHub Actions only; see docs/contracts.md):
#   bin/khoj-classroom-agent     on every lab PC
#   bin/khoj-classroom-teacher   on the teacher PC or the hub
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin
ver=$(git rev-parse --short HEAD 2>/dev/null || echo dev)
for c in khoj-classroom-agent khoj-classroom-teacher; do
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$ver" -o "bin/$c" "./cmd/$c"
done
ls -l bin
