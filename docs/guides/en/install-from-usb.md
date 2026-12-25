---
title: Install Khoj OS from a USB stick
summary: Download Khoj OS, write it to a USB stick or a disk, and start the computer from it.
section: admins
order: 10
status: early
where: dashboard
---

There is no installer yet. Khoj OS comes as a ready-made disk: you write it onto a USB stick or onto the computer's own disk. You need another computer to do this.

> [!warning]
> Writing Khoj OS onto a disk or a USB stick erases everything on it. There are only development builds so far: try them on a spare computer.

1. On the Khoj OS releases page on GitHub, download `khoj-os.img.zst` and `SHA256SUMS`. Large downloads are split into parts: download all of them.

   ![The releases page](shot:github-release)

2. Check the download. On Linux, run `sha256sum -c SHA256SUMS` in the download folder. Every line must say OK.

   ![The checksum check](shot:os-checksum)

3. Unpack it with `zstd -d khoj-os.img.zst`. You get `khoj-os.img`.

   ![Unpacking the image](shot:os-unpack)

4. Write `khoj-os.img` to the USB stick with a disk writing app, for example Disks on Linux (Restore Disk Image) or Rufus on Windows.

   ![A disk writing app](shot:os-usb-writer)

5. Put the stick in the Khoj OS computer. Turn it on and open the start-up menu (often F12, F10 or Esc) and choose the USB stick.

   ![The start-up menu](shot:bios-boot-menu)

6. Khoj OS starts and setup begins. Choose the language, then **In a school** or **At home**.

   ![The first setup screen](shot:os-setup-language)

> [!tip]
> To keep Khoj OS on the computer's own disk, write the same file to that disk instead of a stick: connect the disk to another computer with a USB adapter, or start a Linux USB stick on the computer and use Disks there.

After installing, [lock the start-up settings](stop-wiping) so nobody can erase it.
