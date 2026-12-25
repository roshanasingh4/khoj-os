#!/usr/bin/env bash
# End to end, on the built binaries (GitHub Actions only): the demo school on khoj-school, three simulated computers
# joining Computer lab 2 with the demo enrolment code, a lock and a message sent from the dashboard, and screenshots.
# Writes school/out/: demo.json, sim.json, server.log, summary.md, shots/*.png.
set -euo pipefail
cd "$(dirname "$0")/.."
out=$PWD/out
rm -rf "$out" && mkdir -p "$out/shots"
work=$(mktemp -d)
port=8753
base=http://127.0.0.1:$port
export KHOJ_DEMO_EMAIL=admin@school.example.org
KHOJ_DEMO_PASSWORD=$(head -c 18 /dev/urandom | base64 | tr -d '/+=')
export KHOJ_DEMO_PASSWORD

./bin/khoj-school -hub -no-mdns -fast-hash -listen 127.0.0.1:$port -base-url "$base" -db "$work/school.db" \
  -mail-dir "$work/mail" -impact-config "$work/impact.json" -demo "$out/demo.json" > "$out/server.log" 2>&1 &
server=$!
trap 'kill $server 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do curl -fsS -o /dev/null "$base/login" && break; sleep 0.2; done
curl -fsS -o /dev/null "$base/login"

code=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["enrol_code"])' "$out/demo.json")
./bin/khoj-school-simdevice -url "$base" -code "$code" -n 3 -for 60s -out "$out/sim.json" > "$out/sim.log" 2>&1 &
sim=$!
sleep 3

(cd ci/e2e && node shots.mjs "$out/demo.json" "$out/shots")
wait $sim

python3 - "$out/sim.json" "$out/summary.md" <<'PY'
import json, sys
devs = json.load(open(sys.argv[1]))
rows, bad = [], []
for d in devs:
    rows.append(f"| {d['name']} | {d['school']} | {'yes' if d['locked'] else 'no'} | {len(d['messages'] or [])} | {', '.join(d['handled'] or [])} | {d['rejected']} |")
    if not d['locked'] or len(d['messages'] or []) != 1 or d['rejected'] or not d['school']:
        bad.append(d['name'])
if len(devs) != 3:
    bad.append(f"{len(devs)} computers")
with open(sys.argv[2], 'w') as f:
    f.write("### School dashboard: three simulated computers\n\n| Computer | School | Locked | Messages | Commands | Rejected |\n|---|---|---|---|---|---|\n")
    f.write("\n".join(rows) + "\n")
print(open(sys.argv[2]).read())
if bad:
    sys.exit("not as expected: " + ", ".join(bad))
PY
python3 - "$work/impact.json" <<'PY'
import json, sys
f = json.load(open(sys.argv[1]))
assert f["opt_in"]["by"] == "Head teacher" and f["opt_in"]["notice"] == "impact-2026-12-v1" and f["k"] == 10, f
assert f["school"]["code"] == "08120300101", f
print("ok: impact.json written by the opt-in:", f["opt_in"])
PY
grep -qi "panic" "$out/server.log" && { echo "server panicked"; cat "$out/server.log"; exit 1; }
echo "ok: $(find "$out/shots" -name "*.png" | wc -l) screenshots"
