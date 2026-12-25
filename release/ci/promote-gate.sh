#!/usr/bin/env bash
# Health gate before a promotion (docs/contracts.md, "Beta programme"): runs beta/release-gate.py on the channel and
# version being promoted. Used by release.yml before a beta or stable release; updates.yml's mode=promote can call it
# the same way.
#
#   release/ci/promote-gate.sh FROM_CHANNEL VERSION [FORCE]
#
# FROM_CHANNEL is the channel being promoted from (dev is called canary by updates/ and the health counts). VERSION is
# its os-release IMAGE_VERSION. Exit codes of release-gate.py: 0 promote; 1 do not promote (always stops, FORCE does
# not override it); 2 wait (not enough data) and 3 (the receiver could not be asked) stop unless FORCE is true.
# Without the repository variable KHOJ_HEALTH_URL there is no gate (a warning only), as the contract says.
set -euo pipefail
from=${1:?from channel} version=${2:?version} force=${3:-false}
if [ "$from" = dev ]; then from=canary; fi
summary() { if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then printf '%s\n' "$@" >> "$GITHUB_STEP_SUMMARY"; fi; }
if [ -z "${KHOJ_HEALTH_URL:-}" ]; then
  echo "::warning::KHOJ_HEALTH_URL is not set: no health gate before promoting $from $version"
  summary "### Release gate" "" "Not run: the repository variable KHOJ_HEALTH_URL is not set." ""
  exit 0
fi
rc=0
out=$(python3 beta/release-gate.py --channel "$from" --version "$version" 2>&1) || rc=$?
printf '%s\n' "$out"
summary "### Release gate ($from $version, exit $rc)" "" "$out" ""
case $rc in
  0) echo "release gate: promote $from $version" ;;
  1) echo "::error::release gate: do not promote $from $version (a health threshold is crossed)"; exit 1 ;;
  *)
    if [ "$force" = true ]; then
      echo "::warning::release gate said wait (exit $rc) for $from $version; overridden"
    else
      echo "::error::release gate: wait (exit $rc) for $from $version; run again later, or set the override input"
      exit 1
    fi
    ;;
esac
