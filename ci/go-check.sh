#!/usr/bin/env bash
# gofmt and go vet for every Go module in the repo (found with ci/go-modules.sh, so new modules are picked up).
# STRICT=1 fails on findings; otherwise they are warnings (see ci/README.md).
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
mapfile -t modules < <(ci/go-modules.sh)
if [ ${#modules[@]} -eq 0 ]; then echo "No Go modules yet."; exit 0; fi
level=warning; [ "${STRICT:-0}" = 1 ] && level=error
fail=0
for m in "${modules[@]}"; do
  echo "== $m"
  # gofmt: tracked .go files in this module.
  mapfile -t gofiles < <(git ls-files -- "$m/*.go" | grep -vE '(^|/)(vendor|testdata)/')
  if [ ${#gofiles[@]} -gt 0 ]; then
    unformatted=$(gofmt -l "${gofiles[@]}")
    for f in $unformatted; do
      echo "::$level file=$f,title=gofmt::$f is not gofmt-formatted (run gofmt -w $f)"
      fail=1
    done
    if [ -n "$unformatted" ]; then gofmt -d "${gofiles[@]}"; fi
  fi
  # go vet: all packages of the module.
  if ! out=$(cd "$m" && go vet ./... 2>&1); then
    fail=1
    while IFS= read -r line; do
      if [[ $line =~ ^(\./)?([^:]+\.go):([0-9]+):([0-9]+):\ (.*)$ ]]; then
        p=${BASH_REMATCH[2]}; [ "$m" = . ] || p="$m/$p"
        echo "::$level file=$p,line=${BASH_REMATCH[3]},col=${BASH_REMATCH[4]},title=go vet::${BASH_REMATCH[5]}"
      fi
    done <<< "$out"
  fi
  [ -n "${out:-}" ] && echo "$out"
  out=""
done
if [ "$fail" = 0 ]; then echo "gofmt/go vet: clean"; exit 0; fi
[ "${STRICT:-0}" = 1 ] && exit 1
echo "gofmt/go vet: findings above are warnings for now (STRICT=0)."
