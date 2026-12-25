#!/usr/bin/env bash
# Runs as "student" inside dbus-run-session, started by headless-test.sh: the desktop session on labwc's headless
# backend at 1366x768 (khoj-shell, and khoj-osk started by the session's autostart), Fcitx5 with the khojosk
# module, a GTK test field; then osk/tests/run-tests.py (which opens the browser later).
set -uo pipefail
: "${OUT:?}" "${SRC:?}"
export WLR_BACKENDS=headless WLR_RENDERER=pixman WLR_LIBINPUT_NO_DEVICES=1 WLR_HEADLESS_OUTPUTS=1
export KHOJ_DESKTOP_FIRST_APP='' XDG_CONFIG_HOME=$HOME/.config
# The test's screen is a touch screen (there is no input hardware): the keyboard opens when a field gets focus.
export KHOJ_OSK_TOUCH=1
export NO_AT_BRIDGE=0 GTK_A11Y=atspi
/usr/lib/khoj-os/desktop/khoj-desktop-session > "$OUT/session.log" 2>&1 &
session=$!
for _ in $(seq 60); do [ -S "$XDG_RUNTIME_DIR/khoj-shell.sock" ] && [ -S "$XDG_RUNTIME_DIR/khoj-osk.sock" ] && break; sleep 0.5; done
export WAYLAND_DISPLAY=wayland-0
if [ ! -S "$XDG_RUNTIME_DIR/khoj-osk.sock" ]; then
  echo "khoj-osk did not start"; cat "$OUT/session.log"; exit 1
fi
out=$(wlr-randr | awk 'NR==1{print $1}')
wlr-randr --output "$out" --custom-mode 1366x768 || echo "wlr-randr failed"
sleep 1

wayland-info 2>/dev/null | grep -E "input_method|text_input|virtual_keyboard|virtual_pointer" > "$OUT/wayland-globals.txt" || true
cat "$OUT/wayland-globals.txt"

# A profile from an earlier Fcitx5 would hide Khoj's defaults (lang/ime/fcitx5/profile).
ls -la ~/.config/fcitx5 2>/dev/null && cat ~/.config/fcitx5/profile 2>/dev/null
rm -f ~/.config/fcitx5/profile

# Fcitx5 as lang/ime/khoj-ime starts it (Khoj's defaults under the student's settings).
XDG_CONFIG_DIRS=/usr/share/khoj-os/lang/xdg:/etc/xdg \
  fcitx5 --replace --disable=clipboard,xim,xcb,kimpanel,notificationitem --verbose='*=4,wayland=5,waylandim=5,khojosk=5' > "$OUT/fcitx5.log" 2>&1 &
for _ in $(seq 60); do fcitx5-remote >/dev/null 2>&1 && break; sleep 0.25; done
sleep 1
grep -i "khojosk" "$OUT/fcitx5.log" || echo "fcitx5 log has no khojosk line"

# The field's text-input-v3 traffic (enter, enable, commit) goes to gtk-wayland.log, to see why typing reaches it or not.
GTK_DEBUG=modules WAYLAND_DEBUG=client python3 /tmp/osk-test/gtk-field.py 2>&1 \
  | grep --line-buffered -E "text_input|wl_keyboard#[0-9]+\.(enter|leave)|im-module|IM module|Gtk-|Traceback|Error" \
  > "$OUT/gtk-field.log" &
gtk=$!
# The browser is started by run-tests.py when the GTK field is done, so the two never fight over focus.
sleep 3
fcitx_debug() {
  echo "== $1"
  gdbus call --session -d org.fcitx.Fcitx5 -o /controller -m org.fcitx.Fcitx.Controller1.DebugInfo 2>&1 | sed 's/\\n/\n/g'
}
fcitx_debug "after the GTK field started" > "$OUT/fcitx-debug.txt"
{
  echo "== the group"
  gdbus call --session -d org.fcitx.Fcitx5 -o /controller -m org.fcitx.Fcitx.Controller1.InputMethodGroupInfo Default 2>&1
  ls -la ~/.config/fcitx5 2>&1
  echo "== -s keyboard-in: before $(fcitx5-remote -n)"
  fcitx5-remote -s keyboard-in; sleep 0.5
  echo "after $(fcitx5-remote -n)"
  fcitx5-remote -s keyboard-us; sleep 0.3
} >> "$OUT/fcitx-debug.txt" 2>&1
cat "$OUT/fcitx-debug.txt"

python3 -I "$SRC/osk/tests/run-tests.py" "$OUT" /usr/share/khoj-os/osk/layouts 9222 2>&1 | tee "$OUT/tests.log"
status=${PIPESTATUS[0]}
fcitx_debug "after the tests" >> "$OUT/fcitx-debug.txt"
kill "$gtk" 2>/dev/null; pkill -f gtk-field.py 2>/dev/null; pkill -u "$(id -u)" -f khoj-test-browser 2>/dev/null
grep -E 'khoj-osk|backend|command: (lang|layout|set)|CRITICAL|WARNING|error' "$OUT/session.log" | head -120
kill "$session" 2>/dev/null
sleep 1
exit "$status"
