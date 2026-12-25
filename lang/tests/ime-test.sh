#!/usr/bin/env bash
# IME test: types phonetic Hindi into the Khoj browser (Chromium, Wayland) running in a headless compositor, through
# Fcitx5 + GoVarnam, and checks the Devanagari that the page receives. Keys go in through the compositor
# (wtype, virtual-keyboard-v1), the same path as a real keyboard, so the browser gets the text over text-input-v3.
#
# usage: ime-test.sh <cage|labwc> <expect> <out dir>
#   expect=ime    the input method must work (the patched cage, labwc)
#   expect=none   the compositor has no input-method support (Debian's own cage): the text must arrive as plain
#                 ASCII. This records the text-input-v3 gap that cage/ime-relay.patch closes.
# Runs in a debian:trixie container after lang/install-into-rootfs.sh (ROOTDIR=/) and the Khoj browser package.
set -euo pipefail
COMP=$1 EXPECT=$2 OUT=$3
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
PORT=9222

BROWSER=""
for b in /opt/khoj/khoj-browser /usr/bin/khoj-browser-stable /opt/khoj/chrome; do
  if [ -x "$b" ]; then BROWSER=$b; break; fi
done
[ -n "$BROWSER" ] || { echo "Khoj browser not installed" >&2; exit 1; }

export XDG_RUNTIME_DIR HOME
XDG_RUNTIME_DIR=$(mktemp -d) && chmod 700 "$XDG_RUNTIME_DIR"
HOME=$(mktemp -d)
export WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=pixman WLR_HEADLESS_OUTPUTS=1
export XDG_SESSION_TYPE=wayland LANG=C.UTF-8
unset WAYLAND_DISPLAY DISPLAY

# The kiosk's flags (overlay/rootfs/usr/local/bin/khoj-session), plus what a root container needs and DevTools.
cat > "$HOME/browser.sh" <<EOF
#!/bin/sh
exec "$BROWSER" --ozone-platform=wayland --kiosk --no-first-run --noerrdialogs --disable-session-crashed-bubble \
  --password-store=basic --no-sandbox --disable-gpu --user-data-dir="$HOME/profile" \
  --remote-debugging-port=$PORT --remote-allow-origins=* "file://$HERE/ime-page.html" >"$OUT/browser.log" 2>&1
EOF
chmod +x "$HOME/browser.sh"

pids=()
# shellcheck disable=SC2329 # run by the EXIT trap
cleanup() {
  for p in "${pids[@]}"; do kill "$p" 2>/dev/null || true; done
  wait 2>/dev/null || true
}
trap cleanup EXIT

case $COMP in
  cage) cage -s -- "$HOME/browser.sh" >"$OUT/compositor.log" 2>&1 & ;;
  labwc) labwc -s "$HOME/browser.sh" >"$OUT/compositor.log" 2>&1 & ;;
  *) echo "unknown compositor $COMP" >&2; exit 2 ;;
esac
pids+=("$!")
echo "compositor: $(dpkg-query -W "$COMP")"

for _ in $(seq 1 100); do
  s=$(find "$XDG_RUNTIME_DIR" -maxdepth 1 -type s -name 'wayland-*' | head -1)
  [ -n "$s" ] && break
  sleep 0.2
done
[ -n "${s:-}" ] || { cat "$OUT/compositor.log"; echo "no Wayland socket" >&2; exit 1; }
export WAYLAND_DISPLAY=${s##*/}

# The production start script, as khoj-ime.service runs it.
/usr/lib/khoj-os/lang/khoj-ime --verbose='*=4' >"$OUT/fcitx5.log" 2>&1 &
pids+=("$!")

for _ in $(seq 1 150); do
  curl -fs "http://127.0.0.1:$PORT/json/version" >/dev/null && break
  sleep 0.2
done
curl -fs "http://127.0.0.1:$PORT/json/version" | tee "$OUT/browser-version.json"; echo
for _ in $(seq 1 100); do
  fcitx5-remote >/dev/null 2>&1 && break
  sleep 0.2
done

cdp() { python3 "$HERE/cdp.py" "$PORT" "$1"; }
value() { cdp "document.getElementById('t').value"; }
clear_field() { cdp "(()=>{const t=document.getElementById('t'); t.value=''; t.focus(); return document.hasFocus()})()" >/dev/null; }
type_text() { wtype -d 30 "$1"; sleep 1.5; }
im() { fcitx5-remote -n 2>/dev/null || echo "?"; }
shot() { grim "$OUT/$1.png" 2>/dev/null || true; }

sleep 2
clear_field
echo "focused: $(cdp 'document.hasFocus() && document.activeElement.id')"
echo "input method at start: $(im)"

fail=0
check() { # name got want-regex
  if grep -Pq -- "$3" <<<"$2"; then echo "PASS $1: '$2'"; else echo "FAIL $1: '$2' (wanted /$3/)"; fail=1; fi
}

# 1. Ctrl+Space turns on the default input method (Hinglish, "hi"), as a student would.
wtype -M ctrl -k space -m ctrl
sleep 0.3
shot "$COMP-switched"   # no input-method name pop-up under the text box (fcitx5 config: ShowInputMethodInformation)
sleep 0.7
started_im=$(im)
echo "after Ctrl+Space: $started_im"

# 2. Phonetic Hindi. Space commits the first suggestion. With the word lists, these are the words a student means.
declare -A meant=([namaste]=नमस्ते [bharat]=भारत [kitab]=किताब [pani]=पानी [school]=स्कूल)
words=(namaste bharat kitab vigyan pani school)
results=()
for w in "${words[@]}"; do
  clear_field
  if [ "$w" = vigyan ]; then wtype -d 30 "$w"; sleep 1.5; shot "$COMP-candidates"; wtype " "; sleep 1.5
  else type_text "$w "; fi
  got=$(value)
  results+=("$w=$got")
  if [ "$EXPECT" = ime ]; then
    check "hinglish:$w" "$got" '^\p{Devanagari}+\s?$'
    if [ -n "${meant[$w]:-}" ]; then
      if [ "${got% }" = "${meant[$w]}" ]; then echo "PASS first:$w: ${meant[$w]}"
      else echo "note first:$w: '$got' first, '${meant[$w]}' meant (the top-3 check below decides)"; fi
    fi
  else
    check "no-ime:$w" "$got" "^$w ?\$"
  fi
done

if [ "$EXPECT" = ime ]; then
  [ "$started_im" = hi ] || { echo "FAIL Ctrl+Space should select hi, got $started_im"; fail=1; }
  # 3. The other phonetic schemes (GoVarnam): one word each, which must come out in that language's script.
  for spec in mr:namaskar:Devanagari gu:namaste:Gujarati bn:bhalo:Bengali kn:namaskara:Kannada \
              ta:vanakkam:Tamil te:namaskaram:Telugu; do
    IFS=: read -r id word script <<<"$spec"
    fcitx5-remote -s "$id" || echo "fcitx5-remote -s $id: exit $?"; sleep 0.5
    if [ "$(im)" != "$id" ]; then echo "FAIL phonetic:$id: input method is $(im)"; fail=1; continue; fi
    clear_field || echo "clear_field failed"; type_text "$word "
    got=$(value) || got="<no value: the page did not answer>"
    results+=("$id:$word=$got")
    check "phonetic:$id:$word" "$got" "^[\\p{$script}\\x{200c}\\x{200d}]+\\s?\$"
  done
  # 4. InScript: fcitx5 maps physical keys through the "in" layout and its variants, so press real keycodes
  #    (wtype's own keymap would hide them). The K key (evdev 37) is KA in each script.
  for spec in keyboard-in:क keyboard-in-marathi:क keyboard-in-guj:ક keyboard-in-ben_inscript:ক \
              keyboard-in-kan:ಕ keyboard-in-tam:க keyboard-in-tel:క; do
    name=${spec%%:*} want=${spec#*:}
    fcitx5-remote -s "$name"; sleep 0.5
    if [ "$(im)" != "$name" ]; then echo "FAIL inscript:$name: input method is $(im)"; fail=1; continue; fi
    clear_field; python3 -I "$HERE/vkbd.py" 37; sleep 1
    check "inscript:$name" "$(value)" "^$want\$"
  done
  # 5. The word lists: khoj-ime gave them to this student, and each word is among the first three suggestions
  #    (the same check as ci-prebuild.sh, here on the student's own copy, as Fcitx5 reads it).
  ldir=$HOME/.local/share/varnam/learnings probe=$(mktemp -d)
  #    Hindi is required; Marathi and Gujarati are reported (as in ci-prebuild.sh).
  for spec in "hi|namaste=नमस्ते bharat=भारत pani=पानी school=स्कूल kitab=किताब" \
              "mr|namaskar=नमस्कार pani=पाणी ghar=घर mulga=मुलगा" \
              "gu|namaste=નમસ્તે gujarat=ગુજરાત ghar=ઘર pani=પાણી"; do
    l=${spec%%|*}
    required=0; [ "$l" != hi ] || required=1
    if [ ! -s "$ldir/$l.vst.learnings" ]; then echo "FAIL seed:$l: no $ldir/$l.vst.learnings"; fail=1; continue; fi
    echo "PASS seed:$l: $(du -h "$ldir/$l.vst.learnings" | cut -f1)"
    cp "$ldir/$l.vst.learnings" "$probe/"
    # shellcheck disable=SC2086 # the words
    if ! python3 -I "$HERE/varnam-top3.py" "/usr/share/varnam/schemes/$l.vst" "$probe/$l.vst.learnings" ${spec#*|}; then
      if [ "$required" = 1 ]; then fail=1; else echo "note top3:$l: reported, not required"; fi
    fi
  done
  grep 'varnam-seed' "$OUT/fcitx5.log" || true
  # A second start finds the lists in place.
  grep -q 'up to date' <<<"$(python3 -I -B /usr/lib/khoj-os/lang/varnam-seed)" || { echo "FAIL seed: not idempotent"; fail=1; }
  # 6. Back to English: the letters arrive unchanged.
  fcitx5-remote -s keyboard-us; sleep 0.5
  clear_field; type_text "school 2"
  check "english" "$(value)" '^school 2$'
fi
shot "$COMP-final"

{
  echo "compositor=$COMP expect=$EXPECT"
  printf '%s\n' "${results[@]}"
} > "$OUT/results.txt"
cat "$OUT/results.txt"
if [ "$fail" != 0 ]; then
  echo "--- fcitx5.log (tail)"; tail -40 "$OUT/fcitx5.log" || true
  echo "--- compositor.log (tail)"; tail -40 "$OUT/compositor.log" || true
fi
exit "$fail"
