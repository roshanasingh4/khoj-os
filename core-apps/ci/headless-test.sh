#!/usr/bin/env bash
# The core apps and Khoj Settings on the desktop session, in a debian:trixie container on labwc's headless backend,
# for screenshots (core-apps.yml). Run as root from the repo root, after desktop/ci-prebuild.sh and
# core-apps/ci-prebuild.sh:
#   docker run --rm --privileged --shm-size=1g -v "$PWD:/src" -w /src debian:trixie bash core-apps/ci/headless-test.sh
# (--privileged: Photos decodes images in a bubblewrap sandbox, which needs user namespaces.)
# 1. installs the desktop and then the core apps with their install-into-rootfs.sh (ROOTDIR=/), as the image does
# 2. starts stand-ins on a private system bus (NetworkManager, UPower, logind from desktop/ci, BlueZ from here) and
#    for the local services (policyd, khoj-web's /api/system, khoj-profiles: mock-services.py)
# 3. makes sample files (a PDF, a photo, a video, a song) and runs ci/screens.sh as the user "student", which writes
#    core-apps/.work/shots/*.png, sizes and logs
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
SRC=$PWD
OUT=$SRC/core-apps/.work/shots
rm -rf "$OUT" && mkdir -p "$OUT"
apt-get update -qq
apt-get install -y -qq --no-install-recommends ca-certificates curl dbus dbus-daemon python3 python3-dbus python3-gi \
  gir1.2-glib-2.0 grim wlr-randr alsa-utils locales procps psmisc librsvg2-bin gstreamer1.0-tools \
  gstreamer1.0-plugins-base gstreamer1.0-plugins-good vorbis-tools gir1.2-gtk-4.0 gir1.2-adw-1 libglib2.0-bin >/dev/null
sed -i -e 's/^# *\(en_IN UTF-8\)/\1/' -e 's/^# *\(hi_IN UTF-8\)/\1/' -e 's/^# *\(en_US.UTF-8 UTF-8\)/\1/' /etc/locale.gen
locale-gen >/dev/null
locale -a

KHOJ_STRICT=1 ROOTDIR=/ sh -eu desktop/install-into-rootfs.sh
KHOJ_STRICT=1 ROOTDIR=/ sh -eu core-apps/install-into-rootfs.sh
khoj-shell --version
khoj-settings --version
# Photos' HEIF/AVIF decoding: libheif1 Depends on its decoder plugins, so they must come from the local repository.
dpkg-query -W -f='${Package} ${Version} ${Status}\n' glycin-loaders libheif1 libheif-plugin-dav1d libheif-plugin-libde265
# Kept out, with the desktop installed too (as in the image): GNOME's portal backends and Files' network shares.
dpkg-query -W -f='${Package} ${Version} ${Status}\n' khoj-portal-backend khoj-no-gvfs-backends xdg-desktop-portal-wlr
for p in xdg-desktop-portal-gnome xdg-desktop-portal-gtk gvfs-backends; do
  st=$(dpkg-query -W -f='${Status}' "$p" 2>/dev/null || true)
  if [ "${st##* }" = installed ]; then echo "FAILED: $p is installed"; exit 1; fi
  echo "ok: $p is not installed"
done
for b in nautilus gnome-calculator gnome-text-editor papers loupe snapshot amberol showtime grim slurp; do
  printf '%-18s %s\n' "$b" "$(command -v "$b" || echo MISSING)"
done
find /usr/share/applications/ -maxdepth 1 -printf "%f\n" | sort
gsettings get org.gnome.desktop.interface icon-theme || true

id student >/dev/null 2>&1 || useradd -m -u 1000 -s /bin/sh student
export XDG_RUNTIME_DIR=/run/user/1000
install -d -m 0700 -o student -g student "$XDG_RUNTIME_DIR"
install -d -o student /tmp/khoj-backlight/intel_backlight
echo 1000 > /tmp/khoj-backlight/intel_backlight/max_brightness
echo 720 > /tmp/khoj-backlight/intel_backlight/brightness
chown -R student /tmp/khoj-backlight

# Sample files for Documents, Photos, Videos, Music and Notes, in the student's home.
H=/home/student
install -d -o student "$H/Documents" "$H/Pictures" "$H/Music" "$H/Videos"
python3 -I core-apps/ci/make-samples.py "$H"
rsvg-convert -w 1600 -h 1000 core-apps/ci/sample-photo.svg -o "$H/Pictures/Science fair.png"
gst-launch-1.0 -q videotestsrc num-buffers=240 pattern=smpte ! video/x-raw,width=1280,height=720,framerate=24/1 ! \
  vp8enc deadline=1 ! webmmux ! filesink location="$H/Videos/Class 7 - Light and shadow.webm"
gst-launch-1.0 -q audiotestsrc num-buffers=400 freq=330 ! audioconvert ! \
  vorbisenc ! oggmux ! filesink location="$H/Music/Morning assembly.ogg"
vorbiscomment -w -t "TITLE=Morning assembly (instrumental)" -t "ARTIST=School choir" -t "ALBUM=Assembly" \
  "$H/Music/Morning assembly.ogg"
chown -R student "$H"
ls -la "$H"/*

runuser -u student -- dbus-daemon --session --address=unix:path=/tmp/system_bus_socket --fork --nopidfile
export DBUS_SYSTEM_BUS_ADDRESS=unix:path=/tmp/system_bus_socket
for _ in $(seq 20); do [ -S /tmp/system_bus_socket ] && break; sleep 0.2; done
runuser -u student -- env DBUS_SYSTEM_BUS_ADDRESS="$DBUS_SYSTEM_BUS_ADDRESS" \
  python3 -I desktop/ci/mock-system-bus.py > "$OUT/mock-system-bus.log" 2>&1 &
runuser -u student -- env DBUS_SYSTEM_BUS_ADDRESS="$DBUS_SYSTEM_BUS_ADDRESS" \
  python3 -I core-apps/ci/mock-bluez.py > "$OUT/mock-bluez.log" 2>&1 &
if [ -d /dev/snd ]; then chmod 0666 /dev/snd/* || true; fi
cp core-apps/ci/services-state.json /tmp/services.json
chmod 0666 /tmp/services.json
python3 -I core-apps/ci/mock-services.py /tmp/services.json > "$OUT/mock-services.log" 2>&1 &
for _ in $(seq 40); do
  curl -fsS -o /dev/null http://127.0.0.1:8731/v1/state && curl -fsS -o /dev/null http://127.0.0.1:8730/api/system/status &&
    break
  sleep 0.5
done
curl -fsS http://127.0.0.1:8731/v1/update; echo

chown -R student "$OUT"
status=0
runuser -u student -- env XDG_RUNTIME_DIR="$XDG_RUNTIME_DIR" DBUS_SYSTEM_BUS_ADDRESS="$DBUS_SYSTEM_BUS_ADDRESS" \
  HOME=$H OUT="$OUT" SRC="$SRC" dbus-run-session -- bash "$SRC/core-apps/ci/screens.sh" || status=$?
ls -l "$OUT"
exit $status
