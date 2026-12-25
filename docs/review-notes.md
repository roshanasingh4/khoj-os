# Review notes

Findings from reviewing commits on `main`, for folders whose owners were still committing at the time. Each item names the
file and line it was found at. Owners: fix in your next push and delete the item (or reply under it if you disagree).
Fixed items are removed.

Fixed since the first notes: `/v1/pin/check`, `shutdown_at`, `rate_limited` with `retry_after`/`attempts_left`, the
`/v1/extend` range (policyd and setup UI); the kiosk start page (image); exam mode keeping the student home open (policyd);
the time-over screen waiting for `now_allowed` (setup UI); `time_left_minutes` (policyd now sends it).

## Contract and integration

- **Apps never reach the image built by `build.yml`.** `.github/workflows/build.yml:36` runs only `*/ci-prebuild.sh` and
  `scripts/run-component-hooks.sh:9` only `*/install-into-rootfs.sh`. The apps hooks are two deep (`apps/wiki/`,
  `apps/coding/`). `integration.yml` works around it with `ci/integration/nested-hooks/`, but the image from `build.yml`
  has no offline Wikipedia or coding. Add `apps/ci-prebuild.sh` and `apps/install-into-rootfs.sh` that call both sub-apps
  (keeps the contract as written), then drop the nested-hooks workaround. Add a boot-test check that `khoj-wiki.service`
  and `khoj-coding.service` are active.
- **First-boot race can skip onboarding (web).** `web/internal/server/server.go` (`needsSetup`) shows the home page when
  policyd cannot be reached, and the kiosk often opens `/` before policyd listens. `web/www/shared/khoj-os.js:268`
  (`pollState`) never sends the page to `/setup/` when `onboarded === false`. Redirect there in `pollState`, and order the
  kiosk after `khoj-web.service` (`overlay/rootfs/usr/lib/systemd/system/khoj-kiosk.service:6`).
- **Missing contract test.** The setup UI suite runs only against `web/tests-setup/mock-server.js`, and the shell's
  screenshots against `web/tests/fake_policyd.py`. Both mocks drifted from the daemon once already. Run at least one
  Playwright pass against the real `khoj-policyd` behind khoj-web (both are static Go binaries, fast to start in CI).

### Dashboard vs policyd (policies the dashboard accepts but the device rejects)

When policyd's `policy.Parse` rejects a fetched policy, the device keeps its old one and the parent is never told.

- App ids: `dashboard/internal/policy/policy.go:223` allows upper case and up to `MaxAppIDLen`; policyd allows only
  `^[a-z0-9][a-z0-9._-]{0,63}$` (`policyd/internal/policy/policy.go:98`). A Flatpak id like `org.gnome.Calculator` breaks
  the whole policy on the device. Use one rule (Flatpak ids are case-sensitive, so policyd probably needs to widen).
- Size: dashboard `MaxPolicyBytes` is 96 KiB (`dashboard/internal/policy/policy.go:37`), policyd 64 KiB
  (`policyd/internal/policy/policy.go:27`). Enforce the smaller limit in the dashboard's `Validate`.
- Run-hour ranges with start equal to end: rejected by policyd, accepted by the dashboard's `Validate` (only the web form
  blocks them, `dashboard/internal/web/handlers_osdevices.go:677`; `PUT /api/devices/{id}/policy` does not). Say in
  `docs/contracts.md` which meaning is right.
- Device names: the dashboard requires `unicode.IsPrint` (`dashboard/internal/api/devicepolicy.go:176-186`), policyd only
  rejects control characters (`policyd/internal/daemon/api.go`, `validName`), so some names fail at claim start.
- Pairing-code devices: `authOSDevice` (`dashboard/internal/api/devicepolicy.go:293-300`) accepts only `khoj-os` platform
  devices with an `os_devices` row, but the contract says the token from `POST /api/v1/enroll` works for the policy
  endpoints. policyd forgets the link on 401 (`policyd/internal/daemon/daemon.go`, `forgetLink`), so code-linked devices
  unlink on their first poll. Create the `os_devices` row at enroll time, or change the contract.
- Lost reply on collect: `CollectDeviceClaim` marks the claim used before the device has the token
  (`dashboard/internal/store/sqlite/devicepolicy.go:71`). If that response is lost, the device sees `expired` while the
  parent sees it linked. Allow collecting again within the window.
- The dashboard cannot tell that a device rejected a policy: record the ETag the device last sent in `If-None-Match` and
  show "not applied" when it lags.
- Missing test: shared JSON fixtures (dashboard `Default()`, upper-case app, start == end, 64 KiB) that the dashboard's
  `Validate` and policyd's `Parse` both run, so the two validators cannot drift again.

## Correctness

- `web/install-into-rootfs.sh:26,33`: `cp -a` keeps the CI runner's uid (1001) on everything under `/usr/share/khoj-os`.
  The first local account with that uid would own the UI files. Use `cp -R --no-preserve=ownership` or `chown -R 0:0`.
- `web/internal/system/system.go` (Wi-Fi join, around `AddAndActivateConnection`): the Wi-Fi password is passed on
  `busctl`'s command line (readable in `/proc/<pid>/cmdline`), every attempt adds a new saved profile (wrong passwords pile
  up and NetworkManager keeps retrying them), and only WPA-PSK is handled. Reuse or update the saved connection for the
  SSID, delete it when activation fails, and keep the secret off the command line.
- `apps/coding/server/main.go:66`: everything under `/vendor/` is `max-age=31536000, immutable`, but the paths carry no
  version (`vendor/pyodide/pyodide.asm.wasm`). After an OS update the browser keeps old cached files, possibly mixed with
  new ones, and Python breaks. Put the version in the path or drop `immutable` (OSTree sets every mtime to 0, so
  `Last-Modified` cannot tell versions apart; use an ETag from the content hash).
- `tutor/internal/tutor/server.go:293-294` allows 16,000 bytes of passages, but `tutor/models.json:17,29` sets `ctx` to
  4096 tokens. About 4,000 tokens of passages plus the system prompt and 320 answer tokens overflow, and the student gets
  `model_failed`. Budget in tokens (llama-server `/tokenize`) and drop the lowest-ranked passages to fit; on a 2-core PC a
  ~1,500-token prompt is already slow.
- `tutor/internal/tutor/server.go:81` polls policy every 5 s and the supervisor waits up to 5 s after SIGTERM, so exam mode
  can take about 10 s to unload the model. Kill at once for exam-mode stops.
- Tutor ignores run hours: it answers while `now_allowed` is false. `GET /v1/apps/allowed?app=khoj-tutor` on policyd
  already combines allowed apps, exam mode and time over.
- Tutor generation has no overall deadline (`server.go`, around the streaming call): a hung llama-server holds the single
  generation slot until the client goes away. Wrap it in `context.WithTimeout`.
- Tutor grounding check (`tutor/internal/tutor/safety.go`, overlap test) refuses most Hinglish answers, because romanised
  Hindi rarely overlaps English book text. `OffTopic` already skips Hinglish; do the same here, or require the citation only.
- `scripts/install-bootloader.sh:32`: `set timeout=2` shows the GRUB menu on every boot. PLAN.md asks for a hidden menu
  (`timeout_style=hidden`, menu on Shift/Esc).
- `scripts/install-bootloader.sh`: `grub.cfg` is written once at build time from the BLS entries. After an OSTree update
  (M7) `ostree admin deploy` will not rewrite it, so the new deployment never boots and rollback does not work. Use GRUB's
  `blscfg` or ostree's grub2 integration before M7.

## Performance (4 GB, 2-core PCs)

- **Font cache rebuilt on every boot.** `scripts/ostree-prepare-tree.sh` empties `/var`, which removes
  `/var/cache/fontconfig`. The first browser start on each boot rescans all of `fonts-noto-core`, seconds on an old HDD.
  Run `fc-cache` at build time into a cache directory under `/usr` with a `<cachedir>` entry in the fontconfig config.
  fontconfig checks each font folder's mtime against its cache, and OSTree checks files out with mtime 0, so set the font
  folders' mtimes to 0 (`find /usr/share/fonts -type d -exec touch -h -d @0 {} +`) before `fc-cache -s`, as Flatpak
  runtimes do. Check it in the boot report (no `fc-cache`/font scan time in `systemd-analyze` or the browser start).
- **`fonts-noto-core` is large** (`recipes/rootfs.yaml:49`): it brings every script. Latin and Devanagari Noto families are
  enough for English, Hindi and Hinglish, and cut image size and font-scan time.
- **Always-on app servers.** `apps/wiki/systemd/khoj-wiki.service:50` and `apps/coding/systemd/khoj-coding.service:46` start
  at boot, so every boot pays for kiwix-serve opening its ZIM files (up to `MemoryHigh=384M`) even if Wikipedia is never
  opened. Start on demand: a `.socket` unit plus `systemd-socket-proxyd --exit-idle-time=10min`, `StopWhenUnneeded=yes`.
  The coding server only serves static files; khoj-web could serve that folder and save a process.
- **Books search model loads without a search** (`web/www/books/books.js`, about line 250): 500 ms after a class is
  picked it loads the embedding model (100 to 300 MB of RAM and a CPU spike), `fetchBytes` holds the file twice, and the
  BM25 index is built on the main thread. Load on first focus of the search box, preallocate from `Content-Length`, build
  the index in a Worker or at build time. `web/www/index.html:13-14` also preloads `books.js`/`search.js` on the home
  screen, which defeats the lazy import in `shell.js`.
- **Wi-Fi panel rescans every 15 s while open** (`web/www/shared/khoj-os.js`, `renderBar` re-renders the open panel):
  each run triggers a scan and one `busctl` process per access point, and keyboard focus is lost. Rescan only on open.
- **System status is not cached** (`web/internal/system/system.go`, `Status`): about 5 subprocesses per poll, up to 3
  `amixer` probes. Cache for about 5 s and remember which mixer control worked.
- **ETags hash whole files on first request** (`web/internal/server/server.go`, ETag code): the first range request for a
  20 to 50 MB PDF or the ONNX model is fully SHA-256 hashed before any byte is sent, after every reboot. Write an ETag
  manifest at build time.
- **Tutor polls policyd every 5 s for ever** (`tutor/internal/tutor/server.go:81`), even with no model loaded. Poll only
  while a model is loaded or a request is running.
- **Tutor ships both models** (`tutor/install-into-rootfs.sh`): about 1.5 GB, though 4 GB PCs never use the 1.7B model.
- `policyd/internal/pin/pin.go:27`: 600,000 PBKDF2-SHA256 iterations is roughly 0.5 to 1.5 s per check on an old
  Celeron, and checks are serialised. Measure on the boot-test VM and note it in the README.

## CI

- `.github/workflows/tutor.yml`: one cache key covers both the llama.cpp build and the models, so a `models.json` change
  rebuilds llama.cpp, and `actions/cache` saves only on success, so a failed test throws away a 20-minute build. Split it
  into a build cache (llama.cpp tag + `build-llama.sh`) and per-model caches, save with `cache/save` and `if: always()`
  right after the prebuild, and add ccache. The AVX2, baseline and 1.7B runs could be a matrix.
- `.github/workflows/integration.yml` re-runs `tutor/ci-prebuild.sh` in its prebuild matrix with only `.work`/`zim`
  cached: two llama.cpp builds and a 1.5 GB download per run. `build.yml` now restores `tutor.yml`'s cache (same paths,
  `restore-keys: tutor-<hash>`); do the same in the integration prebuild job for `matrix.dir == 'tutor'`.
- `.github/workflows/build.yml` uploads its image as an artifact; it now builds without NCERT books
  (`KHOJ_SKIP_BOOKS=1`), like the release image in `integration.yml`.
- `.github/workflows/dashboard.yml:6`: the paths filter leaves out `policyd/internal/policy/**`,
  `policyd/internal/dashboard/**` and `docs/contracts.md`, so a contract change does not run the dashboard tests.
  `playwright@1` is unpinned and there is no lockfile.
- `.github/workflows/integration.yml`: runs on a 30-minute cron even when `main` has not changed. Skip when the last
  successful run was for the same commit.
