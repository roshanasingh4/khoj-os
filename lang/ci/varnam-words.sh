#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by lang/ci-prebuild.sh with lang/ mounted at /lang: builds the
# GoVarnam word lists (ci/build-varnam-words.py) with libgovarnam1 as the image has it (the +khoj1 build from
# out/debs, with exact pattern matches first; Debian's if it is missing), the library fcitx5-varnam uses, into
# /lang/out/varnam-words/<lang>.vst.learnings with SHA256SUMS. Each list must pass its top-3 check (CHECK_<LANG>);
# REPORT_<LANG> words are only reported.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
gv=libgovarnam1
for f in /lang/out/debs/libgovarnam1_*+khoj1_amd64.deb; do [ -e "$f" ] && gv=$f; done
apt-get install -y -qq --no-install-recommends python3 "$gv" varnam-schemes-hi >/dev/null
dpkg-query -W libgovarnam1
OUT=/lang/out/varnam-words
mkdir -p "$OUT"
rc=0
for l in $LANGS; do
  vst=/usr/share/varnam/schemes/$l.vst
  [ -f "$vst" ] || vst=/lang/out/varnam/$l.vst
  extra=()
  [ ! -f "/lang/ime/varnam/$l-patterns.txt" ] || extra=(--patterns "/lang/ime/varnam/$l-patterns.txt")
  check=CHECK_${l^^} report=REPORT_${l^^}
  read -r -a words <<<"${!check:-}"
  read -r -a seen <<<"${!report:-}"
  python3 -I -B /lang/ci/build-varnam-words.py build --lang "$l" --vst "$vst" --dakshina /lang/.work/dakshina \
    --out "$OUT/$l.vst.learnings" "${extra[@]}" --check "${words[@]}" --report "${seen[@]}" || rc=1
done
(cd "$OUT" && sha256sum -- *.vst.learnings > SHA256SUMS)
chown -R "$OWNER" "$OUT"
exit "$rc"
