---
title: Install Khoj OS from a USB stick
summary: Make a Khoj OS USB stick, try Khoj OS from it, and install it on the computer's disk.
section: admins
order: 10
status: early
where: dashboard
---

You need a USB stick of 16 GB or more, and another computer to make the stick. Making the stick erases it.

> [!warning]
> Installing erases everything on the disk you choose. There are only development builds so far: try them on a spare computer.

## Make the stick

1. On GitHub, open the Khoj OS **Actions** page, choose the latest green run of the **installer** workflow, and download `khoj-os-live-usb`. You need to be signed in to GitHub. Unpack it to get `khoj-os-live-usb.img.zst`, then unpack that with `zstd -d` to get the `.img` file.

   ![The installer run on GitHub](shot:github-live-usb)

2. Write the `.img` file to the USB stick with balenaEtcher, or with Rufus in **DD image** mode on Windows.

   ![A disk writing app](shot:os-usb-writer)

## Install

1. Put the stick in the computer. Turn it on and open the start-up menu (often F12, F11, F9 or Esc) and choose the USB stick.

   ![The start-up menu](shot:bios-boot-menu)

2. Khoj OS opens the welcome screen in English or Hindi. [[Try Khoj OS]] runs it from the stick and changes nothing on the computer. Choose [[Install Khoj OS]] to put it on the disk.

   ![The welcome screen](shot:inst-welcome)

3. Choose the disk. Khoj OS uses the whole disk. The USB stick and disks that are in use cannot be chosen.

   ![Choosing a disk](shot:inst-disks)

4. The next screen shows what is on that disk now. To go on, press and hold [[Hold to erase and install]] for 3 seconds. [[Keep my disk]] goes back.

   ![Confirming the erase](shot:inst-erase)

5. Wait while it copies. Keep the computer on and the USB stick in until it finishes.

   ![Installing](shot:inst-progress)

6. When it says **Khoj OS is installed**, take out the USB stick and press [[Restart now]].

   ![Khoj OS is installed](shot:inst-done)

7. Khoj OS starts and setup begins. Choose the language, then **In a school** or **At home**.

   ![The first setup screen](shot:os-setup-language)

> [!tip]
> The stick starts on newer (UEFI) and older (BIOS) computers. A computer installed from the stick also starts with Secure Boot on. If the stick itself does not start with Secure Boot on, turn Secure Boot off just to install, and on again afterwards.

After installing, [lock the start-up settings](stop-wiping) so nobody can erase it.
