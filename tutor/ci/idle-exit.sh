#!/usr/bin/env bash
# Checks the idle exit on the CI runner, after run-integration.sh installed the tutor: with
# --idle-exit 20s (and the model kept for an hour), one question loads the model; 20 s after the
# last request the tutor exits with status 0 and takes llama-server with it, and the next request
# to khoj-tutor.socket starts it again.
# usage: idle-exit.sh BUILD MODEL_ID
set -euo pipefail
BUILD=$1 MODEL=$2
OUT=${OUT:-$PWD/tutor-out}
mkdir -p "$OUT"
EXAM=$OUT/exam
echo 0 > "$EXAM"
if ! curl -fs http://127.0.0.1:8731/v1/apps/allowed >/dev/null; then
  nohup python3 tutor/ci/fake_policyd.py "$EXAM" > "$OUT/policyd.log" 2>&1 &
  for _ in $(seq 50); do curl -fs http://127.0.0.1:8731/v1/apps/allowed >/dev/null && break; sleep 0.1; done
fi
sudo mkdir -p /run/systemd/system/khoj-tutor.service.d
sudo tee /run/systemd/system/khoj-tutor.service.d/ci.conf >/dev/null <<CONF
[Service]
CPUAffinity=0 1
ExecStart=
ExecStart=/usr/lib/khoj-tutor/khoj-tutor --bin-dir /usr/lib/khoj-tutor --manifest /usr/share/khoj-tutor/models.json --model-dir /usr/share/khoj-tutor/models --runtime-dir /run/khoj-tutor --threads 2 --build $BUILD --model $MODEL --idle-timeout 1h --idle-exit 20s
CONF
sudo systemctl daemon-reload
sudo systemctl stop khoj-tutor
sudo systemctl restart khoj-tutor.socket
since=$(date '+%Y-%m-%d %H:%M:%S')
llama() { pgrep -f /usr/lib/khoj-tutor/llama-server >/dev/null; }
fail() { echo "idle exit: $*" >&2; sudo journalctl -u khoj-tutor --no-pager -o cat --since "$since" | tail -n 30; exit 1; }

# The passage is a short original sentence written for this test, not book text.
body='{"class":7,"language":"en","question":"What is photosynthesis?","passages":[{"id":"sci7-1-2","book":"Science","chapter":1,"page":2,"text":"Green plants make their own food by a process called photosynthesis, using sunlight, water and carbon dioxide."}]}'
curl -fsS -N --max-time 600 -H 'Content-Type: application/json' -d "$body" http://127.0.0.1:8733/v1/ask > "$OUT/idle-exit-answer.ndjson" ||
  fail "the question failed"
grep -q '"type":"done"' "$OUT/idle-exit-answer.ndjson" || fail "no answer: $(tail -c 300 "$OUT/idle-exit-answer.ndjson")"
llama || fail "llama-server is not running after the answer"
for _ in $(seq 90); do systemctl is-active --quiet khoj-tutor || break; sleep 1; done
systemctl is-active --quiet khoj-tutor && fail "still running 90 s after the last request"
result=$(systemctl show -p Result --value khoj-tutor) status=$(systemctl show -p ExecMainStatus --value khoj-tutor)
[ "$result" = success ] && [ "$status" = 0 ] || fail "exited with result $result, status $status"
sleep 1
llama && fail "llama-server is still running after the tutor exited"
systemctl is-active --quiet khoj-tutor.socket || fail "khoj-tutor.socket is not listening"
curl -fsS --max-time 30 http://127.0.0.1:8733/v1/status >/dev/null || fail "the next request did not start the tutor"
systemctl is-active --quiet khoj-tutor || fail "not running after the next request"
sudo systemctl stop khoj-tutor
echo "idle exit: ok (status 0, no llama-server left, started again by the socket)"
