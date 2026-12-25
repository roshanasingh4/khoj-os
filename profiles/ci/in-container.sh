#!/bin/bash
# Runs inside the systemd test container (container-test.sh). Tests on a real system: creating profiles (useradd),
# switching the session between profiles (the kiosk or desktop unit runs as each profile's user; the picker is the
# kiosk), enforcing each profile's own
# daily limit, per-profile app blocking (nftables), the Parent corner, the rota and removal.
set -euo pipefail

API=http://127.0.0.1:8740
PD=http://127.0.0.1:8731
GPIN=5926
LOG=/run/khoj-ci/sessions.log

step() { echo; echo "== $*"; }
fail() {
  echo "FAIL: $*"
  echo "--- sessions"; cat "$LOG" 2>/dev/null || true
  echo "--- khoj-profiles"; journalctl -u khoj-profiles -n 60 --no-pager || true
  echo "--- khoj-kiosk"; journalctl -u khoj-kiosk -n 40 --no-pager || true
  echo "--- khoj-desktop"; journalctl -u khoj-desktop -n 40 --no-pager || true
  exit 1
}
ok() { echo "ok   $*"; }
j() { curl -sS -H 'Content-Type: application/json' "$@"; }
code() { curl -sS -o /tmp/body -w '%{http_code}' -H 'Content-Type: application/json' "$@"; }
expect() { # expect CODE curl-args...
  local want=$1; shift
  local got
  got=$(code "$@")
  [ "$got" = "$want" ] || fail "want HTTP $want, got $got for $*: $(cat /tmp/body)"
}
wait_url() {
  for _ in $(seq 1 60); do curl -fsS "$1" >/dev/null 2>&1 && return 0; sleep 1; done
  fail "timeout waiting for $1"
}
# wait_session USER URL: the session runs as USER, opened at URL. A URL starting with desktop: is the desktop
# unit, otherwise the kiosk; exactly one of them is running.
wait_session() {
  local l="" on=khoj-kiosk.service off=khoj-desktop.service
  case "$2" in desktop:*) on=khoj-desktop.service off=khoj-kiosk.service ;; esac
  for _ in $(seq 1 40); do
    l=$(tail -1 "$LOG" 2>/dev/null || true)
    case "$l" in
      *" $1 $2 "*)
        if systemctl is-active -q "$on" && ! systemctl is-active -q "$off"; then
          ok "$on runs as $1 at $2 ($off stopped)"; return 0
        fi ;;
    esac
    sleep 1
  done
  fail "session: want '$1 $2' in $on, last '$l' (kiosk $(systemctl is-active khoj-kiosk.service), desktop $(systemctl is-active khoj-desktop.service))"
}
field() { j "$API/v1/profiles" | jq -r "$1"; }

step "boot"
systemctl is-system-running --wait >/dev/null 2>&1 || true
wait_url "$PD/v1/state"
wait_url "$API/v1/profiles"
[ "$(systemctl show -P SubState khoj-profiles.service)" = running ] || fail "khoj-profiles not running"
ok "khoj-policyd and khoj-profiles are up"
getent passwd khoj-greeter >/dev/null || fail "sysusers did not make khoj-greeter"

step "before onboarding the kiosk runs as the image's student user, as before"
[ "$(field .picker)" = false ] || fail "picker mode before onboarding"
systemctl start khoj-kiosk.service
wait_session student http://127.0.0.1:8730/
systemctl stop khoj-kiosk.service

step "onboarding, then the profile picker at boot"
expect 200 -X POST "$PD/v1/onboarding" -d "{\"mode\":\"home\",\"language\":\"en\",\"device_name\":\"CI PC\",\"guardian_pin\":\"$GPIN\"}"
systemctl restart khoj-profiles.service
wait_url "$API/v1/profiles"
grep -q '^User=khoj-greeter$' /run/systemd/system/khoj-kiosk.service.d/60-khoj-profile.conf || fail "runtime drop-in"
if [ ! -e /run/khoj/session/khoj-kiosk.service ] || [ -e /run/khoj/session/khoj-desktop.service ]; then fail "session flags"; fi
wait_session khoj-greeter http://127.0.0.1:8740/
grep -q '^ConditionPathExists=/run/khoj/session/khoj-desktop.service$' /run/systemd/system/khoj-desktop.service.d/60-khoj-profile.conf \
  || fail "desktop drop-in: $(cat /run/systemd/system/khoj-desktop.service.d/60-khoj-profile.conf)"
ok "the desktop runs only when khoj-profiles chooses it"
[ "$(field '.profiles | map(.id) | join(",")')" = "student,parent" ] || fail "seeded profiles: $(field '.profiles | map(.id)')"
ok "seeded the student and Parent corner profiles"
grep -q 'kp-picker' <<< "$(curl -fsS "$API/")" || fail "picker page"
curl -fsS "$API/shared/khoj-os.css" >/dev/null || fail "/shared/ from khoj-web's files"
ok "picker UI served"

step "creating profiles needs the guardian PIN"
expect 401 -X POST "$API/v1/profiles" -d '{"profile":{"name":"Asha"}}'
expect 403 -X POST "$API/v1/profiles" -d '{"guardian_pin":"1357","profile":{"name":"Asha"}}'
expect 403 -X POST "$API/v1/profiles" -H 'Origin: http://evil.example' -d "{\"guardian_pin\":\"$GPIN\",\"profile\":{\"name\":\"Asha\"}}"
expect 421 -H 'Host: evil.example' "$API/v1/profiles"
expect 201 -X POST "$API/v1/profiles" -d "{\"guardian_pin\":\"$GPIN\",\"profile\":{\"id\":\"asha\",\"name\":\"Asha\",\"avatar\":\"lotus\",\"pin\":\"4821\",\"daily_limit_minutes\":1}}"
expect 201 -X POST "$API/v1/profiles" -d "{\"guardian_pin\":\"$GPIN\",\"profile\":{\"id\":\"ravi\",\"name\":\"Ravi\",\"avatar\":\"drum\",\"daily_limit_minutes\":60,\"allowed_apps\":[\"khoj-books\"],\"session\":\"kiosk\"}}"
for u in kp-asha kp-ravi; do
  getent passwd "$u" >/dev/null || fail "no Linux user $u"
  [ "$(stat -c '%U %a' "/var/home/$u")" = "$u 700" ] || fail "home of $u: $(stat -c '%U %a' "/var/home/$u")"
  grep -qw video <<< "$(id -nG "$u")" || fail "$u not in video"
done
ok "Linux users kp-asha and kp-ravi with private homes in /var/home"

step "switching to Asha needs her PIN"
expect 403 -X POST "$API/v1/session/start" -d '{"profile":"asha","pin":"1111"}'
jq -e '.error == "pin_wrong" and .attempts_left == 4' /tmp/body >/dev/null || fail "pin_wrong body $(cat /tmp/body)"
expect 202 -X POST "$API/v1/session/start" -d '{"profile":"asha","pin":"4821"}'
wait_session kp-asha desktop:http://127.0.0.1:8730/
[ "$(systemctl show -P User khoj-desktop.service)" = kp-asha ] || fail "desktop User="
grep -q " unix:path=/run/user/$(id -u kp-asha)/bus$" <<< "$(tail -1 "$LOG")" || fail "session bus address: $(tail -1 "$LOG")"
ok "children get the desktop by default, as their own user, with their own session bus"
systemctl try-restart khoj-kiosk.service # what khoj-policyd does when the computer becomes blocked
sleep 2
if ! systemctl is-active -q khoj-desktop.service || systemctl is-active -q khoj-kiosk.service; then fail "try-restart of the kiosk"; fi
ok "khoj-policyd's kiosk try-restart leaves the desktop alone"
jq -e '.profile == "asha" and .user == "kp-asha"' /run/khoj/profile.json >/dev/null || fail "profile.json $(cat /run/khoj/profile.json)"
ok "/run/khoj/profile.json names the active profile"

step "Asha's 1-minute limit ends her session and returns to the picker"
for _ in $(seq 1 30); do
  [ "$(field '.active')" = null ] && break
  sleep 5
done
[ "$(field '.active')" = null ] || fail "Asha's session did not end"
wait_session khoj-greeter http://127.0.0.1:8740/
[ "$(field '.notice.reason')" = daily_limit ] || fail "notice $(field .notice)"
expect 403 -X POST "$API/v1/session/start" -d '{"profile":"asha","pin":"4821"}'
jq -e '.reason == "daily_limit"' /tmp/body >/dev/null || fail "reason $(cat /tmp/body)"
ok "Asha cannot start again today"

step "Ravi's time is his own, and he may only use Books"
[ "$(field '.profiles[] | select(.id=="ravi") | .time_left_minutes')" = 60 ] || fail "Ravi's time was touched"
expect 202 -X POST "$API/v1/session/start" -d '{"profile":"ravi"}'
wait_session kp-ravi http://127.0.0.1:8730/
uid=$(id -u kp-ravi)
nft list table inet khoj_profiles > /tmp/nft
grep -q "skuid $uid" /tmp/nft || fail "no nft rule for Ravi"
grep -q "8734" /tmp/nft || fail "wiki port not blocked"
python3 -m http.server 8734 --bind 127.0.0.1 >/dev/null 2>&1 &
srv=$!
sleep 1
runuser -u student -- curl -fsS -m 3 -o /dev/null http://127.0.0.1:8734/ || fail "student should reach the wiki"
if runuser -u kp-ravi -- curl -fsS -m 3 -o /dev/null http://127.0.0.1:8734/ 2>/dev/null; then fail "Ravi reached the wiki"; fi
kill "$srv"
ok "nftables keeps Ravi's user away from the wiki, the student's is not"
[ "$(j "$API/v1/apps/allowed?app=khoj-wiki" | jq -c '[.allowed,.reason,.profile]')" = '[false,"not_listed","ravi"]' ] || fail "apps/allowed"
ok "GET /v1/apps/allowed answers for the active profile"

step "quick switch back to the picker"
expect 202 -X POST "$API/v1/session/end" -d '{}'
wait_session khoj-greeter http://127.0.0.1:8740/

step "Parent corner: guardian PIN, no limits, SafeSearch"
expect 401 -X POST "$API/v1/session/start" -d '{"profile":"parent"}'
expect 202 -X POST "$API/v1/session/start" -d "{\"profile\":\"parent\",\"pin\":\"$GPIN\"}"
wait_session kp-parent http://127.0.0.1:8740/parent/
j "$API/v1/active" | jq -e '.profile.kind == "parent" and .effective_policy.safe_search == true and .effective_policy.daily_limit_minutes == null and .effective_policy.exam_mode == false' >/dev/null \
  || fail "parent effective policy $(j "$API/v1/active")"
ok "effective policy for the Parent corner"

step "a restart of khoj-profiles keeps the running session"
before=$(wc -l < "$LOG")
systemctl restart khoj-profiles.service
wait_url "$API/v1/profiles"
sleep 3
[ "$(field .active)" = parent ] || fail "active lost on restart"
[ "$(wc -l < "$LOG")" = "$before" ] || fail "kiosk restarted"
ok "still the Parent corner, kiosk not restarted"
expect 202 -X POST "$API/v1/session/end" -d '{}'
wait_session khoj-greeter http://127.0.0.1:8740/

step "extra time, usage per profile, fair turns"
expect 200 -X POST "$API/v1/profiles/asha/extend" -d "{\"guardian_pin\":\"$GPIN\",\"minutes\":15}"
jq -e '.time_left_minutes == 15' /tmp/body >/dev/null || fail "extend $(cat /tmp/body)"
j "$API/v1/usage" | jq -e '[.profiles[] | select(.id=="asha") | .days[0].minutes] == [1]' >/dev/null || fail "usage $(j "$API/v1/usage")"
ok "usage: Asha 1 minute; the parent's minutes are separate"
expect 200 -X POST "$API/v1/rota/fair" -d "{\"guardian_pin\":\"$GPIN\",\"start\":\"17:00\",\"end\":\"21:00\",\"profiles\":[\"asha\",\"ravi\",\"student\"],\"strict\":false}"
jq -e '.minutes_each == 80 and (.rota.slots | length) == 21' /tmp/body >/dev/null || fail "fair $(cat /tmp/body)"
ok "fair split: 80 minutes each, 21 slots"

step "removing a profile"
expect 204 -X DELETE "$API/v1/profiles/ravi" -d "{\"guardian_pin\":\"$GPIN\"}"
if getent passwd kp-ravi >/dev/null; then fail "kp-ravi still exists"; fi
ls -d /var/home/.removed-kp-ravi-* >/dev/null || fail "home not kept aside"
grep -q "skuid $uid" <<< "$(nft list table inet khoj_profiles)" && fail "rule for removed user"
ok "user removed, home kept aside, rules updated"

step "the admin socket works without a PIN (root only)"
khoj-profiles ctl GET /v1/profiles | jq -e '.profiles | length == 3' >/dev/null || fail "ctl"
[ "$(stat -c %a /run/khoj/profiles.sock)" = 600 ] || fail "socket mode"
ok "ctl"

echo
echo "PROFILES CONTAINER TEST: passed"
