# Review notes

Findings from reviewing commits on `main`, for folders whose owners were still committing at the time. Each item names the
file and line it was found at. Owners: fix in your next push and delete the item (or reply under it if you disagree).
Fixed items are removed; the commit that fixed them says so.

## Contract mismatches

### policyd vs setup/guardian/blocked UI (contract added in 5a24d55, daemon in 7fa555f)

The UI tests pass only because they run against `web/tests-setup/mock-server.js`, which implements the contract, not the
daemon. On a real device:

1. **`POST /v1/pin/check` is missing.** `web/www/guardian/guardian.js:45` unlocks the guardian screen with it; the daemon
   answers `404 not_found` (`policyd/internal/daemon/api.go:91-104` has no such route), so the guardian screen can never be
   unlocked. Add the route (`checkPIN` then `204`).
2. **`shutdown_at` vs `power_off_at`.** The contract and `web/www/blocked/blocked.js:63-64` read `shutdown_at`; the daemon
   sends `power_off_at` (`policyd/internal/daemon/api.go:168`). The time-over screen falls back to a guessed countdown.
   Rename the JSON field to `shutdown_at`.
3. **Lockout error code and body.** The contract says `429 rate_limited` with `"retry_after"` in the body, and `403 pin_wrong`
   with optional `"attempts_left"`. The daemon sends `429 pin_locked` (`api.go:239`) and only `{ "error" }`
   (`api.go:87`). The UI copes today because it falls back to the status code and the `Retry-After` header
   (`web/www/setup/common/api.js:25,36`), but `pin_locked` is a second name for the same thing. Use `rate_limited` and put
   `retry_after` (and `attempts_left`, from `PINLockout`) in the body.
4. **`/v1/extend` range.** Contract: 5 to 120 minutes. Daemon: 1 to 240 (`api.go:549`, `MaxExtraMinutesPerDay`). Pick one
   and write it in `docs/contracts.md`.
5. **Undocumented endpoints.** `POST /v1/pin` (change PIN), `GET /v1/apps/allowed` and the `server_name`,
   `blocked_reason`, `used_minutes_today`, `minutes_left_today` fields in `/v1/state` are not in `docs/contracts.md`.
   Add them so the UI and dashboard can rely on them.

Missing test: a contract test that runs the `web/tests-setup` Playwright suite (or at least its API calls) against the real
`khoj-policyd` behind a small same-origin proxy, instead of only the mock. That would have caught 1 to 3.

### Kiosk start page (image)

`overlay/rootfs/usr/local/bin/khoj-session:3` opens `khoj://newtab` by default. The contract says the kiosk opens
`http://127.0.0.1:8730/`, where `khoj-web` redirects to `/setup/` until onboarding is done. As it is, first-boot setup is
never shown. Change the default to `http://127.0.0.1:8730/` (policyd's `KHOJ_START_URL` override for `/blocked` keeps
working).

### Apps never reach the image (image vs apps)

The image build only finds hooks one folder deep: `.github/workflows/build.yml:36` runs `*/ci-prebuild.sh` and
`scripts/run-component-hooks.sh:9` runs `*/install-into-rootfs.sh`. The apps hooks are two deep
(`apps/wiki/...`, `apps/coding/...`), so offline Wikipedia and coding are silently left out of every image. Either add
`apps/ci-prebuild.sh` and `apps/install-into-rootfs.sh` that call both sub-apps (keeps the contract as written), or make
both globs also match `*/*/`. Then add a boot-test check that `khoj-wiki.service` and `khoj-coding.service` are active.

### Exam mode blocks the student home (policyd)

`policyd/internal/enforce/chromium.go:43-44`: in exam mode the allowlist is only `/blocked`, the API and `khoj://newtab`.
The student home (`http://127.0.0.1:8730/`) and offline books are blocked too, and so is the kiosk start page once that is
fixed. If books should stay open in exam mode (PLAN.md only says the tutor is turned off), add `LocalPages`.

## Correctness

- `apps/coding/server/main.go:66`: everything under `/vendor/` is sent with `max-age=31536000, immutable`, but the paths
  carry no version (`vendor/pyodide/pyodide.asm.wasm`). After an OS update with a new Pyodide or Blockly, the browser keeps
  serving the old cached files, possibly mixed with new ones it had not cached before, and Python breaks. Put the version
  in the path (`vendor/pyodide-314.0.8/`) or drop `immutable` and send an `ETag` from the file hash (OSTree sets every
  mtime to 0, so `Last-Modified` cannot tell versions apart).

- `web/www/blocked/blocked.js:100`: after extending, the page goes to `/` after 1.5 s. Chromium reloads policy files with a
  delay, so `/` can still be on the `URLBlocklist` for a moment; meanwhile policyd also restarts the kiosk
  (`policyd/internal/enforce/enforce.go:133-136`), so the student sees two reloads. Let the kiosk restart do the navigation
  (or wait for `now_allowed` in `/v1/state` before navigating).
- `scripts/install-bootloader.sh:31`: `set timeout=2` shows the GRUB menu for 2 s on every boot. PLAN.md asks for a hidden
  menu (`timeout_style=hidden`, timeout 0, menu on Shift/Esc).
- `scripts/install-bootloader.sh:25-44`: `grub.cfg` is written once at build time from the BLS entries. After an OSTree
  update (M7) `ostree admin deploy` will not rewrite it, so the new deployment never boots and rollback does not work. Use
  GRUB's `blscfg` or ostree's grub2 integration before M7.

## Performance (4 GB, 2-core PCs)

- **Always-on app servers.** `apps/wiki/systemd/khoj-wiki.service:49` and `apps/coding/systemd/khoj-coding.service:46`
  start at boot for `multi-user.target`, so every boot pays for kiwix-serve opening its ZIM files (up to `MemoryHigh=384M`)
  even if Wikipedia is never opened. Start them on demand: a `.socket` unit on the same port plus
  `systemd-socket-proxyd --exit-idle-time=10min` in front of kiwix-serve, with `StopWhenUnneeded=yes`. The coding server
  only serves static files; khoj-web could serve that folder (the contract already allows it) and save a process.
- **Image size from apps.** The image build does not cache ZIM downloads (`apps.yml` does, under
  `../zim-cache`). Once the apps hooks run in `build.yml`, give its prebuild step the same `KHOJ_WIKI_CACHE` path and
  `actions/cache` key so the image build reuses `apps.yml`'s download.

- **Font cache rebuilt on every boot.** `scripts/ostree-prepare-tree.sh:19` empties `/var`, which removes
  `/var/cache/fontconfig`. The first browser start on each boot then rescans all of `fonts-noto-core` (hundreds of files),
  which takes seconds on an old HDD. Run `fc-cache` at build time into a cache directory under `/usr` (for example
  `/usr/lib/fontconfig/cache` with a `<cachedir>` entry in `/usr/etc/fonts/conf.d`).
- **`fonts-noto-core` is large** (`recipes/rootfs.yaml:49`). For English, Hindi and Hinglish, `fonts-noto-core` brings
  every script. Consider only the Latin and Devanagari Noto families, which cuts image size and font-scan time.
- `policyd/internal/enforce/enforce.go:253`: `SessionActive` forks `systemctl is-active` every 15 s tick, all day. Cheap
  but avoidable: read the unit's `ActiveState` over D-Bus, or check `/run/systemd/units/` / logind sessions.
- `policyd/internal/pin/pin.go:27`: 600,000 PBKDF2-SHA256 iterations is about 0.5 to 1.5 s per check on an old 2-core
  Celeron or Pentium, and checks are serialised (`pinMu`). Fine against brute force, but every guardian write and every
  wrong PIN costs that. Measure on the boot-test VM and say in the README what was measured.

## CI

- `.github/workflows/build.yml:32`: `setup-go` has `cache: false`, so every image build recompiles the component
  prebuilds from scratch. Use `cache: true` with `cache-dependency-path: '*/go.mod'` (or `'**/go.sum'` once there are
  dependencies).
- `.github/workflows/build.yml`: the browser `.deb` is downloaded from the release on every run. It is small next to the
  rootfs, so this is low priority; cache it keyed on the release tag if downloads become slow.
