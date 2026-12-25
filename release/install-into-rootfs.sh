#!/bin/sh
# Installs the release information into the image root ($ROOTDIR). Runs during the image build after
# release/ci-prebuild.sh; writes only under $ROOTDIR/usr (docs/contracts.md). POSIX sh, no Python (debos machine).
#   /usr/lib/os-release                     Khoj OS name and version (VERSION_ID, IMAGE_VERSION, BUILD_ID, KHOJ_CHANNEL)
#   /usr/share/doc/khoj-os/LICENSES/        every licence text: Khoj OS, the non-Debian parts, each Debian package's
#                                           copyright file, the common licences, and the source offer (README.txt)
#   /usr/share/khoj-os/www/about/           the About page (version and licences), served by khoj-web at /about/
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(dirname "$HERE")
OUT=$HERE/out
mkdir -p "$OUT"

# --- version -------------------------------------------------------------------------------------------------------
KHOJ_VERSION=""; KHOJ_CHANNEL=dev; KHOJ_IMAGE_VERSION=""; KHOJ_BUILD_ID=""; KHOJ_COMMIT=unknown; KHOJ_RELEASED=0
if [ -f "$OUT/version.env" ]; then
  # shellcheck source=/dev/null
  . "$OUT/version.env"
else
  echo "release: no release/out/version.env (run release/ci-prebuild.sh); marking this an unreleased build" >&2
fi
[ -n "$KHOJ_VERSION" ] || KHOJ_VERSION=$(date -u +%Y.%m).0
[ -n "$KHOJ_IMAGE_VERSION" ] || KHOJ_IMAGE_VERSION=$KHOJ_VERSION-unreleased
[ -n "$KHOJ_BUILD_ID" ] || KHOJ_BUILD_ID=$(date -u +%Y%m%d%H%M)

codename=$(sed -n 's/^VERSION_CODENAME=//p' "$ROOTDIR/usr/lib/os-release" 2>/dev/null | tr -d '"' | head -1)
[ -n "$codename" ] || codename=trixie
debian=$(cat "$ROOTDIR/etc/debian_version" 2>/dev/null || echo 13)
if [ "$KHOJ_RELEASED" != 1 ]; then
  pretty="Khoj OS (development build ${KHOJ_COMMIT%"${KHOJ_COMMIT#???????}"})"
  shown="$KHOJ_VERSION (development build)"
elif [ "$KHOJ_CHANNEL" = stable ]; then
  pretty="Khoj OS $KHOJ_VERSION"; shown=$KHOJ_VERSION
else
  pretty="Khoj OS $KHOJ_VERSION ($KHOJ_CHANNEL)"; shown="$KHOJ_VERSION ($KHOJ_CHANNEL)"
fi
rm -f "$ROOTDIR/usr/lib/os-release"
cat > "$ROOTDIR/usr/lib/os-release" <<EOF
PRETTY_NAME="$pretty"
NAME="Khoj OS"
ID=khoj
ID_LIKE=debian
VERSION="$shown"
VERSION_ID=$KHOJ_VERSION
VERSION_CODENAME=$codename
IMAGE_ID=khoj-os
IMAGE_VERSION=$KHOJ_IMAGE_VERSION
BUILD_ID=$KHOJ_BUILD_ID
HOME_URL="https://github.com/roshanasingh4/khoj-os"
SUPPORT_URL="https://github.com/roshanasingh4/khoj-os/issues"
BUG_REPORT_URL="https://github.com/roshanasingh4/khoj-os/issues"
KHOJ_CHANNEL=$KHOJ_CHANNEL
KHOJ_COMMIT=$KHOJ_COMMIT
KHOJ_RELEASED=$KHOJ_RELEASED
KHOJ_DEBIAN_VERSION=$debian
EOF
chmod 0644 "$ROOTDIR/usr/lib/os-release"
# /etc/os-release must stay a link to it (Debian ships it that way).
if [ ! -L "$ROOTDIR/etc/os-release" ]; then
  rm -f "$ROOTDIR/etc/os-release"; ln -s ../usr/lib/os-release "$ROOTDIR/etc/os-release"
fi
echo "release: $pretty (IMAGE_VERSION=$KHOJ_IMAGE_VERSION BUILD_ID=$KHOJ_BUILD_ID)"

# --- licences ------------------------------------------------------------------------------------------------------
L=$ROOTDIR/usr/share/doc/khoj-os/LICENSES
rm -rf "$L"
install -d "$L/third-party" "$L/debian" "$L/components" "$L/common"
install -m 0644 "$REPO/LICENSE" "$L/khoj-os.txt"

# Debian packages: name, version, source package and version, archive section, licences named in the copyright file.
status=$ROOTDIR/var/lib/dpkg/status
printf 'package\tversion\tsource\tsource_version\tsection\tlicences\tcopyright\n' > "$L/debian-packages.tsv"
awk -F': ' '
  function flush() {
    if (pkg != "" && st ~ /installed$/) {
      s = src; sv = ver
      if (s == "") s = pkg
      if (match(s, / \(.*\)$/)) { sv = substr(s, RSTART + 2, RLENGTH - 3); s = substr(s, 1, RSTART - 1) }
      print pkg "\t" ver "\t" s "\t" sv "\t" sec
    }
    pkg = ""; ver = ""; src = ""; sec = ""; st = ""
  }
  /^$/ { flush(); next }
  /^Package: / { pkg = $2 }
  /^Version: / { ver = $2 }
  /^Source: / { src = substr($0, 9) }
  /^Section: / { sec = $2 }
  /^Status: / { st = $2 }
  END { flush() }
' "$status" | sort -u > "$OUT/debian-packages.raw"
while IFS="$(printf '\t')" read -r pkg ver src sv sec; do
  c=$ROOTDIR/usr/share/doc/$pkg/copyright
  lic=""; file=""
  if [ -f "$c" ]; then
    cp -L "$c" "$L/debian/$pkg.txt"
    file=debian/$pkg.txt
    lic=$(sed -n 's/^License: *\([^ ].*\)$/\1/p' "$c" | sed 's/[[:space:]]*$//' | sort -u | tr '\n' ',' |
      sed 's/,$//; s/,/, /g')
  fi
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$pkg" "$ver" "$src" "$sv" "$sec" "$lic" "$file" >> "$L/debian-packages.tsv"
done < "$OUT/debian-packages.raw"
rm -f "$OUT/debian-packages.raw"
if [ -d "$ROOTDIR/usr/share/common-licenses" ]; then cp -RL "$ROOTDIR/usr/share/common-licenses/." "$L/common/"; fi

# The non-Debian parts (resolved by ci-prebuild.sh); deb:<glob> versions come from the package list above.
if [ -f "$OUT/third-party.tsv" ]; then
  awk -F'\t' -v OFS='\t' '
    function subst(s, from, to,   out, i) {
      out = ""
      while ((i = index(s, from)) > 0) { out = out substr(s, 1, i - 1) to; s = substr(s, i + length(from)) }
      return out s
    }
    NR == FNR { if (FNR > 1) v[$1] = $2; next }
    FNR > 1 && $3 ~ /^deb:/ {
      g = substr($3, 5); found = ""
      re = "^" subst(g, "*", ".*") "$"
      for (p in v) if (p ~ re) { found = v[p]; break }
      $3 = (found != "" ? found : "not in this image")
      $6 = subst($6, "{version}", found != "" ? found : "?")
    }
    { print }
  ' "$L/debian-packages.tsv" "$OUT/third-party.tsv" > "$L/third-party.tsv"
  for f in "$OUT"/licenses/*.txt; do
    if [ -f "$f" ]; then install -m 0644 "$f" "$L/third-party/"; fi
  done
else
  echo "release: WARNING no release/out/third-party.tsv (run release/ci-prebuild.sh); third-party licences missing" >&2
  printf 'id\tname\tversion\tkind\tlicence\tsource\tlicence_url\tterms\tnotes\tlicence_file\n' > "$L/third-party.tsv"
fi

# Licence files that components keep in their own folders (and the vendored libraries' own LICENSE files).
printf 'file\tfrom\n' > "$L/components.tsv"
(cd "$REPO" && find . \( -name .git -o -name node_modules -o -name .work -o -name .cache -o -name 'zz-*' -o -name 'zy-*' \
    -o -path ./ci -o -path ./.github -o -path ./release \) -prune -o -type f \
    \( -name 'LICENSE*' -o -name 'LICENCE*' -o -name 'COPYING*' -o -name 'NOTICE*' -o -name 'OFL*.txt' \) -print) |
  sed 's|^\./||' | grep -v '^LICENSE$' | sort | while IFS= read -r f; do
    name=$(printf '%s' "$f" | tr '/' '_')
    case $name in *.txt|*.md) ;; *) name=$name.txt ;; esac
    install -m 0644 "$REPO/$f" "$L/components/$name"
    printf 'components/%s\t%s\n' "$name" "$f" >> "$L/components.tsv"
  done

# How to get the source, and the written offer (also published with every release as SOURCES.md).
tag=v$KHOJ_IMAGE_VERSION
[ "$KHOJ_CHANNEL" = stable ] && tag=v$KHOJ_VERSION
cat > "$L/README.txt" <<EOF
Khoj OS $shown, build $KHOJ_BUILD_ID, from commit $KHOJ_COMMIT
================================================================================

Khoj OS is free software. Its own code is under the BSD 3-Clause licence (khoj-os.txt). It is built from Debian
$debian ($codename) and other free software, each under its own licence:

  debian-packages.tsv   every Debian package in this system, its version, source package and licences
  debian/<package>.txt  each Debian package's copyright file (the full licence terms)
  common/               the full texts of the common licences (GPL, LGPL, Apache, MPL, ...)
  third-party.tsv       the parts that do not come from Debian (browser, tutor model, Wikipedia, voices, ...)
  third-party/<id>.txt  their licence texts
  components/           licence files kept with Khoj OS components and the libraries they bundle

Getting the source code
-----------------------
- Khoj OS itself: https://github.com/roshanasingh4/khoj-os (release tag $tag, commit $KHOJ_COMMIT).
- Debian packages: every source package, at the exact version used, is kept by the Debian snapshot archive,
  https://snapshot.debian.org/package/<source>/<version>/ . The release page lists every one of them
  (source-manifest.tsv).
- Other parts: see the "source" column of third-party.tsv. GPL sources that are not kept elsewhere (for
  example piper-tts and kiwix-tools) are attached to the release page itself.
- Release page: https://github.com/roshanasingh4/khoj-os/releases/tag/$tag

Written offer
-------------
For at least three years after we last distribute this version of Khoj OS, and for as long as we offer spare
parts or support for it, we will give anyone who asks a complete machine-readable copy of the corresponding source
code of every program in it that is under the GNU GPL, LGPL or another licence that requires this, on a medium
customarily used for software interchange, for no more than our cost of making and sending the copy. To ask, open
an issue titled "Source request: Khoj OS $shown" at https://github.com/roshanasingh4/khoj-os/issues , or use the
contact address given on the release page. This offer is valid for anyone in receipt of this information.
EOF

find "$L" -type d -exec chmod 0755 {} +
find "$L" -type f -exec chmod 0644 {} +

# --- About page (served by khoj-web from /usr/share/khoj-os/www) ------------------------------------------------------
A=$ROOTDIR/usr/share/khoj-os/www/about
rm -rf "$A"
install -d "$A"
for f in "$HERE"/about/*; do install -m 0644 "$f" "$A/"; done
cp -R "$L" "$A/licences"
install -m 0644 "$ROOTDIR/usr/lib/os-release" "$A/os-release"
find "$A" -type d -exec chmod 0755 {} +
find "$A" -type f -exec chmod 0644 {} +
if [ "$(id -u)" = 0 ]; then chown -R 0:0 "$L" "$A"; fi
echo "release: licences $(wc -l < "$L/debian-packages.tsv") Debian packages, $(find "$L/third-party" -type f | wc -l) third-party texts," \
  "$(($(wc -l < "$L/components.tsv") - 1)) component files; About page at /about/"
