# Testing Khoj OS on real PCs: hardware reports

Khoj OS has to run on the old and refurbished PCs that schools actually have. CI can only test emulated hardware, so we
rely on volunteers to tell us which real PCs work. One report takes about 15 minutes.

## What you need

- The PC you want to test. You must be allowed to: it is yours, or the school agreed.
- A USB stick of 8 GB or more. Everything on it will be erased.
- Another computer to write the stick and open GitHub.

## 1. Boot Khoj OS and note what works

1. Download the latest image (`khoj-os.img.zst`) from the
   [v0.0.1-dev release](https://github.com/roshanasingh4/khoj-os/releases/tag/v0.0.1-dev). Write it to the USB stick
   (if the release has it in parts, `.part-00`, `.part-01` and so on, join them first with
   `cat khoj-os.img.zst.part-* > khoj-os.img.zst`) with [balenaEtcher](https://etcher.balena.io/) or `zstdcat khoj-os.img.zst | sudo dd of=/dev/sdX bs=4M`.
2. If the stick does not boot, **turn Secure Boot off** in the PC's firmware setup (often F2, F10, F12 or Del at
   power-on). Signed boot is still being added. If the PC offers "Legacy" or "CSM" boot, UEFI is still the better choice.
3. Boot from the stick. Check, and write down:
   - the picture
   - Ethernet and Wi-Fi
   - sound
   - keyboard, mouse and touchpad
   - webcam
   - printer
   - shutting down

   Nothing on the PC's own disk is changed.

## 2. Make the report

The development image has no terminal, so make the report from a **Debian 13 live USB**. It has the same Linux kernel
(6.12) and the same firmware packages as Khoj OS, so what works there tells us a lot.

1. Write a [Debian 13 live image](https://www.debian.org/CD/live/) to a USB stick. Any desktop flavour will do. Boot
   it on the same PC and open a terminal.
2. Download the report tool and read it if you like (it is one shell script, and it only reads):

   ```sh
   curl -fLO https://raw.githubusercontent.com/roshanasingh4/khoj-os/main/hardware/khoj-hwreport
   less khoj-hwreport
   ```

3. Run it:

   ```sh
   sudo bash khoj-hwreport
   ```

   It writes `khoj-hwreport-<date>-<time>.md` in the current folder. To save the report straight to a USB stick, use
   `--out /media/user/STICK/`. To remove a word everywhere, such as your school's name if it shows up in a device
   name, use `--remove SchoolName`. Add `--stdout` to print the report instead.

Every Khoj OS image also has the tool as `/usr/bin/khoj-hwreport`, for builds that have a shell.

## 3. Check the report, then send it

**Read the whole report before you send it.** The tool is careful, and it removes everything listed under "What is
never in the report". It is still your job to check, because the report becomes public.

Then open a **[hardware report issue](https://github.com/roshanasingh4/khoj-os/issues/new?template=hardware-report.yml)**.
Fill in the make and model and what worked in step 1, and paste the report. If the report is too long to paste,
attach the `.md` file instead.

You need a GitHub account. If you have none, a teacher or school coordinator can send reports for several PCs.

## What is in the report

- The PC's make, model, board and BIOS version, and whether it is a desktop or a laptop.
- The boot mode (UEFI or BIOS) and whether Secure Boot is on.
- The CPU model and features, memory size, and disk sizes and types.
- Every PCI and USB device (`lspci -nnk`, `lsusb`), with the driver each one uses.
- Graphics, network, sound, input and camera devices.
- Kernel errors, and firmware the kernel asked for but could not find, with the Debian package that has it.
- A short list of things to check, such as a Broadcom Wi-Fi chip that needs `wl`, 32-bit UEFI or low memory.

## What is never in the report

The tool does not read any of these:

- serial numbers, asset tags or UUIDs (the BIOS's, the disks' or the USB devices')
- MAC addresses
- IP addresses
- the computer's name
- user names or home folders
- Wi-Fi network names
- files or browsing data

Everything also passes through a filter before it is written. That filter removes these patterns even when a driver
prints one into the kernel log. The CI boots Khoj OS with made-up serial numbers, a made-up UUID and a made-up MAC
address, and fails if any of them reaches the report (`ci/qemu-compat.sh`, check "report is anonymised").

Nothing is sent anywhere by the tool. You decide what to paste.

## What happens next

Reports are labelled `hardware-report`. We use them to:

- update `TARGETS.md`, so it says which PCs and chips are confirmed to work
- add missing firmware or drivers to `packages.txt`
- open issues for the problems they show, such as Secure Boot, tap-to-click or SOF sound

## हिंदी में संक्षेप

1. Khoj OS की USB स्टिक से PC चालू करें। जाँचें कि स्क्रीन, नेटवर्क, आवाज़, कीबोर्ड-माउस और वेबकैम चलते हैं या नहीं।
2. उसी PC पर Debian 13 लाइव USB चालू करें। टर्मिनल में `khoj-hwreport` डाउनलोड करें और `sudo bash khoj-hwreport` चलाएँ।
3. रिपोर्ट पूरी पढ़ें। उसमें कोई सीरियल नंबर, पता, नाम या छात्रों की जानकारी नहीं होनी चाहिए।
4. GitHub पर "Hardware report" फ़ॉर्म खोलें और रिपोर्ट चिपकाएँ।
