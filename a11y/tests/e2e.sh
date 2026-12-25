#!/usr/bin/env bash
# End-to-end test of the screen reader in a headless labwc (CI only). a11y.yml runs it as root in a debian:trixie
# container that has the patched labwc, Orca and speech-dispatcher installed:
#   e2e.sh <output dir>
# Checks: the KeyboardMonitor D-Bus interface answers and refuses strangers; watched keys arrive and grabbed keys
# never reach the focused window; grabs end when the client goes; Orca starts and "Screen reader on" is spoken in
# English and Hindi; Orca gets its command key (Insert+T says the time); the quick settings switch works; and the
# first-boot hint is spoken. speech-dispatcher's "espeak-ng" module is a logger here, so the test reads every word
# that would have been spoken from spoken.txt.
set -euo pipefail
A11Y=$(cd "$(dirname "$0")/.." && pwd)

if [ "${1:-}" != --in-session ]; then
  mkdir -p "$1"
  OUT=$(cd "$1" && pwd)
  id student >/dev/null 2>&1 || useradd --create-home --uid 1000 student
  chown student "$OUT"
  # The tests run as an ordinary user, in a fresh session bus, as on the device.
  exec runuser -u student -- env -i PATH=/usr/sbin:/usr/bin:/sbin:/bin LANG=C.UTF-8 \
    dbus-run-session -- bash "$0" --in-session "$OUT"
fi

OUT=$2
export HOME=$OUT/home XDG_RUNTIME_DIR=$OUT/xdg XDG_SESSION_TYPE=wayland
mkdir -p "$HOME"
mkdir -p "$XDG_RUNTIME_DIR" && chmod 700 "$XDG_RUNTIME_DIR"
export WLR_BACKENDS=headless WLR_HEADLESS_OUTPUTS=1 WLR_RENDERER=pixman WLR_LIBINPUT_NO_DEVICES=1
SPOKEN=$OUT/spoken.txt
: > "$SPOKEN"
pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true' EXIT

mkdir -p "$HOME/.config/speech-dispatcher/modules"
cat > "$HOME/.config/speech-dispatcher/speechd.conf" <<'EOF'
LogLevel 4
LogDir "default"
DefaultLanguage "en"
DefaultModule espeak-ng
AddModule "espeak-ng" "sd_generic" "espeak-ng.conf"
EOF
# sd_generic puts the text in place of $DATA, with single quotes escaped for sh.
cat > "$HOME/.config/speech-dispatcher/modules/espeak-ng.conf" <<EOF
GenericExecuteSynth "echo '\$DATA' >> $SPOKEN"
GenericLanguage "en" "en" "utf-8"
GenericLanguage "hi" "hi" "utf-8"
AddVoice "en" "MALE1" "en"
AddVoice "hi" "MALE1" "hi"
EOF

dump() {
  for f in labwc.log kbmon.jsonl wev.log ctl.log khoj-orca.log spoken.txt; do
    [ -f "$OUT/$f" ] || [ -f "$XDG_RUNTIME_DIR/$f" ] || continue
    echo "----- $f (last 60 lines)"
    tail -n 60 "$OUT/$f" 2>/dev/null || tail -n 60 "$XDG_RUNTIME_DIR/$f"
  done
  if [ -f "$OUT/orca-debug.out" ]; then echo "----- orca-debug.out (last 80 lines)"; tail -n 80 "$OUT/orca-debug.out"; fi
  cp -R "$HOME/.cache/speech-dispatcher/log" "$OUT/speechd-log" 2>/dev/null || true
}
fail() { echo "FAIL: $*"; dump; exit 1; }
pass() { echo "PASS: $*"; }
wait_for() { # <seconds> <what> <command...>
  local seconds=$1 what=$2 _
  shift 2
  for _ in $(seq $((seconds * 5))); do
    if "$@"; then return 0; fi
    sleep 0.2
  done
  fail "timed out after ${seconds}s: $what"
}
spoken() { grep -qF -- "$1" "$SPOKEN"; }
spoken_after() { grep -qE -- "$2" < <(tail -n +"$(($1 + 1))" "$SPOKEN"); }
lines() { wc -l < "$1" | tr -d ' '; }
has_owner() {
  grep -q 'boolean true' <<<"$(dbus-send --session --print-reply --dest=org.freedesktop.DBus /org/freedesktop/DBus \
    org.freedesktop.DBus.NameHasOwner "string:$1" 2>/dev/null)"
}
has_keysym() { grep -q "\"keysym\": $1," "$OUT/kbmon.jsonl"; }
wev_has() { grep -qE "sym: $1 " "$OUT/wev.log"; }
orca_running() { pgrep -u "$(id -u)" -f bin/orca >/dev/null; }
orca_stopped() { ! orca_running; }
said_more() { [ "$(grep -c -- "$1" "$SPOKEN")" -gt "$2" ]; }

# --- labwc, headless, with the keyboard monitor. -s writes its environment (WAYLAND_DISPLAY, DISPLAY) for us.
labwc -d -s "sh -c 'env > $OUT/labwc.env'" > "$OUT/labwc.log" 2>&1 &
pids+=($!)
wait_for 30 "labwc started" test -s "$OUT/labwc.env"
WAYLAND_DISPLAY=$(sed -n 's/^WAYLAND_DISPLAY=//p' "$OUT/labwc.env")
DISPLAY=$(sed -n 's/^DISPLAY=//p' "$OUT/labwc.env")
export WAYLAND_DISPLAY DISPLAY
echo "labwc: WAYLAND_DISPLAY=$WAYLAND_DISPLAY DISPLAY=$DISPLAY"

# --- 1. The interface answers on the session bus
wait_for 10 "org.freedesktop.a11y.Manager on the session bus" has_owner org.freedesktop.a11y.Manager
intro=$(dbus-send --session --print-reply --dest=org.freedesktop.a11y.Manager /org/freedesktop/a11y/Manager \
  org.freedesktop.DBus.Introspectable.Introspect)
for want in 'interface name="org.freedesktop.a11y.KeyboardMonitor"' 'method name="SetKeyGrabs"' \
    'method name="GrabKeyboard"' 'method name="WatchKeyboard"' 'signal name="KeyEvent"'; do
  grep -qF "$want" <<<"$intro" || fail "introspection lacks $want"
done
pass "KeyboardMonitor answers on the session bus"

# --- 2. Only the owner of org.gnome.Orca.KeyboardMonitor may use it
python3 -I "$A11Y/tests/kbmon_client.py" denied || fail "a client without the Orca name was not refused"
pass "a stranger gets AccessDenied"

# --- 3. Watching and grabbing. A sleeping wtype keeps a keyboard on the seat, so wev keeps its wl_keyboard.
wtype -s 3600000 -k F24 &
pids+=($!)
sleep 1
# wev writes with stdio: line-buffer it, or the log stays empty until it exits (a11y run 51753683314).
stdbuf -oL -eL wev > "$OUT/wev.log" 2>&1 &
pids+=($!)
sleep 2
python3 -I "$A11Y/tests/kbmon_client.py" watch 30 > "$OUT/kbmon.jsonl" 2>&1 &
client=$!
pids+=("$client")
wait_for 10 "test client ready" grep -q '^ready' "$OUT/kbmon.jsonl"
wtype a
wtype x
wtype -P Insert -k b -p Insert
wtype c
sleep 1
for k in 97 120 65379 98 99; do has_keysym "$k" || fail "the watching client got no KeyEvent for keysym $k"; done
pass "the client hears every key (a, x, Insert, b, c)"
wev_has a || fail "the focused window did not get 'a'"
wev_has c || fail "the focused window did not get 'c'"
if wev_has x; then fail "the grabbed keystroke 'x' reached the focused window"; fi
if wev_has b; then fail "'b' pressed with the grabbed Insert modifier reached the focused window"; fi
if wev_has Insert; then fail "the grabbed modifier Insert reached the focused window"; fi
pass "grabbed keys never reach the focused window; others do"
kill "$client"
wait_for 10 "labwc dropped the client" grep -q 'no longer uses the keyboard monitor' "$OUT/labwc.log"
wtype x
sleep 1
wev_has x || fail "'x' still grabbed after the client went away"
pass "grabs end when the client disconnects"

# --- 4. Orca: on, "Screen reader on" in both languages, a command key, off
export KHOJ_A11Y_NO_SYSTEMD=1 KHOJ_A11Y_NO_POLICYD=1 KHOJ_A11Y_SHARE=$A11Y
export KHOJ_ORCA_ARGS="--debug-file=$OUT/orca-debug.out"
"$A11Y/bin/khoj-screen-reader" on || fail "khoj-screen-reader on failed"
wait_for 30 '"Screen reader on" spoken' spoken "Screen reader on"
wait_for 10 '"स्क्रीन रीडर चालू" spoken' spoken "स्क्रीन रीडर चालू"
pass '"Screen reader on" is spoken in English and Hindi'
wait_for 60 "Orca watches the keyboard and grabs its modifier" \
  grep -qE 'grabs [1-9][0-9]* modifiers' "$OUT/labwc.log"
status=$("$A11Y/bin/khoj-screen-reader" status)
echo "status: $status"
grep -q '"running": true' <<<"$status" || fail "status does not say running"
grep -q '"keyboard_monitor": true' <<<"$status" || fail "status does not see the keyboard monitor"
pass "Orca runs and uses the keyboard monitor"
sleep 2
before=$(lines "$SPOKEN")
wev_before=$(grep -c 'sym: t ' "$OUT/wev.log" || true)
wtype -P Insert -k t -p Insert
wait_for 20 "Orca says the time after Insert+T" spoken_after "$before" "[0-9]{1,2}[:. ][0-9]{2}"
[ "$(grep -c 'sym: t ' "$OUT/wev.log" || true)" = "$wev_before" ] || fail "Insert+T reached the focused window"
pass "Orca gets its command key (Insert+T speaks the time), and the window does not"
"$A11Y/bin/khoj-screen-reader" off
wait_for 20 '"Screen reader off" spoken' spoken "Screen reader off"
wait_for 10 '"स्क्रीन रीडर बंद" spoken' spoken "स्क्रीन रीडर बंद"
wait_for 10 "Orca stopped" orca_stopped
pass "off stops Orca and says so in both languages"

# --- 5. The quick settings switch (khoj-web proxies /api/a11y/* to it)
"$A11Y/bin/khoj-screen-reader" serve --listen 127.0.0.1:8751 > "$OUT/ctl.log" 2>&1 &
pids+=($!)
URL=http://127.0.0.1:8751/v1/screen-reader
wait_for 10 "switch listening" curl -fs -o /dev/null "$URL"
code() { curl -s -o /dev/null -w '%{http_code}' "$@"; }
json='Content-Type: application/json'
shell='Origin: http://127.0.0.1:8730'
[ "$(code -H 'Host: khoj.example:8751' "$URL")" = 421 ] || fail "a foreign Host was not refused"
[ "$(code -X POST -H "$json" -H 'Origin: http://khoj.example' -d '{"enabled":true}' "$URL")" = 403 ] ||
  fail "a foreign Origin was not refused"
[ "$(code -X POST -H "$shell" -d '{"enabled":true}' "$URL")" = 415 ] || fail "a write without JSON was not refused"
[ "$(code -X POST -H "$json" -H "$shell" -d '{"enabled":"yes"}' "$URL")" = 400 ] || fail "a bad body was not refused"
before=$(grep -c 'Screen reader on' "$SPOKEN")
on=$(curl -fsS -X POST -H "$json" -H "$shell" -d '{"enabled":true}' "$URL")
grep -q '"enabled": true' <<<"$on" || fail "POST enabled=true: $on"
wait_for 30 "switch turned Orca on" said_more "Screen reader on" "$before"
wait_for 30 "Orca running after the switch" orca_running
off=$(curl -fsS -X POST -H "$json" -H "$shell" -d '{"enabled":false}' "$URL")
grep -q '"running": false' <<<"$off" || fail "POST enabled=false: $off"
pass "quick settings switch: on, off, and foreign requests refused"

# --- 6. Before onboarding, the setup screen says how to turn the screen reader on
python3 -I -c '
import http.server, json
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps({"onboarded": False, "language": "en"}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a): pass
http.server.HTTPServer(("127.0.0.1", 8731), H).serve_forever()
' &
pids+=($!)
sleep 1
KHOJ_A11Y_NO_POLICYD=0 KHOJ_A11Y_HINT_DELAY=0 "$A11Y/bin/khoj-screen-reader" session-start
wait_for 20 "first-boot hint spoken" spoken "press Control, Alt and N together"
wait_for 10 "first-boot hint spoken in Hindi" spoken "कंट्रोल, ऑल्ट और एन"
pass "the first-boot hint is spoken in English and Hindi"

dump > "$OUT/logs-tail.txt"
echo "ALL A11Y CHECKS PASSED"
