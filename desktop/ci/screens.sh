#!/usr/bin/env bash
# Runs as "student" inside dbus-run-session, started by headless-test.sh: the desktop session on labwc's headless
# backend at 1366x768, driven with "khoj-shell --cmd", and a grim screenshot of each state into $OUT.
set -uo pipefail
: "${OUT:?}" "${SRC:?}"
export WLR_BACKENDS=headless WLR_RENDERER=pixman WLR_LIBINPUT_NO_DEVICES=1 WLR_HEADLESS_OUTPUTS=1
export KHOJ_BROWSER=/usr/local/bin/khoj-test-browser KHOJ_BACKLIGHT_DIR=/tmp/khoj-backlight KHOJ_DESKTOP_FIRST_APP=
export XDG_CONFIG_HOME=$HOME/.config
# The session's fonts: Noto for every family, DejaVu never (desktop/session/fonts.conf).
fc() { FONTCONFIG_FILE=/usr/share/khoj-os/desktop/fonts.conf fc-match -f '%{family[0]}:%{style[0]}' "$1"; }
for q in sans-serif system-ui "Noto Sans:weight=600" "Segoe UI"; do
  got=$(fc "$q"); echo "font $q -> $got"
  case $got in Noto*) ;; *) echo "font $q is not Noto"; exit 1 ;; esac
done
# Text is drawn per character from the sans-serif fallback list, so ask which face draws a letter of each script
# (ka in Devanagari, Bengali, Tamil, Telugu, Gujarati and Kannada).
for s in hi:Devanagari:0915 bn:Bengali:0995 ta:Tamil:0b95 te:Telugu:0c15 gu:Gujarati:0a95 kn:Kannada:0c95; do
  l=${s%%:*}; r=${s#*:}; name=${r%%:*}; cp=${r#*:}
  got=$(fc "sans-serif:lang=$l:charset=$cp"); echo "font $l (U+$cp) -> $got"
  case $got in "Noto Sans $name"*) ;; *) echo "no Noto Sans $name for $l"; exit 1 ;; esac
done
if grep -qi dejavu <<< "$(FONTCONFIG_FILE=/usr/share/khoj-os/desktop/fonts.conf fc-list)"; then echo "DejaVu is visible to the session"; exit 1; fi
python3 -I "$SRC/desktop/ci/mock-agents.py" > "$OUT/mock-agents.log" 2>&1 &
# A pointer theme whose cursors are one transparent pixel, so the pointer is not in the screenshots.
python3 -I - "$HOME/.local/share/icons/khoj-ci-blank" <<'PY'
import os, struct, sys
d = os.path.join(sys.argv[1], "cursors"); os.makedirs(d, exist_ok=True)
img = struct.pack("<9I", 36, 0xFFFD0002, 24, 1, 1, 1, 0, 0, 0) + struct.pack("<I", 0)
data = b"Xcur" + struct.pack("<3I", 16, 0x10000, 1) + struct.pack("<3I", 0xFFFD0002, 24, 16 + 12) + img
for n in ("default", "left_ptr", "text", "xterm", "pointer", "hand2", "grabbing", "move", "wait", "watch"):
    open(os.path.join(d, n), "wb").write(data)
open(os.path.join(sys.argv[1], "index.theme"), "w").write("[Icon Theme]\nName=khoj-ci-blank\n")
PY
export KHOJ_DESKTOP_CURSOR_THEME=khoj-ci-blank
export KHOJ_PROFILE_FILE=/tmp/khoj-profile.json KHOJ_PROFILES_PORT=8731 KHOJ_PROFILES_PATH=/mock/session/end   # family profiles
export KHOJ_FLATPAK_EXPORTS=/tmp/khoj-flatpak KHOJ_STORE_CATALOG=/tmp/khoj-store-catalog.json   # Khoj Apps' installs
mkdir -p /tmp/khoj-flatpak/applications /tmp/khoj-flatpak/icons/hicolor/scalable/apps
echo '{"apps": [{"id": "org.geogebra.GeoGebra"}]}' > /tmp/khoj-store-catalog.json
export KHOJ_NOTIFY_DIR=/tmp/khoj-notify   # lab/'s system notices (/run/khoj-notify)
mkdir -p /tmp/khoj-notify
export KHOJ_START_FEED=8731/mock/start   # Start's and the Today panel's feed from the mock instead of khoj-web
export KHOJ_FOCUS_HEARTBEAT=2   # the foreground app reports every 2 s instead of 15 for the focus test
# PipeWire for the browser's screen sharing (systemd --user starts it on the computer; lang/ enables it)
pipewire > "$OUT/pipewire.log" 2>&1 &
wireplumber > "$OUT/wireplumber.log" 2>&1 &
/usr/lib/khoj-os/desktop/khoj-desktop-session > "$OUT/session.log" 2>&1 &
session=$!
for _ in $(seq 60); do [ -S "$XDG_RUNTIME_DIR/khoj-shell.sock" ] && break; sleep 0.5; done
export WAYLAND_DISPLAY=wayland-0
if [ ! -S "$XDG_RUNTIME_DIR/khoj-shell.sock" ]; then
  echo "khoj-shell did not start"; cat "$OUT/session.log"; exit 1
fi
wlr-randr
out=$(wlr-randr | awk 'NR==1{print $1}')
wlr-randr --output "$out" --custom-mode 1366x768 || echo "wlr-randr failed"
sleep 2

fails=0
cmd() { khoj-shell --cmd "$1" || { echo "command $1 failed"; fails=$((fails + 1)); }; }
shot() {
  sleep "${2:-1.2}"
  if grim "$OUT/$1.png"; then echo "shot $1"; else echo "grim $1 failed"; fails=$((fails + 1)); fi
}
state() { # python expression on the policy state, e.g. 's["now_allowed"]=False'
  python3 -I -c "import json,sys; d=json.load(open('/tmp/policy.json')); s=d['state']; $1; json.dump(d, open('/tmp/policy.json','w'))"
  cmd refresh
}
alive() { kill -0 $session 2>/dev/null || { echo "the session died"; tail -50 "$OUT/session.log"; exit 1; }; }

# Foreground app reports: switching the window in front switches which app's minutes khoj-policyd counts.
focus_seconds() { curl -fsS http://127.0.0.1:8731/mock/focus; }
focus_test() {
  cmd activate:books; sleep 3; a=$(focus_seconds); sleep 6; b=$(focus_seconds)
  cmd activate:ask;   sleep 3; c=$(focus_seconds); sleep 6; d=$(focus_seconds)
  if python3 -I - "$a" "$b" "$c" "$d" <<'PY'
import json, sys
a, b, c, d = (json.loads(x) for x in sys.argv[1:])
def grew(x, y, app): return y["seconds"].get(app, 0) - x["seconds"].get(app, 0)
print("focus: reports", d["reports"][-8:])
print("focus: books %.1f s then %.1f s; tutor %.1f s then %.1f s" % (grew(a, b, "khoj-books"), grew(c, d, "khoj-books"),
      grew(a, b, "khoj-tutor"), grew(c, d, "khoj-tutor")))
ok = (grew(a, b, "khoj-books") >= 3 and grew(a, b, "khoj-tutor") < 0.5 and
      grew(c, d, "khoj-tutor") >= 3 and grew(c, d, "khoj-books") < 0.5 and
      ["session", "khoj-books"] in b["reports"] and d["front"] == "khoj-tutor")
sys.exit(0 if ok else 1)
PY
  then echo "focus test passed"; else echo "focus test failed"; fails=$((fails + 1)); fi
}

# khoj:// links: a folder in the home folder is passed to the app; one outside it is not; xdg-open finds the handler.
links_test() {
  local ok=1 got
  opened() { rm -f /tmp/khoj-opened; "$@"; for _ in $(seq 20); do [ -f /tmp/khoj-opened ] && break; sleep 0.25; done; cat /tmp/khoj-opened 2>/dev/null || echo "(not opened)"; }
  got=$(opened khoj-shell --open-url 'khoj://app/files?path=Downloads'); echo "links: Downloads -> $got"
  [ "$got" = "$HOME/Downloads" ] || ok=0
  got=$(opened khoj-shell --open-url 'khoj://app/files?path=%2E%2E%2F%2E%2E%2Fetc'); echo "links: ../../etc -> $got"
  [ "$got" = "" ] || ok=0
  got=$(opened khoj-shell --open-url 'khoj://app/files?path=/etc'); echo "links: /etc -> $got"
  [ "$got" = "" ] || ok=0
  echo "links: handler $(xdg-mime query default x-scheme-handler/khoj)"
  [ "$(xdg-mime query default x-scheme-handler/khoj)" = khoj-desktop-links.desktop ] || ok=0
  got=$(opened xdg-open 'khoj://app/files?path=~/Downloads'); echo "links: xdg-open ~/Downloads -> $got"
  [ "$got" = "$HOME/Downloads" ] || ok=0
  if [ $ok = 1 ]; then echo "links test passed"; else echo "links test failed"; fails=$((fails + 1)); fi
}

round() { # light|dark
  t=$1
  cmd "theme:$t"
  shot "desktop-empty-$t" 2
  # Start, quick settings and the power menu on the clean desktop, with no app window behind them (the guides use
  # these shots, docs/guides/shots.tsv); in the dark round the light round's windows are minimized for them.
  if [ "$t" = dark ]; then cmd minimize:ask; sleep 1; fi
  cmd start;          shot "start-$t";          cmd close
  cmd quick;          shot "quick-settings-$t"; cmd quick:wifi; shot "quick-wifi-$t"; cmd close
  cmd power;          shot "power-$t";          cmd close
  if [ "$t" = dark ]; then cmd activate:ask; fi
  if [ "$t" = light ]; then
    cmd launch:books
    sleep 6
    cmd launch:ask
    sleep 8
    focus_test
    # Books stays running (its taskbar dot) but out of the shots: a window behind another one is not always fully
    # painted by Chromium on the headless backend.
    cmd minimize:books
    cmd activate:ask
  fi
  shot "desktop-$t" 2
  cmd launch:wiki;    shot "toast-$t" 1.5
  cmd notify;         shot "notifications-$t";  cmd close
  cmd lock;           shot "lock-$t" 1.5;       cmd unlock
  state 's["now_allowed"]=False; s["time_left_minutes"]=0; s["used_minutes_today"]=120; import datetime as D; s["next_change"]=(D.datetime.now().astimezone().replace(hour=7, minute=0, second=0, microsecond=0) + D.timedelta(days=1)).isoformat()'
  shot "time-over-$t" 2.5
  state 's["now_allowed"]=True; s["time_left_minutes"]=80; s["used_minutes_today"]=40; s["next_change"]=None'
  sleep 2
  alive
}
links_test
round light
# The class teacher's lock over every window (classroom agent), then lifted.
echo "Put your pens down and look at the board." > /tmp/teacher-lock
shot teacher-lock-light 5
rm -f /tmp/teacher-lock
sleep 5
# Dashboard commands (docs/contracts.md, "Desktop session", remote commands): the internet paused, time added, a lock
# coming in a minute, then the lock itself and the dashboard's unlock.
state 's["internet_paused"]=True'
shot internet-paused-light 2
state 's["internet_paused"]=False'
sleep 7
state 'import datetime as D; s["events"]=[{"kind": "time_added", "at": D.datetime.now(D.timezone.utc).isoformat(), "minutes": 30}]'
shot time-added-light 2
sleep 7
# the warning before the lock ("Warning before the lock"): above the app in front, with no way to hide it
cmd activate:ask   # an app window open under it
state 'import datetime as D; s["lock_at"]=(D.datetime.now(D.timezone.utc) + D.timedelta(seconds=60)).isoformat(); s["lock_in_seconds"]=60'
shot lock-warn-light 2
cmd quick; shot lock-warn-over-panel-light 1; cmd close
state 's["lock_at"]=None; s["lock_in_seconds"]=None; s["locked"]=True; s["blocked_reason"]="locked"'
shot remote-lock-light 2.5
state 's["locked"]=False; s["blocked_reason"]=None'
sleep 2
for want in "lockwarn: shown, 60 s" "lockwarn: gone" "lock: locked by the guardian" "lock: the guardian's lock lifted"; do
  grep -q "$want" "$OUT/session.log" || { echo "remote commands: no \"$want\" in the log"; fails=$((fails + 1)); }
done
# System notices from lab/ ("System notices for the shell"): a file in /run/khoj-notify is a normal notification in the
# student's language until its file is removed; a half-written file is skipped.
notice() { # file json
  printf '%s\n' "$2" > "/tmp/khoj-notify/.$1.tmp" && mv "/tmp/khoj-notify/.$1.tmp" "/tmp/khoj-notify/$1.json"
}
cmd activate:ask
printf '{"id": "broken"' > /tmp/khoj-notify/broken.json
notice lab-reset '{"id": "lab-reset", "kind": "info", "title": {"en": "This computer was reset", "hi": "यह कंप्यूटर नए जैसा कर दिया गया"}, "body": {"en": "Lab mode gives every student a clean start. Keep your work in My work.", "hi": "लैब मोड में हर विद्यार्थी को साफ़ शुरुआत मिलती है। अपना काम My work में रखें।"}, "created": "2026-12-26T09:00:00+05:30", "timeout_ms": 0}'
shot notice-light 3
rm -f /tmp/khoj-notify/lab-reset.json
sleep 3
cmd lang:hi
notice ups-low '{"id": "ups-low", "kind": "warn", "title": {"en": "The battery backup is low", "hi": "बैटरी बैकअप कम है"}, "body": {"en": "Save your work now.", "hi": "अपना काम अभी सहेज लें।"}, "created": "2026-12-26T09:05:00+05:30", "timeout_ms": 0}'
shot notice-hi-light 3
cmd notify; shot notice-panel-hi-light; cmd close
rm -f /tmp/khoj-notify/*.json
sleep 3
cmd lang:en
# (the log is not UTF-8 here: the Hindi title shows as ?s, so the check is that the English one was not used)
if grep -q "notification: Khoj OS: The battery backup is low" "$OUT/session.log"; then
  echo "system notices: shown in English with the screen in Hindi"; fails=$((fails + 1)); fi
for want in "sysnotice: lab-reset (info)" "sysnotice: lab-reset.json over" "sysnotice: ups-low (warn)" "sysnotice: ups-low.json over"; do
  grep -qF "$want" "$OUT/session.log" || { echo "system notices: no \"$want\" in the log"; fails=$((fails + 1)); }
done
if grep -q "sysnotice: broken" "$OUT/session.log"; then echo "system notices: a half-written file was shown"; fails=$((fails + 1)); fi
# Khoj Apps ("Khoj Apps"): a Flatpak app the store installs shows in Start at once with its own name and icon; one that
# is not in the store's catalog does not.
cat > /tmp/khoj-flatpak/icons/hicolor/scalable/apps/org.geogebra.GeoGebra.svg <<'SVG'
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48"><rect width="48" height="48" rx="10" fill="#6557d2"/><ellipse cx="24" cy="25" rx="15" ry="11" fill="none" stroke="#fff" stroke-width="3"/><circle cx="12" cy="20" r="4" fill="#99f"/><circle cx="36" cy="30" r="4" fill="#99f"/></svg>
SVG
printf '[Desktop Entry]\nType=Application\nName=GeoGebra\nName[hi]=जियोजेब्रा\nIcon=org.geogebra.GeoGebra\nExec=geogebra\n' \
  > /tmp/khoj-flatpak/applications/org.geogebra.GeoGebra.desktop
printf '[Desktop Entry]\nType=Application\nName=Not in the catalog\nExec=x\n' > /tmp/khoj-flatpak/applications/org.example.Other.desktop
sleep 3
cmd start; shot start-flatpak-light; cmd close
grep -q "flatpak: org.geogebra.GeoGebra added to Start" "$OUT/session.log" || { echo "khoj apps: the installed app is not in Start"; fails=$((fails + 1)); }
if grep -q "org.example.Other added" "$OUT/session.log"; then echo "khoj apps: an app outside the catalog is in Start"; fails=$((fails + 1)); fi
rm -f /tmp/khoj-flatpak/applications/*.desktop
sleep 3
grep -q "flatpak: org.geogebra.GeoGebra removed from Start" "$OUT/session.log" || { echo "khoj apps: a removed app stayed in Start"; fails=$((fails + 1)); }
# Family profiles ("Family profiles", desktop/): the profile's name and time left in the tray's time item, its name in
# Start, and "Switch profile" in the power menu posting {} to khoj-profiles (the mock), which opens the picker.
printf '{"schema":1,"profile":"meera","user":"kp-meera","kind":"student","name":"Meera","time_left_minutes":50,"next_change":null}\n' > /tmp/khoj-profile.json.new
mv /tmp/khoj-profile.json.new /tmp/khoj-profile.json
sleep 2
shot desktop-profile-light 1
cmd start; shot start-profile-light; cmd close
cmd power; shot power-profile-light; cmd close
cmd lock; shot lock-profile-light 1.5; cmd unlock   # the profile's name, and "Switch profile" by "Parent or teacher"; no class line (none set)
cmd switch-profile
sleep 2
[ "$(curl -fsS http://127.0.0.1:8731/mock/switches)" = '{"count": 1}' ] || { echo "profiles: Switch profile did not post to /v1/session/end"; fails=$((fails + 1)); }
grep -q "profile: meera" "$OUT/session.log" || { echo "profiles: the shell did not read profile.json"; fails=$((fails + 1)); }
rm -f /tmp/khoj-profile.json
sleep 2
# The lock screen's class line: only when policyd says the student's class ("student" in /v1/state).
state 's["student"]={"name": "Aarav", "class": 7, "section": "B"}'
sleep 4
cmd lock; shot lock-class-light 1.5; cmd unlock
state 's["student"]=None'
# labwc reads <button>-active.svg / -inactive.svg; with anything else it draws its own bitmaps and no red close disc.
for b in close close_hover iconify max max_toggled; do
  for t in Light Dark; do
    [ -s "/usr/share/themes/Khoj-$t/labwc/$b-active.svg" ] && [ -s "/usr/share/themes/Khoj-$t/labwc/$b-inactive.svg" ] ||
      { echo "window theme: no $b-active.svg / $b-inactive.svg in Khoj-$t"; fails=$((fails + 1)); }
  done
done
# The browser's screen sharing (beta/'s "Take a picture of the screen"): getDisplayMedia in Chromium on Wayland, through
# xdg-desktop-portal and xdg-desktop-portal-wlr over PipeWire, as on the computer. xdpw is started by hand first (it
# replaces the D-Bus-started one, -r) only to keep its log.
XDG_CURRENT_DESKTOP=Khoj:wlroots /usr/libexec/xdg-desktop-portal-wlr -r -l DEBUG > "$OUT/xdpw.log" 2>&1 &
xdpw=$!
sleep 1
# the browser's environment in the session (Chromium picks its PipeWire capturer from XDG_SESSION_TYPE)
XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=Khoj:wlroots \
/usr/bin/chromium --no-sandbox --disable-gpu --disable-dev-shm-usage --ozone-platform=wayland \
  --user-data-dir=/tmp/khoj-capture --remote-debugging-port=9333 --no-first-run \
  --enable-features=WebRTCPipeWireCapturer --use-fake-ui-for-media-stream \
  --app=http://127.0.0.1:8731/mock/capture > "$OUT/capture-browser.log" 2>&1 &
cap=$!
if timeout 60 python3 -I "$SRC/desktop/ci/capture-test.py" 9333 http://127.0.0.1:8731/mock/capture; then
  echo "screen sharing works"
else
  echo "screen sharing: getDisplayMedia did not give a picture of the screen"; fails=$((fails + 1))
  busctl --user list 2>/dev/null | grep -i portal || true
  busctl --user introspect org.freedesktop.portal.Desktop /org/freedesktop/portal/desktop 2>&1 | grep -i interface || true
  for p in $(pgrep -f 'libexec/xdg-desktop-portal'); do
    echo "--- env of $(tr '\0' ' ' < "/proc/$p/cmdline")"; tr '\0' '\n' < "/proc/$p/environ" | grep -E '^(XDG_|WAYLAND)' || true
  done
  for f in xdpw capture-browser pipewire wireplumber; do echo "--- $f"; grep -v "interface to register" "$OUT/$f.log" | tail -n 40; done
fi
kill $cap $xdpw 2>/dev/null || true
sleep 1
round dark
cmd theme:light
cmd lang:hi
shot desktop-hi-light 2
cmd start; shot start-hi-light; cmd close
cmd quick; shot quick-settings-hi-light; cmd close
cmd lang:en
# The on-screen keyboard on a 1024x600 screen (osk/): its exclusive zone (a stand-in of the same height here) leaves the
# panels about 220 px, and the focused field must be scrolled back into view once the size settles. The Wi-Fi password
# field is the lowest field the shell has.
wlr-randr --output "$out" --custom-mode 1024x600 || echo "wlr-randr failed"
sleep 2
cmd quick:join:Home-5G
sleep 2
cmd test-osk:330
shot quick-osk-1024x600 2
line=$(grep "panel: khoj-quick focus at" "$OUT/session.log" | tail -1)
echo "keyboard: ${line:-no focus placed}"
read -r ftop fbot fview <<< "$(printf '%s\n' "$line" | sed -n 's/.*focus at \([0-9-]*\)-\([0-9]*\) of \([0-9]*\) px.*/\1 \2 \3/p')"
if [ -n "$fview" ] && [ "$ftop" -ge 0 ] && [ "$fbot" -le "$fview" ]; then echo "keyboard: the password field is in view"
else echo "keyboard: the focused field is not in view above the keyboard"; fails=$((fails + 1)); fi
cmd close
cmd test-osk:0
# Debian's own apps (Files, Text Editor, Camera) open at their own size: on screens up to 1366x768 they open
# maximized, so the keyboard shrinks them as it does the Khoj apps; a dialog keeps its size, and on a larger screen
# windows keep theirs.
wins() { # WxH name
  wlr-randr --output "$out" --custom-mode "$1" || echo "wlr-randr failed"
  sleep 2
  python3 -I "$SRC/desktop/ci/test-windows.py" > "$OUT/test-windows.log" 2>&1 &
  tw=$!
  sleep 4
  cmd test-osk:330
  shot "$2" 2
  cmd test-osk:0
  kill $tw 2>/dev/null; wait $tw 2>/dev/null || true
  sleep 1
}
mark=$(wc -l < "$OUT/session.log")
wins 1024x600 app-osk-1024x600
wins 1366x768 app-osk-1366x768
n=$(tail -n +"$((mark + 1))" "$OUT/session.log" | grep -c 'window: "Khoj test: app" maximized' || true)
[ "$n" = 2 ] || { echo "small screens: the app window opened maximized $n of 2 times"; fails=$((fails + 1)); }
if grep -q 'window: "Khoj test: dialog" maximized' < <(tail -n +"$((mark + 1))" "$OUT/session.log"); then
  echo "small screens: a dialog was maximized"; fails=$((fails + 1)); fi
mark=$(wc -l < "$OUT/session.log")
wins 1600x900 app-1600x900
if grep -q 'window: "Khoj test: app" maximized' < <(tail -n +"$((mark + 1))" "$OUT/session.log"); then
  echo "small screens: the app window was maximized on a 1600x900 screen"; fails=$((fails + 1)); fi
grep "labwc: app windows" "$OUT/session.log" | tail -3
wlr-randr --output "$out" --custom-mode 1366x768 || echo "wlr-randr failed"
sleep 1
alive
grep -E 'window: |panel: |labwc: |sysnotice: |policyd: |focus: |khoj-url: |lock: |lockwarn: |profile: |flatpak: |portal: |command: |CRITICAL|WARNING|error' "$OUT/session.log" | head -80
ls /usr/share/applications/khoj-desktop-*.desktop
kill $session 2>/dev/null
sleep 1
echo "screens: $fails failures"
[ $fails = 0 ]
