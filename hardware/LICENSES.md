# Licences of the hardware support packages (`hardware/`)

Nothing in this table is committed to the repo. `ci-prebuild.sh` downloads every package from Debian's signed archive at
build time. This file is installed in the image as `/usr/share/doc/khoj-os-hardware/LICENSES.md`. Next to it is
`packages.tsv`, which lists the exact Debian packages, their versions and their sha256 sums. Each package's own copyright
file stays at `/usr/share/doc/<package>/copyright`, and that file is the licence that applies.

## Non-free firmware (Debian `non-free-firmware`)

Since Debian 12, firmware that Debian may redistribute but that comes without source code has its own archive
component, `non-free-firmware`. Debian's official installer images include it. Khoj OS takes the same approach: the
image includes this firmware so Wi-Fi, graphics, sound and Ethernet work on common school PCs. Without it, most of
the Realtek, Intel and Atheros Wi-Fi in the target list (`TARGETS.md`) would not work at all.

| Package | What it is for | Licence terms (summary; the copyright file is authoritative) |
|---|---|---|
| `firmware-linux-nonfree` (metapackage), `firmware-misc-nonfree`, `firmware-amd-graphics`, `firmware-intel-graphics`, `firmware-intel-misc`, `firmware-mediatek`, `firmware-nvidia-graphics` | GPU, Ethernet, Wi-Fi and other chip firmware from `linux-firmware` | Per-vendor licences (the `LICENCE.*` and `WHENCE` files of `linux-firmware`). They allow redistribution in unmodified binary form, usually with the licence text included. Most forbid reverse engineering or modification. Some (for example NVIDIA's) allow use only with the matching driver |
| `firmware-realtek` | Realtek Wi-Fi, Bluetooth and Ethernet (`rtl_nic`, `rtlwifi`, `rtw88`, `rtw89`) | Realtek's firmware licence: redistribution in binary form allowed, with the notice; no reverse engineering |
| `firmware-iwlwifi` | Intel Wi-Fi | Intel's firmware licence: redistribution in binary form allowed, with the notice; no reverse engineering, decompiling or disassembly |
| `firmware-atheros` | Qualcomm Atheros Wi-Fi (`ath10k`, `ath11k`, ...) and Bluetooth | Qualcomm Atheros licences (some ISC-like, some binary-only redistribution terms) |
| `firmware-brcm80211` | Broadcom Wi-Fi for `brcmsmac` and `brcmfmac` | Broadcom's firmware licence: redistribution in binary form allowed, with the notice |
| `firmware-intel-sound` | Intel SST audio DSP (Bay Trail, Cherry Trail, Broadwell, Skylake) | Intel's firmware licence |
| `firmware-sof-signed` | Intel Sound Open Firmware, signed by Intel, plus topology files | BSD-3-Clause source (SOF project). The binaries are signed with Intel's key, so they cannot be rebuilt, and Debian puts them in non-free-firmware |
| `intel-microcode` | Intel CPU microcode updates (security and stability fixes) | Intel's "Microcode License Agreement": redistribution in binary form allowed, with the notice; no reverse engineering |
| `amd64-microcode` | AMD CPU microcode and platform firmware | AMD's licence: redistribution in binary form allowed, with the notice |

What this means for Khoj OS:

- **Distributing the image is allowed** under these licences, the same way Debian distributes its installer images.
  The licence and notice files must stay in the image (they do, in `/usr/share/doc/<package>/` and
  `/usr/lib/firmware/`). They must also stay in any image someone builds from this one.
- **These files are not open source.** Nobody can study or change them, and there is no source code to offer. They run
  on the device's chip, not on the CPU as part of Khoj OS (the microcode excepted: the CPU loads it at boot).
- **A school or vendor that sells PCs with Khoj OS** also distributes this firmware. It should read the vendor licences
  in `/usr/share/doc/firmware-*/copyright`. None of them forbids commercial distribution of the unmodified files.
- **A firmware-free image** can be made by building without `hardware/` (or with `packages.txt` trimmed). Expect no Wi-Fi
  on most PCs, slow Ethernet on some Realtek chips, and no sound on SOF laptops.

## Not included

| Package | Why not |
|---|---|
| `broadcom-sta-dkms` (`wl`) | Proprietary. It would have to be built against the image's kernel and shipped as a module, and its licence does not clearly allow that. DKMS cannot run on a read-only OSTree `/usr`. See `TARGETS.md`, "Broadcom chips that need wl" |
| `firmware-b43-installer`, `firmware-b43legacy-installer` | These download Broadcom's firmware from the internet while they install, which an offline, reproducible image cannot do. Debian has no licence to redistribute that firmware |
| `intel-media-va-driver-non-free` | Adds hardware video encoding only, which Khoj OS does not need. `intel-media-va-driver` (in main) decodes |
| HP's proprietary `hplip` plugin, Canon CAPT | Proprietary, downloaded at setup time. Not redistributable |
| `cups-browsed` | Not a licence matter: left out for security (CVE-2024-47176) |

## Free software in `packages.txt`

| Package | Licence |
|---|---|
| `firmware-ath9k-htc` (Debian main) | Built from source: the open-source `open-ath9k-htc-firmware`, Clear BSD and others |
| `wpasupplicant`, `wireless-regdb`, `iw`, `rfkill` | BSD-3-Clause; ISC (regdb); ISC; GPL-2.0+ (util-linux) |
| `usb-modeswitch`, `usb-modeswitch-data` | GPL-2.0+ |
| `alsa-ucm-conf`, `alsa-topology-conf` | BSD-3-Clause |
| `mesa-va-drivers` | MIT |
| `intel-media-va-driver`, `i965-va-driver` | MIT and BSD-3-Clause |
| `cups`, `cups-filters` | Apache-2.0 (CUPS 2.4), GPL-2.0+/LGPL/MIT (filters) |
| `ipp-usb` | BSD-2-Clause |
| `printer-driver-hpcups` (HPLIP, without the plugin) | GPL-2.0+, BSD, MIT |
| `printer-driver-escpr` | GPL-2.0+ |
| `printer-driver-brlaser` | GPL-2.0+ |
| `sane-airscan`, `sane-utils` | GPL-2.0+ |
| `avahi-daemon` (pulled in by `ipp-usb` and `cups`) | LGPL-2.1+ |
| `pciutils`, `usbutils` | GPL-2.0+ |
| `smartmontools` | GPL-2.0+ |
| `nut-client` (Network UPS Tools) | GPL-2.0+ |

The GPL packages come from Debian, and their source is in Debian's archive at the versions `packages.tsv` lists. A
Khoj OS release should point to `https://snapshot.debian.org/` for those exact versions, or keep the source packages
next to the image, as Debian does for its own images (GPL-2.0 section 3).
