# khoj-policyd

The Khoj OS device policy daemon. It keeps the device's setup (onboarding, guardian PIN, dashboard link) and enforces the
device policy below the browser. The API and policy format are in [docs/contracts.md](../docs/contracts.md).

- **HTTP API (v1):** `http://127.0.0.1:8731/v1/...`, for the local UI (through `khoj-web`'s `/api/policyd/` proxy).
  Requests must use a loopback `Host`, a khoj-web `Origin` (if any) and `Content-Type: application/json` for writes.
  Every write except onboarding needs the guardian PIN.
- **Admin socket:** `/run/khoj/policyd.sock`, root only, same API without the PIN. For example
  `sudo khoj-policyd ctl GET /v1/state` or `sudo khoj-policyd ctl POST /v1/pin '{"new_pin":"2468"}'` (forgotten PIN).
- **State:** `/var/lib/khoj-policyd/` (mode 0700): `state.json`, `device-id` (made once) and `device-token`, all 0600 and
  written atomically (temporary file, fsync, rename, fsync of the directory).
- **State file errors fail closed:** an unreadable `state.json` is left in place and the computer stays on the time-over
  screen (no shutdown, no onboarding) until root repairs or removes it; a file from a newer version is used read-only.
- **Guardian PIN:** 4 to 64 characters (one digit repeated, runs like `1234` and years `19xx`/`20xx` are refused), stored as a salted PBKDF2-HMAC-SHA256 hash (600,000 iterations), compared in
  constant time. After 5 wrong PINs the next try waits 30 seconds, doubling up to an hour; this survives restarts.
  Checks run one at a time. The CI step "PIN hash time" prints how long one hash takes on the runner; an old 2-core
  PC is slower (roughly 0.5 to 1.5 s), which is paid once per guardian action.
- **Forgotten PIN** (docs/contracts.md, "Forgotten PIN"): a linked computer asks the dashboard
  (`POST /v1/pin/reset-request`, answered by a `set_pin` command with the new hash); a school computer takes the school's
  admin code and an unlinked family computer the recovery code shown once at setup (`POST /v1/pin/recover`). Wrong codes
  count as wrong PINs. Each reset is a `pin_reset` event.

## Time

Run hours and the daily limit use khoj-policyd's own time, not the wall clock, which the firmware setup screen can
change (docs/security-review.md, I3; details in docs/contracts.md, "Time"):

- An anchor plus `CLOCK_BOOTTIME`, with the latest value saved as a floor in `state.json`. A boot whose wall clock (or
  hardware clock, `/sys/class/rtc/rtc0`) is more than 5 minutes behind the floor starts from the floor.
- Trusted sources move the anchor: NTP (timedated's `NTPSynchronized`, every minute), the guardian (`POST /v1/clock`), the
  dashboard's `Date` header over verified TLS, and a school hub's signed time if `/etc/khoj/hub-time.conf` exists.
- Used time is counted on `CLOCK_BOOTTIME`. A clock change is a generic `clock_changed` event, with its time, in
  `/v1/state` for the guardian screen. The dashboard gets only a daily count (`clock_changes` on the usage report).
- `dist/10-khoj-clock.rules` (polkit) denies setting the time, zone, NTP and timesyncd's servers to every user; only
  khoj-policyd, as root, sets them for the guardian. `dist/khoj-timesyncd.conf` points timesyncd at NPL India and NIC first.
- `.github/workflows/policyd-clock.yml` checks this in QEMU: the student is refused, and an old `-rtc base=` keeps the limit.

## Linking

- **QR code:** `POST /v1/link/start` calls the dashboard's `POST /api/devices/claim/start` and returns the QR payload.
  The daemon then asks `GET /api/devices/claim/status` every 3 seconds until the parent approves, the claim expires or
  30 minutes pass. `GET /v1/link/status` reports the state.
- The claim token never leaves the device except to `claim/status`; the QR code carries the dashboard's own link code,
  and a `qr_url` on another host is refused. Logged HTTP errors leave out query strings.
- **Pairing code:** `POST /v1/link/code` uses the browser's dashboard protocol (`POST /api/v1/enroll`, platform `linux`).
- The device token is kept in `device-token` (0600). Unlinking asks the dashboard to delete this computer's data
  (`POST /api/devices/erase`, or `POST /api/v1/unenroll` on an older dashboard) without waiting for it; the request is
  kept in `state.json` (`pending_erase`) and retried on each poll until the dashboard answers.
- **Consent and erasure** (`compliance/CONSENT.md`): onboarding stores the guardian's consent (notice version, language,
  time). `POST /v1/erase` ("Delete my child's data", PIN) deletes the daily totals, extra time and consent, resets the
  computer's name, unlinks and asks the dashboard to erase its copy; the PIN, mode, language and rules stay.
- When linked, the policy is fetched from `GET /api/devices/policy` every 5 minutes with `If-None-Match`. The last
  policy is kept, so the device works offline. A `401` unlinks the device (the policy stays).
- Usage goes to `POST /api/devices/usage` at most hourly: minutes per local date, and the day's `safety_alerts` count (times the child asked for help; no sites, categories or times). `safety_events` (warning screens, blocked sites) are never sent (compliance finding C13); the guardian screen reads both from `GET /v1/safety/counts`. After a help alert the report goes at the next poll at least a minute after the last one. A dashboard that answers `400` to the count gets the report without it.

## Enforcement

The daemon checks the policy every 15 seconds (and at once after a change). Time zone: the system's, else Asia/Kolkata.

| Policy | How |
|---|---|
| Run hours, daily limit | Outside the allowed time it writes `/run/khoj/kiosk.env` (`KHOJ_START_URL=http://127.0.0.1:8730/blocked`, read by a `khoj-kiosk.service` drop-in and by `khoj-desktop.service`), locks the browser to that page with `URLBlocklist`, and try-restarts the student session: `khoj-kiosk.service`, `khoj-desktop.service` and per-user `khoj-kiosk@`/`khoj-desktop@` instances, whichever runs. After 5 minutes it runs `systemctl poweroff`. Each boot gets a new 5 minutes, so a guardian can add time with the PIN (`POST /v1/extend`). Time counts only while one of those sessions is active (read from `/run/systemd/units`, no process per tick) and the computer is allowed. |
| Browser | `/etc/khoj/policies/managed/khoj-os.json`. In every mode: no developer tools, private or guest windows or new profiles, and `file://`, `chrome://` (shown as `khoj://`, ADR 0006), `view-source:`, `devtools://`, extensions and `javascript:` are blocked except the new tab and block pages. `URLBlocklist`/`URLAllowlist` for `blocked_sites`, `allowed_sites_only` and exam mode, plus the local addresses of apps that are not allowed; `ForceGoogleSafeSearch`, `ForceBingSafeSearch`, `ForceYouTubeRestrict` (moderate); `DnsOverHttpsMode` off while the family filter is on, so DNS goes through the filtered resolver. Exam mode allows only the exam sites and Khoj's own pages, turns the tutor off and blocks downloads. This file holds `URLBlocklist`; no other policy file may set it, because Chromium does not merge list policies across files. |
| Install lock | `/etc/polkit-1/rules.d/49-khoj-policyd.rules` denies Flatpak and PackageKit actions (except AppStream and metadata refresh) when `install_allowed` is false, and allows them for the local active user when true. `/usr/share/polkit-1/rules.d/60-khoj-install-lock.rules` denies them if the daemon's rule is missing. |
| Allowed apps | `GET /v1/apps/allowed?app=<id>` for the session launcher, and the browser policy blocks the addresses of apps that are not allowed (`khoj-tutor` 8733, `khoj-wiki` 8734, `khoj-coding` 8735, `khoj-lifeskills` 8739, `khoj-skills` 8741, and their khoj-web paths), under every loopback name. App ids are `khoj-*` names or Flatpak ids (case-sensitive, up to 128 characters), as on the dashboard. Exam mode turns the tutor off; outside the allowed time nothing may start. A Khoj app newer than the policy's `allowed_apps_version` (missing means 1, the first five apps) is allowed unless `blocked_apps` names it, so policies saved before an app shipped keep it open. `khoj-feedback` (khoj-beta, 8756) is always allowed except in exam mode. |
| Updates | The policy's `update_channel` (`stable` by default; `dev` is read as `canary`), `updates_paused`, `update_night_only` and `health_reports` (off by default) are kept and returned in `/v1/state` for khoj-update and khoj-beta. `GET /v1/update` gives them with khoj-update's `status.json`; `PUT /v1/update` changes them with the guardian PIN (the school admin PIN in school mode) while not linked. |
| Practice totals | `POST /v1/practice/daily` keeps the practice app's minutes and skills mastered per day (31 days) and the usage report carries them as `practice`. |
| Pause internet | While paused, the LAN file server on TCP 8750 and HTTPS from units in the `fetch_units` set (khoj-tts-fetch, through `NFTSet=`) stay open. |
| DNS filter | `family_filter` (default on): a systemd-resolved drop-in sending all DNS to Cloudflare for Families (1.1.1.3, as the browser's ADR 0005), and an nftables table `inet khoj_policyd` rejecting DNS (ports 53 and 853) to any other server. |
| Safety blocklists | While `family_filter` is on, khoj-policyd's own DNS filter on `127.0.0.153:53` (`-dns-listen`) answers `NXDOMAIN` for every name on the safety lists (`/usr/share/khoj/safety/blocklists`, `-blocklists`; phishing, malware, gambling, adult; `allow.txt` wins) and forwards everything else unchanged to the family servers. resolved's drop-in then names only the filter (`DNSOverTLS=no`: it is on loopback), and the nftables table lets only root reach the family servers. The lists are checked against their manifest and read again when it changes; a set that fails its checks is logged and the last good set kept. If the filter cannot listen, resolved asks the family servers directly. No names are logged. `GET /v1/safety/lookup?host=` and `POST /v1/safety/event` serve the safety screens; `ncert.nic.in` (books download) is never blocked by the filter, and the browser policy keeps it open outside exam mode, also in allowed-sites-only mode. `GET /v1/safety/counts` gives the guardian screen the per-day counts. Only the help alerts go in the usage report. |
| Family profiles | While `/run/khoj/profile.json` names a profile, the profile's run hours, daily limit and apps from khoj-profiles' `GET /v1/active` (`effective_policy`, read on `/run/khoj/profiles.sock`) are enforced; a child's site rules only add to the device's, the Parent corner has no student rules. `/v1/state` shows the device policy, with `profiles` and `rota` kept as they come. |
| Khoj Apps | Catalog apps installed with the store (`/usr/share/khoj-os/store/catalog.json` and `/var/lib/flatpak/app`) are allowed unless `blocked_apps` names them; exam mode refuses them. `127.0.0.1:8747` is one of Khoj's pages. |
| Lab exams | `POST /v1/exam` on the admin socket (the exam agent, every 30 s): only the exam page, its sites and its apps open (https gets the browser's blocked page), downloads off, printing, screenshots and clipboard as sent, no time limit or power-off during the exam. It ends when the agent says so or 2 minutes after its last call. |
| Volume | `GET`/`POST /v1/volume` (no PIN) run `wpctl` on `@DEFAULT_AUDIO_SINK@` as the active seat0 session's user, with that user's `XDG_RUNTIME_DIR` (cap 100%). `503 no_session` without one. |
| Update now | `POST /v1/update/check` (no PIN, `202`) starts `khoj-update.service`; refused while updates are paused and within a minute of the last check. |
| Profile usage | The usage report carries `profiles` (id, name, kind, minutes per date) from khoj-profiles' `/v1/usage` on its admin socket. |
| Local ports | In normal mode every loopback name is in `URLBlocklist`; only Khoj's own services and the allowed apps are on `URLAllowlist`, so an unknown local port is closed (security review P9). |
| Classroom hub | The policy's `hub` (`off`, `teacher`, `on`) is kept and returned in `/v1/state`; khoj-hub-ctl is the switch. While it is `off`, or exam mode is on, khoj-policyd also stops `khoj-hub.service` if it runs. |

All enforcement goes through the `enforce.Enforcer` interface; tests use a fake, and `enforce.System` takes a root
directory and a command runner, so its tests run without root.

## Image

`ci-prebuild.sh` builds `bin/khoj-policyd` (linux/amd64, `CGO_ENABLED=0`). `install-into-rootfs.sh` copies the binary to
`/usr/bin`, the unit, the kiosk drop-in, tmpfiles, the polkit fallback and clock rules and the timesyncd servers into
`$ROOTDIR/usr`, and enables `khoj-policyd.service` and `systemd-timesyncd.service` (the package is in `recipes/rootfs.yaml`). The image needs the `nftables` and `polkitd` packages for the DNS rules and the install lock;
without them those parts log errors or do nothing, and the rest works.

Flags: `-listen`, `-socket`, `-state-dir`, `-root`, `-tz`, `-hub-time`, `-dry-run` (log `systemctl` and `nft` instead of running them).
