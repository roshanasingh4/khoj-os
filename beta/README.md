# beta/: Send feedback, Software updates and health counts

The beta programme's code: the **khoj-beta** service on every computer, and the **feedback receiver** the project runs.
For testers and the programme itself, see [`docs/beta/`](../docs/beta/README.md). Contracts: `docs/contracts.md`,
"Beta programme".

```
beta/
  scrub/      the personal-data scrubber (shared by the computer and the receiver), with sample journals in testdata/
  report/     the report formats: feedback, the saved-file wrapper, daily health counts
  device/     khoj-beta, 127.0.0.1:8756 (Go, stdlib only)
  server/     khoj-feedback-receiver: reports to private GitHub issues, the USB upload page, health totals
  www/        the pages: /feedback/ (Send feedback) and /updates/ (Settings > Software updates);
              their strings are in www/i18n/<code>.json, one catalog for both (docs/i18n.md)
  systemd/    khoj-beta.service (DynamicUser, hardened), its socket and health timer, and the polkit rule
  launcher/   the launcher entry and .desktop files
  tests/      Playwright flow test (CI only)
  release-gate.py   reads the health totals for a release decision
```

## On the computer: khoj-beta

`khoj-beta.service` runs as a dynamic user with the `systemd-journal` group (to read error lines for the system
report), loopback only, with the same host, origin and CSP rules as the other local services. It is not started at
boot: `khoj-beta.socket` starts it on the first request, and `khoj-beta-health.timer` about once an hour so the
opt-in health counts are still sent. It exits after 10 minutes without a request, but not while a prepared report
waits for Send. It serves:

| Path | What |
|---|---|
| `/feedback/` | **Send feedback**: what it is about, the person's words, an optional picture, then the whole report to check before Send or *Save to a USB stick* |
| `/updates/` | **Software updates** in Settings: version, channel, last check, *Check for updates*, *Restart now*, the channel lane, the opt-in health counts |
| `GET /api/feedback/v1/config` | `{ sending, exam_mode, ... }` |
| `POST /api/feedback/v1/prepare` | builds and scrubs the report, re-encodes the picture (no metadata); returns `{ id, sha256, bytes, payload, file_name, needs_consent }`. Needs `screenshot_consent` with a picture; refused in exam mode |
| `POST /api/feedback/v1/send` | `{ id, sha256, guardian_pin? }`: sends exactly the prepared bytes to `FEEDBACK_URL/v1/feedback` |
| `POST /api/feedback/v1/file` | `{ id, sha256, guardian_pin? }`: the same report as a saved file (`khoj-feedback-<date>-<id>.json`) |
| `POST /api/feedback/v1/send-file` | `{ file, guardian_pin? }`: sends a saved file (from a USB stick) |

**Consent at the moment of sending.** A report with the person's own words or a picture (`needs_consent`) is sent or
saved only with the guardian PIN (the school admin PIN on a school computer), checked with khoj-policyd's
`POST /v1/pin/check` (`403 consent_required` without one; `pin_wrong` and `rate_limited` pass through). The category
and the scrubbed system report alone need no PIN; the page offers *Send only what it is about and the system report*.
| `GET /api/updates/v1/status` | version (khoj-update, else os-release), channel and who may change it, update state, last check |
| `POST /api/updates/v1/check` | starts `khoj-update.service` |
| `POST /api/updates/v1/channel` | `{ guardian_pin, channel, accept_risk }`; Canary needs `accept_risk`; via khoj-policyd `PUT /v1/update` (falls back to `PUT /v1/policy`) |
| `POST /api/updates/v1/restart` | `{ guardian_pin }`: when an update is staged, starts `khoj-update-approve.service` |
| `GET /api/health/v1`, `POST /api/health/v1/opt-in` | the health-count choice (guardian PIN), with yesterday's counts as they would be sent |

Settings: `/usr/lib/khoj-os/beta/beta.conf`, overridden by `/etc/khoj/beta.conf`:

```sh
FEEDBACK_URL=https://feedback.example.org   # the receiver; empty = Save to a USB stick only
HEALTH_URL=                                 # default: FEEDBACK_URL
```

The image ships with `FEEDBACK_URL` empty until the owner runs a receiver (below); then set it in `beta/beta.conf`.

Build and install (CI and the image build only): `beta/ci-prebuild.sh` builds `beta/bin/khoj-beta`;
`beta/install-into-rootfs.sh` installs it (and skips cleanly without the build).

## The feedback receiver (`beta/server/`)

One static Go binary. It accepts reports, checks them strictly (unknown fields, sizes, kinds), **scrubs every text
again**, and files each as an issue in a private GitHub repository, labelled `feedback`, `area:<category>`,
`channel:<channel>`, `from:<role>`, `lang:hi`, `via:usb` and `has-screenshot`. Pictures are committed to a branch of
the same private repository (default `screenshots`) and linked from the issue. It refuses to start filing into a
public repository unless `-allow-public-repo`, and then never files pictures.

| Path | What |
|---|---|
| `POST /v1/feedback` | a report, or a saved file. `{ issue, duplicate }`; a report id is filed once |
| `GET`, `POST /upload` | the upload page for volunteers (English and Hindi, no JavaScript): up to 20 saved files at once |
| `POST /v1/health` | daily health counts (added to totals, then dropped) |
| `GET /v1/health/summary?channel=&version=&days=` | totals per version, hidden below `-min-reports` |
| `/healthz` | liveness |

Limits: 30 reports an hour per address, 20 uploads an hour, 500 health reports an hour, at most `-issues-per-day`
(300) issues a day in all. Addresses are kept in memory only.

### Setting it up (owner)

Nothing here creates a token; do these steps yourself.

1. **A private repository** for the issues, for example `<owner>/khoj-os-feedback`. Private matters: reports are
   scrubbed, but pictures and free text are only ever filed in private.
   GitHub stores and processes the issues and pictures outside India; the notices and `docs/beta/` say so. Health
   counts never go to GitHub: they are totals in `health-totals.json` in the receiver's state folder.
2. **Credentials**, one of:
   - **A GitHub App** (preferred: short-lived tokens, not tied to a person). Create an App on the owner account with
     repository permissions **Issues: read and write**, **Contents: read and write** (pictures), **Metadata: read**,
     no webhook. Install it on the feedback repository only. Download a private key. You need the App id, the
     installation id (from the installation's URL) and the key file.
   - **A fine-grained personal access token**, resource owner the account that owns the repository, **only** the
     feedback repository, with the same three permissions, and an expiry date (remember to renew it).
3. **A small server** with a public HTTPS name. Build the receiver on a Linux machine or in CI
   (`cd beta && CGO_ENABLED=0 go build -trimpath -o khoj-feedback-receiver ./server`), copy it to
   `/usr/local/bin/`, put the token or key in `/etc/khoj-feedback-receiver/` (mode 0600, root), and use
   [`server/khoj-feedback-receiver.service`](server/khoj-feedback-receiver.service) behind a TLS proxy
   (set `KHOJ_TRUST_PROXY=1` only behind your own proxy). **Do not log IP addresses at the proxy**: turn its
   access log off (Caddy: no `log` directive for this site; nginx: `access_log off;`), or log without the client
   address. The receiver itself keeps addresses in memory only, for rate limits, and never writes them down. Environment:
   `KHOJ_FEEDBACK_REPO`, `KHOJ_GITHUB_TOKEN_FILE` or `KHOJ_GITHUB_APP_ID` + `KHOJ_GITHUB_APP_INSTALLATION_ID` +
   `KHOJ_GITHUB_APP_KEY_FILE`, `KHOJ_RECEIVER_STATE`, `KHOJ_SCREENSHOT_BRANCH`.
4. Check: `curl https://<host>/healthz`, then send one report from a test computer or with the Playwright test.
5. **Turn it on in the image:** set `FEEDBACK_URL=https://<host>` in `beta/beta.conf`.
6. **Release gate:** set the repository variable `KHOJ_HEALTH_URL=https://<host>` and, if you want other thresholds,
   `KHOJ_GATE_*` (see `docs/beta/health-signals.md`).
7. **Retention:** reports are promised to be kept at most 18 months (`docs/beta/what-we-collect.md`). Close and delete
   old issues, and prune the screenshots branch, at least once a year.

## Tests

CI only (`.github/workflows/beta.yml`): gofmt, vet, `go test -race`, a minute of fuzzing the scrubber, the PII check on
`scrub/testdata/journal-sample.jsonl` (planted names, Wi-Fi names, MAC and IP addresses, phone, Aadhaar and PAN
numbers, tokens and file names must all be gone, on the computer and on the receiver), the hardened service installed
on the runner, and the Playwright flows in English and Hindi, light and dark, with screenshots as the
`beta-screenshots` artifact.
