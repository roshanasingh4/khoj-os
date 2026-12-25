#!/usr/bin/env bash
# CI only: 1 teacher and 3 lab-PC agents on one docker network, then the browser test (e2e/e2e.mjs).
# Run from the repo root after classroom/ci-prebuild.sh. Writes classroom/out/.
set -euo pipefail
OUT=classroom/out
mkdir -p "$OUT/screens" "$OUT/logs"
docker build -q -f classroom/ci/Dockerfile -t khoj-classroom-ci . >/dev/null
docker network rm classnet >/dev/null 2>&1 || true
docker network create classnet >/dev/null
B=/usr/lib/khoj-classroom
docker run -d --name teacher --hostname teacher-pc --network classnet khoj-classroom-ci \
  $B/khoj-classroom-teacher -state /var/lib/khoj-classroom/teacher -display-addr 0.0.0.0:8745 -dev \
  -class-name "Class 7 A" -books /usr/share/khoj-os/books >/dev/null
for i in 1 2 3; do
  docker run -d --name "pc$i" --hostname "lab-pc-0$i" --network classnet khoj-classroom-ci \
    $B/khoj-classroom-agent -state /var/lib/khoj-classroom/agent -local-addr 0.0.0.0:8742 -dev -policyd none \
    -device-name "Lab PC 0$i" -www /usr/share/khoj-os/classroom/www -shared /usr/share/khoj-os/www/shared \
    -dev-root /usr/share/khoj-classroom-dev >/dev/null
done
ip() { docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1"; }
export TEACHER_IP; TEACHER_IP=$(ip teacher)
PC_IPS="$(ip pc1) $(ip pc2) $(ip pc3)"
export PC_IPS
export OUT
echo "teacher $TEACHER_IP, PCs $PC_IPS"
for i in $(seq 1 30); do curl -fs "http://$TEACHER_IP:8745/api/classroom/teacher/display" >/dev/null && break; sleep 1; done
status=0
node classroom/ci/e2e/e2e.mjs || status=$?
for c in teacher pc1 pc2 pc3; do docker logs "$c" > "$OUT/logs/$c.log" 2>&1 || true; done
exit $status
