#!/bin/sh
# Fetches the CI-only downloads of ci-downloads.tsv (kinds given as arguments: voice whisper wheel) into $1/<file>,
# checked by sha256. Uses $KHOJ_CACHE/models/reading-ci/ when set (the self-hosted runner), else $1 itself.
#   sh tests/fetch-ci.sh <dir> voice whisper wheel
set -eu
out=$1; shift
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
if [ -n "${KHOJ_CACHE:-}" ] && [ -d "$KHOJ_CACHE" ]; then cache=$KHOJ_CACHE/models/reading-ci; else cache=$out/.cache; fi
mkdir -p "$cache"
grep -v '^#' "$here/ci-downloads.tsv" | while IFS="$(printf '\t')" read -r kind file url sha; do
  case " $* " in *" $kind "*) ;; *) continue ;; esac
  c=$cache/$sha-$file
  if ! { [ -f "$c" ] && echo "$sha  $c" | sha256sum -c --quiet - >/dev/null 2>&1; }; then
    case "$url" in pypi:*)
      url=$(curl -fsSL --retry 4 "https://pypi.org/pypi/${url#pypi:}/json" |
        python3 -I -c 'import json,sys; f=sys.argv[1]; print(next(u["url"] for u in json.load(sys.stdin)["urls"] if u["filename"]==f))' "$file") ;;
    esac
    tmp=$(mktemp "$cache/.part.XXXXXX")
    echo "downloading $file" >&2
    curl -fsSL --retry 4 --retry-delay 5 --connect-timeout 30 --max-time 1800 -o "$tmp" "$url"
    got=$(sha256sum "$tmp" | cut -d' ' -f1)
    [ "$got" = "$sha" ] || { rm -f "$tmp"; echo "::error::$file: sha256 $got, ci-downloads.tsv pins $sha" >&2; exit 1; }
    mv "$tmp" "$c"
  fi
  ln -f "$c" "$out/$file" 2>/dev/null || cp -f "$c" "$out/$file"
done
