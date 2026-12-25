#!/usr/bin/env bash
# Read-aloud smoke test: khoj-tts speaks Hindi and English (the image's Piper voices) over its HTTP API, reads the
# other six languages with eSpeak NG until their on-demand Piper voice is fetched (from a USB stick and a LAN mirror,
# checked by sha256; lang.yml prebuilds them with KHOJ_LANG_VOICES=all into lang/out/voices-extra), refuses what it
# must refuse, and speech-dispatcher (what Orca uses) speaks through the khoj-piper module.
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
trap 'kill $server 2>/dev/null || true; pkill -f speech-dispatcher 2>/dev/null || true; pkill -f "http.server 879" || true' EXIT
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
# On-demand voices: the image has only hi and en Piper voices, so the other languages are read with eSpeak NG and the
# answer names the better voice and its state (screens show "a better voice is downloading" while it is queued or
# downloading). Then the voices come from a USB stick and a LAN mirror (lang/out/voices-extra, served here), each file
# checked against the image's pinned sha256; a forged file is refused. Hugging Face is switched off for the test.
better() { grep -i "^x-khoj-better-voice$1:" "$OUT/$2.headers" | tr -d '\r' | cut -d' ' -f2; }
speak marathi-espeak mr "नमस्कार! आज आपण विज्ञानाचा पहिला धडा वाचूया." 1 20 espeak-ng-mr
[ "$(better '' marathi-espeak)" = mr_IN-google-medium ] && [ "$(better -state marathi-espeak)" = not_installed ] ||
  { echo "FAIL better-voice headers: '$(better '' marathi-espeak)' '$(better -state marathi-espeak)'"; fail=1; }
speak tamil-espeak-auto auto "வணக்கம்! இது ஒரு சோதனை." 1 15 espeak-ng-ta

post() { curl -sS -o "$OUT/$1.json" -w '%{http_code}' -H 'Content-Type: application/json' -H 'Origin: http://127.0.0.1:8730' \
  --data "$2" "$API/v1/voices/$3"; }
code=$(post install-mr '{"lang":"mr"}' install)
if [ "$code" = 202 ] && grep -q '"queued"' "$OUT/install-mr.json"; then echo "PASS install mr: queued"
else echo "FAIL install mr: $code $(cat "$OUT/install-mr.json")"; fail=1; fi
code=$(post install-hi '{"lang":"hi"}' install)
grep -q '"installed"' "$OUT/install-hi.json" || { echo "FAIL install hi (in the image): $code $(cat "$OUT/install-hi.json")"; fail=1; }
speak marathi-queued mr "आज आपण विज्ञानाचा पहिला धडा वाचूया." 1 20 espeak-ng-mr
[ "$(better -state marathi-queued)" = queued ] || { echo "FAIL better-voice state: $(better -state marathi-queued)"; fail=1; }
for l in gu bn kn ta te; do post "install-$l" "{\"lang\":\"$l\"}" install >/dev/null; done

EXTRA="$HERE/../out/voices-extra"
stick=$(mktemp -d) good=$(mktemp -d) bad=$(mktemp -d)
mkdir -p "$stick/khoj-voices"
cp "$EXTRA"/gu_IN-google-medium.onnx* "$stick/khoj-voices/"              # gu: from the USB stick
for f in "$EXTRA"/*.onnx*; do case $f in *te_IN*) ;; *) ln -s "$f" "$good/" ;; esac; done   # te: not on the good mirror
cp "$EXTRA"/te_IN-google-medium.onnx.json "$bad/"
head -c 1000000 "$EXTRA/te_IN-google-medium.onnx" > "$bad/te_IN-google-medium.onnx"      # te: forged on the bad one
(cd "$good" && exec python3 -m http.server 8797 --bind 127.0.0.1) > "$OUT/mirror-good.log" 2>&1 &
mirrors="$!"
(cd "$bad" && exec python3 -m http.server 8798 --bind 127.0.0.1) > "$OUT/mirror-bad.log" 2>&1 &
mirrors="$mirrors $!"
printf 'http://127.0.0.1:8798\nhttp://127.0.0.1:8797/\n' > "$OUT/voice-mirrors"
sleep 1
KHOJ_TTS_USB="$stick/khoj-voices" KHOJ_TTS_MIRRORS="$OUT/voice-mirrors" KHOJ_TTS_HF_BASE=http://127.0.0.1:9 \
  python3 -I -B /usr/lib/khoj-os/lang/khoj-tts fetch 2>&1 | tee "$OUT/fetch.log"
# shellcheck disable=SC2086 # two pids
kill $mirrors 2>/dev/null || true
curl -fsS "$API/v1/voices" | tee "$OUT/voices.json"; echo
python3 -I - "$OUT/voices.json" <<'PY' || fail=1
import json, sys
v = {x["id"]: x for x in json.load(open(sys.argv[1]))["voices"]}
want = {"mr_IN-google-medium": ("installed", None), "gu_IN-google-medium": ("installed", "usb"),
        "bn_BD-google-medium": ("installed", None), "kn_IN-google-medium": ("installed", None),
        "ta_IN-google-medium": ("installed", None), "te_IN-google-medium": ("failed", None)}
ok = True
for vid, (state, _source) in want.items():
    if v.get(vid, {}).get("state") != state:
        print(f"FAIL voices: {vid} is {v.get(vid)}, wanted {state}"); ok = False
if "checksum_mismatch" not in v.get("te_IN-google-medium", {}).get("error", ""):
    print("FAIL voices: the forged te voice was not refused for its checksum"); ok = False
print("PASS on-demand voices" if ok else "FAIL on-demand voices")
sys.exit(0 if ok else 1)
PY
grep -q 'gu_IN-google-medium: installed from usb' "$OUT/fetch.log" || { echo "FAIL gu not taken from the USB stick"; fail=1; }
grep -q 'mr_IN-google-medium: installed from lan' "$OUT/fetch.log" || { echo "FAIL mr not taken from the LAN mirror"; fail=1; }
speak marathi mr "नमस्कार! आज आपण विज्ञानाचा पहिला धडा वाचूया." 1 20 mr_IN-google-medium
speak gujarati gu "નમસ્તે! આજે આપણે વિજ્ઞાનનો પહેલો પાઠ વાંચીશું." 1 20 gu_IN-google-medium
speak bangla bn "নমস্কার! আজ আমরা বিজ্ঞান বইয়ের প্রথম অধ্যায় পড়ব।" 1 20 bn_BD-google-medium
speak kannada kn "ನಮಸ್ಕಾರ! ಇಂದು ನಾವು ವಿಜ್ಞಾನದ ಮೊದಲ ಪಾಠವನ್ನು ಓದೋಣ." 1 20 kn_IN-google-medium
speak tamil-auto auto "வணக்கம்! இன்று நாம் அறிவியல் புத்தகத்தின் முதல் பாடத்தைப் படிப்போம்." 1 20 ta_IN-google-medium
speak telugu-espeak te "నమస్కారం! ఈ రోజు మనం సైన్స్ పుస్తకంలో మొదటి పాఠం చదువుదాం." 1 20 espeak-ng-te
[ "$(better -state telugu-espeak)" = failed ] || { echo "FAIL te state: $(better -state telugu-espeak)"; fail=1; }
code=$(post remove-ta '{"id":"ta_IN-google-medium"}' remove)
[ "$code" = 200 ] || { echo "FAIL remove ta: $code"; fail=1; }
speak tamil-removed ta "வணக்கம்! இது ஒரு சோதனை." 1 15 espeak-ng-ta
exp=$(mktemp -d)
python3 -I -B /usr/lib/khoj-os/lang/khoj-tts export-voices "$exp" > "$OUT/export.log"
(cd "$exp/khoj-voices" && sha256sum -c --quiet SHA256SUMS) && [ "$(grep -c '\.onnx$' "$exp/khoj-voices/SHA256SUMS")" = 6 ] ||
  { echo "FAIL export-voices"; cat "$OUT/export.log"; fail=1; }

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
