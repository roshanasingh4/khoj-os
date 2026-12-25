#!/usr/bin/env bash
# Install Khoj OS exam mode into the image root ($ROOTDIR). Runs during the image build, after exam/ci-prebuild.sh.
# Writes only under $ROOTDIR/usr. khoj-exam-agent.service is enabled, but starts only on a PC set up for exams
# (/etc/khoj/exam.conf, or the state of an earlier exam); khoj-exam-agent.path starts it when exam.conf appears.
# khoj-exam-server.service is installed but left off, for the one teacher PC or hub that runs exams.
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
EXAM=$(cd "$(dirname "$0")" && pwd)

if [ ! -x "$EXAM/bin/khoj-exam" ]; then
  if command -v go >/dev/null; then
    (cd "$EXAM" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-exam ./cmd/khoj-exam)
  else
    echo "exam/bin/khoj-exam is missing: run exam/ci-prebuild.sh first" >&2; exit 1
  fi
fi

LIB=$ROOTDIR/usr/lib/khoj-os/exam
UNITS=$ROOTDIR/usr/lib/systemd/system
install -Dm755 "$EXAM/bin/khoj-exam" "$LIB/khoj-exam"
install -Dm644 "$EXAM/conf/exam.conf" "$LIB/exam.conf"
install -Dm644 "$EXAM/systemd/khoj-exam-agent.service" "$UNITS/khoj-exam-agent.service"
install -Dm644 "$EXAM/systemd/khoj-exam-agent.path" "$UNITS/khoj-exam-agent.path"
install -Dm644 "$EXAM/systemd/khoj-exam-server.service" "$UNITS/khoj-exam-server.service"
install -Dm644 "$EXAM/systemd/khoj-exam.tmpfiles" "$ROOTDIR/usr/lib/tmpfiles.d/khoj-exam.conf"
install -Dm644 "$EXAM/systemd/khoj-kiosk-exam.conf" "$UNITS/khoj-kiosk.service.d/60-khoj-exam.conf"
mkdir -p "$ROOTDIR/usr/bin"
ln -sf ../lib/khoj-os/exam/khoj-exam "$ROOTDIR/usr/bin/khoj-exam"

# Enable the agent without touching /etc: a wants link in /usr, plus presets for preset-all.
mkdir -p "$UNITS/multi-user.target.wants" "$UNITS/paths.target.wants"
ln -sf ../khoj-exam-agent.service "$UNITS/multi-user.target.wants/khoj-exam-agent.service"
ln -sf ../khoj-exam-agent.path "$UNITS/paths.target.wants/khoj-exam-agent.path"
install -Dm644 /dev/stdin "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-exam.preset" <<'PRESET'
enable khoj-exam-agent.service
enable khoj-exam-agent.path
disable khoj-exam-server.service
PRESET

# Pages: the exam page (student/) and the console (admin/). Both use the shared design system that web/ installs
# in /usr/share/khoj-os/www/shared, served from there (not copied).
WWW=$ROOTDIR/usr/share/khoj-os/exam
rm -rf "$WWW" && mkdir -p "$WWW"
cp -a "$EXAM/www/admin" "$EXAM/www/student" "$WWW/"
find "$WWW" -name '.*' -prune -exec rm -rf {} +
chmod -R a+rX,go-w "$WWW" "$LIB"

for need in usr/sbin/nft usr/bin/udevadm; do
  [ -e "$ROOTDIR/$need" ] || echo "note: /$need is not in the image yet; exam lockdown needs it (see docs/contracts.md)" >&2
done
echo "khoj-exam installed: $(du -sh "$LIB" | cut -f1) program, $(du -sh "$WWW" | cut -f1) pages"
