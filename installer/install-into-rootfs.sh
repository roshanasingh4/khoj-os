#!/usr/bin/env bash
# Install the Khoj OS installer into the image root ($ROOTDIR). Runs during the image build, after
# installer/ci-prebuild.sh. Writes only under $ROOTDIR/usr. Everything here stays dormant unless the kernel command
# line has khoj.live (the live USB stick, built by installer/ci/live-recipe.sh), so an installed PC is unchanged.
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
UNITS=$ROOTDIR/usr/lib/systemd/system
install -Dm755 "$INS/bin/khoj-installer" "$LIB/khoj-installer"
install -Dm755 "$INS/sbin/khoj-live-overlay" "$LIB/khoj-live-overlay"
# The image's own GRUB script, unchanged: the installer runs it against the new disk, as the image build does.
install -Dm755 "$INS/../scripts/install-bootloader.sh" "$LIB/install-bootloader.sh"
# And secureboot/'s ESP script, which the installer runs after it (docs/contracts.md, Secure Boot).
if [ -f "$INS/../secureboot/install-esp.sh" ]; then
  install -Dm755 "$INS/../secureboot/install-esp.sh" "$LIB/install-esp.sh"
fi
install -Dm644 "$INS/systemd/khoj-installer.service" "$UNITS/khoj-installer.service"
install -Dm644 "$INS/systemd/khoj-live-overlay.service" "$UNITS/khoj-live-overlay.service"
install -Dm644 "$INS/systemd/khoj-kiosk.service.d/50-khoj-live.conf" "$UNITS/khoj-kiosk.service.d/50-khoj-live.conf"

# Enabled without touching /etc (wants links in /usr, plus presets). Both units skip themselves without khoj.live.
mkdir -p "$UNITS/multi-user.target.wants" "$UNITS/local-fs.target.wants"
ln -sf ../khoj-installer.service "$UNITS/multi-user.target.wants/khoj-installer.service"
ln -sf ../khoj-live-overlay.service "$UNITS/local-fs.target.wants/khoj-live-overlay.service"
install -Dm644 /dev/stdin "$ROOTDIR/usr/lib/systemd/system-preset/80-khoj-installer.preset" <<'PRESET'
enable khoj-installer.service
enable khoj-live-overlay.service
PRESET
echo "khoj-installer installed ($(du -h "$LIB/khoj-installer" | cut -f1))"
