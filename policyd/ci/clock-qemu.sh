#!/bin/sh
# QEMU check of khoj-policyd's clock rules (CI only; .github/workflows/policyd-clock.yml). Boots Debian 13's official
# cloud image twice with policyd/ci/clock-guest.sh: first with the real time (the student is refused, a change by root is
# caught, a 1-minute limit is used up), then with an old hardware clock (-rtc base=) and no network (the limit holds).
# Needs policyd/bin/khoj-policyd (ci-prebuild.sh), qemu-system-x86, qemu-utils, cloud-image-utils and KVM.
set -eu
cd "$(dirname "$0")/../.."
OUT=test-out/clock
WORK=$(mktemp -d)
mkdir -p "$OUT"
IMG_DIR=https://cloud.debian.org/images/cloud/trixie/latest
IMG=debian-13-genericcloud-amd64.qcow2
OLD_RTC=${KHOJ_OLD_RTC:-2020-01-01T10:00:00}

[ -x policyd/bin/khoj-policyd ] || { echo "policyd/bin/khoj-policyd missing; run policyd/ci-prebuild.sh" >&2; exit 1; }

echo "== base image"
curl -fsSL --retry 3 -o "$WORK/$IMG" "$IMG_DIR/$IMG"
curl -fsSL --retry 3 -o "$WORK/SHA512SUMS" "$IMG_DIR/SHA512SUMS"
(cd "$WORK" && grep " $IMG\$" SHA512SUMS | sha512sum -c -)
qemu-img create -q -f qcow2 -b "$WORK/$IMG" -F qcow2 "$WORK/disk.qcow2" 8G

echo "== payload disk (khoj-policyd and the guest script) and cloud-init seed"
mkdir -p "$WORK/payload/policyd"
cp -R policyd/bin policyd/dist policyd/install-into-rootfs.sh "$WORK/payload/policyd/"
cp policyd/ci/clock-guest.sh "$WORK/payload/"
truncate -s 64M "$WORK/payload.img"
mkfs.ext4 -q -L khojtest -d "$WORK/payload" "$WORK/payload.img"
cat >"$WORK/user-data" <<'CFG'
#cloud-config
runcmd:
  - [sh, -c, "mkdir -p /mnt/khoj && mount -L khojtest /mnt/khoj && sh /mnt/khoj/clock-guest.sh phase1"]
CFG
printf 'instance-id: khoj-clock\nlocal-hostname: khoj-clock\n' >"$WORK/meta-data"
cloud-localds "$WORK/seed.img" "$WORK/user-data" "$WORK/meta-data"

boot() { # phase, extra qemu options...
  phase=$1; shift
  echo "== $phase"
  timeout 1200 qemu-system-x86_64 -machine q35 -enable-kvm -cpu host -smp 2 -m 2048 -display none -no-reboot \
    -drive file="$WORK/disk.qcow2",if=virtio \
    -drive file="$WORK/payload.img",format=raw,if=virtio \
    -drive file="$WORK/seed.img",format=raw,if=virtio \
    -serial file:"$OUT/console-$phase.log" -serial file:"$OUT/results-$phase.log" "$@" \
    || echo "qemu ($phase) exited with $?"
  tr -d '\r' <"$OUT/results-$phase.log" | grep -a 'KHOJ-CLOCK' || true
}

boot phase1 -rtc base=utc -nic user,model=virtio-net-pci
boot phase2 -rtc base="$OLD_RTC" -nic none

fail=0
for want in "phase1 PASS" "phase2 PASS"; do
  if grep -qa "KHOJ-CLOCK: $want" "$OUT"/results-*.log; then echo "OK   $want"; else echo "MISS $want"; fail=1; fi
done
if [ $fail = 1 ]; then
  for f in "$OUT"/results-*.log; do echo "----- $f, last 120 lines"; tail -120 "$f" | tr -d '\r'; done
  echo "CLOCK CHECK: failed"; exit 1
fi
echo "CLOCK CHECK: passed"
