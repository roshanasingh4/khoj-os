# khoj-school: the school dashboard

One Go binary with a SQLite database and server-rendered pages in English and Hindi. The same program runs:

- **online**, for many schools on one server (an NGO or a district), behind a TLS proxy:
  `khoj-school -listen 127.0.0.1:8753 -base-url https://school.example.org -trust-proxy -allow-signup`;
- **offline on the school hub PC**, as `khoj-school.service` (`-hub -listen :8753`), where it also advertises itself
  over mDNS so lab computers can ask to join.

The device API and what it reads from fleet/, exam/, classroom/ and updates/ are in `docs/contracts.md`, "School
dashboard". What it keeps about students and staff is in [DATA.md](DATA.md).

## Who can do what

| | Admin | Head teacher | Teacher | Lab in-charge |
|---|---|---|---|---|
| School profile, people and invitations, admin PIN | yes | | | |
| Classes and rosters, cards and PINs | all | read | own classes | read |
| Labs, enrolment, approvals | yes | | | yes |
| Computers | yes | read | read | yes |
| Rules | all levels | | own classes | labs and computers |
| Timetable | yes | read | read | yes |
| Lock, unlock, message, add time | yes | | labs their class is in now | yes |
| Pause internet, restart | yes | | | yes |
| Exams | yes | read | read | |
| Updates | yes | | | yes |
| Reports | all | all | | computer health |

A page or record a role may not see answers 404, as does any id from another school.

## Joining computers to a lab

Every way ends with the computer holding a device token and the school's pinned ed25519 key:

- **Enrolment code**: 8 characters, for one lab, single or multi-use, ending after 1 to 336 hours. Shown once, with a QR
  code. Revoke it from the enrolment page.
- **QR pairing** ("Approve from a phone" on the computer): the computer shows a QR code and a 6-digit match number; staff scan it, compare the number, pick the
  lab and approve.
- **School network (hub only)**: "Accept computers for Lab 2" opens a 30-minute window; computers that find the hub
  over mDNS wait in the lab's list and are approved together.
- **Disk image token**: `school-enrolment.json`, for `/etc/khoj/school-enrolment.json` in an image; many uses, 1 to 90
  days.
- **USB file**: `khoj-enrol.json`, the same signed format, for a USB stick.

## Rules

Each level can set any policy field, always or only in some timetable periods: school, then lab, then class (on a lab
computer only while the timetable puts the class in that lab), then computer. Later levels win; app lists only narrow.
The computer's page shows where each value comes from. The lab's update channel, pause and rollout ring become
`update_channel` and `updates_paused`.

## Running it

```
khoj-school -db school.db                       # first visit: /setup makes the school and its admin
khoj-school -smtp mail.example.org:587 -smtp-from school@example.org   # email sign-in codes
khoj-school -fleet-url ... -exam-url ... -updates-url ...              # health, exams and versions
```

Most flags have a `KHOJ_*` environment variable (`khoj-school -h`); secrets come only from the environment:
`KHOJ_SMTP_USER`, `KHOJ_SMTP_PASSWORD`, `KHOJ_FLEET_TOKEN`, `KHOJ_EXAM_TOKEN`. On a hub, put extra
flags in a drop-in as `KHOJ_SCHOOL_ARGS`. The server's signing key is kept next to the database (`school-key`, 0600):
back it up with the database, since computers pin it.

`-demo out.json` fills an empty database with a made-up school (set `KHOJ_DEMO_EMAIL` and `KHOJ_DEMO_PASSWORD`), for
screenshots and trying it out. `khoj-school-simdevice` runs simulated computers against a server.

## Building and testing

Only in GitHub Actions (`.github/workflows/school.yml`): gofmt, vet, `go test -race` (sign-in, sessions, CSRF, rate
limits, invitations, role permissions, cross-school ids, every enrolment way, the rule cascade through a day, signed
commands, three simulated computers end to end, every page in both languages, message keys), QR codes decoded with
zbar, PDFs opened with poppler, the install script into a scratch root, and an end-to-end run of the built binaries with
Playwright screenshots on a phone and a desktop in English and Hindi (artifact `school-e2e`).

`ci-prebuild.sh` builds `bin/`; `install-into-rootfs.sh` installs the dashboard into an image (under `/usr` only; the
service is installed, not enabled).
