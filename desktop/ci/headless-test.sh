#!/usr/bin/env bash
# The desktop session in a debian:trixie container, with labwc's headless backend, for screenshots (desktop.yml).
# Run as root from the repo root, after desktop/ci-prebuild.sh, with khoj-web built at desktop/.work/khoj-web:
#   docker run --rm --shm-size=1g -v "$PWD:/src" -w /src debian:trixie bash desktop/ci/headless-test.sh
# 1. installs the desktop with desktop/install-into-rootfs.sh (ROOTDIR=/), plus Chromium for the app windows
# 2. starts stand-ins: khoj-policyd (mock-policyd.py), NetworkManager, UPower and logind on a private system bus
#    (mock-system-bus.py), and the real khoj-web serving web/www
# 3. runs the session as the user "student" (ci/screens.sh), which writes desktop/.work/shots/*.png and logs
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
SRC=$PWD
OUT=$SRC/desktop/.work/shots
rm -rf "$OUT" && mkdir -p "$OUT"
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl dbus dbus-daemon python3 python3-dbus python3-gi \
  grim wlr-randr chromium alsa-utils fonts-noto-core fonts-noto-ui-core fontconfig procps psmisc xdg-utils desktop-file-utils \
  pipewire wireplumber gir1.2-gtk-4.0 >/dev/null
KHOJ_STRICT=1 ROOTDIR=/ sh -eu desktop/install-into-rootfs.sh
khoj-shell --version
labwc --version | head -1

id student >/dev/null 2>&1 || useradd -m -u 1000 -s /bin/sh student
export XDG_RUNTIME_DIR=/run/user/1000
install -d -m 0700 -o student -g student "$XDG_RUNTIME_DIR"
# A backlight to show the brightness slider (khoj-shell reads it from KHOJ_BACKLIGHT_DIR in this test).
install -d -o student /tmp/khoj-backlight/intel_backlight
echo 1000 > /tmp/khoj-backlight/intel_backlight/max_brightness
echo 720 > /tmp/khoj-backlight/intel_backlight/brightness
chown -R student /tmp/khoj-backlight

# Private "system" bus with the stand-ins.
# (A session-type bus only lets its own user in, so it runs as the student, like everything that uses it.)
runuser -u student -- dbus-daemon --session --address=unix:path=/tmp/system_bus_socket --fork --nopidfile
export DBUS_SYSTEM_BUS_ADDRESS=unix:path=/tmp/system_bus_socket
for _ in $(seq 20); do [ -S /tmp/system_bus_socket ] && break; sleep 0.2; done
runuser -u student -- env DBUS_SYSTEM_BUS_ADDRESS="$DBUS_SYSTEM_BUS_ADDRESS" \
  python3 -I desktop/ci/mock-system-bus.py > "$OUT/mock-system-bus.log" 2>&1 &
# The runner's snd-dummy card (desktop.yml), for the volume control.
if [ -d /dev/snd ]; then chmod 0666 /dev/snd/*; ls -l /dev/snd; else echo "no sound device: no volume control"; fi
cp desktop/ci/policy-state.json /tmp/policy.json
chmod 0666 /tmp/policy.json
# The exam ends at 11:00 today (local time): the blocked-app toast says so.
python3 -I -c "import json,datetime as D; d=json.load(open('/tmp/policy.json')); d['state']['policy']['exam_until']=D.datetime.now().astimezone().replace(hour=11, minute=0, second=0, microsecond=0).isoformat(); n=D.datetime.now().astimezone(); day=lambda k: (n.date()+D.timedelta(days=k)).isoformat(); d['start_feed']={'continue': {'title': 'Heat, page 45', 'detail': '6 of 15 pages in chapter 4', 'progress': 0.4, 'link': 'khoj://app/books'}, 'homework': [{'text': 'Maths: Exercise 4.2, questions 1 to 5', 'done': True}, {'text': 'Hindi: Lesson 3, questions 1 to 4', 'done': False}, {'text': 'Science: read 4.4 Transfer of heat', 'done': False}], 'homework_from': 'Notes', 'recent': [{'app': 'books', 'title': 'Heat, chapter 4', 'when': (n-D.timedelta(days=1)).isoformat(), 'link': 'khoj://app/books'}, {'app': 'files', 'title': 'Photosynthesis notes', 'when': (n-D.timedelta(days=2)).isoformat(), 'link': 'khoj://app/files?path=~/Downloads'}], 'events': [{'date': day(3), 'title': 'Hindi test', 'detail': 'Lessons 3 and 4', 'kind': 'test'}, {'date': day(15), 'title': 'Guru Purnima', 'detail': 'Festival', 'kind': 'festival'}], 'day_note': None}; json.dump(d, open('/tmp/policy.json','w'))"
python3 -I desktop/ci/mock-policyd.py /tmp/policy.json > "$OUT/mock-policyd.log" 2>&1 &
install -d -o student /tmp/books-state
runuser -u student -- desktop/.work/khoj-web -www web/www -books /tmp/no-books -books-state /tmp/books-state \
  -policyd http://127.0.0.1:8731 -no-system > "$OUT/khoj-web.log" 2>&1 &
for _ in $(seq 40); do
  curl -fsS -o /dev/null http://127.0.0.1:8731/v1/state && curl -fsS -o /dev/null http://127.0.0.1:8730/ && break
  sleep 0.5
done
curl -fsS http://127.0.0.1:8731/v1/state; echo

# khoj:// links (ci/screens.sh): a stand-in Files app, hidden from Start, that writes the arguments it got.
install -d -o student -g student /home/student/Downloads
install -d /usr/share/khoj-os/desktop.d/apps
cat > /usr/local/bin/khoj-test-files <<'SH'
#!/bin/sh
printf '%s\n' "$*" > /tmp/khoj-opened
SH
chmod 0755 /usr/local/bin/khoj-test-files
cat > /usr/share/khoj-os/desktop.d/apps/90-ci-files.json <<'JSON'
{ "apps": [ { "id": "files", "policy_id": "khoj-browser", "icon": "files", "hidden": true,
              "name": { "en": "Files" }, "exec": ["/usr/local/bin/khoj-test-files"], "match": ["khoj-test-files"] } ] }
JSON

# Chromium in a container has no user namespaces for its sandbox.
cat > /usr/local/bin/khoj-test-browser <<'SH'
#!/bin/sh
exec /usr/bin/chromium --no-sandbox --disable-gpu --disable-dev-shm-usage --user-data-dir=/tmp/khoj-browser "$@"
SH
chmod 0755 /usr/local/bin/khoj-test-browser

chown -R student "$OUT"
status=0
runuser -u student -- env XDG_RUNTIME_DIR="$XDG_RUNTIME_DIR" DBUS_SYSTEM_BUS_ADDRESS="$DBUS_SYSTEM_BUS_ADDRESS" \
  HOME=/home/student OUT="$OUT" SRC="$SRC" dbus-run-session -- bash "$SRC/desktop/ci/screens.sh" || status=$?
ls -l "$OUT"
exit $status
