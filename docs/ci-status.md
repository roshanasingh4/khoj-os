# CI status (main)

Kept by the CI watcher. The table is the latest *completed* run of each workflow on `main`; it is refreshed
about every 15 minutes. Open items for component owners are below it, newest first.

Last updated: 2026-12-25 08:05 UTC (table from 07:40: the GitHub API limit for this account is used up until 08:14 UTC)

| Workflow | Last result | Commit | Owner | Notes |
|---|---|---|---|---|
| Build and boot-test image | **success** | 139057f | image (`recipes/`, `scripts/`, `overlay/`) | First green image build: build, UEFI boot and BIOS boot all passed ([run](https://github.com/roshanasingh4/khoj-os/actions/runs/51745118012)). 7 newer builds queued or running. |
| Integration (all components, boot, end-to-end) | failure | 1890e30 | integration (`ci/integration/`), web | Open item 3. Next scheduled run in progress. |
| Lint and privacy | failure | 445e7f3 | ci, plus the file's owner | gofmt `tutor/internal/tutor/safety.go`, shellcheck in `apps/skills-typing/`; a126cd1 fixes both. yamllint is green again (dc82981 folded the recipe's kernel command line). |
| Languages (Hindi typing, read-aloud) | failure | 19eac93 | lang (`lang/`) | Open item 4 (IME) and 6 (TTS). |
| Typing and office skills | failure | 4c9461e | skills-typing (`apps/skills-typing/`) | Open item 7. |
| profiles | failure | d1eef2c | profiles (`profiles/`) | Open item 8. |
| compliance | failure | 9533f1e | compliance, life skills | Open item 9. |
| web (khoj-web, shell, books) | failure | bce0bba | web (`web/`) | Open item 5. |
| Updates (USB stick, LAN mirror, rollback, publish) | cancelled | 3982fbf | updates (`updates/`) | Cancelled in "Host tools" 2 minutes in, not by concurrency (group is per run id): a manual cancel of a superseded run. Two newer runs in progress. |
| Performance (4 GB, 2-core PC) | in progress | | perf (`perf/`) | |
| Tutor | success | cc1d471 | tutor (`tutor/`) | maths-hint passes again. |
| Life skills (practice missions and My Documents) | success | ce8aac7 | life skills (`apps/life-skills/`) | |
| policyd | success | 04d7e4f | policyd (`policyd/`) | |
| safety | success | 4fcefdd | safety | |
| Secure Boot | success | 6812d74 | secureboot | |
| Desktop session (labwc, khoj-shell) | success | 24bf267 | desktop | |
| hub (classroom hub mode) | success | fd2a9a6 | hub (`hub/`) | |
| Apps (offline Wikipedia and coding) | success | ce8aac7 | apps (`apps/`) | |
| Dashboard device policies | success | 0c1ee9e | dashboard | |
| web prebuild | success | f14b6f6 | web | |
| web NCERT hashes (self-hosted) | success | 7b9dd09 | web | |
| ui-setup | success | bce0bba | setup | |
| Render design options | success | 77a779b | design | |
| Self-hosted runner smoke test | success | d24d7aa | runner | |

## Fixed by the CI watcher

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
