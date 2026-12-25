#!/usr/bin/env bash
# Prepares Indian-language support for the image (GitHub Actions only, on the Ubuntu runner, with Docker).
# Outputs, all under lang/out/ (downloads are cached in lang/.work/):
#   debs/     a flat apt repository: the Debian trixie packages in packages.txt with their whole dependency closure,
#             plus cage <debian version>+khoj1 (Debian's cage with cage/ime-relay.patch); manifest.tsv lists them
#   piper/    the piper-tts wheel (PyPI, pinned sha256), unpacked: the Python package khoj-tts imports
#   voices/   the Piper voices from voices.tsv (Hugging Face, pinned revision and sha256)
# Environment:
#   KHOJ_STRICT=1      any failure is fatal (lang.yml). Otherwise a failed part is a warning and is left out, and
#                      install-into-rootfs.sh installs what is there.
#   KHOJ_LANG_VOICES   "default" (voices marked default in voices.tsv), "all", or voice ids separated by spaces.
set -euo pipefail
cd "$(dirname "$0")"
STRICT="${KHOJ_STRICT:-0}"
WANT="${KHOJ_LANG_VOICES:-default}"

PIPER_VERSION=1.9.2
PIPER_WHEEL=piper_tts-1.9.2-cp39-abi3-manylinux_2_17_x86_64.manylinux2014_x86_64.manylinux_2_28_x86_64.whl
PIPER_WHEEL_SHA256=d6a62533362dc536efba5a71723a53c12676466904bea0ffe0d9e731b2e212a5
# The corresponding source (GPL-3.0-or-later), recorded in LICENSES.md and kept next to the wheel.
PIPER_SDIST=piper_tts-1.9.2.tar.gz
PIPER_SDIST_SHA256=cc3504e9e0d2e38e24526830a665a62b50e9e428787f0bf8aecde59f3243593e
VOICES_REV=$(sed -n 's/^# revision[[:space:]]*//p' voices.tsv)

warn_or_die() {
  if [ "$STRICT" = 1 ]; then echo "error: lang: $*" >&2; exit 1; fi
  echo "::warning::lang: $* (the image will be built without it)"
}
fetch() { # url sha256 dest
  if [ -f "$3" ] && echo "$2  $3" | sha256sum -c --quiet - 2>/dev/null; then return 0; fi
  rm -f "$3.part"
  curl -fL --retry 5 --retry-delay 5 -sS -o "$3.part" "$1" &&
    echo "$2  $3.part" | sha256sum -c --quiet - &&
    mv "$3.part" "$3"
}

mkdir -p out .work/voices .work/pypi
rm -rf out/debs out/piper out/voices

echo "== Debian packages and cage (debian:trixie)"
log=.work/trixie-prebuild.log
if docker run --rm -v "$PWD:/lang" -e OWNER="$(id -u):$(id -g)" -e SKIP_CAGE="${KHOJ_LANG_SKIP_CAGE:-0}" \
    debian:trixie bash /lang/ci/trixie-prebuild.sh 2>&1 | tee "$log"; then
  grep -q '^CAGE_BUILD=ok' "$log" || warn_or_die "the cage build with the input method relay failed"
else
  rm -rf out/debs
  warn_or_die "downloading the Debian packages failed"
fi

echo "== piper-tts $PIPER_VERSION"
meta=$(curl -fsSL --retry 5 "https://pypi.org/pypi/piper-tts/$PIPER_VERSION/json")
url_of() { python3 -c 'import json,sys; d=json.loads(sys.argv[1]); print(next(u["url"] for u in d["urls"] if u["filename"]==sys.argv[2]))' "$meta" "$1"; }
if fetch "$(url_of "$PIPER_WHEEL")" "$PIPER_WHEEL_SHA256" ".work/pypi/$PIPER_WHEEL" &&
   fetch "$(url_of "$PIPER_SDIST")" "$PIPER_SDIST_SHA256" ".work/pypi/$PIPER_SDIST"; then
  mkdir -p out/piper/python
  python3 -I -m zipfile -e ".work/pypi/$PIPER_WHEEL" out/piper/python/
  cp ".work/pypi/$PIPER_SDIST" out/piper/
  printf '%s  %s\n%s  %s\n' "$PIPER_WHEEL_SHA256" "$PIPER_WHEEL" "$PIPER_SDIST_SHA256" "$PIPER_SDIST" > out/piper/SHA256SUMS
  test -d out/piper/python/piper_tts
else
  rm -rf out/piper
  warn_or_die "piper-tts download or sha256 check failed"
fi

echo "== voices (rhasspy/piper-voices at $VOICES_REV)"
mkdir -p out/voices
: > out/voices/voices.tsv
while IFS=$'\t' read -r id lang def path onnx_sha json_sha licence; do
  case $id in ''|'#'*) continue ;; esac
  case $WANT in
    all) ;;
    default) [ "$def" = yes ] || continue ;;
    *) grep -qw -- "$id" <<<"$WANT" || continue ;;
  esac
  base="https://huggingface.co/rhasspy/piper-voices/resolve/$VOICES_REV/$path/$id"
  if fetch "$base.onnx" "$onnx_sha" ".work/voices/$id.onnx" && fetch "$base.onnx.json" "$json_sha" ".work/voices/$id.onnx.json"; then
    ln -f ".work/voices/$id.onnx" "out/voices/$id.onnx" 2>/dev/null || cp ".work/voices/$id.onnx" "out/voices/"
    cp ".work/voices/$id.onnx.json" "out/voices/"
    printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$id" "$lang" "$def" "$onnx_sha" "$json_sha" "$licence" >> out/voices/voices.tsv
    echo "$id ($lang, $licence): ok"
  else
    warn_or_die "download or sha256 check failed for voice $id"
  fi
done < voices.tsv
[ -s out/voices/voices.tsv ] || { rm -rf out/voices; warn_or_die "no voices"; }

du -sh out/* 2>/dev/null || true
