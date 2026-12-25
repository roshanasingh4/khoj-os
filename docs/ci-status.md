# CI status (main)

Kept by the CI watcher. The table is the latest *completed* run of each workflow on `main`; it is refreshed
about every 15 minutes. Open items for component owners are below it, newest first.

Last updated: 2026-12-25 10:35 UTC (table: latest finished run of each workflow on main, cancelled runs left out).

| Workflow | Last result | Commit | Run | Notes |
|---|---|---|---|---|
| Beta programme (feedback, software updates, health counts) | **failure** | 2c21f16 | [51767503692](https://github.com/roshanasingh4/khoj-os/actions/runs/51767503692) |  |
| Branding | **failure** | 60b9e64 | [51768671020](https://github.com/roshanasingh4/khoj-os/actions/runs/51768671020) |  |
| Dashboard device policies | **failure** | 85c325a | [51769018190](https://github.com/roshanasingh4/khoj-os/actions/runs/51769018190) |  |
| Desktop session (labwc, khoj-shell) | **failure** | d261562 | [51768910167](https://github.com/roshanasingh4/khoj-os/actions/runs/51768910167) |  |
| Fleet lab reports | **failure** | 23b119d | [51768528310](https://github.com/roshanasingh4/khoj-os/actions/runs/51768528310) |  |
| Lint and privacy | **failure** | b65d7dd | [51769934400](https://github.com/roshanasingh4/khoj-os/actions/runs/51769934400) | Remaining shellcheck notes fixed after this run (desktop/ci, docs/guides/ci, updates/ci). |
| Performance (4 GB, 2-core PC) | **failure** | 46bbe25 | [51767001445](https://github.com/roshanasingh4/khoj-os/actions/runs/51767001445) |  |
| Reader mode (read-aloud, line focus, glossary, high contrast) | **failure** | d37d9d4 | [51765650956](https://github.com/roshanasingh4/khoj-os/actions/runs/51765650956) |  |
| Reading coach | **failure** | 8180270 | [51766031604](https://github.com/roshanasingh4/khoj-os/actions/runs/51766031604) |  |
| Secure Boot | **failure** | 60b9e64 | [51768887917](https://github.com/roshanasingh4/khoj-os/actions/runs/51768887917) |  |
| Updates (USB stick, LAN mirror, rollback, publish) | **failure** | 4fccc99 | [51765898816](https://github.com/roshanasingh4/khoj-os/actions/runs/51765898816) |  |
| User guides (dashboard help and OS Help app) | **failure** | 85c325a | [51769018261](https://github.com/roshanasingh4/khoj-os/actions/runs/51769018261) |  |
| a11y (screen reader) | **failure** | dfa15c6 | [51767267769](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267769) | wev fix works; now `spd-say --wait` times out after 15 s, so "Screen reader on" is never spoken (a11y/, speech-dispatcher in the test). |
| exam (school lab exam mode) | **failure** | dfa15c6 | [51767267675](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267675) |  |
| hub (classroom hub mode) | **failure** | be5ab49 | [51768634416](https://github.com/roshanasingh4/khoj-os/actions/runs/51768634416) | Phone screenshots: 404 `/books/impact.js` through the hub proxy (impact/ hook not routed) and 403 on `/api/tts/v1/voices/install`; hub/ with impact/ and lang/. |
| store (Khoj Apps) | **failure** | dfa15c6 | [51767267827](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267827) |  |
| ui-setup | **failure** | 624ba1a | [51767961555](https://github.com/roshanasingh4/khoj-os/actions/runs/51767961555) |  |
| Apps (offline Wikipedia and coding) | success | f41be36 | [51769576708](https://github.com/roshanasingh4/khoj-os/actions/runs/51769576708) |  |
| Build and boot-test image | success | 4508adb | [51765358719](https://github.com/roshanasingh4/khoj-os/actions/runs/51765358719) | Build, UEFI and BIOS boot pass with the GRUB theme and first-boot setup. 7360e6a (bare-user repo, about 7 min faster) is running. |
| Classroom | success | dfa15c6 | [51767267730](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267730) |  |
| Core apps and Settings | success | d261562 | [51768910368](https://github.com/roshanasingh4/khoj-os/actions/runs/51768910368) |  |
| Hardware (firmware, drivers, device matrix) | success | 876fa70 | [51763966586](https://github.com/roshanasingh4/khoj-os/actions/runs/51763966586) |  |
| Impact (learning reports without tracking children) | success | dfa15c6 | [51767267912](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267912) |  |
| Languages (Hindi typing, read-aloud) | success | 4fccc99 | [51765898820](https://github.com/roshanasingh4/khoj-os/actions/runs/51765898820) |  |
| Life skills (practice missions and My Documents) | success | dfa15c6 | [51767267803](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267803) |  |
| Maths practice | success | dfa15c6 | [51767267721](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267721) |  |
| On-screen keyboard (khoj-osk) | success | c4528f3 | [51769297067](https://github.com/roshanasingh4/khoj-os/actions/runs/51769297067) |  |
| Release tools (versions, changelog, licences, guards) | success | 4fccc99 | [51765898782](https://github.com/roshanasingh4/khoj-os/actions/runs/51765898782) |  |
| Remote controls end to end | success | cfca88c | [51768508889](https://github.com/roshanasingh4/khoj-os/actions/runs/51768508889) |  |
| Render design options | success | cc6e742 | [51766641596](https://github.com/roshanasingh4/khoj-os/actions/runs/51766641596) |  |
| Requests (more time, apps, sites, extra hours) | success | cfca88c | [51768508868](https://github.com/roshanasingh4/khoj-os/actions/runs/51768508868) |  |
| School | success | dfa15c6 | [51767268022](https://github.com/roshanasingh4/khoj-os/actions/runs/51767268022) |  |
| Typing and office skills | success | dfa15c6 | [51767267954](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267954) |  |
| compliance | success | 777dd8d | [51769995361](https://github.com/roshanasingh4/khoj-os/actions/runs/51769995361) |  |
| i18n (catalogs, loader, overflow) | success | f41be36 | [51769576773](https://github.com/roshanasingh4/khoj-os/actions/runs/51769576773) | All 8 overflow jobs pass through the real runtime (no swapping), Books with the demo shelf. |
| policyd | success | 9a9e34a | [51768301441](https://github.com/roshanasingh4/khoj-os/actions/runs/51768301441) |  |
| policyd clock (QEMU) | success | 9a9e34a | [51768301332](https://github.com/roshanasingh4/khoj-os/actions/runs/51768301332) |  |
| profiles | success | 74120e9 | [51767872880](https://github.com/roshanasingh4/khoj-os/actions/runs/51767872880) |  |
| safety | success | 4508adb | [51765290458](https://github.com/roshanasingh4/khoj-os/actions/runs/51765290458) |  |
| web (khoj-web, shell, books) | success | be5ab49 | [51768634279](https://github.com/roshanasingh4/khoj-os/actions/runs/51768634279) |  |
| web prebuild | success | dfa15c6 | [51767267688](https://github.com/roshanasingh4/khoj-os/actions/runs/51767267688) |  |
| welcome-tour | success | dfa15c6 | [51767268120](https://github.com/roshanasingh4/khoj-os/actions/runs/51767268120) |  |

## Fixed by the CI watcher

- hub signed time: `GET http://khoj.lan/time/v1?nonce=` (contract "Hub time"), signed by khoj-hub-ctl with a key made
  once; the teacher view shows the public key to pin in `/etc/khoj/hub-time.conf`. Pinning it on lab computers at
  enrolment needs the school or lab enrolment to carry the key: not done yet (no hub key in the enrolment reply).
- i18n overflow pass: home and Books are now rendered by the real khoj-web (built in the job), and a screen that is a
  stub, an error page or almost empty fails (round 8).
- 08:25: about 300 superseded queued push runs cancelled (newest run of each workflow kept), to free runners.
- 2d3c215: `integration.yml` gate job: a scheduled run whose commit was already tested by the last finished run skips.
- 23b60e0, c005e65: review follow-ups for skills-typing and lang (see the review section).
- d1917a6: `apps/install-into-rootfs.sh` and `apps/ci-prebuild.sh` ran only wiki and coding, so life-skills, skills-typing
  and reader-mode (and any later `apps/<app>/`) never reached the image. They now run every `apps/<app>/` hook (wiki and coding
  first). Verifying with a dispatched image build ([run 51749169903](https://github.com/roshanasingh4/khoj-os/actions/runs/51749169903)).
  Note: `apps/practice` and `apps/welcome-tour` do not exist on main yet; they are picked up automatically once they land with hooks.
- 04d7e4f: gofmt `policyd/internal/enforce/chromium.go` (policyd workflow red on 4af7af1).
- e479007: `build.yml` prebuild loop line was 134 characters; wrapped so yamllint passes (Lint and privacy red on dbcec6f).

## Security review follow-ups (from docs/security-review.md)

- **H1 (hub) - done by the CI watcher (2fc6aff).** `khoj-hub-net up` refuses to start the hub network when `nft` is
  missing or the ruleset fails to load, takes the link back down, and writes `no_firewall` to `run/error` (teacher view
  explains it in English and Hindi). `hub/tests/netns.sh` checks both cases. nftables is in `recipes/rootfs.yaml`.
- **H2 (hub owner; policyd for the exam-mode part).** The teacher view shows the hotspot password and its QR code to
  whoever sits at the kiosk, without the PIN. Suggested design: `GET /v1/status` drops `password`; a new
  `POST /v1/wifi` `{guardian_pin}` (checked through policyd like `/v1/start`) returns `{ssid, password}`; the teacher
  view shows "Show the Wi-Fi code" and asks for the PIN, then shows the code until the page is left or after 10 minutes.
  Update `docs/contracts.md` (`/v1/status` fields) and `hub/tests/screens.mjs`. policyd: do not allow
  `http://127.0.0.1:8736` in exam mode (`policyd/internal/enforce/chromium.go:82`). Not done here: it changes the
  teacher flow and its screenshots, and the hub owner is active.
- **S1 (web agent).** School labs share one browser profile, so one child's history and sign-ins are left for the next.
  Password manager, autofill and sign-in are off since a9d991e; still open: a fresh profile per session in school mode
  (for example a profile directory on tmpfs, `--user-data-dir` under `/run/user/<uid>`, wiped at logout).
- **S2 - done by the CI watcher.** README's privacy section now says the family DNS filter sends site names to Cloudflare
  for Families and that a guardian can turn it off. Still open for setup/web: the same sentence on the setup screen's
  privacy step; for policyd: an optional school resolver address in the policy.
- **D1 (dashboard-commands agent).** Re-linking takes over an existing computer entry by its self-reported device id
  (`docs/security-review.md`, D1). Bind the entry to the device token issued at the first link; a new link with a known
  id must create a new entry (or need the parent to confirm the replacement) instead of taking over the old one.
- **I4/R1 (user-guides agent).** Add a step to the setup guides for guardians and lab admins: set a firmware (BIOS/UEFI)
  setup password, turn USB and network boot off (or put the internal disk first), then turn Secure Boot on. Setup/web
  owner: the same advice on the guardian setup screen.
- **R1 (image owner, with secureboot, updates and installer).** GRUB finds the root with `search --label khoj-root`, so a
  USB stick with a partition labelled `khoj-root` can be picked instead. Use `search --fs-uuid <root uuid>` everywhere the
  line is written, together, or a later grub.cfg rewrite puts the label back: `scripts/install-bootloader.sh:32`,
  `secureboot/install-esp.sh:31` (the ESP stub), `updates/device/khoj-grub-cfg:51` (rebuilds grub.cfg after each deploy;
  read the UUID of the mounted sysroot), `installer/ci/live-finish.sh:8-17` (rewrites the label for the live stick) and the
  installer itself (give each installed disk a fresh root UUID and rewrite the stub, or every PC from one image shares it).
  Tests that match the label: `.github/workflows/installer.yml:75`, `updates/ci/test-grub-cfg.sh:31`. Not done by the CI
  watcher: five components and the installer flow.

## Review follow-ups by owner (from docs/review-notes.md)

Each owner has the file:line details in `docs/review-notes.md`; this is the list of what is theirs.

- **web/ - URGENT: Wi-Fi password on the command line.** `web/internal/system/system.go` (Wi-Fi join, around
  `AddAndActivateConnection`) passes the Wi-Fi password on `busctl`'s command line, readable by any local user in
  `/proc/<pid>/cmdline`. Keep the secret off the command line (D-Bus call from Go, or pass it on stdin), reuse or update the
  saved connection for the SSID instead of adding one per attempt, and delete it when activation fails.
- **web/ - first-boot race.** `needsSetup` in `web/internal/server/server.go` shows home when policyd is not up yet, and
  `pollState` (`web/www/shared/khoj-os.js:268`) never sends the page to `/setup/` on `onboarded === false`. Redirect in
  `pollState`; image owner: order `khoj-kiosk.service` after `khoj-web.service`.
- **dashboard/ and policyd/ (policyd2 agent) - validation drift and the pairing-code 401.** One app-id rule (Flatpak ids are
  case-sensitive), dashboard enforces policyd's 64 KiB limit, agree on run hours with start == end, same device-name rule,
  shared JSON fixtures that both validators run. Pairing-code devices: `authOSDevice` rejects the token from
  `POST /api/v1/enroll`, policyd then forgets the link on 401, so code-linked devices unlink on their first poll. Create
  the `os_devices` row at enroll (dashboard) or change the contract (both). Also: collecting a claim twice within the window,
  and showing "not applied" when the device's ETag lags.
- **hub/ - AP isolation, firewall fail-open, queue mismatch.** `hub/sbin/khoj-hub-net:100` carries on without firewall
  rules when `nft` is missing: fail closed. The hotspot (`[wifi]` section around line 152) lets phones reach each other:
  turn on AP isolation. `hub/internal/proxy/proxy.go:126` allows 8 questions at once but the tutor queues 4: match the tutor.
- **updates/ - free space, watchdog, rollback ref.** `updates/device/khoj-update:357-401` has no free-space check before
  download or deploy (set `min-free-space-size`, clean up or refuse). Add `RuntimeWatchdogSec=30` and a watchdog driver
  (`iTCO_wdt` or `softdog`). `khoj-update:462,547`: rollback after a stick update on another channel deletes this PC's own
  channel ref; record the staged ref in `$STATE`. (Also in the notes: `khoj-grub-cfg` countdown with `BOOT_TRIES=3`.)
- **perf/ (with image, apps/wiki, tutor) - font cache, lazy kiwix, one tutor model per tier.** Build the fontconfig cache
  at image time under `/usr` with font folder mtimes at 0 (image owner, `scripts/ostree-prepare-tree.sh` empties `/var`).
  Start kiwix-serve on demand with a socket and `systemd-socket-proxyd --exit-idle-time` (apps/wiki). Ship one tutor model
  per hardware tier instead of both (about 1.5 GB; 4 GB PCs never use 1.7B) (tutor).

Done by the CI watcher from the review notes (owners finished):

- skills-typing: LibreOffice moved from `apt-get` in the hook to `recipes/rootfs.yaml`, optional with `-t office:no` (23b60e0).
- lang: read-aloud `say` no longer loads a second model next to the service's (waits on 429, falls back only when nothing
  listens, one fallback model at a time under a lock); cage source pinned to upstream 0.2.0 for the relay patch, and the
  install hook checks the installed cage is the `+khoj1` build (c005e65).
- integration: the 30-minute cron skips when main has not changed since the last finished run (2d3c215).

## Open items for owners

17. **khoj-browser (separate repo) - its own updater on Khoj OS.** The browser checks GitHub Releases daily for
    `update.json` (ADR 0011, `browser/khoj/khoj_update.cc`), shows "update available" on the new tab page and offers the
    `.deb` at khoj://update. On Linux nothing turns it off: the only switch is the Windows `AutoInstallUpdates` policy.
    On Khoj OS the browser updates with the OS. Done in the image (scripts/configure-rootfs.sh): the browser's wrapper
    `/opt/khoj/khoj-browser` adds `--host-resolver-rules` mapping the GitHub release-asset hosts to NOTFOUND, for
    the browser process only, so the check fails quietly. (A first version used `/etc/hosts`, which would also have cut
    off `khoj-update-stick`, whose downloads come from GitHub Releases. It was replaced, and the build now fails if
    `/etc/hosts` names a GitHub host.) policyd's URLBlocklist cannot do this: it covers navigations, not the browser's
    background fetches. khoj://update is already behind policyd's `chrome://*` block. Suggested fix in
    the browser: do not start `UpdateChecker` on Linux when `/run/ostree-booted` exists, or when a managed policy
    such as `KhojUpdateCheckEnabled=false` is set. Then the wrapper flag can go.
    policyd2: nothing needed in policyd; the hosts entries do not depend on the family DNS filter.
16. **updates/ - update path, ESP and GRUB theme (M7 follow-up).** grub.cfg is rewritten after every deploy, rollback and
    boot (`khoj-update` `grub_refresh`, lines 402, 550 and 568), and by `khoj-update-grub.path` when ostree runs by hand,
    so the grub.cfg part of M7 is closed. Two things the contracts ask for are not done on updates:
    `secureboot/install-esp.sh <new deployment> <esp>` is never called, so the shim and GRUB on the ESP stay at the
    image's version (docs/contracts.md "ESP layout"); and the GRUB theme is not copied from the new deployment
    (docs/contracts.md, branding). Suggested fix: after `ostree admin deploy` in `khoj-update`, run the new
    deployment's `install-esp.sh` with the ESP mounted, and copy `usr/share/grub/themes/khoj` to `/boot/grub/themes/`.
15. **web/ and dashboard/ - clock tamper follow-ups** (from the coordinator).
    - web/ (guardian screen): show `/v1/state` `events` of kind `clock_changed` as "The computer's clock was changed"
      (हिंदी: "कंप्यूटर की घड़ी बदली गई") with the time, and a "clear" control that asks for the guardian PIN and
      calls `POST /api/policyd/v1/events/clear` (docs/contracts.md, policyd API).
    - dashboard/: take `POST /api/devices/events` (`{ "schema": 1, "events": [ { "kind": "clock_changed", "at" } ] }`,
      reply 200 or 204) and show "clock changed" on the device page in the same words.
    - hub/: done here (see "Fixed by the CI watcher").

10. **web/, policyd/, desktop/ - life skills wiring** (from the coordinator; all three owners are active, so not changed here).
    `apps/life-skills/` installs `khoj-lifeskills` on 127.0.0.1:8739 and a launcher entry
    `/usr/share/khoj-os/apps.d/khoj-lifeskills.json` (`shell_path: /life-skills/`), but nothing else knows about it yet:
    - web/: proxy `/life-skills/*` to `http://127.0.0.1:8739/` and add `/life-skills/` to `ShellRoutes` in
      `web/internal/server/server.go` (as `/wiki/` and `/coding/` are).
    - policyd/: add `"khoj-lifeskills": {"http://127.0.0.1:8739", "http://127.0.0.1:8730/life-skills"}` to the app map in
      `policyd/internal/enforce/chromium.go`, and decide whether it belongs in `DefaultApps` (`internal/policy/policy.go`).
    - desktop/: read launcher entries from `/usr/share/khoj-os/apps.d/*.json` instead of only the fixed
      `desktop/session/apps.json`, so new apps appear without a desktop change. Same applies to skills-typing and reader-mode
      if they ship launcher entries.
11. **branding/** - [run 51748772970](https://github.com/roshanasingh4/khoj-os/actions/runs/51748772970), "Build the brand
    files in Debian trixie". Error: `E: Unable to locate package python3-uharfbuzz` (not packaged in Debian). Suggested fix:
    `pip install uharfbuzz` in a venv in that step (pin the version), or use `hb-shape`/`hb-view` from `libharfbuzz-bin`.
12. **apps/reader-mode/** - [run 51748732576](https://github.com/roshanasingh4/khoj-os/actions/runs/51748732576), prebuild of
    eSpeak NG WebAssembly: `11 errors generated` in `src/libespeak-ng/dictionary.c` (emscripten build). Suggested fix: pin
    eSpeak NG to a release tag known to build with the pinned emsdk, or pass the C standard/flags the upstream wasm build uses.
    The image build tolerates it (the part is left out with a warning unless `KHOJ_STRICT=1`).
13. **lab/** - [run 51748986161](https://github.com/roshanasingh4/khoj-os/actions/runs/51748986161), Lint shellcheck:
    `lab/imaging/khoj-lab-imaging:100` and `:104` SC2337 (`grep -q` in a pipe under pipefail; use `grep -q ... <<<"$(cmd)"`),
    and SC2216 (piping to `cp`). Will fix if still red after the lab owner's next push.
3. **ci/integration/ and web/** - [run 51743967858](https://github.com/roshanasingh4/khoj-os/actions/runs/51743967858),
   job `image (test)`, TEST image boot and end-to-end checks. Error: `FAIL books_search: locator.fill: Timeout 30000ms exceeded`;
   the input resolved to `<input disabled id="bk-q" ...>`. khoj-web is running, so the search box is disabled by the UI,
   probably because the test image has no books index (books are skipped in CI images). Suggested fix: the e2e check should seed
   a demo book/index into the test image (or the web UI should expose why search is disabled and the check should accept the
   empty-library state). Needs integration and web to agree on which.
4. **lang/** - [run 51747046505](https://github.com/roshanasingh4/khoj-os/actions/runs/51747046505), jobs `ime (labwc)` and
   `ime (cage-khoj)`. Error: `FAIL inscript:k: 'k' (wanted /^क$/)`: typed keys reach the browser untransliterated, so the
   InScript engine is not active in the session (portal DBus errors in the log are noise). Suggested fix: check that Fcitx5 is
   started with the InScript/GoVarnam input method as the default for the test session and that the browser has the
   Wayland text-input / IM module env set.
5. **web/** - [run 51745735014](https://github.com/roshanasingh4/khoj-os/actions/runs/51745735014), job `screens`, shot
   `getbooks-failed-en`. Error: `[fresh] indexing in the browser did not finish: page.waitForSelector: Timeout 300000ms exceeded`,
   after many `indexer Invalid PDF url data ... demo101.pdf`. f14b6f6 (absolute URLs for pdf.js in a worker) addresses this;
   remove this item once the web workflow is green.
6. **lang/** - [run 51747841514](https://github.com/roshanasingh4/khoj-os/actions/runs/51747841514), job `tts`.
   Error: `speechd: Exec of module "/usr/lib/speech-dispatcher-modules/sd_espeak-ng" ... failed with error 2: No such file`, then
   `No speech output modules were loaded - aborting`. 445e7f3 made the espeak-ng fallback a module, but its binary is not
   installed in the test. Suggested fix: install `speech-dispatcher-espeak-ng` in the tts job (and the image), or drop the
   espeak-ng fallback module from the speech-dispatcher config when the binary is absent.
7. **apps/skills-typing/** - [run 51747892378](https://github.com/roshanasingh4/khoj-os/actions/runs/51747892378), step
   "ODF checker on pass and fail files, and the task screens". Error: timeout waiting for
   `#checks-panel[data-passed="true"]` at `tests/run.mjs:331`. The checker never reports a pass for the "pass" ODF file.
   Suggested fix: run the checker on the pass fixture outside the browser to see which check fails, then fix the fixture or the rule.
8. **profiles/** - [run 51747873500](https://github.com/roshanasingh4/khoj-os/actions/runs/51747873500). Container test:
   `FAIL: kiosk session: want 'student http://127.0.0.1:8730/', last '1798183959 student  /var/home/student'` (the session
   stand-in logs a different line format or no start URL); UI screenshots: `TimeoutError`. 83781b6 changes the CI session
   stand-in's default start page, which may fix the first; check the second after that run.
9. **compliance / apps/life-skills/** - [run 51748378534](https://github.com/roshanasingh4/khoj-os/actions/runs/51748378534),
   "Telemetry, third-party hosts and CSP". Error: `third-party: purl.org: ... dc="http://purl.org/dc/elements/1.1/"`: XML
   namespace URIs (Dublin Core, xlink) are flagged as third-party hosts. They are identifiers, never fetched. Suggested fix:
   compliance allowlists XML namespace URIs (purl.org/dc, www.w3.org) in the scanner, rather than the component removing them.
