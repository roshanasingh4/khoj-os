#!/usr/bin/env bash
# Build what installer/ ships, on the GitHub Actions runner (never on a developer machine): installer/bin/khoj-installer.
# Run from the repo root.
set -euo pipefail
cd "$(dirname "$0")"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags="-s -w -X main.version=${GITHUB_SHA:-dev} -X main.testPubKey=${KHOJ_INSTALLER_TEST_PUBKEY:-}" \
  -o bin/khoj-installer .
ls -l bin/khoj-installer
