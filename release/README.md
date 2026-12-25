# Releases and licence compliance (`release/`)

How a Khoj OS release is made, what it contains, and how the licences of everything in the image are honoured. The
owner's one-time setup is in [`docs/releasing.md`](../docs/releasing.md).

## Versions and channels

- Versions are **`YYYY.MM.patch`**: the UTC year and month of the release, and a patch number that counts up from 0
  within the month across all channels (`2026.12.0`, `2026.12.1`, ...).
- Channels: **dev** (tag `v2026.12.1-dev`, a pre-release), **beta** (`v2026.12.2-beta`, a pre-release) and **stable**
  (`v2026.12.3`, a normal release). Each release is its own build; nothing is re-labelled.
- The image hook writes the version into `/usr/lib/os-release`:

  | Field | Example | Meaning |
  |---|---|---|
  | `VERSION_ID` | `2026.12.3` | the version |
  | `IMAGE_VERSION` | `2026.12.3-beta` | the version and channel (just the version on stable) |
  | `BUILD_ID` | `202612251030.62cfee4abc12` | UTC build time and commit |
  | `VERSION`, `PRETTY_NAME` | `2026.12.3 (beta)`, `Khoj OS 2026.12.3 (beta)` | for people |
  | `KHOJ_CHANNEL`, `KHOJ_COMMIT`, `KHOJ_RELEASED` | `beta`, full commit, `1` | for khoj-update and the About page |
  | `ID`, `ID_LIKE` | `khoj`, `debian` | |

  Builds that are not releases (build.yml, scheduled integration runs) say `KHOJ_RELEASED=0` and
  `IMAGE_VERSION=YYYY.MM.0-unreleased.<commit>`.
- `CHANGELOG.md` and the release notes come from the commit subjects since the previous release on the same channel
  (`changelog.py`): Conventional Commits (`fix(tutor): ...`) are grouped by type, and the component prefixes this repo
  uses (`lang: ...`, `Tutor: ...`) by component.

## The release workflow (`.github/workflows/release.yml`, run by hand)

1. **plan**: works out the next version and tag (`version.py`); stable needs `confirm_stable` = `publish stable`.
   A beta release promotes dev and a stable release promotes beta, so for those the **health gate** runs first
   (`ci/promote-gate.sh`, which runs `beta/release-gate.py` on the last release of the channel below, when the
   variable `KHOJ_HEALTH_URL` is set): "do not promote" always stops the release; "wait" (too little data, or no
   answer from the receiver) stops it unless `override_gate` is set. A stable release with no beta before it needs
   `override_gate` too.
2. **integration**: calls `integration.yml` with the version, so the release is exactly the image that was built and
   tested there: every component prebuild (strict downloads), the release image, its boot test under QEMU/KVM, and the
   end-to-end checks on the test image. If any of it fails, nothing is released.
3. **release**:
   - checks the boot test log and the e2e results again;
   - mounts the release image read-only and runs the **guards** (`guard.py`): no NCERT content (the page notice, reprint
     lines, known PDF hashes from `books-manifest.json`, NCERT file names, a books index), nothing restricted
     (non-commercial voices), no test hooks, no private paths, no secrets (private keys, tokens, credential files, SSH
     host keys, passwords, a machine-id). NCERT findings can never be allowlisted;
   - checks that `/usr/lib/os-release` carries this version;
   - writes the **source manifest** and **SOURCES.md**, the **written offer** and the **licence flags** (`sources.py`);
   - makes the **SBOM** with syft (SPDX 2.3 JSON: Debian packages, Go modules, Python and npm packages) and adds our
     components and the non-Debian parts (`sbom.py`);
   - attaches the GPL source that is not kept elsewhere (piper-tts, kiwix-tools, `*/out/sources/`; a release with
     `lang/` fails without the piper-tts source), the Debian sources of the copyleft parts named in
     `copyleft-sources.txt` (eSpeak NG, GoVarnam, fcitx5-varnam, speech-dispatcher) in every release, and optionally
     every Debian source package; Debian packages rebuilt with Khoj patches (`+khoj`, for example the AGPL
     govarnam) must have their source package and our patches in `<folder>/out/sources/` (`sources.py check-rebuilt`);
   - writes **NOTICE.txt** (`notice.py`): every non-Debian part with its licence and source, the attached source
     archives, and each component's `LICENSES.md` verbatim (the voice notices, the firmware terms);
   - writes `SHA256SUMS` over every asset and **signs it with cosign, keyless** (below), adds **build provenance**
     (`actions/attest-build-provenance`), publishes the GitHub release and commits `CHANGELOG.md` to main.
4. **update-channel**: runs `updates.yml` (job `publish`) to sign the OSTree commit inside the released image onto
   `khoj-os/amd64/<channel>`.

`dry_run` does steps 1 to 3 but publishes nothing; the assets (without the image) become a workflow artifact.

### Signing: cosign keyless, not minisign

`SHA256SUMS` is signed with **Sigstore cosign in keyless mode**: the release job gets a short-lived certificate from
Sigstore's Fulcio for its GitHub OIDC identity (`.github/workflows/release.yml@refs/heads/main` in this repository),
and the signature is recorded in the public Rekor transparency log. The bundle is `SHA256SUMS.sigstore.json`.

- There is **no signing key to create, store, rotate or leak**, and no secret in the repo. A minisign key would be one
  more long-lived secret, and anyone who got it could sign images.
- A signature proves which workflow, repository, branch and commit made the file, and the transparency log makes any
  signing visible.
- OS updates on the computers are a different chain: `updates/` signs OSTree commits with its own GPG key, because a
  computer offline for years must check updates with a key it already has.

Check a download:

```sh
sha256sum -c --ignore-missing SHA256SUMS
cosign verify-blob SHA256SUMS --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp '^https://github.com/roshanasingh4/khoj-os/.github/workflows/release.yml@' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
gh attestation verify khoj-os.img.zst --repo roshanasingh4/khoj-os
# or with the Khoj OS key, as Khoj recovery does:
gpg --dearmor < updates/keys/khoj-os-updates.asc > khoj.gpg && gpgv --keyring ./khoj.gpg SHA256SUMS.asc SHA256SUMS
```

`SHA256SUMS.asc` is also signed (`ci/gpg-sign.sh`, secret `KHOJ_SIGNING_KEY`, the same key as the OS updates), because
a computer in recovery checks images offline with the key it already has, not with Sigstore. A split image is listed
both whole and by part, so `cat khoj-os.img.zst.part-* > khoj-os.img.zst` checks too.

## Release assets

| Asset | What it is |
|---|---|
| `khoj-os.img.zst` (or `.part-NNN`) | the disk image (8 GB GPT, UEFI and BIOS) |
| `SHA256SUMS`, `SHA256SUMS.sigstore.json`, `SHA256SUMS.asc` | checksums of every asset (and of the whole image, when it is split), their cosign bundle, and their GPG signature with the Khoj OS key (what Khoj recovery checks) |
| `khoj-os.spdx.json` | the SBOM (SPDX 2.3) |
| `source-manifest.tsv`, `.json` | every binary package, its source package and version, and the snapshot.debian.org URL |
| `SOURCES.md`, `WRITTEN-OFFER.txt` | how to get every source; the written offer |
| `third-party.tsv`, `licence-flags.md` | the non-Debian parts with their licences; what needs attention |
| `NOTICE.txt` | all notices in one file (third-party parts, attached sources, each component's `LICENSES.md`) |
| `guard-report.md`, `os-release`, `components.txt`, `CHANGELOG.md` | the guard results, the version, the components |
| `piper_tts-*.tar.gz`, `kiwix-tools-*.tar.xz`, ... | GPL source not kept by Debian |
| `copyleft-debian-sources.tar` | the Debian sources of `copyleft-sources.txt` (every release) |
| `debian-sources.tar.part-NNN` | every Debian source package (only with `attach_debian_sources`) |
| `khoj-browser-build-info.json` | the browser's build information (its Chromium version) |

## Licences in the image

`install-into-rootfs.sh` fills `/usr/share/doc/khoj-os/LICENSES/`: `khoj-os.txt`, `debian-packages.tsv` and each
Debian package's copyright file (`debian/<package>.txt`), `common/` (the full GPL, LGPL, Apache, MPL texts),
`third-party.tsv` and `third-party/<id>.txt` (fetched from the pinned upstream tag by `ci-prebuild.sh`),
`components/` (licence files kept in component folders and vendored libraries) and `README.txt` (how to get the source,
and the written offer). The About page, `http://127.0.0.1:8730/about/`, shows the version and all of this, in English
and Hindi.

**Adding something that is not a Debian package** (a model, a binary, a JS library): add a row to `third-party.tsv`
with its licence, its source, where its pinned version is read, and its terms. `restricted` means it must never be in a
public image; add a check to `guard.py` for it as well.

## Files

| File | What it does |
|---|---|
| `version.py` | next version and tag, previous tag, version checks |
| `changelog.py` | the changelog section; updates `CHANGELOG.md` |
| `ci-prebuild.sh`, `thirdparty.py` | `out/version.env`; the third-party versions and licence texts |
| `install-into-rootfs.sh` | os-release, `/usr/share/doc/khoj-os/LICENSES/`, the About page |
| `about/` | the About page (version and licences) |
| `third-party.tsv` | the non-Debian parts: licence, source, terms |
| `guard.py`, `guard-allowlist.txt` | the release guards |
| `sources.py` | source manifest, SOURCES.md, written offer, licence flags; fetching every Debian source |
| `sbom.py` | adds our components to syft's SBOM |
| `notes.py` | the release notes |
| `notice.py` | NOTICE.txt |
| `copyleft-sources.txt` | Debian source packages attached to every release |
| `ci/gpg-sign.sh` | `SHA256SUMS.asc` with the Khoj OS key, checked with gpgv as recovery does |
| `ci/promote-gate.sh` | the health gate before a promotion (`beta/release-gate.py`) |
| `ci/selftest.sh` | the tests (`.github/workflows/release-tools.yml`) |
