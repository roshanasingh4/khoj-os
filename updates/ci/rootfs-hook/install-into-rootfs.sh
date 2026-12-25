#!/bin/sh
# TEST BUILDS ONLY. .github/workflows/updates.yml copies this folder to a top-level zz-updates-test/ (with the
# workflow's throwaway public key as ci-key.asc) before debos runs, so the image's own run-component-hooks.sh runs
# it after updates/install-into-rootfs.sh. Release images never contain it. It changes, under /usr only:
#   - the trusted update key: only the CI run's throwaway key
#   - shorter waits (idle 1 minute, boot confirmation 150 s, checks every minute)
#   - the "internet" is the CI runner (http://10.0.2.2:8741/repo), and updates start paused
#   - khoj-update-ci-agent: the test switches metered and paused through it (see that file)
#   - every khoj-update log line also on the serial console
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)
K=$ROOTDIR/usr/share/khoj-os/updates/keys
U=$ROOTDIR/usr/lib/systemd/system
[ -f "$here/ci-key.asc" ] || { echo "zz-updates-test: ci-key.asc missing" >&2; exit 1; }
rm -f "$K"/*.asc
install -m 0644 "$here/ci-key.asc" "$K/ci-test-key.asc"

mkdir -p "$ROOTDIR/usr/lib/khoj-os/updates/update.conf.d" "$U/khoj-update.timer.d" "$U/khoj-update-apply.timer.d"
cat > "$ROOTDIR/usr/lib/khoj-os/updates/update.conf.d/50-ci-test.conf" <<'CONF'
# updates.yml test build only.
INTERNET_URL=http://10.0.2.2:8741/repo
PAUSED=1
IDLE_MINUTES=1
BOOT_CONFIRM_SECONDS=150
SERIAL_LOG_ALL=1
CONF
cat > "$U/khoj-update.timer.d/50-ci-test.conf" <<'UNIT'
# updates.yml test build only.
[Timer]
OnBootSec=
OnBootSec=60s
OnUnitActiveSec=
OnUnitActiveSec=60s
RandomizedDelaySec=0
AccuracySec=1s
UNIT
cat > "$U/khoj-update-apply.timer.d/50-ci-test.conf" <<'UNIT'
# updates.yml test build only.
[Timer]
OnBootSec=
OnBootSec=30s
OnUnitActiveSec=
OnUnitActiveSec=30s
AccuracySec=1s
UNIT
install -D -m 0755 "$here/khoj-update-ci-agent" "$ROOTDIR/usr/lib/khoj-os-test/khoj-update-ci-agent"
cat > "$U/khoj-update-ci-agent.service" <<'UNIT'
# updates.yml test build only.
[Unit]
Description=Khoj OS updates CI test agent (test builds only)
After=NetworkManager.service

[Service]
ExecStart=/usr/lib/khoj-os-test/khoj-update-ci-agent
Restart=always

[Install]
WantedBy=multi-user.target
UNIT
systemctl --root="$ROOTDIR" enable khoj-update-ci-agent.service
echo "zz-updates-test: test key, short timers and the test agent installed"
