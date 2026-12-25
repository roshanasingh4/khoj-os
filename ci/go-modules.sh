#!/usr/bin/env bash
# Print the directories of all tracked Go modules (one per line), skipping vendor/ and testdata/.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
git ls-files -- 'go.mod' '*/go.mod' | grep -vE '(^|/)(vendor|testdata)/' | xargs -r -n1 dirname | sort -u
