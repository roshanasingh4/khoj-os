# Khoj OS (खोज)

Khoj OS is a free, open-source operating system for Indian students, families and school labs. It is built on Debian 13
(trixie) as an OSTree system, and it is made to run well on old PCs with 4 GB of RAM. The computer starts straight into
the [Khoj browser](https://github.com/roshanasingh4/khoj-browser) and keeps working without internet: NCERT books with
search, a tutor that runs on the computer itself and answers only from the textbook, offline Wikipedia and offline coding,
in English and Hindi. A parent or school links the computer to a dashboard they run themselves and decides when it runs,
which apps and sites it can open and whether new apps can be installed. The system is read-only, updates in one step and
rolls back if an update fails, so a student cannot break it.

> **Status: early development.** There is no stable release yet. Development builds are published as pre-releases when
> the full integration test passes (see [Building](#building)). A Hindi README is planned; a short stub is in
> [`docs/README-hi.md`](docs/README-hi.md).

## What's inside

Status comes from the GitHub Actions runs on `main`: **working** means the component's workflow passes, **in progress**
means it is written but its workflow does not pass yet, **planned** means it is not written yet.

| Component | Folder | What it does | Status |
|---|---|---|---|
| Image build and boot test | `recipes/`, `scripts/`, `overlay/` | debos builds Debian trixie, commits it to OSTree and makes a UEFI and BIOS disk image; QEMU boots it | In progress |
| Integration and pre-release | `ci/integration/` | Builds the whole OS with every component, boots it and tests it end to end, then publishes a pre-release | In progress |
| `khoj-web` | `web/` | Local web server, the OS shell and system bar, offline books search and reader, design system | Working |
| Getting books on the device | `web/` | Downloads NCERT books from the official site, or imports them from USB, and indexes them on the computer | In progress |
| Books manifest and search model | `web/books-pipeline/` | Pins the NCERT file list and checksums, and fetches the search model, in CI | In progress |
| Setup, guardian and time-over screens | `web/www/setup/`, `guardian/`, `blocked/` | First-boot onboarding, parent linking by QR or code, guardian PIN, "Computer time is over" | Working |
| `khoj-policyd` | `policyd/` | Device policy daemon: run hours, daily limit, allowed apps, install lock, browser policy, DNS filter | Working |
| `khoj-tutor` | `tutor/` | Local tutor service supervising llama.cpp, grounded in textbook passages | In progress |
| Offline Wikipedia | `apps/wiki/` | kiwix-serve with Hindi Wikipedia mini by default | Working |
| Offline coding | `apps/coding/` | Python playground (Pyodide) and block coding (Blockly) | Working |
| Classroom hub mode | `hub/` | One PC runs a classroom hotspot and serves books, Wikipedia, coding and the tutor to phones, with a teacher view | In progress |
| Dashboard device policies | `dashboard/` | Device-policy extension and parent pages for the self-hosted Khoj dashboard | Working |
| User guides and Help app | `docs/guides/`, `help/` | Guides for parents, teachers, lab admins and students in English and Hindi: `/help` on the dashboard and a Help app on the computer | In progress |
| Lint and privacy guard | `ci/` | Privacy scan, file checks, shellcheck, yamllint, actionlint, gofmt and go vet | Working |
| Desktop shell | `design/desktop/` | A full desktop with a taskbar, launcher, quick settings and notifications | Planned (design mockups only) |
| Offline updates | | OSTree deltas and Flatpak bundles from a USB stick or a LAN mirror | Planned |

## Screenshots

No screenshots are committed to the repo. The screens are HTML mockups under [`design/`](design/), and the
[Render design options](https://github.com/roshanasingh4/khoj-os/actions/workflows/design-options.yml) workflow renders
them to PNG on every change. Open the latest successful run and download the `design-shots` artifact to see them.

The chosen desktop identity is [Abhrak](design/desktop/2-abhrak/index.md) (अभ्रक, mica): a desktop with a centred
taskbar that people who have used a school or cyber-cafe PC will recognise, a compass-needle launcher, a time-left
indicator set by the guardian, and Sahyadri hills as the wallpaper. Its mockups cover the desktop, start menu, quick
settings, notifications, parental controls and lock screen, in light and dark, in English and Hindi. The research behind
it is in [`design/research.md`](design/research.md).

## Architecture

**The base system.** Khoj OS is Debian 13 (trixie) for amd64, deployed with OSTree in the same way as Endless OS. The
root filesystem is read-only. An update is a new OSTree deployment: it applies completely or not at all, and if the new
version fails to boot, the PC goes back to the previous one. `/var` and `/home` hold the data that changes. The image
boots on both UEFI and BIOS PCs.

**The session.** Today the computer boots into a kiosk: the Cage Wayland compositor runs the Khoj browser full-screen
(`khoj-kiosk.service`), opened at `http://127.0.0.1:8730/`. Every screen (home, books, setup, guardian, time-over) is a
local page that uses one design system, [`web/www/shared/`](web/www/shared/README.md), so the OS looks like one system
rather than a web page: a system bar with real Wi-Fi, battery, volume and power state, no URLs, no browser menus and
no browser shortcuts. A full desktop session has been designed (see [Screenshots](#screenshots)) but is not built yet.

**Local services.** Every service listens on `127.0.0.1` only and runs as a hardened systemd unit. The full API
contracts are in [`docs/contracts.md`](docs/contracts.md).

| Service | Address | What it does |
|---|---|---|
| `khoj-web` | `http://127.0.0.1:8730/` | The shell, books, setup and guardian screens; proxies `/api/policyd/*`, serves `/api/system/*` and `/api/books/*` |
| `khoj-policyd` | `http://127.0.0.1:8731/`, admin socket `/run/khoj/policyd.sock` | Onboarding, guardian PIN, dashboard link and policy enforcement |
| `khoj-tutor` | `http://127.0.0.1:8733/` | Answers questions from textbook passages; the model runs in llama.cpp on a private unix socket |
| `khoj-wiki` | `http://127.0.0.1:8734/` | Offline Wikipedia (kiwix-serve) |
| `khoj-coding` | `http://127.0.0.1:8735/` | Offline Python and block coding |
| `khoj-hub-ctl` | `http://127.0.0.1:8736/` | Hub mode switch and teacher view |
| `khoj-hub-wiki` | `http://127.0.0.1:8737/wiki/` | Wikipedia for phones in hub mode |

The one exception to loopback-only is hub mode. While it is on (started by a teacher, or set in the policy), `khoj-hub`
listens on the classroom network's own address (`10.42.0.1:80`) and serves phones a read-only set of pages through an
allowlist proxy. Phones cannot reach the policy daemon, setup, guardian or teacher screens, and nothing is forwarded to
the internet. Hub mode is off in exam mode.

**Policy enforcement.** `khoj-policyd` enforces the guardian's policy below the browser. Outside the allowed hours or
after the daily limit it shows the time-over screen and powers the computer off after 5 minutes, unless the guardian
adds time with the PIN. It writes the browser's managed policy (sites, SafeSearch, exam mode, no developer tools or
private windows), blocks Flatpak and PackageKit installs through polkit when installs are locked, blocks apps that are
not allowed, and sends DNS through a family filter with nftables rules. Exam mode turns the tutor off.

**The tutor.** `khoj-tutor` answers only from the textbook passages that the books search sends with the question, and
cites the passage it used. If the passages do not hold the answer, or an answer has no citation, it refuses in the
student's language. For maths it gives hints and steps. The model is picked by RAM (Qwen3-0.6B on 4 GB PCs, Qwen3-1.7B
from 5 GB), and is a placeholder until a fine-tuned model is ready.

**The parent dashboard.** There is no Khoj cloud. A family or school runs the self-hosted Khoj dashboard (the server in
the Khoj browser repo), and [`dashboard/`](dashboard/MERGING.md) adds Khoj OS device policies to it. During setup the
parent links the computer by scanning a QR code on a phone, or by typing a pairing code made on the dashboard. The
computer then fetches its policy every 5 minutes and keeps the last one when offline. Without a dashboard, the policy
can be set on the computer itself behind the guardian PIN.

## Privacy

- **Data stays on the device.** There is no Khoj cloud and no telemetry. Logs stay on the computer, and a guardian can
  erase them. The one exception is the family DNS filter, below.
- **The family DNS filter sends site names to Cloudflare.** With the family filter on (the default), every site name the
  computer looks up, so every site the child opens, is sent to Cloudflare for Families (1.1.1.3), which blocks adult and
  malware sites. Cloudflare sees the site names and the network's IP address, not the pages, the child's name or anything
  typed. A guardian can turn the family filter off in the policy; Khoj OS's own site blocking and SafeSearch still apply.
- **The dashboard gets daily totals only.** A linked computer fetches its policy and sends the number of minutes it was
  used each day. Nothing else is sent: no browsing history, screenshots, keystrokes, or tutor questions and answers.
- **The tutor runs locally.** Questions and answers are never logged or sent anywhere; only counts and speeds are
  logged.
- **The family or school is in charge.** Whoever runs the dashboard is the data fiduciary under India's DPDP Act, whose
  provisions for children apply from 13 May 2027.

## Content rights

- **NCERT books are not bundled.** NCERT textbooks may not be redistributed, so they are never committed to this repo,
  put in workflow artifacts or included in a release image. The CI checks refuse PDFs and book text, and the release
  build fails if book content is found in it.
- **The books come from NCERT or from you.** The image ships only a manifest: book codes, titles, file names and
  checksums. After setup, the computer downloads the chosen classes from NCERT's official website on the family's or
  school's own connection, checking each file against its pinned checksum. If the site asks for a bot check, Khoj OS
  never tries to get past it: it opens the site in the browser so the person downloads the books there. Books can also
  be imported from a USB stick, the Downloads folder or a school's copy. The search index is then built on the computer
  itself.
- **Bundled content is openly licensed only.** For example: Wikipedia ZIM files (CC BY-SA, pinned by checksum and
  limited to Hindi and English Wikipedia selections), Pyodide and Blockly for coding, the books search model and reader
  (bge-small, transformers.js, pdf.js), the Noto fonts (SIL OFL) and the tutor models (Apache 2.0). Third-party licence
  files are shipped with the content.

## Building

Nothing is built or tested on developer machines. Everything is built in GitHub Actions.

**How the image is built.** [`build.yml`](.github/workflows/build.yml) runs on pushes that change the image, and
nightly:

1. Each component's `ci-prebuild.sh` builds its Go binaries and fetches its data.
2. debos builds a Debian trixie root filesystem, and each component's `install-into-rootfs.sh` installs into it.
3. The tree is committed to OSTree and deployed into a disk image with a bootloader for UEFI and BIOS.
4. QEMU with KVM boots the image in UEFI and BIOS mode. The test checks the serial log for the kiosk session starting,
   takes screenshots and checks `ostree admin status`.

[`integration.yml`](.github/workflows/integration.yml) builds the whole OS with every component, in a release flavour
and a test flavour (with test-only hooks that the release image never has). It boots both and runs end-to-end tests.
When the release image passes, it is published as the `v0.0.1-dev` pre-release.

Heavy downloads, such as ZIM files, models and llama.cpp builds, are cached on a self-hosted runner. It only
runs jobs started by pushes to `main` or by hand, never by pull requests. See [`docs/ci-runners.md`](docs/ci-runners.md).

**Getting an image.**

- **Pre-releases:** download `khoj-os.img.zst` and `SHA256SUMS` from the
  [Releases](https://github.com/roshanasingh4/khoj-os/releases) page, once one is published. Large images are split into
  parts. Check the file with `sha256sum -c SHA256SUMS`, decompress it with `zstd -d` and write it to a USB stick or disk.
- **Workflow artifacts:** open a successful nightly or manual run of
  [Build and boot-test image](https://github.com/roshanasingh4/khoj-os/actions/workflows/build.yml) and download the
  `khoj-os-image` artifact (kept for 7 days; runs started by a push don't upload it). Every run also has
  `boot-test-uefi` and `boot-test-bios` artifacts with the boot logs and screenshots. With the GitHub CLI: `gh run download <run-id> -n khoj-os-image -R roshanasingh4/khoj-os`.

These are development builds for testing in a virtual machine or on a spare PC. Writing an image to a disk erases it.

## Contributing

- **Pushes go straight to `main`.** There are no pull requests. Rebase on `main` and push; never force-push:

  ```sh
  git fetch origin && git rebase origin/main && git push origin HEAD:main
  ```

  If a push breaks `main`, fix it in the next push. Reviews happen on the commits after they land.
- **One folder per component.** Each component owns its folder and talks to the others only through the contracts in
  [`docs/contracts.md`](docs/contracts.md). To change a contract, change that file in the same commit.
- **One workflow per component.** `policyd.yml`, `web.yml`, `ui-setup.yml`, `tutor.yml`, `apps.yml`, `hub.yml`,
  `dashboard.yml`, `guides.yml` and `design-options.yml` run on pushes that touch their folder. A component reaches the image through
  `<folder>/ci-prebuild.sh` and `<folder>/install-into-rootfs.sh`.
- **Lint and privacy guard.** [`lint.yml`](.github/workflows/lint.yml) runs on every push. It fails on local paths,
  email addresses, phone numbers, secrets, commits whose author is not a GitHub `noreply` address, large files, PDFs and
  other documents, and book text. It also runs shellcheck, yamllint, actionlint, gofmt and go vet. This repo is public:
  never commit personal names, emails, local paths, keys or unpublished project details. See
  [`ci/README.md`](ci/README.md).
- **Every screen needs English and Hindi text**, and must use the shared design system.
- **Security.** Known issues and their status are in [`docs/security-review.md`](docs/security-review.md).

## Roadmap

1. **M1, boots:** an OSTree image boots in QEMU and starts the Khoj browser in Cage.
2. **M2, offline books:** NCERT books and search are served locally as a Khoj page.
3. **M3, onboarding:** first-boot setup with language, home or school, Wi-Fi, and parent linking by QR code or pairing
   code.
4. **M4, policies:** `khoj-policyd` enforces run hours, the allowed-apps list, the install lock, and DNS and nftables
   filtering.
5. **M5, tutor:** a local llama.cpp service runs the tutor model. Exam mode turns the tutor off.
6. **M6, hub mode:** one PC serves the books and tutor to phones over its own Wi-Fi.
7. **M7, updates:** OSTree static deltas and Flatpak bundles can be applied from a USB stick or a LAN mirror.

More Indian languages are planned after v1. The full plan is in [`PLAN.md`](PLAN.md).

## Licence

BSD 3-Clause, the same as the Khoj browser. See [`LICENSE`](LICENSE).
