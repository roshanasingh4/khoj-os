#!/bin/sh
# Installs the school dashboard into the image root ($ROOTDIR). Writes only under $ROOTDIR/usr (docs/contracts.md):
#   /usr/lib/khoj-school/khoj-school
#   /usr/lib/systemd/system/khoj-school.service (installed, not enabled: a school hub enables it)
#   /usr/lib/sysusers.d/khoj-school.conf, /usr/lib/tmpfiles.d/khoj-school.conf
#   /usr/share/khoj-os/school/keys/   (empty; a school's image may add its dashboard key here)
# Without the binary from ci-prebuild.sh it installs nothing and exits 0, so the image still builds.
# Set KHOJ_SCHOOL_REQUIRED=1 to make that an error.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
here=$(cd "$(dirname "$0")" && pwd)

if [ ! -x "$here/bin/khoj-school" ]; then
  if [ "${KHOJ_SCHOOL_REQUIRED:-0}" = 1 ]; then echo "khoj-school: bin/khoj-school is missing (run school/ci-prebuild.sh)" >&2; exit 1; fi
  echo "khoj-school: bin/khoj-school is missing; skipping the school dashboard"
  exit 0
fi

L="$ROOTDIR/usr/lib/khoj-school"
U="$ROOTDIR/usr/lib/systemd/system"
install -d -m 0755 "$L" "$U" "$ROOTDIR/usr/lib/sysusers.d" "$ROOTDIR/usr/lib/tmpfiles.d" "$ROOTDIR/usr/lib/systemd/system-preset" \
  "$ROOTDIR/usr/share/khoj-os/school/keys"
install -m 0755 "$here/bin/khoj-school" "$L/"
install -m 0644 "$here/systemd/khoj-school.service" "$U/"
install -m 0644 "$here/systemd/khoj-school.sysusers" "$ROOTDIR/usr/lib/sysusers.d/khoj-school.conf"
install -m 0644 "$here/systemd/khoj-school.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-school.conf"
printf 'disable khoj-school.service\n' > "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-school.preset"
echo "khoj-school: installed (not enabled; enable it on the school hub)"
