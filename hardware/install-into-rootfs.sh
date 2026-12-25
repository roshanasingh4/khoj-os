#!/bin/sh
# Installs hardware support into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh (hardware/out/).
#   packages   the Debian packages in packages.txt (firmware, microcode, Wi-Fi supplicant, audio UCM, VA-API
#              drivers, CUPS and scanning) with apt, from the local repository in out/debs (offline). Their own
#              files land where Debian puts them, as for rootfs.yaml.
#   tools      /usr/bin/khoj-hwreport, the anonymised hardware report testers run on real PCs, and
#              khoj-hwreport-summary.service (/run/khoj/hwreport-summary.json at boot, for khoj-beta)
#   CI check   /usr/lib/khoj-os/hardware/khoj-hwcheck and khoj-hwcheck.service: prints device checks to the serial
#              console, only in a VM whose QEMU passes -fw_cfg name=opt/khoj/hwcheck (never on a real PC)
#   initramfs  /usr/lib/dracut/dracut.conf.d/90-khoj-hardware.conf (keeps the large GPU firmware out of it)
#   /var       /usr/lib/tmpfiles.d/khoj-hardware.conf (CUPS spool and cache folders; /var is empty in the tree)
#   docs       /usr/share/doc/khoj-os-hardware/{LICENSES.md,TARGETS.md,packages.tsv}
# Without prebuild outputs the packages are skipped with a warning, so the image still builds; KHOJ_STRICT=1 makes
# that fatal. ROOTDIR=/ installs into the running system (CI containers).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=$HERE/out
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/hardware
UNITS=$R/usr/lib/systemd/system
DOC=$R/usr/share/doc/khoj-os-hardware
export DEBIAN_FRONTEND=noninteractive

strict() { [ -n "${KHOJ_STRICT:-}" ] && [ "${KHOJ_STRICT:-}" != 0 ]; }
skip() {
  echo "hardware: $1; not installed" >&2
  if strict; then exit 1; fi
}

# ---------------------------------------------------------------- run commands in the image
MOUNTED=""
cleanup() {
  for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
  if [ -f "$R/usr/sbin/policy-rc.d" ] && grep -q khoj-hardware "$R/usr/sbin/policy-rc.d"; then
    rm -f "$R/usr/sbin/policy-rc.d"
  fi
  rm -rf "$R/tmp/khoj-hardware-repo"
}
trap cleanup EXIT INT TERM
if [ -z "$R" ]; then
  inroot() { "$@"; }
else
  for d in proc sys dev dev/pts; do
    if [ -d "/$d" ] && [ -d "$R/$d" ] && ! mountpoint -q "$R/$d"; then
      mount --bind "/$d" "$R/$d" && MOUNTED="$R/$d $MOUNTED"
    fi
  done
  inroot() { chroot "$R" "$@"; }
fi
# No services start inside the build (also with ROOTDIR=/ in a container).
if [ -d "$R/usr/sbin" ] && [ ! -e "$R/usr/sbin/policy-rc.d" ]; then
  printf '#!/bin/sh\n# khoj-hardware: temporary, removed after the install\nexit 101\n' > "$R/usr/sbin/policy-rc.d"
  chmod 0755 "$R/usr/sbin/policy-rc.d"
fi

# ---------------------------------------------------------------- packages
if [ ! -s "$OUT/debs/Packages" ]; then
  skip "no packages in hardware/out/debs (run hardware/ci-prebuild.sh first)"
else
  echo "== hardware: Debian packages from the local repository"
  REPO=/tmp/khoj-hardware-repo
  rm -rf "$R$REPO" && mkdir -p "$R$REPO/debs" "$R$REPO/lists/partial" "$R$REPO/archives/partial"
  cp "$OUT"/debs/*.deb "$OUT/debs/Packages" "$OUT/debs/Release" "$R$REPO/debs/"
  printf 'deb [trusted=yes] file:%s/debs ./\n' "$REPO" > "$R$REPO/sources.list"
  APT_OPTS="-o Dir::Etc::SourceList=$REPO/sources.list -o Dir::Etc::SourceParts=/nonexistent
 -o Dir::State::Lists=$REPO/lists -o Dir::Cache::Archives=$REPO/archives -o Dir::Cache::pkgcache=
 -o Dir::Cache::srcpkgcache= -o APT::Get::List-Cleanup=0 -o Acquire::Languages=none"
  pkgs=$(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' "$HERE/packages.txt" | tr '\n' ' ')
  # shellcheck disable=SC2086 # word splitting of the option and package lists is intended
  inroot apt-get -q $APT_OPTS update
  # shellcheck disable=SC2086
  inroot apt-get -q -y $APT_OPTS install --no-install-recommends $pkgs
  rm -rf "$R$REPO"
  if [ -n "$R" ]; then
    rm -rf "$R"/var/cache/apt/*.bin "$R"/var/lib/apt/lists/*
  fi
  # cups-browsed must never come in (it listened on UDP 631 for anyone on the network).
  # shellcheck disable=SC2016 # ${Status} is a dpkg-query field, not a shell variable
  if inroot dpkg-query -W -f '${Status}\n' cups-browsed 2>/dev/null | grep -q 'install ok installed'; then
    echo "hardware: cups-browsed is installed; it must not be" >&2; exit 1
  fi
  # Spot checks: one firmware file or folder per family (Debian may ship them compressed later).
  missing=""
  for f in rtl_nic rtw88 rtlwifi iwlwifi-7265D-29.ucode ath10k ath9k_htc brcm intel/sof i915 amdgpu \
           mediatek intel-ucode amd-ucode regulatory.db; do
    found=no
    for c in "$R/usr/lib/firmware/$f" "$R/usr/lib/firmware/$f".*; do [ -e "$c" ] && found=yes; done
    [ $found = yes ] || missing="$missing $f"
  done
  if [ -n "$missing" ]; then
    echo "hardware: firmware missing after the install:$missing" >&2
    if strict; then exit 1; fi
  fi
  # Every listed package must be installed.
  for p in $pkgs; do
    # shellcheck disable=SC2016
    inroot dpkg-query -W -f '${Status}\n' "$p" 2>/dev/null | grep -q 'install ok installed' ||
      { echo "hardware: package $p is not installed" >&2; exit 1; }
  done
  # Off by default: smartd (smartmontools) and the NUT monitor (nut-client) start nothing until a component asks.
  # Their postinst scripts enabled them; this removes those links (and masks nothing, so a component can enable them).
  for u in smartmontools.service smartd.service nut-monitor.service nut-client.service nut.target; do
    inroot systemctl disable "$u" >/dev/null 2>&1 || true
  done
  for u in smartmontools.service smartd.service nut-monitor.service nut-client.service; do
    if inroot systemctl is-enabled "$u" 2>/dev/null | grep -qx enabled; then
      echo "hardware: $u is still enabled" >&2; exit 1
    fi
  done
  # Printing, mDNS and disks start on first use, not beside the kiosk at every boot (docs/review-notes.md,
  # Performance: udisks2 alone took 2.1 s of a 2-core PC's boot):
  #   cupsd        cups.socket (/run/cups/cups.sock, what the print dialogs and lpstat use), cups.path, and
  #                printer.target, which udev pulls in when a USB printer is plugged in (ipp-usb has its own udev rule);
  #   avahi-daemon avahi-daemon.socket (nss-mdns) and D-Bus (avahi-browse, CUPS looking for driverless printers);
  #   udisksd      D-Bus only (org.freedesktop.UDisks2: Files and the session mount USB sticks through it).
  # `systemctl disable` also disables the units in each [Install] Also=, so the sockets and the path are enabled
  # again after it.
  inroot systemctl disable cups.service avahi-daemon.service udisks2.service >/dev/null 2>&1 || true
  for u in cups.socket cups.path avahi-daemon.socket; do
    if [ -e "$UNITS/$u" ]; then inroot systemctl enable "$u"; fi
  done
  install -d -m 0755 "$UNITS/printer.target.wants"
  ln -sf ../cups.service "$UNITS/printer.target.wants/cups.service"
  # D-Bus starts avahi by this alias (SystemdService= in its D-Bus service file); only `enable` made it.
  if [ -e "$UNITS/avahi-daemon.service" ]; then
    ln -sf avahi-daemon.service "$UNITS/dbus-org.freedesktop.Avahi.service"
  fi
  for u in cups.service avahi-daemon.service udisks2.service; do
    for t in multi-user graphical; do
      for d in "$R/etc/systemd/system" "$UNITS"; do
        if [ -e "$d/$t.target.wants/$u" ]; then echo "hardware: $u still starts at boot ($d)" >&2; exit 1; fi
      done
    done
  done
  ls "$R"/usr/lib/*/dri/*_drv_video.so 2>/dev/null || echo "hardware: no VA-API drivers found" >&2
  du -sh "$R/usr/lib/firmware" 2>/dev/null || true
fi

# ---------------------------------------------------------------- Khoj files
echo "== hardware: khoj-hwreport, the CI device check, initramfs and tmpfiles settings"
install -d -m 0755 "$R/usr/bin" "$LIB" "$UNITS/graphical.target.wants" "$R/usr/lib/dracut/dracut.conf.d" \
  "$R/usr/lib/tmpfiles.d" "$DOC"
install -m 0755 "$HERE/khoj-hwreport" "$R/usr/bin/khoj-hwreport"
install -m 0755 "$HERE/ci/khoj-hwcheck" "$LIB/khoj-hwcheck"
install -m 0644 "$HERE/systemd/khoj-hwcheck.service" "$UNITS/khoj-hwcheck.service"
install -m 0644 "$HERE/systemd/khoj-hwreport-summary.service" "$UNITS/khoj-hwreport-summary.service"
install -d -m 0755 "$UNITS/multi-user.target.wants"
ln -sf ../khoj-hwreport-summary.service "$UNITS/multi-user.target.wants/khoj-hwreport-summary.service"
ln -sf ../khoj-hwcheck.service "$UNITS/graphical.target.wants/khoj-hwcheck.service"
install -m 0644 "$HERE/dracut/90-khoj-hardware.conf" "$R/usr/lib/dracut/dracut.conf.d/90-khoj-hardware.conf"
install -m 0644 "$HERE/tmpfiles/khoj-hardware.conf" "$R/usr/lib/tmpfiles.d/khoj-hardware.conf"
install -m 0644 "$HERE/LICENSES.md" "$HERE/TARGETS.md" "$DOC/"
[ ! -f "$OUT/debs/manifest.tsv" ] || install -m 0644 "$OUT/debs/manifest.tsv" "$DOC/packages.tsv"
echo "hardware: done"
