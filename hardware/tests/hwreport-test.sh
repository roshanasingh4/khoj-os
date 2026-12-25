#!/usr/bin/env bash
# Tests for khoj-hwreport (CI only): the anonymiser on made-up kernel log and tool lines, then a full report on the
# machine running the test, checked for that machine's own MAC addresses and name.
# Usage: hwreport-test.sh [report-file-to-check]   (with an argument it only checks an existing report)
set -euo pipefail
HERE=$(cd "$(dirname "$0")/.." && pwd)
TOOL=$HERE/khoj-hwreport
fail=0
bad() { echo "FAIL: $*"; fail=1; }

check_report() { # file: no MAC address or name of this machine
  local f=$1 a h
  for a in /sys/class/net/*/address; do
    a=$(cat "$a"); case $a in 00:00:00:00:00:00|'') continue ;; esac
    grep -qi -- "$a" "$f" && bad "$f contains the MAC address of ${a%%:*}:..."
  done
  h=$(cat /proc/sys/kernel/hostname)
  case $h in localhost|khoj-os|debian|ubuntu) ;; *) grep -qiw -- "$h" "$f" && bad "$f contains the host name" ;; esac
  for s in Computer "Firmware and boot" "CPU and memory" Graphics Network Sound "PCI devices" "USB devices" \
           "Missing firmware" "Things to check"; do
    grep -q "^## $s" "$f" || bad "$f has no '$s' section"
  done
  return 0
}

if [ $# -gt 0 ]; then check_report "$1"; exit $fail; fi

echo "== the anonymiser"
h=/home   # (split so the repo's privacy scan does not read this file as a real home folder)
input=$(cat <<IN
usb 1-1: SerialNumber: 4C530001230505117152
e1000e 0000:00:19.0 eth0: (PCI Express:2.5GT/s:Width x1) 3c:97:0e:aa:bb:cc
wlan0: authenticate with 00-11-22-33-44-55
r8152 2-1:1.0 enx00e04c680001: renamed from eth1
rtl8xxxu 1-2:1.0 wlx7cdd90a1b2c3: renamed from wlan0
Bluetooth: hci0: address 11:22:33:44:55:66:77:88
EXT4-fs (sda2): mounted filesystem 0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0 r/w with ordered data mode
Kernel command line: root=UUID=ABCD-1234 ro PARTUUID=1234abcd-02 LABEL="Lab disk"
addresses 192.168.1.23/24 fe80::1234:56ff:fe78:9abc 2001:db8:0:0:1:0:0:1
Serial Number: PF0ABCDE
serial=XYZ987 asset tag: SCHOOL-LAB-07
machine 0123456789abcdef0123456789abcdef
teacher someone@school.example
file $h/tester01/Downloads/a.pdf
host LabPC-Asha-07 at Examplepur Vidyalaya
IN
)
keep=$(cat <<'KEEP'
00:1f.3 Audio device [0403]: Intel Corporation 7 Series/C216 Chipset Family High Definition Audio Controller [8086:1e20] (rev 04)
00:15.0 Serial bus controller [0c80]: Intel Corporation Sunrise Point-LP Serial IO I2C Controller #0 [8086:9d60] (rev 21)
00:1f.2 SATA controller [0106]: Intel Corporation 8 Series/C220 Series Chipset Family 6-port SATA Controller 1 [AHCI mode] [8086:8c02]
Bus 001 Device 002: ID 8087:0024 Intel Corp. Integrated Rate Matching Hub
iwlwifi 0000:02:00.0: loaded firmware version 29.4063824552.0 7265D-29.ucode op_mode iwlmvm
Kernel: 6.12.122+deb13-amd64 at 12:34:56
Serial: 8250/16550 driver, 4 ports, IRQ sharing enabled
Deployment:    khoj 2f6d0c4f9e1a7b3c5d8e0f1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d5e.0
KEEP
)
out=$(printf '%s\n' "$input" | KHOJ_HWREPORT_REMOVE="LabPC-Asha-07 Examplepur" bash "$TOOL" --scrub)
echo "$out"
for leak in 4C530001230505117152 3c:97:0e:aa:bb:cc 00-11-22-33-44-55 00e04c680001 7cdd90a1b2c3 11:22:33:44:55:66 \
            0f1e2d3c-4b5a ABCD-1234 1234abcd-02 "Lab disk" 192.168.1.23 fe80::1234 2001:db8 PF0ABCDE XYZ987 SCHOOL-LAB-07 \
            0123456789abcdef0123456789abcdef someone@ tester01 LabPC-Asha-07 Examplepur; do
  grep -qF -- "$leak" <<< "$out" && bad "the anonymiser left '$leak'"
done
kept=$(printf '%s\n' "$keep" | bash "$TOOL" --scrub)
if [ "$kept" != "$keep" ]; then
  bad "the anonymiser changed lines it must keep:"; diff <(echo "$keep") <(echo "$kept") || true
fi

echo "== summary --json (as $(id -un), no root)"
sum=$(bash "$TOOL" summary --json)
echo "$sum"
printf '%s' "$sum" | python3 -c '
import json, sys
d = json.load(sys.stdin)
need = ["schema", "cpu", "cpu_class", "cores", "ram_gb", "disk_gb", "disk_type", "firmware", "secure_boot",
        "product", "wifi", "sound", "graphics", "graphics_vendor", "battery"]
miss = [k for k in need if k not in d]
assert not miss, miss
extra = set(d) - set(need) - {"source", "avx2"}
assert not extra, extra
assert d["firmware"] in ("uefi", "bios") and d["disk_type"] in ("ssd", "hdd", "nvme", "emmc", "unknown")
' || bad "summary --json is not the agreed JSON"
for a in /sys/class/net/*/address; do
  a=$(cat "$a"); case $a in 00:00:00:00:00:00|'') continue ;; esac
  grep -qi -- "$a" <<< "$sum" && bad "summary --json contains a MAC address"
done

echo "== a full report on this machine (as $(id -un))"
tmp=$(mktemp -d)
bash "$TOOL" --stdout > "$tmp/user.md"
check_report "$tmp/user.md"
if [ "$(id -u)" != 0 ] && sudo -n true 2>/dev/null; then
  sudo bash "$TOOL" --out "$tmp/root.md"
  check_report "$tmp/root.md"
  cat "$tmp/root.md"
else
  cat "$tmp/user.md"
fi
[ $fail = 0 ] && echo "hwreport tests: passed"
exit $fail
