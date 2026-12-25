#!/usr/bin/env bash
# Install pinned lint tools into $KHOJ_CI_TOOLS (cached by the lint workflow) and add them to PATH.
# Usage: ci/install-tools.sh gitleaks|shellcheck|actionlint|yamllint ...
# Runs in GitHub Actions only. Every download is checked against the SHA-256 pinned here.
set -euo pipefail

GITLEAKS_VERSION=8.30.1
GITLEAKS_SHA256=551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb
SHELLCHECK_VERSION=0.12.0
SHELLCHECK_SHA256=28827970d4166f58329182a0593f506ea54b40e34f18414ff43392baff9dc754
ACTIONLINT_VERSION=1.7.12
ACTIONLINT_SHA256=8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8
YAMLLINT_VERSION=1.38.0
PYYAML_VERSION=6.0.5
PATHSPEC_VERSION=1.1.1

TOOLS=${KHOJ_CI_TOOLS:-$HOME/.cache/khoj-ci-tools}
BIN=$TOOLS/bin
mkdir -p "$BIN"

fetch() { # url sha256 dest
  curl -fsSL --retry 3 -o "$3" "$1"
  echo "$2  $3" | sha256sum -c --quiet -
}

have() { # name version: true if the cached tool is already this version
  [ -x "$BIN/$1" ] && [ "$(cat "$TOOLS/$1.version" 2>/dev/null)" = "$2" ]
}

install_gitleaks() {
  have gitleaks "$GITLEAKS_VERSION" && return
  local t; t=$(mktemp -d)
  fetch "https://github.com/gitleaks/gitleaks/releases/download/v$GITLEAKS_VERSION/gitleaks_${GITLEAKS_VERSION}_linux_x64.tar.gz" \
    "$GITLEAKS_SHA256" "$t/g.tar.gz"
  tar -xzf "$t/g.tar.gz" -C "$t" gitleaks
  install -m 0755 "$t/gitleaks" "$BIN/gitleaks"
  echo "$GITLEAKS_VERSION" > "$TOOLS/gitleaks.version"
  rm -rf "$t"
}

install_shellcheck() {
  have shellcheck "$SHELLCHECK_VERSION" && return
  local t; t=$(mktemp -d)
  fetch "https://github.com/koalaman/shellcheck/releases/download/v$SHELLCHECK_VERSION/shellcheck-v$SHELLCHECK_VERSION.linux.x86_64.tar.xz" \
    "$SHELLCHECK_SHA256" "$t/s.tar.xz"
  tar -xJf "$t/s.tar.xz" -C "$t"
  install -m 0755 "$t/shellcheck-v$SHELLCHECK_VERSION/shellcheck" "$BIN/shellcheck"
  echo "$SHELLCHECK_VERSION" > "$TOOLS/shellcheck.version"
  rm -rf "$t"
}

install_actionlint() {
  have actionlint "$ACTIONLINT_VERSION" && return
  local t; t=$(mktemp -d)
  fetch "https://github.com/rhysd/actionlint/releases/download/v$ACTIONLINT_VERSION/actionlint_${ACTIONLINT_VERSION}_linux_amd64.tar.gz" \
    "$ACTIONLINT_SHA256" "$t/a.tar.gz"
  tar -xzf "$t/a.tar.gz" -C "$t" actionlint
  install -m 0755 "$t/actionlint" "$BIN/actionlint"
  echo "$ACTIONLINT_VERSION" > "$TOOLS/actionlint.version"
  rm -rf "$t"
}

install_yamllint() {
  # The venv is tied to the runner's Python, so also check that it still runs.
  if have yamllint "$YAMLLINT_VERSION" && "$BIN/yamllint" --version >/dev/null 2>&1; then return; fi
  rm -rf "$TOOLS/yamllint-venv"
  python3 -m venv "$TOOLS/yamllint-venv"
  "$TOOLS/yamllint-venv/bin/pip" install -q --disable-pip-version-check \
    "yamllint==$YAMLLINT_VERSION" "pyyaml==$PYYAML_VERSION" "pathspec==$PATHSPEC_VERSION"
  ln -sf "$TOOLS/yamllint-venv/bin/yamllint" "$BIN/yamllint"
  echo "$YAMLLINT_VERSION" > "$TOOLS/yamllint.version"
}

for tool in "$@"; do
  case $tool in
    gitleaks|shellcheck|actionlint|yamllint) "install_$tool" ;;
    *) echo "unknown tool: $tool" >&2; exit 2 ;;
  esac
  echo "$tool $(cat "$TOOLS/$tool.version") ready in $BIN"
done

if [ -n "${GITHUB_PATH:-}" ]; then echo "$BIN" >> "$GITHUB_PATH"; fi
