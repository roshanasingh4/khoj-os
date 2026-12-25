# fleet: lab health and use reports

Khoj OS labs usually fail quietly. A disk dies, the UPS battery wears out, an update never finishes, or the lab
just stops being opened, and nobody outside the school finds out until the funding review. `fleet/` gives a
headmaster, a block officer and a funder the same short, checkable answer: is each school's lab working, and is it
used?

It has three parts:

| Part | Runs on | What it does |
| --- | --- | --- |
| `khoj-fleet-agent` | every lab computer | Counts the day and samples health. Signs one record a day, chained to the day before. |
| `khoj-fleet-collect` | the school's hub, or one teacher's computer | Takes the records over the lab network, checks them and keeps them. Sends them to the district by upload, USB stick, QR codes or PDF. |
| `khoj-fleet-server` | an optional district or NGO server | Checks every record again. Shows each school and computer as working, needing attention or not working. Exports CSV and PDF. |

`khoj-fleet-verify` checks a report file on its own, with no server.

## What is collected, and what is not

Each computer writes one record per day. It contains only these counts and readings:

- **Use:** minutes switched on and minutes with keyboard, mouse or touch input. Also the number of sessions (split
  by 10 idle minutes) and minutes per kind of app. The kinds are books, tutor, reference, coding, learning, office,
  creative, web and other.
- **Health:**
  - disks: SMART status, reallocated and pending sectors, and wear;
  - free space;
  - uptime and the last boot;
  - the OS version and its OSTree deployment, including whether an update is staged;
  - failed systemd units;
  - battery or UPS state;
  - boots, power cuts (a boot after the agent was not stopped), and minutes on battery;
  - maker, model and serial number, used for asset registers.

Nothing in a record names or identifies a student. There are no accounts, names, web addresses, file names,
screenshots or keystrokes. The agent reads `/dev/input` only to learn that input happened. It drops the event
contents unread and keeps only the time of the last event. The record format refuses unknown fields and app kinds
outside the list above, so a site name cannot slip in as an app kind (`internal/record`, `check`).

## How a report travels

```
lab computers --(LAN, :8762)--> hub (khoj-fleet-collect) --upload-----------> district server
                                                        \--USB stick (.khojfleet + PDF) --/
                                                        \--QR codes, scanned by a phone --/
                                                        \--PDF, signed records inside ---/
```

- **Finding the hub.** The agent sends to `COLLECTOR` in `/etc/khoj/fleet.conf`. If that is empty, it uses the hub
  heard announcing itself over UDP on port 8762, and only from a private address. On the hub itself it sends to
  `127.0.0.1:8762`.
- **At the hub.** The collector keeps one file of records per computer. It refuses any record that does not
  verify, or that conflicts with one it already holds. It keeps a copy of each refusal and passes it on, so the
  district sees the attempt.
- **Teacher's page.** The page at `http://127.0.0.1:8763` (this computer only) has four buttons: *Save to USB
  stick*, *Show QR codes*, *Download PDF* and *Upload now* (or, before the hub is joined, *Connect to the district*).
  The QR page cycles the codes with pause, back and next, and names the district's import page.
- **Upload.** A teacher pastes the district's join code (`kfj1.`...) under *Connect to the district*. The hub keeps
  the server's address and the school's upload token in `district.json` (mode 0600) in its state folder and sends
  straight away. `SERVER` and `TOKEN_FILE` in `fleet.conf` still work; a joined server comes first. The collector
  sends only records the server does not have yet, every 6 hours or when a teacher asks.
- **QR codes** carry the last 7 or 31 days, in codes of 450 bytes each. The import page on the server scans them
  with a phone camera (or takes the text pasted from any QR app), in any order.
- **The PDF** is readable on any phone and printable. The signed records are attached to it. Its last page prints
  the attachment's SHA-256 and the command to check it. PDFs are in English. The server's pages, in English and
  Hindi, print well for a Hindi copy.

**Learning reports** (impact/, only once a school opts in) use the same keys and the same path to the hub, and stop
there. Practice and khoj-web post the day's class totals to the agent (`POST /v1/impact/day`). The agent signs
them, with its own lab totals, as a separate chain under `khoj-impact/day/v1`. The collector checks each record and
writes it into impact's inbox, `/var/lib/khoj-impact/inbox/`. Impact records never go to the district server.

## Status rules

School days are Monday to Saturday.

| | A computer | A school |
| --- | --- | --- |
| **Not working** (red) | No report for 6 or more school days. A failing disk (SMART). Under 3% free space. Records that do not verify. No report ever. | Records that do not verify. Half or more of its computers not working. No use at all on 3 of the last 10 school days or more. No reports. |
| **Needs attention** (amber) | No report for 2 to 5 school days. Disk warnings (reallocated or pending sectors, 90% wear). Under 10% free. Failed services. 3 or more power cuts in a week. On battery over 20% of the time. UPS battery to replace. Laptop battery under half its capacity. Missing records. A new key. Reported by two schools. | Some computers not working, or needing attention. Under 30 minutes of use per computer per school day. Many days' records signed within one hour. |
| **Working** (green) | None of the above. | None of the above. |

The rules are in `internal/status`, each with a test. Every status on screen comes with the reasons in words.

## What verification proves, and what it cannot

Each computer makes an ed25519 key when it first starts. The key stays on that computer (in
`/var/lib/khoj-fleet/device.key`, readable by root only). A computer's ID is the first 8 bytes of the SHA-256 of
its public key. Run `khoj-fleet-agent id` to print the fingerprint, for example `3f9a-21c0-d4e5-f601`.

Each day record has a sequence number and the SHA-256 of the previous day's record. The record is signed
(`khoj-fleet/record/v1`). The hub signs the bundle it sends (`khoj-fleet/bundle/v1`). The server checks every
signature and every link when a report arrives. It checks every stored record again each time a page shows it.

**It proves:**

- **Origin.** The record came from the computer holding that key.
- **Integrity.** Nothing in a record changed after it was signed. Changing one minute breaks the signature.
- **Completeness in the middle.** No day between two held days was removed and none was reordered. A removed day
  leaves a hole in the numbers. A changed order or renumbering breaks the links.
- **No rewriting.** A different record with a number already held is a fork. The server keeps the first record and
  flags both.
- **No double counting.** One key reporting for two schools is flagged as moved.
- **The hub's bundle is as the hub made it.** For bundles carried on a USB stick or as QR codes, nothing was added
  or dropped on the way.

**It cannot prove:**

- **That the use was learning.** Input minutes count input. A child moving the mouse counts. So does an
  auto-clicker.
- **That the key was not copied.** Anyone with root on a lab computer can read its key and sign made-up days, and
  those days verify. The server flags many days signed within one hour, which is how back-filled history tends to
  look. That flag is a hint, not proof.
- **That a key belongs to real hardware.** A new key is a new computer. Keys are made by the computers
  themselves, and there is no hardware attestation (TPM). At an inspection, compare the fingerprint each computer
  prints with the one on its server page. A computer that got a new key is flagged *new key*.
- **That the newest days were not removed.** Deleting the latest records leaves no hole unless the hub or the
  server already saw them. That is why computers send to the hub several times a day. The server counts missing
  records against the highest number it has seen.
- **That the dates are true.** Dates and times come from the computer's clock. The hub also notes when it received
  each record, by its own clock. The server keeps both times.
- **A legal signature.** The PDF carries signed data, but the PDF itself is not a PAdES signature. Import and
  `khoj-fleet-verify` read attachments only from PDFs these tools made.

## Files and ports

| Path or port | |
| --- | --- |
| `/usr/lib/khoj-os/fleet/fleet.conf`, `/etc/khoj/fleet.conf` | Settings. The second wins. See `conf/fleet.conf`. |
| `/var/lib/khoj-fleet/` | Agent: `device.key`, `records.jsonl` (append-only), `state.json` (today so far). |
| `/var/lib/khoj-fleet-collect/` | Collector: `collector.key`, `devices/<id>.jsonl`, `status/`, `rejected.jsonl`. |
| `127.0.0.1:8764` | Agent's local API: `GET /v1/today`, `GET /v1/id`, and the learning report hand-offs (`GET /v1/impact`, `POST /v1/impact/practice`, `POST /v1/impact/day`). Minutes per app come from khoj-policyd (`GET 127.0.0.1:8731/v1/usage/apps`). |
| `:8762` TCP and UDP | Collector's lab API (private addresses only; hub mode's phone network `10.42.0.0/24` is refused) and its announcement. |
| `127.0.0.1:8763` | Collector's teacher page. |
| `:8790` | District server, by default. Put it behind HTTPS and run with `-secure`. |

## Running a district server

```sh
khoj-fleet-server user -db fleet.db officer            # asks for a password
khoj-fleet-server serve -db fleet.db -listen 127.0.0.1:8790 -name "Sitapur district" -secure \
  -public-url https://reports.example.org
khoj-fleet-server import -db fleet.db lab-report-*.khojfleet lab-report-*.pdf
```

Schools are added on the server's own page (*Add a school*: code, name, district, block and how many computers the
lab should have). It shows a join code once, for the teacher who looks after the hub; *Make a new join code* on the
school's page replaces a lost one and stops the old one. `khoj-fleet-server school add` still prints a bare upload
token for scripts. With the number of computers set, the school's page and the overview show "38 of 40 computers
joined"; each computer's row shows whether it is up to date, has an update waiting for a restart, or is behind the
newest version in that school. Importing the very same file twice keeps one receipt and says nothing was added.

With `-api-token-file`, the school dashboard (`school/`) can read each computer's health and the verified
reports at `/api/fleet/v1/` (see `docs/contracts.md`, "Lab reports").

The server keeps its data in one SQLite file. Upload tokens and session IDs are stored as hashes. Passwords are
stored with PBKDF2-SHA256. Exports include `days.csv` (one row per computer per day, with the record's hash),
`schools.csv`, and PDF reports for one school or for the district. A school's PDF attaches its signed records, so a
funder can check it with `khoj-fleet-verify` without trusting the server.

## Building and tests

Everything builds and runs in CI (`.github/workflows/fleet.yml`):

- `go test -race ./...`: signing, chaining and every tamper case (`internal/record`), the agent's day counting, power
  cuts and crash safety (`internal/agent`), the status rules, the collector, and the server's import, auth and
  exports.
- `ci-prebuild.sh` builds `bin/`. `install-into-rootfs.sh` puts the agent, the collector and their units into the
  image (`/usr` only). The agent is enabled, and the collector starts with hub mode.
- `tests/e2e.sh` runs three lab computers (the real agent, with simulated history and stand-in hardware), a hub and
  the server. It sends reports every way: upload, USB stick, PDF, and QR codes read back with `zbarimg`. Then it
  edits, deletes, renumbers and replays records and checks that each is caught.
- `tests/screens.mjs` takes screenshots of the server and the hub's page in English and Hindi, light and dark, phone
  and desktop.
