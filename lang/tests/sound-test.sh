#!/usr/bin/env bash
# Sound test: read-aloud reaches the speakers through PipeWire, as in the student's session (PipeWire, WirePlumber and
# pipewire-pulse in the user session; the container has no sound card, so a null sink stands in for the speakers and
# its monitor is recorded). Three players, each recorded and checked for real audio:
#   aplay        ALSA's default device, routed through PipeWire by pipewire-alsa (khoj-tts say --play, which
#                speech-dispatcher's khoj-piper module and so Orca use)
#   speechd      speech-dispatcher itself: Hindi (khoj-piper) and Marathi (eSpeak NG, speechd's own audio output)
#   browser      the Khoj browser in Cage, as the kiosk session runs it, playing a /v1/speak WAV as reader-mode does
#                (pipewire-pulse)
#
# usage: sound-test.sh <out dir>   (as a normal user, inside dbus-run-session, after lang/install-into-rootfs.sh)
set -euo pipefail
OUT=$1
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
XDG_RUNTIME_DIR=$(mktemp -d) && chmod 700 "$XDG_RUNTIME_DIR"
export XDG_RUNTIME_DIR
export KHOJ_TTS_STATE=$XDG_RUNTIME_DIR/khoj-tts
API=http://127.0.0.1:8738
fail=0
pids=()
# shellcheck disable=SC2329 # run by the EXIT trap
cleanup() {
  for p in "${pids[@]}"; do kill "$p" 2>/dev/null || true; done
  pkill -u "$(id -u)" -f speech-dispatcher 2>/dev/null || true
}
trap cleanup EXIT
wait_for() { # path what
  for _ in $(seq 1 100); do [ -e "$1" ] && return 0; sleep 0.1; done
  echo "FAIL $2 did not start"; return 1
}

# The session's sound server, as the user units start it.
pipewire >"$OUT/pipewire.log" 2>&1 &
pids+=("$!")
wait_for "$XDG_RUNTIME_DIR/pipewire-0" pipewire
wireplumber >"$OUT/wireplumber.log" 2>&1 &
pids+=("$!")
pipewire-pulse >"$OUT/pipewire-pulse.log" 2>&1 &
pids+=("$!")
wait_for "$XDG_RUNTIME_DIR/pulse/native" pipewire-pulse
pactl load-module module-null-sink sink_name=khoj_speakers sink_properties=device.description=khoj-speakers >/dev/null
sleep 1
pactl set-default-sink khoj_speakers
pactl info | grep -E '^(Server Name|Default Sink)' | tee "$OUT/pactl-info.txt"

python3 -I -B /usr/lib/khoj-os/lang/khoj-tts serve --listen 127.0.0.1:8738 >"$OUT/khoj-tts.log" 2>&1 &
pids+=("$!")
for _ in $(seq 1 50); do curl -fs "$API/healthz" >/dev/null && break; sleep 0.2; done

loud() { # wav name: the loudest second must be speech, not silence
  python3 -I - "$1" "$2" <<'PY'
import array, math, sys, wave
w = wave.open(sys.argv[1], "rb")
rate, n = w.getframerate(), w.getnframes()
s = array.array("h", w.readframes(n))
win = rate
best = max((math.sqrt(sum(x * x for x in s[i:i + win]) / win) for i in range(0, max(1, len(s) - win), win // 2)),
           default=0.0)
ok = best > 300
print(f"{'PASS' if ok else 'FAIL'} sound {sys.argv[2]}: {n / rate:.1f} s recorded, loudest second rms {best:.0f}")
sys.exit(0 if ok else 1)
PY
}
record() { # name seconds command...: records the speakers while the command plays
  local name=$1 secs=$2 rec; shift 2
  rec="$OUT/rec-$name.wav"
  parecord --device=khoj_speakers.monitor --file-format=wav --channels=1 --rate=22050 --format=s16le "$rec" &
  local r=$!
  sleep 0.5
  "$@" || echo "note $name: the player exited with $?"
  sleep "$secs"
  kill -INT "$r" 2>/dev/null || true
  wait "$r" 2>/dev/null || true
  loud "$rec" "$name" || fail=1
}

# 1. aplay through ALSA's default device (pipewire-alsa), as khoj-tts say --play does for speech-dispatcher.
# shellcheck disable=SC2329 # run by record
play_say() {
  printf 'नमस्ते! आज हम विज्ञान पढ़ेंगे।' |
    python3 -I -B /usr/lib/khoj-os/lang/khoj-tts say --lang hi --play
}
record aplay 1 play_say

# 2. speech-dispatcher (Orca's way to speak): Hindi with the Piper module, Marathi with eSpeak NG.
mkdir -p "$OUT/speechd-log"
speech-dispatcher -d -t 120 -l 4 -L "$OUT/speechd-log" >>"$OUT/speechd-log/stdout.txt" 2>&1 || true
wait_for "$XDG_RUNTIME_DIR/speech-dispatcher/speechd.sock" speech-dispatcher || fail=1
record speechd-hi 1 spd-say -w -l hi "नमस्ते! आज हम विज्ञान पढ़ेंगे।"
record speechd-mr 1 spd-say -w -l mr "नमस्कार! आज आपण विज्ञान वाचूया."

# 3. The Khoj browser in Cage, the kiosk's compositor, playing read-aloud audio from 127.0.0.1:8738. The page is served
#    from the origin khoj-tts allows (127.0.0.1:8730, the web UI's). A student starts read-aloud with a click; the
#    autoplay flag stands in for that click.
BROWSER=""
for b in /opt/khoj/khoj-browser /usr/bin/khoj-browser-stable /opt/khoj/chrome; do
  if [ -x "$b" ]; then BROWSER=$b; break; fi
done
if [ -z "$BROWSER" ]; then echo "FAIL browser: Khoj browser not installed"; fail=1; else
  page=$(mktemp -d)
  cat > "$page/read.html" <<'HTML'
<!doctype html><meta charset="utf-8"><title>loading</title>
<script>
fetch("http://127.0.0.1:8738/v1/speak", {method: "POST", headers: {"Content-Type": "application/json"},
  body: JSON.stringify({text: "नमस्ते! आज हम विज्ञान की किताब का पहला अध्याय पढ़ेंगे।", lang: "hi"})})
  .then(r => r.ok ? r.blob() : Promise.reject("HTTP " + r.status))
  .then(b => { const a = new Audio(URL.createObjectURL(b)); a.onended = () => document.title = "ended";
               document.title = "playing"; return a.play(); })
  .catch(e => document.title = "error: " + e);
</script>
HTML
  (cd "$page" && exec python3 -m http.server 8730 --bind 127.0.0.1) >"$OUT/page-server.log" 2>&1 &
  pids+=("$!")
  cat > "$page/browser.sh" <<EOF
#!/bin/sh
exec "$BROWSER" --ozone-platform=wayland --kiosk --no-first-run --noerrdialogs --disable-session-crashed-bubble \\
  --password-store=basic --no-sandbox --disable-gpu --user-data-dir="$page/profile" \\
  --autoplay-policy=no-user-gesture-required --remote-debugging-port=9223 --remote-allow-origins=* \\
  http://127.0.0.1:8730/read.html >"$OUT/browser.log" 2>&1
EOF
  chmod +x "$page/browser.sh"
  export WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=pixman WLR_HEADLESS_OUTPUTS=1
  export XDG_SESSION_TYPE=wayland
  rec="$OUT/rec-browser.wav"
  parecord --device=khoj_speakers.monitor --file-format=wav --channels=1 --rate=22050 --format=s16le "$rec" &
  r=$!
  cage -s -- "$page/browser.sh" >"$OUT/cage.log" 2>&1 &
  pids+=("$!")
  title=""
  for _ in $(seq 1 120); do
    title=$(python3 "$HERE/cdp.py" 9223 document.title 2>/dev/null || true)
    case $title in ended|error*) break ;; esac
    sleep 0.5
  done
  sleep 0.5
  kill -INT "$r" 2>/dev/null || true
  wait "$r" 2>/dev/null || true
  echo "browser page: $title"
  [ "$title" = ended ] || { echo "FAIL browser: the page says '$title'"; fail=1; }
  loud "$rec" browser || fail=1
  pactl list short clients > "$OUT/pulse-clients.txt" 2>&1 || true
fi

if [ "$fail" != 0 ]; then
  for f in pipewire wireplumber pipewire-pulse khoj-tts browser cage; do
    [ -s "$OUT/$f.log" ] && { echo "--- $f.log (tail)"; tail -n 20 "$OUT/$f.log"; }
  done
fi
exit "$fail"
