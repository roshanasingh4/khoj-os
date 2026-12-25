#!/usr/bin/env bash
# Run ShellCheck on every tracked shell script: *.sh files, and files without an extension that start with a sh/bash shebang.
# STRICT=1 fails on findings; otherwise findings are warnings (see ci/README.md).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
files=()
while IFS= read -r -d '' f; do
  if [ ! -f "$f" ] || [ -L "$f" ]; then continue; fi
  case ${f##*/} in
    *.sh) files+=("$f") ;;
    *.*) ;;
    *)
      first=""
      IFS= read -r first < "$f" || true
      if [[ $first =~ ^\#!.*[/\ ](ba|da|k)?sh(\ |$) ]]; then files+=("$f"); fi ;;
  esac
done < <(git ls-files -z)
if [ ${#files[@]} -eq 0 ]; then echo "No shell scripts."; exit 0; fi
printf 'shellcheck %s\n' "${files[@]}"
out=$(shellcheck --format=gcc --external-sources "${files[@]}") && status=0 || status=$?
[ -z "$out" ] && { echo "shellcheck: clean"; exit 0; }
level=warning; [ "${STRICT:-0}" = 1 ] && level=error
while IFS= read -r line; do
  # file:line:col: severity: message [SCxxxx]
  if [[ $line =~ ^([^:]+):([0-9]+):([0-9]+):\ [a-z]+:\ (.*)$ ]]; then
    echo "::$level file=${BASH_REMATCH[1]},line=${BASH_REMATCH[2]},col=${BASH_REMATCH[3]},title=shellcheck::${BASH_REMATCH[4]}"
  fi
  echo "$line"
done <<< "$out"
[ "${STRICT:-0}" = 1 ] && exit "$status"
echo "shellcheck: findings above are warnings for now (STRICT=0)."
