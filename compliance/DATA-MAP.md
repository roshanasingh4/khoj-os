# Data map

> **DRAFT. A template, not legal advice.** To be reviewed by a lawyer before a school, NGO or family relies on it.

This map lists every piece of personal data that Khoj OS and the Khoj dashboard handle. It was made by reading the code on
`main` (25 Dec 2026): `policyd/`, `web/`, `tutor/`, `hub/`, `apps/`, `overlay/` and `dashboard/`. When the code changes,
update this file in the same push.

"Child" means the student who uses the computer. In a school lab several children share one computer.
"Guardian" means the parent, or the teacher or school admin, who signs in to the dashboard.
"Operator" means whoever runs the dashboard: the family, the school or the NGO. The operator is the Data Fiduciary.

**Leaves the device?** is about the child's computer. *No* means the data never leaves that computer. *Dashboard* means it
goes only to the dashboard that the guardian linked, over HTTPS, and only through the endpoints in `docs/contracts.md`.

## 1. On the child's computer

### 1.1 khoj-policyd (`/var/lib/khoj-policyd/`, directory 0700, files 0600, root only)

| Field | Purpose | Stored in | Retention | Who can see it | Leaves the device? |
|---|---|---|---|---|---|
| `device_name` | Name shown in setup, Parent and teacher settings and the dashboard. Setup suggests a name like "Aarav's computer", so it often holds the child's first name. | `state.json` | Until the guardian erases the child's data (then a neutral name), or the OS is reinstalled | Root; anyone at the computer (shown on screen) | Dashboard, at linking (`device_name`) |
| `device-id` | A random UUID for this computer, so a relink keeps its rules | `device-id` | Life of the install | Root | Dashboard, QR linking (`device_id`) |
| `pin_hash`, `pin_lockout` | Parent or teacher PIN (salted PBKDF2-SHA256, never the PIN), wrong-PIN counter | `state.json` | Until changed | Root | No |
| `guardian_phone` (removed, C17) | Was an optional parent mobile number "for PIN recovery". Nothing used it, so setup no longer asks for it and policyd no longer stores it (a value from an older setup is dropped at the next save of `state.json`) | None | Deleted | Root | No |
| `mode`, `language` | Home or school; English or Hindi | `state.json` | Life of the install | Root; shown on screen | No |
| `consent` (new, see `CONSENT.md`) | Which notice version the guardian agreed to, in which language, and when | `state.json` | Until withdrawn or erased | Root; shown in Parent and teacher settings | No |
| `usage_seconds` | Computer time per local date. Daily totals only. | `state.json` | 35 days (`KeepDays`), or until erased | Root; the child and guardian see today's time left | Dashboard, as whole minutes per day |
| Safety counts per day (contract, `safety/`): `safety_events` (warning screens plus blocked sites opened), `safety_alerts` (times the child pressed "Something made me uncomfortable") | Child safety | `state.json` | As usage | Root; guardian screen | Only `safety_alerts`, with the usage report. `safety_events` never leaves the computer (decision C13) |
| `clock`, `events` (`clock_changed`, time to the minute, at most 20), `clock_changes` (count per date) | Own time estimate, against clock tampering; tells the guardian when the clock was changed | `state.json` | Events until cleared by the guardian; counts 35 days; both until erased | Root; guardian screen (with times) | Only the daily count, with the usage report (decision C14) |
| `pending_erase` (new) | Dashboards still to be asked to erase this computer (URL and old token) | `state.json` | Until the dashboard answers | Root | Sent as the erase request |
| `extra_until`, `extra_date`, `extra_minutes` | Extra time a guardian gave today | `state.json` | Replaced the next day | Root | No |
| `linked`, `dashboard_url`, `dashboard_device_id`, `server_name`, `policy_etag`, `last_report_*` | The link with the dashboard | `state.json` | Until unlinked | Root | No (they come from the dashboard) |
| `device-token` | Bearer secret for the dashboard | `device-token` | Until unlinked | Root | Sent to the dashboard as `Authorization` |
| `policy` | Rules: hours, daily limit, allowed apps, site lists, exam mode, hub | `state.json`, and `/etc/khoj/policies/managed/khoj-os.json` for the browser | Until changed | Root; rules are shown on screen | No (they come from the dashboard, or are set locally behind the PIN) |
| Journal lines | "computer time is over", "extra time given (minutes)", "linked to dashboard (URL)", errors | systemd journal | journald defaults; see finding C9 | Root | No |

### 1.2 The browser and local pages (the `student` account)

| Field | Purpose | Stored in | Retention | Who can see it | Leaves the device? |
|---|---|---|---|---|---|
| Browsing history, cookies, sign-ins, saved passwords, downloads | The Khoj browser's own profile | `/home/student/` (browser profile) | Until cleared in the browser. **Shared by every child in a lab** (security review S1) | Anyone using the computer | Only to the sites the child visits. Never to the dashboard |
| Site names looked up while browsing | DNS lookups. With `family_filter` on (the default) they go to Cloudflare for Families | Not stored by Khoj OS | Not stored by Khoj OS | Cloudflare (third party, see finding C7) | **Yes, to Cloudflare**, when the family filter is on |
| Web searches | With SafeSearch on, the browser is forced to SafeSearch on Google, Bing and YouTube | The search engine | The search engine's policy | The search engine | **Yes, to the search engine the child uses** (finding C11) |
| `khoj.lang`, `khoj.theme`, `khoj.effects` | Language and look | `localStorage` (origin `127.0.0.1:8730`) | Until changed | Anyone at the computer | No |
| `khoj.reading.v1` | The reading coach's language, level and "Hear myself" choice | `localStorage` (origin `127.0.0.1:8749`) | Until changed | Anyone at the computer | No |
| `khoj.books.class`, `khoj.books.announced` | The child's class (grade), and which book classes were announced as ready | `localStorage` | Until changed | Anyone at the computer | No |
| Books search queries | Searching NCERT books | Not stored. The query is in the page address (`/books/?q=`) and so in browser history | Browser history (above) | Anyone at the computer | No |
| Questions to the tutor, and answers | Ask the tutor | Not stored and not logged (contract). Kept in the page only while it is open | None | The child | No |
| My Documents (life skills, `apps/life-skills/`): scans and photos the child keeps, such as marksheets, caste, income and other certificates, a photo and a signature; maybe Aadhaar scans although the app warns against them. File names are checked never to hold ID numbers | Keeping documents ready to upload | `~/Documents/My Documents`; in lab mode `~/My work/My Documents` (`/var/lib/khoj-lab/my-work`), which survives restarts | Until the child deletes them (a deleted one is kept hidden for at most a day, for Undo). In lab mode with My work off, until the next restart | The child, and anyone else using the same student account (every child in a lab) | No, except in lab mode with `MY_WORK=usb`, copied with My work to a USB stick that has a `Khoj My work` folder (the child's own act). **Never to the school hub**: the hub copy of My work leaves `My Documents` out |
| Python and block programs | Offline coding saves the child's work | `localStorage` (origin `127.0.0.1:8735`) | Until changed. Shared by every child in a lab | Anyone at the computer | No |
| Wi-Fi network names and passwords | Joining Wi-Fi in setup and the system bar | NetworkManager connection files (root only) | Until the network is forgotten | Root | No |

### 1.3 Local services

| Service | Personal data | Retention | Leaves the device? |
|---|---|---|---|
| `khoj-web` (8730) | Downloads NCERT PDFs from `ncert.nic.in` (the site sees the computer's IP address). Logs errors only, not request paths | Journal | Only the download request to ncert.nic.in |
| `khoj-tutor` (8733) | One journal line per question: time, model, language, maths yes or no, refused and its reason (for example `companion`, `off_topic`), token counts. No question or answer text | Journal (finding C9) | No |
| `khoj-hub` (classroom hub) | Phones' IP addresses, in memory only, for rate limits. The teacher view shows a count of phones from the ARP table. No phone is named, listed or logged | Memory only | Phones reach only the hub; no NAT to the internet |
| `khoj-reading` (8749, reading coach) | Microphone audio while the child reads, recognised in memory and dropped (never written). Per profile, per reading: date, language, level, word counts, seconds, words correct per minute, accuracy. No page text, per-word results or audio | Readings: a year, at most 1000; erasable on the progress screen. Audio: none | No. Proposed: daily totals (readings, minutes, words) in the usage report (C15) |
| `khoj-hub-ctl` | Hub Wi-Fi password, teacher's on or off choice | `/var/lib/khoj-hub-ctl/` | No |
| Boot report | OSTree status and whether the browser runs, on the serial console only | Not kept | No |

### 1.4 Impact reports (`impact/`, only once the school opts in)

| Field | Purpose | Stored in | Retention | Who can see it | Leaves the device? |
|---|---|---|---|---|---|
| Impact day record: per class on this computer, counted profiles, profiles that practised, capped practice minutes, items, skills mastered, checkpoint counts by area and level (with the baseline level); books opened and minutes; the computer's on and active minutes per app category | Measuring learning by group (`impact/METHOD.md`). No profile, name, answer or skill | Made by the practice app and the fleet agent each day | Sent the same day; not kept on the computer beyond the practice app's own data | Root | **Yes, to the school's own hub or school server only**, signed with the computer's fleet key. A class with one student on a computer sends that student's totals, so the hub shows nothing under 10 |
| On the hub: the computers' day records | Input to the term reports | `/var/lib/khoj-impact/inbox/` (user `khoj-impact`) | 400 days after their date, then removed (an anchor per computer is kept) | `khoj-impact` only; never shown | No |
| On the hub: released term reports | Learning levels, gains and use per class, k ≥ 10, differential privacy noise, signed | `/var/lib/khoj-impact/reports/` | Until the school deletes them | School staff on the school dashboard; whoever the school sends the PDF or CSV to | Only as the school chooses (PDF, CSV) |

### 1.5 Beta programme (`beta/`, only when a person sends feedback or a guardian turns the counts on)

| Field | Purpose | Stored in | Retention | Who can see it | Leaves the device? |
|---|---|---|---|---|---|
| Feedback report: category, how often, who is writing (student, guardian or teacher, optional), the words typed, language; optional system report (version, channel, update state, home or school, linked, session, uptime, hardware model and sizes, failed units, up to 40 error lines from 48 hours); optional picture of the screen | Fixing problems testers find (`docs/beta/what-we-collect.md`). Every text is scrubbed on the computer (names known to the computer, Wi-Fi names, email, phone, Aadhaar and PAN numbers, addresses, account and file names, secrets); browser, typing, shell and office log lines are dropped | `khoj-beta`'s memory only, at most 45 minutes after it was prepared (4 reports); a saved file only where the person saves it | Until sent or 45 minutes | The person at the computer, who sees the whole report before Send | **Yes, only when the person presses Send**, to `FEEDBACK_URL` (the project's receiver). The person's own words and a picture only after a guardian or the school admin enters the PIN at that moment (the category and system report alone need none); a picture also needs its own consent tick and is re-encoded without metadata. Off in exam mode |
| Health-count choice (`health_opt_in`, `changed_at`, `last_day`) | Whether to send the daily counts | `/var/lib/khoj-beta/state.json` (0600, dynamic user) | Until changed | `khoj-beta` | No |
| Daily health counts: day, channel, version, boots, good boots, first boots and rollbacks by version, crashes per Khoj service | Release decisions (`docs/beta/health-signals.md`). No device id, time of day or user | Made from the boot log and the journal when sent | Not kept on the computer | Shown on Settings > Software updates exactly as sent | **Yes, once a day, only after a guardian, a school admin or the dashboard (`health_reports`) turned it on**, to `HEALTH_URL` |
| On the receiver: feedback issues and pictures | Read by the maintainers | A private GitHub repository (issues; pictures on a branch). **GitHub stores and processes them outside India** | At most 18 months, sooner on request (report number) | The project's maintainers; GitHub as processor | Comes from the computers above; the receiver scrubs again |
| On the receiver: health totals per day, channel and version | Release gate | A file on the receiver (`health-totals.json`), not GitHub | 120 days | The release team; versions with under 5 reports show no numbers | No. Addresses are used for rate limits in memory only; the proxy keeps no access log of addresses |

## 2. On the dashboard (run by the family, school or NGO)

SQLite database (`0001_init.sql`, `0004_os_devices.sql`). Secrets are stored only as SHA-256 hashes.

| Field | Purpose | Table | Retention | Who can see it | Comes from |
|---|---|---|---|---|---|
| Guardian email | Sign-in, audit log actor | `users.email` | Until the account is deleted | Admins | The admin who invites the guardian |
| Password hash | Sign-in | `users.password_hash` | Until changed | Nobody (hash) | The guardian |
| Session | Signed-in browser: token hash, CSRF token, created and last-seen times. No IP address or user agent | `sessions` | 7 days at most (`SessionMaxAge`), less if idle | Nobody | The guardian's browser |
| Group name | A family or a class | `groups.name` | Until deleted | Admins; members of the group | The admin or guardian |
| Group members | Which guardians see which computers | `group_members` | Until removed | Admins | The admin |
| Computer nickname | Name chosen on the link page. The hint suggests "Asha's computer", so it often holds the child's first name | `devices.nickname`, `device_claims.nickname` | Until the computer is unlinked or its data erased | Admins; members of the group | The guardian |
| Computer name and own id | What the computer called itself, and its UUID | `devices.device_name`, `os_devices.os_device_id`, `device_claims` | As above. Unused claims: 24 hours after they end | Admins; members of the group | The computer |
| Rules (policy), revision, who saved them and when | Device policy | `os_devices.policy`, `updated_by` (guardian email), `updated_at` | Until unlinked | Admins; members of the group | The guardian |
| Help alerts and clock changes per day | Tells the guardian how often the child asked for help, and how often the clock was changed. Counts only | `os_usage.safety_alerts`, `os_usage.clock_changes` | As daily minutes | Admins; members of the group | The computer (decisions C13, C14) |
| Last check-in | Shows whether the computer is checking in | `os_devices.last_seen_at`: one value, the hour (rounded down), no history. The exact time of the last poll is kept in memory only, for "online now" (remote lock) | Overwritten; deleted with the computer | Admins; members of the group | The computer (decision C1) |
| Last usage report | Shows when time was last reported | `devices.last_report_at` | Overwritten, at most once an hour | Admins; members of the group | The computer |
| Maths practice per day (`0015_os_usage_practice.sql`) | Report says on how many days this week there was maths practice, for how long in all, and how many new skills were learnt. Two numbers per day, summed over everyone on the computer; no questions, answers or levels | `os_usage.practice_minutes`, `os_usage.practice_skills` | As daily minutes | Admins; members of the group | The computer (policyd, from the practice app) |
| Reading coach totals per day (`0016_reading.sql`) | Report says on how many days this week the coach was used, for how long and how many words were read; for each child too on a shared computer. Sessions, minutes and words per day, for the computer and per family profile. Never speed (`wcpm`), accuracy or recordings (C15) | `os_usage.reading_*`, `os_profile_usage.reading_*` | As daily minutes | Admins; members of the group | The computer (policyd, from the reading coach) |
| **Computer minutes per day** | Daily computer time, the only usage data | `os_usage (date, minutes)` | `retention_days` setting, default 400 days (security review D2), or until unlinked or erased | Admins; members of the group | The computer |
| Each family profile's minutes per day (new, `0013_os_profile_usage.sql`) | On a computer more than one child uses, Report shows each child's own days. The profile's id, its name as typed on the computer (at most 64 characters, often a child's first name), `student` or `parent`, and minutes per date. No avatar, apps or times; at most 8 profiles. Parent profiles are stored but not shown | `os_profile_usage (date, profile_id, name, kind, minutes)` | As daily minutes, or until unlinked or erased | Admins; members of the group | The computer (khoj-profiles, through policyd) |
| OS update status (`0012_os_update_status.sql`, `0014_os_update_checked.sql`) | The child's page says which Khoj OS version runs and whether an update is ready or paused. Channel, version, commit, state, staged version, the computer's time of the status and of its last check, and when it arrived. No personal data | `os_update_status` (one row per computer, overwritten) | Until unlinked or erased | Admins; members of the group | The computer |
| Audit log | Who linked, approved, changed rules or unlinked which computer, and when. Computers are named by id; an erased computer's old entries say "erased computer" | `audit_log (at, actor, action, detail)` | One year, then deleted by the daily retention job (decision C4) | Admins | The dashboard |
| Request log | Method, route pattern, status, time taken. Never the path, query or IP address | Server log (stderr) | The operator's log setup | The operator | The dashboard |
| Rate-limit keys | Client IP address, sign-in email | Memory only | 15 minutes to 1 hour | Nobody | The request |
| Browser dashboard tables `days`, `day_minutes` | Blocked-page count per day, and learning minutes per day and subject. **Only filled if the Khoj browser is also linked** to the same dashboard with its own pairing; Khoj OS itself never writes them | `days`, `day_minutes` | `retention_days` | Admins; members of the group | The Khoj browser (finding C12) |
| Push subscriptions (new, `0010_os_notify.sql`) | Sends a guardian's browser the notifications they turned on. The browser's push endpoint (an address at Google, Mozilla, Apple or Microsoft) and its two public keys, language, when made and last used. One per guardian per browser, at most 10 | `push_subscriptions` | Until the guardian turns notifications off in that browser, the push service says the subscription is gone, or the account is deleted | Nobody in the UI (the guardian sees "on in this browser") | The guardian's browser |
| Notification settings (new) | Which kinds the guardian turned off, and their quiet hours | `notify_prefs` | Until the account is deleted | The guardian | The guardian |
| Once-keys (new) | That a week's summary (`weekly:<year>-W<week>`) or a date's "time is over" (`time_over@<date>`) was already pushed for a computer, so it is pushed once | `notify_once (device_id, key, at)` | 14 days, or until the computer is unlinked or erased | Nobody | The dashboard |
| Notification contents | The computer's nickname and fixed text ("more time asked", "time is over", "a safety alert", "the clock was changed"). **Never a website, address, page or window title, search, or anything the child typed or saw** (contract, "Guardian notifications"). Encrypted for the guardian's browser; the push service cannot read it | Not stored | Not stored on the dashboard; the push service keeps an undelivered message until its time to live (5 minutes to 24 hours) | The guardian's browser | The dashboard |

Nothing on the dashboard holds browsing history, site visits, searches, screenshots, keystrokes, questions, files or
location. The dashboard has no analytics, ads or third-party scripts (its CSP allows only its own origin).

### 2.1 The school dashboard (`school/`, `khoj-school`, run by the school or an NGO for it)

Full detail is in `school/DATA.md`. The school is the Data Fiduciary. One SQLite file (`/var/lib/khoj-school/school.db`,
0600, user `khoj-school`); every row belongs to one school and is deleted with it.

| Field | Purpose | Table or place | Retention | Who can see it | Leaves the server? |
|---|---|---|---|---|---|
| Student name (60 characters), roll number (12), class | Rosters, bookings, the lab sign-in screen | Students, classes | Until the student or class is deleted | Admins, head teacher, the class's teachers | Name and class go to the lab computers the class is booked into, while booked |
| Student sign-in PIN and QR card secret, as hashes | Sign-in on a lab computer | Students | Until reset or reprinted | Nobody (shown or printed once) | The hashes, to the same computers |
| Student photo (optional, JPEG, at most 48 KB) | Young students pick their own face to sign in | Students | Until removed | As the name | With the name (finding K1) |
| Take-home computer's student | Which student the school gave a computer to | Computers | Until changed or released | Admins, lab in-charge | The roster entry, to that computer only |
| Staff email, name, role, password hash (argon2id) | Sign-in, people list, audit log | Staff | Until the operator deletes the account | Admins of each school the person belongs to | No |
| Staff sessions, sign-in codes and links, invitations (hashes) | Signing in and joining | Sessions, codes, invitations | Sessions 12 hours; codes 15 minutes; invitations 7 days (deleted 30 days later) | Nobody (hashes); admins see invitations | No |
| Audit log (who, what, when; never a PIN, token or password) | Accountability | Audit log | 400 days | Admins | No |
| Computers: name, own id, lab, ownership, OS version, update channel and state, last seen, lock state, commands | Running the lab | Computers, commands | Until released; commands 30 days after they end; pairing requests 15 minutes (deleted a day later) | Admins, lab in-charge | No |
| Minutes of use per computer per day | Lab use. Not linked to a student (several share a computer) | Usage | 400 days | Admins, teachers | No |
| Parent link for a take-home computer (hash) | The parent page shows the school's rules for that computer | Computers | Until the computer is released | The parent with the link | No |
| Exam class summary (count, submitted, mean, median, top, four bands) | Shown from `exam/`; never one student's marks | Not stored | - | Teachers | No |
| Learning-report opt-in (`impact.json`: school code, name, district, deciding role, date, notice version) | Turns on `impact/` reports (section 1.4) | `impact.json` | Until turned off | Admins | Read by `impact/` on the hub |
| Rate-limit keys (IP address or email) | Limits | Memory only | At most an hour | Nobody | No |

Not asked for, and dropped by the CSV import: date of birth, gender, caste or category, religion, Aadhaar or any
government id, address, phone numbers, parents' names, health or disability, marks. Usage reports that carry
`safety_events` are refused (decision C13); help-alert and clock-change counts are checked and dropped. The server log
never holds a path, query, IP address, email or form data.

## 3. What tracks a child beyond daily totals

The contract (`docs/contracts.md`, "Privacy rules") and DPDP s.9(3) say: daily totals only, no tracking or behavioural
monitoring. These are the places where the code on `main` goes beyond daily totals, or could be used that way.

| # | Severity | Where | Problem | Proposed fix | Status |
|---|---|---|---|---|---|
| C1 | Medium | dashboard | `os_devices.last_seen_at` was updated on every policy poll (every 5 minutes) and shown as "seen 3 minutes ago". A guardian who keeps the page open could watch when the child's computer is on. | Store one current value rounded to the hour, with no history; "online" for remote lock uses the live poll, held in memory only. | **Fixed** (decision; dashboard) |
| C2 | Medium | dashboard, policyd | Unlinking **on the computer** (Parent and teacher settings) calls `POST /api/v1/unenroll`, which this dashboard module does not implement for Khoj OS computers (and `MERGING.md` item 9 tells the merged server to refuse Khoj OS tokens on browser endpoints). The dashboard keeps the child's daily totals and the computer's name for up to 400 days after the guardian withdrew. | New device endpoint `POST /api/devices/erase` that deletes the computer and all its data. policyd calls it on unlink and on erase. | **Fixed in this change** (contract and both sides) |
| C3 | Medium | dashboard | Erasure was incomplete. After a computer is unlinked on the dashboard, its nickname (often the child's name) stays in `audit_log.detail` and in `device_claims` (up to 24 hours), and SQLite keeps deleted rows in free pages and the WAL until they are reused. | Erase also deletes the computer's claims and replaces its nickname in old audit entries; audit entries name the computer by its id; the database runs with `secure_delete` on. | **Fixed in this change** |
| C4 | Medium | dashboard | The audit log was never purged in this module. Rule 6 asks for logs to be kept for one year, and data minimisation asks for no more than needed. | Delete audit entries after one year, whatever the data retention setting, and never put the child's name in them. | **Fixed** (decision; dashboard, with a test) |
| C5 | Low | setup, dashboard | Setup and the link page suggest a computer name with the child's first name. There is no way to correct the name later on the computer or the dashboard (right to correction). | Hint text: "a name you will recognise, such as Room 2 or Asha"; add rename on the dashboard computer page and in guardian settings. Erase resets the name. | Proposed; erase resets the name in this change |
| C6 | Low | policyd, dashboard | Today's total is reported up to once an hour, so a guardian who looks every hour can see roughly when the child used the computer today. | Accept as a daily total (it is the same number the child sees), and say so in the notice. Optional: report today's total only every 3 hours. | Documented in the notice |
| C7 | Low | policyd | With the family filter on (default), every site name the child's browser looks up is sent to Cloudflare for Families (security review S2). | Say so in the setup notice and the privacy notice; offer to turn the family filter off. | **Fixed in this change** (notice) |
| C8 | Medium | image, browser | School labs share one browser profile: one child's sign-ins, history and saved passwords are left for the next child (security review S1). | Per-session ephemeral profile in school mode, or a guest session wiped at logout. | Open (image and browser owners) |
| C9 | Low | tutor, image | The tutor writes one journal line per question (time, language, refusal reason such as `companion`). The journal has no retention cap set by Khoj OS, and the contract promise "a guardian can erase logs" has no control yet. | Log hourly counts instead of one line per question; ship a journald drop-in with `MaxRetentionSec=30day`; have "Delete my child's data" rotate and vacuum the journal. | Proposed |
| C10 | Low | dashboard | `users` has no "delete my account" for a guardian, and the admin cannot remove a guardian in this module. | Account deletion for guardians (the browser server's admin pages). | Proposed (dashboard owner) |
| C11 | Low | policyd | The OS browser policy does not turn off the browser's own reporting (metrics, URL-keyed data collection, search suggestions, spell-check service). The Khoj browser may turn these off itself; the OS should not rely on it. | Add `MetricsReportingEnabled: false`, `UrlKeyedAnonymizedDataCollectionEnabled: false`, `SearchSuggestEnabled: false`, `SpellCheckServiceEnabled: false`, `SafeBrowsingExtendedReportingEnabled: false` to `ChromiumPolicy`. | Proposed (policyd owner) |
| C13 | Medium | safety, policyd, dashboard (contract) | The usage report was to carry `safety_events` per day: how many warning screens and DNS-blocked sites the child hit. That is information about the child's behaviour, not computer time. `safety_alerts` is different: the child chooses to ask for help. | Keep `safety_events` on the computer and send only `safety_alerts`. The help button should tell the child that their guardian will be told (safety owner). | **Fixed** (decision): the dashboard refuses `safety_events`; contracts and notices name only the help count. The other six languages fall back to English or Hindi until translated |
| C14 | Low | policyd, dashboard (contract) | Each `clock_changed` event went to the dashboard with its time to the minute, which told the guardian roughly when the child was at the computer. | Send only a daily count (`clock_changes` on the usage report); the times stay on the guardian screen. | **Fixed** (decision; policyd and dashboard). `POST /api/devices/events` is retired and the old event times are deleted by migration `0008` |
| C15 | Low | reading coach, policyd (contract) | Proposed: the usage report carries each day's reading totals. Words correct per minute and accuracy are a learning result about one child; sending them daily to a guardian is more than computer time. | Send `sessions`, `minutes` and `words` only; keep `wcpm` and `accuracy` on the computer (the child's progress screen) unless the notice names them. | Proposed (contracts, "Reading coach") |
| C16 | Low | dashboard (notifications) | New: push notifications go through the guardian's browser vendor (Google, Mozilla, Apple or Microsoft). The message is encrypted, but the vendor sees when a notification is sent to that browser, so the timing of "time is over" or "more time asked" can tell it roughly when a child uses the computer. A notification shown on a locked phone can be read by anyone holding the phone. | Contents are fixed text with no site, title or child input; each kind can be turned off; quiet hours; the privacy notice names the push service as a processor chosen by the guardian's browser. | **Done in this change** (notice text to add: privacy-notice owner) |
| C17 | Low | setup, policyd | Setup asked for an optional parent mobile number "to help recover the PIN", and policyd stored it, but no recovery path used it (the forgotten-PIN paths are the dashboard, the school's recovery code and the paper recovery code, `docs/contracts.md` "Forgotten PIN"). Data minimisation (DPDP). | Setup no longer asks or sends it; the line is gone from the notice (`2026-12-v2`). policyd ignores `guardian_phone` in `/v1/onboarding`, no longer has the field or `guardian_phone_hint`, and drops an old value at the next save. | **Done in this change** |
| C12 | Low | dashboard (browser tables) | If the Khoj browser on the same computer is also linked, the dashboard stores learning minutes per subject per day and a blocked-page count. These are still daily totals, but the Khoj OS notice does not mention them. | The privacy notice template covers them; setup tells the guardian that only Khoj OS links. | Documented |
| B1 | Medium | beta | A student can send a feedback report (free text, and a picture of the screen with their own tick) straight to the Khoj project's receiver, with no guardian step. For that report the project, not the family or school, is the Data Fiduciary, and a child's data needs verifiable parental consent. The setup notice also says "there is no Khoj company server". | In a student session, either ask for the guardian PIN (or school admin PIN) before Send, or send only the category and the system report, with no free text or picture. Say in the notices that beta builds can send feedback to the Khoj project. | Notice wording fixed (setup, English and Hindi); the Send gate is proposed to the beta owner |
| B2 | Medium | beta | Reports are stored as issues in a private GitHub repository, so GitHub processes them, outside India. | Name GitHub and the transfer in the privacy notice and in `docs/beta/what-we-collect.md`; keep the 18-month limit; record the project as a Data Fiduciary in the breach runbook. | Proposed (beta owner, notice template) |
| B3 | Low | beta | Text is scrubbed, but a picture of the screen can still show a name, a face or a message. | Keep the cover tool and the separate tick. With B1, no picture from a student session without the guardian. | Proposed (beta owner) |
| B4 | Low | beta | The receiver sees each computer's IP address (rate limits, memory only). A reverse proxy in front of it may log addresses. | The receiver's deployment notes should turn off address logging in the proxy, or keep it for days, not months. Health counts (no device id, versions with under 5 reports hidden, 120 days) are fine as built. | Proposed (beta README) |
| K1 | Medium | school | Student photos are a child's image, kept on the server and sent to the lab computers the class is booked into. A photo is optional and small, but it is not needed to run a lab, and the school exemption covers what is needed for education. | Keep photos off unless the school turns them on; when on, the school's notice to parents names them, and a guardian can ask for removal. Delete a photo from a lab computer when the booking ends. | Proposed (school owner) |
| K2 | Low | school | Names (and photos) of every booked class sit on shared lab computers. | The lab computer should drop the roster when the booking ends, and erase it with "Delete my child's data". Confirm in `school/DATA.md`. | Proposed (school owner) |

Nothing found sends data to Khoj, to an analytics service or to an ad network. No browsing history, screen, keystrokes,
questions or location are collected by the OS or the dashboard.
The beta programme (1.5) is the one flow to the project: a feedback report a person reviews and sends (a picture of the
screen only with its own consent), and opt-in daily counts with no device id.

## 4. Data flows

```
child's computer                                               dashboard (run by the operator)
------------------                                             -------------------------------
policyd  -- POST /api/devices/claim/start {device_id, device_name} -->  device_claims
         -- GET  /api/devices/claim/status                       -->  (token, once)
         -- GET  /api/devices/policy, command poll               -->  os_devices.last_seen_at (the hour only)
         -- POST /api/devices/usage {days: [{date, minutes,      -->  os_usage, os_app_usage
              apps, safety_alerts, clock_changes}],                   os_profile_usage
              profiles: [{id, name, kind, days: [{date, minutes}]}]}
         -- POST /api/devices/erase (unlink or erase)            -->  deletes the computer and its data
khoj-beta -- feedback report (only on Send), daily health   -->  the Khoj project's receiver (beta builds only;
              counts (only if turned on)                         section 1.5, findings B1 to B4)
browser  -- DNS lookups (family filter on)                       -->  Cloudflare for Families (third party)
khoj-web -- GET ncert.nic.in/textbook/pdf/...                    -->  NCERT (third party, no personal data)
guardian's phone or PC -- HTTPS, signed in --------------------->  the dashboard pages
dashboard -- Web Push, encrypted (RFC 8291), VAPID-signed ------->  the guardian's browser push service (Google, Mozilla,
             {computer nickname, kind, fixed text}                  Apple or Microsoft; third party, sees an encrypted
                                                                    message, its size and time, and the endpoint)
```

## 5. Keeping this map true

- `compliance.yml` fails if code adds analytics or telemetry calls, or a web page loads anything from another host.
- When a component adds a field that is stored or sent, add a row here in the same push.
