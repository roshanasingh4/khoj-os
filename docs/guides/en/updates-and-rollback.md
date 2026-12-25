---
title: Updates and going back
summary: How Khoj OS updates itself, how it goes back by itself when a new version fails, and how to start the previous version.
section: admins
order: 40
status: early
where: both
---

A Khoj OS update is a whole new version of the system. It is put in place next to the current one and starts at the next restart. Files, books, Wi-Fi and rules stay the same.

## How updates will arrive

Khoj OS has its updater built in. It looks for a newer version every 6 hours: first on a USB stick that is plugged in, then on the school's own computer, then on the internet. On a phone hotspot it does not use the internet. It restarts the computer only when nobody has used it for 20 minutes, and never in exam mode.

> [!note]
> Updates are switched off until the Khoj OS project publishes its signing key. Every version is checked against that key, so until then the computer refuses all updates. Settings for updates on the dashboard and on the computer are not there yet either. To move to a newer development build today, [install it again from a USB stick](install-from-usb). This erases the computer, so keep the books on a USB stick to import them again.

## If a new version does not start

Khoj OS tries a new version twice. If it does not reach the home screen, the computer starts the previous version by itself and never takes the broken one again. You do not need to do anything.

## Start the previous version yourself

1. Press Esc right after you turn the computer on (holding Shift works too). The start-up menu appears. The first line is the newest version, the second line is the one before it.

   ![The start-up menu with two versions](shot:os-boot-menu)

2. Press the down arrow key to choose the second line, and press Enter.

   ![The second version chosen](shot:os-boot-menu-older)

3. Khoj OS starts the older version. Files, books and rules are the same in both versions.

   ![The home screen](shot:os-home)

> [!tip]
> To keep using the older version, choose **Khoj recovery** in the same menu, type the parent or teacher PIN and choose **1**. See [Khoj recovery](recovery-usb).
