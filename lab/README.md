# khoj-lab: school-lab resilience

School computer labs break for the same few reasons: students (or malware) change things, the power goes off without
warning, and there is nobody to repair or reinstall a PC. `lab/` makes a Khoj OS PC put itself right again by
restarting, survive power cuts, and be recovered or reinstalled by a teacher without IT help.

Everything is installed into the image by `lab/install-into-rootfs.sh` (only under `/usr`). Lab mode is **off** by
default, so homes and the release image behave as before until a school turns it on.

| Part | What it does | Files |
|---|---|---|
| Lab mode | A clean student home and `/etc` on every start; a kept "My work" folder | `khoj-lab boot`, `etc-reset`; `khoj-lab-boot.service`, `khoj-lab-etc.service` |
| Power cuts | Safe disk settings, automatic disk repair, clean kiosk restart, UPS shutdown | `khoj-lab fs-health`, `kiosk-recover`, `ups-*`, `khoj-ups.service`, `sysctl.d/60-khoj-lab.conf` |
| Recovery | GRUB entries: previous version, Khoj recovery, disk check; a bilingual recovery console | `khoj-lab grub-update`, `recovery`, `reimage`, `khoj-recovery.target` |
| Mass imaging | One teacher PC images a lab: USB sticks or over the LAN | `imaging/khoj-lab-imaging`, [imaging/README.md](imaging/README.md) |

`khoj-lab help` lists the commands (root only). `khoj-lab status` shows what is on.

## Lab mode ("deep freeze")

Turned on by the device policy (`"lab_mode": true`, set on the dashboard or in the guardian screen; see
[docs/contracts.md](../docs/contracts.md)), or by root with `khoj-lab mode on`. Both write `/var/lib/khoj-lab/lab.conf`.
It applies from the next start. On every start in lab mode:

- **Home.** `/var/home/student` is replaced by a fresh copy of `/usr/lib/khoj-lab/home-template/` plus the school's own
  `/var/lib/khoj-lab/home-template/`, before the kiosk or any user service starts. Anything else the student account
  left in `/var` (temp files, lingering user services) is deleted too. The reset is a copy on disk, not a tmpfs, so a
  4 GB PC does not spend RAM on browser caches; a power cut during the reset is finished at the next start.
- **Who.** The `student` account, the school kiosk user. Family profiles (`profiles/`, users `kp-*`) are for homes and are
  not reset. Everything else in the home is temporary in lab mode. life-skills keeps its My Documents in
  `~/My work/My Documents` in lab mode, so it stays with My work.
- **My work.** `~/My work` is a bind mount of `/var/lib/khoj-lab/my-work` and survives restarts (`MY_WORK=off` turns it
  off). It is per computer: the seat a student uses. With `MY_WORK=usb` it is copied to any USB stick that has a folder
  called `Khoj My work` at the top (into `Khoj My work/<computer name>/`); sticks without that folder are left alone.
  With `MY_WORK=hub` it is copied to the hub every 10 minutes (provisional, needs the hub of M6; see the contract).
  The hub copy leaves out `My Documents` (it can hold scans of Aadhaar cards or certificates); the USB copy keeps it.
- **/etc.** The OS in `/usr` is already read-only (OSTree). OSTree keeps the pristine `/etc` of the deployment in
  `/usr/etc` and merges local changes on every update; `ostree admin config-diff` lists those changes and
  `khoj-lab-etc.service` undoes them early in the start. Kept: machine identity and accounts
  (`etc-keep-base.conf`), and settings made on purpose: Wi-Fi networks, the files khoj-policyd writes, host name, time
  zone (`etc-keep-lab.conf`, plus `/var/lib/khoj-lab/etc-keep.conf` for local additions). `khoj-lab etc-diff` shows what
  the next start would undo.

## Power cuts

- **Disk.** The root filesystem is ext4 with its journal and the default ordered data mode. `khoj-lab fs-health` (every
  start) checks that, sets "remount read-only on errors" in the superblock (stop writing rather than spread damage),
  and warns about unsafe mount options. `vm.dirty_expire_centisecs=1000` writes changed data within about 10 s.
- **Automatic repair.** Every deployment boots with `fsck.repair=yes` (added once with `ostree admin kargs
  edit-in-place`, so OSTree carries it into every update), so a check after a power cut repairs what it finds instead
  of stopping at an emergency shell that nobody in a lab can use. When the disk has recorded errors, or once a month,
  the next start is a full check (`fsck.mode=force`) with repair.
- **Kiosk.** Before every kiosk start, `kiosk-recover` removes stale browser profile locks, clears the "crashed" exit
  state (no restore prompt) and drops settings files a power cut left empty.
- **UPS.** With a USB UPS plugged in, Network UPS Tools (driver, `upsd` on 127.0.0.1, `upsmon`) watches it. On battery
  the shell shows a notice; on low battery `ups-shutdown` shows **"Saving your work…" / "आपका काम सहेजा जा रहा है…"**,
  gives apps a few seconds to save, then shuts down cleanly and asks the UPS to switch off (so the lab starts again by
  itself when the power returns, if the PCs are set to power on after power loss). Drivers tried: `usbhid-ups`, then
  `nutdrv_qx` and `blazer_usb` (the Megatec/Q1 protocol of many low-cost UPSes). The image has no NUT package, so
  `lab/ci-prebuild.sh` downloads it from Debian trixie, verified against the signed archive, and the install hook
  unpacks only the programs, libraries and udev rules into `/usr`.

Notices reach the student through the shell (`/run/khoj-notify/*.json`, a new contract for `web/`). Until the shell shows
them, they appear in the journal, on the serial console and on the boot splash during shutdown.

## Recovery

`grub.cfg` is written by `updates/` (`khoj-grub-cfg`: one entry per OSTree deployment, newest first, so entry 1 is the
previous version, plus boot counting). `khoj-lab-grub.service` appends its own block after those entries, generated from
the OSTree boot entries and added again whenever they change (at start, at shutdown and when `/boot/loader` changes):

| Entry | |
|---|---|
| Khoj recovery | `systemd.unit=khoj-recovery.target` on the default deployment (and "Khoj recovery: previous version"). |
| Khoj OS: check and repair the disk | `fsck.mode=force fsck.repair=yes`. |

All entries are `--unrestricted` (the menu is locked against editing, but every entry boots). Press Esc right after power-on (or hold Shift)
to see the menu. `khoj-lab boot-once rollback|recovery|repair` picks an entry for the next start only (`khoj_next` in
`grubenv`, cleared once the system is up); `rollback` picks entry 1, the previous deployment.

Khoj recovery is a text console on the PC screen (and the serial port). It asks for the **parent or teacher PIN** (khoj-policyd's guardian PIN, set when the PC was first started), checked by
khoj-policyd with its wrong-PIN limit. Only a PC that was never set up (no khoj-policyd settings or dashboard link on
its disk, decided from the disk) accepts a **key combination** typed on the PC's own keyboard instead: hold Ctrl, press
K, then R. On a PC that was set up, when khoj-policyd does not answer within 45 seconds or reports damaged settings,
the PIN (or the school admin PIN) is checked against the hash on the disk by `khoj-lab-pincheck` ([pincheck/](pincheck),
with its own wrong-PIN limit). If no hash can be read either, it never falls back to the key combination: it offers
only a signed re-image (3), restart and turn off. Every
action is explained and needs YES or HAAN, in English and Hindi (Hindi in Latin letters on the PC's text console, which
has no Devanagari font; in Devanagari elsewhere).

1. **Go back to the previous version** (`ostree admin set-default`, or a one-time start of it).
2. **Factory reset**: at the next start `/var` is erased early (files, settings, Wi-Fi, the parent or school link),
   `/etc` reset and a new machine id made, keeping the OS and the books (`var-keep.conf`; the books in the image are in
   read-only `/usr`). It can turn the PC off instead of restarting, to clone its disk to other PCs. Just before, khoj-policyd
   tells a linked parent dashboard (which erases this computer) and the school; if it can't, the console says so and
   the reset goes on.
3. **Put Khoj OS on this computer again from a USB stick**: from a release image on a stick, next to the release's
   `SHA256SUMS` and `SHA256SUMS.asc`; only images signed with the Khoj OS key (`updates/keys/khoj-os-updates.asc`,
   installed in `/usr/share/khoj-os/updates/keys/`) are written. Shown as "not ready yet" until a stick with a signed
   image is plugged in. The disk is chosen by number from a list that gives each internal disk's size and what is on
   it ("has Windows", "has Khoj OS", "looks empty"), the next screen names what will be lost, and YES confirms. The disk the PC is running from (start
   from the Khoj USB stick for that), USB and removable disks and the source are never listed. The copy gets its own machine id and a
   factory reset on first start.
4. **Check and repair the disk**, 5. restart, 6. turn off.
7. **Get a newer Khoj OS from the school's computer** over the LAN, through `khoj-update` and its signature checks (see
   [imaging/README.md](imaging/README.md)). Shown as "not ready yet" without khoj-update or a trusted key.

## Tests

[`.github/workflows/lab.yml`](../.github/workflows/lab.yml) builds the image with the image build's recipes and scripts,
unchanged, plus a test-only hook (`ci/test-hook`: a root command channel and a simulated UPS). `ci/second-deployment.sh`
adds a second OSTree deployment so there is a previous version, and rewrites the menu with the image's
`scripts/install-bootloader.sh`. `ci/lab-test.sh` then boots it in QEMU with KVM and checks: lab mode wipes a file in home
after a restart (and keeps My work and fstab, undoes `/etc` changes); after QMP `quit` in the middle of disk writes, a cold
start comes up with the kiosk and no filesystem errors; the rollback entry starts the previous deployment. Information
checks: the recovery console, and the UPS notices and clean power-off.

Security checks (from the security review, L1 to L3): `go test` for `pincheck/`; `ci/static-checks.sh` signs test
checksums with throw-away keys (`ci/test-keys.sh`) and checks that only the trusted key's signature is accepted and
that nothing in `lab/` turns OSTree signature checks off; in the VM, with khoj-policyd stopped, recovery refuses the key
combination and checks the PIN against the disk; the network install refuses an unsigned repo served by the runner;
and the USB re-image (a USB stick and a spare disk attached to the VM) refuses an unsigned image, one signed by an
untrusted key and one changed after signing, and writes a signed one. The test image is never uploaded.
