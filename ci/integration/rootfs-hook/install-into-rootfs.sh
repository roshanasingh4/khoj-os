#!/bin/sh
# TEST BUILDS ONLY. The integration workflow copies this folder to a top-level `zz-integration-test/` before debos runs,
# so the image's own run-component-hooks.sh picks it up last. Release images never contain it.
# It adds, under /usr only:
#   - the kiosk browser started with Chromium remote debugging on 127.0.0.1:9222 (a throwaway profile in /tmp)
#   - systemd-socket-proxyd forwards 0.0.0.0:{18730,18731,19222} -> 127.0.0.1:{8730,8731,9222}, for QEMU hostfwd
#   - 0.0.0.0:18799 dumps the boot journal and failed units (one dump per TCP connection)
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
U=$ROOTDIR/usr/lib/systemd/system
T=$ROOTDIR/usr/lib/khoj-os-test
install -d "$U" "$T" "$U/sockets.target.wants" "$U/khoj-kiosk.service.d"

# 1. Kiosk with remote debugging. Patch a copy of whatever session script khoj-kiosk.service runs.
unit=$U/khoj-kiosk.service
[ -f "$unit" ] || { echo "zz-integration-test: $unit missing" >&2; exit 1; }
exec_line=$(grep -E '^ExecStart=' "$unit" | tail -1)
session=$(echo "$exec_line" | awk '{print $NF}')
[ -f "$ROOTDIR$session" ] || { echo "zz-integration-test: session script $session not found" >&2; exit 1; }
FLAGS='--remote-debugging-port=9222 --user-data-dir=/tmp/khoj-test-profile'
if grep -q -- '--kiosk' "$ROOTDIR$session"; then
  sed "s|--kiosk|--kiosk $FLAGS|" "$ROOTDIR$session" > "$T/khoj-session"
elif grep -q "exec \"\\\$b\"" "$ROOTDIR$session"; then
  sed "s|exec \"\\\$b\"|exec \"\$b\" $FLAGS|" "$ROOTDIR$session" > "$T/khoj-session"
else
  echo "zz-integration-test: no place to add the remote debugging flags in $session" >&2; exit 1
fi
grep -q -- '--remote-debugging-port' "$T/khoj-session"
chmod 0755 "$T/khoj-session"
new_exec=$(echo "$exec_line" | sed "s|$session\$|/usr/lib/khoj-os-test/khoj-session|")
cat > "$U/khoj-kiosk.service.d/99-khoj-integration-test.conf" <<UNIT
# Integration test build only (ci/integration/rootfs-hook).
[Service]
ExecStartPre=+/usr/bin/sh -c 'echo "khoj-os-test: test build, remote debugging on" > /dev/ttyS0 || true'
ExecStart=
$new_exec
UNIT
echo "zz-integration-test: kiosk -> $new_exec"

# 2. Forwards for QEMU hostfwd.
fwd() { # name listen-port target
  cat > "$U/khoj-test-fwd-$1.socket" <<UNIT
[Unit]
Description=Integration test forward $2 -> $3
[Socket]
ListenStream=0.0.0.0:$2
[Install]
WantedBy=sockets.target
UNIT
  cat > "$U/khoj-test-fwd-$1.service" <<UNIT
[Unit]
Description=Integration test forward $2 -> $3
[Service]
ExecStart=/usr/lib/systemd/systemd-socket-proxyd $3
UNIT
  ln -sf "../khoj-test-fwd-$1.socket" "$U/sockets.target.wants/khoj-test-fwd-$1.socket"
}
fwd web 18730 127.0.0.1:8730
fwd policyd 18731 127.0.0.1:8731
fwd cdp 19222 127.0.0.1:9222

# 3. Journal dump.
install -m 0755 "$HERE/debug-dump" "$T/debug-dump"
cat > "$U/khoj-test-debug.socket" <<UNIT
[Unit]
Description=Integration test journal dump
[Socket]
ListenStream=0.0.0.0:18799
Accept=yes
[Install]
WantedBy=sockets.target
UNIT
cat > "$U/khoj-test-debug@.service" <<UNIT
[Unit]
Description=Integration test journal dump
[Service]
ExecStart=/usr/lib/khoj-os-test/debug-dump
StandardInput=socket
StandardOutput=socket
StandardError=socket
UNIT
ln -sf ../khoj-test-debug.socket "$U/sockets.target.wants/khoj-test-debug.socket"
echo "zz-integration-test: installed"
