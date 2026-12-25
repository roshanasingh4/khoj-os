#!/usr/bin/env bash
# End-to-end run of Khoj lab reports, in CI only: three lab computers (the real agent, with simulated history and a
# stand-in for the hardware), the school's hub (the real collector) and the district server. It checks every way a
# report leaves a school (upload, USB stick, PDF, QR codes) and that edits, deletions and replays are caught.
# Then it adds demo schools for the screenshots and leaves the server and the hub page running.
#
#   fleet/tests/e2e.sh BIN_DIR WORK_DIR
#
# Needs: curl, python3, zbarimg (zbar-tools), pdfinfo and pdfdetach (poppler-utils), sudo for /media.
set -euo pipefail
BIN=$(cd "$1" && pwd)
WORK=$2
mkdir -p "$WORK"
WORK=$(cd "$WORK" && pwd)
export PATH="$BIN:$PATH"
SERVER=http://127.0.0.1:8790
HUBPAGE=http://127.0.0.1:8763
CODE=09120100101
PASSWORD=demo-password-for-ci
pass=0
step() { printf '\n== %s\n' "$*"; }
ok() { pass=$((pass + 1)); printf '  ok: %s\n' "$*"; }
fail() { printf '::error::%s\n' "$*"; exit 1; }
waitfor() { # url
  for _ in $(seq 1 100); do curl -fsS -o /dev/null "$1" 2>/dev/null && return 0; sleep 0.1; done
  fail "$1 did not come up"
}
expect_exit() { # code command...
  local want=$1; shift
  set +e; "$@" > "$WORK/last.out" 2>&1; local got=$?; set -e
  [ "$got" = "$want" ] || { cat "$WORK/last.out"; fail "$* exited $got, want $want"; }
}

step "district server"
printf '%s\n' "$PASSWORD" | khoj-fleet-server user -db "$WORK/server.db" officer
khoj-fleet-server school add -db "$WORK/server.db" -code "$CODE" -name "Government Senior Secondary School, Rampur" \
  -district "Sitapur" -block "Mahmudabad" > "$WORK/token"
grep -q '^kft_' "$WORK/token" || fail "no token printed"
khoj-fleet-server serve -db "$WORK/server.db" -listen 127.0.0.1:8790 -name "Demo district" > "$WORK/server.log" 2>&1 &
echo $! > "$WORK/server.pid"
waitfor "$SERVER/healthz"
ok "server up, school registered with an upload token"

step "the school's hub"
sudo mkdir -p /media/khoj-e2e && sudo chmod 0777 /media/khoj-e2e
echo "/dev/sdz1 /media/khoj-e2e vfat rw,nosuid,nodev 0 0" > "$WORK/mounts"
cat > "$WORK/hub.conf" <<EOF
SCHOOL=$CODE
SCHOOL_NAME=Government Senior Secondary School, Rampur
DISTRICT=Sitapur
BLOCK=Mahmudabad
SEAT=Teacher PC
SERVER=$SERVER
TOKEN_FILE=$WORK/token
EOF
khoj-fleet-collect run -dir "$WORK/hub" -config "$WORK/hub.conf" -lan 127.0.0.1:8762 -page 127.0.0.1:8763 \
  -announce=false -mounts "$WORK/mounts" -upload-every 100h > "$WORK/hub.log" 2>&1 &
echo $! > "$WORK/hub.pid"
waitfor "$HUBPAGE/"
ok "collector up"

step "three lab computers"
END=$(TZ=Asia/Kolkata date -d yesterday +%F)
profiles=(healthy power-cuts disk-failing)
for i in 1 2 3; do
  p=${profiles[$((i - 1))]}
  khoj-fleet-agent simulate -dir "$WORK/pc$i" -seat "Lab PC $i" -profile "$p" -days 60 -end "$END" -seed "$i" -school "$CODE"
  cat > "$WORK/pc$i.conf" <<EOF
SCHOOL=$CODE
SEAT=Lab PC $i
COLLECTOR=http://127.0.0.1:8762
DISCOVER=no
EOF
  smart=passed; realloc=0
  [ "$p" = disk-failing ] && { smart=failed; realloc=412; }
  cat > "$WORK/pc$i.probe.json" <<EOF
{"boot_id":"e2e-boot-$i","on_battery":false,"active":true,
 "health":{"uptime_s":5400,"os":{"name":"Khoj OS","version":"1.0","deployment":"3f9a21c0d4e5"},
  "disks":[{"name":"sda","model":"WDC WD5000AAKX","size_gb":500,"smart":"$smart","reallocated":$realloc,"pending":0,"power_on_hours":21000}],
  "fs":[{"mount":"/","total_mb":480000,"free_mb":310000}],"failed_units":[],
  "power":{"on_battery_minutes":0},"hw":{"vendor":"Acer","model":"Veriton M200","serial":"DTVQ0SI00$i","cpu":"Intel Core i3-10100","ram_mb":8192}}}
EOF
  khoj-fleet-agent run -dir "$WORK/pc$i" -config "$WORK/pc$i.conf" -listen "127.0.0.1:1873$i" -probe-file "$WORK/pc$i.probe.json" \
    -tick 1s -push-every 3s > "$WORK/pc$i.log" 2>&1 &
  echo $! > "$WORK/pc$i.pid"
done
for i in 1 2 3; do waitfor "http://127.0.0.1:1873$i/v1/id"; done
for i in 1 2 3; do
  id=$(curl -fsS "http://127.0.0.1:1873$i/v1/id" | python3 -c 'import json,sys; print(json.load(sys.stdin)["device_id"])')
  want=$(curl -fsS "http://127.0.0.1:1873$i/v1/id" | python3 -c 'import json,sys; print(json.load(sys.stdin)["records"])')
  [ "$want" -ge 40 ] || fail "pc$i has only $want records"
  for _ in $(seq 1 100); do
    got=$(curl -fsS "http://127.0.0.1:8762/v1/head?device=$id" | python3 -c 'import json,sys; print(json.load(sys.stdin)["seq"])')
    [ "$got" = "$want" ] && break; sleep 0.2
  done
  [ "$got" = "$want" ] || fail "the hub holds $got of pc$i's $want records"
  ok "pc$i ($id): all $want signed records reached the hub"
done

step "the agent's local API"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Content-Type: application/json' -H 'Origin: http://evil.example' \
  -d '{"days":[]}' http://127.0.0.1:18731/v1/impact/practice)
[ "$code" = 403 ] || fail "a post from another origin: $code"
code=$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: evil.example' http://127.0.0.1:18731/v1/today)
[ "$code" = 421 ] || fail "a foreign Host name: $code"
sleep 4
active=$(curl -fsS http://127.0.0.1:18731/v1/today | python3 -c 'import json,sys; print(json.load(sys.stdin)["active_minutes"])')
[ "$active" -ge 1 ] || fail "today's active minutes are not counted"
ok "posts accepted only from khoj-web's origin; today counts $active active minutes"
grep -Eq '^[0-9a-f]{4}(-[0-9a-f]{4}){3}$' <<<"$(khoj-fleet-agent id -dir "$WORK/pc1")" || fail "id"
ok "fingerprint printed"

step "a hub that refuses edits and rewrites"
recs="$WORK/pc1/records.jsonl"
python3 - "$recs" "$WORK/edited.jsonl" <<'PY'
import re, sys
lines = open(sys.argv[1]).read().splitlines()
line = lines[9]
line = re.sub(r'"active_minutes":(\d+)', lambda m: '"active_minutes":%d' % (int(m.group(1)) + 1), line, count=1)
open(sys.argv[2], 'w').write(line + "\n")
PY
out=$(curl -fsS -X POST --data-binary @"$WORK/edited.jsonl" http://127.0.0.1:8762/v1/records)
grep -q '"accepted":0' <<<"$out" || fail "edited record accepted: $out"
grep -qi 'signature' <<<"$out" || fail "no reason: $out"
ok "an edited record is refused: $out"

step "status, then the ways a report leaves the school"
sleep 4
curl -fsS "$HUBPAGE/" > "$WORK/hub.html"
for i in 1 2 3; do grep -q "Lab PC $i" "$WORK/hub.html" || fail "hub page lacks Lab PC $i"; done
ok "hub page lists the three computers"

out=$(curl -fsS -X POST -H "Origin: $HUBPAGE" "$HUBPAGE/upload")
grep -q 'Uploaded to the district server' <<<"$out" || { tail -40 <<<"$out"; fail "upload from the hub page"; }
ok "uploaded from the hub page"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://evil.example" "$HUBPAGE/upload")
[ "$code" = 403 ] || fail "cross-origin upload: $code"
ok "the hub page refuses another origin"

out=$(curl -fsS -X POST -H "Origin: $HUBPAGE" --data-urlencode "stick=/media/khoj-e2e" "$HUBPAGE/usb")
grep -q 'Saved the report' <<<"$out" || fail "save to USB"
ls /media/khoj-e2e/lab-report-"$CODE"-*.khojfleet /media/khoj-e2e/lab-report-"$CODE"-*.pdf > /dev/null
ok "saved to the USB stick: $(find /media/khoj-e2e -mindepth 1 -maxdepth 1 -printf '%f ')"

khoj-fleet-collect export -dir "$WORK/hub" -config "$WORK/hub.conf" -o "$WORK/school.khojfleet"
khoj-fleet-collect pdf -dir "$WORK/hub" -config "$WORK/hub.conf" -o "$WORK/school.pdf"
khoj-fleet-collect qr -dir "$WORK/hub" -config "$WORK/hub.conf" -o "$WORK/qr" -days 7 -sheet "$WORK/qr-sheets.pdf"
pdfinfo "$WORK/school.pdf" | grep -E '^(Title|Pages|Producer):'
pdfdetach -list "$WORK/school.pdf" > "$WORK/attachments.txt"
grep -q '\.khojfleet' "$WORK/attachments.txt" || fail "no attachment in the PDF"
mkdir -p "$WORK/detached" && pdfdetach -save 1 -o "$WORK/detached/attached.khojfleet" "$WORK/school.pdf"
khoj-fleet-verify "$WORK/detached/attached.khojfleet" > /dev/null || fail "the file pdfdetach took out does not verify"
pdftotext "$WORK/school.pdf" "$WORK/school.txt"
grep -q 'SHA-256' "$WORK/school.txt" || fail "the PDF does not print the attachment's hash"
ok "PDF made with the signed records attached ($(pdfinfo "$WORK/school.pdf" | awk '/^Pages/{print $2}') pages)"

khoj-fleet-verify "$WORK/school.khojfleet"
khoj-fleet-verify "$WORK/school.pdf" > "$WORK/verify-pdf.txt"
grep -q 'OK: every record verifies' "$WORK/verify-pdf.txt" || fail "PDF does not verify"
cp "$WORK/school.pdf" "$WORK/screens-report.pdf"
ok "khoj-fleet-verify passes the bundle and the PDF"

n=$(find "$WORK/qr" -maxdepth 1 -name 'qr-*.png' | wc -l)
for f in "$WORK/qr"/qr-*.png; do zbarimg -q --raw "$f"; done > "$WORK/frames.txt"
[ "$(wc -l < "$WORK/frames.txt")" = "$n" ] || fail "zbarimg read $(wc -l < "$WORK/frames.txt") of $n codes"
head -c 60 "$WORK/frames.txt"; echo
ok "$n QR codes made and read back with zbarimg"

step "QR codes and the USB file into the server's import page"
jar="$WORK/cookies"
curl -fsS -c "$jar" -b "$jar" -o /dev/null -d name=officer --data-urlencode "password=$PASSWORD" "$SERVER/login"
page=$(curl -fsS -c "$jar" -b "$jar" "$SERVER/import")
csrf=$(sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' <<<"$page" | sed -n 1p)
[ -n "$csrf" ] || fail "no CSRF token on the import page"
# Shuffled order and a duplicate, as a phone would scan them.
shuf "$WORK/frames.txt" > "$WORK/frames-shuf.txt"; head -1 "$WORK/frames.txt" >> "$WORK/frames-shuf.txt"
out=$(curl -fsS -c "$jar" -b "$jar" -F "csrf=$csrf" -F "frames=<$WORK/frames-shuf.txt" "$SERVER/import")
grep -Eq 'Report checked (and added|: nothing new)' <<<"$out" || { grep -iE -A2 '<title|<h1|notice|lead' <<<"$out" || head -c 600 <<<"$out"; fail "QR import"; }
ok "QR import accepted"
usbpdf=$(find /media/khoj-e2e -maxdepth 1 -name '*.pdf' -print -quit)
out=$(curl -fsS -c "$jar" -b "$jar" -F "csrf=$csrf" -F "file=@$usbpdf" "$SERVER/import")
# The hub uploaded these records already, so the PDF brings nothing new and must say so.
grep -q 'Report checked: nothing new' <<<"$out" || { grep -o '<h1>[^<]*</h1>' <<<"$out" || true; fail "PDF import of records already held"; }
grep -Eq '0 new records, [0-9]+ already held' <<<"$out" || fail "PDF import counts"
ok "PDF import accepted; records already held from the upload are counted as such"
receipts() { curl -fsS -b "$jar" "$SERVER/schools/$CODE" | grep -c 'class="r num"><span class="lbl">New records' || true; }
before=$(receipts)
out=$(curl -fsS -c "$jar" -b "$jar" -F "csrf=$csrf" -F "file=@$usbpdf" "$SERVER/import")
grep -q 'was already added on' <<<"$out" || fail "importing the same PDF again is not reported as a repeat"
[ "$(receipts)" = "$before" ] || fail "importing the same PDF again added a second receipt"
ok "the same PDF again adds nothing and no second receipt"

step "tampering is caught"
curl -fsS -b "$jar" -o "$WORK/export.khojfleet" "$SERVER/schools/$CODE/records.khojfleet"
khoj-fleet-verify "$WORK/export.khojfleet" > /dev/null || fail "the server's export does not verify"
ok "the server's export verifies on its own"
python3 - "$WORK" <<'PY'
import base64, gzip, json, re, sys
w = sys.argv[1]
def load(p):
    return json.loads(gzip.decompress(open(p, 'rb').read()))
def save(p, outer, inner):
    outer['body'] = base64.b64encode(json.dumps(inner, separators=(',', ':'), ensure_ascii=False).encode()).decode()
    open(p, 'wb').write(gzip.compress(json.dumps(outer).encode()))
outer = load(w + '/export.khojfleet')
inner_raw = base64.b64decode(outer['body']).decode()
# 1. More minutes on one day (the text of one record changed).
edited = re.sub(r'"active_minutes":(\d+)', lambda m: '"active_minutes":%d' % (int(m.group(1)) + 90), inner_raw, count=1)
o = dict(outer); o['body'] = base64.b64encode(edited.encode()).decode()
open(w + '/t-edited.khojfleet', 'wb').write(gzip.compress(json.dumps(o).encode()))
# 2. A bad day deleted.
inner = json.loads(inner_raw)
del inner['records'][5]
save(w + '/t-deleted.khojfleet', dict(outer), inner)
# 3. Two days swapped in date order, by renumbering (the chain breaks).
inner = json.loads(inner_raw)
r = inner['records'][7]['r']['body']; r['seq'] += 100
save(w + '/t-renumbered.khojfleet', dict(outer), inner)
# 4. The hub's signed bundle with one byte of a record changed.
hub = load(w + '/school.khojfleet')
body = base64.b64decode(hub['body']).decode()
body = re.sub(r'"sessions":(\d+)', lambda m: '"sessions":%d' % (int(m.group(1)) + 1), body, count=1)
hub['body'] = base64.b64encode(body.encode()).decode()
open(w + '/t-hub-edited.khojfleet', 'wb').write(gzip.compress(json.dumps(hub).encode()))
PY
expect_exit 1 khoj-fleet-verify "$WORK/t-edited.khojfleet"
grep -q 'bad_signature' "$WORK/last.out" || { cat "$WORK/last.out"; fail "edit not reported as a bad signature"; }
ok "an edited day fails its signature"
expect_exit 1 khoj-fleet-verify "$WORK/t-deleted.khojfleet"
grep -q 'gap' "$WORK/last.out" || fail "deletion not reported"
ok "a deleted day shows as a gap: $(grep -m1 gap "$WORK/last.out" | sed 's/^ *//')"
expect_exit 1 khoj-fleet-verify "$WORK/t-renumbered.khojfleet"
ok "a renumbered day is caught"
expect_exit 1 khoj-fleet-verify "$WORK/t-hub-edited.khojfleet"
grep -qi 'signature' "$WORK/last.out" || fail "hub bundle edit not reported"
ok "an edit to the hub's bundle breaks the hub's signature"
expect_exit 1 khoj-fleet-server import -db "$WORK/fresh.db" "$WORK/t-edited.khojfleet"
ok "the server's import refuses the edited day too"
# A replayed fork: the edited day re-signed with the computer's own key cannot replace the one held.
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $(cat "$WORK/token")" \
  --data-binary @"$WORK/t-hub-edited.khojfleet" "$SERVER/api/v1/bundles")
[ "$code" = 400 ] || fail "edited bundle upload: $code"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer kft_wrong" \
  --data-binary @"$WORK/school.khojfleet" "$SERVER/api/v1/bundles")
[ "$code" = 401 ] || fail "wrong token: $code"
ok "the upload API refuses an edited bundle (400) and a wrong token (401)"

step "a clean shutdown and a power cut"
kill -TERM "$(cat "$WORK/pc1.pid")"; sleep 1
grep -q 'stopped cleanly' "$WORK/pc1.log" || fail "pc1 did not stop cleanly"
kill -KILL "$(cat "$WORK/pc2.pid")"; sleep 0.5
python3 - "$WORK/pc2.probe.json" <<'PY'
import json, sys
p = sys.argv[1]; s = json.load(open(p)); s['boot_id'] = 'e2e-boot-2b'; json.dump(s, open(p, 'w'))
PY
khoj-fleet-agent run -dir "$WORK/pc2" -config "$WORK/pc2.conf" -listen 127.0.0.1:18732 -probe-file "$WORK/pc2.probe.json" \
  -tick 1s -push-every 3s >> "$WORK/pc2.log" 2>&1 &
echo $! > "$WORK/pc2.pid"
waitfor http://127.0.0.1:18732/v1/id
python3 - "$WORK/pc2/state.json" <<'PY'
import json, sys
s = json.load(open(sys.argv[1]))
# One from the simulated history's last boot, which was never stopped, and one from the kill.
assert s['unclean_shutdowns'] >= 2, s
print('  unclean shutdowns today:', s['unclean_shutdowns'], 'boots:', s['boots'])
PY
ok "a power cut (no clean stop) is counted"

step "demo schools for the screenshots"
demo_school() { # port code name block profiles...
  local port=$1 code=$2 name=$3 block=$4; shift 4
  local d="$WORK/demo-$code"
  mkdir -p "$d"
  printf 'SCHOOL=%s\nSCHOOL_NAME=%s\nDISTRICT=Sitapur\nBLOCK=%s\nSEAT=Teacher PC\n' "$code" "$name" "$block" > "$d/hub.conf"
  khoj-fleet-collect run -dir "$d/hub" -config "$d/hub.conf" -lan "127.0.0.1:$port" -page "127.0.0.1:$((port + 1000))" \
    -announce=false -mounts /dev/null > "$d/hub.log" 2>&1 &
  local pid=$!
  waitfor "http://127.0.0.1:$((port + 1000))/"
  local i=0
  for p in "$@"; do
    i=$((i + 1))
    khoj-fleet-agent simulate -dir "$d/pc$i" -seat "Lab PC $i" -profile "$p" -days 100 -end "$END" -seed "$((port * 10 + i))" \
      -school "$code" > /dev/null
    printf 'SCHOOL=%s\nSEAT=Lab PC %s\n' "$code" "$i" > "$d/pc$i.conf"
    khoj-fleet-agent push -dir "$d/pc$i" -config "$d/pc$i.conf" "http://127.0.0.1:$port" > /dev/null
  done
  kill "$pid"; wait "$pid" 2>/dev/null || true
  khoj-fleet-collect export -dir "$d/hub" -config "$d/hub.conf" -o "$d/report.khojfleet" > /dev/null
  khoj-fleet-server import -db "$WORK/server.db" "$d/report.khojfleet"
}
demo_school 18801 09120100202 "Government Girls Inter College, Biswan" "Biswan" \
  healthy healthy healthy healthy healthy healthy healthy healthy
demo_school 18802 09120100303 "Composite School, Laharpur" "Laharpur" healthy healthy offline low-disk healthy
demo_school 18803 09120100404 "Upper Primary School, Sidhauli" "Sidhauli" unused unused unused unused
demo_school 18804 09120100505 "PM SHRI School, Khairabad" "Khairabad" healthy healthy worn-battery healthy healthy power-cuts
demo_school 18805 09120100606 "Government High School, Maholi" "Maholi" offline offline offline
ok "demo schools imported"

step "joining a hub from the pages, with no command line"
csrf=$(curl -fsS -b "$jar" "$SERVER/schools/new" | grep -o 'name="csrf" value="[^"]*"' | head -1 | sed 's/.*value="//; s/"$//')
[ -n "$csrf" ] || fail "no csrf token on the add school page"
curl -fsS -b "$jar" -o "$WORK/joincode.html" --data-urlencode "csrf=$csrf" --data-urlencode "code=09120100707" \
  --data-urlencode "name=Primary School, Kheri" --data-urlencode "district=Sitapur" --data-urlencode "block=Mishrikh" \
  --data-urlencode "computers=3" "$SERVER/schools"
joincode=$(grep -o 'kfj1\.[A-Za-z0-9_-]*' "$WORK/joincode.html" | head -1)
[ -n "$joincode" ] || fail "no join code shown"
jd="$WORK/join-hub"
mkdir -p "$jd"
printf 'SEAT=Teacher PC\n' > "$jd/hub.conf"
khoj-fleet-collect run -dir "$jd/hub" -config "$jd/hub.conf" -lan 127.0.0.1:18807 -page 127.0.0.1:19807 \
  -announce=false -mounts /dev/null > "$jd/hub.log" 2>&1 &
jpid=$!
waitfor http://127.0.0.1:19807/
for i in 1 2; do
  khoj-fleet-agent simulate -dir "$jd/pc$i" -seat "Lab PC $i" -profile healthy -days 20 -end "$END" -seed "$((7000 + i))" \
    -school 09120100707 > /dev/null
  printf 'SCHOOL=09120100707\nSEAT=Lab PC %s\n' "$i" > "$jd/pc$i.conf"
  khoj-fleet-agent push -dir "$jd/pc$i" -config "$jd/pc$i.conf" http://127.0.0.1:18807 > /dev/null
done
curl -fsS -H "Origin: http://127.0.0.1:19807" --data-urlencode "code=$joincode" http://127.0.0.1:19807/join > "$jd/joined.html"
grep -q "Connected to the district" "$jd/joined.html" || { sed -n 1,5p "$jd/hub.log"; fail "the hub did not join"; }
[ "$(stat -c %a "$jd/hub/district.json")" = 600 ] || fail "district.json is not private"
curl -fsS -b "$jar" "$SERVER/schools/09120100707" > "$jd/school.html"
grep -q "2 of 3 computers joined" "$jd/school.html" || fail "the joined count is not shown"
kill "$jpid"; wait "$jpid" 2>/dev/null || true
ok "school added, join code pasted on the hub, reports arrived, 2 of 3 computers joined"

curl -fsS -b "$jar" "$SERVER/export/schools.csv" > "$WORK/schools.csv"
head -3 "$WORK/schools.csv"
[ "$(wc -l < "$WORK/schools.csv")" -ge 7 ] || fail "schools CSV"
curl -fsS -b "$jar" "$SERVER/export/days.csv" > "$WORK/days.csv"
head -2 "$WORK/days.csv" | cut -c1-200
curl -fsS -b "$jar" -o "$WORK/district.pdf" "$SERVER/export/report.pdf"
pdfinfo "$WORK/district.pdf" | grep -E '^Pages:'
pdftotext -l 1 "$WORK/district.pdf" "$WORK/district.txt"
sed -n 1,20p "$WORK/district.txt"
ok "CSV and PDF exports for funders"

printf '\n%d checks passed. Server %s, hub page %s, logs in %s\n' "$pass" "$SERVER" "$HUBPAGE" "$WORK"
