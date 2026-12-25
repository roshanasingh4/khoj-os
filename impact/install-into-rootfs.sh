#!/bin/sh
# Installs the impact reports into the image root. Run by the image build with ROOTDIR set, after ci-prebuild.sh.
#   /usr/lib/khoj-os/impact/khoj-impact        release, verify, check and serve (see impact/METHOD.md)
#   /usr/lib/khoj-os/impact/impact.json        the published privacy settings (a school's /etc/khoj/impact.json goes over them)
#   /usr/share/khoj-os/impact/www/             the read-only learning report page (mounted by the school dashboard at /impact/)
#   /usr/lib/systemd/system/khoj-impact*.      the page on 127.0.0.1:8752 and the nightly release, both only once a
#                                              school has opted in (ConditionPathExists=/etc/khoj/impact.json)
#   /usr/lib/sysusers.d/, /usr/lib/tmpfiles.d/ the khoj-impact user and /var/lib/khoj-impact/{inbox,reports}
# Without the prebuild output the image still builds; KHOJ_STRICT=1 makes that fatal.
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
if [ ! -x "$HERE/bin/khoj-impact" ]; then
  echo "impact: run impact/ci-prebuild.sh first; impact reports are not installed" >&2
  [ -z "${KHOJ_STRICT:-}" ] || exit 1
  exit 0
fi
LIB=$ROOTDIR/usr/lib/khoj-os/impact
WWW=$ROOTDIR/usr/share/khoj-os/impact/www
UNITS=$ROOTDIR/usr/lib/systemd/system
install -d -m 0755 "$LIB" "$WWW" "$UNITS" "$ROOTDIR/usr/lib/sysusers.d" "$ROOTDIR/usr/lib/tmpfiles.d"
install -m 0755 "$HERE/bin/khoj-impact" "$LIB/khoj-impact"
install -m 0644 "$HERE/impact.json" "$LIB/impact.json"
for f in index.html impact.js impact.css; do install -m 0644 "$HERE/www/$f" "$WWW/$f"; done
for u in khoj-impact.service khoj-impact-release.service khoj-impact-release.timer; do
  install -m 0644 "$HERE/systemd/$u" "$UNITS/$u"
done
install -m 0644 "$HERE/systemd/khoj-impact.sysusers" "$ROOTDIR/usr/lib/sysusers.d/khoj-impact.conf"
install -m 0644 "$HERE/systemd/khoj-impact.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-impact.conf"
if [ "$ROOTDIR" = / ]; then
  systemctl enable khoj-impact.service khoj-impact-release.timer
elif command -v systemctl >/dev/null 2>&1; then
  systemctl --root="$ROOTDIR" enable khoj-impact.service khoj-impact-release.timer
else
  install -d "$ROOTDIR/etc/systemd/system/multi-user.target.wants" "$ROOTDIR/etc/systemd/system/timers.target.wants"
  ln -sf /usr/lib/systemd/system/khoj-impact.service "$ROOTDIR/etc/systemd/system/multi-user.target.wants/khoj-impact.service"
  ln -sf /usr/lib/systemd/system/khoj-impact-release.timer "$ROOTDIR/etc/systemd/system/timers.target.wants/khoj-impact-release.timer"
fi
du -sh "$LIB" "$WWW"
