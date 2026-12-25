# Security review

A running review of Khoj OS against this threat model:

- **A curious or determined student (8 to 17)** with physical access to the PC: keyboard, power button, USB ports and
  the firmware setup screen.
- **Someone on the local network** (home Wi-Fi, school lab LAN).

The goals are to keep the guardian policy intact (run hours, allowed apps, sites, install lock, exam mode) and to protect
children's data (DPDP: the family or school is the data fiduciary).

Findings are kept at a level that is safe to publish: they say what is wrong and how to fix it, not step-by-step exploits.
Line numbers are for the commit named in each section and drift as code lands.

Severity: **Critical** (any student can defeat the policy or read data with no special skill), **High** (defeats the
policy with some effort or a common tool), **Medium** (needs an unusual setup, or weakens a layer that another layer
still covers), **Low** (defence in depth).

## Status

| # | Severity | Area | Finding | Status |
|---|---|---|---|---|
| I1 | Critical | image | GRUB menu and kernel command line can be edited | Open |
| I2 | High | image | Browser starts with no baseline lockdown policy (DevTools, `file://`, internal pages) | Open |
| I3 | High | image, policyd | Run hours trust the wall clock, which the firmware setup screen can change | Open |
| I4 | High | image | Booting another OS from USB reads and rewrites everything; data is not encrypted | Open |
| I5 | Medium | image | Cage is started with VT switching on; gettys and SysRq are on | Open |
| I6 | Medium | image | The browser package and the debos container are not pinned | Open |
| I7 | Medium | image | OSTree commits are not signed (matters once USB/LAN updates land, M7) | Open |
| I8 | Low | image | The student account is in the `input` group and has a login shell | Open |
| I9 | Low | image | The kiosk unit can hit systemd's start limit | Open |
| I10 | Low | image | Serial console and serial getty are on in every build | Open |

## Image (`recipes/`, `scripts/`, `overlay/`), reviewed at `c4dcbd7`

### I1. Critical: GRUB menu and kernel command line can be edited

`scripts/install-bootloader.sh:26-43` writes a `grub.cfg` with no `superusers`, so anyone at the keyboard during the
2-second timeout can open the menu, edit an entry or open the GRUB command line. Several standard kernel and systemd
options on the command line give a root shell without any password (for example a debug shell on a spare VT, or another
`init`). From there the policy, the PIN hash and the device token are all reachable. The root account being locked does
not help, because these paths never ask for a password.

Repro (safe to publish): during boot, press a key at the GRUB menu, then `e` on the entry; the full kernel command line
is editable.

Fix:

- Lock GRUB: `set superusers="khoj"` with **no** `password` line for that user, and add `--unrestricted` to every
  generated `menuentry`. Booting the listed entries still works; editing entries and the GRUB shell need a superuser
  password, and none exists. Recovery is reinstalling from USB, which is the same trust level as I4.
- Hide the menu as PLAN.md says (`set timeout_style=hidden`, `set timeout=0`), so there is less to poke at.
- When OSTree writes new boot entries on update, regenerate `grub.cfg` the same way (keep `--unrestricted`).

### I2. High: the browser starts with no baseline lockdown policy

`overlay/rootfs/usr/local/bin/khoj-session:7-8` starts the browser with `--kiosk`, and nothing in the image ships a
Chromium policy. The contract says `khoj-policyd` writes `/etc/khoj/policies/managed/khoj-os.json`, but that file holds
the guardian's per-family settings (sites, SafeSearch, exam mode). The settings that keep the kiosk a kiosk should not
depend on the daemon being installed, running, or having been reached yet. Today a student can open DevTools, browse
`file:///`, open the browser's internal settings and flags pages, start a guest or incognito window, and open the file
picker. With DevTools a student can also send any request to the local services (see the `policyd` and `web` notes
below), so the PIN and Origin checks there are the only thing left.

Fix: ship a static, read-only baseline policy in the image (for example `/usr/etc/khoj/policies/managed/00-khoj-base.json`,
which OSTree puts at `/etc/khoj/policies/managed/`), with at least:

| Policy | Value | Why |
|---|---|---|
| `DeveloperToolsAvailability` | `2` | No DevTools, so no hand-made requests to local services and no page tampering |
| `URLBlocklist` | `file://*`, `chrome://*`, `view-source:*`, `devtools://*`, `chrome-extension://*`, `javascript:*` | No local files, no internal pages (flags, settings, policy, net-internals) |
| `URLAllowlist` | only the internal pages the shell really needs (for example the new tab page) | Exceptions to the line above |
| `IncognitoModeAvailability` | `1` | Incognito hides history from the guardian view and skips some policies |
| `BrowserGuestModeEnabled`, `BrowserAddPersonEnabled` | `false` | New profiles start without the policy-bound state |
| `ExtensionInstallBlocklist` | `["*"]` | No extensions (proxy and "unblock" extensions) |
| `AllowFileSelectionDialogs` | `false` | No file picker to browse the disk |
| `DownloadRestrictions` | `3` (or `1` at least) | No downloaded programs |
| `RemoteDebuggingAllowed` | `false` | No remote debugging port, even if a flag sneaks in |
| `TaskManagerEndProcessEnabled` | `false` | Can't kill the shell's own pages |
| `BrowserSignin` `0`, `SyncDisabled` `true` | | No account sign-in inside the kiosk |
| `DnsOverHttpsMode` | `off` | Otherwise the browser bypasses the DNS filter (M4) |
| `ProxySettings` | `{"ProxyMode": "direct"}` | Same, for user-set proxies |

`khoj-policyd` should never write the same keys. Keep `URLBlocklist` in one file only, because Chromium does not merge
a list policy across files.

### I3. High: run hours trust the wall clock

The image has no time sync (`systemd-timesyncd` is not in `recipes/rootfs.yaml:16-54`) and the RTC can be set from the
firmware setup screen, which most PCs leave open. A student who sets the clock back gets extra hours; a student who sets
it to a weekday morning on a holiday gets the weekday hours. Linux itself only lets root change the clock, so the gap is
the firmware and the lack of sync.

Fix (image + policyd):

- Install and enable `systemd-timesyncd` (it is harmless offline).
- In `khoj-policyd`, store the last wall-clock time seen (in `/var/lib/khoj/`) every minute. At boot, if the clock is
  earlier than that stored time, treat the device as outside run hours until the time is confirmed (an NTP sync, or the
  dashboard's `Date` header when linked), and log it for the guardian.
- Count the daily limit with a monotonic clock (`CLOCK_BOOTTIME`) and persist the used minutes, so clock changes don't
  reset it.
- Use the dashboard's time as the reference whenever the device is linked and online.

### I4. High: booting another OS from USB reads and rewrites everything

The ESP is installed with `--removable --no-uefi-secure-boot` (`scripts/install-bootloader.sh:21-23`) and the root
partition is plain ext4 (`recipes/khoj-os.yaml:71-75`). Any live USB stick boots on most PCs and gets the whole disk:
the children's files and logs under `/var`, the PIN hash, the device token for the dashboard, and the policy, which it
can change. This is the main risk to children's data at rest.

Fix:

- **Guidance now:** the guardian setup screen and the docs should tell guardians and lab admins to set a firmware
  (BIOS/UEFI) password and disable booting from USB. This also closes I3's clock change.
- **Later:** Secure Boot with a signed shim and kernel; encrypt `/var` with LUKS2 bound to the TPM (`systemd-cryptenroll
  --tpm2-device=auto --tpm2-pcrs=7`), so a stick can't read it and a changed boot chain can't unlock it.
- Make the PIN hash slow (the contract already says PBKDF2; use at least 600,000 iterations) because the hash is
  readable this way; see the policyd PIN notes.

### I5. Medium: VT switching, gettys and SysRq

`overlay/rootfs/usr/lib/systemd/system/khoj-kiosk.service:27` starts `cage -s`, which allows Ctrl+Alt+F1-F12. systemd
starts a login prompt on the other VTs on demand (`autovt@`). The accounts are locked so the prompt itself does not let
anyone in, but it breaks the kiosk, shows boot messages, and is the screen that I1's debug shell appears on. The Debian
kernel default for Magic SysRq also allows killing all processes on the VT and remounting read-only.

Fix:

- Drop `-s` from the Cage command line.
- Add `/usr/lib/systemd/logind.conf.d/khoj-os.conf` with `NAutoVTs=0` and `ReserveVT=0`, and mask `getty@.service`
  and `autovt@.service` (keep `serial-getty@` for CI only, see I10).
- Add `/usr/lib/sysctl.d/50-khoj-os.conf` with `kernel.sysrq = 0`.

### I6. Medium: unpinned build inputs

`.github/workflows/build.yml` downloads `khoj-linux-x64.deb` from the latest khoj-browser release with no tag or checksum,
and runs `godebos/debos:latest`. Anyone who can publish a release in the browser repo, or a bad `latest` tag on Docker
Hub, decides what runs as root on every device.

Fix: pin the browser release tag and its SHA-256 in the workflow (bump them in a commit), and pin the debos image by
digest (`godebos/debos@sha256:...`).

### I7. Medium: OSTree commits are not signed

`recipes/khoj-os.yaml:39-43` commits without a signature and the remote is a placeholder. Once updates come from a USB
stick or a LAN mirror (M7), an unsigned commit lets anyone on the LAN, or anyone with a stick, install a different OS.

Fix: sign commits (`ostree sign` with ed25519, or GPG) in CI with a key held in a repository secret, ship the public key
in the image, and set `sign-verify=true` (or `gpg-verify=true`) on the remote. Static deltas on USB must be verified the
same way.

### I8. Low: student groups and shell

`overlay/rootfs/usr/lib/sysusers.d/khoj-os.conf:1-5` and `scripts/configure-rootfs.sh:13-14` put `student` in `input`,
`video` and `render`, and give it `/bin/sh`. logind already grants the active seat user access to these devices, so the
groups are not needed. Membership of `input` lets any program running as `student` read every keyboard on the machine,
including when the guardian types the PIN on another screen.

Fix: drop the extra groups (test Cage in the CI boot test) and set the shell to `/usr/sbin/nologin`. The kiosk unit runs
Cage directly, so it does not need a login shell.

### I9. Low: kiosk start limit

`khoj-kiosk.service` has `Restart=always`, `RestartSec=2` and the default start limit (5 starts in 10 s). If the browser
can be made to exit fast and repeatedly, the unit stops for good and the screen stays black until reboot. That is not a
policy bypass but it is an easy way to break a lab PC.

Fix: `StartLimitIntervalSec=0` in `[Unit]`.

### I10. Low: serial console in every build

`recipes/khoj-os.yaml:85` adds `console=ttyS0,115200`, which also makes systemd start a login prompt on the serial port,
and `install-bootloader.sh:32-34` lets GRUB take input from it. Only the CI boot test needs this.

Fix: add the serial options only for CI builds (a debos template variable), and ship release images without them.

## Other components

`policyd/`, `web/`, `dashboard/`, `tutor/` and `apps/` have not landed on `main` yet. When they do, this review checks:

- **policyd:** PIN required for every write; PIN attempt limit with a growing delay, persisted across restarts;
  constant-time hash compare; PBKDF2 iterations; the Host and Origin check on `127.0.0.1:8731` (DNS rebinding and CSRF
  from any web page); onboarding can only run once; the admin socket's permissions; no PIN or token in logs; how the
  policy file and DNS rules are protected; clock handling (I3).
- **web:** the `/api/policyd/*` proxy keeps the Origin check meaningful; `/api/system` power actions need the right
  authorization and can't be called cross-site; static files can't escape their root (path traversal, symlinks).
- **setup, guardian, blocked:** the PIN screen can't be skipped by navigating straight to a later step; `/blocked` can't
  be closed or navigated away from.
- **dashboard:** claim tokens are long, random, single-use and expire; device tokens are stored hashed; device IDs in
  URLs are checked against the signed-in guardian (IDOR); usage data stays daily totals only.
