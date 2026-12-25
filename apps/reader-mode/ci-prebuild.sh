#!/bin/bash
# Prebuild for the reading layer (apps/reader-mode), run from the repo root on the GitHub Actions Ubuntu runner:
#   1. eSpeak NG as WebAssembly (the offline read-aloud voice)        -> www/espeak/
#   2. the Hindi-English glossary from Wiktionary via Kaikki.org     -> www/glossary/
#   3. the contrast extension, packed and signed as CRX3, and its entry for the ExtensionSettings policy
#                                                                     -> dist/extension/, www/ext/id.json
# A part that fails is left out with a warning, so the image still builds; KHOJ_STRICT=1 makes failures fatal.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
WORK=$HERE/.work
mkdir -p "$WORK"
warn() { echo "apps/reader-mode: $*" >&2; if [ -n "${KHOJ_STRICT:-}" ]; then exit 1; fi; }

# ---------- 1. eSpeak NG ----------
if [ "${KHOJ_SKIP_ESPEAK:-0}" != 1 ]; then
  bash "$HERE/espeak/build-espeak.sh" || warn "eSpeak NG voice not built; read-aloud uses the local TTS service only"
fi

# ---------- 2. Glossary ----------
GLOSSARY_URL=https://kaikki.org/dictionary/Hindi/kaikki.org-dictionary-Hindi.jsonl.gz
glossary() {
  local gz=$WORK/kaikki-hindi.jsonl.gz stamp=$WORK/kaikki-hindi.retrieved
  # Kaikki.org rebuilds weekly from Wiktionary, so the file is not pinned. The cached copy is reused for 30 days;
  # KHOJ_GLOSSARY_SHA256 pins one exact download when a build must be reproducible.
  if [ ! -s "$gz" ] || [ -n "$(find "$gz" -mtime +30 2>/dev/null)" ]; then
    curl -fsSL --retry 3 -o "$gz.part" "$GLOSSARY_URL"
    mv "$gz.part" "$gz"
    date -u +%F > "$stamp"
  fi
  local sum
  sum=$(sha256sum "$gz" | cut -d' ' -f1)
  if [ -n "${KHOJ_GLOSSARY_SHA256:-}" ] && [ "$sum" != "$KHOJ_GLOSSARY_SHA256" ]; then
    echo "glossary download has sha256 $sum, expected $KHOJ_GLOSSARY_SHA256" >&2; return 1
  fi
  rm -rf "$HERE/www/glossary"
  python3 -I "$HERE/tools/glossary/build.py" "$gz" "$HERE/www/glossary" \
    --sha256 "$sum" --retrieved "$(cat "$stamp" 2>/dev/null || date -u +%F)" --url "$GLOSSARY_URL"
  du -sh "$HERE/www/glossary" >&2
}
glossary || warn "glossary not built; the word pop-up says the dictionary is not installed"

# ---------- 3. Contrast extension ----------
# Packed and signed like Khoj Safety's and force-installed the same way, from local files, by the ExtensionSettings
# policy that safety/ owns (docs/contracts.md, "Reading layer"). This writes the entry for that policy.
EXT_DIR=/usr/share/khoj-os/reader-mode/extension
extension() {
  command -v go >/dev/null || { echo "go not found" >&2; return 1; }
  (cd "$HERE/tools/crx3" && CGO_ENABLED=0 go build -trimpath -o "$WORK/crx3" .)
  local stage=$WORK/ext-stage version
  version=1.0.$(date -u +%y%j)
  rm -rf "$stage" && cp -R "$HERE/extension" "$stage"
  python3 -I - "$stage" "$HERE/www/theme/tokens.css" "$version" <<'PY'
import json, sys
stage, tokens, version = sys.argv[1:4]
p = stage + '/content.js'
s = open(p, encoding='utf-8').read()
s = s.replace("/*KHOJ_TOKENS*/''", json.dumps(open(tokens, encoding='utf-8').read()))
open(p, 'w', encoding='utf-8').write(s)
m = json.load(open(stage + '/manifest.json'))
m['version'] = version
json.dump(m, open(stage + '/manifest.json', 'w'), indent=1)
PY
  # The signing key stays in .work (never in the image or an artifact). A new key gives a new extension id; the
  # update file, the policy entry and /reader-mode/ext/id.json always match the key used.
  local out=$HERE/dist/extension id
  rm -rf "$out" "$HERE/www/ext" && mkdir -p "$out" "$HERE/www/ext"
  id=$("$WORK/crx3" -dir "$stage" -key "$WORK/ext-key.pem" -out "$out/khoj-a11y.crx")
  cat > "$out/khoj-a11y-updates.xml" <<EOF
<?xml version='1.0' encoding='UTF-8'?>
<gupdate xmlns='http://www.google.com/update2/response' protocol='2.0'>
  <app appid='$id'>
    <updatecheck codebase='file://$EXT_DIR/khoj-a11y.crx' version='$version' />
  </app>
</gupdate>
EOF
  printf '{ "id": "%s", "version": "%s" }\n' "$id" "$version" > "$HERE/www/ext/id.json"
  printf '{\n  "%s": { "installation_mode": "force_installed", "update_url": "file://%s/khoj-a11y-updates.xml" }\n}\n' \
    "$id" "$EXT_DIR" > "$out/chromium-extension.json"
  echo "contrast extension $id $version" >&2
}
extension || warn "contrast extension not built; high contrast covers Khoj's own pages only"
