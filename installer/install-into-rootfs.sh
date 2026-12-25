#!/usr/bin/env bash
# Install the Khoj OS installer into the image root ($ROOTDIR). Runs during the image build, after
# installer/ci-prebuild.sh. Writes only under $ROOTDIR/usr. Nothing here runs on an installed computer: the units
# are only activated on the live USB stick (installer/ci/live-finish.sh), outside the OSTree commit.
set -euo pipefail
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
INS=$(cd "$(dirname "$0")" && pwd)

if [ ! -x "$INS/bin/khoj-installer" ]; then
  if command -v go >/dev/null; then
    (cd "$INS" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o bin/khoj-installer .)
  else
    echo "installer/bin/khoj-installer is missing: run installer/ci-prebuild.sh first" >&2; exit 1
  fi
fi

LIB=$ROOTDIR/usr/lib/khoj-os/installer
install -Dm755 "$INS/bin/khoj-installer" "$LIB/khoj-installer"
install -Dm755 "$INS/sbin/khoj-live-overlay" "$LIB/khoj-live-overlay"
# The image's own GRUB script, unchanged: the installer runs it against the new disk, as the image build does.
install -Dm755 "$INS/../scripts/install-bootloader.sh" "$LIB/install-bootloader.sh"
# And secureboot/'s ESP script, which the installer runs after it (docs/contracts.md, Secure Boot).
if [ -f "$INS/../secureboot/install-esp.sh" ]; then
  install -Dm755 "$INS/../secureboot/install-esp.sh" "$LIB/install-esp.sh"
fi
# The units are NOT installed where systemd loads them (security review N1): they sit in /usr/share as plain files,
# and only the live stick's build (installer/ci/live-finish.sh) activates them, in the stick's own deployment /etc,
# which is not part of the OSTree commit. So an installed computer has no installer service at all.
SHARE=$ROOTDIR/usr/share/khoj-os/installer/units
install -Dm644 "$INS/systemd/khoj-installer.service" "$SHARE/khoj-installer.service"
install -Dm644 "$INS/systemd/khoj-live-overlay.service" "$SHARE/khoj-live-overlay.service"
install -Dm644 "$INS/systemd/khoj-kiosk.service.d/50-khoj-live.conf" "$SHARE/khoj-kiosk.service.d/50-khoj-live.conf"
install -Dm644 "$INS/systemd/khoj-session-pick.service.d/50-khoj-live.conf" "$SHARE/khoj-session-pick.service.d/50-khoj-live.conf"
echo "khoj-installer installed ($(du -h "$LIB/khoj-installer" | cut -f1))"
