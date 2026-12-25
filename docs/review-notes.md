# Review notes

Findings from reviewing commits on `main`, for folders whose owners were still committing at the time. Each item names the
file and line it was found at. Owners: fix in your next push and delete the item (or reply under it if you disagree).
Fixed items are removed.

Fixed since the first notes: `/v1/pin/check`, `shutdown_at`, `rate_limited` with `retry_after`/`attempts_left`, the
`/v1/extend` range (policyd and setup UI); the kiosk start page (image); exam mode keeping the student home open (policyd);
the time-over screen waiting for `now_allowed` (setup UI); `time_left_minutes` (policyd now sends it); the tutor's
token budget, run hours, exam-mode kill, answer deadline, Hinglish grounding and CI cache (tutor); root-owned UI files (web); hidden GRUB menu (image); apps hooks
in the image build and Pyodide/Blockly caching across updates (review).

## Contract and integration

- **First-boot race can skip onboarding (web).** `web/internal/server/server.go` (`needsSetup`) shows the home page when
  policyd cannot be reached, and the kiosk often opens `/` before policyd listens. `web/www/shared/khoj-os.js:268`
  (`pollState`) never sends the page to `/setup/` when `onboarded === false`. Redirect there in `pollState`, and order the
  kiosk after `khoj-web.service` (`overlay/rootfs/usr/lib/systemd/system/khoj-kiosk.service:6`).
- **Missing contract test.** The setup UI suite runs only against `web/tests-setup/mock-server.js`, and the shell's
  screenshots against `web/tests/fake_policyd.py`. Both mocks drifted from the daemon once already. Run at least one
  Playwright pass against the real `khoj-policyd` behind khoj-web (both are static Go binaries, fast to start in CI).

### Dashboard vs policyd (policies the dashboard accepts but the device rejects)

When policyd's `policy.Parse` rejects a fetched policy, the device keeps its old one and the parent is never told.

- Size: dashboard `MaxPolicyBytes` is 96 KiB (`dashboard/internal/policy/policy.go:37`), policyd 64 KiB
  (`policyd/internal/policy/policy.go:27`). Enforce the smaller limit in the dashboard's `Validate`.
- Run-hour ranges with start equal to end: rejected by policyd, accepted by the dashboard's `Validate` (only the web form
  blocks them, `dashboard/internal/web/handlers_osdevices.go:677`; `PUT /api/devices/{id}/policy` does not).
  `docs/contracts.md` now says they are refused; the dashboard's `Validate` should refuse them.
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

### Hub mode (classroom hotspot)

- **Firewall can fail open.** `hub/sbin/khoj-hub-net:100` carries on without rules when `nft` is missing (the
  packages are in `recipes/rootfs.yaml` now, but the script should still refuse to start without them). The hotspot also
  comes up before the rules load, and a failed `nft -f` exits a oneshot whose `ExecStop` then never runs. Refuse to start
  without `nft`, load the table before `connection up`, `trap ... down` on error, and add `ExecStopPost=... down`.
- **Phones can reach each other.** The hotspot connection (`hub/sbin/khoj-hub-net`, `[wifi]` section around line 152)
  has no `ap-isolation=1`; phone-to-phone traffic is switched inside the Wi-Fi stack and never reaches the nftables
  forward chain. Set it and add a phone-to-phone check to the netns test.
- **Hub can fill the tutor's queue.** `hub/internal/proxy/proxy.go:126` allows 8 questions at once; the tutor queues 4
  (`tutor/internal/tutor/server.go:82`) on one model slot, so the PC's own student gets `busy` and extra phone questions
  only get 429. On 2 cores each answer takes 30 to 60 s. Set `AskInFlight` to 2 or 3, keep a place for the local student,
  and show the wait on the phone page.
- **`hub` policy field.** policyd keeps it (and exam mode keeps the hub off); `dashboard/` and `web/www/guardian` do
  not handle it yet, so the hub can't be turned off or on from the policy.
- Wiki and coding are proxied to phones even when the guardian turned those apps off (`proxy.go`, around 291-294); only
  the tutor checks policyd. Check `GET /v1/apps/allowed` (cached a few seconds).
- Memory: `proxy.go` (around 529-554) keeps every class's index JSON forever under `MemoryMax=320M`, loaded under one
  global lock; `hub/systemd/khoj-hub-wiki.service:17` starts a second kiwix-serve (`--threads=4` on 2 cores) beside
  `khoj-wiki`. Keep 2 or 3 classes, parse outside the lock, and reuse one kiwix-serve.
- The hub checks only the tutor's 16,000-byte total (`proxy.go:506`), not the 6,000-byte per-passage limit, so a long
  chunk gets the phone a 400.
- No write timeout (`hub/cmd/khoj-hub/main.go:118`): a phone that stops reading a PDF holds a connection and file open.
- The hotspot password is made once and never changes (`hub/internal/ctl/ctl.go`, around 142-166); offer a PIN-gated "new
  password" in the teacher view.

### Languages (Hindi typing, read-aloud)

- `lang/tts/khoj-tts:368-371`: `say()` falls back to synthesising inside speech-dispatcher on any `OSError`, including a
  429 busy reply or a 60 s timeout. Then two onnxruntime copies and voices load at once on a 4 GB, 2-core PC, the second
  with no memory limit. Fall back only on connection refused; on 429 wait for `Retry-After`.
- `lang/tts/khoj-tts:38`, `286-297`: a request synthesises up to 5,000 characters before sending anything, holding the
  single synthesis lock: minutes of silence on an old PC and every other caller blocked. `docs/contracts.md` says one
  sentence is spoken at a time; synthesise and send per sentence, or cap the text at about 500 characters.
- `lang/ci/build-cage.sh:9`: `apt-get source cage` is not pinned, and the image build runs the lang prebuild without
  `KHOJ_STRICT`, so a new Debian cage revision that the patch does not apply to silently ships stock cage (no Hindi
  typing). Pin the source version, and make the install hook fail if the installed cage is not the `+khoj1` build.
- `lang/ci-prebuild.sh:51`: a failed PyPI metadata request stops the script under `set -e` even when not strict, which
  fails the image build instead of leaving read-aloud out. `meta=$(curl ...) || meta=""`.
- Missing boot checks: nothing in `scripts/boot-test.sh` or `ci/integration/boot-e2e.sh` checks `khoj-tts.socket`
  (`curl 127.0.0.1:8738/healthz`), `khoj-ime`, or the `+khoj1` cage. `lang/tests/tts-smoke.sh:13` runs `serve` directly,
  so socket activation and the unit's sandboxing are never exercised, and `.github/workflows/lang.yml` (around 92-97) ends
  a check with `|| true`.
- `.github/workflows/lang.yml` (around 146-148) tests against whatever khoj-browser release is latest; pin a tag.
- `lang/systemd/khoj-tts.service:41`: add `OOMScoreAdjust=500` and `MemoryHigh`, so under memory pressure the kernel
  kills read-aloud before the kiosk browser. Check whether `speech-dispatcher` (`lang/install-into-rootfs.sh:76`) enables
  a system service at boot, and mask it if so.

### Typing and office skills

- `apps/skills-typing/install-into-rootfs.sh:98-99` runs `apt-get install` of LibreOffice in a chroot of the image during
  the component hooks. The contract allows install hooks only to copy files into `$ROOTDIR/usr` and enable units; apt
  writes `/etc` and `/var` (dpkg database, alternatives, maintainer scripts) after the rootfs stage, needs network at
  image time, and is not cached with the rootfs. Add the packages to `recipes/rootfs.yaml` (cached stage) instead and keep
  the hook to copying files.
- LibreOffice Writer, Calc and Impress add several hundred MB to the image, and starting it takes most of the RAM a 4 GB
  PC has left with the browser open. Measure start time and memory on the boot-test VM, and consider Writer and Calc only.

### Updates (OSTree)

grub.cfg is now rebuilt after each deploy and at boot by `updates/device/khoj-grub-cfg`, with boot counting and
rollback, so the earlier static grub.cfg note is closed.

- `updates/device/khoj-update:357-401`: no free-space check before download or deploy. With the rollback deployment still
  on disk a pull can need room for three versions, on a disk that `/var` (student files) shares. Compare free space with
  the delta size plus kernel and initramfs first; undeploy the oldest and `ostree admin cleanup`, or refuse. Set
  `min-free-space-size` in the repo config.
- `updates/device/khoj-grub-cfg:75-84`: the countdown handles only 2 and 1 tries. With `BOOT_TRIES=3`
  (`updates/device/update.conf:37`) the counter never goes down and the device never rolls back. Generate one branch per
  value, or clamp `BOOT_TRIES`.
- No watchdog: a hang that does not panic waits for someone to power-cycle the PC. Add `RuntimeWatchdogSec=30` and load
  `iTCO_wdt` or `softdog`.
- `khoj-update:462,547`: after an update from a stick on another channel, rollback deletes this computer's own channel ref
  instead of the staged one. Record the staged ref in `$STATE`.
- `updates/publish/publish.sh:128-133`: dropping the largest deltas when over the Pages budget leaves devices with
  `INTERNET_REQUIRE_DELTAS=1` unable to update. Fail the publish instead, or record which versions lost their delta.
- `khoj-update-apply.timer` runs every 5 minutes even with nothing staged (each run asks policyd and `ostree admin status`);
  skip unless `$STATE/staged-source` exists. Add `MemoryHigh=1G` to `khoj-update.service` for delta apply on 4 GB.

## Correctness

- `web/internal/system/system.go` (Wi-Fi join, around `AddAndActivateConnection`): the Wi-Fi password is passed on
  `busctl`'s command line (readable in `/proc/<pid>/cmdline`), every attempt adds a new saved profile (wrong passwords pile
  up and NetworkManager keeps retrying them), and only WPA-PSK is handled. Reuse or update the saved connection for the
  SSID, delete it when activation fails, and keep the secret off the command line.
## Performance (4 GB, 2-core PCs)

### Measured by perf.yml (4 GiB, 2 vCPUs, disk at 100 MB/s and 400 IOPS)

Numbers from `.github/workflows/perf.yml` runs; `perf/baseline.json` has the full report. perf/ owns the budgets
(`perf/budgets.json`: boot to kiosk under 40 s, idle RAM under 900 MiB, no OOM with browser + tutor + Books). Without
perf/'s tuning, today's image passes all three, with little room: kiosk loaded 34 to 39 s after the kernel starts on the
second boot, 771 to 777 MiB idle, 1.74 GiB at the peak (Books with search open while the tutor answers), no OOM and no
swap used. Tutor: first token 7.2 to 7.4 s on the first question (model load 5 s), 2.2 s after. On the runner's fast
cores; an old Celeron is slower (`cpu_quota` input to try).

- **Where the second boot's 34 s go** (no perf tuning): kernel and initrd 4 s; `khoj-profiles.service` starts at
  9.8 s and is ready at 13.8 s, and `khoj-kiosk.service` waits for it (`profiles/dist/40-khoj-profiles.conf`, `After=`);
  Cage starts the session 6 s later; the browser process starts at 22.0 s but begins loading the profile picker
  (`127.0.0.1:8740`) only at 30.8 s, which is loaded at 33.7 s. With perf/'s preload and CPU weights the browser goes
  from its process start to a loaded page in 3.9 s instead of 11.7 s (kiosk loaded at 29.2 s). `profiles/`: 4 s before
  the kiosk may start is the largest single wait on the path; decide the session from the state file before anything
  else (or write the runtime drop-in from a small oneshot) and do the rest after `READY=1`.
  **Done (boot-trim):** the 4 s were not khoj-profiles' own work (its `daemon-reload` takes 0.25 s) but its start-up
  beside a dozen Go services that all started at about 11 s and paged their binaries in from the throttled disk; none
  of them logged before 13.6 to 14.7 s. khoj-profiles now starts beside khoj-policyd (no `After=khoj-policyd.service`)
  and asks it every 100 ms until it answers, and most of the other services start on first use (below). Run
  51790692390 against 51788543186 (main, same day): kiosk loaded at 21.3 s instead of 27.0 s on the second boot,
  browser process at 17.1 s instead of 23.1 s, and khoj-profiles is off the critical chain.
- **`khoj-lab-grub.service` runs on every boot** (`lab/`): 6 s on one second boot and 94 s on another, beside the kiosk,
  on a 2-core PC with a slow disk. Run it only when the OSTree deployments changed (its `.path` unit already watches
  them), not at every boot.
- **Idle RAM is growing fast (all components).** Idle (home screen, MemTotal - MemAvailable) went from 649 MiB to
  777 MiB in three hours of new components (budget: 900 MiB). About a dozen always-on Go services cost 12 to 16 MiB each
  (`khoj-store` 32 MiB, `khoj-requests`, `khoj-profiles`, `khoj-fleet-agent`, `khoj-exam-agent`, `khoj-hub-ctl`,
  `khoj-beta`, `khoj-classroom-agent`, `khoj-tutor`, `khoj-wiki`, ...). Anything that is not needed on every boot should
  be socket-activated and exit when idle (as `khoj-tts` does), or be folded into an existing daemon. Owners: `store/`,
  `requests/`, `fleet/`, `exam/`, `hub/`, `beta/`, `classroom/`.
  **Done (boot-trim), run 51790692390 against 51788543186:** idle 712.8 MiB instead of 792.7 MiB, the khoj units'
  memory at idle 118 MiB instead of 280 MiB, peak 1.48 GiB instead of 1.54 GiB, no OOM. A `.socket` unit holds each
  port and the service exits after 10 minutes without a request (the same `activation.go` in each main package):
  `khoj-store` (not while an install or a guardian request is open; its Flatpak remote setup is
  `khoj-store-setup.service`, once per boot before the first start), `khoj-requests` (not while an ask has work left),
  `khoj-beta` (`khoj-beta-health.timer` starts it hourly for the opt-in counts), `khoj-tutor`, `khoj-coding`,
  `khoj-skills`, `khoj-lifeskills`, `khoj-reading`, `khoj-wiki` (kiwix-serve behind `systemd-socket-proxyd`, stopped
  when unneeded) and `khoj-classroom-agent` (in no class only; at boot only while in a class, by a `.path` unit).
  `khoj-exam-agent` runs only once the PC is set up for exams (`/etc/khoj/exam.conf`, or a past server attempt).
  Cost: the first Wikipedia page after boot (or after 10 idle minutes) waits about 4.6 s for kiwix-serve to open its
  ZIM files (0.1 s before); the tutor's first answer +0.5 s. Still always on, on purpose: `khoj-fleet-agent` (counting
  lab use from boot is the product; it has no "configured" state to wait for), `khoj-profiles`, `khoj-web`,
  `khoj-policyd`. The classroom agent was still up in the idle sample because the kiosk page asks it once at start;
  it leaves 10 minutes later.
- **Requests for components boot-trim may not change** (measured idle memory from run 51790692390):
  - `policyd/` (for `hub/`): `khoj-hub-ctl` (12 MiB) applies a dashboard policy of hub `"on"` only while it runs, and
    it checks policyd every 10 s, so it cannot exit when idle yet. When the hub setting in force is `"on"`,
    `applyHub` (`internal/enforce/hub.go`) should start it (`systemctl start --no-block khoj-hub-ctl.service`, or one
    request to `127.0.0.1:8736`); then hub-ctl can take the same socket and idle exit as the others, with its idle
    exit held while the hub runs or the teacher's switch is on (a version of this was written and set aside for this).
    **Done in `policyd/`:** `applyHub` starts `khoj-hub-ctl.service` (`systemctl start --no-block`) while the hub in
    force is `"on"` and it is not running, at most once a minute; never for `"teacher"`, `"off"` or exam mode.
    **Done in `hub/`:** `khoj-hub-ctl.socket` (8736) and `khoj-hub-ctl.path` (the switch file, kept only while the
    teacher's switch is on) start it; the service is no longer in multi-user. It exits after 10 idle minutes only while
    `ctl.MayExit`: the hub is inactive or failed, the switch is off, policyd answered and its `hub` is not `"on"`. Hub CI
    (`phones`) checks it under `systemd-socket-activate`: it stays up with the switch on and with the policy `"on"`,
    and exits with status 0 once both are off.
  - `updates/`: `khoj-update-idle.service` (6.8 MiB, `khoj-update idle-watch`, `Restart=always`) and
    `khoj-update-boot.service` (4.6 MiB) are resident at idle. The idle watch could be a timer (or a logind idle hint
    check from the existing `khoj-update.timer`), and the boot unit could exit once its check is done.
  - `policyd/` itself (30 MiB) stays always on; nothing to change there for boot time (3.1 s, not on the kiosk's
    critical chain any more).
- **`khoj-lifeskills.service` crash-looped** (`apps/life-skills/`; gone in run 51776571609, keep the restart limit): 57 to 240 restarts per boot (`documents folder: mkdir
  /var/home/student: permission denied`), each one a process start on a 2-core PC. Create the folder with tmpfiles.d or
  `StateDirectory=`, and add `StartLimitBurst=`/`RestartSec=` so a broken unit stops trying. **Done (boot-trim):**
  `StartLimitIntervalSec=60`, `StartLimitBurst=5`, `RestartSec=5`; it also starts on first use now.
- **The boot report holds `graphical.target` for up to 180 s** (`overlay/rootfs/usr/lib/khoj-os/boot-report`,
  `khoj-boot-report.service`): it is `WantedBy=graphical.target`, so the target waits for it (targets order after what
  they want), and it only looks for the student's browser. Since `profiles/` runs the kiosk as `khoj-greeter` (the
  profile picker), it waits the whole 180 s and prints "browser NOT running", and `systemd-analyze` reports a
  190 s boot. Look for the browser of whatever user `khoj-kiosk.service` runs as, and make the report `Type=exec`
  (a oneshot that a target wants holds the target until it exits).
- **Kiosk policy hides the kiosk from DevTools** (`overlay/rootfs/etc/khoj/policies/managed/khoj-os-kiosk.json:2`,
  policyd `internal/enforce/chromium.go:87`): `DeveloperToolsAvailability: 2` empties `/json/list`, so the integration
  e2e (`ci/integration/e2e/e2e.mjs`) never reaches the kiosk and falls back to a runner browser. The test hook
  (`ci/integration/rootfs-hook/`) can add a last-sorting policy file with `DeveloperToolsAvailability: 1`, as
  `perf/ci/bench-hook/install-into-rootfs.sh` does.
- **Test image without books** (`.github/workflows/integration.yml`, "NCERT books from the self-hosted web-prebuild
  artifact"): it replaces the demo book whenever `wp/dist/books/index` exists, also when that index is empty (`[]`), so
  the test image ends up with no books and the Books checks have nothing to search. Check `jq -e 'length > 0'` on
  `index/manifest.json` first, as `perf.yml` does.
- **Printing and disk services start at every boot** (`hardware/install-into-rootfs.sh`): `cups.service`,
  `avahi-daemon.service` and `udisks2.service` start beside the kiosk (2.1 s for udisks2 on the second boot). All three
  can start on first use: keep `cups.socket`/`cups.path` and disable `cups.service`; `avahi-daemon.socket`; udisks2 is
  D-Bus activated. (`khoj-hwcheck.service`, 3 s, only runs in QEMU, so it slows the CI numbers but not real PCs.)
  **Done (boot-trim):** `cups.service`, `avahi-daemon.service` and `udisks2.service` are no longer enabled; cupsd
  starts from `cups.socket`, `cups.path` or `printer.target` (a USB printer plugged in), avahi from its socket or
  D-Bus (the `dbus-org.freedesktop.Avahi.service` alias is kept), udisks2 from D-Bus. None of them is in the second
  boot's slowest units in run 51790692390; `hardware.yml`'s install test checks the links.
- **Kiosk browser flags: turn off the back-forward cache and the spare renderer** (image,
  `overlay/rootfs/usr/local/bin/khoj-session:12`). Measured with `perf.yml`'s `chromium_flags` input
  (`--disable-features=BackForwardCache,SpareRendererForSitePerProcess`, added to the existing list, since Chromium keeps
  only the last `--disable-features=`):
  - back on the home screen after opening Books, Ask, Wikipedia and Coding, the browser holds 483 MiB (13 processes)
    instead of 708 MiB (20 processes): the kiosk has no Back button, but the pages it left stay alive in the
    back-forward cache, plus a spare renderer;
  - Books with search open: 701 MiB instead of 879 MiB; the peak while the tutor answers drops by about 200 MiB.
  - In 2 of 3 runs with the cache on, opening Coding (`/coding/`, from the home screen) waited 12.1 to 12.2 s for the
    first byte from khoj-web (4 ms with it off), probably Chromium's 6-connections-per-host limit with cached pages
    still holding requests to `127.0.0.1:8730`. `web/`: check the shell for requests that stay open.
  - The browser also starts an on-device model service (`--utility-sub-type=on_device_model...`, about 10 MiB) that
    fails ("Error loading backend") and stays. Disabling `OptimizationGuideOnDeviceModel` and `OnDeviceModelService`
    did not stop it; try the `GenAILocalFoundationalModelSettings: 1` policy (no on-device model) in the kiosk policy.
  - `--renderer-process-limit` is not needed: with these flags the kiosk stays at about 13 processes. Low-end device
    mode was not tried (it trades rendering quality for memory); measure it with the same input if RAM gets tight.

### From reading the code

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
  The coding server only serves static files; khoj-web could serve that folder and save a process. **Done
  (boot-trim):** both start on first use (see "Idle RAM" above); serving coding from khoj-web is still open (`web/`).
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
- **Tutor ships both models** (`tutor/install-into-rootfs.sh`): about 1.5 GB, though 4 GB PCs never use the 1.7B model.
- `policyd/internal/pin/pin.go:27`: 600,000 PBKDF2-SHA256 iterations is roughly 0.5 to 1.5 s per check on an old
  Celeron, and checks are serialised. Measure on the boot-test VM and note it in the README.

## CI

- `.github/workflows/dashboard.yml:6`: the paths filter leaves out `policyd/internal/policy/**`,
  `policyd/internal/dashboard/**` and `docs/contracts.md`, so a contract change does not run the dashboard tests.
  `playwright@1` is unpinned and there is no lockfile.
- `.github/workflows/integration.yml`: runs on a 30-minute cron even when `main` has not changed. Skip when the last
  successful run was for the same commit.
