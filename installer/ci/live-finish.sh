#!/bin/sh
# Last step of the live USB build (installer/live.yaml), after the image's install-bootloader.sh: point the stick's
# GRUB at its own root (label khoj-live) and name the entry. That includes the Secure Boot stubs on the ESP
# (secureboot/install-esp.sh), when the image has them. Then activate the installer, on the stick only.
# Runs on the build host; $IMAGEMNTDIR is the stick's root.
set -eux
CFG="$IMAGEMNTDIR/boot/grub/grub.cfg"
sed -i -e 's/--label khoj-root/--label khoj-live/' \
       -e "s/^menuentry '[^']*'/menuentry 'Try or install Khoj OS'/" "$CFG"
grep -q -- '--label khoj-live' "$CFG"
grep -q 'khoj\.live' "$CFG"
for stub in "$IMAGEMNTDIR/boot/efi/EFI/debian/grub.cfg" "$IMAGEMNTDIR/boot/efi/EFI/BOOT/grub.cfg"; do
  [ -f "$stub" ] || continue
  sed -i 's/--label khoj-root/--label khoj-live/' "$stub"
  cat "$stub"
done
if grep -rqs -- '--label khoj-root' "$CFG" "$IMAGEMNTDIR/boot/efi/EFI"; then
  echo "live-finish: something on the stick still looks for khoj-root" >&2; exit 1
fi
cat "$CFG"

# Activate the installer units in the stick's own deployment /etc (security review N1). /etc of a deployment is not
# in the OSTree commit, and the installer deploys a fresh /etc from the commit, so installed computers never get them.
DEP=; for d in "$IMAGEMNTDIR"/ostree/deploy/khoj/deploy/*.0; do [ -d "$d" ] && DEP=$d && break; done
[ -n "$DEP" ]
U=$DEP/usr/share/khoj-os/installer/units
E=$DEP/etc/systemd/system
test -f "$U/khoj-installer.service"
mkdir -p "$E/multi-user.target.wants" "$E/local-fs.target.wants" "$E/khoj-kiosk.service.d"
cp "$U/khoj-installer.service" "$U/khoj-live-overlay.service" "$E/"
cp "$U/khoj-kiosk.service.d/50-khoj-live.conf" "$E/khoj-kiosk.service.d/"
# No first-boot setup on the stick: the kiosk shows the installer (setup runs on the installed PC).
mkdir -p "$E/khoj-session-pick.service.d"
cp "$U/khoj-session-pick.service.d/50-khoj-live.conf" "$E/khoj-session-pick.service.d/"
ln -sf /dev/null "$E/khoj-desktop-setup.service"
ln -sf ../khoj-installer.service "$E/multi-user.target.wants/khoj-installer.service"
ln -sf ../khoj-live-overlay.service "$E/local-fs.target.wants/khoj-live-overlay.service"
find "$E" -name 'khoj-installer*' -o -name 'khoj-live*' -o -name '50-khoj-live.conf'
