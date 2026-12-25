#!/bin/sh
# CI only. Each "KHOJSHOT <name>" line on the serial port asks the host (boot-shots.py) for a screenshot now.
mark() { printf '\nKHOJSHOT %s\n' "$1" > /dev/ttyS0; }
n=0
while ! plymouth --ping && [ $n -lt 40 ]; do sleep 0.25; n=$((n + 1)); done
sleep 1.2; mark boot-early
sleep 4; mark boot-late
plymouth ask-for-password --prompt="Please enter passphrase for disk khoj-root" > /dev/null &
sleep 1.5; mark password
# The host types six characters, takes "password-typed", then presses Enter.
wait
sleep 1
plymouth change-mode --shutdown; sleep 2.5; mark shutdown
plymouth change-mode --reboot; sleep 2.5; mark reboot
plymouth change-mode --updates; plymouth system-update --progress=45; sleep 2.5; mark updates
# Evidence for the log: when the display arrived and which splash plugin Plymouth loaded.
{
  echo "KHOJLOG dmesg"; dmesg | grep -i -E 'drm|virtio|fb0|simple|khoj' | head -40
  echo "KHOJLOG modes"
  for c in /sys/class/drm/card*-*; do echo "$c $(cat "$c/status") $(tr '\n' ' ' < "$c/modes")"; done
  echo "fb0 $(cat /sys/class/graphics/fb0/virtual_size 2>&1) stride $(cat /sys/class/graphics/fb0/stride 2>&1)"
  echo "KHOJLOG plymouth"
  ls -l /run/plymouth-debug.log 2>&1
  grep -a -i -E 'device|renderer|drm|mode|crtc|connector|buffer|timeout|fallback|plugin|splash|seat|display|text|fail|error' \
    /run/plymouth-debug.log 2>/dev/null | cut -c1-220 | head -300
} > /dev/ttyS0 2>&1
mark finished
sleep 3
echo o > /proc/sysrq-trigger
