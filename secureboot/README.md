# Secure Boot

Khoj OS boots on PCs with Secure Boot turned on, so families and schools never have to turn it off. It uses
Debian's own signed boot chain, unchanged:

| Stage | File on the ESP | Comes from | Signed by | Checked by |
|---|---|---|---|---|
| shim | `EFI/BOOT/BOOTX64.EFI` | `shim-signed` | Microsoft (the third-party "UEFI CA") | the firmware (`db`) |
| GRUB | `EFI/BOOT/grubx64.efi` | `grub-efi-amd64-signed` | Debian | shim (Debian CA built into shim) |
| MokManager | `EFI/BOOT/mmx64.efi` | `shim-helpers-amd64-signed` | Debian | shim |
| kernel | `/boot/ostree/khoj-<hash>/vmlinuz-<ver>` on the root partition | `linux-image-amd64` | Debian | GRUB, through shim's protocol |
| initramfs | next to the kernel | dracut, built in the image | not signed | not checked (see below) |

`grub.cfg` stubs in `EFI/debian/` and `EFI/BOOT/` find the root partition (label `khoj-root`) and load
`/boot/grub/grub.cfg`, which `scripts/install-bootloader.sh` writes from OSTree's boot entries.

The same chain boots with Secure Boot off as well, and the BIOS (i386-pc) GRUB is not affected.

## Files

| File | Runs | Does |
|---|---|---|
| `ci-prebuild.sh`, `ci/trixie-fetch.sh` | runner, in `debian:trixie` | `apt-get download`s the signed packages (hashes checked by apt against Debian's signed Release), unpacks the `.efi` binaries into `out/efi/`, checks the signers with `sbverify` (shim: Microsoft UEFI CA; GRUB and MokManager: Debian), records SBAT and `manifest.tsv`, and builds a local apt repository with `mokutil` in `out/debs/` |
| `install-into-rootfs.sh` | image build, before the OSTree commit | copies the binaries to `/usr/lib/khoj-os/secureboot/` (so every OSTree commit carries its own boot chain), installs `mokutil`, and enables `khoj-secureboot-report.service` |
| `install-esp.sh <deployment> <esp>` | image build, end of `install-bootloader.sh`; later the installer and ESP updates | puts the chain on the ESP from the deployment's `/usr/lib/khoj-os/secureboot/` |
| `rootfs/sb-report`, `rootfs/khoj-secureboot-report.service` | every boot | prints `khoj-os: secureboot: <mokutil --sb-state>` and the kernel lockdown mode to `ttyS0` |
| `ci/boot-test-sb.sh` | `secureboot.yml` | static checks on the image, then a boot under OVMF Secure Boot |

If the prebuild fails (and `KHOJ_STRICT` is not 1), the image is built without the chain and keeps the unsigned
GRUB that `grub-install` wrote, which boots only with Secure Boot off. `secureboot.yml` runs strict.

## CI

`.github/workflows/secureboot.yml`, on ubuntu-24.04 with KVM:

- **chain** (push to `secureboot/`): fetch and check the signed binaries; run `install-into-rootfs.sh` and
  `install-esp.sh` in a trixie container and check the ESP layout and signers.
- **build** (push): starts `build.yml` (its push filter does not include `secureboot/`).
- **boot** (when `build.yml` completes, or by hand): takes its `image-for-test` artifact and
  - checks on a read-only loop mount that `BOOTX64.EFI` is Microsoft-signed, `grubx64.efi`, `mmx64.efi` and every
    kernel under `/boot/ostree` are Debian-signed, and there is no `fbx64.efi`;
  - boots it with `OVMF_CODE_4M.secboot.fd` and a fresh copy of `OVMF_VARS_4M.ms.fd` (Microsoft keys enrolled,
    Secure Boot on) on `q35,smm=on` with secure pflash;
  - requires `khoj-os: kiosk starting` (or `khoj-os: setup starting`, the first-boot setup on a fresh image) and
    `khoj-os: secureboot: SecureBoot enabled` on the serial console, and fails if GRUB says a load was
    `prohibited by secure boot policy`. Debian's signed GRUB refuses modules and also fonts from disk under Secure
    Boot (it sets `lockdown=y`), so `branding/grub/grub-theme.cfg` loads the theme's fonts only when neither `lockdown`
    nor `shim_lock` is `y`.

## What changes with OSTree

- **No GRUB modules from disk.** Debian's signed `grubx64.efi` is one monolithic image with a fixed module list
  (`debian/build-efi-images` in the grub package). Under Secure Boot it refuses to `insmod` anything from
  `/boot/grub/x86_64-efi/`. `part_gpt`, `ext2`, `search*`, `configfile`, `linux`, `serial`, `keystatus`, `efi_gop`,
  `video`, `gfxterm`, `test` and `password_pbkdf2` are built in; **`all_video` is not**, so `grub.cfg` must not depend
  on it under EFI (an `insmod` of a built-in module is a no-op and fine).
- **No `blscfg`.** Debian's GRUB does not have the BLS module Fedora uses, and the signed image could not load it
  anyway. `grub.cfg` stays a generated file with one `menuentry` per OSTree boot entry. Whatever writes it on an
  update (see `docs/review-notes.md`, M7) must use the same rules: built-in commands only, kernel and initramfs paths
  as `/boot/ostree/khoj-<hash>/...` on the root partition.
- **grub.cfg is read from the ESP first.** The signed GRUB's prefix is `/EFI/debian` on the device it was started
  from, so it reads `EFI/debian/grub.cfg` on the ESP, not `/boot/grub/grub.cfg`. The stub there finds the root
  partition and hands over. OSTree's grub2 backend looks at `/boot/grub/grub.cfg` before any `EFI/*/grub.cfg`, so
  the stub does not change which file OSTree treats as the config.
- **Kernel unchanged.** `scripts/ostree-prepare-tree.sh` copies Debian's `vmlinuz` byte for byte into
  `/usr/lib/modules/<ver>/vmlinuz`, and OSTree copies it to `/boot/ostree/...`. Nothing may strip, compress,
  re-link or append to it, or the signature breaks. `boot-test-sb.sh` checks the deployed kernel's signature.
- **Unsigned initramfs is fine.** shim and GRUB verify only PE images (GRUB, the kernel). The dracut initramfs
  with the OSTree module is loaded as data. Kernel modules inside it come from the Debian kernel package and carry
  Debian's module signatures, which the locked-down kernel requires.
- **Kernel lockdown.** With Secure Boot on, Debian's kernel runs in lockdown (integrity) mode: only signed modules
  load (no DKMS or out-of-tree modules), no hibernation, no `/dev/mem`, no unsigned `kexec`. Nothing in Khoj OS needs
  these today; a component that ever needs an out-of-tree module must be raised here first.

## Firmware variables

Nothing in Khoj OS writes firmware variables:

- `grub-install` runs with `--no-nvram`; the chain is on the removable-media path `EFI/BOOT/BOOTX64.EFI`, which every
  UEFI PC tries without a boot entry.
- shim's fallback `fbx64.efi` is left out on purpose: it would create a boot entry and reset the PC on first boot.
- No `efibootmgr`, no key enrolment, no MOK enrolment.

shim itself keeps its own state, as on every Debian, Ubuntu or Fedora PC: it mirrors the MOK lists into volatile
variables and may raise its `SbatLevel` revocation variable when a newer shim boots. That is standard shim
behaviour, not something these scripts do, and it cannot brick a PC (an old shim may then refuse to boot, which is
the point of SBAT). An installer that wants a named boot entry may add **one standard `Boot####` entry** pointing at
`\EFI\BOOT\BOOTX64.EFI`; nothing more.

## Later: our own signed shim

Not needed now, because Debian's chain boots an unmodified Debian kernel with any initramfs and any root
filesystem, and Khoj OS changes neither GRUB nor the kernel. We would need our own shim (through the
[shim-review](https://github.com/rhboot/shim-review) process, then Microsoft signing) only if we:

- patch or rebuild the kernel or GRUB (for example a Khoj kernel config, a GRUB with `blscfg`, or systemd-boot / a
  UKI signed by us), or
- need to sign our own kernel modules.

The path then:

1. A Khoj Secure Boot CA, its private key in an HSM (or at least offline, with a documented ceremony); a separate
   signing key for GRUB/kernel/UKIs, rotated, with revocation planned through SBAT (`khoj` generation numbers).
2. Build shim reproducibly from an upstream release with the CA certificate embedded and our SBAT entry; NX
   compatibility; no custom patches if possible.
3. Open an issue in `rhboot/shim-review` with the questionnaire (who we are, key handling, how we respond to
   CVEs such as BootHole, what we sign, reproducible build steps). Reviewers usually ask for a track record and
   for two named people with verifiable identities; accepted reviews can take months.
4. Submit the reviewed shim to Microsoft's UEFI signing service (needs an EV code-signing certificate and a
   hardware-dev-center account).
5. Ship it on the ESP with the same layout as now; keep Debian's chain as the fallback until the new one is proven
   on real lab PCs.

Until then, the costs (key custody, review, response to every boot CVE) buy nothing for Khoj OS users.

## Known gaps

- **ESP updates on the device.** Each OSTree commit carries its own chain in `/usr/lib/khoj-os/secureboot/`, but
  nothing copies a newer shim/GRUB onto the ESP after an update yet. When SBAT revokes an old GRUB, the ESP must be
  updated before the old one is refused. The update path (M7) should run `install-esp.sh <new deployment> /boot/efi`
  after a successful deploy (copying `BOOTX64.EFI` last, via a temporary name, as the script does).
- **Two disks labelled `khoj-root`** (for example a USB installer and an installed disk): the stub and `grub.cfg`
  both pick the first match. The installer should give the installed root a unique label or switch both to UUIDs.
- **TPM-bound `/var` encryption** (security review I4) can now use PCR 7 (Secure Boot state), since the chain is
  measured with Secure Boot on.
