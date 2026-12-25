# Khoj OS plan

Khoj OS is a Debian-based operating system for Indian students, at home and in school labs. It starts straight into the
[Khoj browser](https://github.com/roshanasingh4/khoj-browser) and works offline.

The research behind this plan (student needs, school labs, child-safety law, prior projects) is kept outside the repo for now.

## Decisions (25 Dec 2026)

- **Users:** families at home and school labs, both from v1.
- **Languages in v1:** English and Hindi, including Hinglish typing. More languages come in v1.5.
- **Base:** Debian 13 (trixie), amd64. The OS is an **OSTree** system from day one, the same way Endless OS works:
  - The root filesystem is read-only.
  - Updates are atomic, so an update either applies completely or not at all.
  - If an update fails, the PC rolls back to the previous version.
  - `/var` and `/home` live on a separate data partition.
- **Session:** the Cage Wayland kiosk runs the Khoj browser full-screen. Separate systemd targets handle the student, exam and hub modes.
- **Browser:** install the released `khoj-linux-x64.deb`, starting at 0.3.0. Never build Chromium here.
- **Parent and school control:**
  - Onboarding is highly customised: the parent links the device by scanning a QR code or typing a pairing code.
  - Linking uses the browser's existing dashboard pairing (`docs/dashboard-protocol.md` and ADR 0009 in the browser repo). It is extended with **device policies**:
    - whether new apps can be installed
    - the hours the PC may run
    - which apps are allowed
    - plus the existing browser policies: sites, time limits and exam mode.
  - Policies are enforced below the browser by a `khoj-policyd` system daemon.
  - The parent dashboard is a later web app built on the same server.
- **Privacy:** no Khoj cloud and no telemetry. The school or family runs the dashboard and is the data fiduciary under DPDP. The children's provisions of DPDP apply from 13 May 2027.

## Identity: an OS, not a web page

Khoj OS has its own look from power-on to shutdown, and must never feel like a website running in a browser.

- **Boot:** a Plymouth splash, a hidden GRUB menu, and no console text on screen.
- **Shell:** a single shell with a persistent system bar (clock, Wi-Fi, battery, volume, language, power) that reads real system state.
- **Look and motion:** instant transitions, and one design system (`web/www/shared/`) used by every screen.
- **No browser tells:** no URLs, no browser menus, no web-style scrollbars, no selection on chrome, no white flashes, and browser shortcuts are suppressed.

## Build and test

- **Nothing is built or tested on the development Mac.** GitHub Actions builds the image with debos on an Ubuntu runner, then boot-tests it with QEMU and KVM in the same job.
- The boot test checks three things:
  - the serial log shows the kiosk session starting
  - QMP screendump screenshots are taken
  - `ostree admin status` shows the deployment
- Images, screenshots and logs are uploaded as workflow artifacts.

## Milestones

1. **M1, boots:** an OSTree image boots in QEMU and starts the Khoj browser in Cage.
2. **M2, offline books:** NCERT books and search are served locally as a Khoj page.
3. **M3, onboarding:** first-boot setup covering language, home or school, Wi-Fi, and parent linking by QR code or pairing code.
4. **M4, policies:** `khoj-policyd` enforces run hours, the allowed-apps list, the install lock, and DNS and nftables filtering.
5. **M5, tutor:** a local llama.cpp service runs the model trained tonight. Exam mode turns the tutor off.
6. **M6, hub mode:** one PC serves the books and tutor to phones over its own Wi-Fi.
7. **M7, updates:** OSTree static deltas and Flatpak bundles can be applied from a USB stick or a LAN mirror.
