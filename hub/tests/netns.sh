#!/usr/bin/env bash
# The classroom network end to end, as root on a CI runner: a "phone" in its own network namespace is wired to
# the hub over a veth pair (the hub's side stands in for the access point port, KHOJ_HUB_MODE=ethernet).
# It checks DHCP, that every name resolves to the hub, the captive portal, the firewall (only DNS, DHCP and
# port 80), and that the hub gives phones no route to the internet.
#   sudo tests/netns.sh <path to khoj-hub binary> <proxy flags...>
set -euo pipefail
HUBBIN=${1:?}; shift
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/.." && pwd)
WORK=$(mktemp -d)
fails=0
check() { if "$@"; then echo "ok    ${CHECK:-$*}"; else echo "FAIL  ${CHECK:-$*}"; fails=$((fails + 1)); fi; }
cleanup() {
  set +e
  kill "${PIDS[@]}" 2>/dev/null
  KHOJ_HUB_CONF="$WORK/hub.conf" KHOJ_HUB_RUN="$WORK/run" "$ROOT/sbin/khoj-hub-net" down
  ip netns del phone 2>/dev/null
  ip link del khub0 2>/dev/null
  rm -rf "$WORK"
}
PIDS=()
trap cleanup EXIT

ip link add khub0 type veth peer name kphone0
ip netns add phone
ip link set kphone0 netns phone
ip -n phone link set lo up
ip -n phone link set kphone0 up

cat > "$WORK/hub.conf" <<CONF
KHOJ_HUB_MODE=ethernet
KHOJ_HUB_IFACE=khub0
KHOJ_HUB_NM=0
KHOJ_HUB_MAX_CLIENTS=5
CONF
export KHOJ_HUB_CONF="$WORK/hub.conf" KHOJ_HUB_RUN="$WORK/run" KHOJ_HUB_WIFI_ENV=/nonexistent

echo "== no firewall, no hub (security review H1)"
mkdir -p "$WORK/nofw"
printf '#!/bin/sh\necho "nft: (test) cannot load rules" >&2\nexit 1\n' > "$WORK/nofw/nft"
chmod +x "$WORK/nofw/nft"
CHECK="hub network refuses to start when the firewall rules fail to load" \
  check bash -c '! PATH="$1:$PATH" "$2" up' _ "$WORK/nofw" "$ROOT/sbin/khoj-hub-net"
CHECK="it says why (run/error is no_firewall)" check grep -qx no_firewall "$WORK/run/error"
CHECK="and leaves no hub address on the port" check bash -c '! ip -4 addr show dev khub0 | grep -q "inet "'
CHECK="and no hub.env for dnsmasq and the proxy" check test ! -e "$WORK/run/hub.env"
nobin=$(mktemp -d)
for t in bash sed cut tr od awk sha256sum cat mkdir rm mv ip date readlink; do
  p=$(command -v "$t") && ln -s "$p" "$nobin/$t"
done
CHECK="hub network refuses to start when nft is missing" \
  check bash -c '! PATH="$1" "$2" up' _ "$nobin" "$ROOT/sbin/khoj-hub-net"
CHECK="it says why (run/error is no_firewall)" check grep -qx no_firewall "$WORK/run/error"
rm -rf "$nobin"

"$ROOT/sbin/khoj-hub-net" up
cat "$WORK/run/hub.env"
nft list table inet khoj_hub

KHOJ_HUB_DNSMASQ=$(command -v dnsmasq) "$ROOT/sbin/khoj-hub-dns-start" > "$WORK/dnsmasq.log" 2>&1 &
PIDS+=($!)
"$HUBBIN" proxy -env "$WORK/run/hub.env" "$@" > "$WORK/proxy.log" 2>&1 &
PIDS+=($!)
sleep 2

echo "== DHCP"
cat > "$WORK/udhcpc.sh" <<'SH'
#!/bin/sh
case "$1" in bound|renew)
  ip addr flush dev "$interface"; ip addr add "$ip/${mask:-24}" dev "$interface"
  for r in $router; do ip route replace default via "$r" dev "$interface"; done
  : > /etc/netns/phone/resolv.conf; for d in $dns; do echo "nameserver $d" >> /etc/netns/phone/resolv.conf; done
  echo "lease $ip router=$router dns=$dns" ;;
esac
SH
chmod +x "$WORK/udhcpc.sh"
mkdir -p /etc/netns/phone
CHECK="phone got a lease from the hub" check ip netns exec phone busybox udhcpc -i kphone0 -n -q -t 5 -s "$WORK/udhcpc.sh"
ip -n phone addr show kphone0 | grep inet
cat /etc/netns/phone/resolv.conf

echo "== DNS: every name is the hub"
for name in khoj.lan connectivitycheck.gstatic.com www.google.com example.org; do
  got=$(ip netns exec phone dig +short +time=2 +tries=1 "$name" @10.42.0.1 | tail -1)
  CHECK="$name -> $got" check test "$got" = 10.42.0.1
done

echo "== web through the classroom network"
code() { ip netns exec phone curl -s -o /dev/null -m 5 -w '%{http_code}' "$@"; }
CHECK="Android check before the home page is the portal" check test "$(code http://connectivitycheck.gstatic.com/generate_204)" = 302
CHECK="home page by name" check test "$(code http://khoj.lan/)" = 200
CHECK="Android check after is 204" check test "$(code http://connectivitycheck.gstatic.com/generate_204)" = 204
CHECK="books page" check test "$(code http://khoj.lan/books/)" = 200
CHECK="policyd path is 403" check test "$(code http://khoj.lan/api/policyd/v1/state)" = 403

echo "== firewall: only DNS, DHCP and port 80 on the hub"
for port in 8730 8731 8733 8736 22 443; do
  CHECK="port $port closed to phones" check test "$(code "http://10.42.0.1:$port/")" = 000
done
# A local service bound to every address must still be unreachable from the classroom network.
python3 -m http.server 8799 --bind 0.0.0.0 > /dev/null 2>&1 &
PIDS+=($!)
sleep 1
CHECK="a service on 0.0.0.0:8799 is reachable from the hub itself" check test "$(curl -s -o /dev/null -m 3 -w '%{http_code}' http://10.42.0.1:8799/)" = 200
CHECK="but not from a phone" check test "$(code http://10.42.0.1:8799/)" = 000
# The lab report collector's port is open to the school LAN, never to the phone network.
CHECK="the firewall opens 8762 only off the phone network" check bash -c \
  "nft list table inet khoj_hub | grep -E 'iifname != .*khub0.*dport 8762 accept' >/dev/null"
python3 -m http.server 8762 --bind 0.0.0.0 > /dev/null 2>&1 &
PIDS+=($!)
sleep 1
CHECK="the lab report port 8762 is closed to phones" check test "$(code http://10.42.0.1:8762/)" = 000
# The exam server's port 8761 likewise: open to the lab LAN, closed to phones.
CHECK="the firewall opens 8761 only off the phone network" check bash -c \
  "nft list table inet khoj_hub | grep -E 'iifname != .*khub0.*tcp dport 8761 accept' >/dev/null"
python3 -m http.server 8761 --bind 0.0.0.0 > /dev/null 2>&1 &
PIDS+=($!)
sleep 1
CHECK="the exam port 8761 is closed to phones" check test "$(code http://10.42.0.1:8761/)" = 000
# Khoj Apps for the lab computers (8765): the real server, sharing an export-usb folder. Phones can't reach it.
APPS=$WORK/apps
mkdir -p "$APPS/.ostree/repo"
echo org.example.App > "$APPS/khoj-apps.txt"
printf '[core]\nmode=archive-z2\n' > "$APPS/.ostree/repo/config"
"$HUBBIN" apps -listen :8765 -dir "$APPS" -mounts "" -env "$WORK/run/hub.env" > "$WORK/apps.log" 2>&1 &
PIDS+=($!)
sleep 1
CHECK="the firewall opens 8765 only off the phone network" check bash -c \
  "nft list table inet khoj_hub | grep -E 'iifname != .*khub0.*tcp dport 8765 accept' >/dev/null"
CHECK="the apps folder is served to the computer itself" check bash -c \
  "curl -fsS -m 3 http://127.0.0.1:8765/apps/khoj-apps.txt | grep -q org.example.App"
CHECK="the apps port 8765 is closed to phones" check test "$(code http://10.42.0.1:8765/apps/khoj-apps.txt)" = 000
# The OS update mirror (8750, khoj-update-serve): open to the lab LAN, closed to phones.
CHECK="the firewall opens 8750 only off the phone network" check bash -c \
  "nft list table inet khoj_hub | grep -E 'iifname != .*khub0.*tcp dport 8750 accept' >/dev/null"
python3 -m http.server 8750 --bind 0.0.0.0 > /dev/null 2>&1 &
PIDS+=($!)
sleep 1
CHECK="the update mirror is served to the computer itself" check test "$(curl -s -o /dev/null -m 3 -w '%{http_code}' http://127.0.0.1:8750/)" = 200
CHECK="the update mirror port 8750 is closed to phones" check test "$(code http://10.42.0.1:8750/)" = 000

echo "== no internet through the hub"
CHECK="phone can't reach 1.1.1.1" check test "$(code http://1.1.1.1/)" = 000
CHECK="phone can't ping 8.8.8.8" check bash -c '! ip netns exec phone ping -c1 -W2 8.8.8.8 >/dev/null 2>&1'

echo "== logs"
tail -n 5 "$WORK/dnsmasq.log" "$WORK/proxy.log"
echo
if [ "$fails" -ne 0 ]; then echo "$fails network checks failed"; exit 1; fi
echo "network checks passed"
