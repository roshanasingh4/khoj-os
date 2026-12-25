#!/bin/sh
# Installs the tutor into the image ($ROOTDIR) from the outputs of ci-prebuild.sh:
#   /usr/lib/khoj-tutor/{khoj-tutor,llama-server-avx2,llama-server-avx,llama-server-baseline}
#   /usr/share/khoj-tutor/models.json and models/*.gguf (sha256 checked again)
#   /usr/lib/systemd/system/khoj-tutor.{service,socket}: the socket is enabled for sockets.target
#   and starts the service on the first request (the service itself is not started at boot)
# If the binaries or every model are missing, it installs nothing and exits 0, so the image
# still builds without the tutor. Set KHOJ_TUTOR_REQUIRED=1 to make that an error.
set -eu
: "${ROOTDIR:?ROOTDIR must be set}"
cd "$(dirname "$0")"

skip() {
  if [ "${KHOJ_TUTOR_REQUIRED:-0}" = 1 ]; then echo "khoj-tutor: $*" >&2; exit 1; fi
  echo "khoj-tutor: $*; skipping the tutor"
  exit 0
}

for b in khoj-tutor llama-server-avx2 llama-server-avx llama-server-baseline; do
  [ -x "bin/$b" ] || skip "bin/$b is missing (run tutor/ci-prebuild.sh)"
done
# models/SHA256SUMS is written by ci-prebuild.sh from the hashes pinned in models.json.
[ -s models/SHA256SUMS ] || skip "no model files in tutor/models"
(cd models && sha256sum -c --quiet SHA256SUMS) || { echo "khoj-tutor: model sha256 mismatch" >&2; exit 1; }
models=$(awk '{print $2}' models/SHA256SUMS | tr '\n' ' ')
[ -n "$models" ] || skip "no model files in tutor/models"

L="$ROOTDIR/usr/lib/khoj-tutor"
S="$ROOTDIR/usr/share/khoj-tutor"
U="$ROOTDIR/usr/lib/systemd/system"
install -d -m0755 "$L" "$S/models" "$U/sockets.target.wants"
install -m0755 bin/khoj-tutor bin/llama-server-avx2 bin/llama-server-avx bin/llama-server-baseline "$L/"
install -m0644 models.json "$S/models.json"
for file in $models; do install -m0644 "models/$file" "$S/models/$file"; done
install -m0644 systemd/khoj-tutor.service systemd/khoj-tutor.socket "$U/"
ln -sf ../khoj-tutor.socket "$U/sockets.target.wants/khoj-tutor.socket"
echo "khoj-tutor: installed with models:$models"
