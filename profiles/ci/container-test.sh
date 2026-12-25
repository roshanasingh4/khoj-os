#!/bin/bash
# Boots a systemd container laid out like the image and runs in-container.sh in it: real Linux users, the real
# kiosk unit with khoj-profiles' drop-ins, khoj-policyd for the guardian PIN, and nftables. CI only.
# Run from the repository root after policyd/ci-prebuild.sh and profiles/ci-prebuild.sh.
set -euo pipefail
out=${1:-profiles-test-out}
mkdir -p "$out"
docker build -q -f profiles/ci/Dockerfile -t khoj-profiles-test . >/dev/null
docker rm -f kp >/dev/null 2>&1 || true
docker run -d --name kp --privileged --cgroupns=private --tmpfs /run --tmpfs /run/lock --tmpfs /tmp khoj-profiles-test >/dev/null
status=0
docker exec kp bash /src/profiles/ci/in-container.sh || status=$?
docker exec kp journalctl --no-pager -o short-monotonic > "$out/journal.txt" 2>&1 || true
docker exec kp cat /run/khoj-ci/sessions.log > "$out/sessions.log" 2>&1 || true
docker exec kp cat /var/lib/khoj-profiles/state.json 2>/dev/null | jq 'del(.profiles[].pin_hash)' > "$out/state.json" || true
docker rm -f kp >/dev/null
exit "$status"
