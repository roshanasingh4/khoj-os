---
title: Hardware reports
summary: Check a computer against what Khoj OS needs, and send a report that helps Khoj OS work on it.
section: admins
order: 70
status: early
where: dashboard
---

Reports for every lab computer on the dashboard are planned. Today you can check each computer yourself, and send a hardware report for computers Khoj OS does not run well on.

What Khoj OS needs:

- **Processor:** 64-bit Intel or AMD (amd64).
- **Memory:** at least 4 GB. With 5 GB or more the tutor uses a larger, better model.
- **Start-up:** UEFI or the older BIOS. Both work.
- **Wi-Fi:** for the [classroom hub](classroom-hub), a USB Wi-Fi adapter that can make its own network works best.

## Check a computer

1. The memory size is printed on the computer's label or in its start-up settings. See [opening the start-up settings](stop-wiping).

   ![Memory in the start-up settings](shot:bios-memory)

2. Start Khoj OS from a [USB stick](install-from-usb) with **Try Khoj OS** and check the picture, Wi-Fi, sound, keyboard, mouse or touchpad, and turning off. Nothing on the computer changes.

   ![The welcome screen](shot:inst-welcome)

## Send a report

1. Start the same computer from a Debian 13 live USB stick and open a terminal. Download `khoj-hwreport` from the `hardware` folder of the Khoj OS project, and run `sudo bash khoj-hwreport`. It only reads, and it writes one report file.

   ![Running the report in a terminal](shot:os-admin-terminal)

2. Read the whole report before you send it, because it becomes public. Then open a **hardware report** issue on the Khoj OS GitHub page and paste it, with what worked and what did not.

   ![The hardware report form](shot:github-hw-issue)

> [!note]
> The report never has names, serial numbers, network names, addresses or files. It lists the computer's model and parts, and which drivers they use.
