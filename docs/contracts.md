# Component contracts

Khoj OS is built by several pieces of work in parallel. Each piece owns one folder and talks to the others only through the
contracts below. To change a contract, edit this file in the same pull request and say so in the PR description.

## Design rules for every screen

These apply to the OS shell, every app, the setup screens and both dashboards:

- Use the frontend-design skill for every user-facing change, and follow `design/IDENTITY.md`.
- No coloured side stripes or accent borders on cards, notifications, toasts or rows. Show importance with an icon, the title weight or a neutral surface.
- Use the real Khoj logo from `branding/`. Never redraw it.
- Typography must look premium: real Noto fonts, the identity's type ramp, crisp rendering.
- Make it easy for a first-time computer user and a parent who reads little: one clear primary action, plain words, 44 px targets, helpful errors and empty states, confirmation before anything destructive.

## Checking CI without hitting GitHub's rate limit

About 50 agents share one GitHub account. Polling Actions in tight loops trips GitHub's secondary rate limit for everyone.
- Check a run at most once every 5 minutes. Don't use `gh run watch` with its default 3-second interval; if you use it, pass `--interval 300`.
- Use a single `gh run list --commit <sha>` instead of one call per workflow.
- After a 403 "rate limit exceeded", wait at least 10 minutes before trying again.
- Download artifacts once, and keep them in your scratchpad.

## How changes land

There are no pull requests. Every change is pushed straight to `main`:

```sh
git fetch origin && git rebase origin/main && git push origin HEAD:main
```

- Never force-push.
- Each component's workflow runs on pushes to `main` that touch its folder.
- If a push breaks `main`, fix it in the next push.
- Reviews happen on the commits after they land.

## Folders and owners

| Folder | What it is |
|---|---|
| `recipes/`, `scripts/`, `overlay/`, `.github/workflows/build.yml` | Image build, boot test, integration of every component |
| `policyd/` | `khoj-policyd`, the device policy daemon (Go) |
| `web/` (except `web/www/setup/`, `web/www/guardian/`, `web/www/blocked/`) | `khoj-web`, a small local web server (Go), plus the student home and books UI |
| `web/www/setup/`, `web/www/guardian/`, `web/www/blocked/` | First-boot onboarding, parent linking, guardian PIN screen, time-over screen |
| `dashboard/` | Device-policy extension and parent dashboard UI for the self-hosted Khoj dashboard (Go) |
| `apps/`, `.github/workflows/apps.yml` | Offline Wikipedia (`apps/wiki/`, kiwix-serve) and offline coding (`apps/coding/`, Python and blocks) |
| `apps/life-skills/`, `.github/workflows/life-skills.yml` | Real-life digital skills: practice missions and the My Documents folder (Go server plus static pages) |
| `apps/reading-coach/`, `.github/workflows/reading-coach.yml` | Reading coach: the child reads a story aloud, on-device speech recognition follows along, gentle feedback and fluency over time (Go server, Vosk) |
| `apps/welcome-tour/`, `.github/workflows/welcome-tour.yml` | The welcome tour: day-1 first steps, a lesson a day, tips, the Explore Khoj OS help hub, lab mode and teacher cards |
| `tutor/`, `.github/workflows/tutor.yml` | `khoj-tutor`, the local tutor service (Go), supervising llama.cpp `llama-server` |
| `apps/skills-typing/`, `.github/workflows/skills-typing.yml` | Typing tutor (English, and InScript and phonetic for Hindi, Marathi, Gujarati, Bengali, Tamil, Telugu and Kannada) and LibreOffice practice for CBSE IT (402) |
| `hub/`, `.github/workflows/hub.yml` | Classroom hub mode: hotspot, DHCP and DNS, the LAN proxy for phones, phone pages and the teacher view (Go) |
| `classroom/`, `.github/workflows/classroom.yml` | Teacher tools for school labs: the phone remote, show to class, lock screens, quick quiz, student register, weekly summary (`khoj-classroom-agent` and `khoj-classroom-teacher`, Go) |
| `lang/`, `.github/workflows/lang.yml` | Indian languages (hi en mr gu bn kn ta te): typing (Fcitx5, GoVarnam, InScript), read-aloud (`khoj-tts`, Piper, eSpeak NG), Noto Indic fonts, `*_IN` locales |
| `docs/guides/`, `help/`, `.github/workflows/guides.yml` | User guides (Markdown, English and Hindi): the dashboard's `/help` pages and the OS Help app |
| `secureboot/`, `.github/workflows/secureboot.yml` | Secure Boot: Debian's signed shim, GRUB and kernel on the ESP, and the Secure Boot boot test |
| `safety/`, `.github/workflows/safety.yml` | Child online safety: DNS blocklists, the safety screens (`/safety/*`), and the Khoj Safety browser extension |
| `compliance/`, `.github/workflows/compliance.yml` | DPDP data map, consent and erasure design, notice and agreement templates; CI scan for telemetry, third-party hosts and CSP |
| `updates/`, `.github/workflows/updates.yml` | `khoj-update`: OS updates from USB sticks, LAN mirrors and the internet; boot counting and rollback; the update-stick tool; publishing the signed channel |
| `perf/`, `.github/workflows/perf.yml` | Performance budgets for 4 GB, 2-core PCs: the QEMU benchmark, `perf/budgets.json`, `perf/baseline.json`, and tuning installed by `perf/install-into-rootfs.sh` (sysctl, unit drop-ins) |
| `profiles/`, `.github/workflows/profiles.yml` | Family profiles: one Linux user per family member, the profile picker, the Parent corner and fair turns (`khoj-profiles`, Go) |
| `desktop/`, `.github/workflows/desktop.yml` | The desktop session (Abhrak): labwc with the Khoj window theme, `khoj-shell` (taskbar, Start, quick settings, notifications, lock screen), apps as windows |
| `core-apps/`, `.github/workflows/core-apps.yml` | The everyday desktop apps: Debian's GTK 4 apps restyled for Khoj OS (Files, Calculator, Notes, Documents, Photos, Camera, Music, Videos, Screenshot), the Khoj icon theme, and Khoj Settings (`khoj-settings`, GTK 4 + libadwaita, C) |
| `a11y/`, `.github/workflows/a11y.yml` | The screen reader: Orca with eSpeak NG (English and Hindi), labwc rebuilt with `org.freedesktop.a11y.KeyboardMonitor`, the on/off keys and switch, the key list (`a11y/README.md`) |
| `osk/`, `.github/workflows/osk.yml` | The on-screen keyboard (`khoj-osk`, GTK 4 + gtk4-layer-shell): easy and InScript layouts for the eight languages, dwell and switch scanning, the `khojosk` Fcitx5 module that types its text (`osk/README.md`) |
| `lab/`, `.github/workflows/lab.yml` | School-lab resilience: lab mode, power cuts and UPS, GRUB recovery entries, mass imaging (`lab/README.md`) |
| `apps/reader-mode/`, `.github/workflows/reader-mode.yml` | The reading layer: read-aloud with word and syllable highlighting, line focus, spacing, reader view, Hindi-English word help, OS-wide high contrast and large text (JS module, eSpeak NG voice, contrast extension) |
| `apps/practice/`, `.github/workflows/practice.yml` | Maths practice: adaptive daily practice for Classes 1 to 8 (skill graph, item generators, placement, mastery and spaced review), static pages served by `khoj-web` at `/practice/` |
| `school/`, `.github/workflows/school.yml` | The school dashboard `khoj-school` (Go): staff, classes and rosters, labs and enrolment, policies, remote actions, exams and updates admin, reports |
| `i18n/`, `web/www/shared/i18n/`, `.github/workflows/i18n.yml` | Translations: the shared catalog format (`<component>/i18n/<locale>.json`, ICU MessageFormat), the JS loader, the Go package and the catalog and overflow checks (see `docs/i18n.md`). Each component still owns its own `i18n/` folder ; `i18n/install-into-rootfs.sh` installs the shell catalogs to `/usr/share/khoj-os/i18n/`, keeps folder names English (`/etc/xdg/user-dirs.conf`) and pins the browser's download folder to `~/Downloads` (`/etc/khoj/policies/managed/30-khoj-i18n.json`) |
| `hardware/`, `.github/workflows/hardware.yml`, `.github/ISSUE_TEMPLATE/hardware-report.yml` | Real school PCs: firmware, microcode, Wi-Fi, audio, VA-API and printing packages, `khoj-hwreport`, the QEMU device matrix |
| `installer/`, `.github/workflows/installer.yml` | The live USB stick and the installer that puts Khoj OS onto a PC's disk (Go) |
| `release/`, `.github/workflows/release.yml`, `release-tools.yml`, `CHANGELOG.md`, `docs/releasing.md` | Versions, the release workflow (signing, SBOM, provenance), the release guards, licence and source compliance, the About page (`/about/`) |
| `branding/`, `.github/workflows/branding.yml` | The Khoj OS logo and app icon, boot splash (Plymouth), GRUB theme, sound theme, wallpaper pack and pointer settings (`branding/README.md`) |
| `fleet/`, `.github/workflows/fleet.yml` | Lab health and use reports: the agent on each PC, the collector on the hub, the optional district or NGO server (Go) |
| `store/`, `.github/workflows/store.yml` | Khoj Apps, the curated app store: a filtered Flathub subset and Made by Khoj (Khoj's own apps) as Flatpaks, installs behind the policy and the guardian, USB and hub sideloading (`khoj-store`, Go) |
| `impact/`, `.github/workflows/impact.yml` | Learning reports without tracking children: the impact day record, the hub aggregator (k-anonymity, differential privacy, signed term reports), the read-only report page, the method (`impact/METHOD.md`) |
| `exam/`, `.github/workflows/exam.yml` | School lab exam mode: the exam server and console (teacher PC or hub), the exam agent and exam page on lab PCs (Go) |
| `beta/`, `docs/beta/`, `.github/workflows/beta.yml`, `.github/ISSUE_TEMPLATE/beta-test-report.yml` | The beta programme: Send feedback, Settings > Software updates (channel switching), opt-in health counts (`khoj-beta`, Go), the feedback receiver, the release gate, the tester docs |
| `requests/`, `.github/workflows/requests.yml` | Children's requests: more time, apps, blocked sites and extra hours, routed by device mode to a parent, teacher or school admin (`khoj-requests` on the computer, a shared Go package for `dashboard/` and `school/`) |

Each component has its own workflow, `.github/workflows/<component>.yml`, running its tests on pushes to `main`.

To get into the image, each component provides `<folder>/install-into-rootfs.sh`. The image build runs it with `ROOTDIR` set
to the image root, before the OSTree commit. The script may only copy files into `$ROOTDIR/usr/...` and enable systemd units.
It may not write to `/etc` or `/var`; use `/usr/lib/...`, tmpfiles.d and sysusers.d instead. One exception: `lang/`,
`desktop/`, `core-apps/`, `hardware/`, `store/` and `a11y/` install Debian trixie packages with apt inside `$ROOTDIR`, offline, from a local repository
their prebuilds made (see "Indian languages" and "Hardware support" below). Those packages put their own files where Debian does, as `recipes/rootfs.yaml` does; the
component's own files still go only into `/usr`. LibreOffice for `apps/skills-typing/` is in the image's package list
(`recipes/rootfs.yaml`, see "Typing and office skills" below), not installed by a hook. Before debos runs, the image
workflow runs `<folder>/ci-prebuild.sh` if it exists (from the repo root, on the Ubuntu runner, with Go installed). Use it to build
Go binaries (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`) into `<folder>/bin/`, or to fetch and prepare data. The image build then
copies the repo into the build, and the install script uses those outputs. Nothing is built or tested on developer machines:
only in GitHub Actions.

## Local services (on the device, bound to 127.0.0.1 only)

| Service | Address | Owner |
|---|---|---|
| `khoj-web` static UI and books | `http://127.0.0.1:8730/` | `web/` |
| `khoj-policyd` HTTP API (for local UI) | `http://127.0.0.1:8731/` | `policyd/` |
| `khoj-policyd` admin socket | `/run/khoj/policyd.sock` | `policyd/` |
| `khoj-tutor` HTTP API (`khoj-tutor.socket`) | `http://127.0.0.1:8733/` | `tutor/` |
| Offline Wikipedia (`khoj-wiki.socket`: `khoj-wiki-proxy.service` in front of kiwix-serve, `khoj-wiki.service`) | `http://127.0.0.1:8734/` | `apps/wiki/` |
| Offline coding (`khoj-coding.socket`, static files) | `http://127.0.0.1:8735/` | `apps/coding/` |
| Classroom hub switch and teacher view (`khoj-hub-ctl.service`) | `http://127.0.0.1:8736/` | `hub/` |
| Wikipedia for phones (`khoj-hub-wiki.service`, kiwix-serve rooted at `/wiki`) | `http://127.0.0.1:8737/wiki/` | `hub/` |
| Read-aloud (`khoj-tts.socket`, Piper voices) | `http://127.0.0.1:8738/` | `lang/` |
| Life skills and My Documents (`khoj-lifeskills.socket`) | `http://127.0.0.1:8739/` | `apps/life-skills/` |
| Typing and office skills (`khoj-skills.socket`) | `http://127.0.0.1:8741/` | `apps/skills-typing/` |
| Learning reports, read-only page and API (`khoj-impact.service`, hub or school server, once the school opts in) | `http://127.0.0.1:8752/` | `impact/` |
| Lab report agent (`khoj-fleet-agent.service`) | `http://127.0.0.1:8764/` | `fleet/` |
| Lab report collector, lab API and announcement (`khoj-fleet-collect.service`, LAN, TCP and UDP) | `:8762` | `fleet/` |
| Lab report collector, teacher's page | `http://127.0.0.1:8763/` | `fleet/` |
| Family profiles: API, profile picker, Parent corner (`khoj-profiles.service`) | `http://127.0.0.1:8740/` | `profiles/` |
| Classroom agent, the kiosk's API (`khoj-classroom-agent.socket`; khoj-web proxies `/api/classroom/`) | `http://127.0.0.1:8742/` | `classroom/` |
| Classroom agent, signed commands from the class's teacher server (LAN) | `:8743` | `classroom/` |
| Classroom teacher server, for phones and lab PCs (`khoj-classroom-teacher.service`, LAN) | `:8744` | `classroom/` |
| Classroom teacher screen (QR code for the phone, desks, live quiz) | `http://127.0.0.1:8745/` | `classroom/` |
| School dashboard (`khoj-school.service`; on a school hub, LAN, see "School dashboard") | `:8753` | `school/` |
| `khoj-profiles` admin socket (root only, no PIN) | `/run/khoj/profiles.sock` | `profiles/` |
| Installer screens and API (`khoj-installer.service`, live USB session only) | `http://127.0.0.1:8746/` | `installer/` |
| Khoj Apps, the app store: pages and API (`khoj-store.socket`, user `khoj-store`) | `http://127.0.0.1:8747/` | `store/` |
| Hub apps: the apps folder lab computers install from without internet (on a school hub, LAN only, see "Khoj Apps") | `:8765` (`/apps/`) | `hub/` |
| Children's requests: more time, apps, sites, extra hours (`khoj-requests.socket`; khoj-web proxies `/api/requests/`) | `http://127.0.0.1:8748/` | `requests/` |
| Reading coach: pages, on-device speech recognition and fluency records (`khoj-reading.socket`) | `http://127.0.0.1:8749/` | `apps/reading-coach/` |
| Screen reader switch (`khoj-a11y-ctl.socket`, a user unit, one per session) | `http://127.0.0.1:8751/` | `a11y/` |
| Exam page and agent (`khoj-exam-agent.service`, lab PCs) | `http://127.0.0.1:8760/` | `exam/` |
| Exam server and console (`khoj-exam-server.service`, off by default; LAN, see "School lab exam mode") | `:8761` | `exam/` |
| Send feedback and Software updates (`khoj-beta.socket`, app id `khoj-feedback`) | `http://127.0.0.1:8756/` | `beta/` |

The exceptions to loopback-only are hub mode's proxy (`khoj-hub.service`), which listens on the classroom network's
own address (`10.42.0.1:80`) while the hub is on (see "Classroom hub mode" below), and the classroom tools' two LAN
ports, 8743 and 8744 (see "Classroom tools" below). Both only accept what they are built for: signed commands, or
phone requests signed with a key from a one-time QR code. The lab report collector's port 8762 (see "Lab reports"
below) takes signed records only from private addresses, and refuses hub mode's phone network. The exam server's LAN port 8761 is a third exception (see
"School lab exam mode"); it answers private addresses only.
The school dashboard's port 8753 is a fourth, on a school hub only (see "School dashboard"): staff pages need a
sign-in, the device endpoints a device token or a one-time enrolment code.
The hub apps port 8765 is a fifth, on a school hub only (see "Khoj Apps"): read-only static files at `/apps/`, for
private addresses on the school network, never the phones' network.

`khoj-web` URL layout:

| Path | What it serves |
|---|---|
| `/` | The shell (one page): student home with tiles for Books, Ask, Wikipedia (later), Coding (later) and Settings |
| `/books/`, `/books/page` | Shell views: offline NCERT books, search and the book page reader |
| `/ask/`, `/wiki/`, `/coding/` | Shell views ("coming soon" for now) |
| `/books/data/*` | Book data: `index/` and `pdf/` from the device's own copy (`/var/lib/khoj-web/books`) first, then `/usr/share/khoj-os/books` (`models/`, `vendor/`, `books-manifest.json`) |
| `/shared/*` | The design system: `khoj-os.css`, `khoj-os.js`, `icons.svg` (see `web/www/shared/README.md`) |
| `/setup/` | First-boot onboarding, shown until onboarding is finished |
| `/tour/` | The welcome tour (installed by `apps/welcome-tour/`, see "Welcome tour" below) |
| `/guardian/` | Local guardian PIN screen, and link or unlink with a dashboard |
| `/blocked` | The "Computer time is over" screen |
| `/help/` | The Help app: static pages from `/usr/share/khoj-os/www/help/`, installed by `help/` (see "User guides") |
| `/safety/warn/`, `/safety/blocked/`, `/safety/check/`, `/safety/help/`, `/safety/calm/` | Safety screens, installed into the www folder by `safety/` (see "Child online safety") |
| `/reader-mode/*` | The reading layer, installed into the www folder by `apps/reader-mode/` (see "Reading layer") |
| `/practice/*` | Maths practice, installed into the www folder by `apps/practice/` (see "Maths practice") |
| `/api/policyd/*` | Proxy to `http://127.0.0.1:8731/*` |
| `/api/system/*` | System state and actions for the system bar (below) |
| `/api/books/*` | Getting NCERT books onto the device, and storing the search index built on it (below) |
| `/api/apps` | The launcher entries in `/usr/share/khoj-os/apps.d/*.json` (local URLs only); the home shows them as tiles |
| `/life-skills/*` | Proxy to `http://127.0.0.1:8739/*` (life skills and My Documents), on the shell's origin |
| `/api/a11y/*` | Proxy to `http://127.0.0.1:8751/*` (the screen reader switch) |
| `/api/classroom/*` | Proxy to `http://127.0.0.1:8742/api/classroom/*` (classroom agent; server-sent events pass through) |
| `/api/requests/*` | Proxy to `http://127.0.0.1:8748/api/requests/*` (children's requests, see "Requests") |
| `/api/tts/*` | Proxy to `http://127.0.0.1:8738/*` (khoj-tts; the language pickers ask for on-demand voices here) |
| `/api/fleet/v1/impact`, `/api/fleet/v1/impact/practice`, `/api/fleet/v1/impact/day` | Only these, to `http://127.0.0.1:8764/v1/...` (fleet agent; GET, POST, POST); any other `/api/fleet/*` is 404 |
| `/requests/*` | `/usr/share/khoj-os/requests/www/`: My requests and `rq.js`, the Ask pieces |
| `/a11y/*`, `/classroom/*` | `/usr/share/khoj-os/a11y/www/` and `/usr/share/khoj-os/classroom/www/`; without classroom, `/classroom/hook.js` is an empty module |

The kiosk opens `http://127.0.0.1:8730/`. Before onboarding is finished, `khoj-web` redirects `/` to `/setup/`. It checks with
`GET http://127.0.0.1:8731/v1/state`; if policyd can't be reached, or `/setup/index.html` isn't installed, it shows the home.
`khoj-web` also proxies `/api/policyd/*` to `http://127.0.0.1:8731/*`, so the UI stays same-origin.

Rules for every screen served by `khoj-web`:
- Load `/shared/khoj-os.css` and `/shared/khoj-os.js` and use their tokens and components, so the OS looks like one system.
- **Design tokens changed on 25 December 2026** (docs/ux-review.md; spec `design/IDENTITY.md`):
  - Targets: `--k-target` is 44 px, and the new `--k-target-s` 40 px is for chips, segmented buttons and context-menu rows.
  - Type: `--k-t-xs` 14, `-s` 15, `-m` 16 and `-body-l` 17, which is 15, 16, 17 and 18 under `:lang(hi)`, with a line
    height of 1.7.
  - No toast, menu item, card or row has a coloured side stripe. Show the kind with a tinted fill or the icon.
  - Screens that hard-code a size below these values, or draw a stripe of their own, should move to the tokens.
  - Web agent: check your screens at the new sizes.
- Responses carry `Content-Security-Policy` with `script-src 'self' 'wasm-unsafe-eval'`: **no inline scripts**, no
  remote resources. Inline styles are allowed. They also carry COOP `same-origin` and COEP `require-corp`.
- Requests must use the host `127.0.0.1` or `localhost` (others get 421). Writes (`POST`/`PUT`/`DELETE`, including to
  `/api/policyd/*`) are refused with 403 unless they come from the same origin.
- Every user-facing string has English and Hindi text. The chosen language is `localStorage['khoj.lang']` (`en`|`hi`).
- Help: the power menu has a Help item, and Alt+Shift+H on any page with `khoj-os.js` opens `/safety/help/`.
- Screen reader: on every page with `khoj-os.js` (setup included), Ctrl+Alt+N turns it on and Super+Alt+S toggles it,
  through `POST /api/a11y/v1/screen-reader`; the power menu has a Screen reader on/off item.
- Classroom: `khoj-os.js` imports `/classroom/hook.js` on every page.
- Desktop session: a page opened with `?khoj-session=desktop` (optionally `&khoj-theme=light|dark`) keeps that for the
  window (sessionStorage), draws no system bar, follows the OS theme (or `khoj-theme`) instead of the kiosk's stored one,
  and sets its window title to the app's name (`KhojOS.setTitle`): the shell views use "Khoj", "Books", "Ask a question",
  "Wikipedia", "Coding". `KhojOS.session()` returns `'desktop'` or `'kiosk'`.

### khoj-web system API (`/api/system/*`, JSON)

Backed by NetworkManager, UPower and logind over D-Bus (through `busctl`) and ALSA (`amixer`). Writes need
`Content-Type: application/json`. Errors are `{ "error": "invalid"|"not_found"|"denied"|"unavailable"|"failed" }`.

- `GET /api/system/status` returns
  `{ "network": { "state": "connected"|"limited"|"connecting"|"disconnected"|"unavailable", "kind": "wifi"|"ethernet"|"other"|null, "ssid": string|null, "strength": 0-100|null }, "battery": null | { "percent", "charging": bool, "plugged": bool, "minutes_left": int|null }, "volume": null | { "percent", "muted": bool }, "power": { "can_poweroff": bool, "can_reboot": bool } }`.
  `battery` is null on PCs without one; `volume` is null when there is no mixer.
- `GET /api/system/wifi` returns `{ "available": bool, "networks": [ { "ssid", "strength", "secure": bool, "active": bool } ] }`
  (one entry per name, connected first, then by signal). It also asks for a fresh scan.
- `POST /api/system/wifi/connect` with `{ "ssid", "password" }` (password empty for open networks) returns 202
  `{ "state": "connecting" }`; poll the status to see the result. khoj-web keeps one saved connection per network,
  `Khoj Wi-Fi: <ssid>` (made afresh on each join), gives the password to `nmcli` on stdin, never on a command line, and
  deletes the connection if the join fails.
- **Asked of `web/` (for Settings, round 4), done:** each network in `GET /api/system/wifi` also says `"saved": bool` (a
  `Khoj Wi-Fi: <ssid>` connection exists), and `POST /api/system/wifi/forget` with `{ "ssid" }` deletes that
  connection and returns 200 `{ "state": "forgotten" }` (404 when there is none; 400 for an empty or over-long name).
  Only khoj-web's own `Khoj Wi-Fi: <ssid>` connections count as saved or can be forgotten; no PIN, like joining.
  Settings shows Forget on saved networks and already calls it;
  until khoj-web answers, the toast says it could not forget the network.
- `POST /api/system/volume` with `{ "percent"?: 0-100, "muted"?: bool }` returns the new volume.
- `POST /api/system/power` with `{ "action": "poweroff"|"reboot" }` returns 202 and asks logind.
- `GET /api/system/notifications` returns `{ "notifications": [ { "id", "kind": "info"|"warn"|"error", "title": { lang:
  text }, "body": { lang: text }, "created", "timeout_ms" } ] }`, the system notices in `/run/khoj-notify/`
  (`-notify-dir`; see "Lab mode, notices and recovery"), oldest first. It works without the D-Bus backend.

The image needs `alsa-utils` (for `amixer`) and `libnss-systemd` (so polkit can name khoj-web's dynamic user).
`web/` installs a polkit rule that lets only khoj-web power off, restart and join Wi-Fi.

### NCERT books (`/api/books/*`, JSON)

NCERT books are copyrighted and may not be redistributed. **No image or release contains them or anything made from them**
(PDFs, text, index, embeddings). The image ships only `books-manifest.json`: book codes, titles, chapter file names, and
the size and sha256 of each file where pinned. The device gets the books itself, on the family's or school's connection:

- `GET /api/books/status` returns `{ "job": { "state": "idle"|"downloading"|"done"|"challenge"|"offline"|"error"|"cancelled", "classes": [int], "file", "done", "total", "failed", "bytes_done", "bytes", "error"?, "open_url"? }, "classes": [ { "cls", "books", "files", "downloaded", "indexed", "bytes", "subjects": [string] } ] }`.
- `POST /api/books/download` with `{ "classes": [6, 7], "source"?: "http(s)://hub/pdf" }` returns 202 and downloads in the
  background from `https://ncert.nic.in/textbook/pdf/<file>` (or a school hub with the same layout). Partial files resume
  after a power cut; each file is checked against its pinned sha256 (unpinned files: must be a PDF). 409 `busy` if a
  download is running.
- `state: "challenge"`: the site answered with a bot check instead of the PDF. khoj-web never tries to get past it. The UI
  then offers to open `open_url` (ncert.nic.in) in the browser so the user downloads the books there, then imports them.
- `POST /api/books/cancel` stops the download (done files are kept). `POST /api/books/remove` with `{ "classes": [...] }`
  deletes those classes' books and index.
- `POST /api/books/import?name=<file name>` with the file itself as the body and the header `X-Khoj-Import: 1` imports a
  chapter PDF (matched by sha256, else by its NCERT name, e.g. `fecu101 (1).pdf`) or an NCERT book zip (`fecu1dd.zip`), from
  a USB stick, the Downloads folder or a school copy. Returns `{ "imported": [names], "skipped": [names] }`.
- Indexing runs in the browser, in a background worker (`/books/indexer.js`, one thread, started by the shell): it takes
  `GET /api/books/pending`, reads each chapter with pdf.js, splits it into passages, embeds them with bge-small (q8) and
  sends `POST /api/books/indexed` `{ "name", "chunks": [ { "chapter_title", "page", "pdf_page", "text" } ], "emb": base64 int8[384 × chunks] }`.
  khoj-web merges the chapters into `index/class<N>.json`/`.emb` and `index/manifest.json`. A finished chapter is saved,
  so a power cut loses at most the chapter in progress.
- The setup screen can embed the same "Get books" panel: `import { mountGetBooks } from '/books/getbooks.js'` and call
  `mountGetBooks(element)`.

For this the browser policy must allow `ncert.nic.in` (download fallback), and the DNS filter must let khoj-web reach it.

## Offline apps (`apps/`)

Both apps are local services that the shell opens (in a full-screen view or an iframe). Both bind to 127.0.0.1 only,
run as hardened systemd units (`DynamicUser`, read-only system, loopback-only IP access, no capabilities) and work with
no network. They start on first use: a `.socket` unit holds the port and starts the service on the first request, and
the service exits after 10 minutes without one. kiwix-serve listens on `127.0.0.1:8774` in its own network namespace,
behind `systemd-socket-proxyd` (`khoj-wiki-proxy.service`), so only the port on 8734 reaches it.

**Offline Wikipedia, `http://127.0.0.1:8734/`** (app id `khoj-wiki`)
- kiwix-serve from the official kiwix-tools static release, pinned by version and sha256: `/usr/lib/khoj-os/wiki/kiwix-serve`.
- ZIM files in `/usr/share/khoj-os/wiki/`, listed in `/usr/share/khoj-os/wiki/zims.list`. Only listed files are served.
- `/` is the Kiwix library page, `/content/<file name without .zim>/` a book, and
  `/search?content=<book>&pattern=<words>` Kiwix full-text search. External links are blocked.
- The default image has Hindi Wikipedia mini. Larger sets (Simple English, Hindi with pictures, school subject
  selections) are chosen at build time with `KHOJ_WIKI_SETS`; see `apps/wiki/zims.tsv`.
- SafeSearch: only Wikipedia selections pinned in `apps/wiki/zims.tsv` can get into the image. The prebuild refuses any
  ZIM whose name is not a Hindi or English Wikipedia selection, or whose own metadata tags it as explicit content.

**Offline coding, `http://127.0.0.1:8735/`** (app id `khoj-coding`)
- Static files in `/usr/share/khoj-os/apps/coding/`, served by `/usr/lib/khoj-os/coding/khoj-coding` (Go). A separate
  server, not khoj-web, because Pyodide needs `application/wasm` and a CSP that allows WebAssembly. The same folder can
  be served by khoj-web later without changes, since every path in it is relative.
- `/` chooses an app, `/python.html` is the Python playground (Pyodide, in a Web Worker), `/blocks.html` is block coding
  (Blockly, making Python that runs in Pyodide). `?lang=en|hi` sets the language and `?lesson=<id>` the lesson.
- Pages may be framed only by `http://127.0.0.1:8730` (CSP `frame-ancestors`).
- Colours, fonts and sizes are CSS variables in `css/tokens.css`, to be replaced by the shared design system in
  `web/www/shared/`.

**Hooks:** `apps/ci-prebuild.sh` and `apps/install-into-rootfs.sh` run both apps' own hooks, so the image build (which
looks one folder deep) includes them. `integration.yml` runs `apps/wiki/` and `apps/coding/` prebuilds as separate jobs.
`/vendor/` files are sent `no-cache` with an ETag made from `vendor/VERSIONS`, so an OS update with new Pyodide or Blockly
files is picked up.

**If a download fails at build time,** `ci-prebuild.sh` warns and leaves that app out, and `install-into-rootfs.sh`
exits 0 without installing it, so the image still builds. `KHOJ_STRICT=1` makes these failures fatal (used by `apps.yml`).

## Welcome tour (`apps/welcome-tour/`)

First steps for children who have never used a computer, built on the onboarding research. Every screen pairs a
picture, a caption of a few words and the same words spoken (never voice alone). The Khoj needle points at the target.
Every step has Back, Skip and "Show me", and works with the keyboard alone. There are no streaks, scores,
leaderboards, forms or per-child records. All 8 languages (see "Indian languages").

- **Day 1 (about 10 minutes, at most 12):** language first (each language named in its own script, each one speaks
  itself), then seven stops on a trail. Single clicks only: no double-click, right-click or drag on day 1.
  1. Hello: move the mouse to wake the guide.
  2. Point and click: three circles.
  3. Scroll: a tall picture story with a peacock at the bottom.
  4. Type your name: in Hindi and Marathi, letters typed in English become Devanagari, with an abc/अ switch. A mic is
     shown only when speech-to-text answers. Then rub out a mistake with Backspace.
  5. Find a chapter: in the real Books app when `/api/books/status` reports downloaded books, otherwise in a practice
     copy of the home.
  6. Ask a doubt: pick a sample doubt and hear the answer with its book page.
  7. Where help lives: open Help, then point at every job tile to hear what it does.

  It ends with a "Now I can…" card. The card can be printed and has three things for the family to try. It is not a
  badge.
- **Days 2 to 9:** one lesson of about 2 minutes a day.
  - day 2: "Where would you find your chapter?", find it, practise;
  - day 3: staying safe;
  - day 4: "Where would you ask a doubt?", look up a word;
  - day 5: save a note, find it in Files ("your bag");
  - day 6: hide a window and bring it back, switch windows;
  - day 7: letters and the typing trainer;
  - day 8: make with code;
  - day 9: spot the trick (life skills).

  Skills for later, taught when needed and listed in the hub: double-click, right-click, drag, two-finger scroll,
  Shift, quick settings, time left.
- **Where:** static files in `/usr/share/khoj-os/www/tour/`, served by `khoj-web` at `http://127.0.0.1:8730/tour/`,
  so it follows the khoj-web page rules (shared design system, no inline scripts, no remote resources).
- **URL:**
  - `/tour/` opens the language screen the first time, then the trail;
  - `?lesson=<id>` opens a stop or a lesson (`hello` … `help`, `d2` … `d9`, `x.double` and the other later skills);
    `?module=` is the same, and `&step=<n>` opens it at a step (0 is the first);
  - "Skip this stop" leaves a stop or lesson without marking it done: the trail offers the next one and a note
    says it can be done later. The "Now I can…" card lists only what was done; the rest are "Try it" buttons;
  - `?view=hub|lab|map|cando`;
  - `?from=setup|tip`;
  - `?lab=1` turns on lab mode on this computer;
  - `?real=0|1` forces the practice copy or the real Books app.
- **Explore Khoj OS (`/tour/?view=hub`, the help hub; re-openable any time):** today's lesson, a "What's new" card
  (`news.json`; only here, never a pop-up), every app by its job (`/api/apps`; jobs not on the computer say so), more
  apps from Khoj Apps (`data/store.json`, written by the prebuild from `store/catalog.json`, linking to
  `http://127.0.0.1:8747/app/<id>`), every lesson, the tips seen so far, and the teacher's corner.
- **State, on this computer only (localStorage of whoever is signed in; nothing is sent anywhere):**
  - `khoj.tour`: `{ "v": 2, "done": [ids], "day1": bool, "day1At": "YYYY-MM-DD"|null, "days": n, "lastDay": "YYYY-MM-DD" }`.
    `days` counts days of use since day 1 and picks the next lesson. v1 records still read.
  - `khoj.tour.count`: `{ "<name>": integer }`. Whole-number counters only: steps started, done, skipped, "Show me",
    the time bucket (`fast` under 30 s, `mid` under 90 s, `slow`), tips shown and answered, the day-2 and day-4
    checks (`check.chapter.right|helped`), and starter jobs done. There are no names, no free text, nothing finer
    than a day and no timeline (DPDP Act s.9(3)).
  - `khoj.tour.tips`: `{ "shown": [ids], "session": n, "quietUntil": n }`.
  - `khoj.tour.news`: the ids of "What's new" items already seen.
  - `khoj.tour.mode`: `"lab"`. `khoj.tour.shared`: `"1"`.
  - The name a child types stays in `sessionStorage` (`khoj.tour.names`), so the next child on a lab computer doesn't
    see it.
- **For other components:**
  - **Tips:** `import { watch, tip, helpOpened } from '/tour/tips.js'`.
    - `watch()` covers any page. `watch({ home: true })` is for the home screen.
    - `tip('t1' … 't14', { anchor })` is for moments only the app sees (T4 minimise, T5 typing in a box, T7 a blank
      Ask, T8 search, T9 save, T10 the first answer, T11 Files, T14 what's new).
    - Each tip shows once, at most one per session, and never in the session right after the tour. A tip is a voiced
      card with "Show me" (the lesson) and "Got it".
    - **Asked of `web/` (home) and `desktop/`:** call `watch({ home: true })` on the home, and `helpOpened()` when
      Help opens.
  - **Daily card:** `mountToday(el)` and `hasNews()` from `/tour/today.js`.
    - The card shows "One new thing today" after day 1. It shows nothing on day 1, in lab mode, or once "Later" is
      pressed that day.
    - `hasNews()` puts a dot on Help.
    - **Asked of `web/`:** mount it above the home tiles, and link Help to `/tour/?view=hub`.
  - **Empty states that teach:** `emptyState('files'|'practice'|'ask'|'bookmarks', { href | onAction })` from
    `/tour/empty.js` returns an element that says why the screen is empty and gives the one next action. **Asked of
    `apps/life-skills/` (My Documents), `apps/practice/` and `web/` (Ask, Books bookmarks).**
  - **Starter jobs:** `signal('chapter.open'|'chapter.read'|'chapter.close'|'ask.answered'|'practice.done'|…)` from
    `/tour/signal.js` counts the job and, when the app runs inside the tour, moves the tour on.
- **The real Books app, docked:** "Find a chapter" opens `/` in a same-origin frame (`frame-ancestors 'self'`), and
  the tour stays beside it. Progress is read from the frame's address:
  1. `/books/`;
  2. `/books/page`;
  3. scrolling in the reader (the wheel, arrow keys, or `?p=` changing);
  4. leaving the reader.

  The needle points at `a[href="/books/"]`, `.bk-chapter` (else `.bk-spine`) and `#rd-back`. **Asked of `web/`:**
  keep those routes and selectors, or call `signal()` from books.js.
- **Lab mode (school):**
  - Voice is off by default. The teacher talks; pictures and captions stay.
  - The teacher's page (`/tour/?view=lab`) shows each stop on the teacher's own screen, then starts it on every
    computer.
  - With two children per computer, a "Swap the mouse" screen comes between stops, naming the friend on the left,
    then the right.
  - A child who finishes sees "Done! Wait for your teacher", with a challenge to try.
  - "I need help" counts a raised hand.
  - Printable A4 teacher cards (`/tour/cards.html`, two per page) give, for each stop, the goal, a 60-second demo,
    three common mistakes with what to say, and a check. Lesson plans for 35 to 40 minute periods are included.
  - **Asked of `classroom/`:**
    - add `tour: { stop, started } | null` to `GET /api/classroom/state`, set by
      `POST /api/classroom/teacher/tour { stop }`;
    - accept `POST /api/classroom/tour { stop, event: "done"|"help" }` from seats;
    - serve `GET /api/classroom/teacher/tour` → `{ seats, stops: { <id>: { done, help } } }`.

    These are counts only, with no seat or student names, and nothing is kept after the class. The tour hides counts
    from fewer than 5 computers.
- **Narration:**
  - The tour calls `POST /api/tts/v1/speak` (`khoj-web`'s read-aloud proxy), then
    `http://127.0.0.1:8738/v1/speak`, with `{ "text", "lang": "en"|"hi", "rate" }`. If neither answers, the tour is
    silent and still works.
  - A line is spoken in the child's language when khoj-tts has a voice for it. Marathi is read by the Hindi voice.
    Other languages use the next language in their fallback chain that has a voice (Gujarati: Hindi; Bengali, Tamil,
    Telugu, Kannada: English). The caption stays in the child's language.
  - **Asked of `web/`:** proxy `/api/tts/*` to `http://127.0.0.1:8738/*` and `/api/stt/*` to the speech-to-text
    service.
  - **Asked of `lang/`:** voices for mr, bn, ta, te, gu, kn, and speech-to-text (`GET /api/stt/v1/status`) for the
    name and Ask mics.
- **Translations:** `apps/welcome-tour/www/i18n/<code>.json`. en and hi are complete. mr, gu, bn, ta, te and kn
  cover day 1, the hub and the tips, and fall back for the rest. `ui.lang` is the label "Language" for the language
  button. The button shows the current language in its own script and opens the 8-language picker; it never toggles
  between two languages. The six newer languages need native review of the new keys.
- **Setup hook:** at the end of first-boot setup ("Start using the computer"), setup imports `/tour/hook.js` and goes
  where it says:

  ```js
  const { afterSetupURL } = await import('/tour/hook.js');
  location.assign(afterSetupURL({ mode }));   // mode: "home" | "school"
  ```

  - In home mode, `afterSetupURL` returns `/tour/?from=setup` until day 1 is done, then `/`.
  - In school mode, it returns `/tour/?view=lab&lab=1&from=setup`, the teacher's lab page.
  - If the tour isn't installed, the import fails and setup goes to `/`. `web/www/setup/setup.js` does this.
  - **Asked of `web/www/setup/`:** adult setup should take 3 minutes or less. Ask only what the computer can't work
    without (language, Wi-Fi if needed, home or school, a guardian PIN), and leave the rest for later. End with "Now
    give the computer to your child" in home mode, or "Tour ready for students" in school mode.
- **Launcher entry:**
  - `/usr/share/khoj-os/apps.d/khoj-welcome-tour.json` (the shell's format, see "Life skills" below; `shell_path`
    `/tour/`, `category` `help`), so the home lists it from `/api/apps`.
  - `/usr/share/applications/khoj-welcome-tour.desktop` (`Icon=khoj-welcome-tour` in hicolor,
    `X-Khoj-App-Id=khoj-welcome-tour`) for `desktop/`. Its `Exec` opens the tour in the Khoj browser as an app window.
  - It is one of Khoj's own pages (`khoj-web`), so it needs no `allowed_apps` entry.
- **Other apps' addresses** are kept in `apps/welcome-tour/www/lib/links.js`: the typing trainer (`apps/skills-typing/`,
  `http://127.0.0.1:8741/`), coding (`/coding/`), life skills (`/life-skills/`) and Khoj Apps
  (`http://127.0.0.1:8747/`).
- **Hooks:**
  - `apps/welcome-tour/ci-prebuild.sh` writes `www/data/store.json` and checks the page rules (no inline scripts,
    no remote resources, valid JSON).
  - `apps/welcome-tour/install-into-rootfs.sh` copies the files above.
  - `apps/ci-prebuild.sh` and `apps/install-into-rootfs.sh` call both.
- **Tests:** `.github/workflows/welcome-tour.yml`. Playwright does day 1 with real mouse and keyboard events in
  English and Hindi; checks the other six languages and the language picker; does the docked Books app, "Show me",
  keyboard-only use, every lesson and later skill, the hub, tips, empty states, the daily card, lab mode and the
  teacher cards; runs with and without the read-aloud service; runs axe (WCAG 2.1 A and AA) in English, Hindi and
  Tamil; and uploads screenshots (`welcome-tour-screenshots`).

## Indian languages (`lang/`)

**What gets into the image.** `lang/ci-prebuild.sh` fetches the Debian trixie packages in `lang/packages.txt` with their
whole dependency closure into a local apt repository (`lang/out/debs/`), and builds **cage `<debian version>+khoj1`**:
Debian's cage with `lang/cage/ime-relay.patch`, a text-input-v3 and input-method-v2 relay, and
`lang/cage/touchpad-tap.patch`: touchpads tap to click, tap and drag, and scroll naturally, as in the desktop session
(`hardware/`'s request; no flag or environment variable is needed in `khoj-kiosk.service`). Debian's cage 0.2.0 has
no input method support, so without the patch no input method reaches the browser. `lang/install-into-rootfs.sh`
installs these packages with apt, offline, and replaces the image's cage with the patched one. `libgovarnam1` is
also rebuilt from Debian's source as `<version>+khoj1` with `lang/govarnam/exact-pattern-first.patch` (exact pattern
matches are suggested before longer ones). The packages are Fcitx5
with GoVarnam (`fcitx5`, `fcitx5-modules`, `fcitx5-varnam`, `libgovarnam1`, `varnam-schemes-hi`,
`varnam-schemes-ta`), the read-aloud runtime (`python3`, `python3-numpy`, `python3-onnxruntime`, `speech-dispatcher`,
`alsa-utils`, `espeak-ng`), the sound server (`pipewire`, `pipewire-pulse`, `pipewire-alsa`, `wireplumber`),
`fonts-noto-core`, `fonts-noto-ui-core` and `locales`. `recipes/` may move them into
`rootfs.yaml`; the install then has nothing left to do. The GoVarnam schemes Debian does not package (`mr`, `gu`,
`bn`, `kn`, `te`) are installed from the varnamproject release packs into `/usr/share/varnam/schemes/`. The eight
Khoj locales, `en_IN`, `hi_IN`, `mr_IN`, `bn_IN`, `ta_IN`, `te_IN`, `gu_IN` and `kn_IN` (all `.UTF-8`, see
`docs/i18n.md`), are made by `scripts/configure-rootfs.sh`; `lang/` adds any of the eight that are missing.
`fonts-noto-core` must keep Noto Sans (and Serif) Devanagari, Bengali, Tamil, Telugu, Gujarati and Kannada; a trim of
the package keeps those six scripts. The i18n workflow renders every screen with these fonts. Typing and read-aloud
cover all eight languages (below); the UI language and the input method are independent. speech-dispatcher's
`speechd.conf` gets `AudioOutputMethod "alsa"` (the image has no sound server) and `DefaultModule khoj-piper`,
unless it already sets them. Licences:
`lang/LICENSES.md`, installed as `/usr/share/doc/khoj-os-lang/LICENSES.md`.

**Typing.** The input method is **Fcitx5**. Its input methods, in order: `keyboard-us` (English, the starting state);
phonetic typing with GoVarnam, named by the language code: `hi` (the default: type `namaste`, then Space, to get
नमस्ते), `mr`, `gu`, `bn`, `kn`, `ta`, `te`; and InScript: `keyboard-in` (Hindi), `keyboard-in-marathi`,
`keyboard-in-guj`, `keyboard-in-ben_inscript`, `keyboard-in-kan`, `keyboard-in-tam`, `keyboard-in-tel`.
**Ctrl+Space** switches between English and the default input method (`hi`), and **Ctrl+Shift+Space** moves to the
next input method. Hindi, Marathi and Gujarati come with **word lists** (built in CI from the Dakshina dataset,
CC BY-SA 4.0; see `lang/LICENSES.md`), so the words students mean come first (`namaste` नमस्ते, `bharat` भारत,
`pani` पानी, `kitab` किताब, `school` स्कूल; Marathi `pani` पाणी, `mulga` मुलगा; Gujarati `pani` પાણી: CI checks
each is among the first three suggestions); the number keys
pick another. `khoj-ime` copies the lists from `/usr/share/khoj-os/lang/varnam/words/` into the student's
`~/.local/share/varnam/learnings/` before Fcitx5 starts, and merges a newer image's list into an existing copy. Fcitx5 talks
to the compositor over **input-method-v2**, and the browser talks to the compositor over **text-input-v3** (on by default in
Chromium 159, no browser flags needed). This path works the same under Cage (with the patch) and labwc 0.8 (natively).
- `khoj-ime.service` (user `student`) is wanted by `khoj-kiosk.service`, and stops and restarts with it. It runs
  `/usr/lib/khoj-os/lang/khoj-ime`, which waits for the session's Wayland socket in `/run/user/<uid>/` and starts
  `fcitx5`. Nothing in `khoj-kiosk.service` or `khoj-session` needs to change, including after the move to labwc.
- Khoj's defaults are in `/usr/share/khoj-os/lang/xdg/fcitx5/`, placed in `XDG_CONFIG_DIRS` after the student's own
  `~/.config/fcitx5`. The clipboard history and the X11 frontends are off. Varnam's word learning is off, because labs
  share one account.
- The system bar (or a language setting) can show and set the input method over the session D-Bus with
  `fcitx5-remote -n` (current name) and `fcitx5-remote -s <name>` (any name above), or with Fcitx5's
  `org.fcitx.Fcitx5` interface.

**Read-aloud API, `http://127.0.0.1:8738/` (v1).** `khoj-tts`, Piper voices (and eSpeak NG for a language without
one yet) on this computer only, started by
`khoj-tts.socket` on the first request. It exits after 10 minutes without requests and unloads a voice after 5 minutes
unused. It runs as a hardened `DynamicUser` service with loopback-only IP access. Text is never logged or stored.
- `POST /v1/speak` with `{ "text": string, "lang": "hi"|"en"|"mr"|"gu"|"bn"|"kn"|"ta"|"te"|"auto", "rate"?: 0.5-2.0,
  "voice"?: string }` returns `200 audio/wav` (16-bit mono PCM, 22,050 Hz), with headers `X-Khoj-Voice` (the voice
  id, or `espeak-ng-<lang>` when eSpeak NG read it) and `X-Khoj-Audio-Seconds`. `text` is 1 to 5,000 characters after
  spaces are tidied (send a paragraph or a page at a time). `auto` goes by the script most letters are in:
  Devanagari is Hindi, Bengali `bn`, Gujarati `gu`, Kannada `kn`, Tamil `ta`, Telugu `te`, anything else English.
  **Marathi is also Devanagari, so Marathi text must be sent with `"lang": "mr"`.** Newlines and sentence ends become
  pauses.
- `GET /v1/status` returns
  `{ "version": "1", "languages": ["bn","en",...], "voices": [ { "id", "lang", "engine": "piper"|"espeak-ng",
  "default": bool, "loaded": bool } ], "max_text": 5000 }`.
  `GET /healthz` returns `ok`.
- Errors are `{ "error": code }`: `400 bad_request`, `400 empty_text`, `400 unsupported_lang`, `404 not_found`,
  `413 text_too_long`, `415 unsupported_media_type`, `429 busy` (with `Retry-After`; one sentence is spoken at a time
  and at most 4 requests wait), `503 no_voice`, `500 synthesis_failed`.
- Requests must have a loopback `Host` (others get `421 forbidden_host`). A browser `Origin`, if sent, must be
  `http://127.0.0.1:8730` or `http://localhost:8730` (others get `403 forbidden_origin`). The response then carries CORS
  headers for that origin, and `OPTIONS` preflights are answered, so the books and Ask screens can call it directly with
  `fetch()`. `khoj-web` may also proxy `/api/tts/*` to `http://127.0.0.1:8738/*`. Writes must be `Content-Type: application/json`.
- Piper voices in the image: `hi_IN-rohan-medium` (Hindi) and `en_GB-cori-medium` (English), pinned by revision and
  sha256 in `lang/voices.tsv`. The Marathi, Gujarati, Bangla, Kannada, Tamil and Telugu voices (`*-google-medium`,
  about 77 MB each) are **on demand**: only their pins are in the image (`/usr/share/khoj-os/lang/voices/catalog.json`).
  Until a language's voice is installed, khoj-tts reads it with eSpeak NG, and `/v1/speak` answers with
  `X-Khoj-Better-Voice: <voice id>` and `X-Khoj-Better-Voice-State: not_installed|queued|downloading|failed`. A screen
  that reads aloud shows a small "a better voice is downloading" note while the state is `queued` or `downloading`.
  The two other Hindi voices are non-commercial and are never in the image.
- **On-demand voices.** When a family picks a language (the profile or language setting), call
  `POST /v1/voices/install` with `{ "lang": "mr" }` (or `{ "id": "<voice id>" }`): `202 { "id", "state": "queued" }`,
  or `200` with the current state when it is already installed, queued or downloading (`hi` and `en` answer
  `installed`); an unknown voice is `404 unknown_voice`. `GET /v1/voices` lists every voice:
  `{ "voices": [ { "id", "lang", "engine": "piper", "in_image": bool, "state", "bytes"?, "total"?, "source"?,
  "error"? } ] }`, with `bytes`/`total` while downloading (for a progress bar), `source` one of `usb`, `lan`, `hub`,
  `internet`, and `error` after a failure (a new install request retries). `POST /v1/voices/remove` with
  `{ "id" }` frees the space; the language goes back to eSpeak NG. Same `Host` and `Origin` rules as `/v1/speak`.
  `khoj-tts install-voice <lang|id>` does the same from a shell.
- The download is done by `khoj-tts-fetch.service` (started by `khoj-tts-fetch.path` when a request is queued), the
  same dynamic user as khoj-tts but with network access. Sources, in order: USB sticks with a `khoj-voices/` folder
  (`/run/media/*/*/`, `/media/*/`, `/media/*/*/`, `/mnt/*/`); LAN mirrors listed in
  `/etc/khoj-os/lang/voice-mirrors` (one base URL per line); the hub at `http://<default gateway>:8750/khoj-voices/`;
  then Hugging Face at the pinned revision. A source serves `<base>/<voice id>.onnx` and `<base>/<voice id>.onnx.json`;
  both are checked against the pinned sha256 before they are installed, and a file that does not match is thrown away
  and the next source tried. **For schools without internet:** `khoj-tts export-voices <dir>` writes every voice a
  computer has into `<dir>/khoj-voices/` (with `SHA256SUMS`), the layout of a stick or a mirror. **Asked of `hub/`
  (or `updates/`, whose `khoj-update-serve` already serves port 8750):** serve a `khoj-voices/` folder at
  `http://<hub>:8750/khoj-voices/`, filled with `khoj-tts export-voices`.
- **policyd and the voice download.** The safety DNS filter never blocks `huggingface.co` or `hf.co` (and their
  subdomains). While the internet is paused (a dashboard command), the LAN stays reachable on TCP 8750 (private and
  link-local ranges, IPv4 and IPv6), and HTTPS stays open for the units in the pause table's `fetch_units` set.
  **Asked of `lang/`:** add `NFTSet=cgroup:inet:khoj_policyd_pause:fetch_units` to `khoj-tts-fetch.service`, so
  systemd puts its cgroup in that set when it starts (a download started before a pause began is cut and retried).
  Port 8738 is on the browser allowlist in exam and allowed-sites-only mode.
- **Screen reader.** speech-dispatcher has a `khoj-piper` output module, `sd_khoj-piper` in its module directory, which
  speaks through `khoj-tts say` (the default module). Orca (when the image gets it) can use it in all eight
  languages.
- **Sound.** PipeWire with WirePlumber is the sound server (`hardware/`'s request: WirePlumber applies the ALSA UCM
  profiles that Intel SOF and AMD ACP laptops need for their speakers). It runs in each user's session: the user units
  `pipewire.socket`, `pipewire-pulse.socket` and `wireplumber.service` are enabled for every user, and the kiosk and
  desktop sessions get a user manager from logind (`PAMName=login`). khoj-tts itself plays nothing: it returns WAV.
  The browser plays it through `pipewire-pulse`; `khoj-tts say --play` (speech-dispatcher, Orca) uses `aplay`, whose
  ALSA default device is PipeWire (`pipewire-alsa`). A system service that opens ALSA's default device gets nothing
  (no PipeWire outside a session); one that needs sound must play in the student's session. lang.yml's `sound` job
  records all three paths from a null sink. **Asked of `web/`:** the volume control runs `amixer -c 0` on the card;
  with PipeWire, set the volume in the student's session (`wpctl set-volume @DEFAULT_AUDIO_SINK@ 50%`, or the
  session's PulseAudio API), or a UCM laptop's PipeWire volume and the card mixer disagree.
  **Answer from `web/`:** khoj-web is a system service with a dynamic user, so it cannot reach the student's
  PipeWire. It asks policyd first and falls back to `amixer -c 0` while policyd answers 404. **Asked of `policyd/`:**
  `GET /v1/volume` returns `{ "percent": 0-100, "muted": bool }`, and `POST /v1/volume` with `{ "percent"?, "muted"? }`
  sets it and returns the new state (no PIN, loopback only, like `/v1/focus`). It runs, as the user of the active
  seat0 session (logind), with that user's `XDG_RUNTIME_DIR`: `wpctl get-volume @DEFAULT_AUDIO_SINK@`, and
  `wpctl set-volume -l 1.0 @DEFAULT_AUDIO_SINK@ <n>%` and `wpctl set-mute @DEFAULT_AUDIO_SINK@ 0|1`. It answers
  `503 no_session` with no session. The desktop's quick-settings slider (`desktop/`) runs `wpctl` in its own session, the
  same sink, so the two agree.
  **Done in `policyd/`:** as above, and `400 bad_percent` outside 0 to 100, `503 no_mixer` when wpctl fails. wpctl runs
  with the session user's ids and no other groups (set by policyd itself: no `runuser`, no PAM) and that user's
  `XDG_RUNTIME_DIR`, so the student's PipeWire never talks to a root client. Root's own session and sessions that are
  not `active` count as none. `khoj-policyd.service` keeps `/run/user` visible read-only (`/home` and `/root` stay
  hidden) and has `CAP_SETUID CAP_SETGID`. Exactly two calls need them, so they stay: this `wpctl` (khoj-web's
  `system.Session` uses `/v1/volume` for the kiosk's volume keys and slider; the desktop does not) and
  `runuser -u student -- env XDG_RUNTIME_DIR=/run/user/<uid> flatpak kill <app>` (`enforce/pause.go`), which closes a
  Flatpak app that is over its app rule (time or hours). Without them neither works: before this
  change the unit had `ProtectHome=yes` and no `CAP_SETUID`, so `flatpak kill` could never run. With `-dry-run` there is no mixer and `/v1/volume` answers `404`,
  so khoj-web keeps its fallback.

## Life skills and My Documents (`apps/life-skills/`)

**`http://127.0.0.1:8739/`** (app id `khoj-lifeskills`), served by `/usr/lib/khoj-os/life-skills/khoj-lifeskills` (Go).
Pages are in `/usr/share/khoj-os/apps/life-skills/`. It works with no network.

- `/` is one page: `#/` the missions, `#/m/<id>` a mission (`form`, `email`, `photo`, `scan`, `password`, `scams`,
  `search`), `#/docs` My Documents. `?lang=en|hi` sets the language. Badges and progress are kept in this origin's
  `localStorage` (`khoj.lifeskills.v1`); nothing typed in a mission is stored or sent.
- Every practice website is drawn inside a frame labelled "Practice — not a real website", with made-up names and
  `.example` addresses. No real portal's name, logo or branding is used.
- The design system: the server serves `/shared/*` from khoj-web's installed `/usr/share/khoj-os/www/shared/`, so the
  pages load `/shared/khoj-os.css` and `/shared/khoj-os.js` like every other screen. For the system bar it copies
  four read-only answers from khoj-web: `GET /api/policyd/v1/state`, `GET /api/system/status`,
  `GET /api/system/wifi` and `GET /api/system/notifications` (the lab notices; an empty list when khoj-web is down) (no request headers are forwarded; writes are never proxied, so the bar's power and Wi-Fi
  actions work only inside the shell). Inside an iframe the page leaves out its own system bar.
- Headers: CSP `script-src 'self'` (no inline scripts), `frame-ancestors 'self' http://127.0.0.1:8730
  http://localhost:8730`, COOP `same-origin`, COEP `require-corp`, CORP `same-site` (the shell on port 8730 is the same
  site, so it can frame the app). Requests need a loopback `Host` (others get 421).
- The service runs as `student` (the image's kiosk user), not a dynamic user, because My Documents is in the
  student's home. It sees only `/var/home/student/Documents` and, when it is there, `/var/home/student/My work`
  (`TemporaryFileSystem=/var/home:ro` plus optional `BindPaths`), and its own tmpfiles.d entry creates
  `~/Documents/My Documents` (at boot, and before every start through `khoj-lifeskills-dirs.service`, so it is back after a lab reset).
  Loopback-only IP access, no capabilities.
- **Lab mode.** At every start it reads `/var/lib/khoj-lab/lab.conf` (`-lab-conf`) as khoj-lab does. With
  `LAB_MODE=on` the home is cleared on every restart, so My Documents is kept in
  `/var/home/student/My work/My Documents` (`-my-work`; My work is lab's bind mount of `/var/lib/khoj-lab/my-work`,
  kept across restarts and copied with the rest of My work to a USB stick; **never to the school hub**: `khoj-lab
  hub-sync` leaves `My Documents` out, because it can hold scans of Aadhaar cards or caste and income certificates,
  while copying to a USB stick is the student's own act). `MY_WORK` there says where
  My work is copied (`off|usb|hub`), not a path: with `MY_WORK=off`, or when the My work folder is not there or not
  usable, documents stay in `~/Documents/My Documents` and the listing says `"temporary": true`. Without lab.conf,
  or with `LAB_MODE=off`, nothing changes.

**My Documents API (`/api/docs/v1/`, JSON errors `{ "error": code }`).** Files live in
`/var/home/student/Documents/My Documents/<folder>/` (in lab mode `/var/home/student/My work/My Documents/<folder>/`), `<folder>` one of `marksheets`, `certificates`, `photos`,
`other`. Only JPEG, PNG and PDF are kept (the first bytes are checked), at most 10 MiB each and 500 MiB in all.
- `GET /api/docs/v1/files` returns `{ "location": "Documents/My Documents"|"My work/My Documents", "temporary": bool,
  "folders": [...], "files": [ { "folder", "name", "size", "modified": RFC3339, "type" } ], "used": bytes,
  "quota": bytes }`, newest first. The page says where documents are kept from `location` and `temporary` (in lab
  mode: "It is kept when the computer restarts", or "only until it restarts").
- `GET /api/docs/v1/files/<folder>/<name>` returns the file. `PUT` the same path with the file as the body saves it
  (`201` with the entry; `409 exists` unless `?replace=1`). `DELETE` moves it to a hidden trash (`204`), so the page
  can offer "Undo" for 10 seconds.
- `POST /api/docs/v1/restore` with `{ "folder", "name" }` brings a deleted document back from the trash (`200` with
  the entry). `404 not_found` if it is not in the trash, `409 exists` if a document with that name was saved since,
  `507 quota` if it no longer fits. The trash (`.trash/` in My Documents) is never listed or served, does not count
  towards the quota (the oldest go first when a save needs the room), is emptied when the service starts, and keeps
  nothing longer than a day.
- `POST /api/docs/v1/rename` with `{ "folder", "name", "to_folder"?, "to_name" }` renames or moves it.
- Names: `^[A-Za-z0-9][A-Za-z0-9 _.()-]{0,78}\.(jpg|jpeg|png|pdf)$`. **ID numbers are never stored:** a name with
  nine or more digits in a row (spaces, dots, dashes or underscores may separate them) or the PAN layout is refused
  with `400 id_number`. The app has no field that asks for an Aadhaar or other ID number, warns the student not to
  type or keep them, and applies the same check before saving.
- Errors: `400 bad_name`, `400 id_number`, `415 bad_type`, `413 too_large`, `409 exists`, `404 not_found`,
  `507 quota`, `403 cross_origin`. Writes are allowed from the app's own origin and from `http://127.0.0.1:8730` /
  `http://localhost:8730` (so khoj-web may proxy the app); local tools without `Origin` are allowed.
- If the API cannot be reached, the page falls back to a folder the student picks (File System Access API) or, without
  that, to downloads.

**Asks of other components (not yet done):**
- `web/`: optionally proxy `/life-skills/*` to `http://127.0.0.1:8739/*` (like `/api/policyd/*`), so the app runs on
  the shell's origin with the full system bar and the shared language setting. Every path in the app is relative
  except `/shared/`, so it works under that prefix unchanged. *(Done: khoj-web proxies it, and the home lists
  `apps.d` entries, linking to `shell_path` when given.)*
- Launcher entries: each app may install `/usr/share/khoj-os/apps.d/<app id>.json`:
  `{ "id", "url", "shell_path"?, "icon", "app_icon"?, "name": { "en", "hi" }, "description": { "en", "hi" },
  "category", "offline": bool }`. `apps/life-skills/` installs `khoj-lifeskills.json`. The shell can list these as tiles.
- ~~`policyd/`: add `khoj-lifeskills` to the known apps and to the default `allowed_apps`.~~ Done: its addresses
  (`http://127.0.0.1:8739`, `http://127.0.0.1:8730/life-skills`) are blocked when the policy leaves it out.
- Image build: the hooks loops run only top-level `*/ci-prebuild.sh` and `*/install-into-rootfs.sh`; `apps/*/`
  (wiki, coding, life-skills) also need to run.

## Typing and office skills (`apps/skills-typing/`)

**`http://127.0.0.1:8741/`** (app id `khoj-skills`), served by `/usr/lib/khoj-os/skills/khoj-skills` (Go) from
`/usr/share/khoj-os/apps/skills/`, as a hardened unit (`DynamicUser`, loopback-only IP access, no capabilities). It
follows the khoj-web screen rules (shared design system, CSP `script-src 'self'`, framed only by
`http://127.0.0.1:8730`). The bar's Home button goes to `http://127.0.0.1:8730/`. The UI is in the OS language, from
`www/i18n/<code>.json` through the shared runtime (`addCatalog`, docs/i18n.md); `?lang=<code>` sets it (any of the eight).
Office task texts are catalog keys too (`task.<id>.title`, `.intro`, `.step.<n>[.hint]`, `.check.<id>[.hint]`).

| Path | What it serves |
|---|---|
| `/` | Typing home: keyboard choice (`?layout=<layout>`), lesson path, weak keys, certificate status |
| `/practice.html?lesson=<id>`, `/practice.html?weak=<layout>` | A lesson or timed test, or a drill of the learner's weak keys |
| `/office.html`, `/task.html?id=<task>` | LibreOffice practice tasks: steps, starter file, checklist |
| `/certificate.html?layout=<layout>` | Printable certificate of typing speed (A4 landscape) |
| `/shared/*` | The OS design system, read from khoj-web's `/usr/share/khoj-os/www/shared/` (same files, same origin) |
| `/classroom/hook.js` | An empty module: the shared runtime imports khoj-web's classroom hook on every page, and classroom is not on this origin |
| `/reader-mode/*` | The reading layer from `/usr/share/khoj-os/www/reader-mode/` (beside `-shared`), as khoj-web serves it; without it, `theme.js` is an empty module (the shared runtime imports it on every page) |
| `GET /api/whoami` | `{ "user": string, "uid": int, "libreoffice": bool }`: the OS account that owns the browser's end of the connection (from the kernel's socket table, so the unit has no `PrivateUsers`), and whether LibreOffice is installed |
| `GET /api/policyd/v1/state`, `GET /api/system/status` | Read-only copies of khoj-web's answers, for the lock screen and the system bar. Nothing else is proxied; writes get 405 |

- **Progress** stays in the browser: `localStorage['khoj.skills.v1:<OS user>']` holds one or more learners (school labs
  share accounts), each with lesson results, per-key statistics, timed tests and task results. Office files are read
  and checked in the page, never uploaded. File handles of saved task files are kept in IndexedDB (`khoj-skills`).
- **Layouts:** `en`; `inscript` and `phonetic` (Hindi); `inscript-<code>` and `phonetic-<code>` for `mr gu bn ta te kn`.
  Lesson ids: `en-NN`, `is-NN`, `ph-NN` (Hindi, unchanged), `<code>-is-NN`, `<code>-ph-NN`, timed tests `…-tN`.
- **Typing** works with the app's own key maps (US keys to InScript or to the phonetic scheme), and also accepts
  the script's letters sent by Fcitx5 (`lang/`), so either way of typing counts. The InScript maps of all seven
  languages are generated in CI from Debian trixie's `xkb-data`, the variants Fcitx5 uses (`lang/`): Hindi is
  `keyboard-in`, layout `in` with no variant, i.e. `in(deva)` (CI checks it is the default section), then `in(marathi)`,
  `in(guj)`, `in(ben_inscript)`, `in(tam)`, `in(tel)`, `in(kan)`. Joined letters are taught with the virama key, as the
  OS types them (Shift+3 to Shift+8 give signs in `in(deva)`, not conjuncts) into `www/js/inscript-xkb.js`, and CI fails if the
  committed copy differs. Lesson text is matched in NFD, so a key that types a precomposed vowel sign (Kannada ೀ) counts.
  Phonetic: Khoj's own simple scheme per script (a chart on the practice screen); south Indian scripts write short
  `e`/`o` and long `E`/`O`, and a final consonant takes a virama.
- **Office tasks** give a starter `.odt`, `.ods` or `.odp` file (written by the app), saved where the student chooses
  (File System Access API) or downloaded. The page reads the saved file's ODF XML again each time LibreOffice saves it.
- **Starter files and LibreOffice:** the server has no access to the student's session and never starts programs.
  After a download the task page says "Saved in Downloads as {name}" and asks the student to double-click it. In the
  desktop session it also shows **Open Downloads**, a link to `khoj://app/files?path=Downloads`; in kiosk mode only the
  message.
- **Launcher:** `/usr/share/khoj-os/apps.d/khoj-skills.json` (the shell's format, see life skills above) and
  `/usr/share/applications/khoj-skills.desktop` (`Icon=khoj-skills` in hicolor, `X-Khoj-App-Id=khoj-skills`), whose
  `Exec` opens the URL in the Khoj browser as an app window, for `desktop/`.
- **LibreOffice:** `libreoffice-writer`, `libreoffice-calc`, `libreoffice-impress`, `libreoffice-l10n-hi`,
  `libreoffice-gtk3` and the Carlito and Caladea fonts are an apt action of `recipes/rootfs.yaml` (the cached rootfs stage),
  about 400 MB. It is optional: `scripts/debos.sh recipes/rootfs.yaml -t office:no` leaves it out. The install hook only checks
  for `/usr/lib/libreoffice/program/soffice`: if it is missing the image still builds and the office screens say LibreOffice
  is missing; `KHOJ_STRICT=1` makes that fatal, `KHOJ_SKIP_LIBREOFFICE=1` skips the check.

**Asks of other components:**
- `desktop/`: open the Files app at a folder for `khoj://app/files?path=<folder under ~>` clicked in an app window.
  *(Done: see "`khoj://` links" under "Desktop session"; the link is the one this section uses.)*

(`apps/` runs every app's hook, `policyd/` knows `khoj-skills` on 8741 and `desktop/session/apps.json` lists it.) With `?khoj-session=desktop` (remembered for the tab) or inside a frame, the
pages leave out their own system bar.

## Maths practice (`apps/practice/`)

**`http://127.0.0.1:8730/practice/`** (app id `khoj-practice`): static pages in `/usr/share/khoj-os/www/practice/`,
served by `khoj-web` on the shell's origin, so the system bar, the language setting and `/api/policyd/*` work unchanged.
It needs no service of its own and works with no network. Launcher entries: `/usr/share/khoj-os/apps.d/khoj-practice.json`
(the format under "Life skills"), `/usr/share/applications/khoj-practice.desktop` with icon `khoj-practice` in hicolor,
and `/usr/lib/khoj-os/practice/khoj-practice-open`, which opens the page as an app window in the Khoj browser.

- **Content.** `apps/practice/skills/*.json`: the skill graph for Classes 1 to 8 (CC BY-SA 4.0), one file per strand.
  Each skill: `{ "id": "F5.EQUIV", "grade", "title": { "en", "hi" }, "gen", "p"?, "prereqs": [ids], "ncert": [ { "book",
  "class", "chapter", "title" } ] }`. `ncert` holds textbook chapter names only, never textbook text. Items are made on
  the device by the generators in `www/js/engine/` (original, parametrised); `ci-prebuild.sh` checks the graph and writes
  `www/data/skills.json`.
- **Storage.** IndexedDB `khoj-practice` in the browser profile of whoever is signed in. Every answer is one transaction
  with strict durability, so a power cut loses at most the answer being typed. Item-level attempts are kept on the
  computer for 12 months and never leave it.
- **Guardian view.** Behind the guardian PIN, checked with `POST /api/policyd/v1/pin/check` (no PIN is stored by the
  app). It shows progress, settings (15 or 20 minutes a day, class, digits) and a printable report.
- **Daily totals for the parent dashboard (new).** After each session and when it opens, the app sends
  `POST /api/policyd/v1/practice/daily` (no PIN; same-origin only, through `khoj-web`'s proxy) with
  `{ "days": [ { "date": "YYYY-MM-DD", "minutes": 0..1440, "skills_mastered": 0..500 } ] }`: the last 7 days that had
  practice, summed over every student on the computer. Each day replaces what policyd holds for that date. Reply `204`;
  `400` for unknown fields. The app ignores errors and `404` (policyd before this endpoint). Nothing else is sent: no
  skill names, answers, scores or student names.

- **School impact reports (see "Impact reports").** Only when the school opted in, which the app learns from the fleet
  agent: `GET /api/fleet/v1/impact` returns `{ "opt_in": bool, ... }`. Any error, a 404 or `opt_in` not `true` means
  "not opted in": the app sends nothing and offers no term check.
  - **Hand-off.** After each session, after a level test or term check, when it opens, and when a guardian changes
    "not counted" or deletes a profile, the app sends `POST /api/fleet/v1/impact/practice` with
    `{ "days": [ { "date": "YYYY-MM-DD", "practice": [...], "checkpoints": [...] } ] }`: the last 7 local dates, oldest
    first, with `practice` and `checkpoints` exactly as in the impact day record (same fields, same order, sorted by
    `grade`, then area in the order `overall, number, fractions, measure, algebra`, then `baseline` with `null` first,
    then `level`). A class appears in `practice` when it has a counted profile, with zeros on a day nobody practised.
    The agent keeps, for each date it has not signed yet, the last lists it got, and adds them to that date's record
    when it signs it (after the date has ended); a date it got nothing for gets empty lists. Reply 204; 400 for unknown
    fields or values outside the record's ranges. The app ignores errors and sends the same days again next time.
  - **Totals.** Per class (`grade` is the profile's class), summed over this browser profile's counted practice
    profiles. `minutes` are whole minutes of active practice time, with each profile capped at 120 per ISO week
    (Monday first; earlier days of the week use the cap first). `items` are questions answered and `mastered` skills
    newly learnt by practice (not placed by a test). `active` profiles practised for a minute or answered a question that day.
  - **Checkpoints.** The profile's first level test while the school is opted in is its baseline. After that the home
    screen offers a "Term check" once per term (T1 to T3 as above): a fresh level test whose answers alone give the
    levels. It does not change the student's practice. Per area, the level is the highest class `c` (up to 8) such
    that every skill of the area's strands with class at most `c` is placed as mastered from the test; a class with
    no skills in the area does not stop the count. The app keeps each profile's checkpoints (term, date, class,
    levels, baseline levels) on the computer only, in its `meta` store; deleting the profile deletes them.
  - **"Not counted".** The guardian view (behind the guardian PIN) has a per-profile switch "School learning report:
    Counted / Not counted", on by default. A profile marked not counted, or deleted, is left out of every total and
    checkpoint the app sends from then on, for all 7 days resent. Dates the agent has already signed are not changed.

**Asks of other components (not yet done):**
- `fleet/`: done. The agent's local API has `GET /v1/impact` and `POST /v1/impact/practice` as above (see "Lab
  reports", "Agent local API"), and the lists go into the impact day records it signs.
- `web/`: done (only these paths, plus `POST /api/fleet/v1/impact/day`, pass). Proxy `GET /api/fleet/v1/impact` and `POST /api/fleet/v1/impact/practice` to `http://127.0.0.1:8764/v1/...`
  (same origin; the page's CSP allows no other), passing `Host: 127.0.0.1` and `Origin: http://127.0.0.1:8730`.
- ~~`policyd/`: add `POST /v1/practice/daily` as above, keep the days (31 at most) in its state, and add them to the next
  usage report as each day's `practice` field (see "Dashboard device-policy endpoints").~~ Done, with the known app and
  default `allowed_apps`. Every day must have exactly `date`, `minutes` and `skills_mastered` (`400 bad_request`
  otherwise, also for a date more than a day ahead); at most 31 days a request. The guardian's erase clears them.
- `dashboard/`: accept and show `practice` in usage reports, as above.
- `web/`: a home tile for `/practice/` (or list `apps.d` entries as tiles). `khoj-web` already serves it.

## Reading coach (`apps/reading-coach/`)

**`http://127.0.0.1:8749/`** (app id `khoj-reading`, `khoj-reading.service`, DynamicUser, state in
`/var/lib/khoj-reading/`): a child reads aloud and on-device speech recognition (Vosk, a grammar of the page's words)
follows word by word. Launcher entries: `/usr/share/khoj-os/apps.d/khoj-reading.json` (format under "Life skills"),
`/usr/share/applications/khoj-reading.desktop` with icon `khoj-reading`, and `/usr/lib/khoj-os/reading/khoj-reading-open`.
The full API is in `apps/reading-coach/README.md`; the parts other components use:

- **Audio.** The page posts 16-bit mono 16 kHz PCM over loopback in pieces of at most 2 s
  (`POST /api/v1/sessions/{id}/audio`); the server recognises and drops it. No component may store, log or forward it.
  "Hear myself" keeps a copy in the page's memory only, until the page changes.
- **Records.** Per family profile (the owner of the browser's loopback socket, as in `apps/skills-typing/`):
  `{date, lang, level, words, read, correct, seconds, wcpm, accuracy}` per reading, a year at most. No page text, no
  per-word results, no audio.
- **`GET /v1/usage?since=YYYY-MM-DD`** (loopback, refused with `403` when the request has an `Origin`, so pages
  cannot read it): `{ "schema": 1, "app": "khoj-reading", "profiles": [ { "id", "days": [ { "date", "sessions",
  "minutes", "words", "wcpm", "accuracy" } ] } ] }`. `wcpm` and `accuracy` are the day's medians over sentences,
  paragraphs and stories (0 when there were none).
- **Books.** The coach reads `GET http://127.0.0.1:8730/books/data/index/manifest.json` and `class<N>.json` (khoj-web)
  to offer English and Hindi chapters of the books on the computer, through its own GET-only proxy at the same paths.
  It keeps no copy.
- **Microphone.** policyd lists the coach in `MicrophoneApps`: `AudioCaptureAllowedUrls` holds `http://127.0.0.1:8749`
  (and its other loopback names) while the policy allows `khoj-reading`, and never when the computer's time is over.

**Asks of other components (not yet done):**
- ~~`policyd/`: read `GET http://127.0.0.1:8749/v1/usage?since=` with the usage report and add, per profile and day,
  `"reading": { "sessions", "minutes", "words" }` (proposal: leave `wcpm` and `accuracy` on the computer unless the
  notice names them; see compliance/DATA-MAP.md C15). Count the coach's minutes in `apps` as `khoj-reading`.
  (`khoj-reading` is already a known app, allowed by default, with the microphone grant above.)~~ Done in `policyd/`:
  with each usage report it reads the coach's `/v1/usage` (since the report's first date) and sends only `sessions`,
  `minutes` and `words`, never `wcpm` or `accuracy`: `days[].reading` is the day's sum over everyone on the computer
  (so a computer without family profiles still reports it), and `profiles[].days[].reading` is each family profile's
  own (matched by the profile id; a day the profile read on is added if khoj-profiles had none). Days with no session
  are left out; a day over 500 sessions, 1440 minutes or 200000 words is not taken. A dashboard that answers `400` to
  either gets the report without it (the rest, `profiles` and `apps` included, still goes). The coach's minutes are in
  `apps` as `khoj-reading` from the focus reports, like every app.
- `dashboard/`: add `khoj-reading` to `KnownApps` (with its `appSince` version, so older policies allow it). ~~Show
  `reading` if policyd sends it.~~ Done: the dashboard takes `reading` in `days[]` and `profiles[].days[]` (all three
  numbers required, sessions 1 to 500, minutes 0 to 1440, words 0 to 200000; `wcpm`, `accuracy` or any other field is
  refused), stores them (`os_usage`, `os_profile_usage`; a day sent again without `reading` keeps it), and Report says
  "Reading practice: 3 days this week" / "पढ़ने का अभ्यास: इस हफ़्ते 3 दिन" with the minutes and words, and each
  child's own days when more than one child uses the computer.
- `desktop/`: a pinned app in `desktop/session/apps.json` (`policy_id` `khoj-reading`, `--app=http://127.0.0.1:8749/`,
  icon from `/usr/share/icons/hicolor/scalable/apps/khoj-reading.svg`).
- `store/`: a `khoj-reading` entry in `catalog.json` (preinstalled).
- `web/`: optional: proxy `/reading/` to 8749 like `/life-skills/`, so the coach can run on the shell's origin.
- `compliance/`: name the reading records in the notice ("how many words your child read, and how fast, kept on this
  computer").

## khoj-policyd HTTP API (v1, JSON)

- `GET /v1/state` returns
  `{ "onboarded": bool, "mode": "home"|"school", "language": "en"|"hi"|"mr"|"bn"|"ta"|"te"|"gu"|"kn", "linked": bool, "dashboard_url": string|null, "device_id"?: string, "device_name": string, "policy": Policy, "now_allowed": bool, "next_change": RFC3339|null, "time_left_minutes"?: int|null }`
  (`device_id` only on the admin socket: no page needs it, and keeping it from the kiosk makes re-linking in someone
  else's name harder, security review D1.)
  (`time_left_minutes`, optional: minutes left today under `daily_limit_minutes`; null or absent when there is no limit.
  The UI shows time left and the 10, 5 and 1 minute warnings from it and from `next_change`.)
  khoj-policyd also returns `"server_name": string|null` (the linked dashboard's name),
  `"blocked_reason": "run_hours"|"daily_limit"|"locked"|"state_error"|null` and `"used_minutes_today": int`. `locked`: a
  guardian locked the computer from the dashboard (see "Instant commands" below); it stays locked, without the shutdown
  countdown, until it is unlocked from the dashboard or with the PIN on `/blocked`. `state_error`: the
  state file could not be read; the computer stays blocked (no shutdown, no onboarding, PIN writes answer
  `503 state_error`) until root repairs or removes `/var/lib/khoj-policyd/state.json`. Before onboarding `now_allowed` is
  always true. `next_change` is the next moment `now_allowed` may change.
- `POST /v1/onboarding` with `{ "mode", "language", "device_name", "guardian_pin" }` marks the device onboarded. The PIN is
  stored only as a salted PBKDF2-SHA256 hash. School computers are set up by enrolment instead (see "Device ownership
  modes"). It also takes the guardian's consent (see "Guardian consent and erasure").
- `POST /v1/link/start` with `{ "dashboard_url" }` returns `{ "qr_payload": string, "pairing_hint": string, "expires_at" }`.
  This is the QR flow: the parent scans the QR code on a phone, signs in to their dashboard and approves the device.
  `GET /v1/link/status` returns `{ "state": "idle"|"waiting"|"linked"|"expired"|"error" }` (`idle`: no link and no QR flow
  running). `pairing_hint` is the dashboard's host name, so the parent can check that the phone opened the right dashboard.
  The device asks the dashboard every 3 seconds, for at most 30 minutes.
- `POST /v1/link/code` with `{ "dashboard_url", "pairing_code" }` is the code flow. The code is made on the dashboard and typed
  on the device. It uses the browser's existing pairing protocol (`docs/dashboard-protocol.md` in khoj-browser).
- `POST /v1/unlink` with `{ "guardian_pin" }` unlinks the device. It works offline; the device also asks the dashboard to
  delete its copy of this computer's data (`POST /api/devices/erase`, falling back to `POST /api/v1/unenroll` on a `404`)
  without waiting for it, and keeps asking on later polls until the dashboard answers. The last policy stays. A `401`
  from the dashboard unlinks the device the same way.
- `PUT /v1/policy` with `{ "guardian_pin", "policy" }` sets the policy locally. This is only allowed when the device is not linked.
- `POST /v1/pin/check` with `{ "guardian_pin" }` returns `204` if the PIN is right. The guardian screen uses it to unlock, and
  it counts towards the same wrong-PIN limit as every other write.
- `POST /v1/extend` with `{ "guardian_pin", "minutes" }` (1 to 240; the time-over screen sends 30) allows the computer for that
  many more minutes today, cancels a pending shutdown and returns the new `/v1/state` body. Extra time adds up to at most
  240 minutes a day (`409 extend_limit`).
- `POST /v1/pin` with `{ "guardian_pin", "new_pin" }` changes the PIN. On the admin socket `guardian_pin` is not needed, so
  root can reset a forgotten PIN (`khoj-policyd ctl POST /v1/pin '{"new_pin":"..."}'`). PINs are 4 to 64 characters.
- `GET /v1/apps/allowed?app=<id>` (no PIN, for the session launcher) returns
  `{ "app": string, "allowed": bool, "reason": "not_listed"|"exam_mode"|"time_over"|"app_limit"|"app_hours"|null }`
  (`app_limit`, `app_hours`: the app's own rule in `app_rules`, below). Exam mode turns `khoj-tutor`
  off; outside the allowed time nothing may start. Apps that are not allowed are also blocked in the browser policy
  (their local addresses), so a link cannot open them.
- `GET /v1/state` also returns `"shutdown_at": RFC3339|null`: when the computer will power off during the 5-minute grace
  period, otherwise `null` (always `null` while `locked`). The time-over screen counts down to it.
- `GET /v1/state` also returns `"locked": bool`, `"internet_paused": bool`, `"focus": null | { "app": string|null,
  "minutes_left": int|null, "warning": bool }` (the foreground app, below) and `"apps": { "<app id>": { "used_minutes_today":
  int, "allowed": bool, "reason": null|"app_limit"|"app_hours", "minutes_left": int|null } }`, one entry for each app with
  an `app_rules` entry. `minutes_left` is the time until the app's limit or the end of its hours, whichever is first
  (`null` when neither applies).
- `GET /v1/state` also returns `"lock_at": RFC3339|null` and `"lock_in_seconds": int|null`: a lock sent with a warning
  that has not taken effect yet (see "Instant commands" below), else `null`. While they are set the computer is still in
  use; the shell and the session show the "save your work" warning and count down `lock_in_seconds` (from khoj-policyd, so
  the computer's own clock does not matter). Both become `null` and `locked` becomes `true` when the time comes.
- `POST /v1/unlock` with `{ "guardian_pin" }` ends a dashboard lock on the computer itself, or cancels one that is
  waiting, and returns the new `/v1/state` body (also when it was not locked). The dashboard learns it from the next command poll.
- `POST /v1/focus` (no PIN) with `{ "source": "shell"|"session", "app": string|null }` reports the app in front. See
  "Foreground app reports" below. Returns `{ "app": string|null, "allowed": bool, "reason": null|"not_listed"|"exam_mode"|
  "time_over"|"app_limit"|"app_hours", "minutes_left": int|null, "warning": bool }` for that app. `400 bad_app` for an
  id that is not an app id, `400 bad_source`.
- `GET /v1/state` also returns `"clock": { "now": RFC3339, "trusted": bool, "source": "ntp"|"guardian"|"dashboard"|"hub"|"rtc"|"floor" }`
  and `"events": [ { "kind": "clock_changed", "at": RFC3339 } ]` (oldest first, at most 20). `clock.now` is khoj-policyd's
  own time, which run hours, the daily limit's date, extra time and the PIN lockout all use (see "Time" below);
  `trusted` is true once NTP, the guardian, the dashboard or the hub has confirmed it this boot. Events are generic:
  the guardian screen shows `clock_changed` as "The computer's clock was changed" (हिंदी: "कंप्यूटर की घड़ी बदली गई"),
  with its time and nothing else, and a way to dismiss them. `link_lost`: the dashboard revoked this computer's link
  (`401`), so it unlinked itself; shown as "This computer was unlinked by its dashboard. Link it again if you did not
  do this." (हिंदी: "डैशबोर्ड ने इस कंप्यूटर का लिंक हटा दिया। अगर यह आपने नहीं किया, तो इसे फिर से लिंक करें।"). It is never
  sent to a dashboard.
- `POST /v1/events/clear` with `{ "guardian_pin" }` forgets the events and returns the new `/v1/state` body.
- `POST /v1/clock` with `{ "guardian_pin", "time"?: RFC3339, "timezone"?: string }` (at least one) sets the clock or the time
  zone through timedated. Only the guardian can: polkit denies `org.freedesktop.timedate1.*` (set-time, set-timezone,
  set-ntp, set-local-rtc) and `org.freedesktop.timesync1.*` to every user, and khoj-policyd asks as root. A time set this
  way is trusted (`source: "guardian"`) and is not reported as a change. Returns the new `/v1/state` body. Errors:
  `400 bad_time` (not RFC3339, or outside 2024 to 2100), `400 bad_timezone` (not an IANA zone name), `409 clock_synced`
  (NTP keeps the clock right; the time zone may still be set), `503 clock_unavailable`.
- Every write except onboarding needs `{ "guardian_pin" }`, or must come from the admin socket. That includes
  `/v1/link/start` and `/v1/link/code`.
- Errors are `{ "error": "<code>" }` with a matching HTTP status. The UI relies on these codes:
  - `403 pin_wrong`, optionally with `"attempts_left": int`;
  - `429 rate_limited` with `"retry_after": seconds` (and a `Retry-After` header) after too many wrong PINs;
  - `404 code_invalid` for an unknown, used or expired pairing code;
  - `502 dashboard_unreachable` when the dashboard cannot be reached;
  - `409 already_onboarded`, `409 linked` (for `PUT /v1/policy` on a linked device), `409 not_linked`, `400 bad_request`.
  - also `401 pin_required`, `409 not_onboarded`, `400 bad_policy`, `400 bad_dashboard_url`, `400 bad_pairing_code`,
    `400 bad_minutes`, `400 bad_pin`, `400 weak_pin` (one digit repeated, a run like `1234` or `9876`, or a year
    `19xx`/`20xx`), `502 dashboard_unsupported` (the dashboard has no such endpoint), `503 state_error`, and the
    `/v1/clock` errors above.
- Requests must have a loopback `Host`; a browser `Origin`, if sent, must be `http://127.0.0.1:8730` (or `localhost`), and
  writes must be `Content-Type: application/json` (`403 forbidden_host`, `403 forbidden_origin`, `415`).

### Policy (device policy, set on the dashboard or locally behind the PIN)

```json
{
  "version": 1,
  "install_allowed": false,
  "run_hours": [ { "days": ["mon","tue","wed","thu","fri"], "start": "06:00", "end": "21:00" } ],
  "daily_limit_minutes": null,
  "allowed_apps": ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"],
  "blocked_sites": [], "allowed_sites_only": false,
  "safe_search": true,
  "exam_mode": false
}
```

Optional fields, with their defaults when missing:
- `"allowed_sites": []`: the only sites that open when `allowed_sites_only` is true (Khoj's own pages always open).
  `ncert.nic.in` and `www.ncert.nic.in` (the NCERT books download and its manual fallback) also stay open in normal and
  allowed-sites-only mode, even when `blocked_sites` lists them; exam mode and the time-over lock still block them.
- `"exam_sites": []`: the sites that open in exam mode. Exam mode also keeps Khoj's own pages (home, books) open, turns the
  tutor off and turns off downloads. Developer tools, private and guest windows are off in every mode.
- `"family_filter": true`: the family DNS filter (Cloudflare for Families, as the browser's ADR 0005).
- `"hub": "teacher"`: classroom hub mode. `"off"`: the hub never runs on this computer. `"teacher"`: a teacher may start
  and stop it with the guardian PIN (teacher view). `"on"`: it runs whenever the computer is on (the teacher can't stop
  it). Exam mode keeps it off in every case. khoj-policyd keeps this field and returns it in `/v1/state`'s `policy`
  (as set; exam mode does not rewrite it), and stops `khoj-hub.service` while the hub must be off. While the hub in force
  is `"on"` (not in exam mode) and `khoj-hub-ctl.service` is not running, khoj-policyd starts it
  (`systemctl start --no-block`, again at most once a minute while it stays down), so hub-ctl may start on demand and
  exit when idle, as long as it holds its idle exit while the hub runs or the teacher's switch is on;
  the dashboard accepts it and offers it for school devices. Other values count as `"teacher"`.
- `"allowed_apps_version": 1`: the version of Khoj's known-apps list the `allowed_apps` were chosen from. Version 1 is
  `khoj-browser`, `khoj-books`, `khoj-tutor`, `khoj-coding`, `khoj-wiki`; version 2 adds `khoj-lifeskills`, `khoj-skills`,
  `khoj-practice` and `khoj-welcome-tour`; version 3 adds `khoj-reading`. A Khoj app that came after this version is **allowed** even though
  `allowed_apps` leaves it out, unless `blocked_apps` names it, so a policy saved before an app shipped does not start
  blocking it. Apps that the image installs (`apps.d`) but the list does not have yet count as newer than any version.
  Flatpaks and anything else not in the list follow `allowed_apps` only. 0 to 1000; missing means 1.
- `"blocked_apps": []`: apps the guardian turned off on purpose, including apps newer than `allowed_apps_version`. They
  are refused whatever `allowed_apps` says. Valid app ids, at most 100, never `khoj-browser`.
  **Dashboard:** when it offers the version-2 apps as checkboxes, send `"allowed_apps_version": 2` with the policy (or
  name each unticked new app in `blocked_apps`). Policies saved before that keep working, with the new apps allowed.
  Done, and for version 3 (`khoj-reading`, the reading coach): the dashboard offers it on Rules and saves
  `"allowed_apps_version": 3`; a policy saved at 2 shows it as on and allows it unless `blocked_apps` names it.

- `"app_rules": {}`: per-app limits and hours, keyed by app id (`khoj-*` names or Flatpak ids such as
  `org.gnome.Calculator`). For example
  `{ "khoj-wiki": { "daily_limit_minutes": 30, "run_hours": [ { "days": ["sat","sun"], "start": "10:00", "end": "12:00" } ] } }`.
  Each rule has two optional fields: `daily_limit_minutes` (1 to 1440 or `null`, minutes of that app in front per local
  day) and `run_hours` (the same form and rules as the top-level `run_hours`; missing or empty means any time the
  computer itself is allowed). A rule only narrows: an app must still be in `allowed_apps`, and nothing runs outside the
  computer's own hours. `khoj-browser` cannot have a rule (it is the session itself). At most 100 rules. The dashboard
  leaves the field out when it is empty, so existing policies keep their JSON and ETag.
- `"lab_mode": false`: lab mode ("deep freeze", `lab/`): on every start the student home is replaced by a clean copy
  and local changes to `/etc` are undone. Meant for school mode; it applies from the next start.
- `"lab_my_work": "usb"`: in lab mode, the `~/My work` folder that survives restarts, and where it is copied:
  `"off"` (no such folder), `"usb"` (to USB sticks that have a `Khoj My work` folder) or `"hub"` (to the hub).

**Shared validation cases** (`docs/policy-cases/`, security review D3): `valid/*.json` are policies the dashboard may
save and the device must take; `invalid/*.json` are policies the device refuses, which the dashboard must refuse too.
policyd's tests run `policy.Parse` on every case; the dashboard's tests should run `Validate` on the same files. Add a
case to both folders' tests whenever a rule changes.

Rules: site patterns are `example.com` (that host only) or `*.example.com` (the host and its subdomains), lower-case ASCII
(punycode). `run_hours` times are wall-clock times in the device's zone (Asia/Kolkata), read from khoj-policyd's own time
(see "Time" below); `end` may be `24:00`, and an `end`
before `start` runs past midnight into the next day; a range whose `start` equals its `end` is refused (`400 bad_policy`
on the device; the dashboard must refuse it too, in `PUT /api/devices/{id}/policy` as in its form). An empty `run_hours` allows any time. `daily_limit_minutes` is
1 to 1440 or `null`; time counts only while the kiosk or the desktop session runs (for the active student profile, see "Family profiles") and the computer is allowed, and starts again at local
midnight. Unknown fields are ignored and missing fields take the defaults.

### Time (khoj-policyd)

The clock can be changed in the firmware setup screen, so run hours and the daily limit do not trust it on its own
(security review I3).

- **Time sync.** The image has `systemd-timesyncd` with `time.nplindia.org`, `samay1.nic.in` and `samay2.nic.in` first and
  `in.pool.ntp.org`/`pool.ntp.org` as the fallback (`/usr/lib/systemd/timesyncd.conf.d/50-khoj.conf`, from `policyd/`).
- **khoj-policyd's own time** is an anchor plus the time since then on `CLOCK_BOOTTIME`, which nobody can set. It keeps the
  latest value as a floor in its state file (saved every minute). At boot the anchor is the wall clock, unless the wall
  clock is more than 5 minutes behind the floor: then it is the floor plus the time since boot.
- **Trusted sources**, best first: NTP (timedated's `NTPSynchronized`, checked every minute), the guardian
  (`POST /v1/clock`), the `Date` header of any dashboard reply over verified TLS, and the school hub's signed time (below).
  A lesser source does not replace a better one from the last hour.
- **`clock_changed`** is recorded when the wall clock or the hardware clock starts a boot more than 5 minutes behind the
  floor, when the wall clock moves more than 5 minutes against `CLOCK_BOOTTIME` during a boot and NTP did not do it, and
  when a trusted time is more than an hour behind the floor (the clock had been set forward). A forward change made
  while the computer is off can't be told from the time it was off until a trusted time comes; a firmware password
  (I4) closes that.
- **Offline, nothing trusted:** used time is counted on `CLOCK_BOOTTIME`, per date of khoj-policyd's own time, so a clock
  change neither adds nor removes minutes, and run hours use khoj-policyd's own time. A computer whose clock was set
  back stays at the floor until a trusted time or the guardian sets it.

**Hub time** (built: `khoj-hub-ctl` signs, the hub proxy serves `/time/v1` on the hub network; the key is a seed in
`/var/lib/khoj-hub-ctl/time.key` and `GET /v1/status` on 8736 returns it as `time_key`). `GET http://khoj.lan/time/v1?nonce=<32 lowercase hex>` returns
`{ "time": RFC3339 with fractions, "nonce": the same nonce, "sig": base64 Ed25519 signature of "khoj-hub-time/1\n" + nonce + "\n" + time }`.
The hub makes its key once and shows the public key (base64) in the teacher view. A lab admin pins it on each computer in
`/etc/khoj/hub-time.conf` (`url=http://khoj.lan/time/v1` and `key=<base64>`). khoj-policyd asks every 10 minutes while NTP has
not synchronised the clock, and uses answers that came back within 5 seconds.

`khoj-policyd` enforces the policy below the browser:
- **Run hours and daily limit:** outside the allowed hours it shows `khoj-web` `/blocked`, and after a 5-minute grace period it
  powers the computer off.
- **Install lock:** it blocks Flatpak installs and app changes.
- **Allowed apps:** only listed apps can start. The known apps are a built-in list plus every launcher entry in
  `/usr/share/khoj-os/apps.d/*.json` (`url` and `shell_path`, on this computer only; entries for Khoj's own pages and
  APIs are skipped), so policyd needs no change for a new app (security review P9). An app the policy leaves out is
  blocked only if it is in the known-apps list at or before the policy's `allowed_apps_version`, or in `blocked_apps`;
  newer apps stay allowed (see `allowed_apps_version` above). The default `allowed_apps` lists every app the image
  installs.
- **Per-app rules:** it counts the minutes each app is in front (from the foreground app reports below). An app outside
  its `run_hours` or over its `daily_limit_minutes` is refused by `/v1/apps/allowed`, its local addresses are added to the
  browser's `URLBlocklist` (khoj-* apps), and, if it is in front, it is closed: Flatpak apps with `flatpak kill <id>` run as
  the student, web apps by the shell going home when `/v1/focus` answers `allowed: false`. Five minutes before an app's
  limit or the end of its hours, `/v1/focus` answers `warning: true` and the reporter shows a warning.
- **Lock (dashboard command):** by default the child is warned first: for `warning_seconds` (60 from the dashboard)
  `/v1/state` has `lock_at` and `lock_in_seconds`, then the computer shows `/blocked` with `blocked_reason: "locked"` and
  is not powered off. `warning_seconds: 0` ("Lock now without warning") locks at once.
- **Pause internet (dashboard command):** an nftables table `inet khoj_policyd_pause` rejects every outgoing connection
  except loopback, answers to connections made to this computer (classroom hub phones), the hub network `10.42.0.0/24`,
  DNS (still limited by the family filter), DHCP, ICMPv6 and khoj-policyd's own connections (marked with `SO_MARK`
  `0x4b484a`), so commands still arrive. Books, practice, Wikipedia, coding and the tutor are local and keep working.
- **Browser policy:** it writes `/etc/khoj/policies/managed/khoj-os.json` (Chromium policy format) for sites, SafeSearch and
  exam mode.
- **DNS filtering:** it applies a DNS filter and nftables rules.

### Forgotten PIN (proposed by `web/`; asked of `policyd/` and `dashboard/`, school paths of `school/`)

Today only root can reset the PIN (`khoj-policyd ctl POST /v1/pin`). Families and schools need a way without a
terminal. **Rule: no reset a child at the keyboard can finish alone.** Every path needs something the child does not
have: the parent's dashboard sign-in, the school's admin recovery code, or the paper recovery code written down at
setup. The "Forgot the PIN?" panel (guardian lock, time-over PIN dialog, `web/www/setup/common/`) starts with "Ask your
parent or teacher" for the child, then shows only the paths this computer has:

1. **Linked to a dashboard (home or NGO).** "Ask for a new PIN on the dashboard" sends
   `POST /v1/pin/reset-request` (no PIN, at most one every 10 minutes: `429 rate_limited` with `Retry-After`),
   answering `202 { "requested_at" }`. policyd sends it in the `state` of every command poll and acknowledgement
   ("Instant commands") as `"pin_reset_requested": "<requested_at, RFC 3339 UTC>"`, the same text until the reset is
   done or expired, and `null` when none waits (the dashboard then drops it). The dashboard keeps one waiting request
   per computer and lets it wait 24 hours from when it got it, by its own clock. It shows "Your child's computer asks
   for a new PIN" / "बच्चे का कंप्यूटर नया पिन माँग रहा है" on the computer's page, and the parent, signed in, types a new
   PIN there twice. The parent's browser checks policyd's PIN rules (4 to 64 characters, no control characters, not
   weak) and hashes it with WebCrypto in policyd's format, `pbkdf2-sha256$600000$<16-byte salt>$<32-byte key>`
   (base64url, no padding, PBKDF2-SHA256 over the UTF-8 PIN); only the hash is posted, the PIN fields have no name, so
   the plain PIN never reaches the dashboard server. The dashboard delivers the command
   `{ "id", "type": "set_pin", "pin_hash", "requested_at", "issued_at", "expires_at", "ttl_seconds" }` on the command
   long-poll, with `requested_at` echoed exactly. It is not signed: like lock and add_time it is authenticated by the
   device token over verified TLS, with the same 10-minute expiry (a school-signed `set_pin` with `school_key` is
   separate, below). The dashboard clears the stored hash once the command is acknowledged (or at the daily cleanup
   after it expires), and the request on `done`; the guardian's view of the command never shows the hash. policyd runs `pin_hash` through
   `pin.Verify`'s parser and checks `requested_at` against the waiting request (otherwise `failed` / `bad_command`;
   `failed` / `unsupported` before policyd has it), stores the hash, ends the PIN lockout and adds
   `{ "kind": "pin_reset", "at" }` to `/v1/state.events`. The screen then says "Your parent set a new PIN." `GET /v1/state` has
   `"pin_reset": null | { "requested_at", "state": "waiting"|"done"|"expired" }` (waiting expires after 24 hours).
   dashboard/: done; policyd/: to do.
2. **School computer** (`ownership` `school_lab` or `school_issued`). "Use the school's recovery code" opens a form:
   `POST /v1/pin/recover` with `{ "admin_code", "new_pin" }`, checked against the `admin_pin_hash` from enrolment.
   Wrong codes count towards the same wrong-PIN limit and lockout as the PIN. The school dashboard can also send
   `set_pin` (signed by the pinned `school_key`).
3. **Unlinked family computer.** At setup, right after the PIN step, the parent is shown a **recovery code once**:
   12 characters in policyd's `NormalizeCode` alphabet, in three groups of four, with "Write this code on paper and
   keep it away from children. It is the only way to reset the PIN on this computer." `POST /v1/onboarding` returns it
   once as `"recovery_code"`; policyd keeps only its hash. `POST /v1/pin/recovery-code` with `{ "guardian_pin" }`
   makes a new one and voids the old one (on the guardian page). `POST /v1/pin/recover` with
   `{ "recovery_code", "new_pin" }` resets the PIN (same wrong-PIN limit). If the code is lost too: re-install Khoj
   OS, which keeps nothing.

Every reset is logged as an `event` (`pin_reset`, no PIN or code in it) and reaches a linked dashboard. Until policyd
has these endpoints (404), the panel shows the guidance only. The guides (`help/`) explain the three paths.

**Done in `policyd/`** (where it differs from the proposal above, this is what it does):
- `POST /v1/pin/reset-request` with `{}` answers `202 { "requested_at", "state": "waiting" }`; asking again while one
  waits returns the same request. `409 not_linked` on an unlinked computer, `409 not_onboarded` before setup, and
  `429 rate_limited` with `Retry-After` within 10 minutes of the last request.
- The command poll's and acks' `state` carry `"pin_reset_requested": "<RFC 3339 UTC>" | null` while a request waits
  (24 hours, on policyd's own clock). `set_pin` is `{ "id", "type": "set_pin", "pin_hash", "requested_at", "issued_at",
  "expires_at", "ttl_seconds" }`, as agreed with `dashboard/`: the device token over TLS is its authentication (no
  separate signature yet; a school dashboard's `set_pin` signed with the pinned `school_key` comes when policyd stores
  that key). `pin_hash` must be one policyd can check (`pbkdf2-sha256$<1000..10000000>$<salt of 8+ bytes>$<32-byte
  key>`, base64url) and `requested_at` the waiting request's, else the ack is `failed`/`bad_command`. A done `set_pin`
  stores the hash, ends the PIN lockout, marks the request `done` and adds the `pin_reset` event; a second one fails.
- `/v1/state.pin_reset` is `null | { "requested_at", "state": "waiting"|"done"|"expired" }`.
- The panel tells school computers from family ones by `/v1/state.ownership` ("Device ownership modes"): `family`,
  `school_lab` or `school_issued`, never guessed from `mode`. A school computer offers the admin code, never a family
  recovery code; a family one the dashboard (linked) or the recovery code (unlinked).
- A dashboard reset is this `set_pin` command, as agreed with `dashboard/` (not a `guardian_pin_hash` in the policy
  reply, which "PIN recovery and linking later" below proposed first).
- `POST /v1/onboarding` answers the state plus `"recovery_code": "XXXX-XXXX-XXXX"` (12 characters of the
  `NormalizeCode` alphabet), once; only its PBKDF2 hash is kept. `POST /v1/pin/recovery-code` with `{ "guardian_pin" }`
  answers `{ "recovery_code" }` and voids the old code.
- `POST /v1/pin/recover` with `{ "recovery_code", "new_pin" }` or `{ "admin_code", "new_pin" }` (exactly one) answers
  `204`. Case, spaces and dashes in the code do not matter. Wrong codes answer `403 pin_wrong` with `attempts_left` and
  count towards the PIN's lockout (`429 rate_limited`). The recovery code works only on an unlinked computer without a
  school admin code (`409 no_recovery_code` otherwise: a linked one resets through the dashboard); the admin code
  needs the `admin_pin_hash` from enrolment (`409 no_admin_code`). A new PIN goes through the same checks as any PIN
  (`400 bad_pin`, `400 weak_pin`).

## Device ownership modes (`policyd/`, `web/www/setup/`)

First-boot setup asks who looks after the computer. The answer is the computer's **ownership**, kept in khoj-policyd's
state (`/var/lib/khoj-policyd/state.json`, `"ownership"`) with the school enrolment beside it
(`school-enrolment.json`, mode 0600):

| `ownership` | Who sets the rules | Parent link | PIN that unlocks the guardian screen |
|---|---|---|---|
| `family` | The parent (guardian screen or the parent dashboard) | Yes | Guardian PIN |
| `school_lab` | The school dashboard (`school/`) only | No | School admin PIN |
| `school_issued` | The school; a parent may add stricter limits at home | Yes, for stricter limits only | School admin PIN, or the parent PIN for the parent's own limits |

`mode` stays `home` for `family` and is `school` for both school values, so older readers keep working.

**Setup flow.** Language, then Wi-Fi (khoj-web `GET /api/system/status`, `GET /api/system/wifi`,
`POST /api/system/wifi/connect` with `{ "ssid", "password" }` answering `202`, then polling status; Ethernet is detected
by itself; "Skip, set up offline" goes on), then who looks after the computer.
- Family: name, guardian PIN ("Hand the computer to a parent for this step"), privacy, link to a parent's phone or "Link later", ready. All of it works offline.
- School lab: enrol (below), set the admin PIN if the school sent none, ready, then the lab sign-in screen
  (`/setup/signin/`).
- School take-home: enrol, admin PIN, an optional parent PIN for home limits, ready.

Guardian consent for school computers is the school's (it collects it at admission; **asked of `compliance/`** to
confirm). **The guardian mobile number is gone** (data minimisation, DATA-MAP C17): no forgotten-PIN path used it, so
setup no longer asks for it or sends `guardian_phone`, and the notice (`2026-12-v2`) no longer mentions it. khoj-policyd
ignores `guardian_phone` in `/v1/onboarding` (it does not refuse it, for older setups), has no `guardian_phone_hint`
in `/v1/state`, and drops a stored `guardian_phone` at the next save of `state.json`.

### Merge: whose rules apply

`policy_context` in `/v1/state` says which rules apply now: `family`, `lab`, `school_hours`, `home` or `exam`.
- `family` and `lab`: one policy (the parent's, or the school's).
- `school_issued` in school hours (`school_hours` in the school's config): the school's policy.
- `school_issued` at home: the **stricter** of school and parent, field by field. Apps and sites: only those both allow.
  Time: the smaller daily limit and the overlap of run hours. Every on/off safety switch (safe search, family filter,
  install lock): on if either has it on. Hub: the stricter of the two (`off` < `teacher` < `on`). `lab_mode` and
  `lab_my_work`: the school's.
- `exam` (the school's exam is on, any time of day): the school's exam policy alone, over any parent rule. The parent
  cannot loosen it, and the guardian screen says "Your school's exam rules apply".
- The school's install rules always win: the parent cannot allow installs the school denies.
- Extra time (`POST /v1/extend`) with the parent PIN lifts only the parent's limits, so the school's still apply; with
  the school admin PIN it lifts the school's limits too.

### Tamper rules

- A school computer cannot become a family computer without the school: `POST /v1/onboarding` answers
  `409 school_managed` on a computer that is enrolled, has a preseeded image token
  (`/etc/khoj/school-enrolment.json` or `/usr/lib/khoj-os/school-enrolment.json`) or a valid school-signed USB file
  (`/media/*/*/khoj-enrol.json`, `/run/media/*/*/khoj-enrol.json`). That holds offline as well.
- Leaving the school (`POST /v1/school/release`) needs the school admin PIN, or the school releasing the computer
  (`410 released`). The computer then goes back to first-boot setup; files are kept. Over plain http on the school
  network a `410` counts only when it carries the school's signature (below), so a fake hub cannot free a computer.
- Lab and take-home switch only with the school admin PIN (`POST /v1/ownership`) or from the school's config.
- Factory reset from the guardian screen or the recovery menu keeps a school computer enrolled: it clears the parent
  link, the parent PIN, usage and the session, not the school.
- A student's session cannot change ownership: every write that would needs the admin PIN (lab) or the PIN of the side
  it changes, and wrong PINs count towards the one shared lockout.
- `PUT /v1/policy` on a school computer: `409 school_managed` for lab computers; on take-home computers the parent
  PIN sets only the parent's policy, which the merge keeps stricter than the school's.
- The school's key is pinned at the first enrolment and every later reply must carry the same key
  (`403 school_mismatch` otherwise). A computer never enrols into a second school.
- Time limits offline use khoj-policyd's own clock ("Time" above), so moving the clock back does not give time back.

### Enrolment (every way ends with the school key pinned)

| Way | Needs network | How the school is checked |
|---|---|---|
| Enrolment code (and school address) | Yes | HTTPS to the school (or the hub on the LAN), key pinned from the reply |
| QR from the dashboard, scanned into the code field | Yes | As the code |
| QR pairing: the computer shows a QR code, staff scan it and approve | Yes | Staff check the 6-digit `match` number on the dashboard |
| School network: hubs found by mDNS, staff approve many computers at once | LAN only | The hub's key (TXT `key=`) is shown as a fingerprint and must equal the approval's `school_key` |
| Image token baked in by lab imaging | No (redeemed later) | Ed25519 signature by a key in the image or pinned |
| Signed USB file (`khoj-enrol.json`) | No (redeemed later) | Ed25519 signature; a key not in the image needs the file's admin PIN |

File format, signature and key fingerprints are `school/`'s ("Imaging tokens and USB enrolment files"). Trusted keys:
`/usr/share/khoj-os/school/keys/*.pub`. An offline enrolment makes the computer school-managed at once (`school.enrolled`
false until the token is redeemed); the reply's `school_key` must equal the file's or the computer unenrols.

**Asked of `school/`:**
- the mDNS TXT record carries `key=<base64 school key>`; khoj-policyd lists only hubs with `v=1` and a key;
- on plain http (the hub on the school network), the config reply and a `410 released` carry
  `X-Khoj-Signature: <base64 ed25519 by school_key over "khoj-school/config/v1\n" + the body bytes>`; HTTPS replies need
  none;
- pair start takes `source: "qr"|"lan"`; the LAN page groups waiting computers by lab ("3 computers waiting to join
  Lab 2") with one "Approve all".

### khoj-policyd endpoints

All on `127.0.0.1:8731` with the usual Host, Origin and content-type checks. PIN fields are `guardian_pin` (the
guardian, parent or school admin PIN, whichever the endpoint accepts).
- `GET /v1/school/enrolment-file` returns `{ "found": bool, "school_name", "school_host", "lab_name", "ownership",
  "fingerprint", "trusted": bool, "admin_pin_needed": bool, "error": null|"file_unverified" }` for the first USB file.
- `POST /v1/school/enrol` with `{ "method": "code"|"qr"|"file", "school_url"?, "code"?, "qr"?, "ownership"?,
  "language"?, "device_name"?, "admin_pin"? }` returns `{ "state": <state>, "admin_pin_needed": bool }`.
- `POST /v1/school/pair/start` with `{ "school_url", "ownership"?, "lan"?: bool }` and `GET /v1/school/pair/status`
  return `{ "state": "waiting"|"approved"|"denied"|"expired"|"enrolled"|"error"|"idle", "qr_payload", "match", "lab",
  "fingerprint", "school_name", "expires_at" }`. With `lan`, `school_url` must be a hub from discovery
  (`400 unknown_hub`).
- `GET /v1/school/discover` returns `{ "hubs": [ { "name", "url", "school_name", "fingerprint", "pinned", "pairing" } ] }`.
- `POST /v1/school/admin-pin` with `{ "new_pin", "guardian_pin"? }`: the local admin PIN when the school sent none.
- `POST /v1/school/release` (admin PIN), `POST /v1/ownership` with `{ "ownership" }` (admin PIN),
  `POST /v1/parent/pin` with `{ "new_pin" }` (take-home computers without a parent PIN).
- Lab: `GET /v1/lab/roster` (`{ "classes", "students": [ { "id", "name", "class", "section", "initials", "photo" } ],
  "guest_allowed" }`, no hashes), `GET /v1/lab/photo?id=`, `POST /v1/lab/signin` with `{ "student_id", "pin" }`,
  `{ "card" }` (a `KHOJCARD1:<id>:<secret>` QR card from a keyboard-wedge scanner) or `{ "guest": true }`,
  `POST /v1/lab/signout`.
- `GET /v1/apps/allowed` and `POST /v1/focus` answer for the policy in force, with the extra reason `signed_out` on a
  lab computer where no student is signed in. A dashboard lock or internet pause from the parent does not apply during
  a school exam.
- Admin socket only: `POST /v1/factory-reset`.
- `GET /v1/state` adds `"ownership"`, `"policy_context"`, `"school": null | { "name", "host", "enrolled", "fingerprint",
  "exam", "in_school_hours", "admin_set", "config_at" }`, `"lab": null | { "session": null | { "student_id", "name",
  "guest", "started_at" }, "guest_allowed", "restore_on_reboot" }`, `"parent_set"`, `"link_reminder"`,
  `"lab_mode": bool|null` (what khoj-policyd writes to lab.conf; null: it leaves the file
  alone).
- `POST /v1/onboarding` takes `"ownership": "family"` (`"guardian_phone"` is no longer sent; see above).
- New errors: `409 school_managed`, `409 already_enrolled`, `409 not_school`, `409 not_lab`, `409 not_school_issued`,
  `409 admin_pin_unset`, `409 enrol_required`, `409 signed_in`, `400 bad_ownership`, `400 bad_school_url`,
  `400 bad_qr`, `400 bad_code`, `400 bad_phone`, `400 unknown_hub`, `403 file_unverified`, `403 school_mismatch`,
  `403 card_invalid`, `403 guest_off`, `403 time_over`, `404 no_file`, `404 unknown_student`,
  `502 school_unreachable`, `502 school_unverified`, `502 school_unsupported`, `502 school_error`.

### Lab sessions

The lab sign-in screen is `/setup/signin/`: the class roster as name and photo tiles, then a PIN pad; a QR card; guest
if the school allows it. khoj-policyd sends the kiosk there (the `SignIn` start page) whenever no student is signed in
on a `school_lab` computer. Sign-out stops the session units, starts `khoj-lab-wipe.service` and starts the kiosk again.
Students' PINs are checked against the roster's `pin_hash` (the guardian PIN format), with their own lockout.
- **Only the booked classes' roster is kept (compliance K2).** khoj-policyd keeps only the roster in the latest school
  config: when a config arrives, students it no longer lists are deleted from state.json (names, PIN and card hashes,
  photos) and are no longer served by `/v1/lab/roster` or `/v1/lab/photo`. When the config's `valid_until` passes, the
  roster is deleted even if the school can't be reached, and the config is fetched again at once. A student already
  signed in keeps the session until sign-out (it is in memory only); guest sign-in still works with no roster.
- **Lab mode switch.** A `school_lab` computer is in lab mode from enrolment (choosing "School lab computer" in setup,
  or `ownership: school_lab` in the enrolment file or the school's config). The school dashboard turns it off or on
  with the policy's `lab_mode` (and `lab_my_work`), for a lab or for one computer, on lab and take-home computers
  alike; without `lab_mode` the school's `lab.restore_on_reboot` decides on lab computers (on by default). The
  guardian screen shows the state read-only on school computers ("Set by your school"); on a family computer the
  parent's `lab_mode` (`PUT /v1/policy`) applies. **Asked of `school/`:** a "Lab mode (reset on restart)" switch per lab
  and per computer that sets `lab_mode` in the policy it sends.
- **Asked of `lab/`:** a `khoj-lab-wipe.service` (oneshot) that resets `/var/home/student` like a lab-mode start, so a
  sign-out leaves nothing for the next student. khoj-policyd writes `/var/lib/khoj-lab/lab.conf` as in "Lab mode,
  notices and recovery": `LAB_MODE=on` by default on `school_lab` (the school's `lab.restore_on_reboot`, or the
  policy's `lab_mode` when set), and the school admin PIN hash as `admin_pin_hash` at the top of `state.json`.
- **Asked of `lab/`:** the recovery menu's factory reset on a computer whose `state.json` has `"ownership": "school_lab"`
  or `"school_issued"` needs the school admin PIN, and keeps `/var/lib/khoj-policyd/school-enrolment.json` and
  `device-id` (add them to `var-keep.conf` for school computers), so a student cannot use it to leave the school.
- **Asked of `web/`:** the kiosk opens `/setup/signin/` when khoj-policyd's start page says so.

### PIN recovery and linking later (family)

- A forgotten guardian PIN: factory reset from the recovery menu (admin socket only), or a new `guardian_pin_hash`
  from the linked dashboard, which wins over the local one. Never from the student's session.
- An unlinked family computer shows `link_reminder` for 7 days after setup; the guardian screen shows "Link to a parent's
  phone", and linking from there needs the guardian PIN. **Asked of `web/` (home):** show the same gentle reminder.
- **Asked of `dashboard/`:** send `guardian_pin_hash` (the guardian PIN format) in the device policy reply after a reset
  from the dashboard; the device uses it and clears the lockout.

## Family profiles (`profiles/`, khoj-profiles v1)

One shared computer, one profile per family member. Each profile is a Linux user with its own home, browser profile,
progress and time. Children have their own daily limit, run hours and allowed apps. The Parent corner is an adult profile
with no student rules (SafeSearch and the family filter stay on). Its time is never counted against the children. Details
are in `profiles/README.md`.

**Users and sessions.**
- A profile id is `[a-z][a-z0-9]{0,15}`. Its Linux user is `kp-<id>`, with home `/var/home/kp-<id>` (0700), made with
  `useradd` by khoj-profiles after the guardian PIN is checked.
- The image's `student` user is the first profile (id `student`). A Parent corner profile (id `parent`, user
  `kp-parent`) is made with it. The profile picker runs as `khoj-greeter` (sysusers.d, no profile data).
- Removing a profile runs `userdel` and moves the home aside to `/var/home/.removed-kp-<id>-<time>`. Nothing is deleted.
- **Sessions.** The two session units stay as their owners ship them: `khoj-kiosk.service` (overlay) and
  `khoj-desktop.service` (`desktop/`). khoj-profiles chooses which one runs and as whom; there is no greetd and no
  templated unit, so khoj-policyd's checks by unit name keep working.
  - The profile picker always runs in the kiosk, as `khoj-greeter`. A child opens the desktop by default (the kiosk if
    the image has no `khoj-desktop.service`), the Parent corner opens the kiosk. A profile's `session` (`"desktop"`,
    `"kiosk"` or `""` for automatic) overrides this.
  - `profiles/` installs `40-khoj-profiles.conf` into both `<unit>.d/` in `/usr` (`After=`/`Wants=khoj-profiles.service`).
  - After onboarding khoj-profiles writes `/run/systemd/system/<unit>.d/60-khoj-profile.conf` for both units. Both get
    `ConditionKernelCommandLine=` (an empty value, resetting the image's `khoj.session=` condition) and
    `ConditionPathExists=/run/khoj/session/<unit>`. The chosen unit also gets `User=`, `KHOJ_START_URL=<first page>`,
    `KHOJ_PROFILE=<id>`, `DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/<uid>/bus`, and `Conflicts=`/`After=` on the
    other unit. Only the chosen unit's flag file exists. Then `systemctl daemon-reload` and `systemctl restart <unit>`.
  - So only the chosen unit can start (at boot, and on khoj-policyd's `try-restart khoj-kiosk.service`).
    `khoj-session` opens `KHOJ_START_URL`, and policyd's `EnvironmentFile` (`/run/khoj/kiosk.env`) still overrides it
    with the time-over page.
  - Session units must keep `PAMName=login`, must not hard-code the user's uid other than through `Environment=` (the
    drop-in overrides it), and must read their first page from `KHOJ_START_URL`. They must not add a `Condition` that
    the empty reset would wrongly drop, other than `khoj.session=` on the kernel command line.
- First pages: the picker `http://127.0.0.1:8740/`, a child `http://127.0.0.1:8730/`, the Parent corner
  `http://127.0.0.1:8740/parent/`.
- Before onboarding khoj-profiles writes nothing, and the image's own session runs as `student`, as before. After
  onboarding the picker appears at boot.
- `/run/khoj/profile.json` (0644) is the active profile, for other components:
  `{ "schema": 1, "profile": string|null, "user": string, "kind"?: "student"|"parent", "name"?: string, "time_left_minutes": int|null, "next_change": RFC3339|null }`.
  In the picker `profile` is null and `user` is `khoj-greeter`.

**HTTP API, `http://127.0.0.1:8740/v1/...`** (JSON; also at `/api/profiles/v1/...` on the same port, for its own pages).
`Host` must be loopback (`421`). Writes need `Content-Type: application/json` (`415`) and an `Origin` that is
`http://127.0.0.1:8740`, `http://127.0.0.1:8730` (or `localhost`), or none (`403 forbidden_origin`). Guardian writes send
`{ "guardian_pin" }`, which khoj-profiles checks with policyd's `POST /v1/pin/check`. policyd's error codes pass through
unchanged (`401 pin_required`, `403 pin_wrong` with `attempts_left`, `429 rate_limited` with `retry_after`). The admin
socket takes the same API without a PIN (`khoj-profiles ctl METHOD PATH [JSON]`).
- `GET /v1/profiles` (no PIN) returns
  `{ "profiles": [Profile], "active": id|null, "picker": bool, "turn": { "profile", "end" }|null, "next_turn": { "profile", "start" }|null, "notice": { "profile", "reason", "at" }|null, "device": { "onboarded", "linked", "now_allowed", "blocked_reason", "language", "exam_mode" }|null, "avatars": [string], "desktop": bool }`.
  `desktop` is true when the image has the desktop session.
  `notice.reason` says why the last session ended: `daily_limit`, `run_hours`, `turn`, `switched` or `removed`.
- `Profile` is
  `{ "id", "name", "kind": "student"|"parent", "avatar", "has_pin": bool, "source": "local"|"dashboard", "active": bool, "used_minutes_today", "extra_minutes_today", "daily_limit_minutes": int|null, "time_left_minutes": int|null, "now_allowed": bool, "blocked_reason": "daily_limit"|"run_hours"|"turn"|"device"|null, "next_change": RFC3339|null, "run_hours": [RunHours], "allowed_apps": [string], "own_rules": { "daily_limit_minutes", "run_hours", "allowed_apps" }, "session": "desktop"|"kiosk", "session_set": "desktop"|"kiosk"|"", "turn_until"?: RFC3339 }`.
  `session` is where the profile opens now, `session_set` the guardian's choice (`""` is automatic).
  The top-level rules are the effective ones. `own_rules` holds the profile's own settings: `null` means "as the device
  policy", and `daily_limit_minutes: 0` means no limit. `name` may be empty for the two first profiles (the UI shows
  "Student" or "Parent corner").
- `POST /v1/session/start` with `{ "profile", "pin"? }` returns `202 { "active": Profile }` and switches the kiosk
  after 0.3 s. A profile's own 4-digit PIN is checked locally (`403 pin_wrong` with `attempts_left`, then `429 rate_limited`
  with `retry_after`: 5 free tries, then 30 s doubling to 1 hour). A parent profile also opens with the guardian PIN.
  Other errors: `401 pin_required`, `403 not_allowed` with `"reason"` (the blocked reason), `404 not_found`,
  `500 user_failed`, `503 state_error`.
- `POST /v1/session/end` with `{}` (no PIN: it ends the caller's own session) returns `202` and opens the picker.
  This is the quick switch.
- `GET /v1/active` returns `{ "profile": Profile|null, "user"?: string, "picker": bool, "effective_policy": Policy|null }`.
  `effective_policy` is the device policy with the active profile's `run_hours`, `daily_limit_minutes` and
  `allowed_apps` in place. For a parent it also has no `blocked_sites`, `allowed_sites_only: false` and
  `exam_mode: false`, with `safe_search` and `family_filter` true.
- `GET /v1/apps/allowed?app=<id>` returns `{ "app", "allowed", "reason": "not_listed"|"exam_mode"|"time_over"|"picker"|null, "profile": id|null }`
  for the active profile.
- `GET /v1/usage?since=YYYY-MM-DD` returns
  `{ "schema": 1, "profiles": [ { "id", "name", "kind", "avatar", "days": [ { "date", "minutes" } ] } ] }`
  (62 days are kept).
- `POST /v1/profiles` with `{ "guardian_pin", "profile": { "id"?, "name", "kind"?, "avatar"?, "pin"?, "session"?, "daily_limit_minutes"?, "run_hours"?, "allowed_apps"? } }`
  returns `201 Profile` and makes the Linux user. Errors: `400 bad_profile` with `"field"` and `"reason"`,
  `409 exists`, `409 too_many_profiles` (at most 8).
- `PUT /v1/profiles/{id}` with `{ "guardian_pin", "profile": {...} }` changes only the fields sent. `"pin": ""` removes
  the PIN, and a rule set to `null` goes back to "as the device policy". A profile from the dashboard answers `409 linked`
  for `kind` and rule changes. Its name, avatar and PIN can still be changed.
- `DELETE /v1/profiles/{id}` with `{ "guardian_pin" }` returns `204` (`409 linked` for dashboard profiles). It ends the
  profile's session if it is running.
- `POST /v1/profiles/{id}/extend` with `{ "guardian_pin", "minutes": 1-240 }` gives extra time today, at most 240 minutes
  a day (`409 extend_limit`, `400 bad_minutes`).
- `GET /v1/rota` returns `{ "rota": Rota, "today": [ { "profile", "start", "end" } ], "turn", "next_turn" }`.
  `PUT /v1/rota` with `{ "guardian_pin", "rota": Rota }` replaces the rota.
- `POST /v1/rota/fair` with `{ "guardian_pin", "start", "end", "days"?, "profiles": [id], "strict"? }` splits the window
  into equal turns in 5-minute steps, turning the order by one each day. It returns `{ "rota", "minutes_each" }`.
- `POST /v1/guardian/check` with `{ "guardian_pin" }` returns `204`.

**Policy JSON (backward compatible).** Two optional fields, ignored by anything that does not know them:
```json
"profiles": [ { "id": "asha", "name": "Asha", "kind": "student", "avatar": "lotus",
                "daily_limit_minutes": 90, "run_hours": [ { "days": ["mon"], "start": "17:00", "end": "19:00" } ],
                "allowed_apps": ["khoj-browser", "khoj-books"] } ],
"rota": { "strict": false, "slots": [ { "profile": "asha", "days": ["mon"], "start": "17:00", "end": "18:00" } ] }
```
- In each profile, `id` and `name` are required. `kind` defaults to `student` and `avatar` to `star`. A missing rule or
  a `null` rule follows the device policy, and `daily_limit_minutes: 0` means no limit. PINs are never sent.
- Rota slots name student profiles, and no two slots may overlap.
- When the policy has `profiles`, khoj-profiles makes profiles for new ids and applies the dashboard's rules. It removes
  dashboard profiles whose ids are gone; their homes are kept and the active one is left until it ends. A policy without
  `profiles` changes nothing.
- Avatars are `kite lotus star sun moon leaf peacock drum mango boat`. Limits: 8 profiles, names of 1 to 24 characters
  without control characters, `<` or `>`, and 28 `run_hours` ranges, 100 apps and 56 rota slots.

**Asks of other components (not yet done):**
- `policyd/`:
  - ~~Keep the policy's `profiles` and `rota` as they come, return them in `/v1/state` `policy`, and accept them in
    `PUT /v1/policy`.~~ Done: kept as JSON (an array and an object; `null` is dropped, anything else is
    `400 bad_policy`), checked and applied by khoj-profiles.
  - ~~While `/run/khoj/profile.json` names a profile, enforce `GET http://127.0.0.1:8740/v1/active` `effective_policy`
    instead of the device policy.~~ Done: each tick policyd reads `/v1/active` on khoj-profiles' root-only socket
    (`/run/khoj/profiles.sock`, not port 8740, so a program that took the port cannot hand out rules) and uses it only
    when its `profile.id` matches `profile.json`. From it come the profile's `run_hours`, `daily_limit_minutes` and
    `allowed_apps` (time, the browser's app addresses, `/v1/apps/allowed`). For a child its site rules only add to the
    device's (`blocked_sites` joined, `exam_mode`, `safe_search` and `family_filter` turned on, never off), so an old
    copy of the device policy never undoes a guardian's change; the Parent corner takes `blocked_sites`,
    `allowed_sites_only`, `exam_mode`, `safe_search` and `family_filter` as given. If khoj-profiles does not answer,
    the last rules stay 2 minutes, then the device policy applies. `/v1/state` `policy` stays the device policy.
  - ~~Count `used_minutes_today` only while a student profile is active, so the Parent corner never uses the children's
    time. Count the desktop session too (`khoj-desktop.service`), not only the kiosk.~~ Done: while the kiosk or the
    desktop runs, khoj-policyd reads `/run/khoj/profile.json` each tick. Time counts for the computer and for that
    student profile (`profile_usage_seconds` in its state, per date and id); in the picker (`profile: null`) and the
    Parent corner (`kind: "parent"`) nothing counts. `used_minutes_today`, `time_left_minutes` and the daily limit in
    `/v1/state` are then the active child's own; the device `daily_limit_minutes` applies to each child. Without the
    file, the computer's total counts, as before.
  - ~~Answer `/v1/apps/allowed` from khoj-profiles' answer when a profile is active.~~ Done through `effective_policy`
    (its `allowed_apps`); the picker still answers from the device policy.
  - ~~Add the per-profile days to the usage report:
    `POST /api/devices/usage` gains `"profiles": [ { "id", "name", "kind", "days": [ { "date", "minutes" } ] } ]`, read
    from `GET http://127.0.0.1:8740/v1/usage?since=...`.~~ Done: policyd reads it on `/run/khoj/profiles.sock` with each
    report (`since` = the report's first date) and sends, for at most 8 profiles, only `id`, `name` (64 characters at
    most), `kind` (`student` or `parent`) and the minutes on the report's own dates (no `avatar`). Without khoj-profiles
    the field is left out. A dashboard that answers `400` to it gets the report without it, and it is not sent again
    until khoj-policyd restarts.
  - Until this is done, khoj-profiles enforces each child's limit, hours and turn by ending the session. It also blocks
    the apps a child may not use with nftables for that child's user (`inet khoj_profiles`, ports 8733, 8734, 8735 and
    8739). A device `daily_limit_minutes` then also counts the Parent corner's time, so guardians should set limits per
    profile.
  - ~~Treat `http://127.0.0.1:8740` as one of Khoj's own pages in the browser policy.~~ Done.
- `dashboard/`:
  - Show each profile of a computer separately, with minutes per day from the usage report's `profiles`.
  - Let the guardian add, rename and remove child profiles and set each one's rules and the rota, by editing the
    policy's `profiles` and `rota` above (same validation, `400 invalid_policy` with `field`).
  - Profiles made on the computer are reported in the usage `profiles`, so the dashboard can show them before it manages
    them.
- `web/`:
  - Proxy `/api/profiles/*` to `http://127.0.0.1:8740/*`. khoj-web's CSP (`connect-src 'self'`) stops the shell
    calling port 8740 itself.
  - Show the active profile in the system bar (avatar, name and time left from `GET /api/profiles/v1/active`), with a
    "Switch profile" item (EN "Switch profile", HI "प्रोफ़ाइल बदलें") opening `http://127.0.0.1:8740/switch`. Today a
    child returns to the picker when their time ends, or from the Parent corner.
  - Show the per-profile time warnings from `time_left_minutes`.
  - Show or hide app tiles from `GET /api/profiles/v1/apps/allowed`. The tutor reached through `/api/tutor/` goes through
    khoj-web's own user, so the per-user rules cannot block it.
- `desktop/`:
  - In khoj-shell's power menu (and on its lock screen), add "Switch profile" (EN "Switch profile", HI
    "प्रोफ़ाइल बदलें"). It posts `{}` to `http://127.0.0.1:8740/v1/session/end` (no PIN, `Content-Type:
    application/json`, no `Origin`), which opens the picker. Show it when `/run/khoj/profile.json` names a profile.
  - Show the profile's name and time left from `/run/khoj/profile.json` next to the clock (`time_left_minutes`).
  - Done in khoj-shell (`desktop/shell/profile.c`): it watches `/run/khoj/profile.json`; the tray's one time item shows
    the profile's name, the hourglass ring and the time left (the smaller of the profile's and the computer's), Start's
    foot shows the name, and the power menu has "Switch profile" while a profile is active. Not yet on the lock
    screen. `desktop.yml` checks the name is read and that the item posts `{}` with no `Origin`.
  - The `DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus` line in `khoj-desktop.service` can stay (the
    drop-in overrides it), but `khoj-desktop-session` could better derive it from `XDG_RUNTIME_DIR`.
  - Keep `kiosk-default-desktop.conf` and `kiosk-manual.conf`: they still decide the session before onboarding.
- `web/www/guardian/` and `setup/`: link to "Family profiles" (`http://127.0.0.1:8740/manage/`) from the guardian screen,
  and optionally offer "Add your children" as the last setup step.
- Image (`recipes/rootfs.yaml`): add `nftables`, which policyd's DNS filter also needs. `passwd` (`useradd`) is already
  in the base. No greetd package is needed.

## khoj-tutor HTTP API (v1)

The tutor answers a question only from textbook passages that the caller (the books search in `web/`) sends with it.
The model runs only on this computer: llama.cpp `llama-server`, started on the first question and stopped after 5 minutes
idle. It listens on a private unix socket, never on TCP. The model is picked by RAM: Qwen3-1.7B (Q4_K_M) from 5 GB of
RAM, Qwen3-0.6B on 4 GB PCs. Both are placeholders until the fine-tuned model. The llama-server build is picked from
`/proc/cpuinfo`: `avx2` (AVX2, FMA, F16C, BMI2), `avx` (AVX and SSE4.2, for 2011-2013 PCs such as Sandy Bridge), or
`baseline` (x86-64 SSE2 only).

Languages: requests may set `language` to `en`, `hi`, `mr`, `bn`, `ta`, `te`, `gu` or `kn`. The tutor answers in the
language and script of the question. It finds the script from the question's letters, tells Hindi from Marathi by
common words, and uses `language` to break ties. A question typed in English letters while an Indian language is chosen
is answered in that language in English letters (tag `<lang>-Latn`; `hi-Latn` is Hinglish). The refusal, companion and
Tele-MANAS texts, and the distress, chit-chat and refusal phrase lists, are in `tutor/i18n/<locale>.json` in the shared
format (docs/i18n.md), loaded with the shared Go package and its fallback chain. Romanised texts are the `.latn` keys.
`--i18n-dir` can replace the catalogs with a directory of the same files.

Requests must have `Host` 127.0.0.1 or localhost. Browser requests are allowed only from the `khoj-web` origin
(`http://127.0.0.1:8730`, CORS). `khoj-web` may also proxy `/api/tutor/*` to `http://127.0.0.1:8733/*`.

- `GET /v1/status` returns
  `{ "state": "idle"|"loading"|"ready", "model": string|null, "models": [string], "build": "avx2"|"avx"|"baseline", "exam_mode": bool, "version": string, "llama_cpp": string }`.
- `POST /v1/ask` with
  `{ "class": 1-12, "question": string, "language": "en"|"hi"|"mr"|"bn"|"ta"|"te"|"gu"|"kn", "passages": [ { "id": string, "text": string, "book": string, "chapter": string|number, "page": string|number } ] }`.
  At most 8 passages and 16,000 bytes of passage text. Passages are numbered `[1]`, `[2]`... in the order sent.
  - Before streaming, errors are `{ "error": code }`: `400 bad_request`, `403 exam_mode`, `403 time_over`, `403 not_allowed`
    (`allowed_apps` does not list `khoj-tutor`), `429 busy`, or `503 policy_unavailable`. The tutor asks policyd
    `GET http://127.0.0.1:8731/v1/apps/allowed?app=khoj-tutor` on every question and refuses if policyd cannot be reached.
  - Otherwise the answer streams as `application/x-ndjson`, with one JSON object per line:
    - `{ "type": "start", "language": tag, "maths": bool, "helpline"?: string }` comes first. `language` is the answer
      language, for example `ta`, `mr` or `hi-Latn`.
      `helpline` is the Tele-MANAS (14416) text, present when the question has words of distress. Show it above the answer.
    - `{ "type": "status", "state": "queued"|"loading" }` is sent while waiting for the model.
    - `{ "type": "delta", "text": string }` is a piece of the answer as it is written.
    - `{ "type": "done", "answer": string, "refused": bool, "reason"?: string, "citations": [ { "index": int, "id": string, "book": string, "chapter": string, "page": string, "inferred"?: bool } ], "helpline"?: string, "model"?: string, "passages_used": int, "timings"?: { "load_ms", "prompt_tokens", "prompt_ms", "prompt_tokens_per_second", "tokens", "generation_ms", "tokens_per_second", "total_ms" } }`
      is the final answer and replaces the streamed text. `index` is the `[n]` in the answer text, and `id` is the passage id
      that was sent. When `refused` is true, `answer` is a refusal in the student's language. `reason` is one of:
      `companion`, `no_passages`, `off_topic`, `not_in_passages`, `no_citation`, `ungrounded` or `empty`.
      `passages_used` is how many passages fitted in the model's context. The tutor counts tokens and drops passages from
      the end, so send the best passage first.
    - `{ "type": "error", "error": "model_unavailable"|"model_failed"|"timeout"|"exam_mode"|"time_over"|"not_allowed" }`
      ends a stream that failed. Exam mode or time over during an answer stops it.
- Rules the tutor enforces:
  - It answers only from the passages and cites the passage it used.
  - If the passages do not hold the answer, it refuses in the student's language.
  - For maths, it gives hints and steps, not just the final answer.
  - It does not act as a companion or chat about other topics.
  - An answer with no citation, or one that shares too few words with the passage it cites, is replaced with a refusal.
- In exam mode and outside the allowed hours, the tutor refuses every question. While a model is loaded it checks policyd
  every 2 seconds, and kills the model at once when the tutor is no longer allowed.
- Questions and answers are never logged or sent anywhere. Only counts and speeds are logged.

## Dashboard device-policy endpoints (added to the self-hosted dashboard)

All under the existing dashboard base URL. Device requests use the device token returned at linking. Bodies are JSON, at
most 64 KiB; unknown fields are refused. Errors are `{ "error": "<code>" }` with a matching HTTP status (`400 bad_request`,
`401 unauthorized`, `429 rate_limited` with `Retry-After`). `dashboard/` implements these.

- `POST /api/devices/claim/start` (device) with `{ "device_id", "device_name" }` returns `201 { "claim_token", "qr_url", "expires_at" }`.
  `device_id` is the computer's own id, 8 to 64 of `A-Z a-z 0-9 - _`; `device_name` is 1 to 64 printable characters.
  `qr_url` is `<dashboard>/link?c=<link_code>`. The link code is a second secret, not the claim token: someone who sees the
  QR code can open the approval page but cannot collect the device token. Treat `qr_url` as opaque. A claim can be approved
  for 10 minutes (`expires_at`). At most 30 claims per 15 minutes from one address.
- `GET /link?c=...` is the parent's page, opened on a phone after scanning. The parent signs in and approves the device
  (or says it is not theirs).
- `GET /api/devices/claim/status?c=<claim_token>` (device) returns `{ "state", "device_token"?, "device_id"? }`. `state` is
  `waiting`, `linked`, `denied` or `expired` (also for an unknown or already used claim). `linked` carries the device token
  **once**: the next status answer is `expired`. After approval the device has 10 minutes to collect it. At most 600
  checks per claim per 15 minutes (every 3 seconds is fine).
- `GET /api/devices/policy` (device, `Authorization: Bearer <device_token>`) returns `Policy` plus a strong `ETag`. Send
  `If-None-Match` to get `304 Not Modified` when nothing changed. The device polls every 5 minutes (at most 120 per hour)
  and keeps working offline with the last policy it received. `401` means the device was unlinked: forget the link.
- `PUT /api/devices/{id}/policy` (guardian session cookie, plus the session's CSRF token in `X-CSRF-Token`) sets the
  policy. The body is a `Policy`; the fields in the example are required, the optional ones take their defaults, and
  unknown fields are refused. Optional `If-Match: <ETag>` gives `412 precondition_failed` if the policy changed meanwhile.
  A bad policy gives `400 { "error": "invalid_policy", "field", "reason" }`. Only an admin or a member of the device's
  group may set it (others get `404`).
- `POST /api/devices/usage` (device) sends daily totals only (minutes per day, and optionally minutes per app per day),
  as in the browser's ADR 0010. Nothing else is sent: no addresses, window titles or screenshots.
  Body: `{ "schema": 1, "days": [ { "date": "YYYY-MM-DD", "minutes": 0..1440, "apps"?: { "<app id>": 0..1440 } } ] }`, 1 to 31 days in the device's local time:
  today and every day since the last successful report, at most once an hour. Each day replaces what the dashboard holds
  for that device and date. Reply `200` or `204`; a `404` means the dashboard does not take usage, and is not an error.
  The dashboard replies `200 { "accepted_days": n }`; `schema` may be left out; dates may be one day in the future or up to
  61 days back; unknown fields are refused (`400`); at most 60 reports an hour. `apps` (optional) holds at most 50 app
  ids (valid `allowed_apps` ids, plus `khoj-browser` for time in the browser and on the home screen) with whole minutes;
  a day with `apps` replaces that day's per-app minutes. A dashboard from before `apps` answers `400`: the device then
  sends the same report without `apps`, and does not send `apps` again until it restarts.
  A day may also carry `"practice"?: { "minutes": 0..1440, "skills_mastered": 0..500 }`: maths practice totals for
  that day, summed over everyone on the computer (see "Maths practice"). A dashboard from before `practice` answers
  `400`: the device then sends the report without it, as for `apps`. The dashboard (done) needs both numbers and refuses any
  other field in `practice`; it stores them in `os_usage` (a day reported again without `practice` keeps them) and
  Report says the week in words: "Maths practice: 3 days this week" / "गणित अभ्यास: इस हफ़्ते 3 दिन", then the minutes
  in all and the new skills (policyd: done). When a dashboard answers `400`, the device sends the report again without each optional field in
  turn (`time_over`, `practice`, `clock_changes`, `safety_alerts`, `apps`), and drops only the one whose absence is
  taken; if none alone helps, it drops them one more at a time, newest first. A dropped field is not sent again until
  khoj-policyd restarts.
- The report may also carry `"profiles": [ { "id", "name", "kind", "days": [ { "date", "minutes" } ] } ]` (see "Family
  profiles"). The dashboard (done) takes at most 8 profiles: `id` as khoj-profiles makes them (`^[a-z][a-z0-9]{0,15}$`),
  `name` printable and at most 64 characters (may be empty), `kind` `student` (the default) or `parent`, and minutes
  0..1440 only on the report's own dates. Any other field, in a profile or its days, is refused (`400`). The profiles'
  minutes on the report's dates replace what the dashboard holds for them; a report without `profiles` leaves them.
  When more than one `student` profile reported in the last seven days, Report shows each child's days ("Each child's
  time" / "हर बच्चे का समय"), named as the parent typed it (the policy's `profiles` name if it has one, else the name
  on the computer, else "Child 1"). Parent profiles are stored, never shown.
- A day may also carry `"time_over": true` (missing means false): a child reached the day's limit
  (`daily_limit_minutes`) that local date. It is the date only, never the time of day. When it is first set the device
  sends the report at its next poll (at least a minute after the last report), so the dashboard can tell the guardian
  "Computer time is over for today". **Asked of `dashboard/`:** accept `time_over` and send that notice once a day per
  computer.
- Instant commands, the per-app rules editor and per-app usage: see "Instant commands" below.
- Clock changes ride on the usage report as a daily count: `"clock_changes": 0..20` (how many `clock_changed` events
  that local date; missing means 0). The time of each change stays on the computer (the guardian screen shows it); the
  dashboard never gets it (compliance decision C14). The dashboard shows "The computer's clock was changed on <date>
  (N times)" for the last 7 days. `POST /api/devices/events` is retired: the dashboard answers `404`, and a computer
  that gets `404` does not send events again.
- Linking with a pairing code uses the browser protocol's `POST /api/v1/enroll` with `"platform": "linux"`; its
  `device_token` is used for the endpoints above too.
- The help count rides on the usage report: each day may carry `"safety_alerts": 0..100` (times the student pressed
  "Something made me uncomfortable"), a count only: never a site, address, category or time of day. Missing means 0.
  Warning screens and blocked sites (`safety_events`) stay on the computer and are never sent (compliance decision
  C13); the dashboard refuses a report that carries them. The dashboard shows the alert count to the guardian as a
  plain notice ("Your child asked for help on the computer today"). A dashboard that answers `400` to `safety_alerts`,
  `clock_changes` or `apps` predates them, and the device resends the report without them. After an alert the device sends the report at once (still at most 60 reports an hour),
  so the guardian hears about it within minutes.

Policy checks on the dashboard, beyond the rules under "Policy" above: at most 28 `run_hours` ranges and 4 starting on
one day, 1 to 7 distinct days each, `start` `00:00` to `23:59`, no two ranges overlapping (a range past midnight counts on
the next day); at most 100 distinct `allowed_apps` (`khoj-*` names or Flatpak ids), always including `khoj-browser`; at
most 500 distinct patterns in each site list. A newly linked computer gets the example policy with every day allowed from
06:00 to 21:00.

### Instant commands (dashboard to device)

A guardian can act on a linked computer at once from the dashboard: **Lock now**, **Unlock**, **Add 15, 30 or 60
minutes**, **Pause internet** and **Resume internet**. The computer holds one long-poll open to the dashboard (outbound only,
so it works behind NAT), so a command arrives within a few seconds when the computer is online. The 5-minute ETag policy
poll stays as it is.

**Commands.** `{ "id": uuid, "type": "lock"|"unlock"|"add_time"|"pause_internet"|"resume_internet", "minutes"?: 15|30|60,
"warning_seconds"?: 0..300, "issued_at": RFC3339, "expires_at": RFC3339, "ttl_seconds": int }`. `minutes` only for
`add_time`; `warning_seconds` only for `lock`: how long the child is warned to save their work before the lock (missing
or 0: at once; an older khoj-policyd ignores it and locks at once). A command expires 10
minutes after it is issued: it is never delivered after that, and `ttl_seconds` is the time left when it was sent, so the
computer does not depend on its own clock. Commands are delivered oldest first.

Device endpoints (`Authorization: Bearer <device_token>`, Khoj OS devices only; others get `401`):
- `POST /api/devices/commands/poll` with `{ "wait": 0..25, "state"?: State }` answers `200 { "commands": [Command] }` as
  soon as a command is waiting, or after `wait` seconds with `"commands": []`. `State` is
  `{ "locked": bool, "internet_paused": bool, "now_allowed": bool, "blocked_reason": string|null, "time_left_minutes": int|null,
  "lock_at": RFC3339|null }`
  (unknown fields in it are ignored); the dashboard keeps the last one to show the computer's state, and each poll counts
  as the computer being seen. A command that was sent but not acknowledged is sent again on the next poll. At most 720
  polls an hour per device. The computer polls again at once after an answer, and after an error waits 5 seconds,
  doubling up to 60.
- `POST /api/devices/commands/{id}/ack` with `{ "result": "done"|"failed"|"expired", "error"?: string, "state"?: State }`
  answers `200 { "id", "result" }`. The first acknowledgement is kept; repeating it (or sending another) answers `200` with
  the kept result. An id that is unknown or belongs to another device gives `404`. `error` (for `failed`):
  `extend_limit`, `not_onboarded`, `unsupported` or `bad_command`.

Guardian endpoints (dashboard session cookie plus `X-CSRF-Token`, as `PUT /api/devices/{id}/policy`; only an admin or a
member of the device's group, others get `404` for the device and its commands):
- `POST /api/devices/{id}/commands` with `{ "type", "minutes"?, "warning_seconds"?: 0|60, "request_id"?: uuid }` answers
  `201 CommandStatus`. For `lock`, `warning_seconds` defaults to 60; it is refused on other types. The
  same `request_id` from the same guardian for the same device answers `200` with the command it made, so a retried tap
  sends one command. `400 bad_request` for an unknown type or minutes; at most 60 commands an hour per guardian.
- `GET /api/devices/{id}/commands/{cid}` answers `CommandStatus`:
  `{ "id", "type", "minutes"?, "warning_seconds"?, "state": "pending"|"delivered"|"done"|"failed"|"expired", "error"?, "issued_at",
  "expires_at", "delivered_at"?, "acked_at"? }`.
- `GET /api/devices/{id}/remote` answers `{ "online": bool, "seen_at": RFC3339|null, "locked": bool, "internet_paused": bool,
  "state_at": RFC3339|null }`. `online`: a poll in the last 60 seconds, from the live poll held in memory. `seen_at` is
  the hour of the last check-in: the dashboard stores one value, rounded down to the hour, with no history (compliance
  decision C1).
- Without JavaScript the computer page posts a form to `POST /computers/{id}/command` (fields `type`, `minutes`, `warning_seconds`, `csrf`)
  and shows the result after a redirect.

**On the computer (khoj-policyd).** While linked it keeps the poll open (with its own `SO_MARK`, so Pause internet does not
cut it). For each command it acts, then acknowledges with the result and its new state. It remembers the ids it carried
out (with their results) for a day, so a command sent again is acknowledged again but never carried out twice; `add_time`
uses the same rules as `POST /v1/extend` (at most 240 extra minutes a day). `lock` and `pause_internet` are kept in
`state.json`, so they survive a restart, until `unlock` (or the PIN on `/blocked`) and `resume_internet`. A `lock` with
`warning_seconds` sets `lock_at` (also kept in `state.json`) and locks when it comes; a second warned lock never moves it
later, a `lock` without warning locks at once, and `unlock` or the PIN cancels it. `warning_seconds` over 300 is
`failed` / `bad_command`. The lock is acknowledged `done` when it is set, with `lock_at` in the state. A command
received with `ttl_seconds` of 0 or less is acknowledged as `expired` and not carried out.

**Warning before the lock (asked of `web/` and the session in `desktop/`).** While `lock_at` is set, the shell (`web/`) and
khoj-shell (`desktop/`) show one notice the child cannot miss, above any app: EN "Save your work" / "This computer locks in
{n} seconds." and HI "अपना काम सहेज लें" / "यह कंप्यूटर {n} सेकंड में लॉक हो जाएगा।" (khoj-shell counts it as m:ss, "This computer locks in 1:00.") (`lockwarn.title` and `lockwarn.body`
in `web/www/shared/i18n`; `n` from `lock_in_seconds`, counting down), with no button that hides it. Done in `web/` by
`shared/khoj-os.js` (an alert toast on every page that loads it). Done in `desktop/` by khoj-shell (`desktop/shell/lockwarn.c`):
a layer-shell surface at the top centre in the overlay layer (above windows, Start and quick settings), counting down
each second from `lock_in_seconds` (from `lock_at` when that is missing), shown again with the new count on each read and
gone when `lock_at` goes; `desktop.yml` shoots it over an app and over quick settings. Both read `/v1/state` at least every 5 seconds while a lock waits (they
already poll it); when `locked` turns `true` the kiosk shows `/blocked`.

**Lock screen.** `/blocked` with `blocked_reason: "locked"` shows "Locked by your guardian" / "आपके माता-पिता ने लॉक किया है",
no countdown, and a "Guardian: unlock" button that asks for the PIN and calls `POST /v1/unlock`.

**Dashboard UI.** The computer page has a "Right now" card at the top: the computer's state (online, locked, internet
paused), Lock now or Unlock, Add 15, 30 or 60 minutes, and Pause or Resume internet, with each command's progress
("Sending", "Will arrive when the computer is online", "Expired") and, when the computer has done it, what happened:
"Locks in 1 minute. Your child was asked to save their work.", "Locked", "Unlocked", "15 minutes added", "Internet
paused", "Internet back on". **Lock now** first asks: "Lock in 1 minute" (the child sees a countdown) or "Lock now without
warning" (a `<details>` with two buttons, so it works without JavaScript). The rules editor's apps
section has a daily limit and optional hours for each allowed app. The usage card lists minutes per app, today and over
the last 7 days, as a simple bar list.

### Foreground app reports (asked of `web/` and the session in `desktop/`)

Per-app minutes and limits need to know which app is in front. khoj-policyd never looks at the screen, window titles or
addresses; it is told only an app id:
- **The shell** (`web/`, the kiosk's home page; done in `web/www/focus.js`) posts `POST /api/policyd/v1/focus` with `{ "source": "shell", "app": id }`
  for the view in front: `khoj-books` (books and the reader), `khoj-tutor` (Ask), `khoj-wiki`, `khoj-coding`, or `null` for
  home and settings. It posts on every change and every 15 seconds while the screen is in use. When the answer has
  `warning: true` it shows a quiet notice with `minutes_left` ("Wikipedia: 5 minutes left today"); when it has
  `allowed: false` it goes back home and says why.
- **The session** (`desktop/`: Cage today, labwc later) runs a small reporter that watches the focused toplevel
  (`wlr-foreign-toplevel-management`; a Flatpak app's Wayland `app_id` is its Flatpak id) and posts
  `{ "source": "session", "app": app_id }` to `http://127.0.0.1:8731/v1/focus` on every change and every 15 seconds,
  with `null` when nothing is focused. It shows the warning as a notification and closes the app's windows when the
  answer has `allowed: false`; khoj-policyd also runs `flatpak kill`. Done in the labwc session by khoj-shell
  (`desktop/shell/focus.c`): the id is the Khoj app's `policy_id` from `apps.json` for its windows (the web apps'
  windows are browser app windows, so `khoj-books`, `khoj-tutor`, ... not `khoj-browser`), else the window's `app_id`
  when it is a Flatpak or desktop-file id (reverse-DNS, `.desktop` dropped), else `null`; also `null` while the lock
  screen is up. It reports `khoj-browser` itself only for the browser's own windows. `desktop.yml` checks that
  switching the window in front switches which app's seconds are counted.
- A report counts for 45 seconds. The app in front is the session's app if it is not `khoj-browser`, else the shell's
  app, else `khoj-browser`. Minutes count only while the kiosk session is active and the computer is allowed, like the
  computer's own time. Without any reporter, all time counts as `khoj-browser` and no app rule can be broken.

## Classroom hub mode (`hub/`)

One PC serves the books, Wikipedia, coding and the tutor to the students' phones in a classroom over its own Wi-Fi,
with no internet. Phones can't reach anything else on the PC.

**Units** (installed by `hub/install-into-rootfs.sh` into `/usr/lib/khoj-os/hub/` and `/usr/lib/systemd/system/`):

| Unit | What it does |
|---|---|
| `khoj-hub-ctl.service` | On demand: `khoj-hub-ctl.socket` (`127.0.0.1:8736`), `khoj-hub-ctl.path` at boot while the teacher's switch is on, and khoj-policyd while the policy in force has `hub` `"on"`. It exits (status 0) after 10 minutes without a request (`-idle-exit`), but never while `khoj-hub.service` runs or is starting or stopping, the switch is on, the policy has `hub` `"on"` or policyd did not answer the last check. The switch and the teacher view on `127.0.0.1:8736`. It starts and stops `khoj-hub.service` (polkit rule `50-khoj-hub.rules`: this dynamic user, this unit, start/stop only). |
| `khoj-hub.service` | Off by default. The LAN proxy for phones on `<hub address>:80`. Starting it pulls in the three below; stopping it stops them (`PartOf`). |
| `khoj-hub-net.service` | Oneshot, root: picks the interface, brings up the hotspot with NetworkManager (a runtime profile in `/run/NetworkManager/system-connections/`, never `/etc`), adds the `inet khoj_hub` nftables table, writes `/run/khoj-hub/hub.env`. |
| `khoj-hub-dns.service` | dnsmasq: DHCP (10.42.0.10 to .250, router and DNS = the hub) and DNS that answers every name with the hub's address. Nothing is forwarded upstream. |
| `khoj-hub-wiki.service` | A second kiwix-serve on `127.0.0.1:8737` with `--urlRootLocation=/wiki`, over the same ZIM files as `khoj-wiki`. |

**The switch.** The hub runs when the policy's `hub` is `"on"`, or it is `"teacher"` (the default) and a teacher started it
in the teacher view with the guardian PIN. It is off in exam mode, when `hub` is `"off"`, and when khoj-policyd can't be
reached (fail closed). khoj-hub-ctl checks `GET /v1/state` every 10 s and starts or stops `khoj-hub.service` to match. The
teacher's choice is kept in `/var/lib/khoj-hub-ctl/switch`, so it survives a restart. The file is there only while
the switch is on (an `off` file from an older version is removed), so `khoj-hub-ctl.path` starts the switch at boot.

**Network.** A USB Wi-Fi adapter that can run an access point is preferred; onboard Wi-Fi (Pi, Intel) is used only when
there is none, with at most 10 phones, because those cards manage about 8 to 12. A separate access point on an Ethernet
port is `KHOJ_HUB_MODE=ethernet` with `KHOJ_HUB_IFACE` in `/etc/khoj/hub.conf` (defaults and comments in
`/usr/lib/khoj-os/hub/hub.conf`). The hub's address is `10.42.0.1/24`; WPA2 network `Khoj-XXXX` with a 10-digit password,
made once by khoj-hub-ctl (`/var/lib/khoj-hub-ctl/wifi.env`) and shown in the teacher view with a join QR code. There is
no NAT and no forwarding: the firewall drops everything from the hub interface except DHCP, DNS and TCP 80 to the hub,
and drops all forwarding to and from it. Image packages hub mode needs: `network-manager`, `dnsmasq-base`, `nftables`,
`iw` (plus `libnss-systemd`, already required).

**What phones can reach** (`http://khoj.lan/`, or the hub's address). Everything else is 404, and any write is 405:

| Path | What it serves |
|---|---|
| `/` | The phone home (English and Hindi): Books, Ask the tutor, Wikipedia, Coding |
| `/books/`, `/books/page` | khoj-web's books UI (`/books/books.js`, `search.js`, `getbooks.js`, `books.css` from `/usr/share/khoj-os/www/books`) in a phone page. `books.js` keeps its `init({ books, reader, navigate })`, `showBooks(params)` and `showReader(params)` exports for this; its `/api/books/*` calls get 403 from phones |
| `/books/data/index/*`, `/books/data/pdf/*`, `/books/data/vendor/pdfjs/*` | Book data, read from disk. Not the search model or transformers.js: phones search by words |
| `/ask/` | Ask the tutor from a phone |
| `/tutor/v1/status` (GET), `/tutor/v1/ask` (POST) | Proxied to khoj-tutor. The phone sends `{ class, question, language, passages: [ { id } ] }`; the hub fills in each passage's text, book, chapter and page from the books index on the PC, so a phone can't hand the tutor its own text. The hub sends no `Origin`. |
| `/wiki/*` | Proxied to `127.0.0.1:8737` |
| `/coding/*` | Proxied to khoj-coding (`127.0.0.1:8735`), prefix removed |
| `/classroom/*` (GET, HEAD, POST) | Proxied to the classroom teacher server (`127.0.0.1:8744`, see "Classroom tools"), path unchanged, with the phone's address in `X-Khoj-Hub-Client` (the teacher server believes it only from loopback, to count wrong quiz codes per phone). `/classroom/api/pair/*` and `/classroom/api/agent/*` get 403: they are for lab PCs. While the hub is on, `khoj-hub-net` writes `/run/khoj-hub/classroom.env` and a drop-in (`khoj-classroom-teacher.service.d/50-khoj-hub.conf`) starts the teacher server with `-public-url http://khoj.lan`; `khoj-hub.service` wants it |
| `/shared/*`, `/phone/*` | The design system and the phone pages' own files |

- **Never reachable from a phone:** khoj-policyd (8731) and its admin socket, khoj-web (8730) and its `/api/*`, the
  setup, guardian and time-over screens, the teacher view (8736). The proxy has no route to them; the paths `/api`,
  `/setup`, `/guardian`, `/blocked`, `/teacher`, `/hub`, `/v1` (any case) get 403. A `Host` that isn't the hub's gets the
  captive portal, never a forward.
- **Captive portal.** Requests for any other host name are redirected to `http://khoj.lan/`. The phones' internet checks
  (`/generate_204`, `/hotspot-detect.html`, `/connecttest.txt`, `/ncsi.txt`, `/success.txt`) get the portal until that
  phone has opened the home page, then the "online" answer, so phones stay on the classroom Wi-Fi.
- **Limits per phone** (by address, in memory only): 40 requests a second (bursts of 200), 24 open connections, one
  question at a time and about 3 a minute; 8 questions at once for the whole class. Over a limit: 429 with `Retry-After`
  (`{ "error": "rate_limited", "retry_after": s }` for JSON).
- Phone pages follow the `khoj-web` rules (shared design system, CSP with no inline scripts), except COOP and COEP,
  which browsers ignore on plain http from a LAN address.

**Teacher view and API** (`http://127.0.0.1:8736/`; `Host` must be `127.0.0.1:8736` or `localhost:8736`, else 421; writes
need `Content-Type: application/json` and, from a browser, the same origin):
- `GET /v1/status` returns `{ "state": "off"|"starting"|"on"|"stopping"|"failed", "allowed": bool, "reason": null|"policy_unavailable"|"exam_mode"|"policy_off"|"no_adapter"|"no_ap_support"|"network_failed"|"no_firewall", "policy": "off"|"teacher"|"on", "switch": bool, "clients": int, "max_clients": int|null, "adapter": "usb-wifi"|"onboard-wifi"|"ethernet"|null, "ssid", "password", "address": "http://khoj.lan/", "ip": string|null, "device_name", "time_key": base64 Ed25519 public key of the hub time }`.
  `clients` is the number of devices on the hub network (complete ARP entries on its interface). No phone is ever listed,
  named or logged; the proxy logs only totals.
- `POST /v1/start` and `POST /v1/stop` with `{ "guardian_pin" }`. The PIN is checked with khoj-policyd's
  `POST /v1/pin/check`, and its errors (`403 pin_wrong`, `429 rate_limited`, ...) are passed on. Also
  `409 { "error": "not_allowed", "reason" }` (start when not allowed) and `409 policy_on` (stop when the policy says
  `"on"`). Both return the new status.
- It also passes `GET /api/policyd/v1/state` and `/api/system/*` through to khoj-web, so the system bar works.

**Asked of other components:** the guardian screen (`web/www/guardian/`) shows a "Classroom hub" item in school mode that
opens `http://127.0.0.1:8736/`; khoj-policyd's browser policy treats `http://127.0.0.1:8736` as one of Khoj's own pages;
khoj-policyd and the dashboard keep and validate the policy's `hub` field; the image adds the packages above.

## Classroom tools (`classroom/`)

Teacher tools for a school computer lab, on the school's own network, with no cloud and no app. The teacher's phone is
the remote: the teacher PC (or the hub) shows a QR code, and scanning it opens a web page served on the LAN. From it the
teacher shows a book page or a web page to every lab PC (or the ones chosen), locks all screens with a message, runs a
quick quiz (answered on the lab PCs, or on phones through the hub, with a paper copy to print), keeps the class register
and reads the weekly class summary for the head teacher.

**Programs and units** (installed by `classroom/install-into-rootfs.sh`; binaries in `/usr/lib/khoj-classroom/`, pages in
`/usr/share/khoj-os/classroom/www/`, both run as the `khoj-classroom` system user from sysusers.d):

| Unit | What it does |
|---|---|
| `khoj-classroom-agent.service` | Started by `khoj-classroom-agent.socket` on the kiosk's first API call, and at boot by `khoj-classroom-agent.path` while the PC is in a class (`/var/lib/khoj-classroom/agent/paired`); in no class it exits after 10 minutes without a kiosk call. The kiosk API on `127.0.0.1:8742`, signed commands on `:8743`. State in `/var/lib/khoj-classroom/agent/` (the device key, the pairing, the class list). Does nothing until the PC joins a class, and joining needs school mode. |
| `khoj-classroom-teacher.service` | Installed, not enabled (preset `disable`). Runs on the teacher PC or the hub PC. Serves phones and lab PCs on `:8744` and the teacher screen on `127.0.0.1:8745`. State in `/var/lib/khoj-classroom/teacher/` (the class key, paired PCs and phones, quizzes, register). Options: `-class-name`, `-advertise-ip`, `-public-url` (on a hub, `http://khoj.lan`). |

**Discovery and pairing.** The teacher server advertises `_khoj-class._tcp.local.` by mDNS (TXT `v=1`, `id=<class id>`,
`name=<class name>`). The class id is the first 12 characters of base32(sha256(class public key)), lowercase. A lab PC
joins once: the student or lab in-charge opens Classroom on the PC (`/classroom/`) and types the 6-digit code shown on the
teacher screen. The code is only open for 10 minutes after the teacher turns on "Add computers" (and on first start), and
it closes after 10 wrong tries. Both sides derive `K = PBKDF2-HMAC-SHA256(code, salt | class id, 100000, 32)` and prove
they know it with an HMAC over the transcript (both public keys, both nonces, the class id). The PC proves first, and the
teacher proves back, so a PC never pairs with a fake class. After that, the PC keeps the class's Ed25519 public key, and
the teacher keeps the PC's key. Leaving a class needs the guardian PIN (khoj-policyd `POST /v1/pin/check`).

**Signed commands only.** Every message between the teacher server and a lab PC is an Ed25519-signed envelope
`{ "payload": base64(json), "sig": base64 }`, signed over a domain prefix (`khoj-classroom/1 sync\n`, `report\n`,
`pair\n`) plus the payload. Each side keeps a counter that only goes up (kept on disk, so it survives a restart) and refuses
anything not newer than the last (`409 replayed`). The teacher's only command is `sync`: the whole state the PC should
be in (`lock`, `show`, `quiz`, and the class list when it changed). It is sent to `POST http://<pc>:8743/v1/command` when
the teacher acts, and returned with every PC heartbeat (`POST /classroom/api/agent/report` on the teacher server, every
4 s), so a PC that missed a push catches up. Unsigned, wrongly signed, wrong-class or wrong-device commands get
`401 bad_signature` / `403 wrong_class` / `403 wrong_device` and change nothing. Nothing on 8743 answers without a
signature except `GET /v1/hello` (the PC's device id and class id, for the teacher to check its own pairing).

**The phone remote.** The QR code holds a one-time link `http://<teacher>:8744/classroom/remote/#c=<sid>.<secret>`. The
part after `#` never leaves the phone. The phone makes a random key P and sends it wrapped with the secret
(`POST /classroom/api/remote/claim`); the link is then used up (`410 code_used`). Every remote call carries `X-Khoj-Sid`,
`X-Khoj-Ctr` (only goes up) and `X-Khoj-Mac = HMAC-SHA256(P, method \n request URI \n sid \n ctr \n hex(sha256(body)))`;
anything else gets `401`. At most 8 phones; the teacher screen has "Disconnect all phones". While a quiz runs, the
teacher screen shows the quiz join code and not the remote QR, so a projected screen gives students nothing to scan.

**Teacher server routes on `:8744`** (all under `/classroom/`, so the hub can proxy one prefix):
- `/classroom/*` the pages (`remote/`, `join/`, `print/`, `lib/`), `/shared/*` the design system.
- `POST /classroom/api/pair/hello`, `/classroom/api/pair/confirm`: pairing (above).
- `POST /classroom/api/agent/report`, `/classroom/api/agent/answer`: signed messages from paired PCs.
- `GET /classroom/api/join/{code}`, `POST /classroom/api/join/{code}/answer`: students' phones in a quiz. The 4-digit
  join code works only while the quiz is open; 20 wrong codes a minute from one address get `429`.
- `/classroom/api/remote/*` (signed): `overview`, `books`, `show`, `lock`, `unlock`, `quizzes`, `quiz/save`,
  `quiz/delete`, `quiz/start`, `quiz/end`, `quiz/live`, `quiz/print`, `runs`, `roster`, `register`, `register.csv`,
  `summary`, `summary.csv`, `classname`, `pairing`, `seats/forget`.
- Pushed pages must be a khoj-web book page (`/books/page?...`), another khoj-web path, or an `http(s)` URL (the
  browser policy still applies to it). Anything else (`javascript:`, `//host`) is `400`.

**Kiosk API, agent on `127.0.0.1:8742`** (khoj-web proxies `/api/classroom/*` to `http://127.0.0.1:8742/api/classroom/*`):
- `GET /api/classroom/state` and `GET /api/classroom/events` (server-sent events, `event: state`):
  `{ installed, paired, class_name, class_id, device_id, device_name, connected, school, exam, lock: null|{message},
  show: null|{id, kind, url, title}, show_applied, quiz: null|{id, title, open, questions, score?, total?, answers?},
  my_answers, students, roster }`. In exam mode `show` and `quiz` are always null; only the lock works.
- `GET /api/classroom/discover` (classes found by mDNS), `POST /api/classroom/pair { code, class_id? }`
  (`403 code_wrong`, `409 pairing_closed`, `409 not_school`, `404 no_class_found`, `409 several_classes`,
  `502 teacher_unreachable`), `POST /api/classroom/unpair { guardian_pin }`.
- `POST /api/classroom/signin { students: [id] }` (who is at this PC, up to 6), `POST /api/classroom/show/applied { id }`,
  `POST /api/classroom/answer { quiz, question, choice }` (`409 quiz_closed`).
- `/api/classroom/teacher/*` is passed to the teacher screen API on `127.0.0.1:8745` when this PC is the teacher PC.

**Teacher screen, `http://127.0.0.1:8745/classroom/display/`** (Host must be loopback, else `421`; writes need JSON and
the same origin): `GET /api/classroom/teacher/display`, `POST .../connect` (a new QR code for another phone),
`POST .../phones/forget`, `POST .../pairing { open }`, `GET .../quiz/print?id=`.

**Register and privacy.** The register lists students, never teachers. A student counts as present on a day if the
student signed in at a lab PC ("Who is at this computer?"), answered a quiz, or the teacher marked them; the teacher's
mark wins. The class list is typed by the teacher (roll number and name) and stays on the teacher server; PCs get names
only to show the sign-in buttons. Nothing records what a teacher did or when. The weekly summary
(`summary`, `summary.csv`) is class totals only: days the class met, average attendance, pages shown, quizzes, average
score and chapters shown. It has no names. CSV exports start with a UTF-8 BOM, and cells that start with `= + - @` get a
leading `'`. Nothing leaves the school network.

**Asked of other components:**
- `web/`: proxy `/api/classroom/*` to `http://127.0.0.1:8742` (pass `text/event-stream` through unbuffered); serve
  `/classroom/*` from `/usr/share/khoj-os/classroom/www/`; and have every kiosk screen load the hook, for example in
  `khoj-os.js`: `import('/classroom/hook.js').catch(() => {})`. The hook draws the lock screen over the page, opens a
  pushed page once, and opens the quiz once; with no agent it does nothing. Add a "Classroom" tile in school mode that
  opens `/classroom/`.
- `policyd/` (done): in school mode an nftables table `inet khoj_policyd_classroom` lets private and link-local
  addresses (10/8, 172.16/12, 192.168/16, 169.254/16, fe80::/10, fc00::/7) reach TCP 8743 and 8744 and UDP 5353, and
  drops them from anywhere else; in home mode 8743 and 8744 are closed to the network. `http://127.0.0.1:8745` is one of
  Khoj's own pages in the browser policy; pushed pages stay under the normal browser policy.
- `hub/`: on a hub PC, run `khoj-classroom-teacher.service` with `-public-url http://khoj.lan` while the hub is on, and
  proxy `/classroom/*` (GET and POST) to `http://127.0.0.1:8744` as it is, with no rewriting. It is the only classroom
  prefix; the hub's 403 list (`/api`, `/v1`, `/teacher`, ...) stays as it is. The teacher screen (8745) is never
  reachable from a phone.
- `desktop/`: an app entry "Classroom teacher screen" (`http://127.0.0.1:8745/classroom/display/`) on PCs where the
  teacher server is enabled.

**Known limits (v1).** The lock screen covers Khoj's own pages; an outside site the teacher pushed does not load the
hook, so it is locked only when the student goes back to a Khoj page (a browser-level lock would need `desktop/`). There
is no PAKE: someone who records a pairing on the LAN can guess the 6-digit code offline in time; the 10-minute window,
10 tries and the PBKDF2 cost keep that short of useful, and the teacher sees every paired PC on the screen and can
remove it. Plain http on the LAN means a phone's requests can be read on the network (they can't be forged or replayed).

## Child online safety (`safety/`)

**Blocklists, format version 1.** `safety/ci-prebuild.sh` builds them from pinned, openly licensed lists
(`safety/lists/sources.json`, licences in `safety/LICENSES.md`) and installs them read-only at
`/usr/share/khoj/safety/blocklists/`. They change only with an OS update, so USB and LAN-mirror updates bring new lists.
- `manifest.json`: `{ "schema": 1, "version": "YYYY.MM.DD", "categories": { "<category>": { "file", "count", "sha256" } }, "allow": { "file", "count", "sha256" }, "sources": [ { "name", "category", "url", "licence", "sha256", "entries" } ] }`.
- Categories: `phishing`, `malware`, `gambling`, `adult` (a name in several lists is reported in this order). Readers
  ignore categories they don't know.
- `<category>.txt` and `allow.txt`: UTF-8, one domain per line, lower-case ASCII (punycode), no trailing dot, sorted
  bytewise, no duplicates, no entry under another entry; lines starting with `#` are comments. A name is listed when
  it equals an entry or ends with `.` plus an entry. A name covered by `allow.txt` (gov.in, nic.in, official exam bodies,
  Wikipedia) is never blocked.
- Check each file's SHA-256 against the manifest before use, and keep the last good set if a check fails.
- Go reader: `github.com/roshanasingh4/khoj-os/safety/blocklist` (`Load(dir)`, `(*Set).Lookup(name) category`), with
  no dependencies. About 300,000 domains, under 8 MiB in all; lookups binary-search the files in memory.

**What khoj-policyd does with them** (policyd owns the code; this is the contract):
- While `family_filter` is on, its DNS filter answers `NXDOMAIN` for every listed name (all four categories), before
  forwarding anything else to the family resolver. The browser then fails with `ERR_NAME_NOT_RESOLVED`, and the
  extension shows `/safety/blocked/`.
- `GET /v1/safety/lookup?host=<name>` (no PIN, loopback only) returns
  `{ "blocked": bool, "category": "phishing"|"malware"|"gambling"|"adult"|null, "lists_version": string|null }`.
  `category` is the list the name is on; `blocked` is true when the DNS filter blocks it now (the family filter is on).
  `400 bad_request` without `host`.
- The filter is khoj-policyd's own forwarder on `127.0.0.153:53`, systemd-resolved's only server while it runs; only
  root may then send DNS to the family servers (nftables), so nothing can go around the lists. If it cannot start,
  resolved asks the family servers directly. It logs no names. `ncert.nic.in` and its subdomains are never blocked by
  the filter or `/v1/safety/lookup`, whatever the lists say (books download); `safety/lists/allow.txt` lists it too.
- `POST /v1/safety/event` with `{ "kind": "warning"|"blocked"|"alert" }` (no PIN, like onboarding; the same Host,
  Origin and Content-Type checks as every write) returns `200 { "counted": bool, "notified": bool }`. Nothing but the
  kind is accepted (`400 bad_request` for any other field). policyd keeps per-day counts in its state (`warning` and
  `blocked` add to `safety_events`, `alert` to `safety_alerts`), at most 1000 events and 100 alerts a day. Only
  `safety_alerts` go in the usage report above; `safety_events` stay on the computer (C13). `notified` is true when the
  device is linked and the alert will be reported. Unlinked devices count locally only.
- `GET /v1/safety/counts` (no PIN, loopback only; for the guardian screen) returns
  `{ "days": [{ "date": "YYYY-MM-DD", "events": int, "alerts": int }] }`, newest first, for the days kept (as usage).

**Browser extension.** Khoj Safety (MV3) is packed and signed at build time (`/usr/share/khoj/extensions/khoj-safety.crx`
and `khoj-safety-updates.xml`) and force-installed from those local files (a `file://` update URL) by
`/etc/khoj/policies/managed/20-khoj-safety.json`, a tmpfiles.d link to `/usr/share/khoj/safety/chromium-policy.json`.
That file sets `ExtensionSettings` (`"*"` blocked, the Khoj Safety id force-installed, and the reading layer's contrast
extension merged in at install time, see "Reading layer"): no other policy file may set
`ExtensionSettings`, `ExtensionInstallForcelist`, `ExtensionInstallBlocklist` or `ExtensionInstallAllowlist`. The id
comes from the signing key (`KHOJ_SAFETY_EXTENSION_KEY` secret; otherwise a new key per build), so nothing may hard-code
it. The extension needs no extension pages, so policyd's `chrome-extension://*` block stays.
- It reads pages only on this computer and sends nothing anywhere. When a form field asks for a UPI PIN, OTP, card or
  bank details, or an Aadhaar number, it replaces the page with `/safety/warn/` (on official sites, gov.in, nic.in and
  `safety/www/data/official.json`, only a UPI PIN request warns). The screens get their details after `#`
  (`k` kinds, `h` host, `t` a one-time token, `l` lure words), so they never reach a server, not even khoj-web; the
  page address stays in the extension's storage for at most an hour, for "Continue".
- A main-frame `ERR_NAME_NOT_RESOLVED` (and the other DNS-block errors) opens `/safety/blocked/#h=<host>`, which asks
  policyd's lookup and counts a `blocked` event only when the name is on a list.
- Alt+Shift+H opens `/safety/help/` from any page.
- **Back and Home on outside pages (built by `safety/`, `safety/extension/nav.js`).** The kiosk browser runs
  `--kiosk --app`, so on an outside page (Wikipedia, ncert.nic.in, a page the teacher pushed) a child has no Back or
  Home. The Khoj Safety extension already runs on every page, so it adds a control on every top-level page **not**
  served from a Khoj port: Khoj's pages are `127.0.0.1`, `localhost` or `[::1]` on ports 8730 to 8769 (every
  loopback service in "Local services" is in that block; keep new ones there). The control is a small rounded pill
  fixed at the top-left corner, in a closed shadow root in the top layer with inline `!important` styles, so pages
  cannot restyle, hide or remove it (it comes back), and it answers only real presses. It has two labelled buttons of
  48 px, **Back** / **वापस** (`history.back()`, disabled when the tab has nothing behind it) and **Home** / **होम**
  (opens `http://127.0.0.1:8730/`, with the system bar's Khoj mark). After 3 s, or when the page scrolls,
  it folds to one round 48 px button with the Khoj mark, see-through (blurred) while idle, so it covers less of the site; hover, a tap
  (which only opens it) or keyboard focus opens it again. Folded, the button is labelled "Show Back and Home" and is
  `aria-expanded="false"`. It uses the shared Abhrak tokens (light and dark
  from `prefers-color-scheme`), and its strings are the `n.*` keys of `safety/www/i18n` in all eight languages, shown
  in the language khoj-web's pages show (the extension notes `localStorage['khoj.lang']`, else `<html lang>` from
  policyd's `language`, from those pages; before any, the browser's UI language). It shows in the desktop session's
  app windows too (`desktop/`: labwc's title bars have only close, maximise and minimise, and Chromium `--app`
  windows have no toolbar). Exam mode and allowed-sites-only mode keep it. Browser error pages (other than the DNS
  block, which opens `/safety/blocked/`) run no extension code, so they have no bar.
  Khoj's own pages need nothing, because they have the system bar.

**Help is always reachable.** `/safety/help/` lists 1930 (cyber crime), 14416 (Tele-MANAS), 1098 (Childline) and 112,
and has the "Something made me uncomfortable" button: it replaces the page in history with `/safety/calm/` (Back does
not bring the content back) and posts one `alert` event, nothing else. The system bar (`web/www/shared/khoj-os.js`)
should show a Help item, for example in the power menu, opening `/safety/help/`, in English and Hindi ("Help",
"मदद"); every safety screen also links to it.

## Guardian consent and erasure (`compliance/`)

Under the DPDP Act a child's data needs a parent's verifiable consent, and the parent can withdraw it and have the data
erased. The design and its legal analysis are in `compliance/CONSENT.md`; the data each component keeps is in
`compliance/DATA-MAP.md` (update it in the same push when you store or send something new). The notice version is
`2026-12-v2`; bump it in setup and the dashboard together when the notice's meaning changes.

**Setup (`web/www/setup/`).** The privacy step is the guardian consent step: a short notice in three parts (stored on
this computer; sent to the dashboard, daily totals only; your rights: see, correct, delete, withdraw), a "Read the full
notice" part, and a required tick "I am this child's parent or legal guardian, or I set this computer up for the school,
and I agree". Setup cannot continue without the tick.

**khoj-policyd.**
- `POST /v1/onboarding` takes `"consent": { "notice": "2026-12-v2", "language": <an onboarding language> }` (optional, so older setup
  screens still work; `400 bad_consent` if present but malformed). policyd stores it with the time.
- `GET /v1/state` returns `"consent": { "notice", "language", "at": RFC3339 } | null`.
- `POST /v1/erase` with `{ "guardian_pin" }` is "Delete my child's data". On this computer it deletes the daily usage
  totals, extra time and the consent record, sets the computer's name to `Khoj OS computer`, and unlinks. If the computer
  was linked, it asks the dashboard to erase its copy (`POST /api/devices/erase`; `/api/v1/unenroll` on a `404`), now
  and on every later poll until the dashboard answers `2xx`, `401` or `404`; the pending request (dashboard URL and
  device token) is kept in the state file, root only. The PIN, home or school, language and the current rules stay, so
  the computer stays set up. Returns the new `/v1/state` body. Works on a computer that is not linked too.

**Guardian screen (`web/www/guardian/`).** A "Your child's data" item: what is stored (the setup notice, layer 1), the
consent record from `/v1/state`, and "Delete my child's data", with a confirmation that says it cannot be undone.

**Dashboard (`dashboard/`).**
- `POST /api/devices/erase` (device token, empty body) deletes the computer and everything the dashboard holds about
  it: the device, its policy, usage and consent record, every claim for it, and its name in old audit entries (replaced
  with "erased computer"). It writes one audit entry (`device.erase`) with no name in it. `204`; `401` for an unknown
  token, so a retry after success is also final.
- The QR approval page (`/link`) shows the same short notice and the same required tick before **Approve** (not before
  "This is not my computer"). Without it: `400`, message `os.err.consent`. The approval stores the consent record on the
  computer: `consent_by` (the guardian's account email), `consent_at`, `consent_notice`. **This linking record is the
  consent artefact.** The computer's page shows it.
- The computer page's unlink card is "Delete this child's data": it unlinks the computer and erases as above.
- The SQLite database runs with `secure_delete` on.
- Audit log entries are deleted after one year by the daily retention job, whatever the data retention setting
  (compliance decision C4).

## Secure Boot (`secureboot/`)

Details and reasons are in `secureboot/README.md`.

- **The ESP layout is owned by `secureboot/install-esp.sh <deployment> <esp>`.** It writes `EFI/BOOT/BOOTX64.EFI`
  (Microsoft-signed shim), `EFI/BOOT/grubx64.efi` (Debian-signed GRUB), `EFI/BOOT/mmx64.efi`, and `grub.cfg` stubs in
  `EFI/debian/` and `EFI/BOOT/` that load `/boot/grub/grub.cfg` from the partition labelled `khoj-root`. It takes the
  binaries from the deployment's `/usr/lib/khoj-os/secureboot/` (put there by `secureboot/install-into-rootfs.sh`).
  `scripts/install-bootloader.sh` calls it after `grub-install`; the installer and the update path (M7) must call it
  too, instead of copying EFI binaries themselves. Without the prebuild outputs it changes nothing.
- **In `scripts/install-bootloader.sh` (two lines, by the Secure Boot work):** `grub.cfg` loads `efi_gop` instead of
  `all_video` under EFI, and the script ends by calling `install-esp.sh`. Keep both when changing that script.
- **`/boot/grub/grub.cfg` must work in Debian's signed GRUB:** only built-in commands, no `blscfg`, and no `insmod`
  of modules outside the signed image's list (`all_video` is not in it; `part_gpt`, `ext2`, `search`, `serial`,
  `keystatus`, `efi_gop`, `gfxterm`, `test`, `linux` and `password_pbkdf2` are). Under Secure Boot GRUB refuses
  modules from disk. Kernel and initramfs paths stay as OSTree writes them (`/boot/ostree/...`).
- **The kernel is Debian's signed `linux-image-amd64`, byte for byte.** Nothing may rebuild, strip or modify
  `vmlinuz`. Only signed kernel modules load under Secure Boot (lockdown): no DKMS or out-of-tree modules.
- **`install-esp.sh` is in the image** at `/usr/lib/khoj-os/secureboot/install-esp.sh` (always; it changes nothing
  without a signed chain), so `updates/` can run it after a confirmed boot.
- **32-bit UEFI (Atom laptops: 64-bit CPU, 32-bit firmware):** when Debian ships them, the prebuild also fetches
  `shim-signed:i386` (Microsoft-signed `shimia32.efi`), `shim-helpers-i386-signed:i386` (`mmia32.efi`) and
  `grub-efi-ia32-signed:i386` (`grubia32.efi`) and checks their signers; the image carries them in
  `/usr/lib/khoj-os/secureboot/`, and `install-esp.sh` writes `EFI/BOOT/BOOTIA32.EFI`, `grubia32.efi` and `mmia32.efi`
  next to the x64 files (Debian's ia32 GRUB starts the amd64 kernel in EFI mixed mode). Without them the ESP has the
  x64 chain only. `secureboot.yml` boots the image with OVMF ia32 (`ovmf-ia32`) when the ESP has `BOOTIA32.EFI`; that
  step is reported, not yet required.
- **No firmware variable writes** beyond, at most, one standard `Boot####` entry for `\EFI\BOOT\BOOTX64.EFI` from the
  installer. No `fbx64.efi`, no key or MOK enrolment, `grub-install --no-nvram`.
- **Packages:** like `lang/`, `secureboot/install-into-rootfs.sh` installs a Debian trixie package (`mokutil`) with
  apt inside `$ROOTDIR`, offline, from the local repository its prebuild made. Its own files go only into `/usr`.
- **Boot report:** `khoj-secureboot-report.service` prints `khoj-os: secureboot: <mokutil --sb-state>` and
  `khoj-os: secureboot: lockdown <mode>` on `ttyS0`. `secureboot.yml` boots `build.yml`'s `image-for-test` artifact
  with OVMF Secure Boot and requires `khoj-os: kiosk starting` and `khoj-os: secureboot: SecureBoot enabled`.

## Desktop session (`desktop/`)

The kiosk (Cage with one full-screen browser, `khoj-kiosk.service`) stays the default. The desktop is a second session
on tty1, `khoj-desktop.service`: labwc with the Khoj window theme, and `khoj-shell` (GTK 4, gtk4-layer-shell) for the
taskbar, Start, quick settings, notifications and lock screen. Apps open as real windows (Chromium `--app` windows
for the local apps).

- **Which session runs.** Not enabled by default; `systemctl start khoj-desktop.service` switches to it (a
  `khoj-kiosk.service.d/` drop-in makes the two conflict). An image built with `KHOJ_DESKTOP_DEFAULT=1` in the
  environment of `desktop/ci-prebuild.sh` boots the desktop instead; booting that image with `khoj.session=kiosk` on
  the kernel command line keeps the kiosk.
- **Packages.** `desktop/packages.txt` (labwc, GTK 4, gtk4-layer-shell, ...), installed offline with apt from the local
  repository the prebuild made, as `lang/` does.
- **Design tokens.** The shell's stylesheets, the labwc theme (`/usr/share/themes/Khoj-{Light,Dark}`) and the drawn
  assets are generated at prebuild from the shared design system: the top-level `:root` and `:root[data-theme="dark"]`
  `--k-*` custom properties in `web/www/shared/khoj-os.css`, and the drawn assets the designers export as files in
  `design/desktop/2-abhrak/shared/` (read as text, never by running the mockup script): `icons.svg` (`<symbol
  id="NAME" viewBox="0 0 24 24">`, currentColor), `apps.svg` (`<symbol id="app-NAME" viewBox="0 0 48 48">`, shared
  `<defs>`), `khoj-logo.svg` (the browser's tile) and `wallpapers/sahyadri-{light,dark}.svg`. A change there reaches
  the desktop at the next image build; renaming or removing a token, an icon or a tile the desktop uses fails
  `desktop.yml` (the list is in `desktop/theme/extract-assets.mjs`). The `:root:lang(hi)` block gives the Indic
  stylesheets. **Request to the Abhrak design (`design/desktop/`):** keep those files and ids stable, and export the lock
  screen's compass rings as `shared/wallpapers/lock-rings.svg` (a 1366 x 768 overlay, today `.lock-rings` in `os.js`);
  until then the desktop draws the same four rings itself.
  **Answer from the Abhrak design:** the shell reads files, not `os.js`; `os.js` has no `__assets` object any more (it
  loads these same files at run time, so the mockups and the OS cannot drift). `shared/wallpapers/lock-rings.svg` now
  exists. The ids in `icons.svg` and `apps.svg` are stable. Two notes: `app-khoj` (and `icons.svg#khoj`) is the real Khoj
  logo with its own `viewBox="0 0 256 256"`, so scale it by its viewBox, not as a 48 grid. The owner's rule is that the
  launcher is the Khoj logo, so the browser's tile should be `app-browser` (the folded tile with the compass), not the
  logo a second time on the same taskbar. Spec: `design/IDENTITY.md`.
  **Round 2 (Abhrak review):**
  - The Browser keeps the full-colour logo, and `apps.svg#app-browser` is now that disc. Start is `icons.svg#khoj` in Neel.
  - `app-python` is redrawn as two snake curls.
  - The haze bands in `sahyadri-*.svg` are clipped to their ridges, and the night lamps are uneven dots with no halos.
  - `lock-rings-dark.svg` (10%) is new, for the dark lock screen.
  - The Abhrak glass wallpapers (`abhrak-*.svg`) are gone, and Sahyadri is the only wallpaper. Branding: drop them from
    `branding/wallpapers/` and `khoj-os.xml`. **Done** (branding): Sahyadri and both lock-rings files only.
- **App windows.** Each app in `desktop/session/apps.json` lists its windows' Wayland app ids (`"wmclass"`, Chromium's
  `chrome-<host>__<path>-Default`); the install adds a hidden desktop entry per id (`khoj-desktop-*.desktop`,
  `StartupWMClass`) and the tiles as hicolor icons (`khoj-tile-<name>`), which give the title bar its icon. The title
  is the page's `document.title`. App windows open with `?khoj-session=desktop`, so the Khoj pages draw no system bar.
- **Light and dark for the apps.** `khoj-shell` answers `org.freedesktop.portal.Settings` on the session bus
  (`org.freedesktop.appearance` `color-scheme`, 1 dark and 2 light) and signals each change, so Chromium's
  `prefers-color-scheme` follows the shell's theme in open windows. Khoj OS installs no xdg-desktop-portal; if one is
  added later, it owns the name and the shell steps aside. The desktop passes no `khoj-theme`, so the Khoj pages follow
  `prefers-color-scheme`.
- **Quick settings.** Wi-Fi, Bluetooth (BlueZ `org.bluez.Adapter1.Powered`; the tile is hidden without an adapter), dark
  theme, night light (a warm gamma ramp through `wlr-gamma-control-unstable-v1`, kept in
  `~/.config/khoj-shell/night-light`; "Not on this screen" when the output has no gamma tables) and language;
  brightness and volume sliders. Other components that add quick settings (the a11y toggles, Settings) ask here: the
  tiles are three to a row, icon, name and state inside, the accent fill when on.
- **Screen reader** (`a11y/`'s requests, done): labwc's `rc.xml` has Ctrl+Alt+N and Super+Alt+S
  (`allowWhenLocked="yes"`); `khoj-desktop-session` exports `/usr/share/khoj-os/a11y/session.env`; every browser start
  adds `/usr/share/khoj-os/a11y/browser-flags`; quick settings has "Screen reader" / "स्क्रीन रीडर" on
  `http://127.0.0.1:8751/v1/screen-reader` (hidden when the switch does not answer, greyed when `available` is false).
  The install leaves an installed `labwc` `+khoj1` in place and fails if it was replaced.
- **First-boot setup on labwc.** While setup is still to do (khoj-policyd's `state.json` missing or `"onboarded":
  false`), `khoj-desktop-setup.service` runs instead of the kiosk or the desktop (both get
  `61-khoj-setup.conf`, an `ExecCondition` the other way round): labwc with only the browser full screen
  (`--kiosk`) on `KHOJ_START_URL` (`http://127.0.0.1:8730/setup/`), so Orca works from the first screen. When
  `/v1/state` says `onboarded: true` it ends, and `graphical.target` starts the usual session. Without labwc or
  khoj-shell in the image, the kiosk runs setup as before.
- **Teacher lock.** khoj-shell reads the classroom agent's `GET http://127.0.0.1:8742/api/classroom/state` every 3 s
  (every 30 s while nothing answers). While `lock` is an object, its lock screen covers every window, with
  "Your teacher has paused this computer" / "आपके शिक्षक ने यह कंप्यूटर रोका है" and `lock.message` (no unlock, no PIN);
  it lifts when `lock` is null. Time over (policyd) and the teacher's lock can both be up; the screen goes when both
  have ended. **Request to classroom:** keep `lock: null|{message}` in that response (and loopback with no `Origin`
  allowed) as the interface; a lock that should last through a restart of the agent is the agent's to keep.
- **Classroom teacher screen.** An app entry for `http://127.0.0.1:8745/classroom/display/`, shown only where
  `khoj-classroom-teacher.service` is enabled (its `multi-user.target.wants` link in `/etc` or `/run`).
- **`khoj://` links.** A page in an app window can open a Khoj app with a link `khoj://app/<id>[?path=<path>]`:
  - `<id>` is the app's id in Start (`apps.json`, `desktop.d/apps/*.json`, for example `files`, `notes`) or its
    `policy_id` (`khoj-skills`); not `khoj-browser`.
  - `path` (URL-encoded) is `~`, `~/<sub>`, a path relative to the home folder (`Downloads`) or an absolute path. It is
    given to the app as its last argument only when it exists and, with symbolic links resolved, is inside the student's
    home folder, and only for program apps (not `@browser` web apps). Otherwise the app opens without it, and the
    shell's log says why.
  - The app starts as from Start: khoj-policyd's `/v1/apps/allowed` is asked first.
  - The browser hands `khoj:` links to `xdg-open`, which runs `/usr/share/applications/khoj-desktop-links.desktop`
    (`MimeType=x-scheme-handler/khoj`, `Exec=khoj-shell --open-url %u`; also `khoj-shell --cmd url:<link>`). Chromium
    asks once before it opens the scheme; khoj-policyd's managed policy (`/etc/khoj/policies/managed/khoj-os.json`)
    allows it without asking (`AutoLaunchProtocolsFromOrigins`, protocol `khoj`) only from the local Khoj origins:
    `http://127.0.0.1:` 8730 (khoj-web), 8736, 8738, 8740, 8745, 8756 and every known app's own port (built-in and
    `apps.d`); never an internet origin, which still gets the prompt. In the kiosk the link does nothing.
  - `desktop.yml` checks that `khoj://app/files?path=Downloads` opens Files at `~/Downloads`, that `../../etc` and
    `/etc` are not passed, and that `xdg-open` finds the handler.
- **Files.** `apps.json` has a `files` entry (Nautilus, `nautilus --new-window <folder>`), offered when
  `/usr/bin/nautilus` exists; core-apps' `50-core-apps.json` entry with the same id replaces it (its tile, names and
  policy id), so the Files app has one entry either way. Links use the id `files`.
- **The lock screen's name and class line (asked of `policy/`).** The lock screen shows the family profile's name
  (`/run/khoj/profile.json`) and, with a profile, "Switch profile" beside "Parent or teacher" (back to the picker, also when
  time is over; hidden while the teacher or the guardian has locked the computer). Under the name it shows a class
  line only when something says the class, never the computer's name. The field asked for: `GET /v1/state` gains
  `"student": null | { "name": string, "class": string|int, "section": string|null }`, the person using this
  computer: the signed-in roster student on a school PC (`roster[].name`, `class`, `section` from the school
  config), or the family profile's class if the profiles have one. The shell shows "Class 7 B" ("कक्षा 7 B",
  `class_n_section`, or `class_n` without a section) and uses `name` when there is no profile. Until policyd
  sends it, a school PC (no family profile) paired with a class shows the classroom agent's `class_name`
  (`GET /api/classroom/state`, when `paired`); otherwise there is no class line. `desktop.yml` checks both shots.
  **Done in `policyd/`:** `student` is in `/v1/state`. On a lab computer it is the signed-in student, read from the
  roster each time (`class` a string, `section` null when the roster has none). It is null for a guest, when nobody is
  signed in, and once the roster is deleted (compliance K2), even while that session lasts. On a family computer it is
  the active student profile from `/run/khoj/profile.json`: `name`, and `class` (a string or a whole number) and
  `section` when khoj-profiles writes them (null otherwise; `profiles/` has no class field yet). It is null in the
  picker, the Parent corner and without profiles.
- **Small screens and the on-screen keyboard.** labwc shrinks only maximized windows for the keyboard's exclusive
  zone (`osk/`), so on screens up to 1366x768 khoj-shell adds a labwc window rule that opens app windows (`type="normal"`)
  maximized; dialogs (a parent, or a fixed size) and layer surfaces keep their size, and larger screens get no rule.
  The shell's own panels scroll and bring the focused field back into view. `desktop.yml` checks both at 1024x600 and
  1366x768 with a keyboard-sized stand-in, and that a 1600x900 screen keeps windows at their size.
- **Khoj Apps.** `apps.json` has a `store` entry ("Khoj Apps" in every language, policy id `khoj-store`, in Start but
  not on the taskbar: `"taskbar": false`), offered when `khoj-store.service` is installed. It opens
  `http://127.0.0.1:8747/` as an app window in its own browser profile (`--profile-directory=KhojApps`), so its windows
  (`chrome-127.0.0.1__-KhojApps`) are not taken for Typing's, which is also a site root. `khoj://app/store` opens it.
  The Flatpak apps the store installs show in Start by themselves (`desktop/shell/flatpak.c`): every desktop file in
  `/var/lib/flatpak/exports/share/applications` whose id is in `/usr/share/khoj-os/store/catalog.json`, with its
  `Name` and `Name[<lang>]`, its exported icon (else `/usr/share/khoj-os/store/meta/icons/<id>.png`), started as
  `flatpak run <id>` after `GET /v1/apps/allowed?app=<id>`. The folder is watched, so an install or a removal shows at
  once. `desktop.yml` checks both, and that an app outside the catalog stays out. Its tile is `app-store` from `apps.svg`.
- **Start feed (asked of `web/`).** Start's Today pane and the Today panel (from the clock) show continue reading,
  homework, recent files and school events from `GET http://127.0.0.1:8730/api/start` (no `Origin`), read when either
  opens and at most every 5 minutes (`desktop/shell/feed.c`):
  `{ "continue": null | { "title", "detail", "progress": 0..1, "link": "khoj://app/..." }, "homework": [ { "text", "done" } ],
  "homework_from": string|null, "recent": [ { "app": "<Start id>", "title", "when": RFC3339, "link" } ],
  "events": [ { "date": "YYYY-MM-DD", "title", "detail", "kind": "test"|"festival"|"holiday"|"event" } ], "day_note": string|null }`,
  every string already in the student's language. Every part is optional, and a section with nothing in it is not
  shown, so until khoj-web answers Start shows the time and the apps only. `desktop.yml` serves a sample from its mock.
- **Screen sharing (for `beta/` and `browser/`).** `getDisplayMedia` works in the Khoj browser in the desktop session:
  `desktop/` installs `xdg-desktop-portal` and `xdg-desktop-portal-wlr` (PipeWire from `lang/`), with
  `khoj-portals.conf` (screen cast and screenshot from wlr, Settings from khoj-shell, which then serves
  `org.freedesktop.impl.portal.Settings` on `org.freedesktop.impl.portal.desktop.khoj`). Khoj OS ships no picker
  program, so xdpw shares the whole screen (`chooser_type=none`); the page's own button press and the browser's
  sharing indicator are the child's cue. `desktop.yml` calls `getDisplayMedia` in Chromium under labwc and checks
  that a frame of the screen's size comes back. The kiosk (Cage) has no portal.
- **Volume.** With PipeWire running, the quick settings slider uses ALSA's `default` control, which `pipewire-alsa`
  maps to PipeWire's default sink: the same volume as `wpctl set-volume @DEFAULT_AUDIO_SINK@` (0 to 100 %), so it and
  khoj-web's `/v1/volume` agree; without PipeWire it uses the first card's mixer.
- **Back and Home on outside pages.** The desktop's title bars are labwc's (close, maximise, minimise only) and app
  windows are Chromium `--app` windows without a toolbar, so the desktop has no Back or Home of its own. Asked of
  `browser/`: keep the Khoj Safety extension's Back/Home bar (built, see "Child online safety") on non-Khoj pages in
  the desktop's app windows too, or open outside pages in a normal browser window with its toolbar.
- **Dark mode for web content (for `web/` and `browser/`).** Pages see `prefers-color-scheme: dark` when the session is
  dark: khoj-shell starts browser app windows with `--force-dark-mode`, answers the portal's
  `org.freedesktop.appearance color-scheme`, and sets `org.gnome.desktop.interface color-scheme` (`prefer-dark` /
  `default`) and `gtk-theme`, which Chromium follows live. Pages should style from `prefers-color-scheme`, not from a
  setting of their own.
- **Remote commands, what the shell reads from `/v1/state`.** `locked` (the guardian's or school's lock; the PIN unlocks
  with `POST /v1/unlock`), `internet_paused` (a status pill and a notice), `lock_at` / `lock_in_seconds` (the warning
  above), `events: [ { "kind": "time_added", "at": RFC3339, "minutes" } ]` (a notice "Your parent or teacher added
  {n} minutes", each event once) and `policy.exam_until` (RFC3339, so a blocked app can say "until the exam ends at
  11:00 am"). Done in `web/` by `shared/khoj-os.js` on every page: the "Internet paused" pill in the bar with one
  notice per tab, and each `time_added` once per tab. **Asked of `policyd/`:** keep `events` for 10 minutes and add `exam_until` while exam mode is on.
- **Fonts.** `FONTCONFIG_FILE=/usr/share/khoj-os/desktop/fonts.conf` for the whole session: Noto Sans, then Noto Sans
  Devanagari, Bengali, Tamil, Telugu, Gujarati and Kannada for every generic family (`fonts-noto-core`), DejaVu
  rejected, greyscale antialiasing with slight hinting.
- **Languages.** The shell reads `desktop/shell/i18n/<code>.json`, installed in `/usr/share/khoj-os/i18n/shell/`, with
  the shared C loader (a copy in `desktop/shell/`), in all eight languages; the JSON is now the source (its line in
  `i18n/sources.tsv` is gone). The quick setting and the taskbar's language button open a list of the eight, each in
  its own script, in `i18n/languages.go`'s order. Counts may be `{0, plural, one {...} other {...}}` (`bt_connected`);
  the shell picks the form (CLDR "one": 0 and 1 in hi, bn, gu, kn; 1 in en, mr, ta, te).
- **High contrast and large text.** Quick settings tiles on khoj-web's `GET`/`PUT /api/system/a11y` (no `Origin`); the
  shell follows them with a high-contrast layer and a 1.25 text scale. Until khoj-web answers, the choice is kept in
  `~/.config/khoj-shell/a11y.json` and applies to the shell only.
- **khoj-policyd.** Every app start asks `GET /v1/apps/allowed?app=<policy id>` first (ids: `khoj-browser`, `khoj-books`,
  `khoj-tutor`, `khoj-wiki`, `khoj-coding`, `khoj-lifeskills`, `khoj-skills`, or a Flatpak id). The shell polls `GET /v1/state` and shows its lock screen while
  `now_allowed` is false; the guardian PIN there calls `POST /v1/extend` (time over) or `POST /v1/pin/check`.
  khoj-policyd treats `khoj-desktop.service` (and per-user `khoj-desktop@`/`khoj-kiosk@` instances) like
  `khoj-kiosk.service`: time counts while it runs, and a block or unblock try-restarts it (its unit reads
  `/run/khoj/kiosk.env`).
- **khoj-web.** Joining Wi-Fi and power off or restart go through `POST /api/system/wifi/connect` and
  `POST /api/system/power` (no `Origin`), with NetworkManager and logind directly as the fallback. App windows open
  `http://127.0.0.1:8730/<app>/?khoj-session=desktop`. **Request to web:** with `khoj-session=desktop`, a page
  should leave out its own system bar (the taskbar is the shell's), and keep the setting for later navigation.
- **Control.** `khoj-shell --cmd <command>` over `$XDG_RUNTIME_DIR/khoj-shell.sock` (labwc's key bindings and Khoj
  Settings use it): `start`, `quick`, `notify`, `power`, `lock`, `close`, `refresh`, `launch:<id>`, `open:<id>|<file>`
  (the app with one file), `settings:<page>` (Khoj Settings at a page), `volume:up|down|mute`, `lang:<code>` (the eight),
  `theme:light|dark|toggle`, `toast:<title>|<body>`, `night:`, `contrast:`, `bt:`, `reader:` (each `on|off|toggle`),
  `text:large|normal|toggle`, `typing:toggle|english|native|phonetic|inscript|<Fcitx5 method>`. Student settings are kept in
  `~/.config/khoj-desktop/settings.ini`, section `[desktop]`: `theme`, `lang` (set by `lang:`; once set it wins over
  policyd's `language`, so the student's choice in Settings stays) and `typing_style` (`phonetic` or `inscript`).
- **Typing follows the language.** Indian-language typing is the desktop language's (an English desktop types Hindi):
  by sound, the GoVarnam method named by the language code, or its InScript layout (`keyboard-in`,
  `keyboard-in-marathi`, `-guj`, `-ben_inscript`, `-kan`, `-tam`, `-tel`), as `typing_style` says. Whenever the
  language changes (and once after the session starts) the shell makes that method Fcitx5's default with
  `fcitx5-remote -s`, then `-c` if English was on, so **Ctrl+Space** switches English and that language. The quick
  settings tile ("{lang} typing", `typing.native`) and `typing:toggle` do the same; Settings, Language & typing, picks
  English, by sound or InScript. khoj-osk follows the input method (`InputMethodChanged`).
- **High contrast and large text for the GTK apps.** The shell also writes GNOME's `text-scaling-factor` (1.25) and
  `org.gnome.desktop.a11y.interface high-contrast`, so the core apps follow the same switch.
- **The Settings portal serves GTK's settings too.** GTK 4 reads every desktop setting from
  `org.freedesktop.portal.Settings` once it answers, none from GSettings. So khoj-shell's portal also returns
  `org.freedesktop.appearance contrast` and, from GSettings, `org.gnome.desktop.interface`, `.a11y.interface`,
  `.wm.preferences`, `.privacy`, `.sound`, `.peripherals.mouse` and `.a11y` (with `SettingChanged`); that is how the
  core apps get the Khoj icon theme, Noto fonts and the text size.
- **Extra apps (`/usr/share/khoj-os/desktop.d`).** Other components add apps to Start and the taskbar without editing
  `desktop/`: after `apps.json` the shell reads every `desktop.d/apps/*.json` in name order (`{ "apps": [...] }`, the
  same entry form); an entry with a known `id` replaces that entry in place. Entries may also have `"name"` in any of
  the eight languages, `"hidden": true` (not in Start or the taskbar, only `launch:<id>`) and `"exam_off": true`
  (refused while the policy is in exam mode, and its windows closed when exam mode starts). Icons not in the shell's
  own `icons/` are looked up in `desktop.d/icons/`. Every app starts with `LANG`, `LANGUAGE` and `KHOJ_LANG` for the
  student's language (`mr_IN.UTF-8` with `LANGUAGE=mr:hi`, and so on).
- **Session hooks.** `khoj-desktop-session` sources `/usr/lib/khoj-os/desktop/session.d/*.sh` as the student before
  labwc starts. A hook must be quick and must never fail the session.

## Khoj Apps (`store/`)

See `store/README.md`. Khoj Apps installs Flatpak apps system-wide (`/var/lib/flatpak`; the OSTree root stays
read-only) from two remotes, and only apps in `/usr/share/khoj-os/store/catalog.json`:

| Remote | URL | Collection ID | Signed by | What |
|---|---|---|---|---|
| `khoj-apps` | `https://dl.flathub.org/repo/` | `org.flathub.Stable` | Flathub's key (`/usr/share/khoj-os/store/flathub.gpg`, sha256 pinned in `store/ci-prebuild.sh`) | The Khoj-curated Flathub subset |
| `made-by-khoj` | `https://roshanasingh4.github.io/khoj-os/apps/repo/` | `io.github.roshanasingh4.KhojOS.Apps` | The OS key (`/usr/share/khoj-os/updates/keys/*.asc`, see "Signing") | Khoj's own optional apps (the scholarship tracker, the career explorer): its own update cadence, never in the image |

- **Filters:** each remote has a Flatpak filter (`/usr/share/khoj-os/store/filters/<remote>.filter`, `deny *` then
  `allow app/<id>` for its catalog apps and the runtimes they need), so even Flatpak itself can't see other apps.
  `khoj-store setup` (root, `khoj-store-setup.service`, once per boot before the store's first start) adds or repairs both remotes; a
  remote whose signing key is missing is not added. Made by Khoj uses the OS key (`updates/keys/khoj-os-updates.asc`,
  fingerprint `045FF61667843CFC000808F7ADC1AA63D3C5B87F`), so it is on in every image.
- **Who may change Flatpak apps:** `/usr/share/polkit-1/rules.d/40-khoj-store.rules` (read before policyd's
  `49-khoj-policyd.rules`) lets only the `khoj-store` system user install, update and remove apps and runtimes, and
  refuses every Flatpak change to everyone else, students and parents included (no password prompt). Adding remotes,
  bundles and parental-control overrides are refused to all. So the store's backend is the only way in, and it checks
  the policy itself (below). **policyd:** the install lock in `49-khoj-policyd.rules` still applies to every other user;
  `khoj-store` is the exception because it enforces `install_allowed` before it asks Flatpak.
- **Core apps stay in the image:** Books, Ask, Practice, Typing and Life skills. The store shows them under "Made by
  Khoj" as already on the computer; LibreOffice is in the image too (`apps/skills-typing/`), so it is not in the store.

**The checks before an install or a removal** (in this order; the first that fails answers):
1. The app is in the catalog, else `403 not_allowlisted`.
2. `GET http://127.0.0.1:8731/v1/state` answers, else `503 policy_unavailable` (fail closed).
3. `now_allowed`, else `403 time_over`; not `exam_mode`, else `403 exam_mode`.
4. `install_allowed` is true; or (installs only) the app is in `allowed_apps`; or a request for it was approved
   (below); or the request has a `guardian_pin` that `POST /v1/pin/check` accepts (policyd's errors, such as
   `403 pin_wrong` with `attempts_left` and `429 rate_limited` with `Retry-After`, are passed on). Else `403 install_locked`.

**API** on `http://127.0.0.1:8747` (loopback Host only, else 421; writes same-origin and `application/json` only):
- `GET /v1/apps` → `{ "install": "allowed"|"ask"|"blocked"|"unavailable", "reason": "install_locked"|"time_over"|"exam_mode"|"policy_unavailable"|"flatpak_unavailable"|null, "categories": [...], "apps": [App], "builtin": [...], "coming": {en,hi}, "hub": url }`.
  App: the catalog entry (`id`, `remote`, `name`, `developer`, `categories`, `ages`, `offline` `yes|partly`,
  `licence`, `summary {en,hi}`, `description`, sizes, `icon`, `screenshots`, `version`) plus `installed`,
  `installed_version`, `approved`, `runtime_name`, `runtime_installed`, `runtime_download_size`, `request`.
- `POST /v1/install` `{ "app", "guardian_pin"?, "source"?: { "kind": "usb", "path" } | { "kind": "hub", "url" } }` →
  `202 { "job" }`. `POST /v1/remove` `{ "app", "guardian_pin"? }` → `202 { "job" }`.
- `GET /v1/jobs` → `{ "jobs": [{ "id", "app", "action", "source", "state": "queued"|"running"|"done"|"failed"|"cancelled", "phase", "percent", "bytes_done", "bytes_total", "error"?, "request_id"? }] }`;
  `POST /v1/jobs/{id}/cancel`. Errors: `offline`, `no_space`, `denied`, `not_found`, `hub_failed`, `failed`.
- `GET /v1/requests`, `POST /v1/requests` `{ "app" }` (Ask guardian) → `201 { "request" }`,
  `POST /v1/requests/{id}/cancel`.
- `GET /v1/sources` → USB sticks with apps (`<stick>/.ostree/repo`, made with `khoj-store export-usb`, which runs
  `flatpak create-usb`); `GET /v1/sources/hub?url=` → the apps a school hub shares.
- Pages: `/`, `/c/<category>`, `/app/<id>`, `/installed`, `/requests`, `/offline`, `/search`; `/meta/*` (icons and
  screenshots); `/shared/*` (the design system); `/api/system/*` and `GET /api/policyd/v1/state` proxied to khoj-web.

**Ask parent or teacher goes through `requests/`.** The store does not decide who approves, and has no approve endpoint. When a
student asks, the store calls the requests service and keeps only the request id; it installs only after the request
is `approved`, and runs the checks above again (catalog, time, exam mode) before it does. What the store sends and reads
(`requests/` serves this at `127.0.0.1:8748`, the store's `-requests` default; see "Requests"):
- `POST /v1/requests` `{ "kind": "app_install", "app": "<flatpak id>", "name": "<app name>", "from": "khoj-store" }` →
  `201 { "id", "state": "pending" }` (or `429` when the student has too many open requests).
- `GET /v1/requests/{id}` → `{ "id", "state": "pending"|"approved"|"denied"|"cancelled"|"expired" }`; 404 counts as expired.
  The store asks every 30 seconds while a request is open.
- `POST /v1/requests/{id}/cancel` when the student takes the request back.
- `POST /v1/requests/{id}/applied` `{ "result": "done"|"failed", "error"? }` after the approved install (a failed
  install stays approved and is tried again at the next sync).
- `requests/` routes the request to the parent, the school admin or the teacher by device mode; the dashboard shows it.
  A guardian at the computer can still unlock one install with the PIN on the app's page.

**Offline.** A USB stick made with `sudo khoj-store export-usb <stick> <app id>...` (`flatpak create-usb` plus
`khoj-apps.txt`) shows up under "Without internet" when mounted (`/run/media/*/*`, `/media/*`, `/mnt/*`); the store
installs from it with `--sideload-repo`, so Flatpak still checks each commit against the remote's key and filter. A
school hub shares the same folder at `http://<hub address>:8765/apps/` (`khoj-apps.txt` and `.ostree/repo`; LAN only,
lab computers only: phones on the hub's Wi-Fi don't get `/apps/`, and port 80 there is the phone proxy). The store
finds the hub by itself: the host of the school this computer enrolled with (khoj-policyd's `/v1/state`
`school.host`, its port dropped), else a hub found by mDNS (khoj-policyd's `GET /v1/school/discover`, the pinned
school first), in both cases with port 8765. `khoj-store serve -hub <url>` overrides this; on the "Without internet"
page a person can also type a hub's address (a bare `192.168.1.10` means `http://192.168.1.10:8765/apps/`). `GET
/v1/apps` and `GET /v1/sources` carry the hub's apps folder as `"hub"` (empty when none is known). The store copies it
with `ostree pull --mirror` into `/var/cache/khoj-store/hub` and installs from the copy the same way.

**Asked of other components:**
- **policyd:** an installed Flatpak app from the store's catalog must be able to start: either treat installed
  catalog apps (`flatpak list --system --app`, `/usr/share/khoj-os/store/catalog.json`) as in `allowed_apps`, or add the
  app to `allowed_apps` when its install was approved (a request, or the PIN on the store). The browser should treat
  `http://127.0.0.1:8747/` as a Khoj page (like `127.0.0.1:8730`). The store's own launcher id is `khoj-store`.
  **Done in `policyd/`:** a catalog app (`apps[].id` in `catalog.json`) installed system-wide
  (`/var/lib/flatpak/app/<id>/current`, read every minute, no `flatpak` process) is allowed like a Khoj app newer than
  `allowed_apps_version`: unless `blocked_apps` names it. Exam mode refuses it (`reason: "exam_mode"`) unless an exam
  lists it. `http://127.0.0.1:8747` is one of Khoj's own pages (allowed-sites-only mode, `khoj://` origins, and its
  port is never an app's); not in exam mode.
- **web/ and desktop/:** a "Khoj Apps" tile and Start entry opening `http://127.0.0.1:8747/`
  (`/usr/share/khoj-os/apps.d/khoj-store.json` can come from `store/` once the format allows another port).
- **updates/:** `publish.sh` puts the latest `made-by-khoj-*` release at `apps/repo/` on the Pages site when it
  assembles the site (`store/made-by-khoj/site.sh`: checks `SHA256SUMS` and that the summary is signed by a key in
  `updates/keys/`). A new Made by Khoj release reaches Pages with the next site publish; a site-only refresh mode in
  `updates.yml` would let Made by Khoj keep its own cadence (asked of `updates/`). Also install only catalog apps from `<stick>/khoj-update/flatpaks.list`, through `khoj-store`.
- **dashboard/ and requests/:** show `app_install` requests with the app's name and icon
  (`/usr/share/khoj-os/store/meta/icons/<id>.png` on the device; the catalog is public in `store/catalog.json`).
- **hub/:** serve a teacher's `export-usb` folder at `/apps/` on `:8765` (LAN, private addresses only, read-only static
  files; not on the phone network), and open that port in the hub's firewall for the school network.

## Requests (`requests/`)

One system for what a child asks for: **more time now** (15, 30 or 60 minutes), **an app** from Khoj Apps, **a blocked
website** (only the domain, and only after the child chooses to share it) and **extra time on a day** (15 to 240 minutes,
today to 14 days ahead, with an optional reason of up to 80 characters the child types). It replaces the separate
"Ask for more time", "Ask guardian" and "ask to unblock" pieces: the store, the time-over screen, the 5-minute warning and
the blocked-site screen all ask through it. `requests/README.md` has the overview.

**Parts.** On the computer, `khoj-requests.service` (root, sandboxed, `127.0.0.1:8748` from `khoj-requests.socket`, exits when idle with nothing pending, state in `/var/lib/khoj-requests`)
takes the asks, sends them to the right dashboard, long-polls for the answer and carries it out. On the servers, the Go
package `github.com/roshanasingh4/khoj-os/requests` holds the model, routing, limits, expiry, automatic answers, the audit
log, both APIs and the approver pages; `dashboard/` mounts it (`dashboard/internal/requestsint`), and `school/` mounts the
same package. The pages on the computer are `/requests/` (My requests) and `/requests/rq.js` (the Ask pieces).

**Model.** `Request`: `{ "id", "kind": "more_time"|"app_install"|"site"|"extra_hours", "minutes"?, "app"?, "app_name"?,
"app_tags"?, "domain"?, "date"?, "reason"?, "profile"?, "context": { "ownership", "school_hours", "exam" }, "state":
"pending"|"approved"|"denied"|"expired"|"cancelled", "approver": "parent"|"teacher"|"school_admin", "created_at",
"expires_at", "decided_at"?, "decided_by"?: { "role", "name"?, "via": "dashboard"|"school"|"push"|"rule"|"computer",
"rule"? }, "applied"?: "done"|"failed"|"waiting"|"store"|"policy"|"unused", "apply_error"? }`. `id` is the computer's
(8 to 64 of `A-Za-z0-9_-`); the server also has `key`, `device_id` and `version`. `app_name` and `app_tags` come from the
store catalog in the image (`store/catalog.json`; `learning` when a category is khoj, maths, science, languages or
coding), never from the screen. `domain` is a host name only (lower-case, without `www.`; no IP addresses, paths or
queries).

**Routing** (the server's knowledge of the computer wins over what the computer says):

| Ownership | More time, extra hours | App install | Site |
|---|---|---|---|
| `family` | parent | parent | parent |
| `school_lab` | teacher (lab in-charge) | school_admin | teacher |
| `school_issued`, school hours | teacher | school_admin | teacher |
| `school_issued`, otherwise | parent | school_admin | teacher |

Exam mode on either side (the policy's `exam_mode`, `school.exam`, `policy_context: "exam"`) refuses every request with
`409 exam_mode`. A school admin may answer a teacher's request (the child then sees "your school"); a teacher never
answers an install; nobody answers across family and school.

**Safeguards.** Per computer and kind: more time 3 an hour (expires after 15 minutes), sites 5 (1 hour), apps 5 (24 hours),
extra hours 3 (24 hours, and at the end of its day at the latest); `429 rate_limited` with `retry_after` (and
`Retry-After`). The same open request asked again is the same request. Automatic answers (rules) per family group
(`group:<id>`) or school: `approve` rules must be narrow (time up to `max_minutes`, apps with `app_tags`, sites with
`domains`), optionally on `days` and between `from` and `to`; `deny` rules may be broad ("never during exam week"). A
deny rule always wins; at most 20 rules a scope; parents and school admins edit them, teachers don't. Every request,
answer, refusal, expiry, carry-out and rule change goes to the audit log approvers see.

**Device API** (`127.0.0.1:8748`; also under khoj-web's `/api/requests/`, both prefixes work; loopback `Host` only
(`421`), a browser `Origin` must be khoj-web's (`403`), writes must be JSON (`415`), unknown fields are refused):
- `GET /v1/requests[?kind=]` → `{ "requests": [Request], "can_ask": { kind: { "allowed", "approver"? , "reason"? } },
  "policy_available", "context"?, "linked"?: { "dashboard", "school" } }`; on a lab computer only the signed-in student's.
- `POST /v1/requests` `{ "kind", "minutes"?, "app"?, "domain"?, "date"?, "reason"? }` → `201 Request` (`200` for the open
  one). The store's body (`"name"`, `"from"`) is accepted; the name is taken from the catalog. `400 bad_app` for an app
  not in the catalog.
- `GET /v1/requests/{id}` → `Request` (flat: `id`, `state`, ...; what the store polls). `404` for an unknown id.
- `POST /v1/requests/{id}/cancel` `{}`; `POST /v1/requests/{id}/decide` `{ "decision": "approve"|"deny", "pin" }` (a
  grown-up at the computer: the PIN goes to khoj-policyd's `POST /v1/pin/check`; its errors, `pin_wrong` with
  `attempts_left` or `rate_limited`, pass through; `403 not_your_decision` when that PIN's role may not answer, for
  example the lab in-charge's PIN for an install); `POST /v1/requests/{id}/applied` `{ "result": "done"|"failed",
  "error"? }` (the store, after an approved install).

**Carrying out.** Approved more time: `POST /v1/extend` on khoj-policyd's admin socket (no PIN: the approver decided;
the 240-minute daily cap still holds and is reported as `apply_error: "extend_limit"`). Extra hours: kept for their day
and given with `/v1/extend` once that day's time runs out (`blocked_reason` `daily_limit` or `run_hours`), `unused` if
the day ends first. An app: the store installs it (`applied: "store"`); on a linked computer the dashboard adds it to
`allowed_apps`, on an unlinked one khoj-requests does through the admin socket. A site: on a linked computer the
dashboard takes it out of `blocked_sites` (and its `www.` host; adds both to `allowed_sites` when `allowed_sites_only`),
on an unlinked one khoj-requests does the same locally. The safety blocklists (adult, malware, phishing, gambling) are
never changed, and the blocked-site screen offers Ask only for sites the policy blocks. Each outcome is also written as
a system notice (`/run/khoj-notify/request-<id>.json`, English and Hindi); My requests shows it in every language.

**Server API** (mounted by each dashboard; JSON, `16 KiB` bodies, unknown fields refused):
- Device (`Authorization: Bearer <device_token>`; parent dashboard `/api/devices/requests`, school
  `/api/school/v1/devices/requests`): `POST {prefix}` `Ask` → `201 { "request", "server_time" }`; `POST {prefix}/poll`
  `{ "wait": 0..25, "ids"?, "versions"?: { id: version } }` → `{ "requests": [Request] }` as soon as one differs;
  `POST {prefix}/{id}/cancel`, `/{id}/applied` `{ "result", "error"? }`, `/{id}/decided` `{ "state", "role", "at" }`
  (decided on the computer while offline). Another computer's id is `404`.
- Approvers (session cookie plus `X-CSRF-Token` for writes, under `/api/requests/v1`): `GET /inbox[?state=]`,
  `POST /{key}/decide` `{ "decision" }` (`404` for a computer the account may not see, `403 not_your_decision`,
  `409 expired|already_decided`), `GET|PUT /rules?scope=`, `GET /audit[?device=]`, `PUT /name` `{ "name" }` (what the
  children see, "Approved by Mummy"; up to 24 characters), and `POST /actions` `{ "token" }` without a session for push
  quick actions (one-time, HMAC-signed, per approver and request, until the request expires).
- Pages: `/requests` (inbox, approve and "not now", recent answers, the name), `/requests/rules` (automatic answers),
  `/requests/audit` (history). Plain forms, no inline script or style, the dashboard's CSP; token-driven CSS until the
  dashboard's redesign picks a direction.

**Asked of other components:**
- **policyd:** `GET /v1/link/credentials` on the admin socket (`{ "dashboard"?: { "url", "token" }, "school"?: { ... } }`);
  until then khoj-requests reads `state.json` and `device-token` (read-only) for the parent dashboard. `POST /v1/pin/check`
  answering `200 { "role": "parent"|"lab_incharge"|"school_admin" }` once roles exist (204 counts as the guardian PIN).
- **web/:** khoj-web proxies `/api/requests/*` to `127.0.0.1:8748` and serves `/usr/share/khoj-os/requests/www/` at
  `/requests/` (done). The 5-minute warning toast has "Ask for more time" (`/requests/#more`) and the time-over screen
  the 15/30/60 choices (done).
- **store/:** asks through `POST /v1/requests` and polls `GET /v1/requests/{id}` (as its section says; the default
  `-requests` address is right); reporting `POST /v1/requests/{id}/applied` after an install is welcome.
- **school/:** mount the package with `DevicePrefix: "/api/school/v1/devices/requests"`, `Via: ViaSchool`, `Ownership`
  and `SchoolHours` from enrolment and the timetable, `Exam` from the exam switch, `RuleScopes` `school:<id>`, actors
  with `teacher` or `school_admin` roles.
- **notifications:** implement `requests.Notifier` (`RequestCreated` carries per-approver Approve and Deny tokens for
  `POST /api/requests/v1/actions`); the computer's "Ask for more time" is a `more_time` request.
- **remote commands:** the dashboard's `add_time` command stays the guardian's own action; an approved request is carried
  out on the computer and is never sent as a command too, so time is never given twice.

## Screen reader (`a11y/`)

Orca 48 (Debian trixie) with speech-dispatcher and eSpeak NG, in English and Hindi. Design and limits:
`a11y/README.md`.

- **Keys.** **Ctrl+Alt+N** starts the screen reader (or restarts it, as in NVDA); **Super+Alt+S** turns it on or off.
  Both say "Screen reader on" / "स्क्रीन रीडर चालू" or "Screen reader off" / "स्क्रीन रीडर बंद", in the UI language
  first. The Orca key is **Insert** (twice quickly for a normal Insert). The key list, English and Hindi, is
  `/usr/share/khoj-os/a11y/www/keys/index.html`.
- **Commands.** `/usr/lib/khoj-os/a11y/khoj-screen-reader on|off|toggle|status`, run as the session's user. `status`
  prints `{ "enabled": bool, "running": bool, "available": bool, "keyboard_monitor": bool, "keys": {...} }`.
  `keyboard_monitor` is false when the compositor has no KeyboardMonitor (Cage), so Orca's own commands won't work.
  The choice is kept per user in `~/.config/khoj/screen-reader.json`; Orca's settings in `~/.local/share/orca/`
  (seeded from `/usr/share/khoj-os/a11y/orca/user-settings.conf`, the Hindi profile first when the UI is Hindi).
- **At login** (`khoj-screen-reader-session.service`, a user unit wanted by `default.target`, in every session): it
  waits for the Wayland socket, then starts Orca if the user left it on. While khoj-policyd's `/v1/state` says
  `onboarded: false` it says, in English and Hindi, "To turn on the screen reader, press Control, Alt and N together."
- **Switch API, `http://127.0.0.1:8751/v1/screen-reader`** (`khoj-a11y-ctl.socket`, started on the first request).
  `GET` returns the `status` JSON above; `POST` with `{ "enabled": bool }` turns it on or off and returns the new
  status (`503 { "error": "unavailable" }` if Orca could not start). `Host` must be loopback (else `421 forbidden_host`);
  an `Origin`, if sent, must be `http://127.0.0.1:8730` or `http://localhost:8730` (else `403 forbidden_origin`);
  writes must be `Content-Type: application/json` (else `415`). Bad bodies get `400 { "error": "invalid" }`.
- **labwc.** `a11y/` installs labwc from its own offline repository: trixie's source rebuilt with the
  KeyboardMonitor (`labwc_<version>+khoj1`). The version is higher than trixie's, so `desktop/`'s apt install of
  `labwc` keeps it, in either hook order. On the session bus it owns `org.freedesktop.a11y.Manager`; only the owner
  of `org.gnome.Orca.KeyboardMonitor` may use it. `LABWC_A11Y_KEYBOARD_MONITOR=0` turns it off.
- **Packages** (offline, like `lang/`): `a11y/packages.txt` (labwc, orca, at-spi2-core, speech-dispatcher,
  speech-dispatcher-espeak-ng, espeak-ng-data, python3-speechd, ...). eSpeak NG is Orca's voice: it starts
  speaking at once, even on 2-core PCs. `lang/`'s `khoj-piper` speech-dispatcher module can be chosen in Orca's
  settings for reading long text.
- **Session switches.** `/usr/share/glib-2.0/schemas/90_khoj-a11y.gschema.override` turns on
  `org.gnome.desktop.interface toolkit-accessibility`.
- **Asked of `desktop/`:**
  - Add the two `<keybind>`s in `/usr/share/khoj-os/a11y/labwc-keybinds.xml` to `rc.xml` (`allowWhenLocked="yes"`,
    so they also work on the lock screen).
  - Start labwc and the apps with the variables in `/usr/share/khoj-os/a11y/session.env` (`ACCESSIBILITY_ENABLED=1`
    and the Qt switches; `KEY=value` lines), for example from `desktop/labwc/environment`.
  - Start every Chromium window with the flags in `/usr/share/khoj-os/a11y/browser-flags`
    (`--force-renderer-accessibility`), when that file exists.
  - A "Screen reader" / "स्क्रीन रीडर" toggle in `khoj-shell`'s quick settings, using `khoj-screen-reader status`
    and `on`/`off` (or the switch API). Grey it out when `available` is false.
  - Labelled widgets in `khoj-shell` (GTK 4 reads them to Orca over at-spi).
- **Asked of `recipes/` (`khoj-session`, the kiosk):** the same browser flags and `ACCESSIBILITY_ENABLED=1`.
- **Asked of `web/`:**
  - Proxy `/api/a11y/*` to `http://127.0.0.1:8751/*` (the CSP keeps pages from calling 8751 directly). The kiosk has
    no compositor key bindings, so `khoj-os.js` should catch Ctrl+Alt+N (turn on) and Super+Alt+S (toggle) on every
    page, the setup screen first, and `POST /api/a11y/v1/screen-reader`. Add the same toggle to the system bar's
    quick settings.
  - Serve `/usr/share/khoj-os/a11y/www/` at `/a11y/` (the key list is `/a11y/keys/`).
- **Asked of `policyd/` and `safety/`:** keep `AccessibilityImageLabelsEnabled` false (it sends images to Google), and
  never block Insert, Ctrl+Alt+N or Super+Alt+S in the browser's key handling.

## On-screen keyboard (`osk/`)

`khoj-osk`, one GTK 4 process with a wlr-layer-shell surface docked at the bottom (or top) of the screen, above the
taskbar, with an exclusive zone: maximized windows are made smaller, so it never covers the field being typed in. It
never takes keyboard focus. Design, layouts and limits: `osk/README.md`.

- **Typing path.** Text goes into the focused field through Fcitx5 (`lang/`), with the `khojosk` module
  (`/usr/lib/<multiarch>/fcitx5/libkhojosk.so`, `/usr/share/fcitx5/addon/khojosk.conf`, loaded with Fcitx5's
  `dbus` module) on the session bus: name `in.khoj.Osk`, object `/in/khoj/Osk`, interface `in.khoj.Osk1`.
  - `Commit(s text) -> b`: commits to the focused input context (false: no focused field).
  - `Key(s keysym name) -> b`: `BackSpace` deletes one character before the cursor through the surrounding text;
    other keys (and BackSpace without surrounding text, or with a phonetic word in progress) go to the field through
    Fcitx5's own virtual keyboard or its engine.
  - `SetInputMethod(s name) -> b`, `CurrentInputMethod() -> s`, `Focus() -> u`, `GrabSwitchKeys(as keys)`: while
    switch scanning is on, Fcitx5 keeps those keys (Fcitx5 key names, `space`, `Return`) from the field and sends
    `SwitchPressed(s key)` instead.
  - Signals: `FocusChanged(u flags)` (bit 0 a field has focus, 1 password, 2 email, 3 URL, 4 number, 5 the field
    reports surrounding text, 6 the app asked for no on-screen keyboard), `InputMethodChanged(s name)`,
    `SwitchPressed(s key)`.
  Without Fcitx5, khoj-osk types through its own `zwp_virtual_keyboard_v1`.
- **Shows itself** when a field gets focus if `auto_show` is `always`, or `touch` (the default) and the seat has a touch
  screen; it hides 0.4 s after focus leaves, unless the student opened it. Email and web address fields get English
  letters while they have focus; number fields open on the numbers page.
- **Control:** `khoj-osk --cmd <command>` over `$XDG_RUNTIME_DIR/khoj-osk.sock` (one line in, one line out):
  `show`, `hide`, `toggle`, `settings`, `picker`, `lang:<code>` (the UI language; the keyboard switches to that
  language's layout), `layout:<id>` (`en`, `<code>-easy`, `<code>-inscript`), `set:<key>=<value>`, `select` and `next`
  (the scanning switches), `press:<key id>`, `state` and `geometry` (JSON), `reload`. Errors start with `error`.
- **State file** `$XDG_RUNTIME_DIR/khoj-osk.state`: `visible=0|1`, `auto=0|1`, `layout=<id>`, `language=<code>`. When
  it changes khoj-osk runs `khoj-shell --cmd osk`.
- **Settings** `~/.config/khoj-osk/settings.ini`, group `[osk]`: `auto_show` (`touch` `always` `never`), `key_size`
  (48-96 px), `theme` (`auto` follows `~/.config/khoj-desktop/settings.ini` and high contrast from
  `/api/system/a11y`; `light` `dark` `contrast`), `mode` (`touch` `dwell` `scan`), `dwell_ms`, `scan` (`one` `two`),
  `scan_ms`, `switch_keys`, `sound`, `haptic`, `number_row`, `native_digits`, `position` (`bottom` `top`), `layout`,
  `prev_layout`, `styles` (`hi=inscript,...`).
- **Language.** At start, `language` from khoj-policyd's `/v1/state`; then `lang:<code>` from the shell. The layout's
  input method follows: `en` selects `keyboard-us`, `<code>-easy` the GoVarnam method `<code>`, `<code>-inscript`
  `keyboard-in` and its variants (`lang/ime/fcitx5/profile`); when the student changes the input method, the layout
  follows.
- **Screen reader.** Every key is a labelled button (the character, with its Unicode name as description), and
  presses are announced; in password fields only "key".
- **Asked of `desktop/` (done):** start `/usr/lib/khoj-os/osk/khoj-osk-autostart` from `khoj-desktop-autostart`; a
  taskbar button (`khoj-osk --cmd toggle`, lit while it is open) and a quick-settings tile (opens by itself on/off;
  the arrow opens the keyboard's settings), icon `osk` from `desktop.d/icons/`; `khoj-shell --cmd osk` reloads the
  state file; `shell_set_lang` sends `lang:<code>`.
- **Asked of `core-apps/` (done):** Settings, Accessibility: "Screen keyboard opens by itself" and a button to the
  keyboard's own settings.

## Core apps and Settings (`core-apps/`)

The everyday apps are Debian trixie's GNOME/GTK 4 apps, restyled; only Khoj Settings is built here. They are installed
offline with apt from the prebuild's local repository (`core-apps/packages.txt`, no Recommends: no network shares, no
online accounts, no stores or streaming plugins, no xdg-desktop-portal).

| Khoj name | Package | Window `app_id` |
|---|---|---|
| Files | nautilus | `org.gnome.Nautilus` |
| Calculator | gnome-calculator | `org.gnome.Calculator` |
| Notes | gnome-text-editor | `org.gnome.TextEditor` |
| Documents | papers | `org.gnome.Papers` |
| Photos | loupe | `org.gnome.Loupe` |
| Camera | gnome-snapshot | `org.gnome.Snapshot` |
| Music | amberol | `io.bassi.Amberol` |
| Videos | showtime, through `/usr/lib/khoj-os/core-apps/khoj-videos` | `org.gnome.Showtime` |
| Screenshot | grim, slurp (`khoj-screenshot`) | none |
| Settings | khoj-settings | `in.khoj.Settings` |

- **Names.** Plain names in the eight languages: `/usr/share/applications/<app id>.desktop` is replaced (Debian's is
  kept aside with `dpkg-divert --rename`), and the shell entries are `desktop.d/apps/50-core-apps.json`. Its `settings`
  entry replaces the desktop's (the guardian page) with `khoj-settings`.
- **Look.** `/usr/share/khoj-os/core-apps/gtk-4.0/gtk.css`, generated from the shared tokens, is linked as
  `~/.config/gtk-4.0/gtk.css` by the session hook (a student's own file is left alone). It sets the colours that are
  right in light and dark alike (Khoj Neel accent, danger red), radii and type; libadwaita keeps its own neutrals, so
  apps follow light and dark live (GTK 4.18 cannot pick a colour by theme in one stylesheet). Khoj Settings also
  loads `khoj-light.css` or `khoj-dark.css` (the full palette, `--k-*` included) and swaps them with the theme.
  The icon theme, fonts and text size reach the apps through the shell's Settings portal. GSettings defaults
  (`90_khoj-core-apps.gschema.override`): Noto fonts, the `Khoj` icon theme (`/usr/share/icons/Khoj`, inherits
  Adwaita), `org.gnome.desktop.lockdown disable-command-line`, no autorun, no recent files, Calculator without
  exchange-rate downloads.
- **Saved files.** Camera saves to `~/Pictures/Camera`, screenshots go to `~/Pictures/Screenshots`; the session hook
  makes the usual home folders.
- **Video decoding.** `khoj-videos` ranks GStreamer's `va` decoders first (VA-API with `hardware/`'s drivers:
  `i965-va-driver` for old Intel GPUs, `intel-media-va-driver`, `mesa-va-drivers`); `KHOJ_VA_DRIVER` sets
  `LIBVA_DRIVER_NAME`. Software decoding (`gstreamer1.0-libav`) is the fallback.
- **Settings.** `khoj-settings [--page=network|display|sound|language|access|updates|family|profiles|about] [--lang=<code>]`
  (also `wifi`, `bluetooth`, `school`, `typing`); `khoj-shell --cmd settings:<page>` opens it. It keeps no state of its
  own: khoj-web (`/api/system/status`, `wifi`, `wifi/connect`, `volume`, `power`), policyd (`/v1/state`, `/v1/pin/check`,
  `PUT /v1/policy`, `POST /v1/extend`, `POST /v1/pin`, `/v1/update`), khoj-profiles (`/v1/profiles`,
  `POST /v1/session/end`), a11y/'s `127.0.0.1:8751/v1/screen-reader`, the shell commands above, BlueZ on the system bus
  (adapter power, discovery, `Pair`, `Connect`, `Disconnect`, `RemoveDevice`; no pairing agent yet, so only "just
  works" devices pair), logind `SetBrightness`, `fcitx5-remote` and GSettings. The guardian PIN is kept in memory for 5
  minutes, never on disk. The family page is Parental controls in home mode (behind the PIN; read-only while `linked`)
  and School in school mode (read-only). Catalogs: `core-apps/settings/i18n/<locale>.json` (every key in en and hi).
- **Beta programme.** With `beta/` installed (`/usr/lib/khoj-os/beta/khoj-beta-open`), Software updates has two more
  rows: *Update details* (`http://127.0.0.1:8756/updates/`, the hidden app `beta-updates`) and *Send feedback*
  (`/feedback/`, the app `feedback` in Start, from `50-core-apps.json`, only when beta/ is installed). Print Screen
  (`desktop/labwc/rc.xml`) runs `khoj-screenshot --full`, which saves a PNG to `~/Pictures/Screenshots/` (Super+Shift+S:
  an area), as Send feedback asks.
- **Update now.** "Check for updates" calls `POST /v1/update/check` on policyd and nothing else (no D-Bus, no polkit
  rule: policyd keeps the pause and the one-minute limit). `202` shows "Checking for updates…" until `checked_at`
  changes or khoj-update moves on; `409 updates_paused` says "Updates are paused", `429 rate_limited` "You just
  checked. Try again in a minute.", and `503 update_unavailable` (or no answer) "Can't check right now. Try again
  later.". The page says "Last checked 20 minutes ago" from `GET /v1/update`'s `checked_at` ("Not checked yet" while
  it is null).
- **On-screen keyboard.** On a screen up to 1366x768 (or narrower or shorter) the window opens maximized and can be
  200 px tall, so the keyboard's exclusive zone makes it shorter; once the size settles, the focused text field is scrolled into view in
  its nearest scrolled window (pages, and the Wi-Fi password and PIN dialogs), as `desktop/shell/panel.c` does.
  core-apps.yml checks every text field at 1024x600 and 1366x768 with 330 px kept for the keyboard. The other core
  apps are Debian's and keep their own window sizes.
- **App actions** (`org.gtk.Actions` on the session bus at `/in/khoj/Settings`): `check-updates` opens Software
  updates and checks; `focus` (a string) opens and focuses a field: `wifi-password:<ssid>`, `pin-dialog`, `new-pin`,
  `pin` (the PIN card) or `typing-try`.

**Asked of `policyd/`:**
- Know the core apps' policy ids. Today they start as `khoj-browser` (always allowed). Proposed: `khoj-files`,
  `khoj-camera`, `khoj-media`, `khoj-settings`; once policyd has them, `50-core-apps.json` switches.
- Exam mode turns the camera off: refuse `khoj-camera` in `/v1/apps/allowed` with `exam_mode`, and take the student's
  access to `/dev/video*` away while `exam_mode` is true (a udev rule or ACL), so no app can use it. Until then the shell
  refuses Camera and closes it when exam mode starts (`exam_off`).
- ~~`POST /v1/update/check` (no PIN, `202`): start `khoj-update.service`. And `GET`/`PUT /v1/update` as asked in "OS updates".~~
  Done in `policyd/`: `POST /v1/update/check` with `{}` answers `202 { "started": true }` after
  `systemctl start --no-block khoj-update.service`; `409 updates_paused` while the policy pauses updates, `429
  rate_limited` (with `retry_after`) within a minute of the last check, `503 update_unavailable` when systemd
  refuses. No PIN: a check installs only what the channel the guardian chose already offers.

**Asked of `web/`:** `PUT /api/system/a11y` (`{ "contrast", "large" }`), as asked in "Reading layer"; the shell already
sends it. Done in `web/`: see "Reading layer".

**Asked of `recipes/`:** mount `/var/home` with `noexec`, so a file a student downloads cannot be run from Files.

## OS updates (`updates/`)

See `updates/README.md`. What other components can rely on, and what they are asked to do:

- **From `release.yml`** ("Releases and licences"): `updates.yml` takes `mode`, `channel`, `image_tag`, `version`
  (the image's `IMAGE_VERSION`, used as the signed commit's `version`; without it `publish.sh` reads `IMAGE_VERSION`
  from the image's `/usr/lib/os-release`, else `YYYY.MM.DD.<run>`), `percent`, `halt` and `force`. `publish.sh` checks
  the image with `sha256sum -c --ignore-missing SHA256SUMS` and fails if `SHA256SUMS` has no line for the image. The
  first update channel stays **`canary`**: release channel `dev` (`KHOJ_CHANNEL=dev`) maps to it, and `publish.sh` also
  takes `dev` as `canary`. `v0.0.1-dev` is published to `canary` only (`publish.sh` refuses other channels).
  `mode=promote` runs `release/ci/promote-gate.sh <from> <version> <force>` first (with `vars.KHOJ_HEALTH_URL`) and
  stops when it fails.
- **Channels:** `canary`, `beta`, `stable`: OSTree refs `khoj-os/amd64/<channel>` in collection
  `io.github.roshanasingh4.KhojOS`, remote `khoj` in the system repo. Each image is signed once onto `canary`, bound to all
  three refs; promotion moves `beta` or `stable` to that same signed commit. Commit metadata: `version`
  (`YYYY.MM.DD.<run>`). Defaults: family PCs and school PCs follow `stable`; a school chooses per lab on the dashboard;
  beta testers opt in on the Settings page. Switching to a slower channel never installs an older version: the computer
  waits until that channel passes the version it runs.
- **Sources, in order:** USB sticks (`<stick>/.ostree/repo`, made with `ostree create-usb`; optional
  `<stick>/khoj-update/flatpaks.list` for Flatpak sideloading, installed only when the policy has `install_allowed`), LAN
  mirrors (`/etc/khoj-update/mirrors`, one URL per line; then `http://<default gateway>:8750/khoj-update/repo` and the same
  on the linked dashboard's host), the internet (`https://roshanasingh4.github.io/khoj-os/repo`, static deltas only).
- **When:** every 6 hours with up to 1 hour of random delay, at idle CPU and disk priority. Nothing while the policy has
  `updates_paused`. The internet is skipped while NetworkManager reports the connection as metered (`Metered` 1 or 3), and
  outside 22:00 to 06:00 local time when the policy has `update_night_only`.
- **USB sticks:** khoj-update mounts a stick read-only at `/run/khoj-update/usb/<dev>` (or reads an existing mount of
  it, never mounting it twice) and unmounts it as soon as it has looked at it: right away for a stick with no update or
  app repo, after the pull and the app updates for one with. It also unmounts on any exit, `systemctl stop
  khoj-update-usb@<dev>` included, and the unit's `ExecStopPost` releases a mount a killed run left (only while no
  other khoj-update holds the lock). It never mounts a stick read-write.
- **Nothing resident at idle** (docs/review-notes.md): `khoj-update-boot.service` exits once the boot is confirmed
  (the session, `khoj-kiosk`, `khoj-desktop` or `khoj-desktop-setup`, and the browser of `student` or of the
  sign-in screen's `khoj-greeter` up for 20 s). A boot that is not
  a trial waits at most `BOOT_CONFIRM_SECONDS` and exits, and the next check confirms it; a trial boot still waits
  and restarts. `khoj-update-idle.service` (the input-idle watch) is not enabled: khoj-update starts it when it stages
  a version (and at boot while the default is not the booted version), marking `/run/khoj-update/staged`, and it exits
  when that is gone. `khoj-update-apply.service` runs from its 5-minute calendar timer only while that file exists.
  On hubs, `khoj-update-serve.service` stays up with `khoj-hub.service`, as below.
- **Staged rollout and kill switch:** the signed commit on `khoj-os/amd64/rollout` holds `/rollout.conf`, one line per
  channel, `<channel> <commit> <percent 0-100> <halted 0|1>`. A computer takes `<commit>` from a LAN mirror or the internet
  only if `sha256(<machine-id><commit>)`'s first 8 hex digits mod 100 are below `<percent>`; nothing from that channel while
  `<halted>` is 1. Rollout commits older than the one a computer has are refused. Sticks ignore the percent.
- **LAN mirror on a hub:** `khoj-update-serve.service` (off by default) serves `/var/lib/khoj-update/mirror` read-only on
  **TCP 8750 on all interfaces**, an exception to "127.0.0.1 only": it hands out signed, public files and nothing else.
  `khoj-update-mirror.timer` keeps it up to date (the hub's own channel and the rollout). In hub mode,
  `khoj-hub.service` wants `khoj-update-serve.service`, `khoj-update-mirror.timer` and a first
  `khoj-update-mirror.service` run (the server and the timer are `PartOf=khoj-hub.service`, so they stop with it),
  and the hub firewall (`inet khoj_hub`) accepts TCP 8750 only off the phone network (`iifname != <hotspot>`), like
  8761, 8762 and 8765. The same server serves
  `http://<hub>:8750/khoj-voices/` from `/var/lib/khoj-update/voices/khoj-voices/`, which `khoj-update mirror-sync`
  refreshes with `khoj-tts export-voices` (replaced in one rename, only when `SHA256SUMS` changed); no folder listings.
  `khoj-update-stick` also puts `khoj-voices/` on update sticks (`--voices DIR`; by default exported from the computer
  making the stick when it has khoj-tts; `--no-voices` to leave out), checked against its `SHA256SUMS`.
- **Bootloader:** khoj-update sets `sysroot.bootloader=none` in `/ostree/repo/config`, so OSTree never runs grub-mkconfig.
  `/usr/lib/khoj-os/updates/khoj-grub-cfg` rewrites `/boot/grub/grub.cfg` after every deploy (and from
  `khoj-update-grub.path` when `/boot/loader` changes) and at every boot. It keeps the header that
  `scripts/install-bootloader.sh` writes (everything before the first `menuentry`), writes the entries in the same form
  (`linux /boot<path> <options>`, newest first), and adds a boot-counting block between `# >>> khoj-update` and
  `# <<< khoj-update`. If `install-bootloader.sh` changes its header, nothing here needs to change; if it changes the entry
  form, change `khoj-grub-cfg` too. `install-bootloader.sh` may call `khoj-grub-cfg --boot "$M/boot"` instead of its loop.
- **32-bit UEFI (Atom laptops), for `secureboot/` and the installer:** `updates/` needs no change. It runs
  `install-esp.sh` after each confirmed boot, so whatever that script writes (for example `EFI/BOOT/BOOTIA32.EFI`,
  the ia32 shim, and `grubia32.efi` from `grub-efi-ia32-signed`, next to the x64 files) is kept current on every
  computer, with firmware variables read-only. The updates CI test checks the ESP after updating; it will also require
  `BOOTIA32.EFI` once the deployment carries `/usr/lib/khoj-os/secureboot/shimia32.efi`.
- **Boot files (ESP and GRUB theme):** after each new version's boot is confirmed (never before: these have no A/B
  copy, so a version that might still be rolled back must not touch them), `khoj-update boot` brings them up to the
  running version, once per version (`khoj-update boot-files` by hand):
  - ESP: `/usr/lib/khoj-os/secureboot/install-esp.sh / <scratch>` writes into a scratch folder in a private mount
    namespace where `/sys/firmware/efi/efivars` is read-only (the update path cannot write firmware variables). Only
    changed files are copied to the ESP (found by partition type on the root disk), each as `<name>.khoj-new`, flushed,
    compared with the scratch copy and renamed, `BOOTX64.EFI`/`BOOTIA32.EFI` last. `fbx64.efi`, `fbia32.efi` and
    `BOOTX64.CSV` are removed.
  - Theme: `/usr/share/grub/themes/khoj` and `/usr/share/khoj-os/branding/grub-theme.cfg` are copied (flushed, then
    renamed) to `/boot/grub/themes/khoj/` (with `grub-theme.cfg` inside). `khoj-grub-cfg` then puts that file's lines
    in a `# >>> khoj-update theme` block after the header and drops the header's own theme lines (`loadfont`, an
    `if ... loadfont ...` line, `set theme=`, `insmod gfxterm`, `insmod png`, `terminal_output gfxterm`,
    `set gfxmode=`, `set menu_color_*`).
  - Fonts under Secure Boot: Debian's signed GRUB refuses `.pf2` fonts from disk as it refuses modules
    ("prohibited by secure boot policy"), and sets `lockdown=y` (and `shim_lock=y`). `grub-theme.cfg` therefore loads the theme's fonts
    in one line, `if [ "$lockdown" != "y" -a "$shim_lock" != "y" ]; then loadfont ...; fi`; with Secure Boot on, the menu and its English
    hints use GRUB's built-in font. `secureboot/ci/boot-test-sb.sh` fails on any "prohibited" line, and passes on
    `khoj-os: kiosk starting` or `khoj-os: setup starting` (the first-boot setup), as `scripts/boot-test.sh` does.
  - The old files stay in `EFI/khoj-previous/` and `/boot/grub/themes/khoj.previous/` until the next boot is
    confirmed; `khoj-update boot-files --restore` puts them back.
  - `secureboot/install-into-rootfs.sh` installs `install-esp.sh` at `/usr/lib/khoj-os/secureboot/install-esp.sh`.
    Keep its `<deployment> <esp>` arguments and that it writes nothing but files under `<esp>/EFI` (it may be given an
    empty folder). **Asked of `branding/`:** keep `grub-theme.cfg` to plain
    commands that are safe to run twice.
- **Esc window:** `khoj-grub-cfg` ends its block with `if [ "${timeout}" = "0" ]; then set timeout_style=hidden;
  set timeout=1; fi`, after the header (so after `grub-theme.cfg`): every boot waits 1 second in which Esc, F4 or F8
  opens the menu, because many UEFI firmwares never report Shift.
- **Never a menu without a countdown** (school PCs start on their own): after the Esc window the block turns an
  empty timeout or `timeout=-1` into `timeout=10` with `timeout_style=menu`, and a header's held-Shift `timeout=-1` is
  rewritten to 10. With two or more versions it sets `fallback` to the other entry, so a version that cannot be loaded
  starts the other one. Only a key pressed at the menu stops the countdown (GRUB's own rule). `khoj_trial` counts
  down from any value 1 to 9.
- **A boot GRUB did not count:** khoj-update notes the `khoj_trial` it saw on each trial boot in
  `/var/lib/khoj-update/trial-seen` (`<boot id> <commit> <count>`, synced at once). When a later boot of the same
  version sees the same count, GRUB could not write grubenv (seen on BIOS after a power cut in the middle of a trial
  boot), and khoj-update counts that boot itself, so a version that never confirms still falls back to the previous
  one. Test builds set `GRUB_DEBUG=1`, which makes grub.cfg echo what GRUB read and wrote.
- **One grub.cfg writer at a time:** every writer of `/boot/grub/grub.cfg` (khoj-update's `khoj-grub-cfg`, and
  khoj-lab's recovery block) takes `flock /run/khoj-grub.lock` and writes its own temporary file in `/boot/grub`
  (`khoj-grub-cfg` uses `mktemp .grub.cfg.XXXXXX`), then renames it. Two writers sharing `grub.cfg.khoj-new` made
  khoj-update log "could not rewrite grub.cfg" on every lab boot, and could leave a grub.cfg without its header (no
  timeout, so GRUB waited at the menu). A header that holds binary bytes or lost its `search ... --set root` line is
  replaced by the default header. **Request to lab/:** take the same lock in `grub_write` and `_grubenv`, and use a
  temporary name of your own. **Done in lab/:** `grub_write` and the grubenv writes hold the lock (fd 8, `flock -w
  120`; no write if it is not free in 2 minutes) from reading the file to the rename; `_boot-install` writes
  `mktemp .khoj-lab.XXXXXX` next to the target. lab never holds the lock while it runs `khoj-update grub`.
  The menu's two hint labels (`branding/grub/khoj/theme.txt`) use the menu's 16 px font in `#B5BDCB` (about 9:1 on
  `#0D1838`; they were 14 px `#8A93A5`), and the countdown reads "Starting in %d s". English only: GRUB draws PF2
  bitmap glyphs one at a time with no shaping, so Devanagari conjuncts and vowel signs would come out wrong.
- **Boot counting:** GRUB environment variable `khoj_trial` in `/boot/grub/grubenv` (only khoj-update and GRUB write it). A
  boot is good when `khoj-kiosk.service` or `khoj-desktop.service` is active and a `/opt/khoj/` process of `student` has run for 20 seconds. Staged
  deployments get the kernel arguments `panic=30` and `rd.emergency=reboot` if they are missing.
- **Restart policy:** a staged version starts at the next boot, after a restart or a shutdown. khoj-update restarts the
  computer itself only when the policy is not in exam mode and nobody has used an input device for 20 minutes, or
  `now_allowed` is false, or a guardian approved (`khoj-update approve-reboot`, root only). It reads
  `khoj-policyd ctl GET /v1/state`.
- **Status:** `/run/khoj-update/status.json` (world-readable) is
  `{ "state": "idle"|"paused"|"checking"|"downloading"|"staging"|"staged"|"rebooting"|"booting"|"rolled_back"|"error",
  "message": string|null, "updated_at": RFC3339, "booted": string, "booted_version": string|null, "staged": string|null,
  "staged_version": string|null, "source": "usb"|"lan"|"internet"|null, "reboot_approved": bool,
  "channel": "canary"|"beta"|"stable", "paused": bool, "checked_at": RFC3339|null, "check_result":
  "up_to_date"|"staged"|"no_source"|"metered"|"paused"|"error"|null }`; `khoj-update status` prints it. The channel is the policy's
  `update_channel` (or `stable`).
- **Boot log:** `/var/lib/khoj-update/boot-log` (0644, the last 400 lines), one line per event:
  `<RFC3339> <boot|good|trial|rollback> <version> <channel>`. `boot`: a boot started; `trial`: a boot of a new version
  on trial; `good`: the boot was confirmed; `rollback`: the version given failed and was removed. `<version>` is the
  commit's `version`, which is the image's os-release `IMAGE_VERSION` when it has one.
- **Approving a restart:** `khoj-update-approve.service` (oneshot, `khoj-update approve-reboot`), started only by a
  caller that checked the guardian PIN (khoj-beta, through its polkit rule).
- **State:** `/var/lib/khoj-update/` (`bad-commits`, `staged-source`, `last-check-result`, `boot-log`, `esp-commit`, `mirror/`), `/run/khoj-update/` (`status.json`,
  `last-input`: only the time of the last input event, never what was typed).

**Policy fields for updates** (optional, added to the Policy above; set on the dashboard or locally behind the PIN):

```json
{ "update_channel": "stable", "updates_paused": false, "update_night_only": false }
```

`update_channel` is `"canary"`, `"beta"` or `"stable"` (default `"stable"`). `updates_paused` stops every update, including
sticks (default `false`). `update_night_only` limits internet downloads to 22:00 to 06:00 (default `false`).
**Switching the channel (device API).** `channel` is part of the device API so the Settings page and the dashboards can
switch it. **Asked of `policyd/`:**

- `GET /v1/update` on `127.0.0.1:8731` (no PIN): `{ "channel": "canary"|"beta"|"stable", "paused": bool, "night_only": bool,
  "status": <the contents of /run/khoj-update/status.json, or null> }`.
- `PUT /v1/update` with `{ "channel"?, "paused"?, "night_only"? }`: needs the guardian PIN session (as the other guardian
  settings), or arrives from the linked dashboard in the policy (a guardian, or a school admin for a lab). It sets
  `update_channel`, `updates_paused` and `update_night_only` in the policy. Unknown values are `400 invalid_update`.
- The student can never change these. The Settings page shows "Updates: Stable (recommended) / Beta / Canary" behind the
  PIN, with a note that moving to a slower channel waits until that channel catches up (no downgrade).
- policyd: done. `PUT /v1/update` takes `{ "guardian_pin", "channel"?, "paused"?, "night_only"? }` and answers like
  `GET`; in school mode the PIN is the school admin PIN (`admin_pin_hash` in `state.json`; the guardian PIN only while
  none is stored), at home the guardian PIN; no PIN on the admin socket. `"dev"` is read as `"canary"`; any other value
  or field is `400 invalid_update`; `409 linked` while linked (the dashboard sets them in the policy). The PIN rules and
  wrong-PIN waits are those of the guardian PIN. `status` is `null` when the file is missing or not a JSON object.
  Both also answer `"checked_at"` (RFC3339 in UTC) and `"check_result"` (one of status.json's values) from
  status.json, each `null` when missing or not valid, so Settings can say "Last checked 20 minutes ago: up to date".
  `POST /v1/update/check` is done (see "Core apps").

**Asked of `dashboard/`:** a per-lab (device group) `update_channel` for school admins, applied to every device in the lab
unless set on the device itself; guardians set it per device.

**Asked of `policyd/` (done):** keep these three fields and return them inside `policy` in `GET /v1/state` (khoj-update reads them
there); accept them in `PUT /v1/policy`. **Asked of `dashboard/`:** validate them in `PUT /api/devices/{id}/policy` (unknown
values are `400 invalid_policy`), and show them as "Updates: channel", "Pause updates" and "Download updates only at night"
for a guardian or an admin.

**Update status on the dashboard** (asked of `policyd/` and `dashboard/`):

- `POST /api/devices/update-status` (device, `Authorization: Bearer <device_token>`), sent by khoj-policyd when
  `status.json` changes, at most once every 15 minutes, and at least once a day. Body:
  `{ "schema": 1, "channel": "canary"|"beta"|"stable", "version": string|null, "commit": string, "state": <status.json state>,
  "staged_version": string|null, "updated_at": RFC3339 }`. Nothing else (no error text, no network details). Reply `204`; a
  `404` means the dashboard does not take it, and is not an error. At most 120 an hour.
- The dashboard shows each device's version, channel and update state ("up to date", "update ready, restarts when idle",
  "paused", "rolled back"), from the last report, with its time.
- **Done in `policyd/`:** khoj-policyd sends it with each poll when due (status.json changed and 15 minutes since the
  last one, or a day since), to the linked dashboard and, on a school computer, to the school
  (`POST /api/school/v1/devices/update-status`). `version` is `booted_version`, `commit` is `booted` (lower-case hex),
  `channel` is status.json's (else the policy's); values the dashboards would refuse are left out or `null`, and
  nothing is sent without a usable `status.json`. It also carries `"checked_at"` (status.json's, in UTC) when known, as
  the school takes it. A dashboard that answers `400` to it gets the report without `checked_at`, until khoj-policyd
  restarts. The dashboard (done) takes the optional `checked_at` (RFC3339 or `null`; a time ahead of
  its clock is taken as now; anything else is still refused) and the child's page says "Last checked: …" / "आखिरी जाँच: …"
  instead of the last report's time.

### Signing (shared by `updates/` and `release/`)

- **One GPG key** signs the OS: the OSTree commits, the rollout commits and the summary (`updates/`), and the image
  checksums (`release/`, for example `gpg --armor --detach-sign SHA256SUMS`). Ed25519, no expiry, no passphrase (CI signs
  unattended), the user ID `Khoj OS updates`.
- **Private key:** only in the Actions secret **`KHOJ_SIGNING_KEY`** (ASCII-armored) and an offline backup kept by the
  owner. Never in the repo, never on a runner's disk after the job (import into a temporary `GNUPGHOME`).
- **Public key:** `updates/keys/khoj-os-updates.asc` (installed in `/usr/share/khoj-os/updates/keys/`, published as
  `keys/` on Pages and with each `updates-*` release), fingerprint **`045FF61667843CFC000808F7ADC1AA63D3C5B87F`**.
  `release/` uses the same file and puts its fingerprint in `docs/releasing.md`. Every workflow that signs checks that the secret's key is in `updates/keys/` before it signs.
- **Rotation:** add the new public key to `updates/keys/`, publish one update signed with the old key (so computers learn
  the new key), then switch the secret.
- How to create the key: `updates/README.md`, "The signing key".

**Made by Khoj on Pages** (for `store/`): every publish puts the newest `made-by-khoj-*` release's
`made-by-khoj-repo.tar.zst` (checked with its `SHA256SUMS`, plain files under `repo/` only) at `apps/repo/`, within
400 MB of the Pages budget (the OS deltas get the rest). `updates.yml` runs in `mode=site` after a successful
`store (Khoj Apps)` run that was started by hand (the one that makes a release), so a new release is served without a
new OS version. **USB sticks:** apps in `<stick>/khoj-update/flatpaks.list` are installed only through Khoj Apps
(`POST http://127.0.0.1:8747/v1/install` with `{ "app", "source": { "kind": "usb", "path": <stick mount> } }`, only for
ids in `/usr/share/khoj-os/store/catalog.json`); khoj-update keeps the stick mounted until that call answers (asked of
`store/`: answer when the install has finished or failed). Installed apps are still updated from the stick with
`flatpak update --sideload-repo`.

**Publishing:** GitHub release `updates-<version>-<channel>` holds the full repo with every channel
(`khoj-os-repo.tar.part-*`, `SHA256SUMS`, the public key); Pages holds `repo/` (deltas, commits, signatures, the rollout,
the summary), `latest.txt` (`tag=<release>`, `<channel>=<version> <commit>`), `rollout.conf` (a readable copy) and `keys/`.
## Lab mode, notices and recovery (`lab/`)

**Lab mode setting.** khoj-policyd writes `/var/lib/khoj-lab/lab.conf` (mode 0644, written atomically: temp file and
rename) whenever the policy it applies has `lab_mode` or `lab_my_work`, with the lines `LAB_MODE=on|off` and
`MY_WORK=off|usb|hub` (and `HUB_URL=http://...` once the hub exists; done: on a school computer whose school dashboard
is reached over the school network (an `http://` address that is not loopback, the hub), khoj-policyd adds
`HUB_URL=http://<host>[:<port>]`, that address's origin only; none otherwise). Without those fields it leaves the file alone, so
root can also set it with `khoj-lab mode on|off` and `khoj-lab my-work ...`. `lab/` reads it early in every start.
The guardian screen shows a "Lab mode (reset on restart)" switch in school mode, saved with `PUT /v1/policy`.
`/v1/state` may report `"lab_mode": bool`.

**System notices for the shell.** Root services (first `lab/`: UPS, USB copies, disk checks) put one JSON file per notice
in `/run/khoj-notify/` (directory 0755 root, files 0644, written atomically), and remove the file when the notice is over:

```json
{ "id": "saving-work", "kind": "info"|"warn"|"error", "title": { "en": "...", "hi": "..." },
  "body": { "en": "...", "hi": "..." }, "created": RFC3339, "timeout_ms": 0 }
```

`timeout_ms` 0 means "until the file is removed". `khoj-web` serves them as `GET /api/system/notifications` returning
`{ "notifications": [ ... ] }` (oldest first; unreadable or malformed files are skipped). The shell polls it every 2
seconds and shows each notice once per `id` and `created`, with `toast()` in the chosen language, and hides it when it
disappears. **Asked of `web/`** (the endpoint and the kiosk shell) **and `desktop/`** (khoj-shell's notifications, which
can read the directory directly). **Done in `web/`:** khoj-web reads the folder on each request (`-notify-dir`, default
`/run/khoj-notify`; a missing folder is an empty list) and lists only regular `*.json` files of at most 32 KiB: dot-files
(the writers' temporary names), links, folders, half-written or malformed JSON, and files without a valid `id` (letters,
digits, `.`, `_`, `-`, at most 64) or a title are skipped. Titles and bodies may be an object by language or a plain
string (English); empty texts are left out, texts are cut at 600 characters, an unknown `kind` is `info`, and
`timeout_ms` is at most a day. **Every Khoj page shows them:** the shared runtime (`/shared/khoj-os.js`) polls every
2 seconds, the first time 3 seconds after the page starts (every 10 after repeated failures, not while hidden; a
request is given up after 4 seconds; a 404 stops it for that page) on the ports that answer
it: khoj-web's 8730 and the app servers that pass it through (8739 life skills, 8741 typing, 8747 Khoj Apps, 8749
reading coach, 8756 feedback, 8760 the exam page). It shows each notice once per `id` and `created` with `toast()`
(a bell for `info`, the alert icon and tinted surface for `warn` and `error`; no side stripes), picks the text by the
language's fallback chain (the chosen language, its fallback, English, then any text the file has) and updates it
when the language changes, keeps it up until the file goes when `timeout_ms` is 0, takes any notice away when its
file goes, and on `saving-work` posts `{ "type": "khoj:save" }` to its own window and to its frames. A notice the
student closes stays closed until its `created` changes. Only the top-level page asks: a page framed inside another
(an app inside the home) leaves it to that page, so a notice is never shown twice. The desktop session does not ask
(khoj-shell shows them), and `<html data-khoj-no-notices>` turns it off for a screen. **An app server on its own
port** answers `GET /api/system/notifications` by passing khoj-web's answer through (GET only) and answers
`{ "notifications": [] }` (200) when khoj-web does not answer, so its pages stay quiet; Khoj Apps already passes
`/api/system/*` through. A new app port that loads the shared runtime adds the same and is added to the list above.
`web.yml` tests it at 1024x600 in English and Hindi (`notices-en-1024x600.png`, `notices-hi-1024x600.png`, and
`notices-saving-work-framed-en-1024x600.png`: one toast with an app framed in the home, and both asked to save);
`life-skills.yml` shows one on Life skills on 8739 (`notice-en-1024x600.png`, `notice-hi-1024x600.png`). On `saving-work` (a UPS with an empty battery; the computer shuts down a few seconds later) the shell also
asks open apps to save (`postMessage({ "type": "khoj:save" })` to its frames). Ids used now: `ups-power`, `ups-low`,
`saving-work`, `usb-sync`, `disk-check`. `title` and `body` may carry any of the eight language codes; lab's notices
carry every language in `lab/i18n/<lang>.json` (en and hi always; checked by i18n.yml and lab.yml), so a reader picks
the student's language and falls back as below. **Done in `desktop/`** (`desktop/shell/sysnotice.c`): khoj-shell reads the directory
itself (watched, and every 2 seconds), shows each notice once per `id` and `created` as a normal notification (the
popup and the Today panel, Khoj OS as the sender, a bell, or an alert icon for `warn` and `error`), in the student's language from
the file (Hindi for Marathi and Gujarati when the file has no text in them, else English), keeps it up until the file
goes when `timeout_ms` is 0, and takes it away then. `desktop.yml` checks it (`notice-light.png`, `notice-hi-light.png`).

**Boot menu and recovery.** `lab/` appends a block between `### BEGIN khoj-lab ###` and `### END khoj-lab ###` after the
entries in `/boot/grub/grub.cfg`: "Khoj recovery" (`systemd.unit=khoj-recovery.target`), "Khoj recovery: previous version"
and "Khoj OS: check and repair the disk" (`fsck.mode=force fsck.repair=yes`), all `--unrestricted`, and a one-time choice:
`khoj_next` in `/boot/grub/grubenv` (`rollback` picks entry 1, the previous deployment; `recovery`; `repair`), which
`lab/` clears once the system is up. It writes the block after khoj-update's own rewrite at boot and after deploys.
`lab/` also adds `fsck.repair=yes` to every deployment's kernel arguments (`ostree admin kargs edit-in-place`), so a
check after a power cut repairs instead of stopping at an emergency shell. Khoj recovery checks the guardian PIN with
`POST /v1/pin/check` on `127.0.0.1:8731` (so the wrong-PIN limit applies). It decides "never set up" from the disk: a
key combination is accepted only when `/var/lib/khoj-policyd/` holds no `state.json` and no `device-token` (nothing but
`device-id`). When the computer was set up but the PIN cannot be checked, it offers only a signed re-image, restart and
turn off. Re-imaging writes only release images whose `SHA256SUMS` carries a valid `SHA256SUMS.asc` from the key in
`/usr/share/khoj-os/updates/keys/` (see "Signing"). Its network install adds the typed mirror to
`/etc/khoj-update/mirrors` and runs `khoj-update check --wait --no-usb --no-internet`, so every update check applies.
When khoj-policyd does not answer within 45 seconds (or reports `state_error`), recovery checks the PIN offline with
`/usr/lib/khoj-lab/khoj-lab-pincheck` (`lab/pincheck/`): it reads `/var/lib/khoj-policyd/state.json` without the
daemon and accepts the guardian PIN (`pin_hash`) or the school admin PIN (`admin_pin_hash`), both in the guardian PIN
format `pbkdf2-sha256$<iterations>$<salt>$<key>` (base64url, no padding; iterations 1000 to 10000000, salt at least 8
bytes, key 32 bytes: exactly what `policyd/internal/pin.Verify` accepts). Wrong PINs: 5 free tries, then 30 seconds
doubling up to an hour, counted in `/var/lib/khoj-lab/pin-lockout.json`; a running `pin_lockout.until` in the state
file is honoured too. Only when neither hash can be read does recovery fall back to the limited menu.
**Asked of `policyd/`:** keep `pin_hash` and `pin_lockout` in `state.json` under these names and in this format (tell
`lab/` here before changing either); store the school's `admin_pin_hash` (from enrolment and the config) in
`state.json` as `admin_pin_hash`; and add a way to tell the linked dashboard before a factory reset (for example
`POST /v1/factory-reset/notify` on the admin socket), which recovery will call once it exists.
**Done in `policyd/`:** `POST /v1/factory-reset/notify` with `{}` on the admin socket only (`404` on 8731), to call just
before the reset. A linked parent dashboard is asked to erase this computer and all it holds about it
(`POST /api/devices/erase`, as an unlink does) and the link is dropped; if it cannot be reached, the erase stays queued in
case the reset does not happen. A school computer's school gets `POST /api/school/v1/devices/factory-reset` with
`{ "schema": 1, "ownership", "reset_at": RFC3339 }` and nothing about anyone who used the computer. Each takes at most
30 seconds. It answers `{ "dashboard", "school" }`, each `"sent"`, `"failed"`, `"not_supported"` (the school answers
`404`) or `"none"`. **Asked of `lab/`:** call it from the recovery factory reset and show a failure ("The parent's
dashboard could not be told") without stopping the reset. **Done in `lab/`:** after the typed YES, the recovery console runs
`khoj-policyd ctl POST /v1/factory-reset/notify '{}'` (at most 75 s, `factory_reset_notify` in
`lab/files/usr/lib/khoj-lab/common.sh`), logs `recovery: before the factory reset: dashboard=X school=Y`, shows "The
parent's dashboard could not be told" / "The school could not be told" for `failed` (or that neither could be told when
policyd does not answer), in English and Hindi, and then resets. lab.yml checks both an answer and policyd being down. **Done in `school/`:** `POST /api/school/v1/devices/factory-reset` takes the
device token like the other device calls and only these fields (anything else, `schema` other than 1, an `ownership`
other than `school_lab` or `school_issued`, or a `reset_at` that is not RFC 3339 is `400`; a `reset_at` in the future
or more than a day old is taken as the school's now). It answers `204`, records the reset in the computer's row and in its
lab's history ("Reset to factory settings on <date>", kept as long as the audit log), and marks the computer "Needs to
join again" until it enrols again (same `device_id`, a new token). The old token keeps working, in case the reset does not
happen.
policyd also has `echo "$pin" | khoj-policyd pin-check [-state-dir dir]` (root only): the same check against
`pin_hash` with policyd's own lockout (`pin_lockout`, the only field it rewrites), printing one line and exiting 0 `ok`,
1 `pin_wrong attempts_left=N` (`retry_after=S` once the next try must wait), 3 `state_error`, 4 `rate_limited
retry_after=S`, 5 `not_set_up` (no state file, or setup never finished), 2 usage or not root. Only for when the daemon
does not answer, since the daemon keeps its own copy of the lockout.
**Asked of `updates/`:** in `khoj-grub-cfg`, after the entries, append the output of `/usr/sbin/khoj-lab grub-block "$BOOT"`
when that file is executable (it prints the whole block, BEGIN to END, from the BLS entries in `$BOOT/loader/entries`;
every entry is `--unrestricted`, so the menu-lock check still holds), so the recovery entries survive every rewrite
without khoj-lab writing grub.cfg a second time; and leave `khoj_next` in grubenv alone.
**Asked of the image build (`scripts/install-bootloader.sh`):** the same at build time, so the recovery entries are in
the very first boot menu: `chroot "$DEP" /usr/sbin/khoj-lab grub-block /boot >> "$CFG"` (with `/boot` of the image
mounted in `$DEP`, as for grub-install). Until both are done, `khoj-lab-grub.service` adds the block during the first
start, so it is in the menu from the second start on, and again after each rewrite.
**Done in `updates/`, and in the image build:** `khoj-grub-cfg` appends `khoj-lab grub-block "$BOOT"` (60 s at most)
after its entries in every grub.cfg it writes, inside the shared lock (`grub-block` only prints and takes no lock).
Only a whole block is used: output whose first line is not `### BEGIN khoj-lab ###` or whose last is not
`### END khoj-lab ###`, or a non-zero exit, leaves the block out of that rewrite, with a warning, and
`khoj-lab-grub.path` adds it again. `scripts/install-bootloader.sh` appends it the same way after the first grub.cfg,
before the menu-lock check, so the recovery entries are in the very first boot menu. Tested in `updates.yml`:
`updates/ci/test-grub-cfg.sh` (with a stand-in khoj-lab: once, after the entries, kept across a new deployment, left
out when broken) and `updates/ci/test-update.sh`, whose image carries lab's real khoj-lab and common.sh but none of
lab's units, so after four updates and a rollback the block in grub.cfg can only have come from the image build and
`khoj-grub-cfg`; the test checks it is there once and that "Khoj recovery" boots the newest deployment.

**Factory reset** erases `/var` early in the next start, except `var-keep.conf`: books and Wikipedia files added after the
image belong in `/var/lib/khoj-os/books/` and `/var/lib/khoj-os/wiki/`, which are kept. Components must recreate their
state directories (`StateDirectory=` or tmpfiles.d) and treat a missing state file as "not set up".

**Lab sign-out and school computers** (answering "Device ownership modes" > "Lab sessions"):
`khoj-lab-wipe.service` (oneshot, `khoj-lab wipe`) stops every process of `student` and resets `/var/home/student`
as a lab-mode start does (template, `My work` kept and mounted again). khoj-policyd starts it with `systemctl start`,
which returns when the reset is done, and starts the next session after. On a computer whose `state.json` has
`"ownership": "school_lab"` or `"school_issued"`, the recovery factory reset needs the school admin PIN (`admin_pin_hash`,
checked with `khoj-lab-pincheck -admin`) and keeps `/var/lib/khoj-policyd/school-enrolment.json` and
`/var/lib/khoj-policyd/device-id`.

**Asked of `apps/life-skills/`:** in lab mode (`LAB_MODE=on` in `/var/lib/khoj-lab/lab.conf`) the home is temporary;
keep My Documents under `/var/home/student/My work/` instead, which survives restarts. **Done in `apps/life-skills/`:**
in lab mode with My work on (`MY_WORK=usb` or `hub`, or left out) My Documents is `My work/My Documents`; with
`MY_WORK=off` it stays in the home and the page warns that it goes at the next restart (see "Life skills and My
Documents"). life-skills.yml checks it on the installed service across a simulated lab reset.

**My work on the hub** (provisional, for the hub of M6): `PUT <HUB_URL>/api/hub/v1/my-work/<machine-id>/<path>` with the
file as the body; the hub keeps one folder per computer. `My Documents` (life skills' scans and certificates) is never
sent to the hub; the USB copy keeps it.

## Reading layer (`apps/reader-mode/`)

A JS module any page served by `khoj-web` can use, installed at `/usr/share/khoj-os/www/reader-mode/` and served at
`/reader-mode/`. How to include it: `apps/reader-mode/README.md`. It is not in `web/www/shared/` so the two folders
keep one owner each; `web/` may move it there later.

- **Module.** `/reader-mode/reader-mode.css` and `import { ReaderMode, openReaderView } from '/reader-mode/reader-mode.js'`.
  `ReaderMode.attach(root, opts)` adds read-aloud, line focus, spacing, text size and word help to text on a page;
  `openReaderView({ pdfPage | textContent | textLayer | paragraphs, title, lang })` opens a reader view of a pdf.js
  page (for the Books reader, `web/www/books/books.js`: a "Reader view" button calling it with
  `await reader.doc.getPage(reader.page)`). Settings: `localStorage['khoj.reader']`.
- **Voices.** khoj-tts first (`/api/tts/v1/*`, else `http://127.0.0.1:8738/v1/*`), then eSpeak NG in WebAssembly in the
  page, then the browser's speech synthesis. **Request to web:** proxy `/api/tts/*` to `http://127.0.0.1:8738/*`, as
  the khoj-tts section allows; khoj-web's CSP (`connect-src 'self'`) blocks the direct address.
  **Request to lang (optional, backwards compatible):** timing marks. If `GET /v1/status` lists
  `"marks": ["word"]` or `["word", "syllable"]`, the layer sends `"marks": "word"|"syllable"` with `/v1/speak`, and the
  answer is `200 application/json` `{ "audio": base64, "mime": "audio/wav", "duration_ms", "marks": [ { "type":
  "word"|"syllable", "start", "end", "ms" } ] }` (`start`/`end` are UTF-16 offsets into `text`, `ms` from the start of
  the audio). Piper's phoneme durations give these. Without it, word times are estimated from pauses in the audio.
- **High contrast and large text** (one setting for the whole OS): `{ "contrast": bool, "large": bool }`.
  - Khoj pages: `<html data-k-contrast>` and `<html data-k-text="large">` switch the `--k-*` tokens; the overrides are
    in `/reader-mode/theme/tokens.css`, set from `localStorage['khoj.a11y']` by `/reader-mode/theme.js`. They win over
    `data-theme` light and dark. **Request to web:** load `theme.js` (or `tokens.css` and the attributes) on every
    screen, next to `khoj-os.css`; and keep new components on the tokens, so they follow. (Done: `khoj-os.js` imports it.)
  - Every other page: the extension "Khoj OS contrast and text size" (MV3), packed and signed at prebuild into
    `/usr/share/khoj-os/reader-mode/extension/` (`khoj-a11y.crx`, `khoj-a11y-updates.xml`) and force-installed from those
    files. Its `ExtensionSettings` entry is `/usr/share/khoj-os/reader-mode/extension/chromium-extension.json`
    (`{ "<id>": { "installation_mode": "force_installed", "update_url": "file://..." } }`); the id is in
    `/reader-mode/ext/id.json`. safety merges that entry into `chromium-policy.json` at install time
    (`safety/install-into-rootfs.sh` with `safety/merge-policy.py`, from `$ROOTDIR` or else from
    `apps/reader-mode/dist/extension/`, since the nested hook runs later), since only safety's file may set
    `ExtensionSettings`; only force-installed entries with an update file under `/usr/share/khoj` are taken, and
    `safety.yml` checks that the released browser starts both extensions from the merged policy. It needs no extension
    pages, and talks only to `http://127.0.0.1:8730`. It also carries `keep-in-view.js`, owned by osk/: when the window
    gets shorter (the on-screen keyboard opened) and the focused text box is out of view, it scrolls the least distance
    that shows it, since Chromium on Linux does not. It reads nothing and sends nothing; `osk.yml` tests it.
  - `GET /api/system/a11y` returns the setting and `PUT /api/system/a11y` with the same JSON sets it. **Request to
    web:** keep it in `/var/lib/khoj-web/a11y.json` (shared by everyone on the computer, like a screen setting). The
    pages and the extension follow it; until it exists they use their own copies.
    **Done in `web/`:** `GET` returns `{ "contrast": bool, "large": bool }` (both false until set); `PUT` takes either
    or both and returns the whole setting (`400` for other fields or non-booleans; writes from a page need its own
    origin, the desktop shell sends none). Kept in `/var/lib/khoj-web/a11y.json` (`-a11y-state`). Every screen that
    loads `khoj-os.js` imports `/reader-mode/theme.js`; khoj-web answers an empty module when the reading layer is not
    installed. The hub's phone pages (`khoj-hub proxy`, port 80) and teacher view (`khoj-hub ctl`, 8736) do the same:
    `/reader-mode/` is served from `reader-mode/` beside `-shared` (`/usr/share/khoj-os/www/reader-mode/`), and
    `theme.js` is an empty module when that is not installed; `/classroom/hook.js` is an empty module on both. khoj-profiles (8740) and
    khoj-skills (8741) serve `/reader-mode/` the same way. `/api/tts/*` reaches khoj-tts on `127.0.0.1:8738`.
  - Quick settings: two toggles, "High contrast" / "हाई कंट्रास्ट" and "Large text" / "बड़े अक्षर".
    `/reader-mode/quick-settings.js` gives them for the system bar in `khoj-os.js` (`tiles()`, `mountTiles(el)`).
    **Request to desktop:** add the same two toggles to `khoj-shell`'s quick settings, setting `/api/system/a11y`; the
    GTK side may follow `contrast` with its own high contrast theme and `large` with a 1.25 text scale.
- **Screen readers.** Highlights use the CSS Custom Highlight API (no changes to the page's markup); the tools are
  native buttons and dialogs with English and Hindi names; progress goes to a polite `role=status` region. Orca reads
  the page as usual while read-aloud runs; the khoj-piper speech-dispatcher module is `lang/`'s.
## School dashboard (`school/`)

`khoj-school` is the school's dashboard (Go, one binary, SQLite). It runs online (cloud or NGO-hosted, many schools on one
server) or offline on the school hub PC (`school/install-into-rootfs.sh`, `khoj-school.service`, listening on `:8753`
on the school network). Staff use it in a browser; the school's computers talk to it with the endpoints below.
khoj-policyd's `internal/school` package is the device side. Ownership values are `school_lab` and `school_issued`
(a take-home computer), as in "Device ownership modes".

### Device endpoints (school/ serves, policyd/ calls)

All JSON. Requests after enrolment carry `Authorization: Bearer <device_token>`. Errors are `{ "error": code }`:
`400 bad_request`, `401 unauthorized` (unknown token), `410 released` (the school released this computer: forget the
link and go back to first-boot setup, keeping files), `404 code_invalid`, `429 rate_limited`
with `Retry-After`. Bodies are at most 64 KiB; unknown fields are refused.

- `POST /api/school/v1/devices/enrol` with `{ "code"? , "token"?, "device_id", "device_name", "ownership", "khoj_version" }`.
  Exactly one of `code` (the 8-character enrolment code, typed or from the QR code, policyd's `NormalizeCode` alphabet) and
  `token` (an imaging or USB token, 16 to 512 characters). `device_id` is the computer's own id (8 to 64 of
  `A-Z a-z 0-9 - _`). Replies `201 { "device_token", "school": { "id", "name" }, "device_name", "ownership", "admin_pin_hash", "school_key" }`.
  The code decides the lab and the ownership: the reply's `ownership` wins over the request's. Enrolling a computer the
  school already has (same `device_id`) replaces its token and keeps its history. At most 20 failed tries per address
  per 15 minutes. `school_key` is the server's ed25519 public key (base64); the computer pins it (see commands and USB files).
- `GET /api/school/v1/devices/config` returns the configuration and a strong `ETag` (`If-None-Match` gives `304`):
  `{ "school": { "id", "name" }, "ownership", "policy": Policy, "school_hours": [RunHours], "exam": { "active", "until", "sites" }, "lab": { "restore_on_reboot", "guest" }, "roster": [ { "id", "name", "class", "section", "pin_hash"?, "card_hash"?, "photo"? } ], "admin_pin_hash", "valid_until": RFC3339|null }`.
  - `policy` is the result of the cascade school, lab, class, device (each always, or only in some timetable periods; a
    class applies to a lab computer while the timetable puts it in that lab, and to a take-home computer always). It
    uses the optional fields under "Policy" (`app_rules`, `hub`, ...) and "Policy fields for updates"
    (`update_channel`, `updates_paused`), plus `lab_mode` (bool, the lab's shared-computer mode) and `health_reports`
    ("Beta programme": the lab's "Help test Khoj OS: send daily health counts" switch on the Updates page, unless the
    computer's page sets it on or off for that computer; false by default and for a take-home computer without its own
    setting). `update_channel` is `stable`, `beta` or `canary`; a computer reporting `dev` is stored as `canary`.
  - `valid_until` is the next period start or end: the config may change then without anything being edited, so fetch it
    again at that moment (as well as every 5 minutes). `Cache-Control: max-age` says the same in seconds.
  - `roster`: a lab computer gets only the classes the timetable puts in its lab **now** (compliance K2): when the
    booking ends (`valid_until`), the next config comes back without them, and the computer deletes the roster entries
    it no longer gets (names, hashes and photos), as it does on "Delete my child's data". A take-home computer gets its
    own student. `id` is
    `s<number>`; `pin_hash` is in the guardian PIN format (`pbkdf2-sha256$<iterations>$<salt>$<key>`); `card_hash` is the
    hex SHA-256 of the secret on the student's card, whose QR code is `KHOJCARD1:<id>:<secret>`; `photo` is a JPEG of at
    most 48 KiB, base64, sent only when the school admin has turned student photos on (compliance K1; off by default). Nothing else about a student leaves the server.
  - `exam.active` is the lab's exam switch (set from the dashboard or by an exam schedule), until `exam.until`.
  - Updates: each lab has a channel and a pause, and a rollout ring (1 pilot, 2, 3). The school opens rings in turn
    ("the pilot lab runs the new version well: open ring 2"); a lab whose ring is not open gets `updates_paused: true`.
    This sits on top of updates/' own staged rollout (`rollout.conf`), which still applies.
- `POST /api/school/v1/devices/update-status` and `POST /api/school/v1/devices/usage` take the same bodies, limits and
  replies as the dashboard's `POST /api/devices/update-status` and `POST /api/devices/usage` (the school keeps only
  each computer's minutes per day; `apps`, `safety_alerts`, `clock_changes` and `practice` are checked and dropped, and
  a report with `safety_events` is refused with `400`, compliance decision C13). Every authenticated call
  counts as "last seen". The school also takes an optional `"checked_at": RFC3339|null` in update-status
  (`status.json`'s `checked_at`, so the dashboard can show when the computer last checked; without it, `updated_at`).
  It shows each computer's version and channel, its update status ("up to date", "update ready, restarts when idle"
  with the staged version, "paused", "rolled back", "getting an update", "restarting into the update", "update failed")
  and the last check, on the computer list, the lab page, the computer's page and the Updates page.
- **Lab channels on the school dashboard:** a lab is on `stable` by default and may be moved to `beta`. `canary` is
  offered only after a school admin or lab in-charge turns on "Offer the canary channel for labs" (Updates, Advanced);
  turning it off moves labs on `canary` to `beta`. The lab's channel reaches its computers as the policy's
  `update_channel`.
- `POST /api/school/v1/devices/unenrol` returns 204: the computer was unlinked on its own screen.

**Signed replies.** The config reply (`200`) and `410 released` carry `X-Khoj-Signature`: base64 ed25519 by the
school key over `khoj-school/config/v1\n` plus the body bytes. Over plain http (a hub on the LAN) a computer ignores a
config or a `410` whose signature does not verify with its pinned key.

**Lab mode switch.** A lab's page and a computer's page have "Lab mode (reset on restart)" (on, off, or as the level
above) and where students keep their work (`off`, `usb`, `hub`, or as above). They set `lab_mode` and `lab_my_work`
in that level's always-on rule, so they reach the computer in `policy`; policyd applies them to `lab.conf` on
`school_lab` and `school_issued` computers. Without `lab_mode` a `school_lab` computer follows `lab.restore_on_reboot`.

**QR pairing and pairing over the school network.** The computer asks; staff approve.
- `POST /api/school/v1/devices/pair/start` with `{ "device_id", "device_name", "ownership", "source": "qr"|"lan" }` returns
  `201 { "pair_token", "qr_url", "match", "expires_at", "lab"? }`. The computer shows `qr_url`
  (`<school>/pair?c=<link code>`, a second secret: whoever sees the QR code can open the approval page but cannot collect
  the token) and `match`, a 6-digit number staff compare with what the dashboard shows. Requests last 15 minutes.
- `source: "lan"` is accepted only from a private address (RFC 1918, link-local, loopback) and only while staff have a
  lab open for pairing ("Accept computers for Lab 2" on the dashboard, 30 minutes); the request then waits in that lab's
  list ("3 computers waiting to join Lab 2"), where staff approve them one by one or together. Otherwise `409 not_open`.
- `GET /api/school/v1/devices/pair/status?t=<pair_token>` returns `{ "state": "waiting"|"approved"|"denied"|"expired" }`;
  `approved` carries `"enrolment"`, the same object as the enrol reply, **once**; after that the state is `expired`.
  Ask every 3 seconds (at most 600 per request).
- **mDNS.** On a hub, khoj-school advertises `_khoj-school._tcp.local.` (DNS-SD; TXT `v=1`, `name=<school>`,
  `path=/`, `key=<base64 school key>`, `pairing=1` while a lab is open for pairing). The computer offers the school it finds and uses
  `http://<address>:<port><path>` as the school URL.

**Imaging tokens and USB enrolment files.** Staff make a token for a lab (many uses, an expiry) and download it as a
file. Both files have modes' enrolment file format (`khoj_enrolment: 1`, `school_url`, `school_name`, `enrolment_token`,
`ownership`, `language`, `admin_pin_hash`) plus `lab_name`, `expires_at` (RFC 3339), `school_key` and `signature`:
- `school-enrolment.json` is baked into a disk image as `/etc/khoj/school-enrolment.json`.
- `khoj-enrol.json` goes on a USB stick.
- `signature` is ed25519 by `school_key` (base64) over the bytes
  `khoj-school/enrol-file/v1\n<school_url>\n<enrolment_token>\n<ownership>\n<expires_at>\n<admin_pin_hash>\n`
  (no JSON canonicalisation needed).
- The computer accepts a signed file when `school_key` is one it trusts: keys in the image
  (`/usr/share/khoj-os/school/keys/*.pub`, one base64 key per file) or the key it pinned at an earlier enrolment.
  Otherwise it shows the key's fingerprint (the first 16 hex digits of SHA-256 of the key, in groups of four, as the
  dashboard shows them) and needs the admin PIN to go on.
- After enrolling, the reply's `school_key` must equal the file's; if not, the computer unenrols and refuses the file.
  A file whose `signature` does not verify is refused.

**Remote commands.** The same channel as the dashboard's "Instant commands", at
`POST /api/school/v1/devices/commands/poll` and `POST /api/school/v1/devices/commands/{id}/ack`, with the same bodies,
replies, limits, expiry and delivery rules. The school adds:
- two types: `message` with `"text"` (1 to 280 characters) and `"seconds"` (5 to 600), a notice over the session, and
  `restart` with `"delay_seconds"` (60 to 600), a restart after a warning, never in exam mode (then `failed`,
  `error: "exam_mode"`). A lock from the school shows `blocked_reason: "locked"` with "Locked by your school" /
  "आपके स्कूल ने लॉक किया है".
- a signature on every command: `"signed"` (base64 of the JSON `{ "id", "device_id", "type", "minutes"?, "text"?, "seconds"?, "delay_seconds"?, "expires_at" }`)
  and `"sig"` (ed25519 by the pinned `school_key` over `khoj-school/command/v1\n` plus those bytes). The computer
  carries out a school command only if the signature verifies and `device_id` is its own; otherwise it acknowledges
  `failed` with `error: "bad_command"`.
- staff send commands to one computer or a whole lab; each lands as one command per computer.

### What school/ reads from other components

These are the calls `school/` makes; the owning components confirm or change them here. Each base URL is a
`khoj-school` flag; without one the page says the service is not connected, and nothing else breaks.
- **fleet/** (`-fleet-url`, token in `KHOJ_FLEET_TOKEN`): `GET /api/fleet/v1/devices?school=<UDISE or school id>` returns
  `{ "devices": [ { "device_id", "seat", "os_version", "deployment", "staged", "last_seen", "health": "ok"|"attention"|"failing", "issues": [string] } ] }`,
  used for the device list's health, OS version and last seen (the computer's own `status` call is the fallback).
  Verified reports are fleet's: the reports page links to `GET /api/fleet/v1/reports/verified.pdf?school=...&from=&to=`
  and `.../verified.json`, proxied as they are, never re-made.
- **exam/** (`-exam-url`, token in `KHOJ_EXAM_TOKEN`): `GET /api/exam/v1/admin/profiles`, `PUT /api/exam/v1/admin/profiles/<id>`
  (exam's `model.Profile`), `GET /api/exam/v1/admin/papers`, `GET /api/exam/v1/admin/exams`,
  `POST /api/exam/v1/admin/exams` with `{ "id", "title", "paper_id", "profile_id", "lab", "starts_at", "seats"? }`, and
  `GET /api/exam/v1/admin/exams/<id>/summary` returning
  `{ "exam_id", "title", "students", "submitted", "mean_pct", "median_pct", "max_pct", "bands": { "0-33", "33-60", "60-80", "80-100" } }`
  (no student's marks). Exam marking and the exam pages stay in exam/.
- **classroom/**: the teacher view links to the classroom console (`-classroom-url`, default `http://127.0.0.1:8745/`, the classroom teacher screen
  on the hub) and its quizzes; school/ keeps no quizzes of its own.
- **updates/**: the per-lab channel, pause and rollout rings reach khoj-update as the policy's `update_channel` and `updates_paused`
  (policyd returns them in `/v1/state`'s `policy`). Versions per channel come from the update site
  (`-updates-url`, `latest.txt` per channel) for display only.
## Live USB and installer (`installer/`)

The stick is built from `recipes/khoj-os.yaml` itself (`installer/ci/live-recipe.sh` derives `installer/live.yaml`),
so the stick and an installed PC run the same OSTree commit. Details: `installer/README.md`.

- **Labels.** The stick's root partition is `khoj-live`; an installed disk's is `khoj-root` (GRUB on an installed
  disk searches for `khoj-root`, so the stick's label must never be `khoj-root`). Installed layout, the same as the
  image: GPT with BIOS boot (1 MiB), `EFI` (256 MiB, FAT32) and `khoj-root` (ext4, the rest).
- **`khoj.live`** on the kernel command line marks the live session (with `khoj.session=kiosk`, so the stick shows
  the installer even in an image whose default session is the desktop). **The installer never runs on an installed
  PC** (security review N1): `installer/install-into-rootfs.sh` puts the binary and plain copies of its units in
  `/usr/share/khoj-os/installer/units/` (not a systemd unit directory, no preset). Only the stick's build
  (`installer/ci/live-finish.sh`) activates them, in the stick's own deployment `/etc/systemd/system/`, which is not
  in the OSTree commit; an install deploys a fresh `/etc` from the commit. The units also need `khoj.live` and
  `/dev/disk/by-label/khoj-live`, and the binary refuses to run (except `-dry-run`) unless `/sysroot` is the
  `khoj-live` partition. In the live session:
  - `/var` is an overlay on tmpfs (`/run/khoj-live/var`): nothing written there survives a restart.
  - `khoj-installer.service` writes `/run/khoj-live/kiosk.env` (`KHOJ_START_URL=http://127.0.0.1:8746/`) and a
    drop-in, `khoj-kiosk.service.d/50-khoj-live.conf`, reads it, so the kiosk opens the installer. "Try Khoj OS"
    goes to `http://127.0.0.1:8730/` as usual.
- **Unattended test** (CI only): `khoj.installer.test` on the command line is honoured only with a signed answer file,
  `/khoj-installer-answer.json` on the stick's root: `{"answer": base64(JSON {serial, lang, not_after}), "sig":
  base64(ed25519)}`, checked against `main.testPubKey`. Release builds have no key, so they never accept one;
  `installer.yml` makes a one-off key per run, signs two answers for serial `KHOJTEST01` valid three days, and
  destroys the private key. The screens then walk themselves through an install onto that disk and announce each
  screen on the serial port as `khoj-installer: screen <name>`.
- **Kernel arguments.** An installed PC gets the stick's arguments minus `khoj.live`, `khoj.session`,
  `khoj.installer.*`, `root=`, `ostree=` and `BOOT_IMAGE=`, plus `root=UUID=<its root>`. So a change to the image's `append-kernel-cmdline`
  reaches installed PCs.
- **Bootloader.** The installer runs the image's `scripts/install-bootloader.sh` unchanged against the new disk
  (`IMAGEMNTDIR` = the new root, `IMAGE` = the disk), so that script must keep working on a disk other than the
  build's. Then it runs `secureboot/install-esp.sh <deployment> <esp>` (shipped next to it), and on UEFI writes one
  "Khoj OS" `Boot####` entry for `\EFI\BOOT\BOOTX64.EFI`, first in `BootOrder` (reused on a reinstall). The stick's
  own `grub.cfg` and ESP stubs are pointed at `khoj-live` by `installer/ci/live-finish.sh`.
- **First boot** of an installed PC is a fresh `/var`, so khoj-web shows `/setup/`.
- **API** (`127.0.0.1:8746`, loopback `Host` only, writes JSON from the same origin): `GET /api/state`,
  `GET /api/disks` (each disk: `path`, `id` fingerprint, `model`, `size`, `tran`, `oses`, `parts`, `refused`),
  `POST /api/install` `{ "path", "id", "confirm": "erase <path>" }`, `GET /api/job`, `POST /api/power`
  `{ "action": "reboot"|"poweroff" }` (409 while installing). `refused` is `installer_media`, `mounted`, `in_use`,
  `read_only` or `too_small`.
- **Language on the stick:** `POST /api/lang` `{ "lang": "<code>" }` remembers the welcome screen's choice in
  `khoj/installer-lang` on the stick's EFI partition (only when that partition is on the same disk as `/sysroot`;
  otherwise for this session only), and `GET /api/state` returns it as `lang`, so the next computer opens in it.

## Hardware support (`hardware/`)

**What gets into the image.** `hardware/ci-prebuild.sh` fetches the Debian trixie packages in `hardware/packages.txt`
(components `main` and `non-free-firmware`) with their whole dependency closure into `hardware/out/debs/`.
`hardware/install-into-rootfs.sh` installs them with apt, offline, in the same way as `lang/`. The packages:

- firmware: `firmware-linux-nonfree` (with `firmware-amd-graphics`), `-misc-nonfree`, `-intel-graphics`,
  `-intel-misc`, `-nvidia-graphics`, `-realtek`, `-iwlwifi`, `-atheros`, `-brcm80211`, `-mediatek`, `-intel-sound`,
  `-sof-signed` and `-ath9k-htc`
- microcode: `intel-microcode`, `amd64-microcode`
- Wi-Fi: `wpasupplicant`, `wireless-regdb`, `iw`, `rfkill` and `usb-modeswitch`. `rootfs.yaml` installs
  NetworkManager without recommends, so without `hardware/` the image has no WPA supplicant.
- audio: `alsa-ucm-conf`, `alsa-topology-conf`
- VA-API: `mesa-va-drivers`, `intel-media-va-driver`, `i965-va-driver`
- printing and scanning: `cups`, `cups-filters`, `ipp-usb`, `printer-driver-hpcups`, `-escpr`, `-brlaser`,
  `sane-airscan`, `sane-utils`, and `avahi-daemon`, which these pull in. `cups-browsed` must never be installed.
- tools: `pciutils`, `usbutils`
- health: `smartmontools` (`smartctl`) and `nut-client` (`upsc`) for `fleet/`. Their daemons (smartd, nut-monitor)
  are disabled in the image; only the commands are used.

`recipes/` may move any of these into `rootfs.yaml`; the install then has nothing left to do for them. Without the
prebuild output the hook skips the packages with a warning; `KHOJ_STRICT=1` (in `hardware.yml`) makes that fatal.

Khoj's own files, all under `/usr`:

- `/usr/bin/khoj-hwreport`, the anonymised hardware report (see `hardware/REPORTING.md`).
  `khoj-hwreport summary --json` (for `beta/`) runs without root, reads only `/proc`, `/sys` and `lspci`, and prints
  one JSON object in general terms: `schema` (1), `source`, `cpu` (model name), `cpu_class` (`x86-64`,
  `x86-64-v2`/`v3`/`v4`), `cores`, `avx2`, `ram_gb` (one decimal), `disk_gb` and `disk_type`
  (`ssd`|`hdd`|`nvme`|`emmc`|`unknown`, the largest internal disk), `firmware` (`uefi`|`bios`), `secure_boot`
  (`on`|`off`|`unknown`), `product` (vendor and model), `wifi` (chip and driver, or `false`), `sound` (card names or
  `null`), `graphics` (chip and driver), `graphics_vendor` (`intel`|`amd`|`nvidia`|`virtual`|`other`) and `battery`.
  No serial numbers, UUIDs, MAC or IP addresses; every string also goes through the report's scrubber.
  `khoj-hwreport-summary.service` (multi-user) writes it to `/run/khoj/hwreport-summary.json` (0644) at boot.
- `khoj-hwcheck.service`, wanted by `graphical.target`. It runs `/usr/lib/khoj-os/hardware/khoj-hwcheck`, which prints
  `khoj-hw: ...` lines to `ttyS0`. It does nothing unless the machine is a VM and QEMU passed
  `-fw_cfg name=opt/khoj/hwcheck,string=1`, so it never runs on a real PC.
- `/usr/lib/dracut/dracut.conf.d/90-khoj-hardware.conf`: `omit_drivers+=" amdgpu radeon nouveau "`. This keeps their
  firmware, over 100 MB, out of the initramfs, and those drivers load from the OS. `scripts/build-initramfs.sh` runs
  after the component hooks, so the setting applies to it.
- `/usr/lib/tmpfiles.d/khoj-hardware.conf`: the CUPS spool and cache folders, and `/var/ipp-usb`
- `/usr/share/doc/khoj-os-hardware/` with `LICENSES.md`, `TARGETS.md` and `packages.tsv`

**Device matrix.** `hardware.yml` builds a hardware-only image: only `hardware/install-into-rootfs.sh` runs, on the
cached rootfs. It then boots that image in parallel QEMU jobs, one per row of `hardware/ci/device-sets.tsv`, using
`hardware/ci/qemu-compat.sh`. Each job checks:

- `khoj-os: kiosk starting` and `khoj-os: browser running` (the boot report)
- the display mode, which must match the QMP screenshot
- the network driver and DHCP
- the HDA playback device
- the USB tablet and keyboard
- an anonymised `khoj-hwreport`

Run by hand with `image: release`, or weekly, it boots the `v0.0.1-dev` release image instead.

**Asked of other components** (open points from `hardware/TARGETS.md`):

- `recipes/` (with `secureboot/` for the ESP):
  - `BOOTIA32.EFI` (`grub-efi-ia32-bin`) for 32-bit-UEFI Atom laptops.
  - Turning tap-to-click on in the kiosk session. Cage leaves libinput's default, which is off; the desktop session
    (labwc) already turns it on.
- `branding/`: on AMD and NVIDIA PCs the splash runs on simpledrm until the GPU driver loads from the OS, because of
  the `omit_drivers` setting above.
- `recipes/` and `lang/`: a sound server that applies ALSA UCM profiles (PipeWire and WirePlumber). Without one,
  Intel SOF and AMD ACP laptops may have no speaker output. Today `khoj-tts` and Chromium play straight to ALSA.
- `policyd/` and `hub/`: `avahi-daemon` (mDNS, UDP 5353) now runs so that driverless printers can be found. The
  nftables rules should allow it on lab networks. Hub mode should keep it off the hotspot interface
  (`deny-interfaces`). (policyd: done. Its `khoj_policyd_classroom` input chain, in home and school mode, takes UDP
  5353 only from private and link-local addresses, drops it from the hub network `10.42.0.0/24` first, and drops it
  from everywhere else; `hub/` still owns `deny-interfaces` and its own table.)

## Releases and licences (`release/`)

See `release/README.md` and `docs/releasing.md`. What other components can rely on, and what is asked of them:

- **Version in the image.** `release/install-into-rootfs.sh` writes `/usr/lib/os-release` (`/etc/os-release` links to
  it): `ID=khoj`, `ID_LIKE=debian`, `VERSION_ID=YYYY.MM.patch`, `IMAGE_VERSION` (`YYYY.MM.patch` on stable,
  `YYYY.MM.patch-dev` or `-beta` otherwise, `YYYY.MM.0-unreleased.<commit>` for builds that are not releases),
  `BUILD_ID`, `VERSION`, `PRETTY_NAME`, and `KHOJ_CHANNEL` (`dev`|`beta`|`stable`), `KHOJ_COMMIT`, `KHOJ_RELEASED`
  (`1` for releases), `KHOJ_DEBIAN_VERSION`. Read these instead of guessing a version; never write os-release yourself.
- **Releases** are tags `vYYYY.MM.patch` (stable), `vYYYY.MM.patch-beta` and `vYYYY.MM.patch-dev` (pre-releases), made
  only by `release.yml`, which calls `integration.yml` (`workflow_call`, inputs `version` and `channel`). When called,
  the integration prebuilds get `KHOJ_VERSION`, `KHOJ_CHANNEL` and `KHOJ_STRICT=1` (a failed download fails the
  release), and its own `v0.0.1-dev` job is skipped. Assets: see `release/README.md`. **`SHA256SUMS` lists every asset**,
  not only the image: check the image with `sha256sum -c --ignore-missing SHA256SUMS`.
- **Update channel (`updates/`).** After the release is published, `release.yml` runs `updates.yml` by
  `workflow_dispatch` with `publish=true`, `test=false`, `image_tag=<tag>`, and, when `updates.yml` declares them,
  `channel=<the release channel>` (release channel `dev` goes to update channel `canary` while `updates.yml` offers
  no `dev`), `mode=image` and `version=<IMAGE_VERSION>`. Asked of `updates/`: (1) check an image release's `SHA256SUMS`
  with `sha256sum -c --ignore-missing` (and that the image's lines are there), because it lists every asset;
  `release.yml` does not start the publish until `publish.sh` does this; (2) accept a `version` input and use it as the
  signed commit's `version` metadata, so a computer shows the same version as `/usr/lib/os-release` (`IMAGE_VERSION`);
  (3) either name the first channel `dev` like the releases, or keep `canary` and say so here; (4) publish the
  unversioned `v0.0.1-dev` integration build to the first channel only, never to `beta` or `stable`.
- **Release guards** (`release/guard.py`, on the mounted release image). A release fails if the image has NCERT
  content (the page notice, reprint lines, the sha256 of a file in `books-manifest.json`, NCERT file names, a books
  index), a non-commercial voice, a test hook (`/usr/lib/khoj-os-test`, remote debugging, socket forwards), a
  developer's home path in a Khoj file, or a secret (private keys, tokens, credential files, SSH host keys, account
  passwords, a non-empty machine-id). Keep test-only code in `ci/integration/` and `zz-*` hooks.
- **Licences.** `/usr/share/doc/khoj-os/LICENSES/` holds every licence text; the image hook copies each Debian
  package's `/usr/share/doc/<package>/copyright` and `/usr/share/common-licenses` there, so `recipes/` must never trim
  those files. Every licence file a component keeps in its folder (`LICENSE*`, `COPYING*`, `NOTICE*`, `OFL*.txt`,
  `LICENSES.md`, including vendored libraries' own files) is copied to `LICENSES/components/`.
  - **Anything in the image that is not a Debian package** (a binary, a model, a JS library, data) needs a row in
    `release/third-party.tsv`: licence, source, where its pinned version is read, and its terms. Something whose
    licence forbids redistribution is `restricted` and must also be caught by `release/guard.py`.
  - **Source that we must ship ourselves** (GPL code not kept by Debian): put the archive in
    `<folder>/out/sources/` from `ci-prebuild.sh`; every release attaches it. `lang/out/piper/*.tar.gz` is collected
    too. Asked of `lang/`: also put the source package of the rebuilt cage (`.dsc`, `.debian.tar.*`, the patch) there.
  - **Copyleft Debian packages whose source every release attaches** (not only offers): list them in
    `release/copyleft-sources.txt` (source or binary names; now eSpeak NG, GoVarnam, fcitx5-varnam,
    speech-dispatcher). They go out as `copyleft-debian-sources.tar`. A release with `lang/` fails without the
    piper-tts source.
  - **Debian packages rebuilt with Khoj patches** (`+khoj` versions: `libgovarnam1` (AGPL-3.0) and cage from
    `lang/`): put Debian's source package (`.dsc`, `.orig.tar.*`, `.debian.tar.*`) and every `<folder>/<source>/*.patch`
    in `<folder>/out/sources/`, with the build script `<folder>/ci/build-<source>.sh`. `release/sources.py
    check-rebuilt --fill` adds what is missing (Debian's source at the version before `+khoj`, from
    snapshot.debian.org; the patches and script from the repo) and fails the release if anything is still missing,
    whatever the licence. Asked of `lang/`: save cage's source package in `lang/out/sources/` too, as for govarnam.
  - **Notices.** Every release has `NOTICE.txt`: each non-Debian part, the attached sources, and every
    `<folder>/LICENSES.md` and `NOTICE*` verbatim. Notices that must travel with a file (the voice notices in
    `lang/LICENSES.md`) belong in those files.
- **About page.** `release/` installs `/usr/share/khoj-os/www/about/` (khoj-web serves it at `/about/`): the version
  from os-release and every licence, in English and Hindi, from a copy of `LICENSES/` in `/about/licences/`. Asked of
  `web/`: link "About this computer" (`/about/`) from Settings or the guardian screen. khoj-web may later serve
  `/usr/share/doc/khoj-os/LICENSES/` itself at `/about/licences/`; then `release/` stops copying it.

## Branding and boot (`branding/`)

Usage rules for the logo are in `branding/README.md`. Everything `branding/install-into-rootfs.sh` installs is pre-built
and committed; it only copies files into `/usr`.

| Path in the image | What it is | For |
|---|---|---|
| `/usr/share/plymouth/themes/khoj`, `khoj-light` | Boot splash (dark default, light), with `plymouthd.defaults` setting `Theme=khoj` | the initramfs, shutdown |
| `/usr/lib/dracut/dracut.conf.d/50-khoj-plymouth.conf` | Puts Plymouth and both splash variants into the initramfs | `scripts/build-initramfs.sh` |
| `/usr/lib/khoj-os/khoj-wait-display`, `/usr/lib/systemd/system/plymouth-start.service.d/50-khoj-wait-display.conf` | Before the splash starts, waits (at most 3 s) until the graphics driver has finished probing the screen, so Plymouth never falls back to its text screen | the initramfs (via the dracut conf) |
| `/usr/share/grub/themes/khoj/`, `/usr/share/khoj-os/branding/grub-theme.cfg` | GRUB theme and the lines that load it, with the hidden menu | the bootloader step |
| `/usr/share/khoj-os/branding/cmdline.txt` | The splash's kernel arguments | the image recipe |
| `/usr/share/khoj-os/branding/logo/*.svg`, `favicon.*`, `apple-touch-icon.png` | The Khoj logo unchanged (`khoj-os-symbol.svg`, `-small`, `-black`, `-white`), the lockups (`khoj-os-lockup-<bg>.svg`: logo and "Khoj"; `khoj-os-lockup-name-<bg>.svg`: logo and "Khoj OS") and wordmarks. The name is Latin "Khoj OS" in every language | setup, web, desktop, installer |
| `/usr/share/icons/hicolor/*/apps/khoj-os.png`, `scalable/apps/khoj-os.svg`, `symbolic/apps/khoj-os-symbolic.svg` | The OS app icon (`Icon=khoj-os`, `LOGO=khoj-os` in os-release) | desktop, settings |
| `/usr/share/sounds/khoj/` | Sound theme `khoj`: `desktop-login`, `message-new-instant`, `dialog-error`, `device-added`, `device-removed`, `screen-capture` | desktop |
| `/usr/share/backgrounds/khoj-os/sahyadri-{light,dark}.svg` (and `-1920x1080.jpg`, `-2560x1440.jpg`), `lock-rings.svg`, `lock-rings-dark.svg` | The identity's wallpapers, copied unchanged from `web/www/shared/wallpapers/` | desktop, lock screen, greeter |
| `/usr/lib/environment.d/60-khoj-cursor.conf` | `XCURSOR_THEME=Adwaita`, `XCURSOR_SIZE=24` | user sessions |

**Requested of the image owner:**
- Kernel command line (`recipes/khoj-os.yaml`, `append-kernel-cmdline`): add
  `quiet splash loglevel=3 rd.udev.log_level=3 vt.global_cursor_default=0`. While `console=ttyS0,115200` stays for the
  boot test, also add `plymouth.ignore-serial-consoles`; otherwise Plymouth falls back to text.
- `scripts/install-bootloader.sh`: copy `$DEP/usr/share/grub/themes/khoj` to `$M/boot/grub/themes/khoj`, and write the
  lines of `$DEP/usr/share/khoj-os/branding/grub-theme.cfg` into `grub.cfg` after `search ... --set root`, in place of
  `set timeout=2` and `terminal_output console serial` (keep `serial` and `terminal_input console serial` for the boot
  test: `terminal_output gfxterm serial`). The update path (M7) must copy the theme too.
- `/usr/lib/os-release`: `LOGO=khoj-os`.
- If `/etc/plymouth/plymouthd.conf` in the rootfs sets a `Theme`, run `plymouth-set-default-theme khoj` in
  `scripts/configure-rootfs.sh` (branding may not write `/etc`). Debian's file sets none today.

**For the desktop and settings:** the light splash is chosen with the kernel argument `plymouth.splash=khoj-light`
(`ostree admin kargs edit-in-place --append-if-missing=plymouth.splash=khoj-light`, and `--delete-if-present` to go
back), for example when the student picks the light theme. The sound theme name is `khoj`. The wallpaper files above are
the same files as `web/www/shared/wallpapers/`; either may be used.

## User guides (`docs/guides/`, `help/`)

One source, two builds. The guides are Markdown in `docs/guides/en/` and `docs/guides/hi/` (the same file name in both;
the format is in `docs/guides/README.md`). The Go module `github.com/roshanasingh4/khoj-os/docs/guides` embeds them and
renders them; modules use it with a `replace ... => ../docs/guides` line.

**Languages.** English and Hindi have every guide (`guides.Languages`). Marathi, Gujarati, Bengali, Tamil, Telugu and
Kannada (`guides.Locales`, folders `docs/guides/<lang>/` with a `labels.tsv`) get guides one at a time; a missing one
is shown from the fallback (mr and gu: hi, then en; bn, ta, te and kn: en, then hi) with a note. The dashboard picks
the language from its own `khoj_lang`; the Help app has every page in `/help/<lang>/` and follows `khoj.lang`.

- **Dashboard:** `dashboard/` serves `GET /help` (index and search, `?q=`), `GET /help/{slug}`, `GET /help/index.json?lang=`
  (search as you type), `GET /help/assets/*` and `GET /help/shots/*`. Open without signing in. Guides with `where: os`
  are not shown. `KHOJ_HELP_SHOTS` names a folder of `<id>.<lang>.png` screenshots; without it, placeholders.
- **OS:** `help/ci-prebuild.sh` renders the guides with `where: both` or `os` to `help/dist/www/help/`, and
  `help/install-into-rootfs.sh` copies them to `/usr/share/khoj-os/www/help/`, which khoj-web serves as plain files at
  `/help/` (`/help/en/<slug>.html`, `/help/hi/<slug>.html`). The pages use `/shared/` and follow `khoj.lang`. The home
  screen has a Help tile.
- **Screenshots** are never committed. `docs/guides/shots.tsv` maps each screenshot id to a file in another workflow's
  artifact, and `guides.yml` pulls the latest ones from `main` into a rendered copy of the guides (artifact `guides-site`).
  Workflows that rename a screenshot should update `shots.tsv`.

## Impact reports (`impact/`)

Whether Khoj OS helps students learn, measured with group totals only. The method, privacy budget, consent and
evaluation design are in `impact/METHOD.md`. Nothing that describes one child leaves the computer it was made on.

**The impact day record** (one per lab computer per day; Go package `github.com/roshanasingh4/khoj-os/impact/record`).
One JSON line `{"body":{...},"sig":"<base64>"}`. The body is compact JSON as `encoding/json` writes it. The signature is
ed25519 over `khoj-impact/day/v1\n` + the body bytes, made with the computer's **fleet key** (the same key, device id
and envelope as fleet day records). Body, schema 1:

```json
{ "schema": 1, "type": "impact-day", "device_id": "<fleet id>", "pubkey": "<base64>", "seq": 1, "prev": "",
  "date": "YYYY-MM-DD", "tz": "Asia/Kolkata", "made_at": "RFC3339", "school": "<school code>",
  "practice": [ { "grade": 6, "profiles": 4, "active": 2, "minutes": 50, "items": 120, "mastered": 1 } ],
  "checkpoints": [ { "grade": 6, "area": "overall", "baseline": 3, "level": 4, "count": 1 } ],
  "books": { "minutes": 20, "opened": 2 },
  "lab": { "on_minutes": 300, "active_minutes": 200, "apps": { "books": 50 } } }
```

- `seq` counts 1, 2, 3... per computer. `prev` is the hex SHA-256 of the previous body (`""` for seq 1). One record per
  local date, dates increasing. A day with no practice still sends its record (empty lists), so gaps mean something.
- `practice`: one entry per class (`grade` 1 to 12) with counted profiles on this computer. `profiles` is the number
  of counted practice profiles of that class; `active` is how many practised that day. `minutes` is the sum of each
  profile's minutes **after capping each profile at 120 minutes per ISO week**. `items` is items answered;
  `mastered` is skills newly mastered by practice.
- `checkpoints`: the checkpoint tests finished that day, counted by (`grade`, `area`, `baseline`, `level`). Each
  finished checkpoint adds one count to **each** of the five areas: `overall`, `number` (strands N, A, M),
  `fractions` (F, D, P), `measure` (L, G), `algebra` (E, I, T, S). `level` is 0 to 8: overall, ⌊θ⌋ of the placement
  test; per area, the highest class up to which every skill of the area is placed as mastered, from the test's answers
  only. `baseline` is `null` for a profile's first checkpoint, otherwise that profile's baseline level in the same
  area.
- At most one checkpoint per profile per term is counted. The terms are fixed: T1 1 April to 31 July, T2 1 August
  to 30 November, T3 1 December to 31 March (`impact/internal/period`).
- `books`: NCERT books opened and minutes reading on this computer. `lab`: the fleet agent's day totals; `apps` keys
  are the fleet categories only.
- Unknown fields, out-of-range values and app keys other than the categories make the record invalid.

**Delivery.** Records go to the school's hub or school server and no further. The fleet collector there writes each
computer's lines to `/var/lib/khoj-impact/inbox/<device_id>.jsonl` (directory group `khoj-impact`, mode 2770).
`khoj-impact release` removes records 400 days after their date and keeps a per-computer anchor
(`/var/lib/khoj-impact/anchors.json`), so the rest of the chain still verifies.

**Release.** `khoj-impact-release.timer` runs nightly and needs `/etc/khoj/impact.json`. Each term that ended at least
14 days ago is released once, as `/var/lib/khoj-impact/reports/<term>.json` (for example `2026-27-T1.json`), and never
rewritten. A group (per class: `paired`, `new`, `usage`) under k = 10 is left out and listed in `suppressed` without
its size. Every count gets two-sided geometric noise with ε = 0.5 for each level distribution, 0.2 for each area's
gains and 0.5 for practice minutes: 2.5 per term, capped at 7.5 per academic year. The report is signed with the
hub's **fleet key**: `{"body":{...},"pubkey":"<base64>","sig":"<base64>"}`, ed25519 over
`khoj-impact/report/v1\n` + the body bytes, with the body first in the file. The report's fields are exactly the
`record.Report` type. `khoj-impact check` refuses anything else, any group under k, and any per-student key.

**`/etc/khoj/impact.json`** (written by the school dashboard when the school opts in; overlays
`/usr/lib/khoj-os/impact/impact.json`):

```json
{ "school": { "code": "...", "name": "...", "district": "...", "block": "..." },
  "opt_in": { "by": "Head teacher", "at": "YYYY-MM-DD", "notice": "impact-2026-12-v1" },
  "k": 10, "eps_levels": 0.5, "eps_gains": 0.2, "eps_usage": 0.5, "eps_year_cap": 7.5 }
```

`by` is a role, never a person's name. The privacy fields may only be stricter than the defaults (k larger, epsilons
smaller); looser values are refused. Removing the file stops all releases.

**Read-only API and page** (`khoj-impact serve`, `127.0.0.1:8752`; GET and HEAD only, 405 otherwise; 421 for another
`Host` unless it is passed with `--allow-host`):

- `GET /api/impact/v1/reports` returns
  `[ { "id", "year", "term", "start", "end", "made_at", "test", "school" } ]`, newest first. Only reports whose
  signature verifies are listed.
- `GET /api/impact/v1/reports/<term>` returns the signed report file, byte for byte; add `?download=1` for an
  attachment.
- `GET /impact/` serves the page (`/usr/share/khoj-os/impact/www/`): index.html, impact.js and impact.css. It loads
  `/shared/khoj-os.css` and has its own fallbacks. It is English and Hindi and follows `localStorage['khoj.lang']`.
  It checks each report's signature in the browser (WebCrypto Ed25519) before drawing it. It exports CSV (columns
  `school, period, section, class, area, group_n, bin, value, margin95`) and prints to an A4 PDF.

**Asked of other components:**

- **`apps/practice/`** (done; the hand-off and its asks of `fleet/` and `web/` are under "Maths practice"):
  - write the day totals above, per class, summed over the computer's profiles, with the weekly cap applied per
    profile; leave out profiles marked "not counted";
  - offer one checkpoint test per term, computed from the test's answers alone (a fresh placement, not practice
    history), and keep each profile's baseline levels per area locally;
  - give teachers a "not counted" switch per profile, behind the teacher or guardian PIN;
  - drop a profile from totals when it is deleted or its guardian erases the child's data;
  - hand each finished day to the fleet agent: `POST /api/fleet/v1/impact/practice` through khoj-web to the agent's
    local API (see "Maths practice"). The fleet owner may still change the path; practice follows.
- **`fleet/`:**
  - the agent adds `books` (from khoj-web) and `lab` (its own day totals), signs the record with the computer's key
    under the domain above, and keeps the impact chain apart from the fleet chain;
  - the collector writes received impact lines into the inbox above and keeps its signing key at
    `/var/lib/khoj-fleet/collector.key`, which `khoj-impact-release.service` loads with `LoadCredential=` (fleet's
    key file format);
  - the district server may pin each school's hub key and run `khoj-impact verify --pubkey`.
- **`school/` (the school dashboard):**
  - an "Impact reports" setting for the school admin that shows the guardian notice (`impact/METHOD.md`, section 4),
    records the opt-in as above, and writes or removes `/etc/khoj/impact.json` on the hub;
    (done: School page > Learning reports, school admins only, off by default; the notice must be ticked as given and
    the deciding role chosen. On a hub `khoj-school` writes `/var/lib/khoj-school-impact/impact.json` (0644) and
    `khoj-school.tmpfiles` links `/etc/khoj/impact.json` to it, so the link resolves only while the school opts in);
  - a read-only "Learning report" page that serves `/usr/share/khoj-os/impact/www/` at `/impact/` behind the staff
    login, and proxies `GET /api/impact/v1/*` to `127.0.0.1:8752` (or reads `/var/lib/khoj-impact/reports/` itself
    with the same responses);
    (done: for the school admin and head teacher, linked from Reports; `/shared/khoj-os.css` is answered with an empty
    stylesheet there, so the page uses its fallbacks);
  - no per-student or per-computer view of these records.
- **`web/` (khoj-web):** count NCERT books opened and reading minutes per day for the fleet agent, as totals only.
- **`compliance/`:** keep the data map rows for the day record and the reports (added with this contract).

## School lab exam mode (`exam/`)

One computer runs the exam server (`khoj-exam-server.service`, port 8761, off until a school admin enables it): the
teacher's PC or the classroom hub. Every lab PC runs the exam agent (`khoj-exam-agent.service`, root; it runs once
`/etc/khoj/exam.conf` exists or the PC has tried a server (`/var/lib/khoj-exam/attempt.json`), started by `khoj-exam-agent.path` when it appears, and `SERVER=` there names the server). Details, formats and roles are in `exam/README.md`.

- **LAN only.** The server answers private and link-local addresses only (403 otherwise), never connects out
  (`IPAddressDeny=any` except private ranges), and serves the console only to addresses in `-admin-from` (default
  loopback: the console runs on the server's own screen). The student's programs on a lab PC reach it only through the
  agent, which signs what it sends.
- **Agent to server:** `POST /agent/v1/sync`, an Ed25519-signed envelope `{ payload, sig, key }` per lab PC. The server
  keeps the first key it sees per device id; a new key is refused (`key_changed`) until the school admin accepts it.
- **Lockdown while an exam runs on a PC**, done by the agent from the exam profile, all undone when the exam ends:
  - nftables table `inet khoj_exam` on output: the student user may reach `127.0.0.1:8760` and the ports of the apps
    the profile allows (books 8730, wiki 8734, coding 8735, the print service 631), and with an internet allowlist DNS
    plus ports 80 and 443 of those sites' addresses. The tutor (8733) is refused to every non-root user. Everything else
    the student user sends is rejected. Network printing is rejected for everyone unless the profile allows it.
    The student's plain web requests (port 80) to other sites are redirected to the agent, which answers with a calm
    "This site is closed during the exam" page (English and Hindi). Secure sites (443) can't be answered for, so
    policyd's browser policy (`URLBlocklist`) should show the browser's own blocked page for them.
  - USB storage, unless allowed: `/run/udev/rules.d/70-khoj-exam-usb.rules` (de-authorise class 08 interfaces),
    `/run/modprobe.d/khoj-exam-usb.conf`, and a sweep of `/sys/bus/usb/devices/*/authorized` for sticks already in.
  - The kiosk: `/run/khoj-exam/kiosk.env` sets `KHOJ_START_URL=http://127.0.0.1:8760/` through the drop-in
    `khoj-kiosk.service.d/60-khoj-exam.conf` (after policyd's `50-`), then `systemctl try-restart khoj-kiosk.service`.
  - After a power cut the agent puts the lockdown back on at boot, before the exam page opens, and the student continues
    with the answers saved on disk and the time left. Lab mode (`lab/`) does not touch `/var/lib/khoj-exam`.
- **Asked of `policyd/`:** an admin-socket call `POST /v1/exam` with
  `{ "active": bool, "exam_id", "start_url", "sites": [pattern], "apps": [app id], "printing": bool, "screenshots": bool,
  "clipboard": bool, "usb_storage": bool, "downloads": false }`, answered `200 { "exam": { "active", "exam_id",
  "applied_at" } }` once applied. While active, policyd treats it as exam mode on top of the device policy: Chromium
  allows only `start_url`, `sites` and the listed apps' pages (URLBlocklist stays policyd's), downloads are off,
  `PrintingEnabled`, `DisableScreenshots` and clipboard policy follow the body, `khoj-tutor`, `/ask` and `/api/tutor` are
  refused, and it does not power the PC off for time limits during the exam. `active: false` restores the device policy.
  The agent re-sends the call every 30 s while the exam runs. Until policyd has it (404 or 405), the agent reports
  `unsupported` to the invigilator and still enforces the firewall, USB and kiosk parts itself.
  **Done in `policyd/`:** as above, on the admin socket only (`403 admin_only` on 8731). `400 bad_exam` for a bad
  `exam_id` (`A-Z a-z 0-9 . _ -`, up to 64), a `start_url` that is not http(s), a site that is not a site pattern, or more
  than 200 sites or 50 apps. While active the browser policy blocks `*` (https too, so the student gets the browser's
  blocked page) and allows only `start_url`'s origin (every loopback name), the `sites`, and the pages of the listed apps
  that are allowed (Khoj's own 8730 only when a listed app lives there; the tutor's paths and every other app stay
  blocked). `DownloadRestrictions` 3; `PrintingEnabled` follows `printing`; `DisableScreenshots` when `screenshots` is
  false; `DefaultClipboardSetting` 2 when `clipboard` is false. `/v1/apps/allowed` allows only the listed apps (the
  tutor never), and run hours and the daily limit neither block nor power off the computer. An exam not sent again for
  2 minutes ends by itself; nothing is stored, so after a restart the agent's next call puts it back. `/v1/state`
  `policy` stays the device policy. `usb_storage` and `downloads` are the agent's (downloads are always off).
- **Asked of `hub/`:** when the exam server runs on the hub, open TCP 8761 from the lab network on the hub's interface.
- **For `school/`** (its "What school/ reads from other components"): the calls under `/api/exam/v1/admin/` are served
  on `:8761` with `Authorization: Bearer <token>`, a token the school admin makes in the console with the scope
  "School dashboard". `GET profiles` returns `{ "profiles": [Profile], "apps", "default" }`; `PUT profiles/<id>` takes
  and returns a `Profile`; `GET papers` returns `[ { "paper", "marks" } ]`; `GET exams` returns the console's exam list;
  `POST exams` takes `{ "id", "title": string|{en, hi}, "paper_id", "profile_id", "lab": seat plan id, "starts_at"?,
  "seats"?: [Seat], "grading"? }` and returns `201 { "id", "state", "starts_at" }` (the exam starts by itself at
  `starts_at`); `GET exams/<id>/summary` returns the object above plus `"state"` and `"unmarked"`. Every call is in the
  exam server's audit log as `school:<token name>`.
- **Read-only summary for any dashboard:** `GET /api/summary/v1` with a summary token returns
  `{ "school", "generated_at", "exams": [ { "id", "title": {en, hi}, "state", "profile": {en, hi}, "started_at",
  "ended_at", "seats", "counts": { status: n }, "mean_percent": number|null, "unmarked" } ] }`: no names, roll numbers or
  answers.
- **Asked of the image:** `nftables` and `udev` in the package list (the agent skips what is missing and says so).
- **Privacy:** answers and the event log (focus loss, idle, disconnects, paste refused) go only to the school's own exam
  server on the LAN. There is no camera, microphone, screen capture or keystroke logging.

## Lab reports (`fleet/`)

Each lab computer counts its day and signs one record a day. The school's collector gathers the records over the lab
network and passes them to an optional district or NGO server. They can also leave the school on a USB stick, as QR
codes or in a PDF. `fleet/README.md` has the details. It also says what verification proves and what it cannot.

| Unit | What it does |
|---|---|
| `khoj-fleet-agent.service` | On every computer (enabled in `/usr`). Runs as root, sandboxed, for SMART and for input timing. State is in `/var/lib/khoj-fleet` (`StateDirectory`). Local API on `127.0.0.1:8764`. |
| `khoj-fleet-collect.service` | Started with hub mode (a `khoj-hub.service.wants` link in `/usr`), or enabled on one teacher's computer. Runs as a dynamic user. State is in `/var/lib/khoj-fleet-collect`. Lab API on `:8762`. Teacher's page on `127.0.0.1:8763`. |

Settings: `/usr/lib/khoj-os/fleet/fleet.conf`, then `/etc/khoj/fleet.conf`. Keys: `SCHOOL`, `SCHOOL_NAME`, `DISTRICT`,
`BLOCK`, `SEAT`, `COLLECTOR`, `DISCOVER`, `SERVER`, `TOKEN_FILE` (default `/etc/khoj/fleet-token`) and `TZ`.

Joining a hub to a district server, from the pages:

- The server's *Add a school* form (`POST /schools`, signed in, with the CSRF token) and *Make a new join code*
  (`POST /schools/{code}/join`, `token=new`) show a join code once: `kfj1.` followed by base64url (no padding) of
  `{"s": server URL, "c": school code, "n": school name, "t": upload token}`. The server URL is `-public-url`, else
  the address the officer used. A new code replaces the school's token. `fleet/internal/join` reads and makes codes.
- The hub's page takes it at `POST http://127.0.0.1:8763/join` (form field `code`; loopback Host and same Origin
  only). It refuses a code for another school when `SCHOOL` is set, keeps `district.json` (0600) in
  `/var/lib/khoj-fleet-collect`, and uploads at once. A joined server is used before `SERVER` and `TOKEN_FILE`.

**Day record** (one line of `records.jsonl`): `{ "body": <compact JSON object>, "sig": "<base64 ed25519>" }`.

- The signature covers `khoj-fleet/record/v1\n` followed by the body bytes, exactly as they appear.
- The body holds: `schema`, `type` (`day`; or `status` for today so far, signed under `khoj-fleet/status/v1` and not
  chained), `device_id`, `pubkey`, `seq`, `prev`, `date`, `tz`, `made_at`, `school`, `seat` and `agent`.
- `device_id` is the hex of the first 8 bytes of SHA-256(pubkey).
- `seq` counts 1, 2, 3 and so on. `prev` is the hex SHA-256 of the previous body (empty for seq 1).
- The `usage` part holds `on_minutes`, `active_minutes`, `sessions` and `apps`, a map of the kinds books, tutor,
  reference, coding, learning, office, creative, web and other to minutes.
- The `health` part holds disks, free space, OS and deployment, failed units, power, boots, unclean shutdowns and
  hardware.
- Unknown fields are refused.

**Bundle** (`.khojfleet`): gzip of `{ "body": <base64 JSON>, "pubkey", "sig" }`.

- The body is `{ "schema": 1, "kind", "made_at", "school": { "code", "name", "district", "block" }, "collector",
  "records": [ { "r": <day record>, "received_at" } ], "status": [ <status record> ], "rejected": [ { "line",
  "reason", "received_at" } ] }`.
- A school's bundle (`kind` `khoj-fleet-bundle`) is signed by the collector's key under `khoj-fleet/bundle/v1\n`.
- A server export (`khoj-fleet-export`) is unsigned. Its records are still signed.
- QR codes carry `KF1/<first 4 bytes of SHA-256 of the bundle, hex>/<i>/<n>/<base32 without padding>`.
- The PDF attaches the bundle as an embedded file.

**Collector lab API** (`:8762`, private, link-local and loopback addresses only, never `10.42.0.0/24`; 120 requests
a minute per address; 2 MiB per request):

- `GET /v1/head?device=<id>` returns `{ "seq", "hash" }`.
- `POST /v1/records` takes day records, one per line. It returns `{ "accepted", "seq", "rejected": [ { "seq",
  "reason" } ] }`.
- `POST /v1/status` takes one status record and returns 204.
- Impact day records (see "Impact reports"; only when the collector runs with `-impact-inbox` and the folder exists,
  else 404 `no_impact_inbox`): `GET /v1/impact/opt-in` returns `{ "opt_in": true, "school": "<code>" }` once the
  hub has `/etc/khoj/impact.json` (`-impact-config`), else `{ "opt_in": false }`; `POST /v1/impact` answers 409
  `not_opted_in` until then. `GET /v1/impact/head?device=<id>` returns `{ "seq", "hash" }`, and
  `POST /v1/impact` takes impact lines, one per line, and returns `{ "accepted", "rejected": [ { "seq", "reason" } ] }`
  (`bad_record`, `bad_signature`, `wrong_school`, `gap`, `broken_link`, `date_order`). Accepted lines are added to
  `/var/lib/khoj-impact/inbox/<device_id>.jsonl` by writing a new file and renaming it over the old one, so the
  collector needs only the folder's group write, also after `khoj-impact release` has pruned a file. The collector
  keeps each computer's last impact record in `impact-heads.json`, so pruned records are not taken again.
- Every 30 s the collector sends a UDP broadcast to port 8762: `KHOJ-FLEET-COLLECTOR 1 <port>`.

**Agent local API** (`127.0.0.1:8764`). `Host` must be `127.0.0.1` or `localhost`, else 421.

- `GET /v1/today` returns `{ "date", "on_minutes", "active_minutes", "sessions", "apps" }`.
- `GET /v1/id` returns `{ "device_id", "fingerprint", "seat", "school", "records", "last_date" }`.
- `GET /v1/impact` returns `{ "opt_in": true, "school": "<code>" }` or `{ "opt_in": false }`: the collector's answer
  at the last push (every few minutes), kept across restarts. A computer that has never reached a collector says
  `false`. While it is `false` the agent signs no impact records and drops totals it holds.
- `POST /v1/impact/practice` with `{ "days": [ { "date", "practice": [...], "checkpoints": [...] } ] }` (at most 31
  days; see "Maths practice"). For each date not yet signed, both lists replace what the agent holds; dates already
  signed are skipped. It returns 204; 409 `not_opted_in`; 400 for unknown fields, a date after today, or values the
  impact record would refuse (nothing is kept then). Lists for dates more than 31 days old are dropped.
- `POST /v1/impact/day` with `{ "date": "YYYY-MM-DD", "practice": [...], "checkpoints": [...], "books": {...} }`
  (the impact day record's fields; each part is optional). Every part that is present replaces the one held for
  that date, so senders post running totals as often as they like. It needs `Content-Type: application/json`; from
  a browser, `Origin: http://127.0.0.1:8730`. It returns 204; 409 `date_closed` for a date already signed or not yet
  begun; 400 for values the impact record would refuse. When the agent closes a day it signs that day's impact
  record (seq and prev of the impact chain, `lab` from its own day totals) in `/var/lib/khoj-fleet/impact.jsonl`,
  apart from the fleet chain, and sends it to the collector with the fleet records. A day with nothing posted still
  has a record with empty lists. A day the computer was not switched on has none.

**District or NGO server** (`khoj-fleet-server`, off the device, default `:8790`):

- `POST /api/v1/bundles` takes a bundle as the body, with `Authorization: Bearer <school token>`. It returns
  `{ "new", "known", "problems" }`.
  - 401: the token is wrong.
  - 403 `wrong_school`: the bundle is another school's.
  - 400 `bad_bundle`: the bundle does not verify.
- **For `school/`** (`-api-token-file`; every call needs `Authorization: Bearer <that token>`; `school` is the
  school code, such as the UDISE+ code):
  - `GET /api/fleet/v1/devices?school=` returns `{ "devices": [ { "device_id", "seat", "os_version", "deployment",
    "staged", "last_seen", "health", "issues" } ] }`. `health` is `ok`, `attention` or `failing`. `issues` holds
    the status reason codes, such as `disk_failing` or `late`.
  - `GET /api/fleet/v1/reports/verified.pdf?school=&from=&to=` returns the school's PDF report, with the signed
    records attached. `from` and `to` are dates; the default is the last 30 days.
  - `GET /api/fleet/v1/reports/verified.json?school=&from=&to=` returns the same report as JSON.
  - `device_id` here is fleet's own key id, not policyd's device id. `school/` matches computers by `seat` until the
    two are linked.

**Asked of other components:**

- **policyd/:** the app in front is reported to khoj-policyd only (see "Foreground app reports"). The agent reads
  `GET http://127.0.0.1:8731/v1/usage/apps?date=YYYY-MM-DD` every 5 minutes for today, without an `Origin`, and
  expects `{ "date": "YYYY-MM-DD", "apps": { "<app id>": minutes } }`: whole minutes in front per app id for that
  local date, summed over all profiles, counted as for the usage report (`khoj-browser` for the browser and the home
  screen). 404 for a date policyd no longer keeps. The agent maps app ids to its categories and splits its active
  minutes in that proportion, never adding up to more than the active minutes. Until policyd has the endpoint (or
  when it cannot be reached), the agent counts the newest running Flatpak app, as before. (policyd: done. A request
  with an `Origin` is `403 forbidden_origin`; a bad or missing `date` is `400 bad_date`; a date after today or before
  the 35 kept days is `404 not_kept`; a kept day with nothing is `"apps": {}`.)
- **web/:** the guardian or teacher screen links to `http://127.0.0.1:8763/` on the computer that collects.
  khoj-policyd's browser policy treats `http://127.0.0.1:8764` and `http://127.0.0.1:8763` as Khoj's own pages
  (policyd: done, also for `khoj://` links).
- **hub/:** hub mode's nftables table lets the lab network reach port 8762 (TCP and UDP). The phone network is
  refused by the collector itself.
- **Image:** add `smartmontools` and `nut-client` (for `upsc`). Without them, SMART and UPS readings are left out.

**Answers to `impact/`** (see "Impact reports"): done. The agent signs impact day records as above, and the
collector delivers them to the inbox.
- **Key.** The format is fleet's (`internal/keys`: one line, `khoj-fleet-ed25519-seed-v1 ` and the base64 seed, mode
  0600). The collector runs as a dynamic user, so the key file is `/var/lib/khoj-fleet-collect/collector.key`.
  fleet's tmpfiles.d links `/var/lib/khoj-fleet/collector.key` to it, so `LoadCredential=` there works as it is.
  The agent's key is `/var/lib/khoj-fleet/device.key`.
- **Inbox.** `khoj-fleet-collect.service` runs with `-impact-inbox /var/lib/khoj-impact/inbox`,
  `SupplementaryGroups=khoj-impact` and `ReadWritePaths=-/var/lib/khoj-impact/inbox`. fleet's sysusers.d also
  declares the group `khoj-impact`, so the unit starts even when impact/ is missing.
- **Practice** hands off through `POST /v1/impact/practice` (above). **Asked of khoj-web (done:** the books screen posts
  `{ "date", "books": { "minutes", "opened" } }` running totals when the reader closes, every 5 minutes while
  reading, and when the page is hidden, only while `GET /v1/impact` says `opt_in: true`; khoj-web passes only
  `GET /v1/impact`, `POST /v1/impact/practice` and `POST /v1/impact/day`**):** post `books` to
  `POST /v1/impact/day`, and proxy `/api/fleet/v1/*` to `http://127.0.0.1:8764/v1/*` (the agent moved from 8761,
  which is the exam server's).

## Beta programme (`beta/`)

See `beta/README.md` and `docs/beta/`. Three update channels, **canary**, **beta** and **stable** (see "OS updates";
the release channel `dev` is canary, and `dev` in a policy or status is read as `canary`). Testers are families and
pilot schools who choose Beta; Canary is for spare test machines only.

**`khoj-beta.service`** (`http://127.0.0.1:8756/`, started by `khoj-beta.socket` and hourly by `khoj-beta-health.timer`, exits when idle; DynamicUser `khoj-beta`, group `systemd-journal`) serves:

- `/feedback/`: **Send feedback** (launcher `khoj-feedback`, `/usr/share/khoj-os/apps.d/khoj-feedback.json`,
  `khoj-feedback.desktop`, `/usr/lib/khoj-os/beta/khoj-beta-open [feedback|updates]`). A category, the person's words,
  an optional picture (a PNG or JPEG the person picks, shown first, with a cover tool and an explicit consent tick; it
  is re-encoded without metadata), and a scrubbed system report: version, channel, update state, mode, linked,
  session, uptime, hardware in general terms (no serial numbers or addresses), failed units and up to 40 error lines
  from the last 48 hours. The whole report is shown before Send; *Save to a USB stick* writes it unchanged as
  `khoj-feedback-<date>-<id8>.json`. Refused in exam mode. Nothing is sent without a press of Send. The person's own
  words and a picture are sent or saved only after the guardian PIN (the school admin PIN when `mode` is school) is
  entered on the check step, checked with `POST /v1/pin/check`; without it only the category and the scrubbed system
  report can be sent. The page says reports are kept on GitHub, outside India.
- `/updates/`: **Settings > Software updates**: version (khoj-update's `booted_version`, else os-release
  `IMAGE_VERSION`), channel, state, last check, *Check for updates*, *Restart now* (guardian PIN, when staged), the
  channel switch (guardian PIN at home, the school admin PIN when `mode` is school, the dashboard when linked; Canary
  only after a warning is ticked), and the health-count switch.
- API under `/api/feedback/v1/`, `/api/updates/v1/` and `/api/health/v1/` (`beta/README.md`). Writes need
  `Content-Type: application/json` and an Origin of `http://127.0.0.1:8756` or khoj-web (`8730`).
- Settings: `/usr/lib/khoj-os/beta/beta.conf`, overridden by `/etc/khoj/beta.conf`: `FEEDBACK_URL` (https; empty
  means save to USB only) and `HEALTH_URL` (default `FEEDBACK_URL`).
- Polkit (`/usr/share/polkit-1/rules.d/50-khoj-beta.rules`): user `khoj-beta` may `start` `khoj-update.service` and
  `khoj-update-approve.service`, nothing else.

**The feedback receiver** (`beta/server/`, run by the project, not on a Khoj OS computer): `POST /v1/feedback`
(a report or a saved file), `GET|POST /upload` (volunteers upload saved files), `POST /v1/health`,
`GET /v1/health/summary`. It re-scrubs every report and files it as an issue in a **private** GitHub repository
(GitHub App or fine-grained token; `beta/README.md`); GitHub stores and processes it outside India. The proxy in
front of it keeps no access log of client addresses. Formats: `beta/report/report.go` (`schema` 1, kinds
`khoj-feedback`, `khoj-feedback-file`, `khoj-health`; unknown fields are refused).

**Health counts** (`docs/beta/health-signals.md`): off unless a guardian, school admin or the dashboard turns them
on. One report per whole day: `{ schema, kind, day, channel, version, boots, boots_good, trials, rollbacks, crashes }`,
no id, no time of day. The receiver keeps totals per day, channel and version only, in a file on the receiver
(`health-totals.json`, not GitHub), and shows nothing for a version with fewer than 5 reports. `beta/release-gate.py` turns them into a promote / do not promote / wait answer.

**Asked of other components:**

- `updates/`:
  - in `status.json`, add `checked_at` (RFC3339 of the last finished check, or null) and `check_result`
    (`up_to_date`|`staged`|`no_source`|`metered`|`paused`|`error`), so Settings can say "Last checked 20 minutes ago:
    up to date";
  - ship `khoj-update-approve.service` (oneshot, `khoj-update approve-reboot`), started only by khoj-beta after it
    checked the guardian PIN;
  - write `/var/lib/khoj-update/boot-log` (0644, at most 400 lines): `<RFC3339> <boot|good|trial|rollback> <version>
    <channel>`;
  - use the same version string as os-release `IMAGE_VERSION` (already asked by `release/`).
- ~~`policyd/`: implement `GET` and `PUT /v1/update` as above (with `{ "guardian_pin" }`; khoj-beta falls back to
  `PUT /v1/policy` until then, and says so if the channel is not kept); accept `"dev"` as `"canary"`; keep a
  `health_reports` bool in the policy (default false) and return it in `/v1/state`; add `khoj-feedback`
  (`http://127.0.0.1:8756`) to the known apps, always allowed, like the guardian screen.~~ Done. `khoj-feedback` is
  allowed whatever `allowed_apps` says and cannot be in `blocked_apps`; `/v1/apps/allowed` refuses it in exam mode
  (`exam_mode`). `http://127.0.0.1:8756` is on the browser allowlist in allowed-sites-only mode, not in exam mode.
  An unknown `update_channel` in a policy is `400 bad_policy`.
- `dashboard/` and `school/`: the `health_reports` switch ("Help test Khoj OS: send daily health counts") per device
  for a guardian and per lab for a school admin, next to the update channel.
- `web/www/guardian/` (Settings): a **Software updates** row linking to `http://127.0.0.1:8756/updates/` that shows
  the channel, and a **Send feedback** link; in `/help/`, a "Send feedback" link.
- `desktop/`: list `khoj-feedback` in `desktop/session/apps.json` (`"exec": ["@browser",
  "--app=http://127.0.0.1:8756/feedback/"]`, icon `http://127.0.0.1:8756/img/app.svg`) and Software updates under
  Settings; make **Print Screen** save a PNG to `~/Pictures/Screenshots/` (Send feedback tells people to do that).
- `hardware/`: `khoj-hwreport summary --json` that runs without root and prints only `cpu`, `cores`, `ram_gb`,
  `disk_gb`, `firmware`, `secure_boot`, `product` (vendor and model), `wifi`, `sound`, `graphics`, `battery`; no
  serials, MAC addresses or UUIDs. **Done** (it adds `cpu_class`, `avx2`, `disk_type` and `graphics_vendor`; see
  "Hardware support"), with `/run/khoj/hwreport-summary.json` written at boot.
- `release/` (with `updates/`): before `promote` to `stable` (and, if wanted, `beta`), run
  `beta/release-gate.py --channel <from> --version <V>` when the repository variable `KHOJ_HEALTH_URL` is set; stop on
  exit 1, and on exit 2 unless the run has `force`.
  Done in `release.yml` (plan job, for beta and stable releases, with input `override_gate`) through
  `release/ci/promote-gate.sh <from-channel> <IMAGE_VERSION> [force]` (dev is mapped to canary; exit 1 always stops;
  2 and 3 stop unless force; no `KHOJ_HEALTH_URL` means no gate). Asked of `updates/`: in `updates.yml` mode
  `promote`, run `bash release/ci/promote-gate.sh <from> <version of the from channel's commit> "${{ inputs.force }}"`
  before moving the ref.
- `compliance/`: add `beta/www/*` to `WEB_GLOBS`, and the rows for feedback reports and health counts to
  `DATA-MAP.md` (proposed in the beta commit; see below).
- `docs/guides/`: a short guide "Send feedback" (English and Hindi), linking `docs/beta/what-we-collect.md`.

## Guardian notifications (`dashboard/internal/notify`)

The parent dashboard is an installable web app (PWA) and sends guardians Web Push notifications about their family's
computers. There is no Khoj server in the path: the dashboard (run by the family, school or NGO) encrypts each message
for the guardian's browser (RFC 8291, `aes128gcm`) and hands it to that browser's push service (Google FCM for Chrome
on Android, Mozilla for Firefox, Apple for Safari, Microsoft for Edge), signed with the dashboard's VAPID key (RFC 8292).
The push service sees only an encrypted blob, its size, the time and the guardian's browser endpoint.

**What a notification may say.** The computer's nickname, the kind of thing that happened, and fixed text in the
guardian's language (English or Hindi). **Never a website, an address, a page or window title, a search, anything the
child typed or saw, or the app the child was using.** Request notifications say what kind of request it is and, for
more time, how many minutes; an `app_install` request may name the app from the Khoj store catalog (never a URL); a
`site` request never names the site (the guardian opens the dashboard to see it). Safety alerts are generic ("Your
child may need you"). These rules bind every kind added later, and the WhatsApp or SMS channels if they are
ever built (`docs/adr/whatsapp-notifications.md`).

**Kinds**, each with a guardian setting (on by default) and quiet-hours behaviour:

| Kind | From | Setting | In quiet hours | Buttons |
|---|---|---|---|---|
| `request` `more_time`, `extra_hours` | `requests/` (`requests.Notifier`) | `time_request` | silent | Approve, Say no |
| `request` `app_install` | `requests/` (the store's "Ask guardian") | `install_request` | silent | Approve, Say no |
| `request` `site` | `requests/` | `site_request` | silent | Approve, Say no |
| `answered` (replaces a request's notification) | `requests/` (`RequestDecided`) | as the request | silent | none |
| `linked`, `unlinked` | the dashboard itself | `link` | silent | none |
| `safety_alert` | the usage report: a day's `safety_alerts` went up | `safety` | silent | none |
| `clock_changed` | the usage report: a day's `clock_changes` went up | `clock` | silent | none |
| `weekly_summary` | the dashboard, Sunday 18:00 IST, once a week per computer seen that week | `weekly` | not sent | none |
| `time_over` | the usage report: a day marked `"time_over": true` (within a day of today in India), once per computer and date | `time` | not sent | none |
| `time_warning` (5 minutes left), `update_installed` | no source yet (below) | not shown | not sent | none |

Quiet hours are one daily range per guardian (for example 21:00 to 07:00, Asia/Kolkata), off by default.

**Counts and dates, not times.** Safety alerts, clock changes and "time is over" come from the usage report: the daily
counts and the daily `time_over` flag (see "Dashboard device-policy endpoints"). The push says only that it happened,
never when or what. The flag is not stored; `notify_once` holds `time_over@<date>` so it is pushed once. **Open:** "5
minutes left" and "an update was installed" need a signal from the computer; until a contract adds one, they are not
offered.

**Guardian endpoints** (dashboard session; writes need `X-CSRF-Token` and a same-origin request):
- `GET /api/notify/config` → `{ "enabled": bool, "public_key": base64url }` (the VAPID key to subscribe with).
- `POST /api/notify/subscriptions` `{ "endpoint", "expirationTime"?, "keys": { "p256dh", "auth" }, "lang"?: "en"|"hi" }`
  → `201`. One subscription per guardian per browser (the endpoint is unique; the same browser signing in as another
  guardian moves to them), at most 10 per guardian (`409 too_many_browsers`). Endpoints must be `https` on a known push
  service (`fcm.googleapis.com`, `*.push.services.mozilla.com`, `*.notify.windows.com`, `*.push.apple.com`);
  `400 bad_endpoint`, `400 bad_keys`, `503 push_unavailable` when the dashboard has no VAPID key.
- `POST /api/notify/unsubscribe` `{ "endpoint" }` → `204`. `POST /api/notify/test` → `{ "sent", "failed" }`.
- Pages: `/notifications` (turn on for this browser, the settings, quiet hours, install the app), `/manifest.webmanifest`,
  `/sw.js` (scope `/`), `/offline`, `/icons/{icon-192,icon-512,maskable-512,apple-touch-icon,badge-96}.png`.
- The service worker caches only the shell (`/static/`, `/icons/`, `/offline`); family pages are never cached. The
  dashboard's CSP adds `connect-src 'self'; manifest-src 'self'; worker-src 'self'`.
- A subscription the push service answers `404` or `410` is deleted.

**Requests and notifications.** `requests/` owns every child request (more time, app installs, sites, extra hours):
who may decide it, the decision, and how an approval reaches the computer. This package does not keep requests; it
shows them and carries a guardian's tap back. `notify.RequestsNotifier` implements `requests.Notifier` on the parent
dashboard (`requestsint.Options.Notifier`); `requestsint` lists the computer's group members as `Approvers`.

- `RequestCreated(Notification{Request, To})`: one push per guardian browser. A guardian in `To` gets the buttons with
  their own Approve and Deny tokens; more time reads "Give 30 min" and "Say no" (most browsers show two buttons; iOS
  shows none, and a tap opens the computer's page). An `app_install` push may name the app (`app_name` from the store
  catalog, never a URL); a `site` push never names the site.
- A button posts `{ "token" }` to `POST /api/requests/v1/actions` from the service worker (it has no session CSRF token,
  so the one-time token is the authority; requests/ checks it, uses it once and looks the guardian up again). The
  service worker reads `200 { "request": { "state" } }`, `409` (already answered) or `410` (expired) and replaces the
  notification with the matching text, which the push carried.
- `RequestDecided(r)`: the request's notification is replaced on every guardian's browser with how it ended
  (approved, with the minutes; denied; expired; cancelled).
- An approved more-time request is carried out on the computer by khoj-requests, never as an `add_time` command too.

**VAPID key.** The dashboard's operator sets `KHOJ_VAPID_PRIVATE_KEY` (a P-256 private key, 32 bytes, base64url;
`khoj-os-dashboard -gen-vapid` makes one) and `KHOJ_VAPID_SUBJECT` (`mailto:` or `https:` contact for the push services)
in the deploy environment, never in the repository. Without it, push is off and the page says so. Changing the key
ends every subscription. `KHOJ_PUSH_HOSTS` adds exact `host:port` push hosts (tests only).

## Privacy rules (all components)

- There is no Khoj cloud and no telemetry. Nothing leaves the device except to the dashboard the family or school links,
  and that is limited to the endpoints above.
- No browsing history, screenshots, keystrokes or questions are sent anywhere. Per-app usage is whole minutes per app id
  per day, nothing more: no addresses, window titles or screenshots.
- Lab reports (`fleet/`) carry only per-computer totals and health, never who used a computer or what they opened. They
  go to the school's own collector on the lab network. They go further only to the server the school sets in
  `SERVER`, or on a USB stick, QR codes or PDF that a teacher makes.
- Logs stay on the device. A guardian can erase them.
- Learning apps keep item-level answers on the device. Only daily totals (minutes, skills learnt) may be reported.
- The one exception to "no Khoj cloud": the beta programme's feedback receiver (`beta/`). A feedback report goes there
  only when a person presses Send after seeing the whole report; the person's own words and a picture (with its own
  consent tick) only after a guardian or the school admin enters the PIN at that moment. The daily health counts go
  there only after a guardian, a school admin or the dashboard turned them on. Both are scrubbed on the device and
  again on the receiver and carry no device id. Feedback reports are kept as issues in a private GitHub repository
  (GitHub stores them outside India; the notices say so); health counts are kept only as totals in a file on the
  receiver. Nothing else may use that receiver.
- Notifications to guardians (Web Push, and any later channel) never carry a website, address, page or window title,
  search, or anything the child typed or saw; only the computer's name and the kind of event ("Guardian
  notifications").
- Public repo: never commit personal names, emails, local paths, keys or unpublished project details.
