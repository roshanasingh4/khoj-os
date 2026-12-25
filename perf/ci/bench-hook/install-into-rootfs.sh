#!/bin/sh
# PERF TEST BUILDS ONLY. perf.yml copies this folder to a top-level `zz-perf-bench/` (it runs after
# `zz-integration-test/`, the integration test hook, which this build also uses). Release images never contain it.
# It adds, under /usr only:
#   - /usr/lib/khoj-os-perf/probe on 0.0.0.0:18798 (one command per TCP connection, see probe)
#   - a forward 0.0.0.0:18733 -> 127.0.0.1:8733 (khoj-tutor), for QEMU hostfwd
#   - the test kiosk's throwaway browser profile on disk (/var/tmp) instead of /tmp, which is RAM (tmpfs) and would
#     count against the memory numbers
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
U=$ROOTDIR/usr/lib/systemd/system
P=$ROOTDIR/usr/lib/khoj-os-perf
install -d "$U/sockets.target.wants" "$P"
install -m 0755 "$HERE/probe" "$HERE/sampler" "$P/"

cat > "$U/khoj-perf-probe.socket" <<UNIT
[Unit]
Description=Perf test probe
[Socket]
ListenStream=0.0.0.0:18798
Accept=yes
[Install]
WantedBy=sockets.target
UNIT
cat > "$U/khoj-perf-probe@.service" <<UNIT
[Unit]
Description=Perf test probe
[Service]
ExecStart=/usr/lib/khoj-os-perf/probe
StandardInput=socket
StandardOutput=socket
StandardError=journal
UNIT
ln -sf ../khoj-perf-probe.socket "$U/sockets.target.wants/khoj-perf-probe.socket"

cat > "$U/khoj-perf-fwd-tutor.socket" <<UNIT
[Unit]
Description=Perf test forward 18733 -> 127.0.0.1:8733
[Socket]
ListenStream=0.0.0.0:18733
[Install]
WantedBy=sockets.target
UNIT
cat > "$U/khoj-perf-fwd-tutor.service" <<UNIT
[Unit]
Description=Perf test forward 18733 -> 127.0.0.1:8733
[Service]
ExecStart=/usr/lib/systemd/systemd-socket-proxyd 127.0.0.1:8733
UNIT
ln -sf ../khoj-perf-fwd-tutor.socket "$U/sockets.target.wants/khoj-perf-fwd-tutor.socket"

s=$ROOTDIR/usr/lib/khoj-os-test/khoj-session
if [ -f "$s" ] && grep -q /tmp/khoj-test-profile "$s"; then
  sed -i 's|/tmp/khoj-test-profile|/var/tmp/khoj-test-profile|' "$s"
  echo "zz-perf-bench: test browser profile -> /var/tmp"
else
  echo "zz-perf-bench: warning: no test session script with /tmp/khoj-test-profile; the profile stays where it is" >&2
fi

# The kiosk policies (overlay khoj-os-kiosk.json, policyd khoj-os.json) set DeveloperToolsAvailability 2, which hides
# every page from the DevTools protocol (/json/list is empty), so the bench could not reach the kiosk. Chromium lets
# the file that sorts last win, so this test-only file turns it back on. /etc here is still the build tree's /etc
# (ostree-prepare-tree.sh moves it to /usr/etc after the hooks).
install -d "$ROOTDIR/etc/khoj/policies/managed"
cat > "$ROOTDIR/etc/khoj/policies/managed/zz-perf-test.json" <<'JSON'
{ "DeveloperToolsAvailability": 1, "RemoteDebuggingAllowed": true }
JSON

# Browser flags to try (perf.yml input chromium_flags, written to ./extra-chromium-flags): added after --kiosk.
# --disable-features=/--enable-features= lists are merged into the session's own, since Chromium keeps only one.
if [ -s "$HERE/extra-chromium-flags" ] && [ -f "$s" ]; then
  read -r flags < "$HERE/extra-chromium-flags" || true
  for f in $flags; do
    case $f in
      --disable-features=*|--enable-features=*)
        k=${f%%=*}; v=${f#*=}
        if grep -q -- "$k=" "$s"; then sed -i "s|$k=|$k=$v,|" "$s"; else sed -i "s|--kiosk|--kiosk $f|" "$s"; fi ;;
      *) sed -i "s|--kiosk|--kiosk $f|" "$s" ;;
    esac
  done
  echo "zz-perf-bench: extra browser flags: $(cat "$HERE/extra-chromium-flags")"
  grep -n -- '--kiosk' "$s"
fi
echo "zz-perf-bench: installed"
