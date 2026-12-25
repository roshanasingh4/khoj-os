#!/usr/bin/env bash
# Builds the school dashboard into school/bin/ (GitHub Actions only; see docs/contracts.md):
#   bin/khoj-school             the dashboard (online server or school hub)
#   bin/khoj-school-simdevice   simulated computers, for CI and demos (not installed)
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin
ver=$(git rev-parse --short HEAD 2>/dev/null || echo dev)
for c in khoj-school khoj-school-simdevice; do
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$ver" -o "bin/$c" "./cmd/$c"
done
ls -l bin
