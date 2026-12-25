#!/bin/sh
# Installs Indian-language support into the image root ($ROOTDIR), from the outputs of ci-prebuild.sh (lang/out/).
#   packages   the Debian packages in packages.txt and cage <version>+khoj1, with apt, from the local repository
#              in out/debs (offline). Their own files land where Debian puts them, as for rootfs.yaml.
#   typing     /usr/lib/khoj-os/lang/khoj-ime, Fcitx5 defaults in /usr/share/khoj-os/lang/xdg/fcitx5,
#              khoj-ime.service (wanted by khoj-kiosk.service), GoVarnam schemes in /usr/share/varnam/schemes,
#              GoVarnam word lists (hi mr gu) in /usr/share/khoj-os/lang/varnam/words
#   read-aloud /usr/lib/khoj-os/lang/{khoj-tts,python/}, voices in /usr/share/khoj-os/lang/voices,
#              khoj-tts.socket (127.0.0.1:8738) enabled for sockets.target, khoj-tts-fetch.path (on-demand
#              voices, pinned in voices/catalog.json, into /var/lib/khoj-tts/voices), the speech-dispatcher module
#              "khoj-piper" (sd_khoj-piper in the module directory) so Orca can use the same voices
#   locales    hi_IN en_IN mr_IN gu_IN bn_IN kn_IN ta_IN te_IN (.UTF-8) in /usr/lib/locale, if missing
#   licences   /usr/share/doc/khoj-os-lang/LICENSES.md
# A part whose prebuild output is missing is skipped with a warning, so the image still builds;
# KHOJ_STRICT=1 makes that fatal. ROOTDIR=/ installs into the running system (CI containers).
set -eu
: "${ROOTDIR:?set ROOTDIR to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=$HERE/out
R=${ROOTDIR%/}
LIB=$R/usr/lib/khoj-os/lang
SHARE=$R/usr/share/khoj-os/lang
UNITS=$R/usr/lib/systemd/system
export DEBIAN_FRONTEND=noninteractive

skip() {
  echo "lang: $1; not installed" >&2
  [ -z "${KHOJ_STRICT:-}" ] || [ "${KHOJ_STRICT:-}" = 0 ] || exit 1
}

if [ ! -s "$OUT/debs/Packages" ]; then
  skip "no packages in lang/out/debs (run lang/ci-prebuild.sh first)"
  exit 0
fi

# ---------------------------------------------------------------- run commands in the image
MOUNTED=""
cleanup() {
  for m in $MOUNTED; do umount -l "$m" 2>/dev/null || true; done
  if [ -n "$R" ] && [ -f "$R/usr/sbin/policy-rc.d" ] && grep -q khoj-lang "$R/usr/sbin/policy-rc.d"; then
    rm -f "$R/usr/sbin/policy-rc.d"
  fi
  rm -rf "$R/tmp/khoj-lang-repo"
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
  # No services start inside the build.
  if [ ! -e "$R/usr/sbin/policy-rc.d" ]; then
    printf '#!/bin/sh\n# khoj-lang: temporary, removed after the install\nexit 101\n' > "$R/usr/sbin/policy-rc.d"
    chmod 0755 "$R/usr/sbin/policy-rc.d"
  fi
fi

# ---------------------------------------------------------------- packages
echo "== lang: Debian packages from the local repository"
REPO=/tmp/khoj-lang-repo
rm -rf "$R$REPO" && mkdir -p "$R$REPO/debs" "$R$REPO/lists/partial" "$R$REPO/archives/partial"
cp "$OUT"/debs/*.deb "$OUT/debs/Packages" "$OUT/debs/Release" "$R$REPO/debs/"
printf 'deb [trusted=yes] file:%s/debs ./\n' "$REPO" > "$R$REPO/sources.list"
APT_OPTS="-o Dir::Etc::SourceList=$REPO/sources.list -o Dir::Etc::SourceParts=/nonexistent
 -o Dir::State::Lists=$REPO/lists -o Dir::Cache::Archives=$REPO/archives -o Dir::Cache::pkgcache=
 -o Dir::Cache::srcpkgcache= -o APT::Get::List-Cleanup=0 -o Acquire::Languages=none"
pkgs=$(sed -e 's/#.*//' -e '/^[[:space:]]*$/d' "$HERE/packages.txt" | tr '\n' ' ')
patched_cage=no
for f in "$OUT"/debs/cage_*+khoj1_*.deb; do [ -e "$f" ] && patched_cage=yes; done
if [ $patched_cage = yes ]; then
  pkgs="$pkgs cage"
elif [ -n "${KHOJ_STRICT:-}" ]; then
  echo "lang: no patched cage (cage_*+khoj1): Hindi typing would not work in the browser" >&2; exit 1
else
  echo "::warning::lang: no patched cage (cage_*+khoj1); keeping the image's cage, so Hindi typing will not work in the browser"
fi
# shellcheck disable=SC2086 # word splitting of the option and package lists is intended
inroot apt-get -q $APT_OPTS update
# shellcheck disable=SC2086
inroot apt-get -q -y $APT_OPTS install --no-install-recommends $pkgs
if [ $patched_cage = yes ]; then
  # ${Version} is a dpkg-query field, not a shell variable.
  # shellcheck disable=SC2016
  cage_ver=$(inroot dpkg-query -W -f='${Version}' cage 2>/dev/null || true)
  case $cage_ver in
    *+khoj1) echo "lang: cage $cage_ver (with the input method relay)" ;;
    *) echo "lang: the installed cage is '$cage_ver', not the +khoj1 build" >&2; exit 1 ;;
  esac
fi
# PipeWire runs in each user's session: its user units must be enabled for every user (Debian's postinsts do it with
# deb-systemd-helper --user, into /etc/systemd/user). If a package did not, enable them under /usr (OSTree keeps /usr).
for spec in sockets.target:pipewire.socket sockets.target:pipewire-pulse.socket pipewire.service:wireplumber.service; do
  target=${spec%%:*} unit=${spec#*:}
  if [ -z "$(find "$R/etc/systemd/user" "$R/usr/lib/systemd/user" -path "*.wants/$unit" 2>/dev/null | head -n 1)" ]; then
    [ -f "$R/usr/lib/systemd/user/$unit" ] || { echo "lang: $unit missing after the install" >&2; exit 1; }
    install -d -m 0755 "$R/usr/lib/systemd/user/$target.wants"
    ln -sf "../$unit" "$R/usr/lib/systemd/user/$target.wants/$unit"
    echo "lang: enabled the user unit $unit"
  fi
done
# libgovarnam1 must be the +khoj1 build (exact pattern matches first) when the prebuild made one.
# shellcheck disable=SC2016 # ${Version} is a dpkg-query field
gv_ver=$(inroot dpkg-query -W -f='${Version}' libgovarnam1 2>/dev/null || true)
case $gv_ver in
  *+khoj1) echo "lang: libgovarnam1 $gv_ver (exact pattern matches first)" ;;
  *) if ls "$OUT"/debs/libgovarnam1_*+khoj1_*.deb >/dev/null 2>&1; then
       echo "lang: the installed libgovarnam1 is '$gv_ver', not the +khoj1 build" >&2; exit 1
     fi
     skip "no patched libgovarnam1 (+khoj1): some words are not suggested (Marathi and Gujarati pani)" ;;
esac
rm -rf "$R$REPO"
if [ -n "$R" ]; then
  # apt state from this install that the image does not keep (the package database itself stays).
  rm -rf "$R"/var/cache/apt/*.bin "$R"/var/lib/apt/lists/*
fi

# ---------------------------------------------------------------- locales
for loc in hi_IN en_IN mr_IN gu_IN bn_IN kn_IN ta_IN te_IN; do
  if inroot locale -a 2>/dev/null | grep -qix "$loc.utf8"; then continue; fi
  echo "lang: adding the $loc.UTF-8 locale"
  inroot localedef -i "$loc" -f UTF-8 "$loc.UTF-8"
done

# ---------------------------------------------------------------- typing (Fcitx5 + GoVarnam + InScript)
echo "== lang: typing (phonetic and InScript)"
install -d -m 0755 "$LIB" "$SHARE/xdg/fcitx5/conf" "$UNITS" "$UNITS/khoj-kiosk.service.wants"
install -m 0755 "$HERE/ime/khoj-ime" "$LIB/khoj-ime"
install -m 0644 "$HERE/ime/fcitx5/profile" "$HERE/ime/fcitx5/config" "$SHARE/xdg/fcitx5/"
install -m 0644 "$HERE/ime/fcitx5/conf/varnam.conf" "$SHARE/xdg/fcitx5/conf/"
install -m 0644 "$HERE/systemd/khoj-ime.service" "$UNITS/khoj-ime.service"
ln -sf ../khoj-ime.service "$UNITS/khoj-kiosk.service.wants/khoj-ime.service"
# GoVarnam finds schemes in /usr/share/varnam/schemes (Debian's hi.vst and ta.vst are there); each one is a
# Fcitx5 input method named by its id. The others come from the varnamproject packs, checked again here.
if [ -s "$OUT/varnam/SHA256SUMS" ]; then
  (cd "$OUT/varnam" && sha256sum -c --quiet SHA256SUMS)
  while read -r _sha f; do
    install -m 0644 "$OUT/varnam/$f" "$R/usr/share/varnam/schemes/$f"
    echo "lang: GoVarnam scheme ${f%.vst}"
  done < "$OUT/varnam/SHA256SUMS"
else
  skip "no GoVarnam schemes in lang/out/varnam (only hi and ta phonetic typing)"
fi
# Word lists for phonetic typing (hi mr gu, built by ci-prebuild.sh from the Dakshina dataset): khoj-ime gives them
# to the student's GoVarnam (varnam-seed). Without them GoVarnam has only its scheme rules (poor Hindi suggestions).
install -m 0755 "$HERE/ime/varnam-seed" "$LIB/varnam-seed"
if [ -s "$OUT/varnam-words/SHA256SUMS" ]; then
  (cd "$OUT/varnam-words" && sha256sum -c --quiet SHA256SUMS)
  install -d -m 0755 "$SHARE/varnam/words"
  while read -r _sha f; do
    install -m 0644 "$OUT/varnam-words/$f" "$SHARE/varnam/words/$f"
    echo "lang: GoVarnam word list ${f%%.*}"
  done < "$OUT/varnam-words/SHA256SUMS"
else
  skip "no GoVarnam word lists in lang/out/varnam-words (phonetic suggestions from the scheme rules only)"
fi
for f in usr/share/varnam/schemes/hi.vst usr/share/varnam/schemes/ta.vst usr/share/fcitx5/inputmethod/varnamfcitx.conf; do
  [ -e "$R/$f" ] || { echo "lang: $f missing after the install" >&2; exit 1; }
done

# ---------------------------------------------------------------- read-aloud (Piper, khoj-tts, speech-dispatcher)
echo "== lang: read-aloud"
if [ ! -d "$OUT/piper/python/piper_tts" ]; then
  skip "no piper-tts in lang/out/piper"
elif [ ! -s "$OUT/voices/voices.tsv" ]; then
  skip "no voices in lang/out/voices"
else
  rm -rf "$LIB/python" && install -d -m 0755 "$LIB/python" "$SHARE/voices"
  cp -R "$OUT/piper/python/." "$LIB/python/"
  install -m 0755 "$HERE/tts/khoj-tts" "$LIB/khoj-tts"
  # Voices: checked again against the pinned sha256, and listed in voices.json for khoj-tts.
  json="" first_hi="" first_en="" with_voice=" "
  while IFS='	' read -r id lang def onnx_sha json_sha licence; do
    printf '%s  %s\n%s  %s\n' "$onnx_sha" "$OUT/voices/$id.onnx" "$json_sha" "$OUT/voices/$id.onnx.json" | sha256sum -c --quiet -
    rm -f "$SHARE/voices/$id.onnx"
    ln "$OUT/voices/$id.onnx" "$SHARE/voices/$id.onnx" 2>/dev/null || cp "$OUT/voices/$id.onnx" "$SHARE/voices/"
    chmod 0644 "$SHARE/voices/$id.onnx"
    install -m 0644 "$OUT/voices/$id.onnx.json" "$SHARE/voices/"
    # The first voice of each language in the image is its default (voices.tsv lists the preferred one first).
    isdef=false
    case $with_voice in *" $lang "*) ;; *) isdef=true; with_voice="$with_voice$lang " ;; esac
    if [ "$lang" = hi ] && [ -z "$first_hi" ]; then first_hi=$id; fi
    if [ "$lang" = en ] && [ -z "$first_en" ]; then first_en=$id; fi
    json="$json${json:+,}
    {\"id\": \"$id\", \"lang\": \"$lang\", \"model\": \"$id.onnx\", \"default\": $isdef, \"licence\": \"$licence\"}"
  done < "$OUT/voices/voices.tsv"
  printf '{\n  "voices": [%s\n  ]\n}\n' "$json" > "$SHARE/voices/voices.json"
  chmod 0644 "$SHARE/voices/voices.json"
  # On-demand voices: only their pins go into the image. khoj-tts-fetch downloads one when a family picks its
  # language (from a USB stick, a LAN mirror or Hugging Face) and checks it against these sha256.
  cat_json=""
  while IFS='	' read -r id lang def path onnx_sha json_sha licence; do
    case $id in ''|'#'*) continue ;; esac
    [ "$def" = ondemand ] || continue
    cat_json="$cat_json${cat_json:+,}
    {\"id\": \"$id\", \"lang\": \"$lang\", \"path\": \"$path\", \"onnx_sha256\": \"$onnx_sha\", \"json_sha256\": \"$json_sha\", \"licence\": \"$licence\"}"
  done < "$HERE/voices.tsv"
  rev=$(sed -n 's/^# revision[[:space:]]*//p' "$HERE/voices.tsv")
  printf '{\n  "revision": "%s",\n  "voices": [%s\n  ]\n}\n' "$rev" "$cat_json" > "$SHARE/voices/catalog.json"
  chmod 0644 "$SHARE/voices/catalog.json"
  inroot /usr/bin/python3 -I -B /usr/lib/khoj-os/lang/khoj-tts check

  install -m 0644 "$HERE/systemd/khoj-tts.socket" "$HERE/systemd/khoj-tts.service" \
    "$HERE/systemd/khoj-tts-fetch.path" "$HERE/systemd/khoj-tts-fetch.service" "$UNITS/"
  install -d -m 0755 "$UNITS/sockets.target.wants" "$UNITS/paths.target.wants"
  ln -sf ../khoj-tts.socket "$UNITS/sockets.target.wants/khoj-tts.socket"
  ln -sf ../khoj-tts-fetch.path "$UNITS/paths.target.wants/khoj-tts-fetch.path"

  # speech-dispatcher finds output modules by their sd_* file name when speechd.conf lists none (Debian's default).
  # sd_khoj-piper runs the generic module with Khoj's configuration, which calls "khoj-tts say".
  moddir=$(cd "$R/usr/lib" && find . -maxdepth 3 -type d -name speech-dispatcher-modules | head -1)
  if [ -n "$moddir" ] && [ -x "$R/usr/lib/$moddir/sd_generic" ]; then
    moddir=/usr/lib/${moddir#./}
    install -d -m 0755 "$SHARE/speechd"
    {
      cat <<'CONF'
# Khoj OS: Piper voices for speech-dispatcher (and Orca), through khoj-tts. Written by lang/install-into-rootfs.sh.
GenericExecuteSynth "printf %s \'$DATA\' | /usr/bin/python3 -I -B /usr/lib/khoj-os/lang/khoj-tts say --lang \'$LANGUAGE\' --voice \'$VOICE\' --rate $RATE --play"
GenericCmdDependency "python3"
# speech-dispatcher rate -100..100 -> 0..2 (khoj-tts clamps it to 0.5..2)
GenericRateAdd 1
GenericRateMultiply 0.01
GenericPunctNone ""
GenericPunctSome ""
GenericPunctMost ""
GenericPunctAll ""
CONF
      # Every language khoj-tts reads: with a Piper voice, or else with eSpeak NG (voice name "espeak-ng").
      for lang in hi en mr gu bn kn ta te; do
        echo "GenericLanguage \"$lang\" \"$lang\" \"utf-8\""
      done
      while IFS='	' read -r id lang _rest; do
        case $lang in en) g=FEMALE1 ;; *) g=MALE1 ;; esac
        echo "AddVoice \"$lang\" \"$g\" \"$id\""
      done < "$OUT/voices/voices.tsv"
      for lang in hi en mr gu bn kn ta te; do
        case $with_voice in *" $lang "*) ;; *) echo "AddVoice \"$lang\" \"MALE1\" \"espeak-ng\"" ;; esac
      done
      echo "DefaultVoice \"${first_en:-$first_hi}\""
    } > "$SHARE/speechd/khoj-piper.conf"
    chmod 0644 "$SHARE/speechd/khoj-piper.conf"
    printf '#!/bin/sh\n# Khoj OS speech-dispatcher module: the generic module with Piper voices (lang/install-into-rootfs.sh).\nexec %s/sd_generic /usr/share/khoj-os/lang/speechd/khoj-piper.conf\n' \
      "$moddir" > "$R$moddir/sd_khoj-piper"
    chmod 0755 "$R$moddir/sd_khoj-piper"
    echo "lang: speech-dispatcher module $moddir/sd_khoj-piper"
    # The image has ALSA and no sound server: speechd's default (pulse) fails to open, and then it drops every
    # module, ours included. Use ALSA and make the Piper voices the default, unless speechd.conf already says.
    conf=$R/etc/speech-dispatcher/speechd.conf
    if [ -f "$conf" ]; then
      grep -Eq '^[[:space:]]*AudioOutputMethod' "$conf" ||
        printf '\n# Khoj OS (lang/): ALSA, whose default device is PipeWire in a session (pipewire-alsa).\nAudioOutputMethod "alsa"\n' >> "$conf"
      grep -Eq '^[[:space:]]*DefaultModule' "$conf" ||
        printf '# Khoj OS (lang/): Piper voices (eSpeak NG for languages without one) for Orca.\nDefaultModule khoj-piper\n' >> "$conf"
    fi
  else
    skip "speech-dispatcher's sd_generic not found"
  fi
fi

install -d -m 0755 "$R/usr/share/doc/khoj-os-lang"
install -m 0644 "$HERE/LICENSES.md" "$R/usr/share/doc/khoj-os-lang/LICENSES.md"
[ ! -f "$OUT/debs/manifest.tsv" ] || install -m 0644 "$OUT/debs/manifest.tsv" "$R/usr/share/doc/khoj-os-lang/packages.tsv"
[ ! -f "$OUT/piper/SHA256SUMS" ] || install -m 0644 "$OUT/piper/SHA256SUMS" "$R/usr/share/doc/khoj-os-lang/piper-SHA256SUMS"
du -sh "$LIB" "$SHARE" 2>/dev/null || true
echo "lang: done"
