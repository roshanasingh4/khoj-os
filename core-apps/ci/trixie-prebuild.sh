#!/usr/bin/env bash
# Runs inside a debian:trixie container, started by core-apps/ci-prebuild.sh with core-apps/ mounted at /core.
#   1. builds khoj-settings (settings/) against trixie's libadwaita 1.7 -> /core/bin/khoj-settings
#   2. downloads every package in packages.txt with its whole dependency closure -> /core/dist/debs (flat apt repo)
#   3. takes the apps' .desktop files out of those debs and gives them plain names (apps/gen-desktop.py)
#      -> /core/dist/applications
#   4. measures what each app adds on top of the desktop session (Installed-Size of the packages the desktop does not
#      already bring) -> /core/dist/sizes.tsv
# Prints "SETTINGS_BUILD=ok|failed", "DEBS=ok|failed" and "DESKTOP_FILES=ok|failed" for the caller.
set -uo pipefail
export DEBIAN_FRONTEND=noninteractive
OUT=/core/dist/debs
CACHE=/core/.work/debs-cache
mkdir -p "$OUT" "$CACHE/partial" /core/bin
rm -f "$OUT"/*.deb "$OUT"/Packages "$OUT"/Release "$OUT"/manifest.tsv /core/bin/khoj-settings
apt-get update -qq || exit 1

if apt-get install -y -qq --no-install-recommends build-essential pkg-config libadwaita-1-dev libjson-glib-dev \
     librsvg2-dev >/dev/null &&
   rm -rf /tmp/settings && mkdir -p /tmp/settings && cp -R /core/settings/. /tmp/settings/ &&
   make -C /tmp/settings -j"$(nproc)" CFLAGS="-O2 -g -Werror=implicit-function-declaration -Werror=incompatible-pointer-types" &&
   install -m 0755 /tmp/settings/khoj-settings /core/bin/khoj-settings; then
  echo "khoj-settings: $(du -h /core/bin/khoj-settings | cut -f1)"
  echo "SETTINGS_BUILD=ok"
else
  echo "SETTINGS_BUILD=failed"
fi

mapfile -t pkgs < <(sed -e 's/#.*//' -e 's/[[:space:]]*$//' -e '/^$/d' /core/packages.txt)

# Stand-ins, built here (packages.txt: khoj-*), for two Depends that bring what Khoj OS keeps out:
#   khoj-portal-backend    gnome-snapshot Depends on xdg-desktop-portal-gnome | xdg-desktop-portal-backend; the Khoj
#                          session's backends are xdg-desktop-portal-wlr and khoj-shell (desktop/), so not GNOME's
#                          (and its xdg-desktop-portal-gtk)
#   khoj-no-gvfs-backends  nautilus Depends on gvfs-backends (network shares, phones, online accounts); Files keeps
#                          USB drives and Trash from gvfs-daemons
STAND=/tmp/stand-ins
stand_in() { # <name> <description> <control lines...>: an empty package in $CACHE/<name>_1_all.deb
  local n=$1 desc=$2 d=$STAND/$1
  shift 2
  rm -rf "$d" && mkdir -p "$d/DEBIAN" "$d/usr/share/doc/$n"
  {
    printf 'Package: %s\nVersion: 1\nArchitecture: all\nSection: misc\nPriority: optional\n' "$n"
    printf 'Maintainer: Khoj OS core-apps <noreply@khoj-os.invalid>\n'
    printf '%s\n' "$@"
    printf 'Description: %s\n' "$desc"
  } > "$d/DEBIAN/control"
  printf 'An empty stand-in from Khoj OS core-apps (core-apps/ci/trixie-prebuild.sh).\n' > "$d/usr/share/doc/$n/README"
  dpkg-deb --root-owner-group -Zxz -b "$d" "$CACHE/${n}_1_all.deb" > /dev/null
}
stand_ins() {
  local gv
  gv=$(apt-cache policy gvfs-backends | awk '$1 == "Candidate:" {print $2}')
  [ -n "$gv" ] || { echo "no gvfs-backends candidate" >&2; return 1; }
  stand_in khoj-portal-backend "stand-in for xdg-desktop-portal-gnome (Khoj OS)" \
    "Provides: xdg-desktop-portal-backend" "Conflicts: xdg-desktop-portal-gnome, xdg-desktop-portal-gtk" || return 1
  stand_in khoj-no-gvfs-backends "stand-in for gvfs-backends (Khoj OS: no network shares)" \
    "Provides: gvfs-backends (= $gv)" "Conflicts: gvfs-backends" "Replaces: gvfs-backends" || return 1
  echo "stand-ins: khoj-portal-backend, khoj-no-gvfs-backends (gvfs-backends $gv)"
}
# apt takes the stand-ins as files; the other names from the mirror.
apt_args=()
for p in "${pkgs[@]}"; do
  case $p in khoj-*) apt_args+=("$CACHE/${p}_1_all.deb") ;; *) apt_args+=("$p") ;; esac
done
empty=$(mktemp -d)
touch "$empty/status"
apt_closure() {
  apt-get -o Dir::State::status="$empty/status" -o Dir::Cache::archives="$CACHE" \
    install -y --no-install-recommends "$@"
}
inst_list() {   # "Inst pkg (ver ... [arch])" lines of a simulated install from nothing -> "pkg ver arch"
  # apt may append " [other packages]" (the ones it breaks for a moment) after the closing parenthesis.
  sed -n 's/^Inst \([^ ]*\) (\([^ ]*\) .*\[\([a-z0-9]*\)\]).*$/\1 \2 \3/p'
}

debs() {
  apt-get install -y -qq --no-install-recommends apt-utils dpkg-dev ca-certificates python3 >/dev/null || return 1
  stand_ins || return 1
  apt_closure -qq --download-only "${apt_args[@]}" >/dev/null || return 1
  apt_closure --simulate "${apt_args[@]}" > /tmp/simulate
  inst_list < /tmp/simulate > /tmp/closure
  [ "$(grep -c '^Inst ' /tmp/simulate)" = "$(wc -l < /tmp/closure)" ] ||
    { echo "closure: some Inst lines were not understood" >&2; grep '^Inst ' /tmp/simulate | head >&2; return 1; }
  while read -r p v a; do
    cp "$CACHE/${p}_${v/:/%3a}_${a}.deb" "$OUT/" || { echo "missing ${p}_${v}_${a}.deb" >&2; return 1; }
  done < /tmp/closure
  (cd "$OUT" &&
    apt-ftparchive packages . > Packages &&
    apt-ftparchive release . > Release &&
    { printf 'package\tversion\tsha256\n'
      for d in *.deb; do
        printf '%s\t%s\t%s\n' "$(dpkg-deb -f "$d" Package)" "$(dpkg-deb -f "$d" Version)" "$(sha256sum "$d" | cut -d' ' -f1)"
      done; } > manifest.tsv) || return 1
  echo "debs: $(find "$OUT" -name '*.deb' | wc -l) packages, $(du -sh "$OUT" | cut -f1)"
  # The repository by itself must install packages.txt from nothing, as the image's hook installs it: a package the
  # closure left out (libheif1 without its libheif-plugin-* Depends, as before 3395c544) fails here, not in an image.
  local lists=/tmp/local-lists
  rm -rf "$lists" && mkdir -p "$lists/partial"
  printf 'deb [trusted=yes] file:%s ./\n' "$OUT" > /tmp/local.list
  local only=(-o Dir::Etc::SourceList=/tmp/local.list -o Dir::Etc::SourceParts=/nonexistent -o Dir::State::Lists="$lists"
              -o Dir::State::status="$empty/status" -o Acquire::Languages=none)
  apt-get -qq "${only[@]}" update || return 1
  apt-get "${only[@]}" --simulate install --no-install-recommends "${pkgs[@]}" > /tmp/local-simulate 2>&1 ||
    { echo "the local repository cannot install packages.txt by itself:" >&2; tail -20 /tmp/local-simulate >&2; return 1; }
  for p in libheif1 libheif-plugin-dav1d libheif-plugin-libde265; do
    grep -q "^Inst $p " /tmp/local-simulate || { echo "the local repository does not install $p" >&2; return 1; }
  done
  for p in xdg-desktop-portal-gnome xdg-desktop-portal-gtk gvfs-backends; do   # kept out (the stand-ins)
    ! grep -q "^Inst $p " /tmp/local-simulate || { echo "the core apps would install $p" >&2; return 1; }
  done
  echo "debs: the repository installs packages.txt by itself ($(grep -c '^Inst ' /tmp/local-simulate) packages)"
  # Which packages bring a portal (Khoj OS wants none: khoj-shell answers the Settings portal itself)
  awk '$1 == "Package:" {p = $2} $1 == "Depends:" && /xdg-desktop-portal/ {print "portal wanted by " p ": " $0}' \
    "$OUT/Packages" || true
}
if debs; then echo "DEBS=ok"; else rm -f "${OUT:?}"/*; echo "DEBS=failed"; fi

desktop_files() {
  local x=/tmp/apps-x
  rm -rf "$x" && mkdir -p "$x"
  for p in nautilus gnome-calculator gnome-text-editor papers loupe gnome-snapshot showtime amberol; do
    for d in "$OUT/${p}"_*.deb; do dpkg-deb -x "$d" "$x" || return 1; done
  done
  ls "$x/usr/share/applications/"
  python3 -I /core/apps/gen-desktop.py /core/apps/core-apps.json "$x/usr/share/applications" /core/dist/applications
}
if [ -s "$OUT/Packages" ] && desktop_files; then echo "DESKTOP_FILES=ok"; else echo "DESKTOP_FILES=failed"; fi

# What each app costs on disk: its packages that neither the desktop session nor the shared runtime brings,
# by Installed-Size (KiB). "shared" is everything packages.txt adds that is not one of the apps' own closures.
sizes() {
  [ -s /core/.work/desktop-manifest.tsv ] || { echo "sizes: no desktop manifest, skipped"; return 0; }
  cut -f1 /core/.work/desktop-manifest.tsv | tail -n +2 | sort -u > /tmp/base
  isize() { awk -v p="$1" '$1 == "Package:" {cur = $2} $1 == "Installed-Size:" && cur == p {print $2; exit}' "$OUT/Packages"; }
  sum_new() {   # packages (stdin, "pkg ver arch") not in /tmp/base -> total KiB, and adds them to /tmp/base
    local t=0 n
    while read -r p _ _; do
      grep -qx "$p" /tmp/base && continue
      n=$(isize "$p"); t=$((t + ${n:-0})); echo "$p" >> /tmp/base
    done
    sort -u -o /tmp/base /tmp/base
    echo "$t"
  }
  {
    printf 'app\tpackages\tadded_mib\n'
    runtime=(gsettings-desktop-schemas dconf-gsettings-backend dconf-service xdg-user-dirs
             pipewire wireplumber fonts-noto-core fonts-noto-ui-core fonts-noto-mono
             adwaita-icon-theme libadwaita-1-0 glycin-loaders)
    k=$(apt_closure --simulate "${runtime[@]}" | inst_list | sum_new)
    printf 'shared runtime (libadwaita, PipeWire, Noto)\t%s\t%s\n' "${runtime[*]}" "$((k / 1024))"
    k=$(apt_closure --simulate gstreamer1.0-plugins-good gstreamer1.0-plugins-bad gstreamer1.0-libav \
          gstreamer1.0-gtk4 gstreamer1.0-gl gstreamer1.0-pipewire | inst_list | sum_new)
    printf 'shared media (GStreamer, VA-API decode)\tgstreamer1.0-*\t%s\n' "$((k / 1024))"
    for a in "Files:nautilus" "Calculator:gnome-calculator" "Notes:gnome-text-editor" "Documents:papers" \
             "Photos:loupe" "Camera:gnome-snapshot gstreamer1.0-libcamera" "Videos:showtime" "Music:amberol" \
             "Screenshot:grim slurp wl-clipboard" "Settings:bluez wtype libjson-glib-1.0-0 librsvg2-2 libgtk-4-media-gstreamer"; do
      name=${a%%:*}; read -r -a ps <<< "${a#*:}"
      # with the stand-ins, as in the image (Files without gvfs-backends, Camera without GNOME's portal)
      k=$(apt_closure --simulate "${ps[@]}" "$CACHE"/khoj-*_1_all.deb | inst_list | sum_new)
      printf '%s\t%s\t%s\n' "$name" "${ps[*]}" "$((k / 1024))"
    done
  } > /core/dist/sizes.tsv
  cat /core/dist/sizes.tsv
}
sizes || echo "sizes: failed (not fatal)"
[ -z "${OWNER:-}" ] || chown -R "$OWNER" /core/dist /core/bin /core/.work
