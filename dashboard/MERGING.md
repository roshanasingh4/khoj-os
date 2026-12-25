# Merging into the Khoj dashboard server

This module adds Khoj OS device policies to the self-hosted Khoj dashboard (`server/` in the khoj-browser repository):
linking a Khoj OS computer with a QR code, its rules (device policy), daily computer time, and unlinking. It runs on its
own (`cmd/khoj-os-dashboard`) so it can be tested and demonstrated here, but it is written to be dropped into
`server/internal/...` with the same package names, store interface, templates and style.

## What is new, and what is a copy

Go's `internal` rule stops one module importing another's internal packages, so the pieces of the server that this code
needs are copied here, trimmed. **Do not merge the copies**; the server already has them.

| Path here | Status | Goes to (in `server/`) |
|---|---|---|
| `internal/policy/` | new | `internal/policy/` |
| `internal/store/devicepolicy.go` | new | `internal/store/devicepolicy.go` |
| `internal/store/sqlite/devicepolicy.go`, `commands.go` | new | `internal/store/sqlite/` |
| `internal/store/sqlite/migrations/0004_os_devices.sql` | new | `internal/store/sqlite/migrations/`, renumbered after the last migration there |
| `internal/store/sqlite/migrations/0005_os_consent.sql` | new | the same, after 0004: the guardian's consent record on `os_devices` |
| `internal/store/sqlite/migrations/0006_os_commands.sql` | new | the same, after 0005: instant commands, remote state, per-app usage |
| `internal/api/devicepolicy.go`, `commands.go` | new | `internal/api/` |
| `internal/web/handlers_osdevices.go` | new | `internal/web/` |
| `i18n/*.json` (the catalogs), `i18n/catalog.go` | new | merge the keys into the server's catalogs; the server loads them with the `i18n` module (`../i18n`, docs/i18n.md) |
| `internal/web/templates/link.html`, `computers.html`, `computer.html` | new | `internal/web/templates/` |
| `internal/web/static/osdevices.css`, `osdevices.js` | new | `internal/web/static/` |
| `internal/web/handlers_help.go`, `templates/help.html`, `help_guide.html`, `static/help.css`, `internal/server/help_test.go` | new (help pages) | `internal/web/`, `internal/server/`; the guides module `docs/guides` is vendored into the server or required from this repo |
| `internal/notify/` (Web Push, VAPID, fan-out, weekly summary, the store observer, the requests.Notifier) | new | `internal/notify/` |
| `internal/store/notify.go`, `internal/store/sqlite/notify.go`, `migrations/0010_os_notify.sql` | new | `internal/store/`, `internal/store/sqlite/`, renumbered after the last migration |
| `internal/server/pinreset_test.go`, `migrations/0011_os_pin_reset.sql` | new | Forgotten PIN: `os_pin_reset` and `set_pin` (rebuilt `os_commands` with `pin_hash`, `requested_at`); renumbered after the last migration |
| `internal/api/notify.go`, `internal/web/handlers_notify.go`, `icons.go`, `pwa/sw.js`, `templates/notifications.html`, `offline.html`, `static/notify.css`, `notify.js`, `pwa.js` | new (notifications and the installable app) | `internal/api/`, `internal/web/` |
| `internal/server/server_test.go`, `commands_test.go` | new tests | `internal/server/osdevices_test.go` (adapt `newEnv` to the server's) |
| `internal/auth`, `ratelimit`, `hostname`, `clientip` | copies | already there |
| `internal/store/store.go`, `internal/store/sqlite/sqlite.go`, `migrations/0001_init.sql` | trimmed copies | already there |
| `internal/api/api.go`, `internal/web/web.go`, `i18n.go`, `i18n_test.go`, `handlers_auth.go` | trimmed copies (`i18n.go` now loads the catalogs) | already there |
| `internal/web/templates/layout.html`, `login.html`, `error.html`, `static/style.css`, `favicon.svg` | redesigned (see below) | replace the server's, keeping its own pages' blocks |
| `internal/web/static/app.js`, `logo.svg` | copies | already there |
| `internal/server/server.go`, `cmd/khoj-os-dashboard` | standalone only | not merged |

After copying, replace the import path `github.com/roshanasingh4/khoj-os/dashboard/internal/` with
`github.com/roshanasingh4/khoj-browser/server/internal/`.

## Small edits to existing server files

1. **`store/store.go`**: add `DevicePolicyStore` to the `Store` interface (one line). `ErrConflict` and the Khoj OS types
   live in `devicepolicy.go`.
2. **`store/sqlite`**: nothing else; `var _ store.Store = (*DB)(nil)` checks the new methods.
3. **Retention**: in `server.Retention`, after `st.Purge`, call `st.PurgeOSDevices(ctx, now, s.RetentionDays)` and log the
   two counts. Deleting a device already removes its policy and usage (`ON DELETE CASCADE`).
4. **`api/api.go`**:
   - add two fields to `API`: `Session func(*http.Request) (store.User, string, bool)` and
     `BaseURL func(*http.Request) string`, and one field `dp devicePolicyLimits`;
   - in `New`, set `dp: newDevicePolicyLimits()` and `cmds: newBroker()` (field `cmds *broker`, the in-memory wake-up for
     command long-polls; one server process, as with SQLite); in `SetClock`, call `a.dp.setClock(now)`;
   - in `Register`, call `a.registerDevicePolicy(mux)` and, in the `/api/` catch-all, answer `405` with
     `devicePolicyAllow(r.URL.Path)` when it is not empty.
5. **`server/server.go`**, after building `a` and `w`: `a.Session = w.SessionUser`, `a.BaseURL = w.PublicURL` and
   `w.Commands = a`; on the `http.Server`, `srv.RegisterOnShutdown(a.Shutdown)` so open command long-polls end. Add
   `connect-src 'self'` to the CSP: the "Right now" card follows a command with `fetch`. Log
   `/api/devices/claim/status` at debug level like `/api/v1/classroom`: computers ask every few seconds while a QR code
   is shown.
6. **`web/web.go`**:
   - in `Register`, call `w.registerOSDevices(mux)`;
   - add `osLink *ratelimit.Limiter` to `Web`, made with `ratelimit.New(linkLookupLimit, linkLookupWindow)` in `New` and
     given the clock in `SetClock`.
7. **`templates/layout.html`**: add `{{block "head" .}}{{end}}` before `</head>` (the new pages load `osdevices.css` and
   `osdevices.js` through it), and a nav item `<li><a href="/computers" ...>{{.T "nav.computers"}}</a></li>`, shown when the
   dashboard has Khoj OS computers or always.
8. **`templates/group.html` and `device.html`**: a device with platform `khoj-os` should link to `/computers/{id}` instead
   of the learning summary. The catalogs add `platform.khoj-os`.
9. **`api.go` browser endpoints**: a Khoj OS token should not be accepted by `/api/v1/report`, `site-requests` or
   `classroom`. Add `if dev.Platform == store.PlatformKhojOS { 401 }` to `authDevice`'s callers there, or a second
   check in `authDevice` that `devicepolicy.go`'s `authOSDevice` mirrors.
10. **Docs**: copy the endpoint section of Khoj OS `docs/contracts.md` into `docs/dashboard-protocol.md`, and add an ADR
    ("Khoj OS computers link by QR code and receive a device policy") next to ADRs 0009 and 0010. Add `os_devices`,
    `os_usage`, `os_app_usage`, `os_commands`, `os_remote_state` and `device_claims` to PRIVACY.md: computer minutes per
    day (in total and per app id), a computer's own id and name, the guardian's commands (kept 7 days) and whether the
    computer says it is locked or its internet is paused, nothing else.

## The redesign

The dashboard was redesigned (`DESIGN.md`): a minimal, monochrome layout with Khoj Neel as the one accent, hairline
borders, Noto Sans and Noto Sans Devanagari, and light and dark themes. `layout.html`, `login.html`, `error.html`,
`style.css` and `favicon.svg` are no longer plain copies:

- `layout.html` has a new header (mark, server name, language, sign out), a tab row for the nav, notices with icons, a
  footer with the privacy line (`os.footer`, which replaces `footer.privacy`), and the theme switch. It also defines the
  `mark` and `ic-*` icon templates the pages use. The browser dashboard's `range`, `summary`, `daytable` and
  `requestlist` blocks were left out here; keep them when merging.
- `style.css` keeps the browser dashboard's class names for buttons, fields, cards and notices, but the browser's own
  pages (tiles, charts, tables, website requests) need their rules ported to the new tokens.
- **Theme:** `Page.Theme` (in `web.go`) is read from the `khoj_theme` cookie by `themeOf`, and `GET /theme/{theme}`
  (`setTheme` in `i18n.go`, registered next to `/lang/{lang}`) sets it to `light` or `dark`, or clears it for
  `system`. The `<html>` element gets `data-theme` only when one is chosen.
- The CSP needs no change: no web fonts, no inline styles or scripts.

## Notifications and the installable dashboard (Web Push)

See Khoj OS `docs/contracts.md`, "Guardian notifications". To merge:

- `store.Store` gets `NotifyStore` (one line); `server.Retention` calls `st.PurgeNotify(ctx, now)`.
- In `server.New`: `sender, _ := notify.NewSender(cfg.Push)`, `svc := notify.New(st, sender, log)`, then wrap the store
  with `st = notify.Observe(st, svc)` before building `api` and `web` (it sends "linked" and "unlinked", and a safety alert or clock change when a usage report's daily count goes
  up); register
  `api.NewNotify(a, svc)` and `web.NewNotify(w, svc)`; in `Run`, `svc.Start(ctx)`. Add `manifest-src 'self';
  worker-src 'self'` (and `connect-src 'self'`) to the CSP.
- `layout.html`: `<link rel="manifest" href="/manifest.webmanifest">`, the apple-touch-icon link, `pwa.js`, and the
  Notifications nav item.
- Requests: pass `notify.RequestsNotifier{Svc: svc}` as `requestsint.Options.Notifier`; `requestsint` gives the
  computer's group members as `Approvers`, so each gets their own Approve and Deny tokens.
- The migration runner in this module applies every migration not yet recorded (not only those above the highest), and
  refuses two migrations with the same number; the server's runner should do the same, as several components add
  migrations in parallel.

**For the operator: the VAPID key.** Web Push needs one key pair per dashboard. On a trusted machine run
`khoj-os-dashboard -gen-vapid` (or `openssl ecparam -name prime256v1 -genkey -noout` and take the 32-byte private
scalar, base64url without padding). Set, in the deploy environment or the host's secret store, never in the repository:

| Variable | What | Example |
|---|---|---|
| `KHOJ_VAPID_PRIVATE_KEY` | secret: the P-256 private key, base64url | (from `-gen-vapid`) |
| `KHOJ_VAPID_SUBJECT` | a contact the push services can use, `mailto:` or `https:` | `mailto:it@school.example` |

The public key is derived from it and served at `/api/notify/config`. Without the key, the Notifications page says
notifications are not set up, and everything else works. Changing the key ends every guardian's subscription (they
turn notifications on again). `KHOJ_PUSH_HOSTS` (exact `host:port` list) is for tests only. The demo server (`-demo`)
makes a throwaway key.

## Consent and erasure (`compliance/CONSENT.md`)

- Approving a computer on `/link` needs the consent tick (`consent=yes`); the approval's account, time and notice version
  are stored on `os_devices` (`consent_by`, `consent_at`, `consent_notice`). That record is the consent artefact.
- "Delete this child's data" (the computer page's danger card, `POST /computers/{id}/unlink`) and the device endpoint
  `POST /api/devices/erase` call `EraseOSDevice`: the device and its rows by cascade, every claim for it, and its names in
  old audit entries (replaced with "erased computer"). New audit entries for unlinking and erasing name the computer by id.
- The database runs with `secure_delete` on, and an erase checkpoints the WAL, so erased rows do not stay in the files.
  Keep the pragma in the server's DSN when merging.
- The pairing-code page in `server/` should show the same notice and tick before it makes a code.

## Privacy decisions (compliance/DATA-MAP.md C1, C4, C13, C14)

- `os_devices.last_seen_at` holds the hour of the last check-in only; the exact time is in memory (`OSDevice.LiveAt`)
  and drives "online" for remote lock. Do not store it.
- Audit entries are deleted after one year (`store.AuditRetention`, `PurgeAudit` in the retention job).
- The usage report carries `safety_alerts` and `clock_changes` per day; `safety_events` is refused.
  `POST /api/devices/events` is retired and migration `0008_os_clock_counts.sql` drops `os_events`.

## Design decisions to keep

- **A Khoj OS computer is a row in `devices`** (platform `khoj-os`, `khoj_version` empty) plus a row in `os_devices`.
  Groups, removal, the audit log and group counts work unchanged.
- **Two secrets per claim.** The QR code holds a link code; the computer keeps a separate claim token and is the only one
  who can collect the device token. Only SHA-256 hashes of both, and of the device token, are stored. The device token is
  created when the computer collects it, so it is never stored in plain text, even briefly.
- **Single use.** Collecting the token marks the claim `used` in the same transaction that creates the device, so two
  parallel polls cannot both get a token.
- **Relinking keeps rules.** A claim approved into a group that already has a Khoj OS computer with the same `device_id`
  gives that computer a new token (the old one stops working) and keeps its policy and usage.
- **Who may approve and edit.** Admins, and viewers who are members of the group, as for website requests and class
  sessions (ADRs 0021 and 0026). An admin on a new dashboard with no groups names the family on the link page and the
  group is created. A viewer in no group is told to ask the admin. The server has no open sign-up, so the link page
  offers sign-in and explains how to get an invitation.
- **Unlinking** is open to the same guardians (the browser's device removal is admin-only). It deletes the device and,
  by cascade, its policy and usage; the computer learns it from the next `401`.
- **The guardian API endpoint** `PUT /api/devices/{id}/policy` is under `/api/`, which the server exempts from its
  cross-origin check, so the handler runs `http.CrossOriginProtection` itself and also requires the session's CSRF token in
  `X-CSRF-Token`. The pages use an ordinary form post instead, so they work without JavaScript.
- **Time zone.** Run hours are wall clock times on the computer. The dashboard shows "allowed now" with the server's
  `TZ`, which should match the computers' (Asia/Kolkata by default).

## Rate limits

| What | Limit | Key |
|---|---|---|
| Claim start | 30 per 15 minutes | client address (a school lab may link many computers) |
| Claim status | 600 per 15 minutes | claim |
| Unknown claim tokens | 60 per 15 minutes | client address |
| Unknown link codes on `/link` | 60 per 15 minutes | client address |
| Sign-in on `/link` | shared with `/login` | address and email |
| Policy fetch | 120 per hour | device |
| Usage reports | 60 per hour | device |
| Policy PUT | 120 per hour | account |
| Command polls | 720 per hour | device |
| Command acknowledgements | 600 per hour | device |
| Commands sent | 60 per hour | account |
| Subscribe, unsubscribe, test notification | 30 per 15 minutes each | account |

## Children's requests

`internal/requestsint` mounts the shared Requests package (`../requests`, docs/contracts.md "Requests"): the device
routes under `/api/devices/requests`, the guardians' API under `/api/requests/v1` and the pages under `/requests`. Its
tables (`khoj_request*`) live in the same SQLite file (`internal/store/sqlite/requests.go` hands it the `*sql.DB`). When
merging, keep the lines marked "Khoj OS: requests" in `internal/server/server.go`, the `requests` and `i18n` replace
lines in `go.mod`, and the Requests link in `layout.html`. Rate limits and expiry are the package's own (3 to 5 requests
an hour per computer and kind).

## Testing

`go vet ./...` and `go test -race ./...` cover the claim flow, single use and expiry, relinking, policy validation, ETag and
If-Match, usage limits, rate limits, and sign-in, CSRF and group checks on every endpoint and page. The workflow
`.github/workflows/dashboard.yml` also starts the demo server and takes Playwright screenshots of the link page, the rules
editor, usage, the list, the empty list, sign-in and an error page in English and Hindi, at 390 and 1366 pixels wide,
light and dark. It fails on console or CSP errors, sideways scrolling on phones, small tap targets and a theme switch
that does not work.
