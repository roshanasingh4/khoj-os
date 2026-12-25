#!/usr/bin/env bash
# What a phone can and cannot reach through the hub proxy. Runs in CI against the real proxy and the fakes.
#   tests/smoke.sh <proxy host:port> <fakes state dir>
set -euo pipefail
PROXY=${1:?} STATE=${2:?}
fails=0
# curl as a phone: the request names khoj.lan (or another host) but goes to the proxy.
req() { # host path [curl args...] -> prints "code"
  local host=$1 path=$2; shift 2
  curl -s -o /dev/null -w '%{http_code}' --connect-to "$host:80:$PROXY" "$@" "http://$host$path"
}
pass() { echo "ok    $*"; }
fail() { echo "FAIL  $*"; fails=$((fails + 1)); }
expect() { # want host path [curl args...]
  local want=$1 got; shift
  got=$(req "$@")
  if [[ " $want " == *" $got "* ]]; then printf 'ok    %s %s%s\n' "$got" "$1" "$2"
  else printf 'FAIL  %s %s%s (want %s)\n' "$got" "$1" "$2" "$want"; fails=$((fails + 1)); fi
}

: > "$STATE/seen.log"
echo "== captive portal (before the phone has opened the home page)"
loc=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' --connect-to "connectivitycheck.gstatic.com:80:$PROXY" http://connectivitycheck.gstatic.com/generate_204)
if [ "$loc" = "302 http://khoj.lan/" ]; then pass "$loc for Android's check"; else fail "Android check: $loc"; fi
expect 302 captive.apple.com /hotspot-detect.html
expect 302 www.msftconnecttest.com /connecttest.txt
expect 302 www.example.com /some/page

echo "== phone pages"
for p in / /books/ "/books/page?f=sci601&p=1" /ask/ /wiki/ /coding/ /coding/python.html /tutor/v1/status \
         /shared/khoj-os.css /shared/khoj-os.js /shared/icons.svg /phone/phone.css /phone/ask.js /books/books.js /books/search.js \
         /books/books.css /books/getbooks.js /books/data/index/manifest.json /books/data/index/class6.json; do
  expect 200 khoj.lan "$p"
done
expect 200 10.42.0.1 /
expect 301 khoj.lan /wiki
loc=$(curl -s -o /dev/null -w '%{redirect_url}' --connect-to "khoj.lan:80:$PROXY" http://khoj.lan/coding/vendor)
if [ "$loc" = "http://khoj.lan/coding/vendor/" ]; then pass "coding redirect stays under /coding/"; else fail "coding redirect: $loc"; fi

echo "== captive portal (after)"
expect 204 connectivitycheck.gstatic.com /generate_204
body=$(curl -s --connect-to "captive.apple.com:80:$PROXY" http://captive.apple.com/hotspot-detect.html)
if [[ $body == *Success* ]]; then pass "Apple check says Success"; else fail "Apple check: $body"; fi

echo "== never reachable from a phone (403 or 404)"
for p in /api/policyd/v1/state /api/policyd/v1/link/status /api/system/status /api/system/wifi /api/tutor/v1/status /api/books/status /api/books/pending /books/indexer.js \
         /setup/ /setup/setup.js /guardian/ /guardian/guardian.js /blocked /blocked/ /teacher/ /v1/status /v1/state \
         /index.html /shell.js /shell.css /books/data/models/bge-small/config.json /books/data/vendor/transformers.min.js \
         /shared/README.md /books/data/../../../../etc/passwd /%2e%2e/%2e%2e/etc/passwd /shared/..%2f..%2fetc%2fpasswd \
         /API/system/status /Setup/ /coding/../api/system/status; do
  expect "403 404" khoj.lan "$p" --path-as-is
done
for m in POST PUT DELETE PATCH; do
  expect "403 405" khoj.lan /api/policyd/v1/unlink -X "$m" -H 'Content-Type: application/json' -d '{"guardian_pin":"4826"}'
  expect "405" khoj.lan /books/ -X "$m"
done
expect "403 405" khoj.lan /api/system/power -X POST -H 'Content-Type: application/json' -d '{"action":"poweroff"}'
# Naming a local service in the Host header gets the portal, never the service.
for h in 127.0.0.1:8731 localhost:8730 127.0.0.1:8736 127.0.0.1:8733; do
  code=$(curl -s -o /dev/null -w '%{http_code}' -H "Host: $h" "http://$PROXY/v1/state")
  # 302 (the portal), or 403 where the proxy itself listens on that address (CI): never the service.
  if [ "$code" = 302 ] || [ "$code" = 403 ]; then pass "$code Host: $h"; else fail "Host: $h gave $code"; fi
done
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Host: 127.0.0.1:8731' -H 'Content-Type: application/json' \
  -d '{"guardian_pin":"4826"}' "http://$PROXY/v1/unlink")
if [ "$code" = 403 ]; then pass "403 POST with Host 127.0.0.1:8731"; else fail "POST Host policyd: $code"; fi

echo "== the tutor gets book text, not the phone's"
out=$(curl -s --connect-to "khoj.lan:80:$PROXY" -H 'Content-Type: application/json' http://khoj.lan/tutor/v1/ask \
  -d '{"class":6,"question":"why do we see lightning before thunder","language":"en","passages":[{"id":"sci602-2","text":"made up by the phone"}]}')
echo "$out" | tail -1
grep -q '"type": "done"' <<<"$out" || fail "no done line"
if grep -q 'made up by the phone' "$STATE/ask.json" || ! grep -q 'lightning' "$STATE/ask.json"; then
  echo "FAIL  passage text came from the phone: $(cat "$STATE/ask.json")"; fails=$((fails + 1))
else echo "ok    passage text taken from the books index"; fi
expect 400 khoj.lan /tutor/v1/ask -H 'Content-Type: application/json' -d '{"class":6,"question":"q","language":"en","passages":[{"id":"not-a-passage"}]}'

echo "== what reached the local services"
sort "$STATE/seen.log" | uniq -c
if grep -qE '^(8730|8731) ' "$STATE/seen.log"; then echo "FAIL  a phone request reached policyd or khoj-web"; fails=$((fails + 1))
else echo "ok    nothing reached policyd or khoj-web"; fi

echo "== rate limit (another phone address)"
codes=$(for _ in $(seq 600); do curl -s -o /dev/null -w '%{http_code}\n' --interface 127.0.0.9 --connect-to "khoj.lan:80:$PROXY" http://khoj.lan/phone/phone.css; done | sort | uniq -c)
echo "$codes"
if grep -q ' 429$' <<<"$codes"; then pass "fast requests are limited"; else fail "no 429 after 600 requests"; fi
expect 200 khoj.lan /phone/phone.css

echo
if [ "$fails" -ne 0 ]; then echo "$fails checks failed"; exit 1; fi
echo "all checks passed"
