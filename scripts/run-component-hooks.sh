#!/bin/sh
# Runs on the build host (inside the debos machine) with ROOTDIR set to the image root, before the OSTree commit.
# Every component folder that has install-into-rootfs.sh gets to copy its files in (see docs/contracts.md).
# Folders that do not exist yet are simply skipped.
set -eu
cd "$RECIPEDIR/.."
export ROOTDIR
found=0
for s in */install-into-rootfs.sh; do
  [ -f "$s" ] || continue
  found=1
  echo "== component hook: $s"
  ( cd "$(dirname "$s")" && bash -eu ./install-into-rootfs.sh )
done
[ $found = 1 ] || echo "no component hooks found"

# The finished root must not hold packages Khoj OS keeps out (core-apps' stand-ins meet the Depends on them, df7c6dc):
# GNOME's and GTK's portal backends (the session's are xdg-desktop-portal-wlr and khoj-shell) and gvfs-backends
# (network shares, phones, online accounts). Checked after every hook, test hooks included, so none brings them back.
bad=
for p in xdg-desktop-portal-gnome xdg-desktop-portal-gtk gvfs-backends; do
  st=$(dpkg-query --admindir="$ROOTDIR/var/lib/dpkg" -W -f='${db:Status-Status}' "$p" 2>/dev/null || true)
  if [ "$st" = installed ] || [ "$st" = unpacked ] || [ "$st" = half-configured ]; then bad="$bad $p"; fi
done
if [ -n "$bad" ]; then
  echo "error: the image holds packages Khoj OS keeps out:$bad" >&2
  # shellcheck disable=SC2086 # one argument per package name
  dpkg-query --admindir="$ROOTDIR/var/lib/dpkg" -W -f='${Package} ${Version} ${db:Status-Status}\n' $bad >&2 || true
  exit 1
fi
echo "kept out: xdg-desktop-portal-gnome, xdg-desktop-portal-gtk, gvfs-backends"

# No private key ships in the image: a key made at build time (ssl-cert's snakeoil pair, made when a hook installs
# it) would be the same on every computer. khoj-ssl-cert.service makes each computer's own on first boot.
rm -f "$ROOTDIR/etc/ssl/private/ssl-cert-snakeoil.key" "$ROOTDIR/etc/ssl/certs/ssl-cert-snakeoil.pem"
find "$ROOTDIR/etc/ssl/certs" -maxdepth 1 -type l -lname '*ssl-cert-snakeoil*' -delete 2>/dev/null || true
keys=$(find "$ROOTDIR/etc/ssl/private" -name '*.key' 2>/dev/null | sed "s#^$ROOTDIR##")
if [ -n "$keys" ]; then
  echo "error: the image holds private keys (they would be the same on every computer):" >&2
  echo "$keys" >&2
  exit 1
fi
echo "no private keys in /etc/ssl/private"
