#!/usr/bin/env bash
# TEST IMAGES ONLY. lab.yml copies this folder to a top-level `zz-lab-test/` before debos runs, so the image's
# own run-component-hooks.sh picks it up last. The image it goes into is booted inside the lab.yml job and never
# uploaded. It adds, under /usr only:
#   - a root command channel on TCP 18722 (one script per connection), reached through QEMU hostfwd
#   - a simulated UPS (NUT dummy-ups) for khoj-ups.service, starting "on mains power"
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
U=$ROOTDIR/usr/lib/systemd/system
T=$ROOTDIR/usr/lib/khoj-lab-test
install -d "$U/sockets.target.wants" "$U/khoj-ups.service.d" "$T"
install -m 0755 "$HERE/cmd" "$T/cmd"
printf 'ups.status: OL\nbattery.charge: 100\nups.mfr: Khoj lab test\n' > "$T/ups-online.dev"
cat > "$U/khoj-lab-test.socket" <<UNIT
[Unit]
Description=Khoj lab test channel (test images only)
[Socket]
ListenStream=0.0.0.0:18722
Accept=yes
[Install]
WantedBy=sockets.target
UNIT
cat > "$U/khoj-lab-test@.service" <<UNIT
[Unit]
Description=Khoj lab test command (test images only)
DefaultDependencies=no
[Service]
ExecStart=/usr/lib/khoj-lab-test/cmd
StandardInput=socket
StandardOutput=socket
StandardError=socket
UNIT
ln -sf ../khoj-lab-test.socket "$U/sockets.target.wants/khoj-lab-test.socket"
cat > "$U/khoj-ups.service.d/90-khoj-lab-test.conf" <<UNIT
# Test images only (lab/ci/test-hook): a simulated UPS; the test writes its state to /run/khoj-lab/nut/test-ups.dev.
[Service]
Environment=KHOJ_UPS_TEST_DEV=/usr/lib/khoj-lab-test/ups-online.dev KHOJ_UPS_SAVE_SECONDS=3
UNIT
echo "zz-lab-test: installed"
