#!/bin/sh
# CI only. Each "KHOJSHOT <name>" line on the serial port asks the host (boot-shots.py) for a screenshot now.
mark() { echo "KHOJSHOT $1" > /dev/ttyS0; }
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
mark finished
sleep 3
echo o > /proc/sysrq-trigger
