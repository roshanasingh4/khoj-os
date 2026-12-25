# What you get, and what we collect

## What testers get

- New features and fixes about a week (Beta) or a few weeks (Canary) before everyone else.
- A direct line to the people who build Khoj OS: every report is read, and pilot schools get an answer within a week.
- A say in what is built next: the *An idea* category in Send feedback goes to the same people.
- Credit, if you want it: pilot schools can be named in the release notes (only if the school asks).

## What is collected, and when

Nothing is collected unless a person does something. There are exactly two things.

### 1. A feedback report, when someone presses Send

Made by **Send feedback** on the computer. Before anything is sent, the last step shows the whole report, field by
field, and the exact text the computer will send (*Show it exactly as the computer sends it*).

**A parent or teacher says yes.** What it is about and the system report can be sent by anyone at the computer. The
person's own words and a picture of the screen are sent (or saved to a USB stick) only after a guardian, or the school
admin on a school computer, reads the report and enters their PIN on that last step. Without the PIN, the student can
still send just what it is about and the system report. The report has:

| What | Example | Always? |
|---|---|---|
| What it is about, how often it happens, who is writing (student, guardian or teacher) | Books, every time, student | yes (who is writing is optional) |
| The words the person typed | "Page 45 of the Class 7 science book does not open" | only with the guardian's or school admin's PIN |
| The interface language | Hindi | yes |
| A picture of the screen | a screenshot the person chose, after blacking out names, faces and messages | only if the person adds one and ticks that they agree, and a guardian or the school admin enters the PIN |
| **System report:** the Khoj OS version and update channel, update state, home or school, linked to a dashboard or not, full screen or desktop, how long it has been on | 2026.12.24.3, Beta, home | only if *Attach a system report* stays ticked (the default) |
| **System report:** the hardware in general terms | Celeron N4020, 4 GB, 64 GB disk, Intel Wi-Fi | same |
| **System report:** services that stopped, and up to 40 recent error lines from the system log | `khoj-tutor.service`: "model file missing" | same |

Every text in the report, including what the person typed, goes through a scrubber **on the computer**, and again on
the receiver, which takes out: the computer's name and id, names of profiles, Wi-Fi names, email addresses, phone
numbers, Aadhaar and PAN numbers, web addresses outside the computer, network and device addresses, account names,
file and USB drive names, passwords, PINs and codes. The report says how many of each it took out. Log lines from the
browser, the keyboard (typing), the shell and office apps are never included at all.

Reports go to the Khoj OS feedback receiver and become issues in a **private** repository on **GitHub** that only the
project's maintainers can read. A picture is kept there too, never in public. GitHub is a service run by a company in
the United States: **it stores and processes the reports on computers outside India.** Reports are deleted after 18 months, or sooner if
you ask (give the report number shown after sending).

**Without internet**, *Save to a USB stick* writes the same report, unchanged, as a file
(`khoj-feedback-<date>-<number>.json`). Anyone can open it in a text editor first. A teacher or volunteer uploads it on
the receiver's upload page, or sends it from another Khoj OS computer (*Send a report saved on a USB stick*).

### 2. Daily health counts, only if a guardian or the school turned them on

Off unless someone with the guardian PIN (or the school admin PIN, or the dashboard) turns on *Help test Khoj OS* in
Settings > Software updates. Then, once a day, the computer sends counts for the day before:

```json
{ "schema": 1, "kind": "khoj-health", "day": "2026-12-24", "channel": "beta", "version": "2026.12.24.3",
  "boots": 3, "boots_good": 3, "trials": { "2026.12.24.3": 1 }, "rollbacks": {}, "crashes": { "khoj-tutor": 1 } }
```

That is all: how many times it started, how many starts reached the student's screen, whether a new version failed to
start and was rolled back, and how many times each Khoj service stopped by itself. The page shows yesterday's counts
exactly as they would be sent. There is no id for the computer, no time of day, and no record of anything a person
did. The receiver keeps only totals per day, channel and version, and shows no numbers for a version until at least 5
computers have sent counts for it. The totals are kept in a file on the receiver, the project's own server, not on
GitHub. Details: [health counts](health-signals.md).

## What is never collected

- What anyone read, watched, typed, searched for or asked the tutor; their files, marks or photos.
- Names, faces, voices, phone numbers, addresses, or anything that says who uses the computer.
- The computer's serial number, MAC or IP address, machine id or name, or its location.
- Anything at all from a computer that has not pressed Send and has not turned on the counts.

Khoj OS has no other telemetry, and no advertising or analytics code (see `compliance/DATA-MAP.md`).

## Your choices

- Untick *Attach a system report* to send only your words.
- Leave out the picture, or cover parts of it first.
- Save to a USB stick instead of sending, and read the file before anyone uploads it.
- Turn the daily counts off at any time; nothing more is sent from that moment.
- Ask for a report to be deleted: give its number to your teacher, a Khoj volunteer, or open a GitHub issue that
  says only "please delete feedback report <number>".
