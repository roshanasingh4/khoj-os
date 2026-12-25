---
title: Stop someone from wiping Khoj OS
summary: Lock the computer's start-up settings, so nobody can start it from a USB stick and erase Khoj OS.
section: admins
order: 55
status: ready
where: both
---

Khoj OS cannot be broken from inside: its system files are read-only. But anyone who can touch the computer can start it from their own USB stick and erase the whole disk, unless the computer's start-up settings (the BIOS or UEFI) are locked. Locking them takes about 10 minutes.

## Open the start-up settings

1. Turn the computer off. Turn it on and, as soon as the maker's logo appears, press the key for your brand again and again:

   - **Dell:** F2 for settings, F12 for the start-up menu.
   - **HP:** Esc, then F10 for settings.
   - **Lenovo ThinkPad:** F1, or Enter and then F1.
   - **Lenovo IdeaPad:** F2 or Fn+F2, or the small Novo button next to the power button.
   - **Acer:** F2. Some desktops use Del.
   - **ASUS:** Del on desktops, F2 on laptops.

   ![The computer's start-up settings](shot:bios-setup)

2. If the computer starts Khoj OS instead, turn it off and try again, pressing the key sooner. The keys can differ on some models: the manual or the maker's support website says which one.

   ![The maker's logo at start-up](shot:bios-logo)

## Lock the settings

1. Find **Supervisor password** or **Administrator password**, usually under **Security**. Set one, and write it down somewhere safe away from the computer.

   ![Setting a supervisor password](shot:bios-password)

2. Under **Boot**, put the computer's own disk first. Turn off booting from **USB** and from the **network** (it may be called PXE or LAN boot).

   ![The boot order with the internal disk first](shot:bios-boot-order)

3. Keep **Secure Boot** on (under **Security** or **Boot**). A computer set up with the Khoj OS USB installer starts with Secure Boot on, so leave it that way. If Khoj OS was copied straight onto the disk instead, and the computer no longer starts with Secure Boot on, turn it off again: that kind of copy cannot use Secure Boot yet.

   ![The Secure Boot setting](shot:bios-secure-boot)

4. Choose **Save and exit** (often F10). The computer starts Khoj OS.

   ![Save and exit](shot:bios-save)

> [!warning]
> If you forget the supervisor password, often only the computer's maker can remove it. Keep the written copy safe.

> [!note]
> The Khoj OS start-up menu (press Esc right after the computer turns on) also has **Khoj recovery**, which can erase the computer. It asks for the parent or teacher PIN first, so a stranger cannot use it on a computer that was set up. Keep the PIN secret. See [Khoj recovery](recovery-usb).

> [!tip]
> To reinstall Khoj OS later, open the settings with the supervisor password, turn USB boot on for that time, and turn it off again afterwards.

## In a school lab

- Use the same supervisor password on every lab computer, and keep it with the head of school, not on the lab wall.
- Lock the computer cases, or use cases with a lock loop. Anyone who opens a case can often reset the settings and the password.
- Keep the lab locked when nobody is in it, and keep a list of every computer's name and serial number.
- Unplug or cover USB ports that students do not need.

1. A computer that has gone missing stops checking in. On the dashboard, open [[Computers]] and look at **Last check-in** on each row. A computer that is on every school day should never say "days ago".

   ![Last check-in times in the list](shot:dash-computers-seen)

> [!note]
> Alerts that tell you when a lab computer stops checking in, and a school dashboard for all labs, are not in Khoj OS yet. Until then, check the list once a week.
