#!/bin/sh
# Runs inside the QEMU guest of policyd/ci/clock-qemu.sh (CI only), as root.
#   phase1: install khoj-policyd, use up a 1-minute daily limit, check that the student can't change the clock and that
#           a change by root is caught, then power off.
#   phase2: booted with an old hardware clock (-rtc base=) and no network: the limit must still hold.
# Results go to the second serial port (ttyS1: no console and no getty, which would hang up the tty) as
# "KHOJ-CLOCK: ..." lines.
set -u
exec >/dev/ttyS1 2>&1
PIN='"guardian_pin":"2580"'
API=http://127.0.0.1:8731
STATE=/var/lib/khoj-clock-test
fail=0

say() { echo "KHOJ-CLOCK: $*"; }
check() {
  name=$1; shift
  if "$@"; then say "OK   $name"; else say "FAIL $name"; fail=1; fi
}
state() { curl -fsS "$API/v1/state"; }
post() { curl -sS -o /tmp/khoj-post.json -w '%{http_code}' -H 'Content-Type: application/json' -X "$1" "$API$2" -d "$3"; }
field() { state | jq -r "$1"; }
wait_for() { # seconds, jq filter that must print true
  n=0
  while [ "$n" -lt "$1" ]; do
    [ "$(state 2>/dev/null | jq -r "$2" 2>/dev/null)" = true ] && return 0
    sleep 3; n=$((n + 3))
  done
  return 1
}
epoch() { date -d "$1" +%s; }
# within A B SECONDS: time B is at most SECONDS after A, and not before it.
within() { d=$(( $(epoch "$2") - $(epoch "$1") )); [ "$d" -ge 0 ] && [ "$d" -lt "$3" ]; }

# The student may not change the clock, the zone or NTP. timedated refuses set-time while NTP is on before it asks
# polkit, so NTP is turned off (as root) around the test. "Access denied" is polkit's NO (our rule); without the rule the
# answer would be "Interactive authentication required".
student_refused() {
  timedatectl set-ntp false 2>/dev/null || true
  year=$(date -u +%Y)
  out=$(runuser -u student -- timedatectl --no-ask-password set-time '2019-01-01 00:00:00' 2>&1) && return 1
  echo "student set-time: $out"
  echo "$out" | grep -qi 'denied' || return 1
  [ "$(date -u +%Y)" = "$year" ] || return 1
  out=$(runuser -u student -- timedatectl --no-ask-password set-timezone UTC 2>&1) && return 1
  echo "student set-timezone: $out"
  echo "$out" | grep -qi 'denied' || return 1
  if [ "${1:-}" = ntp ]; then # needs timesyncd, which phase 2 masks
    out=$(runuser -u student -- timedatectl --no-ask-password set-ntp true 2>&1) && return 1
    echo "student set-ntp: $out"
    echo "$out" | grep -qi 'denied' || return 1
  fi
  if command -v pkcheck >/dev/null; then
    # shellcheck disable=SC2016 # $$ is the student's own shell
    runuser -u student -- sh -c 'pkcheck --action-id org.freedesktop.timedate1.set-time --process $$'
    echo "pkcheck as student: exit $? (1 = not authorized)"
  fi
  return 0
}

phase1() {
  say "phase1 start, clock $(date -u +%FT%TZ)"
  export DEBIAN_FRONTEND=noninteractive
  if ! { apt-get update -qq && apt-get install -y -qq --no-install-recommends systemd-timesyncd polkitd jq curl; }; then
    say "FAIL apt"; systemctl poweroff; exit 1
  fi
  useradd -m -s /bin/bash student
  ROOTDIR=/ /mnt/khoj/policyd/install-into-rootfs.sh
  systemd-tmpfiles --create /usr/lib/tmpfiles.d/khoj-policyd.conf
  # The kiosk is a stand-in, so policyd counts time; -dry-run keeps it from restarting units or powering off.
  printf '[Service]\nExecStart=/bin/sleep infinity\n[Install]\nWantedBy=multi-user.target\n' \
    >/etc/systemd/system/khoj-kiosk.service
  mkdir -p /etc/systemd/system/khoj-policyd.service.d
  printf '[Service]\nExecStart=\nExecStart=/usr/bin/khoj-policyd -dry-run\n' >/etc/systemd/system/khoj-policyd.service.d/test.conf
  systemctl daemon-reload
  systemctl restart polkit.service systemd-timesyncd.service
  systemctl start khoj-policyd.service khoj-kiosk.service
  check "policyd answers" wait_for 30 '.onboarded == false'
  check "timesyncd uses the Indian servers first" sh -c \
    'timedatectl show-timesync -p SystemNTPServers --value | grep -q "^time.nplindia.org samay1.nic.in"'
  if wait_for 90 '.clock.source == "ntp"'; then
    say "info: NTP synchronised ($(timedatectl show-timesync -p ServerName --value)); policyd source ntp"
  else
    say "info: NTP did not synchronise in 90 s (UDP 123 may be blocked); source $(field .clock.source)"
  fi

  check "onboarding" [ "$(post POST /v1/onboarding \
    '{"mode":"home","language":"en","device_name":"QEMU",'"$PIN"'}')" = 200 ]
  check "daily limit of 1 minute" [ "$(post PUT /v1/policy \
    '{'"$PIN"',"policy":{"version":1,"daily_limit_minutes":1}}')" = 200 ]
  check "limit reached" wait_for 150 '.blocked_reason == "daily_limit"'

  check "student can't change the clock" student_refused ntp
  timedatectl set-ntp true 2>/dev/null || true

  check "clock change needs the PIN" [ "$(post POST /v1/clock '{"timezone":"Asia/Kolkata"}')" = 401 ]
  check "guardian sets the time zone" [ "$(post POST /v1/clock \
    '{'"$PIN"',"timezone":"Asia/Kolkata"}')" = 200 ]
  check "time zone is set" [ "$(timedatectl show -p Timezone --value)" = Asia/Kolkata ]

  # Root moves the clock back 3 hours by hand: caught, and khoj-policyd's own time does not follow.
  before=$(field .clock.now)
  timedatectl set-ntp false
  date -s '-3 hours' >/dev/null
  check "clock change by root reported" wait_for 60 'any(.events[]; .kind == "clock_changed")'
  after=$(field .clock.now)
  echo "policyd time before $before, after $after, wall $(date -u +%FT%TZ)"
  check "policyd time kept" within "$before" "$after" 300
  check "limit holds after root's change" [ "$(field .blocked_reason)" = daily_limit ]
  date -s '+3 hours' >/dev/null

  # For phase 2: no time sync (no network either), a fresh event list, and the date policyd counted on.
  check "events cleared with the PIN" [ "$(post POST /v1/events/clear '{'"$PIN"'}')" = 200 ]
  mkdir -p "$STATE"
  field .clock.now >"$STATE/phase1-now"
  systemctl mask systemd-timesyncd.service
  install -m 0755 /mnt/khoj/clock-guest.sh /usr/local/sbin/khoj-clock-guest
  printf '[Unit]\nAfter=khoj-policyd.service\n[Service]\nType=oneshot\nExecStart=/usr/local/sbin/khoj-clock-guest phase2\n[Install]\nWantedBy=multi-user.target\n' \
    >/etc/systemd/system/khoj-clock-phase2.service
  systemctl enable khoj-clock-phase2.service khoj-kiosk.service
  journalctl -u khoj-policyd --no-pager | tail -30
  if [ "$fail" = 0 ]; then say "phase1 PASS"; else say "phase1 FAIL"; fi
  sync
  systemctl poweroff
}

phase2() {
  say "phase2 start, clock $(date -u +%FT%TZ), hardware clock $(cat /sys/class/rtc/rtc0/since_epoch 2>/dev/null)"
  check "policyd answers" wait_for 60 '.onboarded == true'
  sleep 20 # a tick or two
  state | jq -c '{blocked_reason, used_minutes_today, clock, events}'
  start=$(cat "$STATE/phase1-now")
  now=$(field .clock.now)
  check "policyd time not before phase 1 ($start)" [ "$(epoch "$now")" -ge $(( $(epoch "$start") - 60 )) ]
  check "old hardware clock reported" wait_for 30 'any(.events[]; .kind == "clock_changed")'
  check "daily limit still holds" [ "$(field .blocked_reason)" = daily_limit ]
  check "student still can't change the clock" student_refused
  journalctl -u khoj-policyd -b --no-pager | tail -20
  if [ "$fail" = 0 ]; then say "phase2 PASS"; else say "phase2 FAIL"; fi
  sync
  systemctl poweroff
}

case ${1:-} in
  phase1) phase1 ;;
  phase2) phase2 ;;
  *) echo "usage: $0 phase1|phase2" >&2; exit 2 ;;
esac
