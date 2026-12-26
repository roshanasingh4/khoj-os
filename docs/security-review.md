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
| I1 | Critical | image, updates | GRUB menu and kernel command line can be edited | Fixed: menu lock in `install-bootloader.sh` and `khoj-grub-cfg`, with tests |
| I2 | High | image | Browser starts with no baseline lockdown policy (DevTools, `file://`, internal pages) | Fixed: P1 (`dbd06ff`) plus the image's own `khoj-os-kiosk.json` (`a9d991e`) |
| I3 | High | image, policyd | Run hours trust the wall clock, which the firmware setup screen can change | Fixed in policyd (own time with a floor, NTP, polkit); a forward change while off is caught only at the next trusted time |
| I4 | High | image | Booting another OS from USB reads and rewrites everything; data is not encrypted | Open (Secure Boot in `11832b8` does not stop it; see R1) |
| R1 | High | image, setup docs | Wiping or replacing the OS: firmware lock, recovery entries, installer, recovery USB, fleet alerts | Partly fixed (GRUB lock, `rd.emergency=reboot`); rest open |
| I5 | Medium | image | Cage is started with VT switching on; gettys and SysRq are on | Fixed: `a9d991e` (no `-s`, `NAutoVTs=0`) and `kernel.sysrq=0`, checked by the boot test |
| I6 | Medium | image | The browser package and the debos container are not pinned | Open |
| I7 | Medium | image | OSTree commits are not signed (matters once USB/LAN updates land, M7) | Open |
| I8 | Low | image | The student account is in the `input` group and has a login shell | Open |
| I9 | Low | image | The kiosk unit can hit systemd's start limit | Fixed: `StartLimitIntervalSec=0` |
| I10 | Low | image | Serial console and serial getty are on in every build | Open |
| P1 | High | policyd | Browser lockdown keys are only set while blocked or in exam mode | Fixed in `dbd06ff` |
| P2 | High | policyd, apps | `allowed_apps` is not enforced below the UI: local app ports stay reachable | Fixed in `dbd06ff` (URL blocklist per app) |
| P3 | High | policyd | An unreadable or newer-schema state file resets the device to first-boot setup | Fixed in `dbd06ff` (fails closed; newer schema read-only) |
| P4 | Medium | policyd, image | `nftables` and `polkitd` are not in the image, so the DNS block and install lock do nothing | Open |
| P5 | Medium | policyd, dashboard | The QR claim token is also the secret that collects the device token | Fixed: dashboard uses a separate link code (`e933788`), policyd no longer rebuilds the QR (`45eaf97`) |
| P6 | Low | policyd | Claim token can end up in the journal through HTTP client errors | Fixed in `dbd06ff` |
| P7 | Low | policyd | PIN rules: 4 digits accepted server-side, weak PINs only refused in the UI | Fixed in `dbd06ff` (`weak_pin`) |
| P8 | Medium | policyd, web | App blocks name only `127.0.0.1`; the same apps answer on `localhost` | Fixed in `9cb29a5`; add `0.0.0.0` too (on Linux it reaches services bound to 127.0.0.1) |
| S1 | Medium | image, browser | School labs share one browser profile: one child's sign-ins, history and saved passwords are left for the next | Partly fixed in `a9d991e` (password manager, autofill and sign-in off); per-session profile in school mode still open |
| S2 | Low | policyd, docs | The family DNS filter sends every site name the child visits to Cloudflare; the README and setup don't say so | Open |
| P9 | Medium | policyd, apps | The app block list is hard-coded, so new apps (Life skills on 8739) are never blocked | Fixed in policyd: known apps include every `apps.d` launcher entry, and in normal mode every loopback name is blocked except Khoj's own services and the allowed apps, so an unknown local port is closed |
| L1 | High | lab | Recovery console falls back to a public key combination whenever policyd does not answer, then offers factory reset | Fixed in 21ec520; verified in the VM by lab.yml run 51840545133 (e4b86dc): with no readable PIN hash the key combination is refused and only the limited menu is shown, and the guardian PIN is checked against the disk with `khoj-policyd pin-check` (offline, lockout on disk) |
| L2 | High | lab | Recovery's network install skips the OSTree signature, downgrade and bad-commit checks | Fixed in 21ec520; verified in the VM by lab.yml run 51840545133: an unsigned LAN repo is refused and nothing is deployed |
| L3 | Medium | lab | Recovery's USB re-image writes any GPT disk image; its checksum is optional and comes from the same stick | Fixed in 21ec520, with gpgv shipped in the image in e4b86dc; verified in the VM by lab.yml run 51840545133: unsigned, untrusted-key and tampered images are refused with the target untouched, and a signed image is written with a matching checksum, also from a stick that is already mounted read-only |
| N1 | High | installer | The installer ships enabled in every image and starts on any disk whose kernel command line has `khoj.live` (with `/var` on a tmpfs, so no policy), and `khoj.installer.test` erases a disk with no confirmation | Fixed: the units exist only in the stick's own `/etc` (not in the commit), need `/dev/disk/by-label/khoj-live`, and the binary refuses to run unless `/sysroot` is `khoj-live`; the unattended test needs a signed, expiring answer file and release builds have no key; CI boots an installed disk with `khoj.live khoj.installer.test` and a valid answer and checks the installer never runs |
| W1 | Medium | web | `khoj-web` must check `Host` and pass `Origin` through on `/api/policyd/*` | Fixed in `34a8905` (khoj-web landed with both) |
| W2 | Low | web | Wi-Fi password is passed to `busctl` on the command line | Fixed in `bee5021` |
| W3 | Low | web | Book downloads: no size cap, any `source` URL (also `http://` and LAN), and the network now reaches the process that holds power and Wi-Fi rights | Open |
| H1 | Medium | hub, image | Hub firewall is skipped when `nft` is missing, which it is in the image today | Open |
| H2 | Low | hub, policyd | The hub teacher view (Wi-Fi password, phone count) is open to whoever sits at the kiosk, without the PIN, and allowed in exam mode too (`policyd/internal/enforce/chromium.go:82`) | Open: show the password only after the PIN, and leave `HubPages` out of the exam allowlist |
| T1 | Medium | CI | The test image opens remote debugging and LAN port forwards; nothing stops it reaching a real PC | Partly fixed in `f33e6ad` (TEST-ONLY artifact, release build refuses test hooks); in-image check and banner open |
| D1 | Medium | dashboard | Re-linking takes over an existing computer by its self-reported id | Device side done: `device_id` only on the admin socket, `link_lost` event for the guardian. Dashboard side open |
| D2 | Low | dashboard | Daily usage is kept for 400 days by default | Open |
| D3 | Medium | dashboard, policyd | The dashboard accepts policies the device refuses, so a guardian's change can silently not apply | policyd takes Flatpak ids and runs the shared cases in `docs/policy-cases/`; the dashboard's `Validate` must run them too (start equal to end, 64 KiB) |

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

Status: fixed. `scripts/install-bootloader.sh` and `updates/device/khoj-grub-cfg` (which rewrites `grub.cfg` after every
update and keeps the image's header) both write the lock. `khoj-grub-cfg` adds it to headers from older images too, and
refuses to install a `grub.cfg` that lacks it, defines a password, or has an entry without `--unrestricted` (that would
stop every normal boot). Tests: the build-time checks below, `updates/ci/test-grub-cfg.sh` in `updates.yml`, and the
boot and update VM tests, which boot through the locked menu. The original patch, for reference:

```sh
  echo 'search --no-floppy --label khoj-root --set root'
  echo 'set superusers="khoj"'        # no password line: nobody can edit entries or open the GRUB shell
  ...
    echo "menuentry '$title' --unrestricted {"
  ...
} > "$CFG"
# Build-time test: superuser set, no password defined, every entry --unrestricted.
grep -qx 'set superusers="khoj"' "$CFG"
if grep -Eq '^[[:space:]]*password(_pbkdf2)?[[:space:]]' "$CFG"; then exit 1; fi
[ "$(grep -c '^menuentry ' "$CFG")" = "$(grep -c '^menuentry .* --unrestricted {$' "$CFG")" ]
```

For I5, `boot-report` now prints `khoj-os: lockdown ok` when `/proc/sys/kernel/sysrq` is `0` (set by
`/usr/lib/sysctl.d/50-khoj-os.conf`) and logind's `NAutoVTs` is `0`, and `boot-test.sh` requires that line.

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

Status: done in `policyd/` and `recipes/rootfs.yaml` (`systemd-timesyncd`). khoj-policyd keeps its own time on
`CLOCK_BOOTTIME` with a saved floor, trusts NTP, the guardian, the dashboard's TLS `Date` and a signed hub time, counts
usage on the boot clock, and reports a generic `clock_changed` event (docs/contracts.md, "Time"). polkit denies the
timedate1 and timesync1 actions to every user. Left: the hub's signed time endpoint and the dashboard and guardian
screen showing events (asked in the contracts); a forward change made while the computer is off is only caught at
the next trusted time.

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

## policyd, reviewed at `f6aae0a`

What is already right, so it stays right: the TCP API checks that `Host` is a loopback name (DNS rebinding) and that any
`Origin` is khoj-web's, and writes need `Content-Type: application/json`, which forces a CORS preflight that the Origin
check refuses (`policyd/internal/daemon/api.go:58-129`). Every write except onboarding checks the PIN, and onboarding
refuses a second run. PIN checks are serialised, the lockout survives restarts, and the hash is PBKDF2-SHA256 with 600,000
iterations and a constant-time compare (`policyd/internal/pin/pin.go`). Dashboard URLs must be `https://` and redirects are
not followed (`policyd/internal/dashboard/client.go:59-97`). The admin socket is created 0600 under a 0177 umask. The unit
is well hardened for a root daemon. Keep a test for each of these.

### P1. High: browser lockdown only while blocked or in exam mode

`policyd/internal/enforce/chromium.go:38-67` sets `DeveloperToolsAvailability`, `IncognitoModeAvailability`,
`BrowserGuestModeEnabled` and `BrowserAddPersonEnabled` only in the blocked and exam cases. In normal use and in
`allowed_sites_only`, DevTools, incognito and guest windows are on, and `file://` and the internal pages are open. In
`allowed_sites_only` the allowlist also contains `khoj://*` (`chromium.go:51`), which covers every internal page the
browser exposes under that scheme (settings, flags, policy and so on), not only the new tab page.

Fix: call `lockDown` in every case, add the baseline blocklist from I2 (`file://*`, internal pages, `view-source:*`,
`devtools://*`), and narrow `khoj://*` to the pages the shell needs (`khoj://newtab`). Add a test that every mode's output
contains the lockdown keys. If the image ships the baseline file from I2, policyd must not repeat those keys.

### P2. High: `allowed_apps` is not enforced below the UI

The README says allowed apps are enforced by `GET /v1/apps/allowed` "for the session launcher". The apps themselves are
local web services: Wikipedia on `127.0.0.1:8734` and coding on `127.0.0.1:8735` (`apps/*/systemd/*.service`), the tutor
on `127.0.0.1:8733` later. Nothing in the Chromium policy refers to them, so in normal use a student reaches an app the
guardian turned off by following any link to its address, or from DevTools while P1 is open. The contract says
"only listed apps can start".

The tutor (`tutor/internal/tutor/policy.go`) already asks policyd and refuses when exam mode is on or `khoj-tutor` is not
allowed, failing closed when policyd is down. Wikipedia and coding are static servers and cannot do the same.

Fix: map each app id to its local origin in policyd (`khoj-tutor` to `http://127.0.0.1:8733`, and so on) and put the
origins of apps that are not allowed into `URLBlocklist` in every mode. Optionally also stop their units
(`systemctl stop`), which saves memory on 4 GB PCs. Test: with `khoj-coding` removed from `allowed_apps`, the policy
blocks `http://127.0.0.1:8735`.

### P3. High: an unreadable state file resets the device to first boot

`policyd/internal/state/state.go:100-114` moves the state file aside and returns a fresh state when it fails to parse,
fails `Normalize`, or has a different `schema`. `policyd/internal/daemon/daemon.go:116-122` logs it and carries on, so
the device is no longer onboarded, `POST /v1/onboarding` works again without a PIN, and whoever is at the keyboard sets a
new PIN and policy. Only root can write the file today, but there is a path a student can trigger without root: once a
later release raises `Schema` (or adds a policy field that an older `Normalize` rejects), choosing the previous OSTree
deployment in the GRUB menu (allowed even after I1's fix, because entries stay bootable) makes the old daemon reset the
device.

Fix: fail closed. If the state cannot be read, keep the device onboarded and blocked (the time-over screen, no
onboarding), keep the bad file for recovery, and allow recovery only through the admin socket. Accept a newer `schema`
read-only instead of resetting, and make `Normalize` ignore unknown fields rather than fail. Test: a state file with
`"schema": 2` and one with garbage both leave `/v1/onboarding` refused.

### P4. Medium: the image lacks `nftables` and `polkitd`

The README says the image needs `nftables` and `polkitd`; `recipes/rootfs.yaml:16-54` has neither. Without `nft` the DNS
block (`enforce.go:200-249`) fails on every tick and only logs; without polkit the install lock does nothing (fine today,
because there is no Flatpak either, but the lock must exist before Flatpak lands). Fix: add both packages, and have the
boot test check `nft list table inet khoj_policyd` when the family filter is on.

### P5. Medium: the QR claim token is also the bearer secret for the device token

The QR code shows `<dashboard>/link?c=<claim_token>` and the device collects its token from
`GET /api/devices/claim/status?c=<claim_token>` (`policyd/internal/dashboard/client.go:137-172`, `docs/contracts.md`).
Anyone who can see the screen during linking (a photo is enough) holds the same secret as the device, and after the
parent approves can collect the device token first or as well. With it they can read the device policy, send made-up
usage to the parent's dashboard, or unenroll the device.

Fix (contract change, policyd and dashboard): the device makes a random `claim_secret`, sends only its SHA-256 in
`claim/start`, and must present the secret to `claim/status`. The QR carries only the public claim id. The dashboard
hands the device token out once, then forgets it, and stores only a hash of it.

Update (dashboard work in progress): the dashboard's `claim/start` makes two secrets, a claim token that stays on the
computer and a separate link code for the QR, and gives the device token out once. One gap is left on the device side:
`policyd/internal/dashboard/client.go:150-154` replaces the dashboard's `qr_url` with `base + "/link?c=" + claim_token`
when the hosts differ. That puts the secret claim token in the QR code, which undoes the split. If `qr_url` is missing or
points elsewhere, fail the link with `dashboard_error` instead of building one.

### P6. Low: claim token in logs

`client.go:167` puts the claim token in the query string. When the request fails, Go's `*url.Error` includes the full
URL, and `daemon.go:476` logs it (`"claim status", "err", err`). Fix: redact the query in logged errors, or send the
claim secret in a header (see P5).

### P7. Low: PIN rules

`pin.go:34-35` accepts any 4 to 64 characters; the UI asks for 4 to 6 digits and refuses weak PINs (`web/www/setup/setup.js:122`),
but only in the browser. With the lockout, a 4-digit PIN takes months to guess, so this is defence in depth: refuse the
same weak PINs (all one digit, runs like `1234`, the birth year pattern `19xx`/`20xx`) in `pin.Validate` too. Note also
that the lockout uses the wall clock (`pin.go:116-133`), so I3 applies.

### P8. Medium: app blocks only name `127.0.0.1`

Reviewed at `f53507c`. The P2 fix blocks apps by URL patterns that all use the host `127.0.0.1`
(`policyd/internal/enforce/chromium.go`, `AppPatterns`). Chromium matches hosts literally, so in the default mode
(where the blocklist has no `*`) the same app is still reachable as `http://localhost:8734/`, and khoj-web pages as
`http://localhost:8730/coding` (khoj-web accepts `localhost`, `localhost.` and `127.0.0.1`). A link on any web page is
enough. In exam, allowed-sites-only and blocked modes the `*` entry already covers this.

Fix, either or both:

- In policyd, write every app pattern for each loopback name: `127.0.0.1`, `localhost` and `localhost.`, or use a
  host wildcard with the port (`*:8734`, `*:8735`, `*:8733`). Test: with `khoj-wiki` not allowed, the policy blocks
  `http://localhost:8734`.
- In khoj-web, answer only `Host: 127.0.0.1:8730` (redirect `localhost` to it), so there is one name to block.

## Privacy

### S1. Medium: school labs share one browser profile

Every session runs as the one `student` account with a persistent profile under `/var/home/student`
(`overlay/rootfs/usr/lib/sysusers.d/khoj-os.conf`, `scripts/configure-rootfs.sh:13`), and the browser stores passwords
with `--password-store=basic`, that is in plain text in the profile (`overlay/rootfs/usr/local/bin/khoj-session`). In a
school lab, where many children use the same PC, the next child sees the previous child's history, autofill, cookies
(still signed in to mail or a school portal) and saved passwords. That is children's personal data shared between
children, which the school, as the data fiduciary under DPDP, has to prevent.

Fix:

- In `school` mode, start the browser with a throwaway profile (for example `--user-data-dir` in a fresh directory under
  `/run/user/1000` or a tmpfs, removed when the kiosk restarts), and have a visible "finish" button that restarts the
  kiosk.
- In every mode, set `PasswordManagerEnabled` `false`, `AutofillAddressEnabled` `false`, `AutofillCreditCardEnabled`
  `false` and `BrowserSignin` `0` in the kiosk policy.
- At home, give the guardian a way to erase the history and the device's usage records (the contract says "A guardian
  can erase them"; there is no endpoint for it yet).

### S2. Low: the DNS filter's third party is not disclosed

With `family_filter` on (the default, `policyd/internal/policy/policy.go`), all DNS goes to Cloudflare for Families
(`policyd/internal/enforce/enforce.go`, `ResolvedConf`), so Cloudflare sees the name of every site the child opens. That
is a reasonable choice, but README.md's privacy section says "Data stays on the device" and "Logs stay on the computer,
and a guardian can erase them" (there is no erase yet, see S1). Under DPDP the guardian should be told who receives the
child's data.

Fix: say it on the setup screen's privacy step and in the README ("site names are checked by Cloudflare for Families;
turn the filter off or use your school's resolver"), and allow a school resolver address in the policy.

### P9. Medium: new apps are not covered by the app blocks

Reviewed at `554ee4f`. `AppPatterns` in `policyd/internal/enforce/chromium.go:35-40` lists four apps by hand. Life skills
(`khoj-lifeskills`, `127.0.0.1:8739`, added in `554ee4f`) is not in it, so removing it from `allowed_apps` blocks nothing,
and the same will happen with every app added later.

Fix: build the patterns from the launcher entries every app already installs (`/usr/share/khoj-os/apps.d/<id>.json`,
which has `id`, `url` and `shell_path`), at start and when the policy changes, for every loopback name (P8). Better
still, in every mode put `http://127.0.0.1:*`, `http://localhost:*` (and the other loopback names) in the blocklist and
allow only khoj-web and the allowed apps' origins, so an unknown local port is closed by default. Test: an `apps.d`
entry that the policy does not allow ends up in `URLBlocklist`.

## Web, setup, guardian, blocked, apps, reviewed at `f6aae0a`

- `web/www/setup`, `guardian`, `blocked`: no secrets in storage (the PIN stays in a JS variable and the guardian screen
  re-locks when idle), `innerHTML` is only used with values the daemon has already validated (app ids, `HH:MM` times).
  The `blocked` page relies on the browser policy (P1) to keep the student on it.
- `apps/`: both services are loopback-only, `DynamicUser`, no capabilities, `IPAddressDeny=any`, and the coding server
  sends a strict CSP and does not list folders. Downloads are pinned by hash. Good as is.

### W1. Medium: `khoj-web` must keep the Host and Origin checks meaningful

`khoj-web` has not landed yet. Because it proxies `/api/policyd/*` to `127.0.0.1:8731`, policyd's `Host` check only sees
the proxy's own request. `khoj-web` must:

- refuse any request whose `Host` is not `127.0.0.1:8730` or `localhost:8730` (otherwise a DNS-rebinding page can read
  `/v1/state` and the books through it);
- pass the browser's `Origin` header through unchanged (Go's `httputil.ReverseProxy` does, but a custom proxy must not
  drop it), and add no CORS headers;
- for `/api/system` power actions, require `POST` with `Content-Type: application/json` and an allowed `Origin`, so a
  web page cannot turn the PC off.

## Web (`khoj-web`), reviewed at `34a8905`

`web/internal/server/server.go:136-198` refuses non-loopback `Host` values (DNS rebinding), refuses state-changing
requests whose `Origin` (or `Sec-Fetch-Site`) is not its own, and the `/api/policyd/*` proxy keeps the browser's
`Origin`, sets `Host` to policyd's and drops cookies. `/api/system/*` writes need `application/json`. Static files are
served through `os.Root` with dot-files hidden. The unit runs as a `DynamicUser` with no capabilities, and the polkit rule
grants power and Wi-Fi actions to that user only. This closes W1.

### W2. Low: Wi-Fi password on a command line

`web/internal/system/system.go:571-572` passes the Wi-Fi password as a `busctl` argument. While the call runs, any local
process can read it from `/proc/<pid>/cmdline` (`ProtectProc=invisible` only changes what khoj-web itself sees). Error
messages are redacted, which is good. Fix: call NetworkManager over D-Bus from Go (for example `godbus/dbus`), or mount
`/proc` with `hidepid=invisible` for the whole system.

Note, by design: Wi-Fi and power actions need no PIN, so a student can join a phone hotspot. That does not weaken the
policy (it is enforced on the device and works offline), but guardians should know that a phone hotspot also bypasses
any filtering done by the home router.

### W3. Low: book downloads (`ec6c64d`)

`web/internal/books/books.go:318-368` streams each download into a `.part` file with no size limit, and keeps the
partial file to resume. Only after that is the file checked (`accept`): a manifest name, a PDF header, and the pinned
sha256 when there is one (unpinned files only need to start with `%PDF-`). `POST /api/books/download` also takes any
`source` URL, `http://` included, so a request can make khoj-web fetch from any LAN address. No screen sends `source` and
the API only answers khoj-web's own pages, so a student cannot reach this today without code running on
`127.0.0.1:8730`, but it is one bug away from a disk-filling or LAN-probing tool. A full `/var` breaks the browser
profile and the journal; policyd still writes because it runs as root and ext4 keeps 5% for root (keep that reserve).

Also, khoj-web lost `IPAddressDeny=any` to make the downloads, and it is the process polkit lets power off the PC and
change Wi-Fi.

Fix:

- Cap each download at the manifest's size for that file (or a fixed ceiling for unpinned ones) with `io.LimitReader`
  and a `Content-Length` check, and cap the total at the manifest's total.
- Accept only `https://` sources, plus `http://` for addresses the guardian or school set up as hubs (a setting behind
  the PIN, not a request field). Refuse unpinned files from non-default sources.
- Run the downloader as its own unit (DynamicUser, outbound network, no polkit rights) and keep khoj-web on
  `IPAddressAllow=localhost`.

## Classroom hub (`hub/`), reviewed at `e8d35d2`

What is right: phones only reach the proxy on the hub address, which has an explicit route table (no route at all to
policyd, khoj-web's API, setup, guardian or the teacher view) and refuses `..`, encoded tricks, writes and foreign
`Host` values; tutor passages are filled in on the PC so a phone can't feed the tutor its own text; forwarded requests
lose cookies, `Origin` and forwarding headers. Starting and stopping need the guardian PIN, checked by policyd with its
lockout. The teacher view checks `Host`, `Origin` and the content type. DHCP leases are in `/run` with quiet logging, and
the proxy logs counts only. The units run as dynamic users with only `CAP_NET_BIND_SERVICE` for the proxy.

### H1. Medium: the hub firewall fails open

`hub/sbin/khoj-hub-net:99-100` logs "nft not found" and carries on, so the hotspot comes up with no input or forward
rules. The image does not install `nftables` today (P4), so on a real build this is the path taken. Services bound to
`127.0.0.1` stay out of reach, but anything listening on all addresses (and every future one) is open to every phone in
the room, and the "drop all forwarding" promise depends on `ip_forward` happening to be off.

Fix: if `nft` is missing or the ruleset fails to load, write the error to `/run/khoj-hub/error` and exit non-zero, so
`khoj-hub.service` (which `Requires=` it) does not start. Add `nftables` to the image (P4). In `hub.yml`, test that the
hub refuses to start without `nft`.

## Tutor, reviewed at `1c8f6a1`

Loopback only, `Host` and `Origin` checks, `llama-server` reachable only on a unix socket in a 0700 runtime directory,
`DynamicUser`, no network beyond loopback, and it fails closed when policyd cannot be reached. Logs carry the language,
model and token counts, not the question. Good as is.

## Hindi typing and read-aloud (`lang/`), reviewed at `b29200e`

`khoj-tts` is socket-activated on `127.0.0.1:8738` with `Host` and `Origin` checks, a `DynamicUser`, loopback-only
networking, and logs lengths and timings but never text. Fcitx5 runs as `student` with no network, clipboard history
off, and no configuration tool installed, so it opens no window that could lead out of the kiosk. The cage patch adds an
input-method relay only (no process spawning, no VT changes). Downloads are pinned by sha256; Debian packages come from
a local repository built in CI from apt's own verified downloads. No findings.

## CI

### T1. Medium: the test image must never reach a real PC

`ci/integration/rootfs-hook/install-into-rootfs.sh` builds a test flavour with Chromium remote debugging, forwards from
`0.0.0.0` to khoj-web, policyd and the debugging port, and a journal dump on a TCP port. Anyone on the same network as a
PC running it controls the browser. Today only the release flavour is published (`.github/workflows/integration.yml`,
`release` job), which is right. Make that hard to break:

- the release boot test should fail if `/usr/lib/khoj-os-test` exists or anything listens on a non-loopback address;
- name the test artifact so it can't be mistaken for a release (`khoj-os-TEST-ONLY-*.img.zst`) and keep its retention short;
- the test build should show a visible "test build" banner on screen, not only on the serial port.

## Dashboard, reviewed at `319d2f7`

What is right: claim tokens, link codes and device tokens are 32 random bytes, stored only as SHA-256 hashes; the QR
carries a link code that cannot collect the device token, and the token is handed out once inside a transaction
(`dashboard/internal/store/sqlite/devicepolicy.go:62-110`). `PUT /api/devices/{id}/policy` and the `/computers/{id}`
pages check group membership and answer 404 for other people's computers, so ids cannot be probed (no IDOR found).
The guardian endpoint under `/api/` checks `Origin` and a CSRF header; dashboard forms use Go's cross-origin protection
and CSRF tokens. Request logs carry the route pattern, never the path or query, so tokens stay out of the log. Usage
reports are validated strictly (unknown fields refused, dates and minutes bounded).

### D1. Medium: re-linking takes over an existing computer by its self-reported id

`claim/start` is unauthenticated and the device id in it is whatever the caller says. When a claim is approved into a
group that already has a Khoj OS computer with that id, `CollectDeviceClaim` gives the existing record a new token
(`devicepolicy.go:79-89`, "A computer linked again ... keeps its policy and usage; its old token stops working"). The
real computer then gets `401`, unlinks itself and keeps its last policy, while the dashboard keeps showing it as linked
and takes usage from the new holder of the token. A student who reads the device id (it is in `/v1/state`) and gets a
guardian to approve one more QR code (it can carry the same computer name) ends up with later rule changes no longer
reaching the PC and with control over the usage the guardian sees.

Fix:

- Don't take over a computer that was seen recently. Either make a new record, or show on the approval page
  "This replaces <nickname>, last seen <time>" and require an explicit choice.
- Better: when a computer re-links, prove it is the same one. policyd can send a hash of its current device token in
  `claim/start`; only then reuse the record.
- On the device, when a `401` unlinks it, show the guardian a notice on the next PIN screen (today it only logs).
- On the device, stop sending `device_id` in `GET /v1/state` on the TCP API (no page uses it; keep it on the admin
  socket). That makes the id much harder for a student to learn. This needs a line in `docs/contracts.md`.

### D2. Low: usage kept for 400 days

`dashboard/internal/store/store.go:44` sets `RetentionDays: 400`, and `PurgeOSDevices` uses it for daily usage. For
children's data under DPDP, keep the default short (for example 90 days, enough for a term), show the period on the
computer page, and let the guardian erase a computer's usage without unlinking it.

### D3. Medium: the dashboard accepts policies the device refuses

The two validators differ. `dashboard/internal/policy/policy.go` allows app ids with capitals and up to 128 characters
(`appID`, `MaxAppIDLen`, for Flatpak ids such as `org.gnome.Calculator`) and policies up to 96 KiB (`MaxPolicyBytes`).
policyd allows only lower-case app ids up to 64 characters (`policyd/internal/policy/policy.go:98`) and replies up to
64 KiB (`policyd/internal/dashboard/client.go:28`). When the dashboard saves a policy the device refuses, the device keeps
its last policy and only logs the error, while the dashboard shows the new rules as saved. So a guardian who turns on exam
mode, or tightens the hours, in the same save as adding a Flatpak app gets none of it on the computer, and nobody is told.

Fix:

- One rule set, written in `docs/contracts.md`, and a CI test that feeds the dashboard's test policies through policyd's
  `policy.Parse` (and the reverse).
- On the device, refuse only the bad field, not the whole policy, where that is safe (an unknown app id can be dropped;
  bad run hours cannot).
- Have the device report the revision it applied (for example in the usage report or a header on the policy fetch), and
  show "not applied yet" on the computer page when it lags.

## Lab recovery (`lab/`), reviewed at `778db8b`

What is right: every recovery action needs the guardian PIN, checked by policyd with its lockout, plus a typed YES;
the re-image only offers internal, non-USB disks and asks for the disk by name; the recovery GRUB entries already carry
`--unrestricted` so they work with the I1 lock.

### L1. High: recovery authorization fails open

`lab/files/usr/lib/khoj-lab/recovery` (`authorize`) asks for the PIN only when policyd answers `/v1/state` within about
10 seconds, says `onboarded: true` and reports no `state_error`. Otherwise it accepts a key combination that is printed on
the screen and in the source. The "Khoj recovery" GRUB entry is `--unrestricted`, so a student can start the console by
holding Shift. Anything that stops policyd answering in time (a crash at start, a slow low-end PC, a damaged state file,
which P3 rightly turns into `state_error`) turns into "no PIN needed", and the menu then offers factory reset, which
deletes the PIN and the dashboard link and starts first-time setup: an unmanaged computer with the student's own PIN.

Fix:
- Decide "never set up" from the disk, not from HTTP: the key combination only when `/var/lib/khoj-policyd` holds no
  state at all. If a state file exists, always ask for the PIN.
- If policyd does not answer or the state is damaged, check the PIN offline: a root-only `khoj-policyd pin-check`
  that reads the hash from the state file, with the same lockout kept on disk. If the hash can't be read either, the only
  way on is a signed re-image (L3) or a school admin recovery code made at setup, never the key combination.
- Factory reset: tell the linked dashboard first (R1), and have the dashboard show it.
- Test in `lab.yml`: with an onboarded state and policyd stopped, the console must not accept the key combination.

### L2. High: network install skips the update checks

`khoj-lab lan-update` (`lab/files/usr/sbin/khoj-lab:356-372`) adds a remote with `--no-gpg-verify` at a typed URL and
deploys whatever commit matches a typed 16-character checksum prefix. That skips everything `khoj-update` enforces (the
signing keys, the collection and ref binding, never older, never a known-bad commit). Anyone who gets through the console
(L1) can install their own OS build with no policyd, and a guardian can be talked into installing an old, vulnerable one.

Fix: pull through the same checks as `khoj-update` (a remote with `gpg-verify=true` and the keyring in
`/usr/share/khoj-os/updates/keys/`, the collection ID, refuse older or bad commits), or call `khoj-update` with the
mirror URL. Keep the typed checksum as an extra check.

### L3. Medium: USB re-image accepts any disk image

`lab/files/usr/lib/khoj-lab/reimage:70-100` writes any image with a GPT header to the internal disk. The SHA-256 check
runs only when a checksum file sits next to the image on the same stick, so it detects damage but proves nothing about
where the image came from. After L1, that is "install any OS".

Fix: require the release's detached GPG signature (the image signing key from `release/`, the same key as the updates)
and refuse unsigned images. Keep the checksum for damage.

## Installer (`installer/`), reviewed at `00fad57`

What is right: loopback-only screens with the Host and Origin checks; the disk list leaves out the live stick, mounted,
in-use, read-only and small disks; erasing needs a 3-second hold on a screen that names the disk; the image's own
`install-bootloader.sh` (with the I1 lock) and `install-esp.sh` are reused, not copied.

### N1. High: the installer is armed on every installed computer

`installer/install-into-rootfs.sh:27-37` enables `khoj-installer.service` and `khoj-live-overlay.service` in the OSTree
commit that every computer runs, and they are gated only by `ConditionKernelCommandLine=khoj.live`. So the installed
system turns into the live installer (with `/var` on a tmpfs, so policyd starts with no state and no rules) whenever
`khoj.live` is on its kernel command line, and `khoj.installer.test=<serial>` (`installer/main.go:44-63`) runs an
unattended install with no confirmation. Today the only thing in the way is the GRUB lock (I1); a future recovery
entry, a boot-once argument or a mistake in `grub.cfg` would reopen it.

Fix:
- Only arm it on the stick: the units (and the binary itself) also require that `/sysroot` is the partition labelled
  `khoj-live` (`ConditionPathExists=/dev/disk/by-label/khoj-live` plus a check of the root device in `main.go`), or
  install the units only in the live recipe (`installer/ci/live-recipe.sh`).
- Accept `khoj.installer.test` only in TEST-ONLY builds (T1), never in a release.
- When the chosen disk already has a `khoj-root` partition, say "This disk has Khoj OS with a guardian's settings" on
  the erase screen. Asking for that computer's PIN is optional (anyone with the stick can wipe the disk with any other
  tool), but saying it stops a mistaken wipe of a lab PC.

Status: **fixed**.
- `installer/install-into-rootfs.sh` installs the units only as plain files in `/usr/share/khoj-os/installer/units/`.
  `installer/ci/live-finish.sh` enables them in the stick's deployment `/etc`, which an install never copies. Both
  units also have `ConditionPathExists=/dev/disk/by-label/khoj-live`.
- `installer/live.go` `checkLiveStick`: outside `-dry-run`, the binary exits unless `/run/ostree-booted` exists and
  `/sysroot` is the partition labelled `khoj-live`.
- `khoj.installer.test` needs a signed answer file (ed25519, serial, language, expiry; `readAnswer`). Release builds
  have no public key, so they accept none. `installer.yml` makes a one-off key per run and destroys it after signing.
- The erase screen says when the disk already has Khoj OS ("maybe with a guardian's settings and a student's files").
- Tests: `installer/live_test.go` (no key, wrong key, changed answer, expired, no expiry, no file); the `go` job fails
  if any installer unit is in a systemd directory of the commit; `installer/ci/vm-install-test.sh` phase 3 boots the
  installed disk with `khoj.live khoj.session=kiosk khoj.installer.test` and a valid answer file on it, and fails if
  the installer prints anything.

## Wiping or replacing the OS (R1), reviewed at `27cd1ae`

The threat: a student who wants the computer without rules can try to replace Khoj OS, or wipe it so it comes back
"new". With physical access nothing in software stops a disk wipe; the goals are that it needs the firmware password or
a guardian credential, and that the guardian finds out when it happens.

| Path | Today | What to do |
|---|---|---|
| GRUB editor and shell | Fixed (I1): hidden menu, Shift shows it, entries boot, `e` and `c` need a superuser that has no password | Keep `--unrestricted` on normal entries only |
| Recovery entries in GRUB | `778db8b` adds "Khoj recovery" entries, `--unrestricted` (anyone holding Shift can start them); the console asks for the guardian PIN, but see L1 | Any future recovery, reinstall or "safe mode" entry must be restricted (`--users khoj`, no `--unrestricted`) and need a password: a school admin hash made with `grub-mkpasswd-pbkdf2` in a separate file sourced by the header (for example `/boot/grub/khoj-admin.cfg`, written by a root-only tool). Never derive it from the guardian PIN: a 4 to 6 digit PIN hash on an unencrypted disk falls to an offline search in seconds |
| Emergency shells | Root is locked, so systemd's emergency and rescue targets ask for a password that does not exist. `rd.emergency=reboot` and `panic=30` were only added by the first update | Fixed: both are now in the image's own kernel command line (`recipes/khoj-os.yaml`) |
| Booting a USB stick | Open (I4). Secure Boot (`11832b8`) uses the Microsoft-signed shim, so any mainstream Linux live USB still boots, and the root and `/var` partitions are not encrypted or verified | Setup docs and the setup screen: set a firmware (BIOS/UEFI) setup password, turn USB and network boot off or put the internal disk first, then turn Secure Boot on. Longer term: TPM-bound encryption of `/var` (I4). Pin the ESP stub's `search --label khoj-root` to the root partition's UUID at install time, so a USB stick with a partition called `khoj-root` can't be picked instead |
| Update sticks | Good: `khoj-update` mounts any USB file system read-only, `nosuid,nodev,noexec`, and takes only commits signed by the image's keys, bound to the collection and ref, never older than the running one, never a known-bad one | Keep the "no trusted key, no update" rule; never add an option that turns checking off |
| `ostree admin` | Needs root. The student has no shell, no `sudo`, no root password and no polkit rule for OSTree; only `khoj-update` (root, signed commits) deploys | Keep it that way: no polkit action, socket or web API that runs `ostree admin` with input from the kiosk |
| Installer (`installer/`, `00fad57`) | Shows the disk and needs a 3-second hold to erase; refuses the stick it runs from; see N1 | It must never run from a booted Khoj OS (only from its own USB), must show the target disk and ask for a typed confirmation, and when the disk already holds Khoj OS (`khoj-root` label, or an OSTree sysroot) must say so and ask for the guardian PIN or school admin credential, checked against that disk's policyd state. It must never copy an old PIN hash or device token onto a "fresh" install by default |
| Recovery console and USB re-image (`lab/`, `778db8b`) | PIN and a typed YES, but see L1 to L3 | Same rules as the installer. Restoring or resetting must need the guardian PIN (checked against the disk's own state) or a school admin credential, and must not offer a shell, a "skip" or a way to clear the PIN alone. Use the update keys to sign what it writes. Anyone who can boot it can wipe the disk, so the firmware lock above is what really stops a student |
| Guardian "Delete my child's data" (`/v1/erase`, `7203a29`) | Needs the PIN; keeps the PIN, the rules and home or school, so it is not a back door to an unlocked computer. It unlinks from the dashboard, and the dashboard then deletes the computer | The dashboard should keep a short notice ("This computer erased its data and unlinked on <date>") instead of the computer silently vanishing from the list |
| Factory reset (`khoj-lab factory-reset`, from the recovery console) | Needs the console's authorization (L1); wipes `/var`, so the PIN and the dashboard link go, and the dashboard is not told | If one is added: guardian PIN, typed confirmation, it resets to the setup screen (which needs a new PIN) and tells the linked dashboard before it unlinks |

**Fleet reports.** The dashboard shows "seen N ago" and nothing more (`dashboard/internal/web/handlers_osdevices.go:394-399`).
A wiped or replaced computer just stops checking in, or comes back as a new link (with D1, it can even take over the old
entry). Recommended:

- Flag a computer that has not been seen for 2 days (school mode: 3 school days) on the computer list and in the
  guardian's notices.
- Have the device send its OS version (the OSTree commit's `version`), whether Secure Boot is on, and its boot ID with
  each policy fetch, and flag: a version older than the last one seen, Secure Boot turning off, or a relink of a
  computer that was seen recently (D1).
- Counts and versions only: none of this needs anything about what the child does.

## Known limits (by design, for the guardian docs)

These are not bugs, but guardians should be told, so they pick the right settings:

- `blocked_sites` matches host names. Web proxies, translation proxies and mirrors of a blocked site are other names, so
  they open. For a strict list, use `allowed_sites_only` (or exam mode).
- Anyone who can open the PC case, reset the firmware or boot a USB stick has the whole disk until I4's Secure Boot and
  encryption work lands. A firmware password and "boot from internal disk only" close most of that today.
- The family DNS filter is enforced on the device, so it also works on a phone hotspot; filtering done by the home router
  does not.
- A student can lock the guardian out of the PIN screen for up to an hour by typing wrong PINs. Recovery is the admin
  socket (`khoj-policyd ctl`), which needs root.

## Still to review

- New code as it lands; the image items still open (I2, I3, I4, I6, I7, I8, I10, P4).
