# Khoj OS updates (`updates/`)

Offline-first OS updates, on three channels: **canary** (every tested image), **beta** and **stable** (promoted by
hand; promotion moves the channel's ref to the same signed commit). Family and school computers follow `stable`. A
school can choose per lab on the dashboard; beta testers opt in on the Settings page (guardian PIN) or a guardian or
school admin switches it on the dashboard (policy field `update_channel`). A Khoj OS computer looks for a newer version in
this order:

1. **A USB stick** made with `khoj-update-stick` (an `ostree create-usb` repo, plus optional Flatpak apps for sideloading).
2. **A LAN mirror**, for example a school hub: URLs in `/etc/khoj-update/mirrors`, then `http://<gateway>:8750/khoj-update/repo`
   (a hub serving its own Wi-Fi) and the same port on the linked dashboard's host.
3. **The internet**: static deltas on GitHub Pages, `https://roshanasingh4.github.io/khoj-os/repo`.

Every source goes through the same OSTree remote, `khoj`, which checks the GPG signature of each commit against the keys in
`/usr/share/khoj-os/updates/keys/`, the commit's collection and ref binding (`io.github.roshanasingh4.KhojOS`,
`khoj-os/amd64/<channel>`), and that it is not older than the running version. A stick or a mirror only changes the URL, so it can
never switch checking off. Without a trusted key in the image, every update is refused.

**When it checks and downloads.** Every 6 hours with up to an hour of random delay (and 10 minutes after boot), at the
lowest CPU and disk priority. Not at all while a guardian has paused updates. Not from the internet on a metered
connection (NetworkManager's `Metered`, for example a phone hotspot), or outside 22:00 to 06:00 when the guardian chose
night-time downloads. USB sticks and LAN mirrors cost no data, so only the pause applies to them.

**Boot files.** shim, GRUB and the `grub.cfg` stubs on the EFI partition (`secureboot/install-esp.sh`), and the GRUB
theme in `/boot`, are brought up to date once a new version has booted and been confirmed, never from a version that
might still be rolled back. Each file is written to a temporary name, flushed, checked and renamed (shim last), with
firmware variables read-only; the old copies are kept until the next confirmed boot (`khoj-update boot-files
--restore`). The CI test checks both with stand-ins.

**Staged rollout and kill switch.** The signed commit on `khoj-os/amd64/rollout` holds `rollout.conf`, one line per channel:
`<channel> <commit> <percent> <halted>`. A computer takes a new version from the internet or a LAN mirror only if its
bucket (`sha256(machine-id + commit)`, 0 to 99) is below the percent, and never while the channel is halted. Older rollout
commits are refused, so a halt cannot be undone by replaying an old one. Sticks ignore the percent: a teacher chose to
update.

A new version is staged with `ostree admin deploy` and starts at the next boot (after a shutdown, too). khoj-update restarts the computer itself only
when nobody has used the keyboard, mouse or touch screen for 20 minutes, or the computer is outside its allowed time, or a
guardian approves (`khoj-update approve-reboot`). In exam mode it never restarts on its own.

## Boot counting and rollback

- OSTree is set to `sysroot.bootloader=none`, so it only writes Boot Loader Spec entries. After each deploy, khoj-update runs
  `khoj-grub-cfg` (the post-deploy hook; `khoj-update-grub.path` runs it too when someone uses `ostree admin` by hand). It
  writes `/boot/grub/grub.cfg` the way `scripts/install-bootloader.sh` does: it keeps that script's header and writes one
  `menuentry` per entry, newest first, and adds a boot-counting block.
- Staging sets `khoj_trial=2` in `/boot/grub/grubenv`. GRUB counts it down on each boot of the new version. When
  `khoj-update-boot.service` sees the kiosk and the browser running for 20 seconds, it clears the variable: the boot is good.
- A boot that is not good after 300 seconds restarts. Kernel panics (`panic=30`) and failed initramfs (`rd.emergency=reboot`)
  restart too. When the tries are used up, GRUB starts entry 1, the previous version. Then khoj-update removes the broken
  deployment, notes its commit in `/var/lib/khoj-update/bad-commits` and never takes it again.

## Files

| Path | On the device | What it does |
|---|---|---|
| `device/khoj-update` | `/usr/bin/khoj-update` | check, apply, boot, status, idle-watch, mirror-sync (see its header) |
| `device/khoj-grub-cfg` | `/usr/lib/khoj-os/updates/khoj-grub-cfg` | grub.cfg from the BLS entries, with boot counting |
| `device/update.conf` | `/usr/lib/khoj-os/updates/update.conf` | settings; overrides in `update.conf.d/` and `/etc/khoj-update/update.conf` |
| `device/systemd/` | `/usr/lib/systemd/system/` | boot counting (exits once the boot is confirmed), 6-hourly check, USB check, restart policy and idle watch (only while a staged version waits), grub hook, hub mirror |
| `device/90-khoj-update-usb.rules` | `/usr/lib/udev/rules.d/` | starts `khoj-update-usb@<dev>.service` for every USB file system |
| `stick/khoj-update-stick` | `/usr/bin/khoj-update-stick` | makes update sticks (`--channel`); also shares a LAN mirror |
| `serve/` | `/usr/bin/khoj-update-serve` | small read-only HTTP server for a hub's mirror (Go, built by `ci-prebuild.sh`) |
| `keys/*.asc` | `/usr/share/khoj-os/updates/keys/` | the trusted public key(s) (added by the owner, see below) |
| `publish/publish.sh` | CI only | signs and publishes the channels, deltas and the rollout |
| `ci/` | CI only | the QEMU update and rollback test |

## For teachers: making an update stick

On a Khoj OS computer or hub, the stick also gets the reading voices that computer has (`khoj-voices/`), so the
computers it updates can install Hindi and other voices without internet. Elsewhere, add `--voices DIR` with a folder
made by `khoj-tts export-voices DIR`. Hubs serve the same voices to the classroom at `http://<hub>:8750/khoj-voices/`.

You need a Linux PC with `ostree` (`sudo apt install ostree`) and curl, or a Khoj OS hub. Plug in a stick with about 4 GB
free (FAT32 is fine; files already on it are kept), then:

```sh
git clone https://github.com/roshanasingh4/khoj-os && cd khoj-os
updates/stick/khoj-update-stick /media/$USER/STICK         # downloads the newest version, checks it, writes the stick
```

Download once where the internet is good, then make many sticks offline: `khoj-update-stick fetch`, then
`khoj-update-stick /media/$USER/STICK` for each stick. On a Khoj OS hub, `sudo khoj-update-stick /media/...` uses the version
the hub has already checked. `khoj-update-stick serve` shares the downloaded version on the school network.

Plug the stick into each computer while it is on. It checks the update, copies it, and restarts when nobody is using it.

## For the owner: setup

### 1. The signing key (once)

**Done.** The key in use: `updates/keys/khoj-os-updates.asc`, fingerprint
`045F F616 6784 3CFC 0008  08F7 ADC1 AA63 D3C5 B87F` (`045FF61667843CFC000808F7ADC1AA63D3C5B87F`), secret
`KHOJ_SIGNING_KEY`. To check a download by hand: `gpg --show-keys updates/keys/khoj-os-updates.asc`.

One GPG key signs both the OS images (`release/`, `release.yml`) and the OSTree commits here (docs/contracts.md,
"Signing"). Make it on a computer you trust, not in CI. Keep the private key only in the Actions secret and in an offline backup.

```sh
export GNUPGHOME=$(mktemp -d)
gpg --batch --passphrase '' --quick-gen-key 'Khoj OS updates' ed25519 sign never
gpg --armor --export 'Khoj OS updates' > updates/keys/khoj-os-updates.asc          # public: commit this
gpg --armor --export-secret-keys 'Khoj OS updates' > khoj-os-updates.secret.asc    # private: never commit
gpg --list-keys --with-colons | awk -F: '/^fpr/ { print $10; exit }'               # the fingerprint, for the docs
```

- Add `khoj-os-updates.secret.asc` as the repository secret **`KHOJ_SIGNING_KEY`** (Settings, Secrets and variables,
  Actions), store a copy offline, then delete the file and `$GNUPGHOME`.
- Commit `updates/keys/khoj-os-updates.asc`. Images built after that trust it; older images refuse all updates.
- The key has no passphrase because CI signs unattended; the secret is what protects it. It never expires, because a PC
  that stays offline for years must still be able to check a stick. To replace the key, add the new public key to
  `updates/keys/` and publish one update signed with the old key, then switch the secret.
- The publish job checks that the secret's key is one of `updates/keys/*.asc`, and fails if it is not.

### 2. GitHub Pages (once), and the fallback

Settings, Pages, Build and deployment, Source: **GitHub Actions**.

The `pages` job deploys the site; Pages must not be used by
anything else in this repo. Pages sites are limited to 1 GB, so the site holds only commit objects, signatures and static
deltas (from the image's commit, and from the previous one or two versions). The biggest deltas are dropped if they do not
fit; those PCs need a stick.

**If Pages is too small** (deltas that keep being dropped, or Pages limits): serve the full repo from the self-hosted
runner (label `khoj-cache`) instead. Unpack the newest `updates-*` release into a folder there, serve it read-only over
HTTPS behind a CDN (any static host or CDN in front of `khoj-update-serve`, or nginx), and point `INTERNET_URL` at it in
`device/update.conf` (and set `INTERNET_REQUIRE_DELTAS=0`, since that mirror has every object). Because computers check
every signature, the CDN needs no trust. Computers already in use keep the old URL until they install an image or
update with the new `update.conf`, so publish to Pages and the new host side by side for a while.

### 3. Publishing

`.github/workflows/updates.yml`, job `publish`. After each successful integration run it signs the image onto **canary**, but only once the owner sets the
repository variable `KHOJ_AUTO_PUBLISH` to `1` (Settings, Secrets and variables, Actions, Variables); until then
every publish is started by hand (Actions, Updates, Run workflow, publish).
By hand (Actions, Updates, Run workflow, tick **publish**):

| mode | channel | does |
|---|---|---|
| `image` | any | sign the commit inside the image release `image_tag` onto the channel |
| `promote` | `beta` / `stable` | move the channel to the signed head of canary (for beta) or beta (for stable) |
| `rollout` | any | only change the channel's rollout `percent`, or `halt` it (the kill switch) |

For example, promote to stable at `percent` 10, watch the dashboard, then run `rollout` with 50 and 100. If something is
wrong, run `rollout` with **halt**: computers stop taking that channel at their next check, from the internet and from
hubs. A fixed version is published normally (with halt off).

Each run:

1. for `image`, downloads the image release and stops if it is already on the channel; takes the OSTree commit inside it
   (the one the integration workflow tested);
2. for `image`, signs a commit with the same files on `khoj-os/amd64/<channel>`, version `YYYY.MM.DD.<run>`, with the
   channel's previous version as parent and bound to all three channel refs; for `promote`, moves the ref to the same
   commit;
3. makes static deltas to it, without fallback objects: from the image's commit, the channel's last two versions, the
   previous image, and the other channels' heads;
4. signs a new rollout commit;
5. uploads the full repo as release `updates-<version>-<channel>` (`khoj-os-repo.tar.part-*`, `SHA256SUMS`), for update
   sticks, LAN mirrors and the next run; only the three newest `updates-*` releases are kept (not for `rollout`);
6. deploys Pages: `repo/` (deltas, commits, the rollout), `latest.txt`, `rollout.conf` (a readable copy), `keys/`.

Without the secret, the job only prints a notice.

## The CI test (`updates.yml`, jobs `build` and `test`)

1. Builds image v1 from `recipes/khoj-os.yaml` with only the base OS, `updates/` and a test hook (`ci/rootfs-hook/`: a
   throwaway key made for the run, a 1-minute idle wait, 150-second boot confirmation, the runner as the "internet",
   updates paused at first, and a small agent through which the test sets "metered" and "paused").
2. `ci/make-test-update.sh` signs v2 (with a static delta from v1, as a Pages-style site), v3 (on a FAT32 stick image made
   with `khoj-update-stick`) and v4, whose kiosk cannot start (as a LAN mirror).
3. `ci/test-update.sh` boots v1 under KVM, in UEFI and in BIOS mode, and checks on the serial console: paused, nothing is
   downloaded; on a metered connection, nothing is downloaded; then v2 comes over HTTP with the static delta and the
   computer restarts into it on its own; the stick (plugged in through QMP) brings v3; the LAN mirror's v4 fails twice,
   GRUB falls back, v3 removes v4 and skips it from then on.
