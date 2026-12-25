# CI status (main)

Kept by the CI watcher. The table is the latest *completed* run of each workflow on `main`; it is refreshed
about every 15 minutes. Open items for component owners are below it, newest first.

Last updated: 2026-12-25 07:30 UTC

| Workflow | Last result | Commit | Owner | Notes |
|---|---|---|---|---|
| Build and boot-test image | in progress (build + UEFI boot green at 39f206a) | 39f206a | image (`recipes/`, `scripts/`, `overlay/`) | First green image build and UEFI boot. BIOS boot test still running. The old `install-into-rootfs.sh: 22: Syntax error: redirection unexpected` (run 51743552528) was fixed in ca68c04: hooks now run with `bash -eu`. |
| Integration (all components, boot, end-to-end) | cancelled (9afcb9b); next run in progress | 1890e30 | integration (`ci/integration/`) | The cancel was during the tutor prebuild (infra or a manual cancel). Run 51743967858 is in the test-image boot and e2e stage. |
| Lint and privacy | failure (dbcec6f), fixed in e479007 | dbcec6f | ci (`ci/`) | yamllint line-length in `build.yml` line 73. |
| Languages (Hindi typing, read-aloud) | failure (b29200e); fix in progress | b29200e | lang (`lang/`) | cage build failed; 65f4450 adds wlroots' log header, run in progress. |
| Tutor | failure (81e5b3a); fix in progress | 81e5b3a | tutor (`tutor/`) | `maths-hint` refused (not_in_passages) with Qwen3-1.7B AVX2; 1ff49a3 targets this, run in progress. |
| web (khoj-web, shell, books) | failure (65db8bb) | 65db8bb | web (`web/`) | See open item 1. |
| web prebuild | success | 65db8bb | web | |
| web NCERT hashes (self-hosted) | success | 7b9dd09 | web | |
| hub (classroom hub mode) | success | 0a3c5b3 | hub (`hub/`) | |
| Dashboard device policies | success | 5c08352 | dashboard | |
| Apps (offline Wikipedia and coding) | success | 139057f | apps (`apps/`) | |
| policyd | success | 9cb29a5 | policyd (`policyd/`) | |
| ui-setup | success | d42a35a | setup | |
| Render design options | success | c4ccf00 | design | |
| Self-hosted runner smoke test | success | d24d7aa | runner | |

## Fixed by the CI watcher

- e479007: `build.yml` prebuild loop line was 134 characters; wrapped so yamllint passes (Lint and privacy was red on dbcec6f).

## Open items for owners

1. **web/** - [run 51745446189](https://github.com/roshanasingh4/khoj-os/actions/runs/51745446189), job `screens`, step Screenshots, shot `getbooks-failed-en`.
   Error: `[fresh] indexing in the browser did not finish: page.waitForSelector: Timeout 300000ms exceeded`, preceded by many
   `indexer Invalid PDF url data: either string or URL-object is expected in the url property. demo101.pdf`.
   Suggested fix: the in-browser indexer passes something other than a string/URL (likely `undefined` or an object) to PDF.js
   `getDocument({url})` for the demo book in the "fresh" scenario; check the URL built for `demo101.pdf` after the getbooks
   import, and make the screenshot wait fail fast on an indexer error instead of waiting 5 minutes.
   Status: watching the next run (53ac25f) to confirm it still fails.
