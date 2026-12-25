#!/bin/sh
# Installs Khoj Apps into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh.
#   packages   flatpak, polkitd, python3-gi, gir1.2-flatpak-1.0, ostree (packages.txt), with apt, offline, from the
#              local repository in out/debs. Their own files land where Debian puts them, as for rootfs.yaml.
#   service    /usr/lib/khoj-os/store/{khoj-store,khoj-store-flatpak}, khoj-store.socket (enabled, wants link
#              in /usr; it starts khoj-store.service on the first request), khoj-store.service,
#              khoj-store-setup.service (the remotes, once per boot, pulled in by the service), the khoj-store
#              system user (sysusers.d), /var/lib/flatpak (tmpfiles.d)
#   polkit     /usr/share/polkit-1/rules.d/40-khoj-store.rules: only khoj-store may change Flatpak apps
#   data       /usr/share/khoj-os/store/{catalog.json,filters/<remote>.filter,flathub.gpg,meta/,www/}
#              Made by Khoj (Khoj's own apps) is signed with the OS key that updates/ installs in
#              /usr/share/khoj-os/updates/keys/ (khoj-os-updates.asc).
# Apps themselves are never in the image: they install into /var/lib/flatpak on the device.
# A missing prebuild output is skipped with a warning, so the image still builds; KHOJ_STRICT=1 makes it fatal.
# ROOTDIR=/ installs into the running system (CI containers).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=$HERE/out
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/store
SHARE=$R/usr/share/khoj-os/store
UNITS=$R/usr/lib/systemd/system
export DEBIAN_FRONTEND=noninteractive

skip() {
  echo "store: $1" >&2
  [ -z "${KHOJ_STRICT:-}" ] || [ "${KHOJ_STRICT:-}" = 0 ] || exit 1
}

if [ ! -x "$HERE/bin/khoj-store" ]; then
  skip "bin/khoj-store missing (run store/ci-prebuild.sh first); Khoj Apps not installed"
  exit 0
fi

# ---------------------------------------------------------------- packages
if [ -s "$OUT/debs/Packages" ]; then
  echo "== store: Debian packages from the local repository"
  MOUNTED=""
  cleanup() {
    for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
    if [ -n "$R" ] && [ -f "$R/usr/sbin/policy-rc.d" ] && grep -q khoj-store "$R/usr/sbin/policy-rc.d"; then
      rm -f "$R/usr/sbin/policy-rc.d"
    fi
    rm -rf "$R/tmp/khoj-store-repo"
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
    if [ ! -e "$R/usr/sbin/policy-rc.d" ]; then
      printf '#!/bin/sh\n# khoj-store: temporary, removed after the install\nexit 101\n' > "$R/usr/sbin/policy-rc.d"
      chmod 0755 "$R/usr/sbin/policy-rc.d"
    fi
  fi
  REPO=/tmp/khoj-store-repo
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
  if [ -n "$R" ]; then rm -rf "$R"/var/cache/apt/*.bin "$R"/var/lib/apt/lists/*; fi
else
  skip "no packages in store/out/debs; the image must provide flatpak, polkitd, python3-gi and gir1.2-flatpak-1.0"
fi

# ---------------------------------------------------------------- service
echo "== store: khoj-store"
install -d -m 0755 "$LIB" "$SHARE" "$UNITS" "$UNITS/sockets.target.wants"
install -m 0755 "$HERE/bin/khoj-store" "$LIB/khoj-store"
install -m 0755 "$HERE/lib/khoj-store-flatpak" "$LIB/khoj-store-flatpak"
for u in khoj-store.socket khoj-store.service khoj-store-setup.service; do
  install -m 0644 "$HERE/systemd/$u" "$UNITS/$u"
done
# Started on the first request, not at boot: only the socket is enabled.
ln -sf ../khoj-store.socket "$UNITS/sockets.target.wants/khoj-store.socket"
rm -f "$UNITS/multi-user.target.wants/khoj-store.service"
install -D -m 0644 "$HERE/systemd/khoj-store.sysusers" "$R/usr/lib/sysusers.d/khoj-store.conf"
install -D -m 0644 "$HERE/systemd/khoj-store.tmpfiles" "$R/usr/lib/tmpfiles.d/khoj-store.conf"
install -D -m 0644 "$HERE/polkit/40-khoj-store.rules" "$R/usr/share/polkit-1/rules.d/40-khoj-store.rules"
install -D -m 0644 /dev/stdin "$R/usr/lib/systemd/system-preset/80-khoj-store.preset" <<'PRESET'
enable khoj-store.socket
PRESET

# ---------------------------------------------------------------- catalog, filter, key, pages
if [ -s "$OUT/meta/catalog.json" ]; then
  install -m 0644 "$OUT/meta/catalog.json" "$SHARE/catalog.json"
  rm -rf "$SHARE/meta" && mkdir -p "$SHARE/meta"
  for d in icons shots; do [ ! -d "$OUT/meta/$d" ] || cp -R "$OUT/meta/$d" "$SHARE/meta/"; done
else
  skip "no Flathub metadata in store/out/meta; the store shows the catalog without pictures or sizes"
  install -m 0644 "$HERE/catalog.json" "$SHARE/catalog.json"
fi
# The filters are made from the catalog the image ships, so they always match it.
"$HERE/bin/khoj-store" filter -catalog "$SHARE/catalog.json" -out "$SHARE/filters"
if [ -s "$OUT/flathub.gpg" ]; then
  install -m 0644 "$OUT/flathub.gpg" "$SHARE/flathub.gpg"
else
  skip "no Flathub key in store/out; installs will fail until it is added"
fi
rm -rf "$SHARE/www" && mkdir -p "$SHARE/www"
cp "$HERE"/www/*.html "$HERE"/www/*.css "$HERE"/www/*.js "$SHARE/www/"
chmod -R a+rX,go-w "$SHARE" "$LIB"
install -D -m 0644 "$HERE/README.md" "$R/usr/share/doc/khoj-os-store/README.md"
[ ! -f "$OUT/debs/manifest.tsv" ] || install -m 0644 "$OUT/debs/manifest.tsv" "$R/usr/share/doc/khoj-os-store/packages.tsv"

for need in usr/bin/flatpak usr/share/dbus-1/system-services/org.freedesktop.Flatpak.SystemHelper.service \
    usr/lib/girepository-1.0/Flatpak-1.0.typelib; do
  found=""
  for f in "$R/$need" "$R"/usr/lib/*/girepository-1.0/Flatpak-1.0.typelib; do
    if [ -e "$f" ]; then found=$f; break; fi
  done
  [ -n "$found" ] || skip "/$need is not in the image; Khoj Apps can't install apps without it"
done
echo "store: done ($(du -sh "$SHARE" | cut -f1) data)"
