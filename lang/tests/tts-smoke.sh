#!/usr/bin/env bash
# Read-aloud smoke test: khoj-tts speaks Hindi, English, Marathi, Gujarati, Bangla, Kannada, Tamil and Telugu over
# its HTTP API (with every voice of voices.tsv but the non-commercial ones: lang.yml prebuilds KHOJ_LANG_VOICES=all),
# reads a language without a Piper voice with eSpeak NG, refuses what it must refuse, and speech-dispatcher (what
# Orca uses) speaks through the khoj-piper module.
# Runs in a debian:trixie container after lang/install-into-rootfs.sh (ROOTDIR=/). Audio goes to <out dir>.
set -euo pipefail
OUT=${1:-tts-out}
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT"
API=http://127.0.0.1:8738
tts() { python3 -I -B /usr/lib/khoj-os/lang/khoj-tts "$@"; }

tts check
python3 -I -B /usr/lib/khoj-os/lang/khoj-tts serve > "$OUT/khoj-tts.log" 2>&1 &
server=$!
fbserver=""
trap 'kill $server $fbserver 2>/dev/null || true; pkill -f speech-dispatcher 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do curl -fs "$API/healthz" >/dev/null && break; sleep 0.2; done
curl -fsS "$API/v1/status" | tee "$OUT/status.json"; echo

fail=0
speak() { # name lang text min_s max_s [voice wanted]
  local t0 t1 code voice
  t0=$(date +%s%N)
  code=$(curl -sS -o "$OUT/$1.wav" -D "$OUT/$1.headers" -w '%{http_code}' -H 'Content-Type: application/json' \
    -H 'Origin: http://127.0.0.1:8730' --data-binary "$(python3 -c 'import json,sys; print(json.dumps({"text": sys.argv[1], "lang": sys.argv[2]}))' "$3" "$2")" \
    "$API/v1/speak")
  t1=$(date +%s%N)
  voice=$(grep -i '^x-khoj-voice' "$OUT/$1.headers" | tr -d '\r' | cut -d' ' -f2)
  echo "$1: HTTP $code in $(( (t1 - t0) / 1000000 )) ms, voice $voice"
  [ "$code" = 200 ] || { cat "$OUT/$1.wav"; echo; fail=1; return; }
  [ -z "${6:-}" ] || [ "$voice" = "$6" ] || { echo "FAIL $1: voice $voice, wanted $6"; fail=1; }
  grep -qi '^access-control-allow-origin: http://127.0.0.1:8730' "$OUT/$1.headers" || { echo "FAIL $1: no CORS header"; fail=1; }
  python3 "$HERE/wavcheck.py" "$OUT/$1.wav" "$4" "$5" || { echo "FAIL $1: audio check"; fail=1; }
}
speak hindi hi "नमस्ते! आज हम विज्ञान की किताब का पहला अध्याय पढ़ेंगे। पौधे सूरज की रोशनी से अपना भोजन बनाते हैं।" 3 25
speak english en "Hello! Today we will read the first chapter of our science book. Plants make their food from sunlight." 3 25
speak hindi-auto auto "भारत एक विशाल देश है।" 1 10 hi_IN-rohan-medium
speak marathi mr "नमस्कार! आज आपण विज्ञानाचा पहिला धडा वाचूया." 1 20 mr_IN-google-medium
speak gujarati gu "નમસ્તે! આજે આપણે વિજ્ઞાનનો પહેલો પાઠ વાંચીશું." 1 20 gu_IN-google-medium
speak bangla bn "নমস্কার! আজ আমরা বিজ্ঞান বইয়ের প্রথম অধ্যায় পড়ব।" 1 20 bn_BD-google-medium
speak kannada kn "ನಮಸ್ಕಾರ! ಇಂದು ನಾವು ವಿಜ್ಞಾನದ ಮೊದಲ ಪಾಠವನ್ನು ಓದೋಣ." 1 20 kn_IN-google-medium
speak tamil ta "வணக்கம்! இன்று நாம் அறிவியல் புத்தகத்தின் முதல் பாடத்தைப் படிப்போம்." 1 20 ta_IN-google-medium
speak telugu te "నమస్కారం! ఈ రోజు మనం సైన్స్ పుస్తకంలో మొదటి పాఠం చదువుదాం." 1 20 te_IN-google-medium
speak tamil-auto auto "வணக்கம்! இது ஒரு சோதனை." 1 15 ta_IN-google-medium
speak gujarati-auto auto "આ એક પરીક્ષણ છે." 1 15 gu_IN-google-medium

# eSpeak NG fallback: an image with only the Hindi and English Piper voices (the default image has no bn kn ta te
# ones) reads the other languages with eSpeak NG.
VDIR=/usr/share/khoj-os/lang/voices
fb=$(mktemp -d)
for f in "$VDIR"/hi_IN-rohan-medium.onnx* "$VDIR"/en_GB-cori-medium.onnx*; do ln -s "$f" "$fb/"; done
python3 -I -c 'import json, sys
d = json.load(open(sys.argv[1]))
d["voices"] = [v for v in d["voices"] if v["id"] in ("hi_IN-rohan-medium", "en_GB-cori-medium")]
json.dump(d, open(sys.argv[2], "w"))' "$VDIR/voices.json" "$fb/voices.json"
KHOJ_TTS_VOICES=$fb python3 -I -B /usr/lib/khoj-os/lang/khoj-tts serve --listen 127.0.0.1:8748 > "$OUT/khoj-tts-fallback.log" 2>&1 &
fbserver=$!
API_MAIN=$API API=http://127.0.0.1:8748
for _ in $(seq 1 50); do curl -fs "$API/healthz" >/dev/null && break; sleep 0.2; done
curl -fsS "$API/v1/status" | tee "$OUT/status-fallback.json"; echo
speak tamil-espeak ta "வணக்கம்! இன்று நாம் அறிவியல் புத்தகத்தின் முதல் பாடத்தைப் படிப்போம்." 1 20 espeak-ng-ta
speak bangla-espeak-auto auto "আজ আমরা বিজ্ঞান বইয়ের প্রথম অধ্যায় পড়ব।" 1 20 espeak-ng-bn
speak marathi-espeak mr "आज आपण विज्ञानाचा पहिला धडा वाचूया." 1 20 espeak-ng-mr
speak hindi-piper hi "भारत एक विशाल देश है।" 1 10 hi_IN-rohan-medium
kill "$fbserver" 2>/dev/null || true
API=$API_MAIN

refuse() { # name want-code curl args...
  local name=$1 want=$2 code; shift 2
  code=$(curl -s -o "$OUT/refuse-$name.json" -w '%{http_code}' "$@")
  if [ "$code" = "$want" ]; then echo "PASS refuse $name: $code $(cat "$OUT/refuse-$name.json")"
  else echo "FAIL refuse $name: got $code, want $want"; fail=1; fi
}
J='Content-Type: application/json'
refuse other-origin 403 -H "$J" -H 'Origin: https://example.com' --data '{"text":"hi","lang":"en"}' "$API/v1/speak"
refuse other-host 421 -H "$J" -H 'Host: evil.example.com' --data '{"text":"hi","lang":"en"}' "$API/v1/speak"
refuse not-json 415 -H 'Content-Type: text/plain' --data 'hello' "$API/v1/speak"
refuse bad-lang 400 -H "$J" --data '{"text":"hola","lang":"es"}' "$API/v1/speak"
refuse bad-lang-ml 400 -H "$J" --data '{"text":"hello","lang":"ml"}' "$API/v1/speak"
refuse empty 400 -H "$J" --data '{"text":"   ","lang":"en"}' "$API/v1/speak"
refuse too-long 413 -H "$J" --data "{\"text\":\"$(head -c 6000 /dev/zero | tr '\0' a)\",\"lang\":\"en\"}" "$API/v1/speak"
refuse unknown-path 404 "$API/v2/speak"
refuse preflight 204 -X OPTIONS -H 'Origin: http://127.0.0.1:8730' -H 'Access-Control-Request-Method: POST' "$API/v1/speak"

# speech-dispatcher: the khoj-piper module must be found and speak both languages.
export KHOJ_TTS_SINK XDG_RUNTIME_DIR
XDG_RUNTIME_DIR=$(mktemp -d)
mkdir -p "$OUT/speechd-log"
spd_start() { # start it ourselves (not autospawn) so its log says why, if it will not run
  speech-dispatcher -d -t 120 -l 4 -L "$OUT/speechd-log" >>"$OUT/speechd-log/stdout.txt" 2>&1 || true
  for _ in $(seq 1 50); do [ -S "$XDG_RUNTIME_DIR/speech-dispatcher/speechd.sock" ] && return 0; sleep 0.2; done
  echo "speech-dispatcher did not start"; tail -n 40 "$OUT"/speechd-log/*; return 1
}
spd_start || fail=1
spd-say -O 2>&1 | tee "$OUT/spd-modules.txt"
grep -qx 'khoj-piper' <(sed 's/^[[:space:]]*//' "$OUT/spd-modules.txt") || { echo "FAIL speech-dispatcher: no khoj-piper module"; fail=1; }
spd-say -o khoj-piper -L 2>&1 | tee "$OUT/spd-voices.txt" || true
pkill -f speech-dispatcher || true; sleep 1
for l in hi en mr; do
  KHOJ_TTS_SINK="$PWD/$OUT/speechd-$l.wav"
  case $l in hi) text="नमस्ते, मैं खोज हूँ।" ;; en) text="Hello, I am Khoj." ;; mr) text="नमस्कार, मी खोज आहे." ;; esac
  spd_start || fail=1
  spd-say -w -o khoj-piper -l "$l" "$text" || true
  pkill -f speech-dispatcher || true; sleep 1
  if [ -s "$KHOJ_TTS_SINK" ] && python3 "$HERE/wavcheck.py" "$KHOJ_TTS_SINK" 0.5 15; then echo "PASS speech-dispatcher $l"
  else echo "FAIL speech-dispatcher $l"; fail=1; fi
done

echo "--- speech-dispatcher logs (tail)"; tail -n 30 "$OUT"/speechd-log/* || true
echo "--- khoj-tts log"; cat "$OUT/khoj-tts.log"
if grep -q '^Schema error:' "$OUT/khoj-tts.log"; then echo "FAIL khoj-tts log: onnxruntime start-up noise not filtered"; fail=1; fi
exit "$fail"
