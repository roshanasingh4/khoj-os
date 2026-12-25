#!/bin/sh
# CI only, inside a privileged debian:trixie container: make a minimal trixie tree like the image's, then run this
# component's install-into-rootfs.sh on it. LibreOffice goes in the way the image gets it: the office package list from
# recipes/rootfs.yaml.
#   image-rootfs.sh <repo> <rootdir>
set -eu
REPO=$1 R=$2
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends mmdebstrap ca-certificates systemd >/dev/null
rm -rf "$R"
# The packages of the "LibreOffice (apps/skills-typing office tasks)" apt action in recipes/rootfs.yaml.
office=$(sed -n '/description: LibreOffice (apps\/skills-typing/,/{{- end }}/s/^ *- \([a-z0-9.+-]*\)$/\1/p' \
  "$REPO/recipes/rootfs.yaml" | paste -sd, -)
case $office in *libreoffice-writer*) ;; *) echo "no office package list in recipes/rootfs.yaml" >&2; exit 1 ;; esac
echo "office packages: $office"
mmdebstrap --quiet --variant=minbase --aptopt='APT::Install-Recommends "false"' --include="ca-certificates,$office" \
  trixie "$R" http://deb.debian.org/debian
# The image has systemd-resolved: /etc/resolv.conf is a link that points nowhere at build time. Same here.
ln -sf ../run/systemd/resolve/stub-resolv.conf "$R/etc/resolv.conf"
cd "$REPO/apps/skills-typing"
ROOTDIR=$R KHOJ_STRICT=1 sh -eu ./install-into-rootfs.sh
test -x "$R/usr/lib/libreoffice/program/soffice"
test -x "$R/usr/lib/khoj-os/skills/khoj-skills"
test -f "$R/usr/share/applications/khoj-skills.desktop"
# Started by its socket on the first request, not at boot.
test -L "$R/etc/systemd/system/sockets.target.wants/khoj-skills.socket"
test ! -e "$R/etc/systemd/system/multi-user.target.wants/khoj-skills.service"
test "$(readlink "$R/etc/resolv.conf")" = ../run/systemd/resolve/stub-resolv.conf
test -d "$R/usr/lib/libreoffice/program/resource/hi" || echo "note: no Hindi UI resources found" >&2
# ${Package} and ${Version} are dpkg-query fields, not shell variables.
# shellcheck disable=SC2016
chroot "$R" dpkg-query -W -f='${Package} ${Version}\n' libreoffice-writer libreoffice-calc libreoffice-impress libreoffice-l10n-hi
du -sh "$R/usr/lib/libreoffice"
