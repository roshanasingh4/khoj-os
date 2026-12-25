#!/usr/bin/env bash
# lab.yml (CI only, as root on the runner): give the built image a second OSTree deployment, so that it has a
# "previous version" to roll back to. The new deployment B is the built tree plus one marker file
# (/usr/share/khoj-lab-ci/deployment = B); the built one, A, becomes the rollback. /etc is merged by OSTree as in
# a real update. The boot menu is then rewritten with the image's own scripts/install-bootloader.sh.
set -euxo pipefail
IMG=$(realpath "$1")
REPO_ROOT=$(cd "$(dirname "$0")/../.." && pwd)
# The image's root partition is sized to fit the build; give it 2 GB more (at the end of the disk) for deployment B.
truncate -s +2G "$IMG"
sgdisk -e "$IMG"
start=$(sgdisk -i 3 "$IMG" | awk '/^First sector:/ { print $3 }')
guid=$(sgdisk -i 3 "$IMG" | awk '/^Partition unique GUID:/ { print $4 }')
type=$(sgdisk -i 3 "$IMG" | awk '/^Partition GUID code:/ { print $4 }')
name=$(sgdisk -i 3 "$IMG" | sed -n "s/^Partition name: '\(.*\)'$/\1/p")
label=(); if [ -n "$name" ]; then label=(-c "3:$name"); fi
sgdisk -d 3 -n "3:$start:0" -t "3:$type" -u "3:$guid" "${label[@]}" "$IMG"
LOOP=$(losetup -fP --show "$IMG")
udevadm settle || true
e2fsck -fy "${LOOP}p3" || [ $? -le 1 ]
resize2fs "${LOOP}p3"
M=$(mktemp -d); T=$(mktemp -d)
cleanup() {
  umount "$M/boot/efi" 2>/dev/null || true
  umount "$M" 2>/dev/null || true
  losetup -d "$LOOP" || true
  rm -rf "$T"
}
trap cleanup EXIT
udevadm settle || true
ROOTP=$(lsblk -rnpo NAME,LABEL "$LOOP" | awk '$2=="khoj-root" {print $1}')
ESP=$(lsblk -rnpo NAME,PARTLABEL "$LOOP" | awk '$2=="EFI" {print $1}')
[ -n "$ROOTP" ] || ROOTP=${LOOP}p3
[ -n "$ESP" ] || ESP=${LOOP}p2
mount "$ROOTP" "$M"
mkdir -p "$M/boot/efi" && mount "$ESP" "$M/boot/efi"
REPO=$M/ostree/repo
A=""
for d in "$M"/ostree/deploy/khoj/deploy/*.0; do [ -d "$d" ] && A=$(basename "$d" .0) && break; done
[ -n "$A" ] || { echo "no deployment in the image" >&2; exit 1; }
echo "deployment A: $A"
# mktemp -d is 0700, and the top of $T becomes / in B: without this, / is 0700 and nothing but root can start.
chmod 0755 "$T"
install -d -m 0755 "$T/usr" "$T/usr/share" "$T/usr/share/khoj-lab-ci"
echo B > "$T/usr/share/khoj-lab-ci/deployment"; chmod 0644 "$T/usr/share/khoj-lab-ci/deployment"
df -h "$M"
# The image's repo refuses writes when its file system looks nearly full (min-free-space-percent); for this test
# commit only, the limit is lifted and then put back as it was.
old_mfs=$(ostree --repo="$REPO" config get core.min-free-space-percent 2>/dev/null || true)
ostree --repo="$REPO" config set core.min-free-space-percent 0
# $T is made by root, so the marker file is root's; A's files keep their own owners.
ostree --repo="$REPO" commit --branch=khoj-lab-ci/b --tree=ref="$A" --tree=dir="$T" \
  --subject="lab CI: second deployment (B)"
# B must keep A's owners and modes (everything but the marker file is the same tree).
owners() { ostree --repo="$REPO" ls -R "$1" | grep -v ' /usr/share/khoj-lab-ci' | sort -k5; }
if ! diff <(owners "$A") <(owners khoj-lab-ci/b) > "$T.diff"; then
  head -20 "$T.diff" >&2; echo "deployment B changes owners or modes of A's files" >&2; exit 1
fi
rm -f "$T.diff"
# OSTree would otherwise run the runner's grub-mkconfig; the device sets sysroot.bootloader=none itself (khoj-update),
# and install-bootloader.sh below writes grub.cfg from the boot entries, as in the image build.
old_bl=$(ostree --repo="$REPO" config get sysroot.bootloader 2>/dev/null || true)
ostree --repo="$REPO" config set sysroot.bootloader none
ostree admin deploy --sysroot="$M" --os=khoj khoj-lab-ci/b
if [ -n "$old_bl" ]; then ostree --repo="$REPO" config set sysroot.bootloader "$old_bl"
else ostree --repo="$REPO" config unset sysroot.bootloader; fi
if [ -n "$old_mfs" ]; then ostree --repo="$REPO" config set core.min-free-space-percent "$old_mfs"
else ostree --repo="$REPO" config unset core.min-free-space-percent; fi
ostree admin status --sysroot="$M"
ls -la "$M/boot/loader/entries"
# Reuse the image build's bootloader step unchanged (grub.cfg from the OSTree boot entries; RECIPEDIR as debos sets it,
# so the signed shim and GRUB chain goes back on the ESP as in the built image).
RECIPEDIR=$REPO_ROOT/recipes IMAGEMNTDIR=$M IMAGE=$LOOP sh "$REPO_ROOT/scripts/install-bootloader.sh"
grep -c '^menuentry' "$M/boot/grub/grub.cfg"
