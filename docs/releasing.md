# Releasing Khoj OS

How to publish a release, and the one-time settings and secrets the repository owner must create. Nobody else
creates keys or changes these settings, and no key is ever committed. How the release workflow works:
[`release/README.md`](../release/README.md).

## One-time setup (owner)

Do these once, in this order. Each item says what breaks without it.

1. **Workflow permissions.** Settings, Actions, General, Workflow permissions: keep "Read repository contents and
   packages permissions" (every workflow asks for what it needs). Under "Actions permissions", allow the actions this
   repo uses: `actions/*`, `anchore/sbom-action/download-syft`, `sigstore/cosign-installer`.
   Without this, the release job cannot fetch syft or cosign.
2. **Let the release workflow push `CHANGELOG.md` to main.** If `main` has branch protection or a ruleset, add
   "GitHub Actions" (the `github-actions[bot]` app) to its bypass list for pushes, or the changelog commit fails (the
   release itself is still published).
3. **Protect release tags.** Settings, Rules, Rulesets, New tag ruleset: target `v*`, restrict deletions and updates
   (bypass: only you). A published tag must never move. Optionally turn on release immutability (Settings, General,
   Releases) so published assets cannot be replaced.
4. **Environments.** Settings, Environments: create **`release-stable`** with yourself as a required reviewer, and
   deployment branches limited to `main`. Every stable release then waits for your approval before anything is
   published. `release-prerelease` (dev and beta) is created on first use; you may add the same branch rule to it.
5. **The Khoj OS signing key** (one GPG key for OS updates and release checksums; docs/contracts.md, "Signing";
   `updates/README.md`, "The signing key"). On a computer you trust, not in CI: make the key, commit only the public
   key to `updates/keys/`, and store the private key as the repository secret **`KHOJ_SIGNING_KEY`**, with an offline
   backup. It signs the OSTree commits (`updates.yml`) and each release's `SHA256SUMS` as `SHA256SUMS.asc`
   (`release.yml`, and the v0.0.1-dev build in `integration.yml`). Khoj recovery and `khoj-lab-imaging` re-image only
   from a signed `SHA256SUMS`. Without the secret, `release.yml` refuses to publish (a dry run only warns), and no
   computer gets updates. Images built before the public key is committed refuse every update.
   The public key is committed: `updates/keys/khoj-os-updates.asc`, fingerprint
   `045FF61667843CFC000808F7ADC1AA63D3C5B87F`. So what remains is to make sure the secret holds its private key;
   `release/ci/gpg-sign.sh` refuses any other key.
6. **GitHub Pages** (for the update channel): Settings, Pages, Source: **GitHub Actions**. Without it, the
   `updates.yml` publish job cannot deploy the static deltas that computers download.
7. **Optional: a contact for source requests.** The written offer tells people to open an issue titled "Source
   request". If you also want to give a postal or email address, set the repository **variable** (not secret)
   `KHOJ_SOURCE_OFFER_CONTACT`; it is added to each release's notes and never committed to the repo.
8. **Optional: the health gate.** Once the beta feedback receiver runs (`beta/`), set the repository **variable**
   `KHOJ_HEALTH_URL` to its https base URL. Beta and stable releases then check the opt-in health counts of the
   release they promote (`beta/release-gate.py`). Without it there is no gate, only a warning.
9. **Nothing to do for image signing.** Images are signed with cosign keyless (GitHub OIDC and Sigstore), so there is
   no signing key or secret. Build provenance uses GitHub artifact attestations, which need no setup in a public repo.

Secrets and variables, all of them:

| Name | Kind | Used by | Made by |
|---|---|---|---|
| `KHOJ_SIGNING_KEY` | secret | `updates.yml` (publish), `release.yml` and `integration.yml` (`SHA256SUMS.asc`) | the owner, once (step 5) |
| `PRIVACY_DENYLIST` | secret | `lint.yml` (privacy scan) | the owner (already in use) |
| `KHOJ_SOURCE_OFFER_CONTACT` | variable, optional | `release.yml` | the owner (step 7) |
| `KHOJ_HEALTH_URL` | variable, optional | `release.yml`, `release/ci/promote-gate.sh` | the owner (step 8) |

Not in this repository: each **dashboard deployment** needs its own Web Push key, `KHOJ_VAPID_PRIVATE_KEY` (secret) and
`KHOJ_VAPID_SUBJECT`, set by whoever runs that dashboard in its deploy environment (see `dashboard/MERGING.md`,
"For the operator: the VAPID key"). CI makes a throwaway key; no repository secret is needed or wanted.

## Publishing a release

Actions, **Release**, Run workflow, on `main`:

- **channel**: `dev` for a development build, `beta` for testing in a few homes or labs, `stable` for everyone.
- **confirm_stable**: for stable only, type `publish stable`. A stable release also waits for the `release-stable`
  environment approval.
- **dry_run**: builds, tests and checks everything and keeps the assets (without the image) as a workflow artifact,
  but publishes nothing. Use it before the first release of a month or after big changes.
- **publish_update**: also publish the OSTree commit to the channel's update ref (on by default).
- **attach_debian_sources**: attach a copy of every Debian source package (a few GB). Recommended for stable, so the
  source stays available from the same place as the image even if a mirror goes away.

A release fails, and nothing is published, if: any integration job fails (the build, a prebuild download, the release
image's boot test, the end-to-end checks); NCERT content, a restricted file, a test hook, a private path or a secret is
found in the release image; or the image does not carry the release's version.

## Before a stable release

- Read `licence-flags.md` of the beta you are promoting: firmware, model weights and copyleft parts. A new model (the
  fine-tuned tutor) needs its licence checked and a row in `release/third-party.tsv`.
- Make sure `updates/keys/` has the public key, and that the beta updated a test computer from the previous stable.
- Run with **attach_debian_sources**.
- Look at the health gate in the plan job's summary. Use `override_gate` only for "wait", and only if you know why
  there is too little data; "do not promote" cannot be overridden.
- Keep every release's assets for at least three years after the last copy is distributed (the written offer). Do
  not delete old releases; mark them as superseded in their notes instead.

## If something goes wrong

- **A guard finds something**: the job summary has the guard report (file and check, never the matched text). Fix
  the component that put it there. Only non-NCERT checks can be allowlisted, in `release/guard-allowlist.txt`, with a
  comment saying why the match is not a secret, private data or test code.
- **A bad release is out**: do not delete the tag. For stable, publish a fixed patch release (the next
  `YYYY.MM.patch`); for the update channel, `updates.yml` can halt the rollout (see `updates/README.md`). Edit the bad
  release's notes to say what was wrong.
