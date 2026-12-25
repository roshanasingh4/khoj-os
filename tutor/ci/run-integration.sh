#!/usr/bin/env bash
# Runs the tutor on the CI runner the way it runs on a device: installed by
# install-into-rootfs.sh (ROOTDIR=/), started by systemd with the hardened unit on the first
# request to khoj-tutor.socket, with a fake policyd. A drop-in limits it to 2 CPUs and 2 threads and picks the llama-server build.
# usage: run-integration.sh BUILD LABEL [--quick] [--model ID]
set -euo pipefail
BUILD=$1 LABEL=$2; shift 2
QUICK="" MODEL=""
while [ $# -gt 0 ]; do
  case $1 in --quick) QUICK=--quick ;; --model) MODEL="--model $2"; shift ;; esac; shift
done
OUT=${OUT:-$PWD/tutor-out}
mkdir -p "$OUT"
EXAM=$OUT/exam
echo 0 > "$EXAM"
if ! curl -fs http://127.0.0.1:8731/v1/apps/allowed >/dev/null; then
  nohup python3 tutor/ci/fake_policyd.py "$EXAM" > "$OUT/policyd.log" 2>&1 &
  for _ in $(seq 50); do curl -fs http://127.0.0.1:8731/v1/apps/allowed >/dev/null && break; sleep 0.1; done
fi
sudo ROOTDIR=/ KHOJ_TUTOR_REQUIRED=1 tutor/install-into-rootfs.sh
sudo mkdir -p /run/systemd/system/khoj-tutor.service.d
sudo tee /run/systemd/system/khoj-tutor.service.d/ci.conf >/dev/null <<CONF
[Service]
CPUAffinity=0 1
Environment=KHOJ_TUTOR_LOG_RAW=1
ExecStart=
ExecStart=/usr/lib/khoj-tutor/khoj-tutor --bin-dir /usr/lib/khoj-tutor --manifest /usr/share/khoj-tutor/models.json --model-dir /usr/share/khoj-tutor/models --runtime-dir /run/khoj-tutor --threads 2 --build $BUILD $MODEL
CONF
sudo systemctl daemon-reload
sudo systemctl stop khoj-tutor
sudo systemctl restart khoj-tutor.socket
if systemctl is-active --quiet khoj-tutor; then echo "khoj-tutor started without a request" >&2; exit 1; fi
curl -fsS --max-time 30 http://127.0.0.1:8733/v1/status; echo
systemctl is-active khoj-tutor
rc=0
python3 tutor/ci/integration.py http://127.0.0.1:8733 "$EXAM" "$LABEL" "$OUT/results-$LABEL.json" $QUICK || rc=$?
sudo journalctl -u khoj-tutor --no-pager -o cat --since "-30min" | tee "$OUT/journal-$LABEL.log" >/dev/null || true
grep -a "raw model answer" "$OUT/journal-$LABEL.log" || true
tail -n 40 "$OUT/journal-$LABEL.log"
sudo systemctl stop khoj-tutor
exit $rc
