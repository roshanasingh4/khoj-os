#!/usr/bin/env bash
# yamllint the workflows, recipes and ci/ YAML with ci/yamllint.yml. Files with Go templates (debos recipes)
# are linted through ci/yaml_detemplate.py. STRICT=1 fails on findings; otherwise they are warnings.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
targets=()
while IFS= read -r -d '' f; do
  [ -f "$f" ] || continue
  if grep -q '{{' "$f"; then
    mkdir -p "$tmp/$(dirname "$f")"
    python3 ci/yaml_detemplate.py "$f" "$tmp/$f"
    targets+=("$tmp/$f")
  else
    targets+=("$f")
  fi
done < <(git ls-files -z -- '.github/*.yml' '.github/*.yaml' 'recipes/*.yml' 'recipes/*.yaml' 'ci/*.yml' 'ci/*.yaml')
if [ ${#targets[@]} -eq 0 ]; then echo "No YAML files."; exit 0; fi
out=$(yamllint -c ci/yamllint.yml -f parsable "${targets[@]}") && status=0 || status=$?
out=${out//"$tmp/"/}
[ -z "$out" ] && { echo "yamllint: clean (${#targets[@]} files)"; exit 0; }
level=warning; [ "${STRICT:-0}" = 1 ] && level=error
while IFS= read -r line; do
  # file:line:col: [level] message (rule)
  if [[ $line =~ ^([^:]+):([0-9]+):([0-9]+):\ \[[a-z]+\]\ (.*)$ ]]; then
    echo "::$level file=${BASH_REMATCH[1]},line=${BASH_REMATCH[2]},col=${BASH_REMATCH[3]},title=yamllint::${BASH_REMATCH[4]}"
  fi
  echo "$line"
done <<< "$out"
[ "${STRICT:-0}" = 1 ] && exit "$status"
echo "yamllint: findings above are warnings for now (STRICT=0)."
