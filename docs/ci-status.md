# CI status (main)

Kept by the CI watcher. The table is the latest *completed* run of each workflow on `main`; it is refreshed
about every 15 minutes. Open items for component owners are below it, newest first.

Last updated: 2026-12-25 07:40 UTC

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

- 04d7e4f: gofmt `policyd/internal/enforce/chromium.go` (policyd workflow red on 4af7af1).
- e479007: `build.yml` prebuild loop line was 134 characters; wrapped so yamllint passes (Lint and privacy red on dbcec6f).

## Open items for owners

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
