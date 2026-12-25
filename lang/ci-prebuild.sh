#!/usr/bin/env bash
# Prepares Indian-language support for the image (GitHub Actions only, on the Ubuntu runner, with Docker).
# Outputs, all under lang/out/ (downloads are cached in lang/.work/):
#   debs/     a flat apt repository: the Debian trixie packages in packages.txt with their whole dependency closure,
#             plus cage <debian version>+khoj1 (Debian's cage with cage/ime-relay.patch); manifest.tsv lists them
#   sources/  the corresponding source of the patched libgovarnam1 (AGPL-3.0): Debian's govarnam source package
#             and govarnam/exact-pattern-first.patch. A release offers it next to the image.
#   piper/    the piper-tts wheel (PyPI, pinned sha256), unpacked: the Python package khoj-tts imports
#   voices/   the Piper voices of voices.tsv that go into the image (Hugging Face, pinned revision and sha256)
#   voices-extra/  the on-demand voices (default=ondemand), only with KHOJ_LANG_VOICES=all or their ids: never
#             installed into the image; lang.yml serves them as a LAN mirror to test the on-demand download.
#             Same layout as a USB stick's khoj-voices/ folder.
#   varnam-words/  GoVarnam word lists (hi mr gu: <lang>.vst.learnings, SHA256SUMS), from the Dakshina dataset
#             (ci/build-varnam-words.py); khoj-ime gives them to the student's GoVarnam.
#   varnam/   GoVarnam phonetic schemes Debian does not package (mr gu bn kn te: varnamproject/schemes release
#             packs, MPL-2.0, pinned sha256). hi and ta come from Debian (varnam-schemes-hi, varnam-schemes-ta).
# Environment:
#   KHOJ_STRICT=1      any failure is fatal (lang.yml). Otherwise a failed part is a warning and is left out, and
#                      install-into-rootfs.sh installs what is there.
#   KHOJ_LANG_VOICES   "default" (voices.tsv default=yes), "all" (yes and ondemand; never the non-commercial "no"
#                      ones), or voice ids separated by spaces (any voice, "no" ones included).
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
# The Dakshina dataset (Google Research, CC BY-SA 4.0), for the GoVarnam word lists. Size and md5 as published by
# Google Cloud Storage; sha256 from the first CI download (which matched the md5).
DAKSHINA_VERSION=1.0
DAKSHINA_URL=https://storage.googleapis.com/gresearch/dakshina/dakshina_dataset_v1.0.tar
DAKSHINA_SIZE=2008340480
DAKSHINA_MD5=a560868b1d6702602c4ea4e83794fa26
DAKSHINA_SHA256=83530bec211893d9df429298f42e63c350c25ad56f9f5172f85edb0575ee5b03
VARNAM_WORDS_LANGS="hi mr gu"
# Each word must be among the first three suggestions (tests/varnam-top3.py; ime-test.sh checks them again).
VARNAM_CHECK_HI="namaste=नमस्ते bharat=भारत pani=पानी school=स्कूल kitab=किताब"
VARNAM_CHECK_MR="namaskar=नमस्कार pani=पाणी ghar=घर mulga=मुलगा"
VARNAM_CHECK_GU="namaste=નમસ્તે gujarat=ગુજરાત ghar=ઘર pani=પાણી"
# GoVarnam scheme packs (https://github.com/varnamproject/schemes/releases/tag/v1.8.0): id and zip sha256.
VARNAM_SCHEMES_VERSION=v1.8.0
VARNAM_SCHEMES="mr:9ba64343ab065fcb038577d2b1d174336b76821808461860ae52bd922d56fa79
gu:3afebca4cb03f54a30ca77a855b3e4a632e30dacf0020da0c5782cf0523f3c91
bn:ebeb7383b4e06bf54080643cea19ed2a5e5f76653cf3211aac53c1b87b12939e
kn:229ac857b67543606f44915533d331f3bd0f6f4d2a8eeea4e45da2c4dd8f145c
te:587fa0449e91514ade16c2c1733b2ef756563d58dadfb581d31badfee1cb9467"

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

mkdir -p out .work/voices .work/pypi .work/varnam
rm -rf out/debs out/sources out/piper out/voices out/voices-extra out/varnam

echo "== Debian packages and cage (debian:trixie)"
log=.work/trixie-prebuild.log
if docker run --rm -v "$PWD:/lang" -e OWNER="$(id -u):$(id -g)" -e SKIP_CAGE="${KHOJ_LANG_SKIP_CAGE:-0}" \
    debian:trixie bash /lang/ci/trixie-prebuild.sh 2>&1 | tee "$log"; then
  grep -q '^CAGE_BUILD=ok' "$log" || warn_or_die "the cage build with the input method relay failed"
  grep -q '^GOVARNAM_BUILD=ok' "$log" || warn_or_die "the govarnam build with exact pattern matches first failed"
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
    all) [ "$def" != no ] || continue ;;
    default) [ "$def" = yes ] || continue ;;
    *) grep -qw -- "$id" <<<"$WANT" || continue ;;
  esac
  base="https://huggingface.co/rhasspy/piper-voices/resolve/$VOICES_REV/$path/$id"
  dest=out/voices
  [ "$def" != ondemand ] || { dest=out/voices-extra; mkdir -p "$dest"; }
  if fetch "$base.onnx" "$onnx_sha" ".work/voices/$id.onnx" && fetch "$base.onnx.json" "$json_sha" ".work/voices/$id.onnx.json"; then
    ln -f ".work/voices/$id.onnx" "$dest/$id.onnx" 2>/dev/null || cp ".work/voices/$id.onnx" "$dest/"
    cp ".work/voices/$id.onnx.json" "$dest/"
    if [ "$def" != ondemand ]; then
      printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$id" "$lang" "$def" "$onnx_sha" "$json_sha" "$licence" >> out/voices/voices.tsv
    fi
    echo "$id ($lang, $licence, $dest): ok"
  else
    warn_or_die "download or sha256 check failed for voice $id"
  fi
done < voices.tsv
[ -s out/voices/voices.tsv ] || { rm -rf out/voices; warn_or_die "no voices"; }

echo "== GoVarnam schemes ($VARNAM_SCHEMES_VERSION)"
mkdir -p out/varnam
: > out/varnam/SHA256SUMS
while IFS=: read -r scheme sha; do
  zip=".work/varnam/$scheme-$VARNAM_SCHEMES_VERSION.zip"
  if fetch "https://github.com/varnamproject/schemes/releases/download/$VARNAM_SCHEMES_VERSION/$scheme.zip" "$sha" "$zip" &&
     python3 -I -c 'import sys, zipfile; open(sys.argv[3], "wb").write(zipfile.ZipFile(sys.argv[1]).read(sys.argv[2]))' \
       "$zip" "$scheme/$scheme.vst" "out/varnam/$scheme.vst"; then
    (cd out/varnam && sha256sum "$scheme.vst" >> SHA256SUMS)
    echo "$scheme: ok ($(du -h "out/varnam/$scheme.vst" | cut -f1))"
  else
    rm -f "out/varnam/$scheme.vst"
    warn_or_die "download or sha256 check failed for the GoVarnam scheme $scheme"
  fi
done <<<"$VARNAM_SCHEMES"

# Word lists for phonetic typing. Without them GoVarnam only knows its scheme rules (namaste -> नमस्टे); with them,
# namaste -> नमस्ते, bharat -> भारत, pani -> पानी. Built from the Dakshina dataset (CC BY-SA 4.0): word
# frequencies from its Wikipedia text, romanizations from its lexicons, plus ime/varnam/<lang>-patterns.txt.
echo "== GoVarnam word lists (Dakshina $DAKSHINA_VERSION: $VARNAM_WORDS_LANGS)"
rm -rf out/varnam-words
if python3 -I ci/build-varnam-words.py fetch .work/dakshina --url "$DAKSHINA_URL" --size "$DAKSHINA_SIZE" \
     --md5 "$DAKSHINA_MD5" --sha256 "$DAKSHINA_SHA256" --langs "${VARNAM_WORDS_LANGS// /,}"; then
  log=.work/varnam-words.log
  if docker run --rm -v "$PWD:/lang" -e OWNER="$(id -u):$(id -g)" -e LANGS="$VARNAM_WORDS_LANGS" \
       -e CHECK_HI="$VARNAM_CHECK_HI" -e CHECK_MR="$VARNAM_CHECK_MR" -e CHECK_GU="$VARNAM_CHECK_GU" \
       debian:trixie bash /lang/ci/varnam-words.sh 2>&1 | tee "$log"; then
    du -h out/varnam-words/*.vst.learnings
  else
    grep -q '^FAIL top3' "$log" && warn_or_die "a GoVarnam word list misses a word it must suggest (see above)"
    warn_or_die "the GoVarnam word lists failed to build"
  fi
else
  warn_or_die "the Dakshina dataset could not be downloaded or did not match its pins"
fi
[ -s out/varnam-words/SHA256SUMS ] || rm -rf out/varnam-words

du -sh out/* 2>/dev/null || true
