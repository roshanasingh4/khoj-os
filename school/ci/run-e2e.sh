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
export KHOJ_DEMO_EMAIL=admin@school.example.org KHOJ_DEMO_LAB_SESSION=1
KHOJ_DEMO_PASSWORD=$(head -c 18 /dev/urandom | base64 | tr -d '/+=')
export KHOJ_DEMO_PASSWORD

./bin/khoj-school -hub -no-mdns -fast-hash -listen 127.0.0.1:$port -base-url "$base" -db "$work/school.db" \
  -mail-dir "$work/mail" -impact-config "$work/impact.json" -demo "$out/demo.json" > "$out/server.log" 2>&1 &
server=$!
trap 'kill $server 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do curl -fsS -o /dev/null "$base/login" && break; sleep 0.2; done
curl -fsS -o /dev/null "$base/login"

code=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["enrol_code"])' "$out/demo.json")
./bin/khoj-school-simdevice -url "$base" -code "$code" -n 3 -factory-reset 3 -for 170s -out "$out/sim.json" > "$out/sim.log" 2>&1 &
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
# K2: during the lab session the lab computers hold 8 A's roster with valid_until at the booking's end; the first
# config after the end comes without it.
python3 - "$out/sim.json" "$out/demo.json" "$out/summary.md" <<'PY'
import json, sys
from datetime import datetime
devs, demo = json.load(open(sys.argv[1])), json.load(open(sys.argv[2]))
end_s, cls = demo.get("session_end"), demo.get("session_class")
if not end_s:
    print("skip: the test lab session would cross midnight")
    sys.exit(0)
end = datetime.fromisoformat(end_s.replace("Z", "+00:00"))
lines = []
for d in devs:
    seen = d.get("configs") or []
    at = lambda c: datetime.fromisoformat(c["at"].replace("Z", "+00:00"))
    with_class = [c for c in seen if cls in (c["classes"] or [])]
    assert with_class and seen[0] in with_class, (d["name"], "no roster at the start of the booking", seen)
    for c in with_class:  # held only during the booking, and told when it ends
        assert c["roster"] > 0 and datetime.fromisoformat(c["valid_until"].replace("Z", "+00:00")) == end, (d["name"], "valid_until is not the booking end", c, end_s)
        assert (at(c) - end).total_seconds() < 3, (d["name"], "roster kept after the booking", c)
    last = seen[-1]  # the first config after the end comes without the class
    assert last not in with_class and last["roster"] == 0 and (at(last) - end).total_seconds() > -3, (d["name"], "roster not dropped at the booking end", seen)
    during, after = with_class, [last]
    lines.append(f"| {d['name']} | {during[-1]['roster']} ({cls}) | {during[-1]['valid_until']} | {after[0]['roster']} |")
with open(sys.argv[3], "a") as f:
    f.write("\n### Lab session roster (K2)\n\n| Computer | Roster during the booking | valid_until | Roster after |\n|---|---|---|---|\n" + "\n".join(lines) + "\n")
print("ok: the roster follows the booking, valid_until", end_s)
PY
# Factory reset: Sim PC 03 sent the notice; the pages are checked in shots.mjs.
python3 - "$out/sim.json" <<'PY'
import json, sys
r = [d["name"] for d in json.load(open(sys.argv[1])) if d.get("factory_reset")]
assert r == ["Sim PC 03"], r
print("ok: factory-reset notice sent by", r[0])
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
