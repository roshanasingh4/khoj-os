#!/usr/bin/env bash
# Print the commits a lint run must check, as a git revision range, to stdout.
# Push: BEFORE..SHA. First push of a branch, BEFORE all zeros, or BEFORE missing (force push): SHA only.
# Anything else (workflow_dispatch): SHA only. FULL_HISTORY=true: every commit reachable from SHA.
# LAST_GOOD (optional): the commit of the last run on the branch that ran to the end (ci/last-good.sh). Newer pushes cancel older lint runs, so a
# push's own BEFORE..SHA would leave the cancelled pushes' commits unchecked: when LAST_GOOD is an older ancestor than
# BEFORE, the range starts there instead.
set -euo pipefail
SHA=${SHA:?}
BEFORE=${BEFORE:-}
LAST_GOOD=${LAST_GOOD:-}
is_commit() { [ -n "$1" ] && ! [[ $1 =~ ^0+$ ]] && git cat-file -e "$1^{commit}" 2>/dev/null; }
if [ "${EVENT:-}" = push ] && is_commit "$LAST_GOOD" && [ "$(git rev-parse "$LAST_GOOD")" != "$(git rev-parse "$SHA")" ] &&
  git merge-base --is-ancestor "$LAST_GOOD" "$SHA"; then
  if ! is_commit "$BEFORE" || ! git merge-base --is-ancestor "$BEFORE" "$SHA" ||
    git merge-base --is-ancestor "$LAST_GOOD" "$BEFORE"; then
    BEFORE=$LAST_GOOD
  fi
fi
if [ "${FULL_HISTORY:-false}" = true ]; then
  echo "$SHA"
elif [ "${EVENT:-}" = push ] && [ -n "$BEFORE" ] && ! [[ $BEFORE =~ ^0+$ ]] &&
  git cat-file -e "$BEFORE^{commit}" 2>/dev/null && git merge-base --is-ancestor "$BEFORE" "$SHA"; then
  echo "$BEFORE..$SHA"
else
  echo "$SHA^!"
fi
