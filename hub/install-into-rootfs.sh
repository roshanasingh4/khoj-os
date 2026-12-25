#!/usr/bin/env bash
# Install Khoj OS hub mode into the image root ($ROOTDIR). Runs during the image build, after hub/ci-prebuild.sh.
# Writes only under $ROOTDIR/usr. Only khoj-hub-ctl's socket and path unit are enabled; the hub itself stays off until a teacher
# (or the policy) turns it on.
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HUB=$(cd "$(dirname "$0")" && pwd)

if [ ! -x "$HUB/bin/khoj-hub" ]; then
  if command -v go >/dev/null; then
    (cd "$HUB" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-hub ./cmd/khoj-hub)
  else
    echo "hub/bin/khoj-hub is missing: run hub/ci-prebuild.sh first" >&2; exit 1
  fi
fi

LIB=$ROOTDIR/usr/lib/khoj-os/hub
UNITS=$ROOTDIR/usr/lib/systemd/system
install -Dm755 "$HUB/bin/khoj-hub" "$LIB/khoj-hub"
for f in khoj-hub-net khoj-hub-dns-start khoj-hub-wiki-start; do install -Dm755 "$HUB/sbin/$f" "$LIB/$f"; done
install -Dm644 "$HUB/conf/hub.conf" "$LIB/hub.conf"
for u in khoj-hub.service khoj-hub-net.service khoj-hub-dns.service khoj-hub-wiki.service khoj-hub-ctl.service \
  khoj-hub-ctl.socket khoj-hub-ctl.path khoj-hub-apps.service; do
  install -Dm644 "$HUB/systemd/$u" "$UNITS/$u"
done
# The classroom teacher server (classroom/) uses the hub's name for its links while the hub is on.
install -Dm644 "$HUB/systemd/khoj-classroom-teacher-hub.conf" \
  "$UNITS/khoj-classroom-teacher.service.d/50-khoj-hub.conf"
install -Dm644 "$HUB/systemd/50-khoj-hub.rules" "$ROOTDIR/usr/share/polkit-1/rules.d/50-khoj-hub.rules"

# Enable the switch without touching /etc: wants links in /usr, plus a preset for preset-all. The switch starts on
# demand (its socket, its path unit for the teacher's switch, khoj-policyd for a policy of "on") and exits when idle.
mkdir -p "$UNITS/multi-user.target.wants" "$UNITS/sockets.target.wants"
rm -f "$UNITS/multi-user.target.wants/khoj-hub-ctl.service"
ln -sf ../khoj-hub-ctl.socket "$UNITS/sockets.target.wants/khoj-hub-ctl.socket"
ln -sf ../khoj-hub-ctl.path "$UNITS/multi-user.target.wants/khoj-hub-ctl.path"
install -Dm644 /dev/stdin "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-hub.preset" <<'PRESET'
enable khoj-hub-ctl.socket
enable khoj-hub-ctl.path
disable khoj-hub-ctl.service
disable khoj-hub.service
disable khoj-hub-net.service
disable khoj-hub-dns.service
disable khoj-hub-wiki.service
disable khoj-hub-apps.service
PRESET

# Phone pages and the teacher view. They use the shared design system and the books UI that web/ installs in
# /usr/share/khoj-os/www, served from there (not copied).
WWW=$ROOTDIR/usr/share/khoj-os/hub
rm -rf "$WWW" && mkdir -p "$WWW"
cp -a "$HUB/www/phone" "$HUB/www/teacher" "$WWW/"
find "$WWW" -name '.*' -prune -exec rm -rf {} +
chmod -R a+rX,go-w "$WWW" "$LIB"

for need in usr/sbin/dnsmasq usr/bin/nmcli usr/sbin/nft usr/sbin/iw; do
  [ -e "$ROOTDIR/$need" ] || echo "note: /$need is not in the image yet; hub mode needs it (see docs/contracts.md)" >&2
done
echo "khoj-hub installed: $(du -sh "$LIB" | cut -f1) programs, $(du -sh "$WWW" | cut -f1) pages"
