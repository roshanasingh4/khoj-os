#!/usr/bin/env bash
# Installs khoj-lab (lab mode, power-cut resilience, recovery) into the image root ($ROOTDIR). Run by the image
# build (scripts/run-component-hooks.sh) after lab/ci-prebuild.sh. Writes only under $ROOTDIR/usr.
#   files/usr/...              scripts, units, keep lists, udev/tmpfiles/sysusers/sysctl snippets
#   i18n/<lang>.json           the texts of lab's system notices (to /usr/share/khoj-lab/i18n)
#   bin/khoj-lab-pincheck      the offline PIN check for Khoj recovery (prebuild, from pincheck/)
#   debs/*.deb (prebuild)      Network UPS Tools, zstd and gpgv from Debian trixie, unpacked into /usr (only the
#                              packages the image does not have yet; no maintainer scripts, no /etc, no /var)
# Lab mode is off by default; the release image behaves as before until a school turns it on.
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
U=$ROOTDIR/usr/lib/systemd/system

# 1. Files, root-owned.
(cd "$HERE/files" && find usr -type d) | while read -r d; do install -d -m 0755 "$ROOTDIR/$d"; done
# Executables are the files that start with "#!" (whatever mode git checked them out with); the rest are 0644.
(cd "$HERE/files" && find usr -type f) | while read -r f; do
  if [ "$(head -c 2 "$HERE/files/$f")" = '#!' ]; then m=0755; else m=0644; fi
  install -m "$m" -o root -g root "$HERE/files/$f" "$ROOTDIR/$f"
done
install -d -m 0755 "$ROOTDIR/usr/lib/khoj-lab/home-template"
# The notice texts (i18n/<lang>.json, read by notify in common.sh).
install -d -m 0755 "$ROOTDIR/usr/share/khoj-lab/i18n"
install -m 0644 -o root -g root "$HERE"/i18n/*.json "$ROOTDIR/usr/share/khoj-lab/i18n/"
# The offline PIN check (pincheck/, built by the prebuild). Without it Khoj recovery checks the PIN only through
# khoj-policyd and, if that cannot answer, offers only a signed re-image.
if [ -x "$HERE/bin/khoj-lab-pincheck" ]; then
  install -m 0755 -o root -g root "$HERE/bin/khoj-lab-pincheck" "$ROOTDIR/usr/lib/khoj-lab/khoj-lab-pincheck"
else
  echo "lab: no bin/khoj-lab-pincheck (run lab/ci-prebuild.sh with Go); recovery has no offline PIN check" >&2
  if [ -n "${KHOJ_STRICT:-}" ] && [ "${KHOJ_STRICT}" != 0 ]; then exit 1; fi
fi

# 2. Enable the units without touching /etc: wants links in /usr, plus a preset.
want() { # target unit...
  local t=$1; shift
  install -d -m 0755 "$U/$t.wants"
  for u in "$@"; do ln -sf "../$u" "$U/$t.wants/$u"; done
}
want sysinit.target khoj-lab-factory-reset.service khoj-lab-etc.service
want multi-user.target khoj-lab-boot.service khoj-lab-grub.service khoj-lab-grub.path khoj-lab-fs.service khoj-ups.service
want timers.target khoj-lab-hub-sync.timer
want khoj-recovery.target khoj-lab-grub.service
install -D -m 0644 /dev/stdin "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-lab.preset" <<'EOF'
enable khoj-lab-factory-reset.service
enable khoj-lab-etc.service
enable khoj-lab-boot.service
enable khoj-lab-grub.service
enable khoj-lab-grub.path
enable khoj-lab-fs.service
enable khoj-ups.service
enable khoj-lab-hub-sync.timer
EOF

# 3. Network UPS Tools, zstd and gpgv from the prebuild (verified Debian packages). gpgv checks the Khoj OS signature
# of a re-image (reimage, verify_signed in common.sh); the base image does not have it.
skip_debs() {
  echo "lab: $1; installing without Network UPS Tools" >&2
  if [ -n "${KHOJ_STRICT:-}" ] && [ "${KHOJ_STRICT}" != 0 ]; then exit 1; fi
}
status=$ROOTDIR/var/lib/dpkg/status
installed() { # package
  awk -v p="$1" '$0 == "Package: " p { f = 1; next } /^Package: / { f = 0 } f && /^Status: .* installed$/ { ok = 1 } END { exit !ok }' "$status"
}
shopt -s nullglob
debs=("$HERE"/debs/*.deb)
if [ ${#debs[@]} = 0 ]; then
  skip_debs "no lab/debs (run lab/ci-prebuild.sh first)"
elif [ ! -f "$status" ]; then
  skip_debs "no dpkg status in the image"
else
  tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
  manifest=$ROOTDIR/usr/share/khoj-lab/debs.txt
  install -d -m 0755 "$(dirname "$manifest")"; : > "$manifest"
  for deb in "${debs[@]}"; do
    pkg=$(dpkg-deb -f "$deb" Package); ver=$(dpkg-deb -f "$deb" Version)
    if installed "$pkg"; then echo "lab: $pkg is in the image already"; continue; fi
    rm -rf "$tmp/x"; mkdir "$tmp/x"
    dpkg-deb -x "$deb" "$tmp/x"
    # Only programs, libraries, udev rules and data: no units, tmpfiles or users from the package (khoj-lab has
    # its own), no docs, nothing outside /usr.
    rm -rf "$tmp/x"/{etc,var,run} "$tmp/x"/usr/share/{doc,man,lintian,bug} \
      "$tmp/x"/{usr/,}lib/systemd "$tmp/x"/{usr/,}lib/tmpfiles.d "$tmp/x"/{usr/,}lib/sysusers.d
    for d in usr lib lib64 bin sbin; do
      [ -d "$tmp/x/$d" ] || continue
      dest=$ROOTDIR/usr/${d#usr}; dest=${dest%/}
      install -d "$dest"
      cp -an "$tmp/x/$d/." "$dest/"
    done
    echo "$pkg $ver" >> "$manifest"
    echo "lab: unpacked $pkg $ver"
  done
  # Where the NUT programs ended up (Debian keeps drivers in /usr/lib/nut).
  paths=$ROOTDIR/usr/lib/khoj-lab/nut/paths
  install -d -m 0755 "$(dirname "$paths")"; : > "$paths.new"
  for n in usbhid-ups nutdrv_qx blazer_usb dummy-ups upsd upsmon upsc upsdrvctl; do
    p=$(find "$ROOTDIR/usr/sbin" "$ROOTDIR/usr/bin" "$ROOTDIR/usr/lib/nut" -name "$n" \( -type f -o -type l \) 2>/dev/null | sort | head -1)
    [ -n "$p" ] && echo "$n=${p#"$ROOTDIR"}" >> "$paths.new"
  done
  if [ ! -x "$ROOTDIR/usr/bin/gpgv" ]; then
    echo "lab: gpgv is not in the image: re-image from a USB stick will refuse every image" >&2
    if [ -n "${KHOJ_STRICT:-}" ] && [ "${KHOJ_STRICT}" != 0 ]; then exit 1; fi
  fi
  if grep -q '^upsmon=' "$paths.new" && grep -q '^upsd=' "$paths.new" && grep -q '^usbhid-ups=' "$paths.new"; then
    mv "$paths.new" "$paths"; sed 's/^/lab: nut /' "$paths"
  else
    rm -f "$paths.new"; skip_debs "NUT programs not found in the packages"
  fi
fi
echo "lab: khoj-lab installed (lab mode off by default)"
