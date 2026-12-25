---
title: Lab mode: restore on restart
summary: Lab mode puts a lab computer back to a clean state at every restart. It is built, but there is no switch for it yet. Here is what holds today.
section: admins
order: 20
status: planned
where: dashboard
---

Lab mode is built into Khoj OS: on every start it gives the student a clean home and undoes changes to the settings, and keeps one **My work** folder. A switch for it on the dashboard and on the computer is not there yet, so it stays off. Today:

- **The system cannot be changed.** Khoj OS's own files are read-only, so a student cannot break the system or install hidden programs.
- **Power cuts are handled.** Every Khoj OS computer repairs its disk by itself after a power cut. With a USB UPS plugged in, it saves and shuts down before the battery runs out.
- **Rules come back by themselves.** A linked computer fetches its rules from the dashboard every 5 minutes.
- **Students' files stay.** Downloads and files students save are kept after a restart.

1. To clear a computer completely, use **Factory reset** in [Khoj recovery](recovery-usb). Khoj OS and the books stay.

   ![The recovery choices](shot:os-recovery-menu)

2. Keep **Allow new apps to be installed** off on every lab computer.

   ![The install switch](shot:dash-rules-install)
