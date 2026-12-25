# Khoj OS installer (`installer/`)

The live USB stick, and the installer that puts Khoj OS from the stick onto a PC's disk.

## Making a stick

1. Download the `khoj-os-live-usb` artifact from a run of the **installer** workflow. It holds `khoj-os-live-usb.img.zst`.
2. Unpack it with `zstd -d`, then write the `.img` to a USB stick of **16 GB or more**. Use balenaEtcher, Rufus in
   "DD image" mode, or `dd`. Writing the image erases the stick.
3. Start the PC from the stick (boot menu key, often F12, F11, F9 or Esc). The stick starts in UEFI and in BIOS
   (legacy) mode. With Secure Boot on, it starts only if the image carries the signed boot chain from `secureboot/`;
   otherwise turn Secure Boot off in the firmware settings.

The stick opens on the **Try Khoj OS / Install Khoj OS** screen, in any of the eight languages (picker on the first screen).

- **Try** opens the normal Khoj OS screens from the stick. Everything written to `/var` (the setup, the books, the
  browser profile) stays in memory and is gone at the next start. Nothing on the PC's disks changes.
- **Install** walks through: choose the disk, confirm the erase by holding a button for 3 seconds, the copy, done.
  After the restart the PC starts into Khoj OS's first-boot setup (`/setup/`).

## What the install does

All of it is in `internal/job/job.go`, on the one disk the person chose:

1. Checks the disk again (same disk, same partitions, not mounted, not the stick) and opens it with `O_EXCL`, which
   the kernel refuses if any part of it is in use.
2. Writes a fresh GPT (`internal/gpt`, no partitioning tool needed): BIOS boot (1 MiB), EFI (256 MiB, FAT32,
   label `EFI`), root (the rest, ext4, label `khoj-root`). The same layout as the image.
3. `ostree admin init-fs` and `os-init khoj`, copies the stick's OSTree remote config, then
   `ostree pull-local --untrusted` of the stick's own commit (every object is checked, so a worn stick can't make a
   broken install).
4. `ostree admin deploy` with the stick's kernel arguments minus the live-only ones (`khoj.live`, `root=`,
   `ostree=`, the test flag) and `root=UUID=<new root>`. Writes the deployment's `/etc/fstab` (root and the EFI
   partition, as the image's).
5. Runs the image's own `scripts/install-bootloader.sh`, unchanged (shipped as
   `/usr/lib/khoj-os/installer/install-bootloader.sh`): GRUB for UEFI on the removable path
   (`\EFI\BOOT\BOOTX64.EFI`) and for BIOS, and `grub.cfg` from OSTree's boot entries.
6. Runs `secureboot/install-esp.sh` (also shipped next to the installer) to put the signed shim and GRUB on the EFI
   partition, when the image has them.
7. On UEFI machines, writes one "Khoj OS" `Boot####` variable for `\EFI\BOOT\BOOTX64.EFI` through efivarfs,
   first in `BootOrder` (the image has no `efibootmgr`). A reinstall reuses its own entry; other entries are kept.
   This is the only firmware variable the installer writes. If it fails the install still succeeds: firmware boots
   the removable path on its own.
8. Unmounts and syncs.

## Safety

- Only the disk named in the request is ever opened or written, and only if it matches the fingerprint the screen
  showed (path, size, model, serial and every partition). Partition devices are checked in sysfs to belong to it.
- Refused, in the list and again on the server: the stick the installer runs from (it backs `/sysroot`, or it is
  the kernel's `root=`, or it carries the `khoj-live` label), any disk with a mounted partition or swap, disks in an
  active LVM, RAID or encrypted volume, read-only disks, and disks under 15 GB.
- The install request must carry `confirm: "erase <path>"`, which the screen sends only after the 3-second hold.
- Restart and power off are refused while an install runs.
- The server listens on `127.0.0.1:8746` only, answers only a loopback `Host`, and takes writes only as JSON from
  its own origin. It never uses the network.

## Dry run and the unattended test

- `khoj-installer -dry-run` never writes anything: it says what it would do and pretends to copy.
  `-lsblk-json installer/testdata/lsblk.json` gives it a made-up set of disks (the stick, Windows, Linux, a mounted
  stick, a small card, a blank disk). `-dry-run-fail-at copy` pretends a step fails, for the error screen.
- `-dry-run -test <serial>:<language code>` walks the screens unattended against the made-up disks.
- On a real stick, `khoj.installer.test` on the kernel command line does nothing without a signed answer file
  (`/khoj-installer-answer.json` on the stick, naming the disk serial and language, with an expiry) that matches
  the public key built into that binary. Release builds have no key. The CI makes a one-off key per run, signs
  answers for its virtual disk `KHOJTEST01` only, and destroys the key. The screens then walk themselves through
  every step, choosing only that disk, and announce each screen on the serial port. The server checks everything
  exactly as for a person.
- The installer never runs on an installed PC: its units are activated only in the stick's own `/etc` (see
  `docs/contracts.md`), and the binary refuses to run unless the system booted from the `khoj-live` partition.

## Files

| Path | What it is |
|---|---|
| `main.go`, `server.go` | `khoj-installer`: flags, the HTTP API for the screens, the guard |
| `internal/disk` | lsblk, what is on each disk, which disks may be chosen |
| `internal/gpt` | GPT writer and reader |
| `internal/job` | The install steps, dry run, the UEFI boot entry |
| `www/` | The screens (Abhrak, `/shared/` design system), built into the binary; strings in `www/i18n/<code>.json`, all eight languages |
| `systemd/` | `khoj-installer.service`, `khoj-live-overlay.service`, the kiosk drop-in |
| `sbin/khoj-live-overlay` | Live session: `/var` changes stay in memory |
| `ci-prebuild.sh`, `install-into-rootfs.sh` | Component hooks (docs/contracts.md) |
| `ci/live-recipe.sh`, `ci/live-finish.sh` | The stick's debos recipe, derived from `recipes/khoj-os.yaml` |
| `ci/vm-install-test.sh`, `ci/screens.mjs` | CI: install in QEMU and boot the result; screenshots of every screen |

The installer is in every Khoj OS image (it is how the stick and the installed system stay the same OSTree
commit), but its units start only with `khoj.live` on the kernel command line, so an installed PC never runs it.

## Not in version 1

**Dual boot (keeping Windows).** Version 1 always takes the whole disk. The plan for keeping Windows:

1. Offer it only on GPT disks booted in UEFI mode, with an NTFS partition that has room to give, and only when
   Windows is not hibernated or using Fast Startup and BitLocker is off (the NTFS "dirty" and hibernation flags,
   and the BitLocker signature, are checked; otherwise the screen says what to do in Windows first).
2. A size slider for Khoj OS (at least 16 GB), then `ntfsresize` (needs `ntfs-3g` in the image) and a GPT update
   that moves no other partition.
3. Reuse the existing EFI partition: shim and GRUB in their own folder, a "Khoj OS" boot entry, and a Windows entry in
   `grub.cfg` that chainloads `\EFI\Microsoft\Boot\bootmgfw.efi`. No BIOS boot partition is created.
4. The erase screen becomes a "shrink" screen listing exactly what changes, with the same hold to confirm.

Also later: installing onto disks smaller than 15 GB with a smaller layout, an
ISO image for tools that need one, and carrying the language chosen in the installer into first-boot setup.
