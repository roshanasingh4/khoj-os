#!/usr/bin/env bash
# Build what exam/ ships, on the GitHub Actions runner (never on a developer machine): exam/bin/khoj-exam.
# Run from the repo root.
set -euo pipefail
cd "$(dirname "$0")"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-exam ./cmd/khoj-exam
ls -l bin/khoj-exam
