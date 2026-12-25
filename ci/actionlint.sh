#!/usr/bin/env bash
# actionlint on all workflows (with shellcheck for run: blocks, and ci/actionlint.yaml).
# STRICT=1 fails on findings; otherwise they are warnings (see ci/README.md).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
if ! compgen -G '.github/workflows/*.y*ml' >/dev/null; then echo "No workflows."; exit 0; fi
out=$(actionlint -no-color -config-file ci/actionlint.yaml -shellcheck "$(command -v shellcheck)") && status=0 || status=$?
[ -z "$out" ] && [ "$status" = 0 ] && { echo "actionlint: clean"; exit 0; }
level=warning; [ "${STRICT:-0}" = 1 ] && level=error
while IFS= read -r line; do
  if [[ $line =~ ^([^:]+\.ya?ml):([0-9]+):([0-9]+):\ (.*)$ ]]; then
    echo "::$level file=${BASH_REMATCH[1]},line=${BASH_REMATCH[2]},col=${BASH_REMATCH[3]},title=actionlint::${BASH_REMATCH[4]}"
  fi
  echo "$line"
done <<< "$out"
[ "${STRICT:-0}" = 1 ] && exit "$status"
echo "actionlint: findings above are warnings for now (STRICT=0)."
