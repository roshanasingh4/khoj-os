#!/bin/sh
# Installs the classroom tools into the image root ($ROOTDIR). Writes only under $ROOTDIR/usr (docs/contracts.md):
#   /usr/lib/khoj-classroom/{khoj-classroom-agent,khoj-classroom-teacher}
#   /usr/share/khoj-os/classroom/www/      the classroom pages (khoj-web serves them at /classroom/)
#   /usr/lib/systemd/system/khoj-classroom-{agent,teacher}.service, khoj-classroom-agent.{socket,path}: the agent
#     starts on the kiosk's first request (the socket, enabled for sockets.target) or at boot on a PC in a class
#     (the path, enabled for paths.target), not for multi-user.target
#   /usr/lib/sysusers.d/khoj-classroom.conf, /usr/lib/tmpfiles.d/khoj-classroom.conf
# Without the binaries from ci-prebuild.sh it installs nothing and exits 0, so the image still builds.
# Set KHOJ_CLASSROOM_REQUIRED=1 to make that an error.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)

for b in khoj-classroom-agent khoj-classroom-teacher; do
  if [ ! -x "$here/bin/$b" ]; then
    if [ "${KHOJ_CLASSROOM_REQUIRED:-0}" = 1 ]; then echo "khoj-classroom: bin/$b is missing (run classroom/ci-prebuild.sh)" >&2; exit 1; fi
    echo "khoj-classroom: bin/$b is missing; skipping the classroom tools"
    exit 0
  fi
done

L="$ROOTDIR/usr/lib/khoj-classroom"
W="$ROOTDIR/usr/share/khoj-os/classroom/www"
U="$ROOTDIR/usr/lib/systemd/system"
install -d -m 0755 "$L" "$W" "$U/sockets.target.wants" "$U/paths.target.wants" "$ROOTDIR/usr/lib/sysusers.d" \
  "$ROOTDIR/usr/lib/tmpfiles.d" "$ROOTDIR/usr/lib/systemd/system-preset"
install -m 0755 "$here/bin/khoj-classroom-agent" "$here/bin/khoj-classroom-teacher" "$L/"
cp -R "$here/www/." "$W/"
find "$W" -name '.*' -prune -exec rm -rf {} +
chmod -R a+rX,go-w "$W"
install -m 0644 "$here/systemd/khoj-classroom-agent.service" "$here/systemd/khoj-classroom-agent.socket" \
  "$here/systemd/khoj-classroom-agent.path" "$here/systemd/khoj-classroom-teacher.service" "$U/"
install -m 0644 "$here/systemd/khoj-classroom.sysusers" "$ROOTDIR/usr/lib/sysusers.d/khoj-classroom.conf"
install -m 0644 "$here/systemd/khoj-classroom.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-classroom.conf"
ln -sf ../khoj-classroom-agent.socket "$U/sockets.target.wants/khoj-classroom-agent.socket"
ln -sf ../khoj-classroom-agent.path "$U/paths.target.wants/khoj-classroom-agent.path"
printf 'enable khoj-classroom-agent.socket\nenable khoj-classroom-agent.path\ndisable khoj-classroom-teacher.service\n' \
  > "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-classroom.preset"
echo "khoj-classroom: installed (agent on demand: socket and path enabled; teacher server installed for the hub or a teacher PC)"
