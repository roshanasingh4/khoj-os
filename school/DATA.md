# What khoj-school keeps about students and staff

> **DRAFT. Not legal advice.** This is the school dashboard's part of the data map, for `compliance/DATA-MAP.md`. The
> school (or the NGO that runs the server for it) decides why and how this data is processed, so it is the Data
> Fiduciary under the DPDP Act 2023. Have it reviewed with the rest of `compliance/` before a school relies on it.

The rule is to keep the least that lets a lab run: a name the teacher recognises, a roll number to tell two Ashas apart,
and a way to sign in. Everything is in one SQLite file (`/var/lib/khoj-school/school.db` on a hub, mode 0600, user
`khoj-school`). Every query is scoped to one school: staff of one school cannot read another's rows (tested in
`internal/web/perm_test.go`, `TestIDOR`).

## Students

| Field | Why | Retention | Who sees it | Leaves the server? |
|---|---|---|---|---|
| Name (at most 60 characters) | The teacher knows who is who; the sign-in screen shows it | Until the student or class is deleted | Admins, head teacher, the class's teachers | Yes, to a lab computer only during the class's booking in that lab (finding K2) |
| Roll number (at most 12 characters) | Two students with the same name | As above | As above | No |
| Class | Rosters and bookings | As above | As above | Yes, with the name |
| Sign-in PIN, as a hash (PBKDF2-SHA256, 100 000 rounds) | Student sign-in on a lab computer | Until reset | Nobody: shown once when made, then only the hash | The hash, to the same computers |
| Sign-in card secret, as a SHA-256 hash | Sign-in by QR card | Until a new card is printed | Nobody: printed once | The hash, to the same computers |
| Photo (JPEG, at most 48 KB), **off by default** (finding K1) | Young students pick their own face | Until removed, or all at once when an admin turns photos off | As the name | Yes, with the name, while the class is booked |
| Take-home computer's student | Which student the school gave a computer to | Until changed or the computer is released | Admins, lab in-charge | The roster entry, to that computer only |

**Photos (K1).** Off until a school admin turns them on in School settings, ticking that the school's notice to
parents names them (a small photo of each student, kept to help them sign in, removable on a guardian's request).
Turning photos off deletes every photo at once. A teacher can remove one photo at any time.

**Lab computers hold names only during the booking (K2).** A lab computer's roster lists only the classes the
timetable puts in its lab at that moment. The config's `valid_until` is the period's end; the next config comes back
without the class, and the computer drops its names, PIN and card hashes and photos (policyd's side, see
`docs/contracts.md`). A take-home computer keeps its own student's entry only.

**Not asked for, and refused by the CSV import:** date of birth, gender, caste or category, religion, Aadhaar or any
government id, address, phone numbers, parents' names, health or disability, marks. The import reads the roll number,
name and an optional PIN column; every other column is dropped before it reaches the database
(`internal/web/staff_people.go`, `TestCSVImport`).

**Not collected at all:** browsing history, site visits, searches, screenshots, keystrokes, files, location, what a
student typed or asked. The lab computers report only **minutes of use per computer per day**; that is not linked to a
student (several students share a lab computer). Lab usage reports are per lab and day.

Exam results stay in `exam/`. khoj-school shows only its class summary (number of students, submitted, mean, median,
top score and four score bands), never one student's marks.

## Staff

| Field | Why | Retention | Who sees it |
|---|---|---|---|
| Email, name | Sign-in, the people list, the audit log | Until the server operator deletes the account (one person may work at several schools on one server) | The admins of each school the person belongs to |
| Password hash (argon2id) | Sign-in | Until changed | Nobody |
| Role | What each person may do | Until changed | Admins |
| Sessions (token hash, CSRF token, times; no IP address or user agent) | Signed-in browsers | 12 hours | Nobody |
| Sign-in codes and links (hash) | Email sign-in | 15 minutes, then deleted | Nobody |
| Invitations (hash, role, note) | Joining by link or code | 7 days, deleted 30 days after they end | Admins |
| Audit log (who, what, when; never a PIN, token or password) | Accountability | 400 days | Admins |

Rate-limit keys (an IP address or an email) are kept in memory only, for at most an hour.

## Computers

Name, the computer's own id, lab, ownership, OS version, update channel and state, last seen, lock state, minutes per
day (400 days), and the commands sent to it (30 days after they end). Pairing requests last 15 minutes and are deleted a
day later. A parent link for a take-home computer is stored only as a hash; the parent page shows the school's rules
for that computer and links to the parent dashboard, and nothing about other students.

## Learning reports and health counts

- **Learning reports** (`impact/`): off until a school admin turns them on, after the guardian notice from
  `impact/METHOD.md`. khoj-school then writes `impact.json` with the school's code, name and district and the opt-in
  (the deciding role, never a name; the date; the notice version). The reports are impact's noisy group totals;
  khoj-school only shows them and keeps none of their data.
- **Daily health counts** (beta programme): a switch per lab and per computer, off by default. It only tells the
  computer whether to send its own counts of starts, updates and crashes; none of it comes to khoj-school.
- Usage reports that carry `safety_events` are refused (compliance decision C13). Help-alert and clock-change counts
  are checked and dropped.

## Logs

The server logs start-up, failures and the route pattern of a failed request. It never logs a path (some paths hold a
token), a query string, an IP address, an email or form data.

## Deleting

- Deleting a student deletes their name, roll, PIN and card hashes and photo at once.
- Deleting a class deletes its students.
- Releasing a computer ends its token; its minutes are deleted with the school or after 400 days.
- Removing a staff member deletes their membership and their sessions at that school.
- Every row of a school is tied to it (`ON DELETE CASCADE`): when the server operator deletes a school, its staff
  memberships, classes, students, labs, computers, rules and minutes go with it. Its audit log ages out after 400 days.
