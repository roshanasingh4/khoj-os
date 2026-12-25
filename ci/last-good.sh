#!/usr/bin/env bash
# Print the commit of the last "Lint and privacy" push run on main that ran to the end (passed or failed, not cancelled),
# for ci/commit-range.sh: its commits have been checked once. Prints nothing on any API error, and the range then falls
# back to BEFORE..SHA. Needs GH_TOKEN and REPO (owner/name).
set -euo pipefail
: "${REPO:?}"
gh api "repos/$REPO/actions/workflows/lint.yml/runs?branch=main&event=push&status=completed&per_page=20" \
  --jq '[.workflow_runs[] | select(.conclusion == "success" or .conclusion == "failure")][0].head_sha // empty' \
  2>/dev/null || true
