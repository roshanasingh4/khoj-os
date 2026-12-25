#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by lang/ci-prebuild.sh with lang/ mounted at /lang: builds the
# GoVarnam word lists (ci/build-varnam-words.py) with Debian's libgovarnam1, the library fcitx5-varnam uses, into
# /lang/out/varnam-words/<lang>.vst.learnings with SHA256SUMS. Each list must pass its top-3 check (CHECK_<LANG>);
# REPORT_<LANG> words are only reported.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends python3 libgovarnam1 varnam-schemes-hi >/dev/null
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
