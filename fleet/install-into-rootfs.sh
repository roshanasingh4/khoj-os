#!/usr/bin/env bash
# Install Khoj lab reports into the image root ($ROOTDIR). Runs during the image build, after fleet/ci-prebuild.sh.
# Writes only under $ROOTDIR/usr. The agent is enabled on every computer; the collector starts with hub mode, or
# on a teacher's computer that someone enables it on.
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
FLEET=$(cd "$(dirname "$0")" && pwd)

for cmd in khoj-fleet-agent khoj-fleet-collect khoj-fleet-verify; do
  if [ ! -x "$FLEET/bin/$cmd" ]; then
    echo "fleet/bin/$cmd is missing: run fleet/ci-prebuild.sh first" >&2; exit 1
  fi
done

LIB=$ROOTDIR/usr/lib/khoj-os/fleet
UNITS=$ROOTDIR/usr/lib/systemd/system
install -Dm755 "$FLEET/bin/khoj-fleet-agent" "$LIB/khoj-fleet-agent"
install -Dm755 "$FLEET/bin/khoj-fleet-collect" "$LIB/khoj-fleet-collect"
install -Dm755 "$FLEET/bin/khoj-fleet-verify" "$ROOTDIR/usr/bin/khoj-fleet-verify"
install -Dm644 "$FLEET/conf/fleet.conf" "$LIB/fleet.conf"
for u in khoj-fleet-agent.service khoj-fleet-collect.service; do
  install -Dm644 "$FLEET/systemd/$u" "$UNITS/$u"
done
# The impact inbox's group, and the link that puts the hub's key where impact/ loads it.
install -Dm644 "$FLEET/systemd/khoj-fleet.sysusers" "$ROOTDIR/usr/lib/sysusers.d/khoj-fleet.conf"
install -Dm644 "$FLEET/systemd/khoj-fleet.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-fleet.conf"
# Commands for people at the computer: the fingerprint an inspector compares with the report.
mkdir -p "$ROOTDIR/usr/bin"
ln -sf ../lib/khoj-os/fleet/khoj-fleet-agent "$ROOTDIR/usr/bin/khoj-fleet-agent"
ln -sf ../lib/khoj-os/fleet/khoj-fleet-collect "$ROOTDIR/usr/bin/khoj-fleet-collect"

# Enable without touching /etc: wants links in /usr, plus a preset for preset-all.
mkdir -p "$UNITS/multi-user.target.wants" "$UNITS/khoj-hub.service.wants"
ln -sf ../khoj-fleet-agent.service "$UNITS/multi-user.target.wants/khoj-fleet-agent.service"
ln -sf ../khoj-fleet-collect.service "$UNITS/khoj-hub.service.wants/khoj-fleet-collect.service"
install -Dm644 /dev/stdin "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-fleet.preset" <<'PRESET'
enable khoj-fleet-agent.service
disable khoj-fleet-collect.service
PRESET
chmod -R a+rX,go-w "$LIB"

for need in usr/sbin/smartctl usr/bin/upsc; do
  [ -e "$ROOTDIR/$need" ] || echo "note: /$need is not in the image; lab reports will leave that reading out" >&2
done
echo "khoj-fleet installed: $(du -sh "$LIB" | cut -f1)"
