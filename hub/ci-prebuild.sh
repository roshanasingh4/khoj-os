#!/usr/bin/env bash
# Build what hub/ ships, on the GitHub Actions runner (never on a developer machine): hub/bin/khoj-hub.
# Run from the repo root.
set -euo pipefail
cd "$(dirname "$0")"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-hub ./cmd/khoj-hub
ls -l bin/khoj-hub
