#!/bin/bash
# CI only (updates.yml): make the update test data from the v1 image build's OSTree repo, all signed with the run's
# throwaway key, on the stable channel:
#   v2: v1 plus a marker file. Static delta v1 -> v2, rollout 100%, as the Pages-style site (the "internet").
#   v3: v2 plus another marker, on a virtual FAT32 USB stick made with khoj-update-stick (ostree create-usb).
#   v4: v3 with a kiosk that cannot start (to test the rollback). Static delta v3 -> v4, as a LAN mirror.
# Usage: make-test-update.sh V1_REPO KEY.asc OUT      (needs GNUPGHOME and GPG_KEY_ID; uses sudo to mount the stick)
set -euo pipefail
SRC=$1 KEY=$2 OUT=$3
HERE=$(cd "$(dirname "$0")" && pwd)
PUBLISH=$HERE/../publish/publish.sh
export COLLECTION_ID=io.github.roshanasingh4.KhojOS
mkdir -p "$OUT"
pub=$OUT/pub
v1=$(ostree rev-parse --repo="$SRC" khoj-os/amd64/dev)
echo "v1 (the image) $v1"
ostree init --repo="$pub" --mode=archive --collection-id="$COLLECTION_ID"
ostree pull-local --repo="$pub" "$SRC" "$v1"

marker() { # DIR TEXT VERSION: a marker file, and the stand-in boot chain's manifest (see ci/rootfs-hook/)
  mkdir -p "$1/usr/lib/khoj-os/updates" "$1/usr/lib/khoj-os/secureboot"
  echo "$2" > "$1/usr/lib/khoj-os/updates/test-release"
  printf 'khoj-update-ci-chain\t%s\n' "$3" > "$1/usr/lib/khoj-os/secureboot/manifest.tsv"
  mkdir -p "$1/usr/share/grub/themes/khoj" "$1/usr/share/khoj-os/branding"
  echo "$3" > "$1/usr/share/grub/themes/khoj/version"
  printf 'set menu_color_normal=light-gray/black\nset khoj_theme_version=%s\n' "$3" > "$1/usr/share/khoj-os/branding/grub-theme.cfg"
}

marker "$OUT/ov2" "Khoj OS updates CI test: v2" v2
v2=$("$PUBLISH" commit "$pub" stable "$v1" 2.0-ci "$OUT/ov2")
echo "v2 $v2"
"$PUBLISH" deltas "$pub" "$v2" "$v1"
echo "stable $v2 100 0" > "$OUT/rollout.conf"
"$PUBLISH" rollout "$pub" "$OUT/rollout.conf"
"$PUBLISH" site "$pub" "$OUT/internet"

marker "$OUT/ov3" "Khoj OS updates CI test: v3" v3
v3=$("$PUBLISH" commit "$pub" stable "$v2" 3.0-ci "$OUT/ov3")
echo "v3 $v3"
truncate -s 6G "$OUT/stick.img"
mkfs.vfat -F 32 -n KHOJUPDATE "$OUT/stick.img" >/dev/null
mnt=$OUT/stick-mnt
mkdir -p "$mnt"
sudo mount -o loop,uid="$(id -u)",gid="$(id -g)" "$OUT/stick.img" "$mnt"
# Stand-in voices in the layout of `khoj-tts export-voices` (lang/), to check that they reach the stick.
mkdir -p "$OUT/voices/khoj-voices"
echo "stand-in voice" > "$OUT/voices/khoj-voices/hi_IN-ci-test-medium.onnx"
echo '{"ci": true}' > "$OUT/voices/khoj-voices/hi_IN-ci-test-medium.onnx.json"
(cd "$OUT/voices/khoj-voices" && sha256sum ./*.onnx ./*.onnx.json | sed 's| \./| |' > SHA256SUMS)
"$HERE/../stick/khoj-update-stick" --from "$pub" --channel stable --keys "$KEY" --cache "$OUT/stick-cache" \
  --voices "$OUT/voices" "$mnt"
(cd "$mnt/khoj-voices" && sha256sum -c SHA256SUMS) || { echo "voices missing or damaged on the stick" >&2; exit 1; }
find "$mnt/.ostree/repo/refs" -type f -print -exec cat {} \;
cat "$mnt/khoj-update/README.txt"
df -h "$mnt"
sudo umount "$mnt"
rm -rf "$OUT/stick-cache"

marker "$OUT/ov4" "Khoj OS updates CI test: v4 (broken)" v4
mkdir -p "$OUT/ov4/usr/local/bin"
cat > "$OUT/ov4/usr/local/bin/khoj-session" <<'SH'
#!/bin/sh
echo "khoj-session: broken on purpose (updates CI test v4)" >&2
exit 1
SH
chmod 0755 "$OUT/ov4/usr/local/bin/khoj-session"
v4=$("$PUBLISH" commit "$pub" stable "$v3" 4.0-ci-broken "$OUT/ov4")
echo "v4 $v4"
"$PUBLISH" deltas "$pub" "$v4" "$v3"
echo "stable $v4 100 0" > "$OUT/rollout.conf"
"$PUBLISH" rollout "$pub" "$OUT/rollout.conf"
"$PUBLISH" site "$pub" "$OUT/lan"

du -sh "$OUT/internet" "$OUT/lan" "$pub"
echo "$v1" > "$OUT/v1"; echo "$v2" > "$OUT/v2"; echo "$v3" > "$OUT/v3"; echo "$v4" > "$OUT/v4"
rm -rf "$pub" "$OUT"/ov? "$mnt" "$OUT/rollout.conf" "$OUT/voices"
