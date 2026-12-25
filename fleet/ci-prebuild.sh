#!/usr/bin/env bash
# Build what fleet/ ships, on the GitHub Actions runner (never on a developer machine): the agent, the collector
# and the verifier for the image, in fleet/bin. The district server is built too, for its own release.
set -euo pipefail
cd "$(dirname "$0")"
VERSION=${KHOJ_FLEET_VERSION:-$(git describe --always --dirty 2>/dev/null || echo dev)}
for cmd in khoj-fleet-agent khoj-fleet-collect khoj-fleet-verify khoj-fleet-server; do
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o "bin/$cmd" "./cmd/$cmd"
done
ls -l bin/
