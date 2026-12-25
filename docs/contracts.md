# Component contracts

Khoj OS is built by several pieces of work in parallel. Each piece owns one folder and talks to the others only through the
contracts below. To change a contract, edit this file in the same pull request and say so in the PR description.

## How changes land

There are no pull requests. Every change is pushed straight to `main`:

```sh
git fetch origin && git rebase origin/main && git push origin HEAD:main
```

- Never force-push.
- Each component's workflow runs on pushes to `main` that touch its folder.
- If a push breaks `main`, fix it in the next push.
- Reviews happen on the commits after they land.

## Folders and owners

| Folder | What it is |
|---|---|
| `recipes/`, `scripts/`, `overlay/`, `.github/workflows/build.yml` | Image build, boot test, integration of every component |
| `policyd/` | `khoj-policyd`, the device policy daemon (Go) |
| `web/` (except `web/www/setup/`, `web/www/guardian/`, `web/www/blocked/`) | `khoj-web`, a small local web server (Go), plus the student home and books UI |
| `web/www/setup/`, `web/www/guardian/`, `web/www/blocked/` | First-boot onboarding, parent linking, guardian PIN screen, time-over screen |
| `dashboard/` | Device-policy extension and parent dashboard UI for the self-hosted Khoj dashboard (Go) |
| `apps/`, `.github/workflows/apps.yml` | Offline Wikipedia (`apps/wiki/`, kiwix-serve) and offline coding (`apps/coding/`, Python and blocks) |

Each component has its own workflow, `.github/workflows/<component>.yml`, running its tests on pushes to `main`.

To get into the image, each component provides `<folder>/install-into-rootfs.sh`. The image build runs it with `ROOTDIR` set
to the image root, before the OSTree commit. The script may only copy files into `$ROOTDIR/usr/...` and enable systemd units.
It may not write to `/etc` or `/var`; use `/usr/lib/...`, tmpfiles.d and sysusers.d instead. Before debos runs, the image
workflow runs `<folder>/ci-prebuild.sh` if it exists (from the repo root, on the Ubuntu runner, with Go installed). Use it to build
Go binaries (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`) into `<folder>/bin/`, or to fetch and prepare data. The image build then
copies the repo into the build, and the install script uses those outputs. Nothing is built or tested on developer machines:
only in GitHub Actions.

## Local services (on the device, bound to 127.0.0.1 only)

| Service | Address | Owner |
|---|---|---|
| `khoj-web` static UI and books | `http://127.0.0.1:8730/` | `web/` |
| `khoj-policyd` HTTP API (for local UI) | `http://127.0.0.1:8731/` | `policyd/` |
| `khoj-policyd` admin socket | `/run/khoj/policyd.sock` | `policyd/` |
| Tutor (later) | `http://127.0.0.1:8733/` | later |
| Offline Wikipedia (`khoj-wiki.service`, kiwix-serve) | `http://127.0.0.1:8734/` | `apps/wiki/` |
| Offline coding (`khoj-coding.service`, static files) | `http://127.0.0.1:8735/` | `apps/coding/` |

`khoj-web` URL layout:

| Path | What it serves |
|---|---|
| `/` | Student home: tiles for Books, Ask, Wikipedia (later), Coding (later) and Settings |
| `/books/` | Offline NCERT books and search |
| `/setup/` | First-boot onboarding, shown until onboarding is finished |
| `/guardian/` | Local guardian PIN screen, and link or unlink with a dashboard |
| `/blocked` | The "Computer time is over" screen |

The kiosk opens `http://127.0.0.1:8730/`. Before onboarding is finished, `khoj-web` redirects `/` to `/setup/`. It checks with
`GET http://127.0.0.1:8731/v1/state`. `khoj-web` also proxies `/api/policyd/*` to `http://127.0.0.1:8731/*`, so the UI
stays same-origin.

## Offline apps (`apps/`)

Both apps are local services that the shell opens (in a full-screen view or an iframe). Both bind to 127.0.0.1 only,
run as hardened systemd units (`DynamicUser`, read-only system, loopback-only IP access, no capabilities) enabled for
`multi-user.target`, and work with no network.

**Offline Wikipedia, `http://127.0.0.1:8734/`** (app id `khoj-wiki`)
- kiwix-serve from the official kiwix-tools static release, pinned by version and sha256: `/usr/lib/khoj-os/wiki/kiwix-serve`.
- ZIM files in `/usr/share/khoj-os/wiki/`, listed in `/usr/share/khoj-os/wiki/zims.list`. Only listed files are served.
- `/` is the Kiwix library page, `/content/<file name without .zim>/` a book, and
  `/search?content=<book>&pattern=<words>` Kiwix full-text search. External links are blocked.
- The default image has Hindi Wikipedia mini. Larger sets (Simple English, Hindi with pictures, school subject
  selections) are chosen at build time with `KHOJ_WIKI_SETS`; see `apps/wiki/zims.tsv`.
- SafeSearch: only Wikipedia selections pinned in `apps/wiki/zims.tsv` can get into the image. The prebuild refuses any
  ZIM whose name is not a Hindi or English Wikipedia selection, or whose own metadata tags it as explicit content.

**Offline coding, `http://127.0.0.1:8735/`** (app id `khoj-coding`)
- Static files in `/usr/share/khoj-os/apps/coding/`, served by `/usr/lib/khoj-os/coding/khoj-coding` (Go). A separate
  server, not khoj-web, because Pyodide needs `application/wasm` and a CSP that allows WebAssembly. The same folder can
  be served by khoj-web later without changes, since every path in it is relative.
- `/` chooses an app, `/python.html` is the Python playground (Pyodide, in a Web Worker), `/blocks.html` is block coding
  (Blockly, making Python that runs in Pyodide). `?lang=en|hi` sets the language and `?lesson=<id>` the lesson.
- Pages may be framed only by `http://127.0.0.1:8730` (CSP `frame-ancestors`).
- Colours, fonts and sizes are CSS variables in `css/tokens.css`, to be replaced by the shared design system in
  `web/www/shared/`.

**If a download fails at build time,** `ci-prebuild.sh` warns and leaves that app out, and `install-into-rootfs.sh`
exits 0 without installing it, so the image still builds. `KHOJ_STRICT=1` makes these failures fatal (used by `apps.yml`).

## khoj-policyd HTTP API (v1, JSON)

- `GET /v1/state` returns
  `{ "onboarded": bool, "mode": "home"|"school", "language": "en"|"hi", "linked": bool, "dashboard_url": string|null, "device_id": string, "device_name": string, "policy": Policy, "now_allowed": bool, "next_change": RFC3339|null }`
- `POST /v1/onboarding` with `{ "mode", "language", "device_name", "guardian_pin" }` marks the device onboarded. The PIN is
  stored only as a salted PBKDF2-SHA256 hash.
- `POST /v1/link/start` with `{ "dashboard_url" }` returns `{ "qr_payload": string, "pairing_hint": string, "expires_at" }`.
  This is the QR flow: the parent scans the QR code on a phone, signs in to their dashboard and approves the device.
  `GET /v1/link/status` returns `{ "state": "waiting"|"linked"|"expired"|"error" }`.
- `POST /v1/link/code` with `{ "dashboard_url", "pairing_code" }` is the code flow. The code is made on the dashboard and typed
  on the device. It uses the browser's existing pairing protocol (`docs/dashboard-protocol.md` in khoj-browser).
- `POST /v1/unlink` with `{ "guardian_pin" }` unlinks the device.
- `PUT /v1/policy` with `{ "guardian_pin", "policy" }` sets the policy locally. This is only allowed when the device is not linked.
- `POST /v1/pin/check` with `{ "guardian_pin" }` returns `204` if the PIN is right. The guardian screen uses it to unlock, and
  it counts towards the same wrong-PIN limit as every other write.
- `POST /v1/extend` with `{ "guardian_pin", "minutes" }` (5 to 120; the time-over screen sends 30) allows the computer for that
  many more minutes today, cancels a pending shutdown and returns the new `/v1/state` body.
- `GET /v1/state` also returns `"shutdown_at": RFC3339|null`: when the computer will power off during the 5-minute grace
  period, otherwise `null`. The time-over screen counts down to it.
- Every write except onboarding needs `{ "guardian_pin" }`, or must come from the admin socket. That includes
  `/v1/link/start` and `/v1/link/code`.
- Errors are `{ "error": "<code>" }` with a matching HTTP status. The UI relies on these codes:
  - `403 pin_wrong`, optionally with `"attempts_left": int`;
  - `429 rate_limited` with `"retry_after": seconds` (and a `Retry-After` header) after too many wrong PINs;
  - `404 code_invalid` for an unknown, used or expired pairing code;
  - `502 dashboard_unreachable` when the dashboard cannot be reached;
  - `409 already_onboarded`, `409 linked` (for `PUT /v1/policy` on a linked device), `409 not_linked`, `400 bad_request`.

### Policy (device policy, set on the dashboard or locally behind the PIN)

```json
{
  "version": 1,
  "install_allowed": false,
  "run_hours": [ { "days": ["mon","tue","wed","thu","fri"], "start": "06:00", "end": "21:00" } ],
  "daily_limit_minutes": null,
  "allowed_apps": ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"],
  "blocked_sites": [], "allowed_sites_only": false,
  "safe_search": true,
  "exam_mode": false
}
```

`khoj-policyd` enforces the policy below the browser:
- **Run hours and daily limit:** outside the allowed hours it shows `khoj-web` `/blocked`, and after a 5-minute grace period it
  powers the computer off.
- **Install lock:** it blocks Flatpak installs and app changes.
- **Allowed apps:** only listed apps can start.
- **Browser policy:** it writes `/etc/khoj/policies/managed/khoj-os.json` (Chromium policy format) for sites, SafeSearch and
  exam mode.
- **DNS filtering:** it applies a DNS filter and nftables rules.

## Dashboard device-policy endpoints (added to the self-hosted dashboard)

All under the existing dashboard base URL. Device requests use the device token returned at linking.

- `POST /api/devices/claim/start` (device) with `{ "device_id", "device_name" }` returns `{ "claim_token", "qr_url", "expires_at" }`.
  `qr_url` is `<dashboard>/link?c=<claim_token>`.
- `GET /link?c=...` is the parent's page, opened on a phone after scanning. The parent signs in and approves the device.
- `GET /api/devices/claim/status?c=...` (device) returns `{ "state", "device_token"? }`.
- `GET /api/devices/policy` (device, `Authorization: Bearer <device_token>`) returns `Policy` plus an `ETag`. The device polls
  every 5 minutes and keeps working offline with the last policy it received.
- `PUT /api/devices/{id}/policy` (guardian session) sets the policy.
- `POST /api/devices/usage` (device) sends daily totals only (minutes per day), as in the browser's ADR 0010. Nothing else is sent.

## Privacy rules (all components)

- There is no Khoj cloud and no telemetry. Nothing leaves the device except to the dashboard the family or school links,
  and that is limited to the endpoints above.
- No browsing history, screenshots, keystrokes or questions are sent anywhere.
- Logs stay on the device. A guardian can erase them.
- Public repo: never commit personal names, emails, local paths, keys or unpublished project details.
