#!/usr/bin/env bash
# Touchpad test: the kiosk's Cage (<version>+khoj1, cage/touchpad-tap.patch) turns on tap to click and natural scrolling
# for a touchpad. A virtual touchpad is made with uinput; Cage runs with the libinput backend (seatd for the session)
# and a headless output, and must report (in its -D debug log) the touchpad with tapping on.
#
# usage: touchpad-test.sh <lang/out dir> <out dir>
# Runs in a privileged debian:trixie container with the host's /dev and /run/udev (lang.yml's touchpad job).
set -euo pipefail
LANG_OUT=$1 OUT=$2
mkdir -p "$OUT"
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
debs=("$LANG_OUT"/debs/cage_*+khoj1_amd64.deb)
[ -f "${debs[0]}" ] || { echo "FAIL touchpad: no cage +khoj1 in $LANG_OUT/debs"; exit 1; }
apt-get install -y -qq --no-install-recommends "${debs[0]}" seatd python3-evdev libinput-tools udev >/dev/null
dpkg-query -W cage

# A two-finger clickpad, like most laptop touchpads.
python3 -I - <<'PY' &
import time
from evdev import UInput, AbsInfo, ecodes as e
abs_x, abs_y = AbsInfo(0, 0, 1200, 0, 0, 12), AbsInfo(0, 0, 800, 0, 0, 12)
caps = {
    e.EV_KEY: [e.BTN_LEFT, e.BTN_TOOL_FINGER, e.BTN_TOUCH, e.BTN_TOOL_DOUBLETAP, e.BTN_TOOL_TRIPLETAP],
    e.EV_ABS: [(e.ABS_X, abs_x), (e.ABS_Y, abs_y), (e.ABS_MT_SLOT, AbsInfo(0, 0, 1, 0, 0, 0)),
               (e.ABS_MT_POSITION_X, abs_x), (e.ABS_MT_POSITION_Y, abs_y),
               (e.ABS_MT_TRACKING_ID, AbsInfo(0, 0, 65535, 0, 0, 0))],
}
with UInput(caps, name="Khoj test touchpad", input_props=[e.INPUT_PROP_POINTER, e.INPUT_PROP_BUTTONPAD]):
    time.sleep(60)
PY
tp=$!
sleep 3
libinput list-devices 2>/dev/null | grep -A20 "Khoj test touchpad" | tee "$OUT/libinput-device.txt" || true

export XDG_RUNTIME_DIR
XDG_RUNTIME_DIR=$(mktemp -d) && chmod 700 "$XDG_RUNTIME_DIR"
SEATD_VTBOUND=0 seatd -g root >"$OUT/seatd.log" 2>&1 &
sd=$!
for _ in $(seq 1 50); do [ -S /run/seatd.sock ] && break; sleep 0.1; done
LIBSEAT_BACKEND=seatd WLR_BACKENDS=headless,libinput WLR_RENDERER=pixman WLR_HEADLESS_OUTPUTS=1 \
  WLR_LIBINPUT_NO_DEVICES=1 timeout 15 cage -D -- sleep 8 >"$OUT/cage.log" 2>&1 || true
kill "$sd" "$tp" 2>/dev/null || true

if grep -q 'Touchpad Khoj test touchpad: tap to click and natural scrolling on' "$OUT/cage.log"; then
  echo "PASS touchpad: Cage turned on tap to click and natural scrolling"
else
  echo "FAIL touchpad: Cage did not report the touchpad"
  tail -n 40 "$OUT/cage.log"; tail -n 20 "$OUT/seatd.log"
  exit 1
fi
