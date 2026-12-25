#!/usr/bin/env bash
# Runs as "student" inside dbus-run-session, started by headless-test.sh: the desktop session on labwc's headless
# backend at 1366x768 with the core apps installed. Each app is opened through khoj-shell (as from Start), shot with
# grim, and closed; then every Settings page, in light and dark, English and Hindi. Then "Check for updates" and its
# answers, and every Settings text field at 1024x600 and 1366x768 with the on-screen keyboard open.
# Shots go to $OUT/*.png.
set -uo pipefail
: "${OUT:?}" "${SRC:?}"
export WLR_BACKENDS=headless WLR_RENDERER=pixman WLR_LIBINPUT_NO_DEVICES=1 WLR_HEADLESS_OUTPUTS=1
export KHOJ_BACKLIGHT_DIR=/tmp/khoj-backlight KHOJ_DESKTOP_FIRST_APP=
export XDG_CONFIG_HOME=$HOME/.config
export GSK_RENDERER=cairo LIBGL_ALWAYS_SOFTWARE=1 GTK_A11Y=none
/usr/lib/khoj-os/desktop/khoj-desktop-session > "$OUT/session.log" 2>&1 &
session=$!
for _ in $(seq 60); do [ -S "$XDG_RUNTIME_DIR/khoj-shell.sock" ] && break; sleep 0.5; done
export WAYLAND_DISPLAY=wayland-0
if [ ! -S "$XDG_RUNTIME_DIR/khoj-shell.sock" ]; then
  echo "khoj-shell did not start"; cat "$OUT/session.log"; exit 1
fi
out=$(wlr-randr | awk 'NR==1{print $1}')
wlr-randr --output "$out" --custom-mode 1366x768 || echo "wlr-randr failed"
ls -l "$XDG_CONFIG_HOME/gtk-4.0/" || echo "no gtk-4.0 config: the session hook did not run"
sleep 2

fails=0
cmd() { khoj-shell --cmd "$1" || { echo "command $1 failed"; fails=$((fails + 1)); }; }
shot() {
  sleep "${2:-1.5}"
  if grim "$OUT/$1.png"; then echo "shot $1"; else echo "grim $1 failed"; fails=$((fails + 1)); fi
}
alive() { kill -0 $session 2>/dev/null || { echo "the session died"; tail -50 "$OUT/session.log"; exit 1; }; }
stop_apps() {
  # by command line: process names stop at 15 characters (gnome-calculato, gnome-text-edit)
  pkill -f '^(/usr/bin/)?(nautilus|gnome-calculator|gnome-text-editor|papers|loupe|snapshot|amberol|khoj-settings)( |$)'
  pkill -f '/usr/bin/showtime'
  sleep 1
}
state() { # python on the service state, e.g. 's["mode"]="school"'
  python3 -I -c "import json; d=json.load(open('/tmp/services.json')); s=d['state']; $1; json.dump(d, open('/tmp/services.json','w'))"
}
D=$HOME/Documents P=$HOME/Pictures
apps() { # <suffix>
  local x=$1
  cmd "open:files|$HOME";                               shot "app-files-$x" 3;      stop_apps
  cmd launch:calc;                                      shot "app-calculator-$x" 3; stop_apps
  cmd "open:notes|$D/Homework.txt";                     shot "app-notes-$x" 3;      stop_apps
  cmd "open:documents|$D/Science - Light and shadows.pdf"; shot "app-documents-$x" 4; stop_apps
  cmd "open:photos|$P/Science fair.png";                shot "app-photos-$x" 4;     stop_apps
  cmd launch:camera;                                    shot "app-camera-$x" 5;     stop_apps
  cmd "open:music|$HOME/Music/Morning assembly.ogg";       shot "app-music-$x" 4;      stop_apps
  cmd "open:videos|$HOME/Videos/Class 7 - Light and shadow.webm"; shot "app-videos-$x" 5; stop_apps
  alive
}
export KHOJ_LOGO=$SRC/branding/logo/khoj-os-symbol.svg   # installed by branding/ in the image
export KHOJ_SETTINGS_BETA=1   # the beta rows on Software updates, as with beta/ installed
PAGES="network display sound language access updates family profiles about"
settings_pages() { # <lang> <suffix>
  local l=$1 x=$2
  KHOJ_SETTINGS_PIN='' khoj-settings --lang="$l" --page=network > "$OUT/settings-$x.log" 2>&1 &
  sleep 4
  for p in $PAGES; do
    khoj-settings --page="$p"
    shot "settings-$p-$x" 2.5
  done
  stop_apps
  # The parental controls page unlocked, as after the guardian PIN (checked by policyd, here the stand-in).
  KHOJ_SETTINGS_PIN=2468 khoj-settings --lang="$l" --page=family >> "$OUT/settings-$x.log" 2>&1 &
  shot "settings-family-unlocked-$x" 5
  stop_apps
  alive
}

for t in light dark; do
  cmd "theme:$t"
  sleep 1.5
  gsettings get org.gnome.desktop.interface color-scheme
  timeout 20 python3 -I "$SRC/core-apps/ci/css-probe.py" 2>&1 | grep css-probe || true
  apps "$t"
  settings_pages en "$t"
  cmd quick; shot "quick-settings-$t"; cmd close
done

# Hindi (the apps' own translations, with our names), light.
cmd theme:light
cmd lang:hi
sleep 1
cmd "open:files|$HOME"; shot app-files-hi-light 3; stop_apps
cmd launch:calc; shot app-calculator-hi-light 3; stop_apps
cmd "open:videos|$HOME/Videos/Class 7 - Light and shadow.webm"; shot app-videos-hi-light 5; stop_apps
settings_pages hi hi-light
cmd start; shot start-hi-light; cmd close
# Tamil: typing follows the computer's language (Tamil by sound or InScript, the quick settings tile).
cmd lang:ta
sleep 1
khoj-settings --lang=ta --page=language > /dev/null 2>&1 &
shot settings-language-ta-light 4
stop_apps
cmd quick; shot quick-settings-ta-light; cmd close
cmd lang:en

# School mode, then exam mode: the family page becomes School, and Camera is refused.
state 's["mode"]="school"; s["server_name"]="Kendriya Vidyalaya No. 2"; s["linked"]=True'
khoj-settings --lang=en --page=family > /dev/null 2>&1 &
shot settings-school-light 4
stop_apps
state 's["policy"]["exam_mode"]=True'
cmd refresh
khoj-settings --lang=en --page=family > /dev/null 2>&1 &
shot settings-school-exam-light 4
stop_apps
cmd launch:camera
shot camera-exam-refused-light 2
stop_apps
state 's["mode"]="home"; s["linked"]=False; s["policy"]["exam_mode"]=False'

# Camera without GNOME's portal (khoj-portal-backend stands in for it): Snapshot itself must still open its window.
# The CI machine has no camera, so this skips khoj-camera's "No camera found" check.
KHOJ_CAMERA_SKIP_CHECK=1 /usr/lib/khoj-os/core-apps/khoj-camera > "$OUT/camera-no-portal.log" 2>&1 &
shot camera-snapshot-no-portal-light 6
if grep -q "window: app_id=org.gnome.Snapshot" "$OUT/session.log"; then echo "ok: Snapshot opens without GNOME's portal"
else echo "FAILED: Snapshot did not open a window"; tail -20 "$OUT/camera-no-portal.log"; fails=$((fails + 1)); fi
stop_apps

# Screenshot: Print takes the whole screen, saves it to Pictures/Screenshots and says so.
cmd launch:screenshot
shot screenshot-toast-light 2
ls -l "$HOME/Pictures/Screenshots/" || { echo "no screenshot was saved"; fails=$((fails + 1)); }
cmd start; shot start-light; cmd close

# Settings' app actions on the session bus (org.gtk.Actions): act <action> <parameter list>.
act() {
  gdbus call --session --dest in.khoj.Settings --object-path /in/khoj/Settings --method org.gtk.Actions.Activate \
    "$1" "$2" '{}' > /dev/null || { echo "action $1 failed"; fails=$((fails + 1)); }
}
expect() { # <log> <text> <what>
  if grep -qF -- "$2" "$1"; then echo "ok: $3"; else echo "FAILED: $3 (no \"$2\" in $1)"; fails=$((fails + 1)); fi
}

# Software updates: "Check for updates" is POST /v1/update/check on policyd (the stand-in answers as policyd does),
# each answer in plain words, and "Last checked ..." from GET /v1/update's checked_at.
U=$OUT/settings-updates-check.log
state 'import datetime; d["update"]["checked_at"]=(datetime.datetime.now(datetime.timezone.utc)-datetime.timedelta(minutes=20)).isoformat(timespec="seconds"); d["check_fail"]=True'
khoj-settings --lang=en --page=updates > "$U" 2>&1 &
shot settings-updates-last-checked-light 4
expect "$U" "Last checked 20 minutes ago" "updates: says when it last checked, from checked_at"
act check-updates '[]'
shot settings-updates-unavailable-light 1
expect "$U" "updates: check answered 503 update_unavailable" "updates: 503 from policyd"
expect "$U" "updates: said Can't check right now. Try again later." "updates: 503 in plain words"
state 'd["check_fail"]=False'
act check-updates '[]'
shot settings-updates-checking-light 0.8
expect "$U" "updates: check answered 202" "updates: 202 from policyd"
expect "$U" "updates: Checking for updates" "updates: shows Checking while the check runs"   # GLib logs … as ? in C
sleep 8   # the stand-in's check takes 3 s; the page refreshes every 4 s
expect "$U" "updates: Khoj OS is up to date | Last checked just now" "updates: Last checked just now once it finished"
shot settings-updates-checked-now-light 0.5
act check-updates '[]'
shot settings-updates-wait-light 1
expect "$U" "updates: check answered 429 rate_limited" "updates: 429 within a minute"
expect "$U" "updates: said You just checked. Try again in a minute." "updates: 429 in plain words"
state 's["policy"]["updates_paused"]=True'
act check-updates '[]'
shot settings-updates-paused-light 1
expect "$U" "updates: check answered 409 updates_paused" "updates: 409 while paused"
expect "$U" "updates: said Updates are paused" "updates: 409 in plain words"
stop_apps
state 's["policy"]["updates_paused"]=False'
grep -E "updates: |CRITICAL|WARNING" "$U" | head -40
khoj-settings --lang=hi --page=updates > /dev/null 2>&1 &
shot settings-updates-checked-hi-light 4
stop_apps

# The on-screen keyboard at 1024x600 and 1366x768 (the usual old laptop): the bottom 330 px are kept for it (the
# shell's stand-in keyboard, an exclusive zone as osk/ has). Settings opens maximized there, so the window gets
# shorter; every text field it has must then be fully in view, above the keyboard, in its scroll and in the window
# (inview.c logs where it put it), and the window must end above the keyboard.
osk_field() { # <W>x<H> <name> <page> <focus> [PIN]
  local size=$1 name=$2 log=$OUT/settings-osk-$2-$1.log line above=$(( ${1#*x} - 330 ))
  KHOJ_SETTINGS_PIN=${5:-} khoj-settings --lang=en --page="$3" > "$log" 2>&1 &
  sleep 4
  act focus "[<'$4'>]"
  sleep 1.5
  cmd test-osk:330
  shot "settings-osk-$name-$size" 2.5
  line=$(grep "settings: focus at" "$log" | tail -1)
  echo "keyboard ($name, $size): ${line:-$(grep 'settings: no ' "$log" | tail -1)}"
  # shellcheck disable=SC2046   # six numbers, split on purpose
  set -- $(printf '%s\n' "$line" | sed -n 's/.*focus at \(-*[0-9]*\)-\(-*[0-9]*\) of \([0-9]*\) px in its scroll, \(-*[0-9]*\)-\(-*[0-9]*\) of the \([0-9]*\) px window.*/\1 \2 \3 \4 \5 \6/p')
  if [ $# = 6 ] && [ "$1" -ge 0 ] && [ "$2" -le "$3" ] && [ "$4" -ge 0 ] && [ "$5" -le "$6" ] && [ "$6" -le "$above" ]; then
    echo "ok: keyboard ($name, $size): the field is fully in view above the keyboard"
  else
    echo "FAILED: keyboard ($name, $size): the focused field is not fully in view above the keyboard"; fails=$((fails + 1))
  fi
  cmd test-osk:0
  stop_apps
}
for size in 1024x600 1366x768; do
  wlr-randr --output "$out" --custom-mode "$size" || echo "wlr-randr failed"
  sleep 2
  osk_field "$size" wifi-password network "wifi-password:School-Lab"
  osk_field "$size" pin-card family pin
  osk_field "$size" pin-dialog updates pin-dialog
  osk_field "$size" new-pin family new-pin 2468
  osk_field "$size" typing-try language typing-try
done

alive
grep -E 'window: |command: |start: |CRITICAL|WARNING|error' "$OUT/session.log" | head -120
for f in "$OUT"/settings-*.log; do echo "== $f"; grep -E 'CRITICAL|WARNING|error|Gtk-' "$f" | sort | uniq -c | head -30; done
kill $session 2>/dev/null
sleep 1
echo "screens: $fails failures"
[ $fails = 0 ]
