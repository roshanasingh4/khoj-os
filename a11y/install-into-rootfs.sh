#!/bin/sh
# Installs the screen reader into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh (docs/contracts.md,
# "Screen reader").
#   packages  Orca, speech-dispatcher with eSpeak NG (English and Hindi), at-spi, and our labwc with
#             org.freedesktop.a11y.KeyboardMonitor: packages.txt, with apt, offline, from the local repository in
#             dist/debs (as lang/ and desktop/ do). Their own files land where Debian puts them.
#   ours      /usr/lib/khoj-os/a11y/khoj-screen-reader, /usr/share/khoj-os/a11y (Orca defaults, session switches,
#             labwc keys, the key list), user units khoj-orca.service, khoj-screen-reader-session.service (enabled)
#             and khoj-a11y-ctl.socket (enabled, 127.0.0.1:8751).
# With no prebuild output the packages are left out with a note (exit 0), unless KHOJ_STRICT=1.
# ROOTDIR=/ installs into the running system (the CI container).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
A11Y=$(cd "$(dirname "$0")" && pwd)
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/a11y
SHARE=$R/usr/share/khoj-os/a11y
USER_UNITS=$R/usr/lib/systemd/user
export DEBIAN_FRONTEND=noninteractive

# ---------------------------------------------------------------- our files
install -Dm755 "$A11Y/bin/khoj-screen-reader" "$LIB/khoj-screen-reader"
install -Dm644 "$A11Y/orca/user-settings.conf" "$SHARE/orca/user-settings.conf"
install -Dm644 "$A11Y/env/session.env" "$SHARE/session.env"
install -Dm644 "$A11Y/env/browser-flags" "$SHARE/browser-flags"
install -Dm644 "$A11Y/labwc-config/keybinds.xml" "$SHARE/labwc-keybinds.xml"
for u in khoj-orca.service khoj-screen-reader-session.service khoj-a11y-ctl.socket khoj-a11y-ctl.service; do
  install -Dm644 "$A11Y/systemd/$u" "$USER_UNITS/$u"
done
# For every user session: the quick settings switch listens, and the login check runs. Orca starts only when asked.
mkdir -p "$USER_UNITS/sockets.target.wants" "$USER_UNITS/default.target.wants"
ln -sf ../khoj-a11y-ctl.socket "$USER_UNITS/sockets.target.wants/khoj-a11y-ctl.socket"
ln -sf ../khoj-screen-reader-session.service "$USER_UNITS/default.target.wants/khoj-screen-reader-session.service"
mkdir -p "$R/usr/lib/systemd/user-preset"
cat > "$R/usr/lib/systemd/user-preset/80-khoj-a11y.preset" <<'PRESET'
enable khoj-a11y-ctl.socket
enable khoj-screen-reader-session.service
disable khoj-orca.service
PRESET
# The bilingual key list, for khoj-web to serve at /a11y/keys/ (it uses the shared design system).
rm -rf "$SHARE/www"
mkdir -p "$SHARE/www"
cp -R "$A11Y/www/keys" "$SHARE/www/"
install -Dm644 "$A11Y/README.md" "$R/usr/share/doc/khoj-os-a11y/README.md"
chmod -R a+rX,go-w "$SHARE" "$LIB"
echo "a11y: khoj-screen-reader, Orca defaults, user units and the key list installed"

# ---------------------------------------------------------------- packages
if [ ! -s "$A11Y/dist/debs/Packages" ]; then
  echo "a11y: no prebuild output in a11y/dist/debs (run a11y/ci-prebuild.sh); Orca and the patched labwc left out" >&2
  if [ "${KHOJ_STRICT:-0}" = 1 ]; then exit 1; fi
  exit 0
fi
MOUNTED=""
REPO=/tmp/khoj-a11y-repo
cleanup() {
  for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
  if [ -n "$R" ] && [ -f "$R/usr/sbin/policy-rc.d" ] && grep -q khoj-a11y "$R/usr/sbin/policy-rc.d"; then
    rm -f "$R/usr/sbin/policy-rc.d"
  fi
  rm -rf "$R$REPO"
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
    printf '#!/bin/sh\n# khoj-a11y: temporary, removed after the install\nexit 101\n' > "$R/usr/sbin/policy-rc.d"
    chmod 0755 "$R/usr/sbin/policy-rc.d"
  fi
fi
echo "== a11y: Debian packages from the local repository"
rm -rf "$R$REPO" && mkdir -p "$R$REPO/debs" "$R$REPO/lists/partial" "$R$REPO/archives/partial"
cp "$A11Y"/dist/debs/*.deb "$A11Y/dist/debs/Packages" "$A11Y/dist/debs/Release" "$R$REPO/debs/"
printf 'deb [trusted=yes] file:%s/debs ./\n' "$REPO" > "$R$REPO/sources.list"
APT_OPTS="-o Dir::Etc::SourceList=$REPO/sources.list -o Dir::Etc::SourceParts=/nonexistent
 -o Dir::State::Lists=$REPO/lists -o Dir::Cache::Archives=$REPO/archives -o Dir::Cache::pkgcache=
 -o Dir::Cache::srcpkgcache= -o APT::Get::List-Cleanup=0 -o Acquire::Languages=none"
pkgs=$(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' "$A11Y/packages.txt" | tr '\n' ' ')
# shellcheck disable=SC2086 # word splitting of the option and package lists is intended
inroot apt-get -q $APT_OPTS update
# shellcheck disable=SC2086
inroot apt-get -q -y $APT_OPTS install --no-install-recommends $pkgs
rm -rf "$R$REPO"
if [ -n "$R" ]; then
  rm -rf "$R"/var/cache/apt/*.bin "$R"/var/lib/apt/lists/*
fi
if ! grep -qF org.freedesktop.a11y.KeyboardMonitor "$R/usr/bin/labwc"; then
  echo "a11y: /usr/bin/labwc is not the patched build" >&2
  exit 1
fi
install -Dm644 "$A11Y/env/90_khoj-a11y.gschema.override" "$R/usr/share/glib-2.0/schemas/90_khoj-a11y.gschema.override"
# Debian's libglib2.0 has the compiler in its own lib dir (for its trigger); libglib2.0-bin in /usr/bin.
gcs=$(find "$R/usr/bin" "$R/usr/lib" -maxdepth 3 -name glib-compile-schemas -type f 2>/dev/null | head -1)
if [ -n "$gcs" ]; then
  inroot "${gcs#"$R"}" /usr/share/glib-2.0/schemas
else
  echo "a11y: warning: no glib-compile-schemas; toolkit-accessibility stays at its default" >&2
fi
install -Dm644 "$A11Y/dist/debs/manifest.tsv" "$R/usr/share/doc/khoj-os-a11y/packages.tsv"
if ! find "$R/usr/lib" -maxdepth 4 -name hi_dict -path '*espeak-ng-data*' | grep -q .; then
  echo "a11y: warning: no Hindi data for eSpeak NG (hi_dict)" >&2
fi
# shellcheck disable=SC2016 # dpkg-query's own format, not shell
inroot dpkg-query -W -f 'a11y: ${Package} ${Version}\n' labwc orca speech-dispatcher espeak-ng-data
