#!/usr/bin/env bash
# Print the commits a lint run must check, as a git revision range, to stdout.
# Push: BEFORE..SHA. First push of a branch, BEFORE all zeros, or BEFORE missing (force push): SHA only.
# Anything else (workflow_dispatch): SHA only. FULL_HISTORY=true: every commit reachable from SHA.
set -euo pipefail
SHA=${SHA:?}
BEFORE=${BEFORE:-}
if [ "${FULL_HISTORY:-false}" = true ]; then
  echo "$SHA"
elif [ "${EVENT:-}" = push ] && [ -n "$BEFORE" ] && ! [[ $BEFORE =~ ^0+$ ]] &&
  git cat-file -e "$BEFORE^{commit}" 2>/dev/null && git merge-base --is-ancestor "$BEFORE" "$SHA"; then
  echo "$BEFORE..$SHA"
else
  echo "$SHA^!"
fi
