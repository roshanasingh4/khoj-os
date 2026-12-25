#!/bin/sh
# Installs the beta programme's service into the image root. Run by the image build with ROOTDIR set, after
# ci-prebuild.sh.
#   /usr/lib/khoj-os/beta/khoj-beta                 the service on 127.0.0.1:8756 (DynamicUser khoj-beta)
#   /usr/lib/khoj-os/beta/beta.conf                 FEEDBACK_URL and HEALTH_URL (/etc/khoj/beta.conf wins)
#   /usr/lib/khoj-os/beta/khoj-beta-open            opens Send feedback or Software updates as an app window
#   /usr/share/khoj-os/apps/beta/                   the pages: /feedback/, /updates/
#   /usr/share/khoj-os/apps.d/khoj-feedback.json    launcher entry for the shell
#   /usr/share/applications/khoj-feedback.desktop, khoj-software-updates.desktop, hicolor icon khoj-feedback
#   /usr/share/polkit-1/rules.d/50-khoj-beta.rules  may start khoj-update.service and khoj-update-approve.service
#   /usr/lib/systemd/system/khoj-beta.service       started on the first request by khoj-beta.socket (enabled for
#                                                   sockets.target) and about once an hour by khoj-beta-health.timer
#                                                   (enabled for timers.target), for the opt-in health counts
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
skip() { echo "beta: $1; not installed" >&2; [ -z "${KHOJ_STRICT:-}" ] || exit 1; exit 0; }
HERE=$(cd "$(dirname "$0")" && pwd)
SHARE=$ROOTDIR/usr/share/khoj-os/apps/beta
LIB=$ROOTDIR/usr/lib/khoj-os/beta

[ -x "$HERE/bin/khoj-beta" ] || skip "run beta/ci-prebuild.sh first"

install -d -m 0755 "$LIB" "$ROOTDIR/usr/lib/systemd/system" "$ROOTDIR/usr/share/khoj-os/apps.d" \
  "$ROOTDIR/usr/share/applications" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps" "$ROOTDIR/usr/share/polkit-1/rules.d"
install -m 0755 "$HERE/bin/khoj-beta" "$LIB/khoj-beta"
install -m 0755 "$HERE/launcher/khoj-beta-open" "$LIB/khoj-beta-open"
install -m 0644 "$HERE/beta.conf" "$LIB/beta.conf"
for u in khoj-beta.service khoj-beta.socket khoj-beta-health.timer; do
  install -m 0644 "$HERE/systemd/$u" "$ROOTDIR/usr/lib/systemd/system/$u"
done
install -m 0644 "$HERE/systemd/50-khoj-beta.rules" "$ROOTDIR/usr/share/polkit-1/rules.d/50-khoj-beta.rules"
install -m 0644 "$HERE/launcher/khoj-feedback.json" "$ROOTDIR/usr/share/khoj-os/apps.d/khoj-feedback.json"
install -m 0644 "$HERE/launcher/khoj-feedback.desktop" "$HERE/launcher/khoj-software-updates.desktop" "$ROOTDIR/usr/share/applications/"
install -m 0644 "$HERE/www/img/app.svg" "$ROOTDIR/usr/share/icons/hicolor/scalable/apps/khoj-feedback.svg"
rm -rf "$SHARE"
install -d -m 0755 "$SHARE"
cp -R "$HERE/www/." "$SHARE/"
find "$SHARE" -name '.*' -prune -exec rm -rf {} +
find "$SHARE" -type d -exec chmod 0755 {} + && find "$SHARE" -type f -exec chmod 0644 {} +

# Started on the first request, not at boot: the socket and the timer are enabled, the service is not.
if [ "$ROOTDIR" = / ]; then
  systemctl enable khoj-beta.socket khoj-beta-health.timer
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-beta.socket khoj-beta-health.timer
else
  install -d "$ROOTDIR/etc/systemd/system/sockets.target.wants" "$ROOTDIR/etc/systemd/system/timers.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-beta.socket "$ROOTDIR/etc/systemd/system/sockets.target.wants/khoj-beta.socket"
  ln -sf /usr/lib/systemd/system/khoj-beta-health.timer \
    "$ROOTDIR/etc/systemd/system/timers.target.wants/khoj-beta-health.timer"
fi
du -sh "$SHARE" "$LIB"
