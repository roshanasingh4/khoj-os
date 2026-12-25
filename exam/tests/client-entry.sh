#!/usr/bin/env bash
# Entry point of a stand-in lab PC (exam/tests/e2e.mjs). Runs as root, like khoj-exam-agent.service:
# a fake khoj-policyd admin socket, stand-in app servers for the tutor, wiki, coding and print ports, a fake USB
# stick in a fake sysfs, then the exam agent. /run is a tmpfs, so `docker kill` + `docker start` is a power cut.
set -euo pipefail
host=$1
mkdir -p /run/khoj /var/log/khoj
usb=/var/lib/fakesys/bus/usb/devices/1-1:1.0
if [ ! -e "$usb/bInterfaceClass" ]; then
  mkdir -p "$usb"
  echo 08 > "$usb/bInterfaceClass"
  echo 1 > "$usb/authorized"
fi
node /tests/fake-policyd.mjs /run/khoj/policyd.sock /var/log/khoj/policyd.jsonl &
node /tests/decoy.mjs local 127.0.0.1 631 8730 8733 8734 8735 &
exec /exam/bin/khoj-exam agent -server http://172.30.0.10:8761 -device "$host" -state /var/lib/khoj-exam -run /run/khoj-exam \
  -www /exam/www -shared /shared -student-user pwuser -nft /usr/sbin/nft -sysfs /var/lib/fakesys \
  -udev-dir /run/udev/rules.d -modprobe-dir /run/modprobe.d -udevadm '' -systemctl '' -policyd-socket /run/khoj/policyd.sock
