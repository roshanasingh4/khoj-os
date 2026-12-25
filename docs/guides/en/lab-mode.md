---
title: Lab mode: restore on restart
summary: Wiping a lab computer back to a clean state at every restart is not in Khoj OS yet. Here is what holds today.
section: admins
order: 20
status: planned
where: dashboard
---

A lab mode that clears students' files at every restart is planned. Today:

- **The system cannot be changed.** Khoj OS's own files are read-only, so a student cannot break the system or install hidden programs.
- **Rules come back by themselves.** A linked computer fetches its rules from the dashboard every 5 minutes.
- **Students' files stay.** Downloads and files students save are kept after a restart.

1. To start a computer completely fresh, write the Khoj OS image to it again. See [installing from USB](install-from-usb).

   ![Writing the image again](shot:os-usb-writer)

2. Keep **Allow new apps to be installed** off on every lab computer.

   ![The install switch](shot:dash-rules-install)
