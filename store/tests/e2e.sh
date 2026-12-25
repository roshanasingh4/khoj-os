#!/usr/bin/env bash
# Khoj Apps end to end, with real Flatpak, in a privileged debian:trixie container (store.yml only):
#   docker run --rm --privileged -v "$PWD:/src" debian:trixie bash /src/store/tests/e2e.sh
# The system bus, polkitd and flatpak-system-helper run as on a device (D-Bus activation); khoj-store runs as its
# own user. Fake policyd and requests services (fakes.py) play the guardian. Checks:
#   1. an allowlisted app installs, from Flathub through the filtered remote (org.kde.kbruch)
#   2. an app not on the list is refused: by the API, and by Flatpak itself through the remote's filter
#   3. installs are refused while install_allowed is false, and a student can't go round the store (polkit)
#   4. Ask guardian: the request goes to the requests service; the app installs only once it is approved
#   5. offline: export to a USB stick, then install from it with no network; and from a school hub
#   6. Made by Khoj: a test app built here, signed with a throwaway key, installs from its own remote
set -euo pipefail
SRC=/src/store
T=/tmp/e2e
mkdir -p "$T"
step() { echo; echo "=== $*"; }
fail() { echo "FAIL: $*" >&2; exit 1; }

step "packages"
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends flatpak polkitd dbus python3 python3-gi gir1.2-flatpak-1.0 ostree \
  curl ca-certificates iproute2 gnupg util-linux elfutils >/dev/null
flatpak --version

step "install Khoj Apps into this system (install-into-rootfs.sh, ROOTDIR=/)"
ROOTDIR=/ KHOJ_STRICT=0 sh "$SRC/install-into-rootfs.sh"
getent passwd khoj-store >/dev/null || useradd --system --home-dir /var/lib/khoj-store --shell /usr/sbin/nologin khoj-store
getent passwd student >/dev/null || useradd --create-home student
install -d -o khoj-store -g khoj-store -m 0700 /var/lib/khoj-store
install -d -o khoj-store -g khoj-store -m 0755 /var/cache/khoj-store
install -d -m 0755 /var/lib/flatpak
test -f /usr/share/polkit-1/rules.d/40-khoj-store.rules

step "system bus and polkit"
mkdir -p /run/dbus
dbus-daemon --system --fork
getent passwd polkitd >/dev/null || useradd --system polkitd
(/usr/lib/polkit-1/polkitd --no-debug >"$T/polkitd.log" 2>&1 &)
sleep 2

step "fake policyd and requests"
F=$T/fakes
mkdir -p "$F"
setstate() { # install_allowed exam_mode
  printf '{"onboarded":true,"mode":"family","language":"en","now_allowed":true,"policy":{"version":1,"install_allowed":%s,"allowed_apps":[],"exam_mode":%s}}\n' "$1" "$2" > "$F/state.json"
}
setstate false false
python3 -I "$SRC/tests/fakes.py" "$F" >"$T/fakes.log" 2>&1 &
for _ in $(seq 30); do curl -fs -o /dev/null http://127.0.0.1:8731/v1/state && break; sleep 0.3; done

# A catalog for this test: the real one, plus a Made by Khoj test app.
MBK_ID=io.github.roshanasingh4.KhojOS.StoreTest
CAT=$T/catalog.json
python3 -I - "$SRC/catalog.json" "$CAT" "$MBK_ID" <<'PY'
import json, sys
c = json.load(open(sys.argv[1]))
c["apps"].append({"id": sys.argv[3], "remote": "made-by-khoj", "name": "Store test", "categories": ["khoj"], "ages": 6,
                  "offline": "yes", "licence": "MIT", "summary": {"en": "A test app.", "hi": "एक परीक्षण ऐप।"}})
json.dump(c, open(sys.argv[2], "w"))
PY
/usr/lib/khoj-os/store/khoj-store filter -catalog "$CAT" -out "$T/filters"

step "6a. build and sign the Made by Khoj test app"
export GNUPGHOME=$T/gnupg
mkdir -p "$GNUPGHOME" && chmod 0700 "$GNUPGHOME"
gpg --batch --quiet --passphrase '' --quick-gen-key 'Khoj Apps CI test <ci@invalid>' ed25519 sign never
KEYID=$(gpg --list-keys --with-colons | awk -F: '/^fpr/ {print $10; exit}')
gpg --armor --export "$KEYID" > "$T/mbk.asc"  # armored, like updates/keys/*.asc on a computer

step "remotes (khoj-store setup, as root)"
# Flathub's real key from ci-prebuild.sh; the Made by Khoj test remote is served below.
/usr/lib/khoj-os/store/khoj-store setup -catalog "$CAT" -filters "$T/filters" -strict=false \
  -url made-by-khoj=http://127.0.0.1:8098/repo/ -key made-by-khoj="$T/mbk.asc"
flatpak remotes --system --show-details
grep -q '^khoj-apps' <<<"$(flatpak remotes --system)" || fail "khoj-apps remote missing"
flatpak remote-ls --system khoj-apps --app --columns=application | sort > "$T/visible.txt" || true
echo "visible apps: $(wc -l < "$T/visible.txt")"
grep -qx org.kde.kbruch "$T/visible.txt" || fail "kbruch is not visible through the filter"
grep -qx org.kde.kpat "$T/visible.txt" && fail "kpat (not allowlisted) is visible through the filter"

step "start khoj-store as khoj-store"
setpriv --reuid=khoj-store --regid=khoj-store --init-groups env HOME=/var/lib/khoj-store XDG_CACHE_HOME=/var/cache/khoj-store \
  /usr/lib/khoj-os/store/khoj-store serve -catalog "$CAT" -shared /nonexistent -every 2s \
  -media "$T/media/*" -hub http://127.0.0.1:8099/apps/ >"$T/store.log" 2>&1 &
for _ in $(seq 40); do curl -fs -o /dev/null http://127.0.0.1:8747/v1/apps && break; sleep 0.3; done
J='Content-Type: application/json'
api() { curl -sS -H "$J" "$@"; }
code() { curl -s -o "$T/body" -w '%{http_code}' -H "$J" "$@"; }
installed() { grep -qx "$1" <<<"$(flatpak list --system --app --columns=application)"; }
wait_job() { # app -> waits until no job for it runs; prints the last state
  local st=""
  for _ in $(seq 900); do
    st=$(api http://127.0.0.1:8747/v1/jobs | python3 -c "import json,sys; js=[j for j in json.load(sys.stdin)['jobs'] if j['app']=='$1']; print(js[-1]['state']+' '+js[-1].get('error','') if js else 'none')")
    case $st in queued*|running*) sleep 1 ;; *) echo "$st"; return ;; esac
  done
  echo timeout
}
api http://127.0.0.1:8747/v1/apps | python3 -c "import json,sys; d=json.load(sys.stdin); print('install:', d['install'], d['reason'])"

step "2. not allowlisted: refused by the API and by Flatpak's filter"
test "$(code -X POST -d '{"app":"org.kde.kpat"}' http://127.0.0.1:8747/v1/install)" = 403 || fail "kpat via API"
grep -q not_allowlisted "$T/body"
if setpriv --reuid=khoj-store --regid=khoj-store --init-groups env HOME=/var/lib/khoj-store \
   flatpak install --system -y --noninteractive khoj-apps org.kde.kpat >"$T/kpat.log" 2>&1; then
  fail "Flatpak installed kpat through the filtered remote"
fi
tail -n 3 "$T/kpat.log"

step "3. install_allowed false: refused; a student can't install directly"
test "$(code -X POST -d '{"app":"org.kde.kbruch"}' http://127.0.0.1:8747/v1/install)" = 403 || fail "locked install accepted"
grep -q install_locked "$T/body"
test "$(code -X POST -d '{"app":"org.kde.kbruch","guardian_pin":"1111"}' http://127.0.0.1:8747/v1/install)" = 403
grep -q pin_wrong "$T/body"
if setpriv --reuid=student --regid=student --init-groups env HOME=/home/student \
   flatpak install --system -y --noninteractive khoj-apps org.kde.kbruch >"$T/student.log" 2>&1; then
  fail "a student installed a system app without the store"
fi
tail -n 3 "$T/student.log"
installed org.kde.kbruch && fail "kbruch installed while locked"

step "1. install_allowed true: kbruch installs from Flathub"
setstate true false
test "$(code -X POST -d '{"app":"org.kde.kbruch"}' http://127.0.0.1:8747/v1/install)" = 202 || { cat "$T/body"; fail "install refused"; }
r=$(wait_job org.kde.kbruch); echo "job: $r"
[ "${r%% *}" = "done" ] || { tail -n 40 "$T/store.log"; fail "kbruch install: $r"; }
installed org.kde.kbruch || fail "kbruch not in flatpak list"
flatpak list --system --columns=application,origin,installation

step "4. Ask guardian: installs only after approval"
setstate false false
test "$(code -X POST -d '{"app":"org.kde.kturtle"}' http://127.0.0.1:8747/v1/requests)" = 201 || { cat "$T/body"; fail "request"; }
grep -q '"app_install"' "$F/requests.json" || fail "the requests service did not get the request"
sleep 5
installed org.kde.kturtle && fail "kturtle installed before approval"
curl -fsS -H "$J" -d '{"app":"org.kde.kturtle","state":"approved"}' http://127.0.0.1:8748/test/answer >/dev/null
for _ in $(seq 20); do [ "$(wait_job org.kde.kturtle)" = none ] || break; sleep 1; done
r=$(wait_job org.kde.kturtle); echo "job: $r"
[ "${r%% *}" = "done" ] || { tail -n 40 "$T/store.log"; fail "approved kturtle: $r"; }
installed org.kde.kturtle || fail "kturtle not installed after approval"
grep -q '"installed"' <<<"$(api http://127.0.0.1:8747/v1/requests)" || fail "request not marked installed"
# A denied request installs nothing.
api -X POST -d '{"app":"org.kde.kig"}' http://127.0.0.1:8747/v1/requests >/dev/null
curl -fsS -H "$J" -d '{"app":"org.kde.kig","state":"denied"}' http://127.0.0.1:8748/test/answer >/dev/null
sleep 6
installed org.kde.kig && fail "kig installed after a denial"
grep -q '"denied"' <<<"$(api http://127.0.0.1:8747/v1/requests)" || fail "denial not seen"

step "6b. Made by Khoj: export the test app into a signed repository and install it"
B=$T/mbk-build
RT=$(flatpak list --system --runtime --columns=application,branch | awk '$1=="org.kde.Platform" {print $2; exit}')
[ -n "$RT" ] || fail "no org.kde.Platform runtime to build against"
flatpak build-init "$B" "$MBK_ID" org.kde.Platform org.kde.Platform "$RT"
mkdir -p "$B/files/bin"
printf '#!/bin/sh\necho "Khoj Apps test"\n' > "$B/files/bin/store-test"
chmod +x "$B/files/bin/store-test"
flatpak build-finish "$B" --command=store-test
mkdir -p "$T/mbk-www"
flatpak build-export --gpg-sign="$KEYID" --gpg-homedir="$GNUPGHOME" --collection-id=io.github.roshanasingh4.KhojOS.Apps \
  "$T/mbk-www/repo" "$B" stable
flatpak build-update-repo --gpg-sign="$KEYID" --gpg-homedir="$GNUPGHOME" --generate-static-deltas "$T/mbk-www/repo"
(cd "$T/mbk-www" && python3 -m http.server 8098 --bind 127.0.0.1 >"$T/mbk-http.log" 2>&1 &)
sleep 1
flatpak update --system --appstream made-by-khoj >/dev/null 2>&1 || true
setstate true false
test "$(code -X POST -d "{\"app\":\"$MBK_ID\"}" http://127.0.0.1:8747/v1/install)" = 202 || { cat "$T/body"; fail "MBK install refused"; }
r=$(wait_job "$MBK_ID"); echo "job: $r"
[ "${r%% *}" = "done" ] || { tail -n 40 "$T/store.log"; fail "Made by Khoj install: $r"; }
grep -q "$MBK_ID.*made-by-khoj" <<<"$(flatpak list --system --app --columns=application,origin)" || fail "test app not from made-by-khoj"
grep -q 'Khoj Apps test' <<<"$(flatpak run --system "$MBK_ID" 2>/dev/null)" || echo "(flatpak run needs bubblewrap namespaces; skipped)"

step "5a. USB stick: export, remove, install offline"
mkdir -p "$T/media/KHOJ-USB"
/usr/lib/khoj-os/store/khoj-store export-usb -catalog "$CAT" "$T/media/KHOJ-USB" org.kde.kbruch
ls -la "$T/media/KHOJ-USB" "$T/media/KHOJ-USB/.ostree/repo"
cat "$T/media/KHOJ-USB/khoj-apps.txt"
test "$(code -X POST -d '{"app":"org.kde.kbruch"}' http://127.0.0.1:8747/v1/remove)" = 202
[ "$(wait_job org.kde.kbruch | cut -d' ' -f1)" = "done" ] || fail "remove kbruch"
installed org.kde.kbruch && fail "kbruch still installed"
api http://127.0.0.1:8747/v1/sources | tee "$T/sources.json"; echo
grep -q org.kde.kbruch "$T/sources.json" || fail "the stick's apps are not listed"
GW=$(ip route show default | awk '{print $3; exit}')
DEV=$(ip route show default | awk '{print $5; exit}')
ip route del default
curl -s -m 5 -o /dev/null https://dl.flathub.org/ && fail "still online"
test "$(code -X POST -d "{\"app\":\"org.kde.kbruch\",\"source\":{\"kind\":\"usb\",\"path\":\"$T/media/KHOJ-USB\"}}" http://127.0.0.1:8747/v1/install)" = 202 ||
  { cat "$T/body"; fail "USB install refused"; }
r=$(wait_job org.kde.kbruch); echo "job: $r"
[ "${r%% *}" = "done" ] || { tail -n 40 "$T/store.log"; fail "USB install: $r"; }
installed org.kde.kbruch || fail "kbruch not installed from the stick"

step "5b. school hub: the same folder over HTTP, still offline"
test "$(code -X POST -d '{"app":"org.kde.kbruch"}' http://127.0.0.1:8747/v1/remove)" = 202
[ "$(wait_job org.kde.kbruch | cut -d' ' -f1)" = "done" ] || fail "remove kbruch (2)"
mkdir -p "$T/hub"
cp -a "$T/media/KHOJ-USB" "$T/hub/apps"
rm -rf "$T/media/KHOJ-USB"
ostree --repo="$T/hub/apps/.ostree/repo" refs --collections || true
(cd "$T/hub" && python3 -m http.server 8099 --bind 127.0.0.1 >"$T/hub-http.log" 2>&1 &)
sleep 1
api "http://127.0.0.1:8747/v1/sources/hub?url=http://127.0.0.1:8099/apps/" | tee "$T/hub.json"; echo
grep -q org.kde.kbruch "$T/hub.json" || fail "the hub's apps are not listed"
test "$(code -X POST -d '{"app":"org.kde.kbruch","source":{"kind":"hub","url":"http://127.0.0.1:8099/apps/"}}' http://127.0.0.1:8747/v1/install)" = 202 ||
  { cat "$T/body"; fail "hub install refused"; }
r=$(wait_job org.kde.kbruch); echo "job: $r"
[ "${r%% *}" = "done" ] || { tail -n 40 "$T/store.log"; fail "hub install: $r"; }
installed org.kde.kbruch || fail "kbruch not installed from the hub"
ip route add default via "$GW" dev "$DEV" || true

step "exam mode refuses"
setstate true true
test "$(code -X POST -d '{"app":"org.kde.kig"}' http://127.0.0.1:8747/v1/install)" = 403
grep -q exam_mode "$T/body"

step "the image's setup: Made by Khoj is on with the OS key from updates/keys/"
install -d /usr/share/khoj-os/updates/keys
install -m 0644 /src/updates/keys/*.asc /usr/share/khoj-os/updates/keys/
/usr/lib/khoj-os/store/khoj-store setup -strict
flatpak remotes --system --show-details
grep -q '^made-by-khoj.*roshanasingh4.github.io/khoj-os/apps/repo/' <<<"$(flatpak remotes --system --show-details)" ||
  fail "the made-by-khoj remote is not set up for the Pages site"

echo
echo "E2E=ok"
tail -n 30 "$T/store.log"
