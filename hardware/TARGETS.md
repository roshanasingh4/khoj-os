# Hardware targets

This page lists the PCs and chips that Khoj OS has to work on, which driver and firmware package each one uses, and what
is known not to work. It is a starting list. Volunteers' reports from real PCs (`REPORTING.md`) confirm or correct it.

- **Kernel:** Debian 13 (trixie), Linux 6.12 LTS (`linux-image-amd64`).
- **Firmware and drivers:** the packages in `packages.txt`, installed by `install-into-rootfs.sh` (licences in
  `LICENSES.md`).
- **Status words:**
  - **works:** in-kernel driver, with firmware in the image.
  - **quirk:** works, but some models need a setting.
  - **no:** cannot work in the image as it is.
- **How sure we are:** the model lists are based on what usually turns up in Indian school labs and refurbished stock.
  Treat them as "commonly seen" until reports confirm them. The chip and driver facts come from the kernel and Debian.

## Where school PCs come from

| Source | What usually arrives | Main risks |
|---|---|---|
| **State ICT@School / Samagra Shiksha ICT labs** (tender, often BOOT/BOO with a vendor) | <ul><li>Branded or assembled desktops: Acer Veriton, HCL, Lenovo ThinkCentre and Dell Vostro or OptiPlex.</li><li>Intel Core i3 or Pentium, H61/H81/H110/H310 chipsets, 4 GB.</li><li>Realtek RTL8111 Ethernet and Realtek ALC662/ALC887 sound.</li><li>Some labs also have multi-seat "N-computing" terminals and a projector.</li></ul> | <ul><li>Legacy BIOS on older lots, Secure Boot on newer ones.</li><li>Often no Wi-Fi.</li><li>Multi-seat terminals are out of scope.</li></ul> |
| **Refurbished business desktops** (2012-2018; the cheapest good PCs in India, and common in labs that NGO programmes such as Computer Shiksha help set up) | <ul><li>Dell OptiPlex 3010-7060, Lenovo ThinkCentre M72e-M920 (SFF and Tiny), HP Compaq 6200/8300 Pro, HP ProDesk 400/600 G1-G4 and EliteDesk 800 G1-G4.</li><li>Intel HD 2000 to UHD 630, Intel or Realtek Ethernet.</li></ul> | <ul><li>Secure Boot is on by default on 2013+ models.</li><li>The Wi-Fi card is often missing, so a USB dongle gets added.</li></ul> |
| **Budget laptops** (Acer Aspire 3/5 and Extensa, Lenovo IdeaPad 1xx/3xx and V-series, HP 14/15 and 240/250, Dell Inspiron 35xx) | <ul><li>Intel Celeron N3350/N4000/N4020, Pentium Silver, Core i3, or AMD A6-9225/A9-9425 or Ryzen 3.</li><li>Realtek, Qualcomm Atheros or Intel Wi-Fi.</li><li>I2C touchpads.</li></ul> | <ul><li>Wi-Fi chip variety, and Broadcom on 2013-2015 models.</li><li>SOF audio and digital microphones on 2019+ models.</li><li>Tap-to-click.</li></ul> |
| **Very cheap Atom laptops and 2-in-1s** (Bay Trail and Cherry Trail, 2015-2018, sold in education schemes) | <ul><li>Atom Z3735F/x5-Z8350, 2 GB, eMMC.</li><li>RTL8723BS SDIO Wi-Fi.</li><li>Silead touchscreens.</li></ul> | <ul><li>**32-bit UEFI** (see "Boot firmware" below).</li><li>2 GB of RAM.</li><li>SST/SOF audio with ES8316/RT5640 codecs.</li></ul> |
| Out of scope | <ul><li>Raspberry Pi and other ARM boards (Atal Tinkering Labs).</li><li>32-bit-only CPUs (Atom N270/N280 netbooks, Pentium 4 without x86-64).</li><li>Multi-seat terminals.</li></ul> | Khoj OS is amd64 only. |

## Desktops: the models we expect most

These are the onboard parts these families usually have. Variants differ, so the report is what counts.

| Family | Years | CPU and graphics | Ethernet (usual) | Notes |
|---|---|---|---|---|
| Dell OptiPlex 390/790/990 | 2011 | Sandy Bridge, HD 2000/3000 | Intel 82579LM (e1000e), Broadcom (tg3) on some | Mostly BIOS. VA-API: i965 |
| Dell OptiPlex 3010/7010/9010 | 2012 | Ivy Bridge, HD 2500/4000 | Intel 82579LM, Broadcom (tg3) on some 3010s | i965 |
| Dell OptiPlex 3020/7020/9020 | 2013-14 | Haswell, HD 4400/4600 | Intel I217-LM (e1000e) | Secure Boot on. i965 |
| Dell OptiPlex 3040-7060 | 2015-18 | Skylake to Coffee Lake, HD 530 to UHD 630 | Intel I219-LM/V (e1000e) | UEFI only on many. iHD |
| Lenovo ThinkCentre M71e/M72e/M73 | 2011-14 | Sandy Bridge to Haswell | Realtek RTL8111 (r8169, `rtl_nic` firmware) or Intel | |
| Lenovo ThinkCentre M83/M93p | 2013-14 | Haswell | Intel I217-LM | Tiny models have Intel 7260 Wi-Fi |
| Lenovo ThinkCentre M700-M920 (incl. Tiny) | 2015-18 | Skylake to Coffee Lake | Intel I219 | Tiny models have Intel 3165/8260/9560 Wi-Fi |
| HP Compaq 6200/8200/6300/8300 Pro | 2011-12 | Sandy and Ivy Bridge | Intel 82579LM | |
| HP ProDesk 400 G1-G5 | 2013-18 | Haswell to Coffee Lake | Realtek RTL8111 (some Intel) | |
| HP ProDesk 600 / EliteDesk 800 G1-G4 | 2013-18 | Haswell to Coffee Lake | Intel I217/I219-LM | Mini models have Intel or Realtek Wi-Fi |
| Acer Veriton, HCL, assembled tender PCs | 2012-20 | Core i3 or Pentium on H61/H81/H110/H310 | Realtek RTL8111/8168 | The most common lab PC. Often BIOS. Realtek ALC6xx/8xx sound |
| Core 2 era lab PCs (G31/G41 chipsets) | 2008-11 | Intel GMA 3100/X4500 | Realtek RTL8101/8111, Atheros AR8131/8132 (atl1c) | i915 works, no VA-API. 2 GB machines are too slow for the tutor |

All of these use Intel HDA sound with a Realtek codec (`snd_hda_intel`, no firmware needed).

## Graphics

| GPU | Typical PCs | Kernel driver | Video decoding (VA-API) | Status |
|---|---|---|---|---|
| Intel GMA 3100/X4500 (G31/G41/G45) | Core 2 lab PCs | i915 | none (i965 decodes only MPEG-2 on G45) | works (slow) |
| Intel HD 2000/3000 (Sandy Bridge), HD 2500/4000 (Ivy Bridge) | 2011-2013 desktops | i915 | `i965-va-driver` (H.264) | works |
| Intel HD 4400/4600 (Haswell) | 2013-2014 | i915 | `i965-va-driver` | works |
| Intel HD 5500/6000 (Broadwell), HD 510-530 (Skylake), HD 610-630 and UHD 620/630 (Kaby Lake, Coffee Lake) | 2015-2019 | i915 | `intel-media-va-driver` (iHD; `i965` also works up to Coffee Lake) | works |
| Intel HD 400/500/505, UHD 600/605 (Celeron N3050 to N4120) | budget laptops | i915 | iHD | works |
| Intel UHD and Iris Xe (Ice Lake and later), Alder Lake-N (N100/N200) | 2020+ | i915 (the firmware is in `firmware-intel-graphics`) | iHD | works |
| AMD Radeon HD 6000-8000 / R2-R7 APUs (Kabini, Beema, Carrizo), Stoney Ridge (A6-9220, A9-9425) | 2013-2019 budget laptops | radeon or amdgpu (firmware in `firmware-amd-graphics`) | `mesa-va-drivers` | works |
| AMD Ryzen APUs (Vega, RDNA2) | 2019+ | amdgpu | `mesa-va-drivers` | works |
| NVIDIA GT 210/610/710/730 add-in cards | assembled PCs | nouveau (firmware in `firmware-nvidia-graphics`) | mostly none | works for the desktop. No reclocking on Kepler and later, so slow |
| No usable driver (very old or unknown GPU) | | simpledrm (firmware framebuffer) | none | works at the firmware's resolution, software rendering only |

The kiosk sets `WLR_RENDERER_ALLOW_SOFTWARE=1`, so Cage still starts when only a framebuffer is there. The AMD and
NVIDIA drivers are kept out of the initramfs (`dracut/90-khoj-hardware.conf`) and load from the OS. This keeps the
initramfs small for BIOS-booted PCs with hard disks. Intel (i915) stays in.

## Wi-Fi

`wpasupplicant` and `wireless-regdb` come from `packages.txt`. `rootfs.yaml` installs NetworkManager without recommends,
which would otherwise leave the supplicant out, and no WPA network would work.

### Built-in (PCIe, M.2, SDIO)

| Chip | Where it turns up | Driver | Firmware package | Status |
|---|---|---|---|---|
| Realtek RTL8188CE, RTL8192CE, RTL8723AE | 2011-2013 laptops | rtlwifi (`rtl8192ce`, `rtl8723ae`) | firmware-realtek | works |
| Realtek RTL8723BE | 2014-2017 HP, Lenovo and Acer | `rtl8723be` | firmware-realtek | **quirk:** weak signal on single-antenna models. The fix is `options rtl8723be ant_sel=2` (or `1`). Not set by default |
| Realtek RTL8723DE | 2017-2020 budget laptops | `rtw88_8723de` | firmware-realtek | works |
| Realtek RTL8723BS (SDIO) | Atom tablets and 2-in-1s | `rtl8723bs` (staging) | firmware-realtek | works |
| Realtek RTL8821AE | 2015-2017 | `rtl8821ae` | firmware-realtek | works |
| Realtek RTL8821CE | 2018-2021 budget laptops (very common) | `rtw88_8821ce` | firmware-realtek | **quirk:** some models drop the link with PCIe power saving. The fix is `options rtw88_pci disable_aspm=1` |
| Realtek RTL8822BE, RTL8822CE | 2018-2021 | `rtw88_8822be`, `rtw88_8822ce` | firmware-realtek | works |
| Realtek RTL8852AE/BE/CE, RTL8851BE | 2021+ laptops (RTL8852BE is very common) | `rtw89` | firmware-realtek | works |
| Intel Centrino N-130, N-2230, Advanced-N 6205/6235 | 2011-2013 | iwlwifi (iwldvm) | firmware-iwlwifi | works |
| Intel Wireless-AC 3160, 3165, 3168, 7260, 7265, 8260, 8265 | 2014-2018 (ThinkCentre Tiny, laptops) | iwlwifi (iwlmvm) | firmware-iwlwifi | works |
| Intel Wireless-AC 9260, 9461, 9462, 9560 | 2018-2020 | iwlmvm | firmware-iwlwifi | works |
| Intel Wi-Fi 6 AX101, AX200, AX201, AX210, AX211 | 2019+ | iwlmvm | firmware-iwlwifi | works |
| Qualcomm Atheros AR9285, AR9287, AR9485, AR9462, AR9565 (QCA9565) | 2010-2016 | `ath9k` | none needed | works |
| Qualcomm Atheros QCA9377, QCA6174 | 2016-2020 Acer, Dell, HP, Lenovo (very common) | `ath10k_pci` | firmware-atheros | works. Some QCA9377 laptops are reported to lose Wi-Fi after suspend |
| Qualcomm QCA6390, WCN6855 | 2020+ | `ath11k_pci` | firmware-atheros | works |
| MediaTek MT7921, MT7922 (AMD RZ608/RZ616) | 2021+ AMD laptops | `mt7921e` | firmware-mediatek | works |
| Broadcom BCM43224, BCM43225, BCM4313 | 2010-2013 | `brcmsmac` | firmware-brcm80211 | works (BCM4313 is weak) |
| Broadcom BCM43602, BCM4350, BCM4356 | 2015+ | `brcmfmac` | firmware-brcm80211 | works |
| Broadcom BCM4311, BCM4312, BCM4318, BCM4321, BCM4322 | 2007-2011 | `b43`, `b43legacy` | **not packaged**: `firmware-b43-installer` downloads Broadcom's firmware while it installs | no. Use a USB dongle, or see "Broadcom" below |
| **Broadcom BCM43142** (14e4:4365), **BCM4352** (14e4:43b1), **BCM4360** (14e4:43a0) | 2013-2015 HP, Lenovo and Dell budget laptops | only the proprietary `wl` | (none) | **no** in the image. See "Broadcom" below |

### USB dongles (the usual fix for a desktop without Wi-Fi)

| Chip | Typical dongles | Driver | Firmware package | Status |
|---|---|---|---|---|
| Realtek RTL8188EU/ETV | TP-Link TL-WN725N v2/v3, many "150 Mbps nano" dongles | `rtl8xxxu` | firmware-realtek | works |
| Realtek RTL8188FTV/FU | the cheapest no-name dongles | `rtl8xxxu` | firmware-realtek | works |
| Realtek RTL8192EU | TP-Link TL-WN822N v4/v5 | `rtl8xxxu` | firmware-realtek | works |
| Realtek RTL8811CU, RTL8821CU | many "600 Mbps AC" dongles | `rtw88_8821cu` | firmware-realtek | works. These often show up as a "driver CD" first; `usb-modeswitch` switches them |
| Realtek RTL8812BU, RTL8822BU | TP-Link Archer T3U, T4U v3 | `rtw88_8822bu` | firmware-realtek | works |
| **Realtek RTL8811AU, RTL8812AU, RTL8821AU** | TP-Link Archer T2U, T2U Plus, T4U v1/v2 | `rtw88_8821au`/`8812au` exist only from Linux 6.14 | firmware-realtek | **no** on Linux 6.12. Needs a newer kernel. Do not buy these for Khoj OS |
| MediaTek MT7601U | cheap "150 Mbps" dongles | `mt7601u` | firmware-misc-nonfree or firmware-mediatek (both in the image) | works |
| MediaTek MT7610U, MT7612U, MT7921AU | TP-Link Archer T2UH, Netgear A6210, AX dongles | `mt76x0u`, `mt76x2u`, `mt7921u` | firmware-mediatek | works |
| Atheros AR9271 | TP-Link TL-WN722N **v1** (v2 and v3 are RTL8188EUS) | `ath9k_htc` | firmware-ath9k-htc (free) | works |

**Recommended dongle for labs:** one with RTL8811CU/RTL8821CU (AC) or RTL8188EU/FTV (N), or MT7601U. All of these work
on Linux 6.12 with the firmware in the image.

### Broadcom chips that need `wl`

Broadcom's `wl` driver (`broadcom-sta-dkms`, Debian non-free) is a proprietary binary blob, built against each kernel
by DKMS on the PC itself. On Khoj OS that cannot work as it does on Debian:

1. **DKMS on the PC is not possible.** `/usr` is read-only (OSTree). The image has no compiler or kernel headers, and
   the kernel is replaced as a whole with each OS update.
2. **Under Secure Boot it cannot load at all.** Only signed kernel modules load (`secureboot/`), and `wl` would be
   unsigned.
3. **Building `wl` into the image is technically possible, but we do not ship it.** We would have to build it in CI
   against the image's kernel and put it in `/usr/lib/modules/<kver>/updates/`. But `wl`'s licence lets Debian
   distribute the source package for users to build. It does not clearly allow redistributing a module that has been
   linked with the GPL kernel, which is why no major distribution ships one prebuilt. Khoj OS images are published,
   so the default image will not include it.

The fallback, in the order we recommend it:

- **A USB Wi-Fi dongle** from the table above. It costs about the same as an hour of debugging, and it always works.
- **Ethernet**, if there is a port.
- **Replace the M.2 or mini-PCIe card** with an Intel AC 7260/7265/8265 or AX200. Cheap, and works out of the box.
  Some older HP and Lenovo laptops lock the slot to approved cards (a BIOS "whitelist"), so check first.
- **A school's own build with `wl`** (not provided). A school that accepts Broadcom's licence for its own PCs could
  build an image in its own CI fork that adds a step. The step runs in a throwaway `debian:trixie` container with
  `dkms`, `linux-headers-<image kver>` and `broadcom-sta-dkms`, and builds `wl.ko`. It then installs the module into
  `$ROOTDIR/usr/lib/modules/<kver>/updates/dkms/`, along with a `/usr/lib/modprobe.d/` file that blacklists `b43`,
  `bcma`, `ssb` and `brcmsmac`. Finally it runs `depmod`. The step has to be rebuilt for every kernel update. Such an
  image must not be published. We do not test or support this.

`khoj-hwreport` flags the wl-only chips in its "Things to check" section.

## Ethernet

| Chip | Driver | Firmware | Status |
|---|---|---|---|
| Realtek RTL8111/8168 (all revisions), RTL8101/8102/8105/8106 (Fast Ethernet in budget laptops) | `r8169` | `rtl_nic/` in firmware-realtek | works. Without the firmware some revisions get no link or are slow |
| Intel 82579, I217, I218, I219 (business desktops) | `e1000e` | none | works |
| Intel I210/I211, 82574 | `igb`, `e1000e` | none | works |
| Broadcom BCM5761, BCM57786 (some OptiPlex and HP) | `tg3` | `tigon/` in firmware-misc-nonfree for some revisions | works |
| Qualcomm Atheros AR8131/8132/8151/8152, AR8161/8171 | `atl1c`, `alx` | none | works |
| USB Ethernet: Realtek RTL8152/8153, ASIX AX88179 | `r8152`, `ax88179_178a` | `rtl_nic/` | works |

## Sound

| Hardware | Where | Driver | What it needs | Status |
|---|---|---|---|---|
| Intel HDA with Realtek ALC2xx/6xx/8xx/3xxx, Conexant or IDT codecs, plus HDMI/DP audio | nearly every desktop and pre-2019 laptop | `snd_hda_intel` | none | works |
| Intel Smart Sound with digital microphones (Gemini Lake, Comet Lake, Ice/Tiger Lake, Jasper Lake, Alder Lake-N) | 2019+ laptops | `snd_sof_pci_intel_*` (SOF) | `firmware-sof-signed`, `alsa-ucm-conf`, `alsa-topology-conf` | works with a UCM-aware sound server (see below) |
| Intel Bay Trail and Cherry Trail with ES8316, RT5640 or RT5651 codecs | Atom tablets and 2-in-1s | SOF or SST (`snd_soc_sst_*`) | `firmware-sof-signed`, `firmware-intel-sound`, `alsa-ucm-conf` | quirk: the UCM profile is needed for any output |
| AMD ACP digital microphones (Ryzen laptops) | 2020+ | `snd_acp*`, `snd_sof_amd_*` | `firmware-sof-signed`, `alsa-ucm-conf` | works with a UCM-aware sound server |
| USB headsets, USB sound cards | | `snd_usb_audio` | none | works |

**Open point (for `lang/` and `recipes/`):** the image has no sound server. Chromium and `khoj-tts` play straight
through ALSA. That is fine for HDA, but SOF and ACP laptops route their speakers through UCM profiles. Only
PipeWire/WirePlumber (or PulseAudio) apply UCM profiles. Without one, these laptops may stay silent or play only to
HDMI. Adding PipeWire changes how `khoj-tts` (a system service) reaches the speakers, so `hardware/` does not add
it alone. See `docs/contracts.md`, "Hardware support".

## Input

| Device | Driver | Status |
|---|---|---|
| PS/2 and USB keyboards and mice | `atkbd`, `psmouse`, `usbhid` | works |
| I2C-HID touchpads (ELAN, Synaptics, FocalTech) on 2016+ laptops | `i2c_hid_acpi`, `hid_multitouch` | works |
| Synaptics and ALPS PS/2 touchpads | `psmouse` (Synaptics also over SMBus, `rmi4`) | works |
| **Tap-to-click** | libinput default: off | **quirk:** the desktop session (labwc, `desktop/`) turns it on. The kiosk (Cage) does not, so there students must press the touchpad buttons. Open point for `recipes/` (the kiosk session) |
| Goodix and ELAN touchscreens | `goodix_ts`, `elants_i2c`, `hid_multitouch` | works |
| Silead touchscreens (cheap Atom tablets) | `silead` | **no**: the touchscreen firmware differs per model and is not redistributable |

## Webcams

| Device | Driver | Status |
|---|---|---|
| USB (UVC) webcams, built-in laptop webcams up to about 2020 | `uvcvideo` | works |
| MIPI cameras through Intel IPU3/IPU6 (some 2021+ laptops) | needs libcamera and IPU firmware | no |

## Printers and scanners

CUPS is in the image with driverless printing (IPP Everywhere and AirPrint, over the network or over USB with
`ipp-usb`). It also has HP (`hpcups`), Epson (`escpr`) and Brother laser (`brlaser`) drivers. Scanners work through
eSCL/WSD (`sane-airscan`) and SANE. `cups-browsed` is left out: it listened for printers on the network and had a
remote code execution flaw (CVE-2024-47176). Driverless discovery uses `avahi-daemon` (mDNS) instead.

| Printer | Status |
|---|---|
| Any IPP Everywhere or AirPrint printer (most network and Wi-Fi printers since about 2013) | works, no driver needed |
| HP DeskJet / Ink Advantage, OfficeJet, LaserJet Pro M-series | works (`hpcups`, or driverless) |
| Epson L-series ink tanks (L3110, L3150, L3250 and similar), Epson inkjets | works (`escpr`, or driverless on Wi-Fi models) |
| Brother HL-L2321D, HL-L2351DW, DCP-L2520D and similar mono lasers | works (`brlaser`) |
| **HP LaserJet 1018, 1020, P1007, P1108** (very common in school offices) | **no**: these need HP's proprietary plugin, downloaded at setup time |
| **Canon LBP2900 / LBP2900B** (very common) | **no**: needs Canon's proprietary CAPT driver |

There is no printing or scanning screen in Khoj OS yet. The browser's print dialog uses CUPS.

## Boot firmware

| Situation | Status |
|---|---|
| Legacy BIOS (2008-2013 PCs, and newer ones with CSM on) | works: the image has a BIOS GRUB on a GPT disk |
| 64-bit UEFI with Secure Boot **off** | works |
| **64-bit UEFI with Secure Boot on** (default on most PCs since 2013) | **in progress** (`secureboot/`: Microsoft-signed shim, Debian-signed GRUB and kernel). Until images boot that way, turn Secure Boot off in the firmware setup. Under Secure Boot only signed kernel modules load, which also rules out a self-built `wl` |
| **32-bit UEFI** (Bay Trail and Cherry Trail tablets and 2-in-1s) | **no**: the image has only a 64-bit UEFI loader (`BOOTX64.EFI`). Open point for `recipes/`: add `grub-efi-ia32-bin` as `BOOTIA32.EFI` |
| Old BIOSes that refuse a GPT disk unless the protective MBR entry is marked active (some HP and Intel boards) | unknown. Reports welcome. A possible fix for `recipes/` is to set that flag |

## What the CI checks

`hardware.yml` boots the image in QEMU with each device set in `ci/device-sets.tsv`. The sets cover:

- q35 and i440FX machines, UEFI and BIOS
- e1000, e1000e and rtl8139 networking
- intel-hda and ich9-intel-hda sound
- std, qxl and virtio graphics
- USB 1.1, 2.0 and 3.0 tablet and keyboard
- a Sandy Bridge CPU model with 2 GB of RAM

For each set it checks that the kiosk starts, the display mode is set (and matches a screenshot), the network driver
binds and gets DHCP, the HDA card has a playback device, and the USB input devices are present. It also checks that
the hardware report contains none of the made-up serial numbers, UUIDs or MAC address QEMU was given. The firmware
packages themselves are checked by installing them in a `debian:trixie` container. Real chips can only be tested
on real PCs: that is what the reports are for.
