#!/bin/bash
# Self-test of the release tools (GitHub Actions only: .github/workflows/release-tools.yml). Runs every script on
# small made-up trees: versions, the changelog, the image hook, the source manifest, the SBOM merge and the guards
# (a clean tree must pass, and each planted problem must be caught).
set -euo pipefail
cd "$(dirname "$0")/../.."
T=$(mktemp -d)
trap 'sudo rm -rf "$T"' EXIT
fail() { echo "::error::selftest: $*"; exit 1; }

echo "== Python and JavaScript syntax"
python3 -m py_compile release/*.py
cp release/about/about.js "$T/about.mjs" && node --check "$T/about.mjs"

echo "== version.py"
for ch in dev beta stable; do python3 release/version.py next "$ch"; done
python3 release/version.py check 2026.12.0 dev
if python3 release/version.py check 2026.13.0 dev; then fail "month 13 accepted"; fi
if python3 release/version.py check 2026.12.01 dev; then fail "leading zero accepted"; fi
if python3 release/version.py check 2026.12.0 nightly; then fail "unknown channel accepted"; fi

echo "== changelog.py"
python3 release/changelog.py --from HEAD~30 --to HEAD --version 2026.12.0 --channel dev --update "$T/CHANGELOG.md" \
  > "$T/section.md"
head -20 "$T/section.md"
grep -q '^## 2026.12.0 (dev), ' "$T/section.md" || fail "no changelog heading"
grep -q '<!-- releases -->' "$T/CHANGELOG.md" || fail "CHANGELOG.md has no marker"

echo "== ci-prebuild.sh (release build) and install-into-rootfs.sh on a made-up root"
KHOJ_VERSION=2026.12.0 KHOJ_CHANNEL=beta bash release/ci-prebuild.sh
grep -qx 'KHOJ_IMAGE_VERSION=2026.12.0-beta' release/out/version.env || fail "version.env"
R=$T/root
mkdir -p "$R/usr/lib" "$R/etc" "$R/var/lib/dpkg" "$R/usr/share/doc" "$R/usr/share/khoj-os/www"
cp /usr/lib/os-release "$R/usr/lib/os-release"
ln -s ../usr/lib/os-release "$R/etc/os-release"
echo 13.2 > "$R/etc/debian_version"
cp /var/lib/dpkg/status "$R/var/lib/dpkg/status"
cp -RL /usr/share/common-licenses "$R/usr/share/common-licenses"
for d in /usr/share/doc/*/; do
  p=$(basename "$d")
  if [ -f "$d/copyright" ]; then mkdir -p "$R/usr/share/doc/$p" && cp -L "$d/copyright" "$R/usr/share/doc/$p/"; fi
done
ROOTDIR=$R sh release/install-into-rootfs.sh
cat "$R/usr/lib/os-release"
grep -qx 'VERSION_ID=2026.12.0' "$R/usr/lib/os-release" || fail "VERSION_ID"
grep -qx 'IMAGE_VERSION=2026.12.0-beta' "$R/usr/lib/os-release" || fail "IMAGE_VERSION"
grep -q '^BUILD_ID=' "$R/usr/lib/os-release" || fail "BUILD_ID"
grep -qx 'KHOJ_CHANNEL=beta' "$R/usr/lib/os-release" || fail "KHOJ_CHANNEL"
L=$R/usr/share/doc/khoj-os/LICENSES
for f in khoj-os.txt README.txt debian-packages.tsv third-party.tsv components.tsv; do
  [ -s "$L/$f" ] || fail "LICENSES/$f missing"
done
[ "$(wc -l < "$L/debian-packages.tsv")" -gt 100 ] || fail "too few Debian packages listed"
[ -s "$L/third-party/llama-cpp.txt" ] || fail "no llama.cpp licence text"
grep -q 'Written offer' "$L/README.txt" || fail "no written offer"
for f in index.html about.js about.css os-release licences/third-party.tsv i18n/en.json; do
  [ -s "$R/usr/share/khoj-os/www/about/$f" ] || fail "About page file $f missing"
done

echo "== sources.py and sbom.py"
python3 release/sources.py manifest --deploy "$R" --tag v2026.12.0-beta --version 2026.12.0 --channel beta \
  --commit "$(git rev-parse HEAD)" --out "$T/dist"
for f in source-manifest.tsv source-manifest.json SOURCES.md WRITTEN-OFFER.txt licence-flags.md; do
  [ -s "$T/dist/$f" ] || fail "$f missing"
done
grep -q 'https://snapshot.debian.org/package/' "$T/dist/source-manifest.tsv" || fail "no snapshot URLs"
cat > "$T/syft.json" <<'EOF'
{"spdxVersion": "SPDX-2.3", "SPDXID": "SPDXRef-DOCUMENT", "name": "x", "documentDescribes": ["SPDXRef-Root"],
 "packages": [{"name": "root", "SPDXID": "SPDXRef-Root", "downloadLocation": "NOASSERTION"}], "relationships": []}
EOF
python3 release/sbom.py --in "$T/syft.json" --third-party "$L/third-party.tsv" --components "web tutor" \
  --version 2026.12.0 --tag v2026.12.0-beta --commit "$(git rev-parse HEAD)" --out "$T/sbom.json"
jq -e '[.packages[].name] | index("khoj-os-web") and index("llama.cpp llama-server (built from source in CI)")' \
  "$T/sbom.json" >/dev/null || fail "SBOM lacks our components"

echo "== sources.py check-rebuilt (a +khoj package needs its source package and our patches)"
M=$T/rebuilt.tsv; mkdir -p "$T/rs"
printf 'package\tversion\tarchitecture\tsource\tsource_version\tsection\torigin\tsource_url\tlicences\n' > "$M"
printf 'libgovarnam1\t1.9.0-2+khoj1\tamd64\tgovarnam\t1.9.0-2+khoj1\tlibs\tkhoj\tx\tAGPL-3.0\n' >> "$M"
if python3 release/sources.py check-rebuilt --manifest "$M" --sources-dir "$T/rs"; then
  fail "an AGPL rebuilt package without its source passed"
fi
: > "$T/rs/govarnam_1.9.0-2.dsc"; : > "$T/rs/govarnam_1.9.0.orig.tar.gz"; : > "$T/rs/govarnam_1.9.0-2.debian.tar.xz"
if python3 release/sources.py check-rebuilt --manifest "$M" --sources-dir "$T/rs"; then
  fail "a rebuilt package without Khoj's patch (lang/govarnam/*.patch) passed"
fi
for p in lang/govarnam/*.patch lang/ci/build-govarnam.sh; do [ ! -f "$p" ] || cp "$p" "$T/rs/"; done
python3 release/sources.py check-rebuilt --manifest "$M" --sources-dir "$T/rs" || fail "complete source was refused"
# cage (MIT) is held to the same rule; --fill copies Khoj's patches and build script from the repo.
printf 'cage\t0.2.0-2+khoj1\tamd64\tcage\t0.2.0-2+khoj1\tx11\tkhoj\tx\tMIT\n' >> "$M"
: > "$T/rs/cage_0.2.0-2.dsc"; : > "$T/rs/cage_0.2.0.orig.tar.gz"; : > "$T/rs/cage_0.2.0-2.debian.tar.xz"
if python3 release/sources.py check-rebuilt --manifest "$M" --sources-dir "$T/rs"; then
  fail "cage without lang/cage/*.patch passed"
fi
python3 release/sources.py check-rebuilt --manifest "$M" --sources-dir "$T/rs" --fill || fail "--fill did not complete cage"
for f in ime-relay.patch touchpad-tap.patch build-cage.sh; do
  if [ -f "lang/cage/$f" ] || [ -f "lang/ci/$f" ]; then [ -f "$T/rs/$f" ] || fail "--fill did not copy $f"; fi
done
# labwc keeps its build scripts beside its patches (a11y/labwc/*.sh); they ship too.
printf 'labwc\t0.8.3-1+khoj1\tamd64\tlabwc\t0.8.3-1+khoj1\tx11\tkhoj\tx\tGPL-2.0\n' >> "$M"
: > "$T/rs/labwc_0.8.3-1.dsc"; : > "$T/rs/labwc_0.8.3.orig.tar.gz"; : > "$T/rs/labwc_0.8.3-1.debian.tar.xz"
python3 release/sources.py check-rebuilt --manifest "$M" --sources-dir "$T/rs" --fill || fail "--fill did not complete labwc"
for f in a11y/labwc/*.sh; do [ ! -f "$f" ] || [ -f "$T/rs/${f##*/}" ] || fail "--fill did not copy $f"; done

echo "== thirdparty.py: the browser's source is its release tag, not its package version"
R=$T/tp; mkdir -p "$R/release"; echo "BSD" > "$R/LICENSE"
printf 'khoj-browser\tKhoj browser\tdeb:khoj*\tsoftware\tBSD-3-Clause\thttps://example.invalid/tree/v{version}\tlocal:LICENSE\tok\t-\n' \
  > "$R/release/third-party.tsv"
python3 release/thirdparty.py resolve --repo "$R" --out "$R/out.tsv" --licences "$R/lic" --version 2026.12.0-dev \
  --browser-version 0.3.0
grep -qx 'deb:khoj\* https://example.invalid/tree/v0.3.0' < <(awk -F'\t' '$1 == "khoj-browser" { print $3, $6 }' "$R/out.tsv") \
  || fail "browser row: $(awk -F'\t' '$1 == "khoj-browser"' "$R/out.tsv")"

echo "== notice.py"
mkdir -p "$T/src" && : > "$T/src/piper_tts-1.9.2.tar.gz"
python3 release/notice.py --repo . --third-party "$L/third-party.tsv" --version 2026.12.0 --tag v2026.12.0-beta \
  --commit "$(git rev-parse HEAD)" --sources-dir "$T/src" > "$T/NOTICE.txt"
grep -q 'piper_tts-1.9.2.tar.gz' "$T/NOTICE.txt" || fail "NOTICE lacks the attached sources"
grep -q 'lang/LICENSES.md' "$T/NOTICE.txt" || fail "NOTICE lacks lang/LICENSES.md"
grep -q 'IIT Madras' "$T/NOTICE.txt" || fail "NOTICE lacks the voice notices"
if grep -q 'NCERT-All-Rights' "$T/NOTICE.txt"; then fail "NOTICE lists a restricted part as included"; fi

echo "== gpg-sign.sh (a throwaway key made here; the real one is only in the secret)"
F=$T/fake; mkdir -p "$F/release/ci" "$F/updates/keys"; cp release/ci/gpg-sign.sh "$F/release/ci/"
printf 'abc  khoj-os.img.zst\n' > "$F/SHA256SUMS"
export GNUPGHOME=$T/gnupg-test; mkdir -m 0700 "$GNUPGHOME"
gpg --batch --quiet --passphrase '' --quick-gen-key 'Khoj selftest' ed25519 sign never
testkey=$(gpg --batch --armor --export-secret-keys 'Khoj selftest')
rc=0; KHOJ_SIGNING_KEY='' bash "$F/release/ci/gpg-sign.sh" "$F/SHA256SUMS" || rc=$?
[ "$rc" = 2 ] || fail "no key must exit 2 (got $rc)"
rc=0; KHOJ_SIGNING_KEY=$testkey bash "$F/release/ci/gpg-sign.sh" "$F/SHA256SUMS" || rc=$?
[ "$rc" = 1 ] || fail "a key not in updates/keys/ must be refused (got $rc)"
gpg --batch --armor --export 'Khoj selftest' > "$F/updates/keys/test.asc"
KHOJ_SIGNING_KEY=$testkey bash "$F/release/ci/gpg-sign.sh" "$F/SHA256SUMS" || fail "signing with a trusted key failed"
gpg --dearmor < "$F/updates/keys/test.asc" > "$T/k.gpg"
gpgv --keyring "$T/k.gpg" "$F/SHA256SUMS.asc" "$F/SHA256SUMS" || fail "gpgv does not accept SHA256SUMS.asc"
unset GNUPGHOME testkey

echo "== promote-gate.sh"
KHOJ_HEALTH_URL='' bash release/ci/promote-gate.sh beta 2026.12.0-beta || fail "no URL must not block"
# Port 9 (discard) refuses: release-gate.py exits 3 ("could not ask"), which blocks unless overridden.
if KHOJ_HEALTH_URL=http://127.0.0.1:9 bash release/ci/promote-gate.sh beta 2026.12.0-beta; then
  fail "an unreachable receiver must block"
fi
KHOJ_HEALTH_URL=http://127.0.0.1:9 bash release/ci/promote-gate.sh dev 2026.12.0-dev true || fail "override must pass"
rm -rf release/out

echo "== guard.py: a clean tree passes"
D=$T/part/ostree/deploy/khoj/deploy/0123.0
mkdir -p "$D/usr/share/khoj-os/books" "$D/usr/etc" "$D/usr/lib/systemd/system" "$T/efi/EFI"
echo '{"version":1,"books":[{"files":[{"name":"x.pdf","sha256":"'"$(printf 'pdf' | sha256sum | cut -c1-64)"'","size":3}]}]}' \
  > "$D/usr/share/khoj-os/books/books-manifest.json"
: > "$D/usr/etc/machine-id"
printf 'root:!*:20000:0:99999:7:::\nstudent:!:20000::::::\n' > "$D/usr/etc/shadow"
echo 'ExecStart=/usr/bin/khoj-web' > "$D/usr/lib/systemd/system/khoj-web.service"
# A loopback proxy like khoj-wiki-proxy is not a test hook; a PEM BEGIN line inside a program is not a key.
echo 'ExecStart=/usr/lib/systemd/systemd-socket-proxyd 127.0.0.1:8774' > "$D/usr/lib/systemd/system/khoj-wiki-proxy.service"
mkdir -p "$D/usr/lib/x86_64-linux-gnu"; pk='PRIVATE'
printf '\177ELF\0\0-----BEGIN %s KEY-----\0%%s\0' "$pk" > "$D/usr/lib/x86_64-linux-gnu/libpem-reader.so"
sudo python3 release/guard.py --scan "$T/part" --scan "$T/efi" --allowlist release/guard-allowlist.txt \
  --report "$T/guard.md" || fail "the clean tree did not pass"

echo "== guard.py: each planted problem is caught"
plant() { # CHECK PATH CONTENT
  local f=$D/$2
  mkdir -p "$(dirname "$f")"; printf '%b' "$3" > "$f"
  local out
  if out=$(sudo python3 release/guard.py --scan "$T/part" --allowlist release/guard-allowlist.txt 2>&1); then
    echo "$out"; fail "$1 in $2 was not caught"
  fi
  grep -q "($1)" <<< "$out" || { echo "$out"; fail "$1 in $2 was reported as something else"; }
  rm -f "$f"
  echo "caught $1 in $2"
}
# Planted strings are built from pieces, so this file does not match the repo's own scans.
re_='re'; notice="not to be ${re_}published"; users='Users'; gh_='gh'; pk='PRIVATE'

plant ncert-text usr/share/khoj-os/www/page.txt "Science, Class 8\n\xc2\xa9 NCERT $notice\n"
plant ncert-text usr/share/khoj-os/www/blob.bin "\x00\x01 Reprint 2025-26 \x00 National Council of Educational Research"
plant ncert-hash usr/share/doc/manual.pdf "pdf"
plant ncert-file usr/share/khoj-os/books/pdf/fecu101.pdf "x"
plant ncert-file usr/share/khoj-os/books/index/manifest.json "{}"
plant restricted usr/share/khoj-os/lang/voices/hi_IN-priyamvada-medium.onnx "x"
plant test-only usr/lib/khoj-os-test/khoj-session "x"
plant test-only usr/lib/systemd/system/khoj-kiosk.service "ExecStart=/x --remote-debugging-port=9222\n"
plant test-only usr/lib/systemd/system/khoj-test-fwd-web.socket "[Socket]\nListenStream=0.0.0.0:18730\n"
plant private-path usr/share/khoj-os/www/x.js "const p = '/$users/someone/khoj';\n"
plant secret usr/share/khoj-os/key.pem "-----BEGIN OPENSSH $pk KEY-----\n$(printf '%070d' 0 | tr 0 A)\n"
plant secret usr/lib/khoj-os/conf.env "TOKEN=${gh_}p_$(printf '%036d' 0 | tr 0 a)\n"
plant secret usr/etc/ssh/ssh_host_ed25519_key "x"
plant secret usr/share/khoj-os/.env "x"
cp "$D/usr/etc/shadow" "$T/shadow"
d='$'
plant secret usr/etc/shadow "root:${d}6${d}salt${d}hash:20000:0:99999:7:::\n"
cp "$T/shadow" "$D/usr/etc/shadow"
plant secret usr/etc/machine-id "0123456789abcdef0123456789abcdef\n"
: > "$D/usr/etc/machine-id"
echo "selftest: all passed"
