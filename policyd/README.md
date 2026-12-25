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
- **Guardian PIN:** 4 to 64 characters, stored as a salted PBKDF2-HMAC-SHA256 hash (600,000 iterations), compared in
  constant time. After 5 wrong PINs the next try waits 30 seconds, doubling up to an hour; this survives restarts.
  Checks run one at a time. The CI step "PIN hash time" prints how long one hash takes on the runner; an old 2-core
  PC is slower (roughly 0.5 to 1.5 s), which is paid once per guardian action.

## Linking

- **QR code:** `POST /v1/link/start` calls the dashboard's `POST /api/devices/claim/start` and returns the QR payload.
  The daemon then asks `GET /api/devices/claim/status` every 3 seconds until the parent approves, the claim expires or
  30 minutes pass. `GET /v1/link/status` reports the state.
- **Pairing code:** `POST /v1/link/code` uses the browser's dashboard protocol (`POST /api/v1/enroll`, platform `linux`).
- The device token is kept in `device-token` (0600). Unlinking calls `POST /api/v1/unenroll` without waiting for it.
- When linked, the policy is fetched from `GET /api/devices/policy` every 5 minutes with `If-None-Match`. The last
  policy is kept, so the device works offline. A `401` unlinks the device (the policy stays).
- Usage goes to `POST /api/devices/usage` at most hourly: minutes per local date and nothing else.

## Enforcement

The daemon checks the policy every 15 seconds (and at once after a change). Time zone: the system's, else Asia/Kolkata.

| Policy | How |
|---|---|
| Run hours, daily limit | Outside the allowed time it writes `/run/khoj/kiosk.env` (`KHOJ_START_URL=http://127.0.0.1:8730/blocked`, read by a `khoj-kiosk.service` drop-in), locks the browser to that page with `URLBlocklist`, and runs `systemctl try-restart khoj-kiosk.service`. After 5 minutes it runs `systemctl poweroff`. Each boot gets a new 5 minutes, so a guardian can add time with the PIN (`POST /v1/extend`). Time counts only while `khoj-kiosk.service` is active (read from `/run/systemd/units`, no process per tick) and the computer is allowed. |
| Browser | `/etc/khoj/policies/managed/khoj-os.json`: `URLBlocklist`/`URLAllowlist` for `blocked_sites`, `allowed_sites_only` and exam mode; `ForceGoogleSafeSearch`, `ForceBingSafeSearch`, `ForceYouTubeRestrict` (moderate); family DNS over HTTPS. Exam mode allows only the exam sites and Khoj's own pages, and turns off developer tools, downloads, private and guest windows. |
| Install lock | `/etc/polkit-1/rules.d/49-khoj-policyd.rules` denies Flatpak and PackageKit actions (except AppStream and metadata refresh) when `install_allowed` is false, and allows them for the local active user when true. `/usr/share/polkit-1/rules.d/60-khoj-install-lock.rules` denies them if the daemon's rule is missing. |
| Allowed apps | `GET /v1/apps/allowed?app=<id>` for the session launcher. In exam mode only `khoj-browser` may start; outside the allowed time nothing may. |
| DNS filter | `family_filter` (default on): a systemd-resolved drop-in sending all DNS to Cloudflare for Families (1.1.1.3, as the browser's ADR 0005), and an nftables table `inet khoj_policyd` rejecting DNS (ports 53 and 853) to any other server. |

All enforcement goes through the `enforce.Enforcer` interface; tests use a fake, and `enforce.System` takes a root
directory and a command runner, so its tests run without root.

## Image

`ci-prebuild.sh` builds `bin/khoj-policyd` (linux/amd64, `CGO_ENABLED=0`). `install-into-rootfs.sh` copies the binary to
`/usr/bin`, the unit, the kiosk drop-in, tmpfiles and the polkit fallback rule into `$ROOTDIR/usr`, and enables
`khoj-policyd.service`. The image needs the `nftables` and `polkitd` packages for the DNS rules and the install lock;
without them those parts log errors or do nothing, and the rest works.

Flags: `-listen`, `-socket`, `-state-dir`, `-root`, `-tz`, `-dry-run` (log `systemctl` and `nft` instead of running them).
