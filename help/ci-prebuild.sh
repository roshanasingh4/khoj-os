#!/usr/bin/env bash
# Build the OS Help app from docs/guides into help/dist/www/help (static pages, English and Hindi).
# Runs on the CI runner before the image build (see docs/contracts.md). KHOJ_HELP_SHOTS, if set, is a folder of
# <id>.<lang>.png screenshots to show in the guides (docs/guides/ci/pull-shots.sh makes one).
set -euo pipefail
HELP=$(cd "$(dirname "$0")" && pwd)
cd "$HELP"
args=(-out "$HELP/dist/www/help")
if [ -n "${KHOJ_HELP_SHOTS:-}" ]; then args+=(-shots "$KHOJ_HELP_SHOTS"); fi
go run ./cmd/khoj-help-build "${args[@]}"
