# Exam mode for school labs

Khoj OS exam mode runs class tests, online tests and board practicals on the lab's own computers, with no internet. It
is built for exams like the Kerala Class 10 IT exam, Tamil Nadu online tests and CBSE practicals, where marks are final
the same day.

- **The exam server** runs on one computer: the teacher's PC or the classroom hub. It holds the question bank, papers,
  exam profiles, seat plans and results. The school admin and invigilators use its console in a browser on that computer.
- **The exam agent** runs on every lab PC. When the invigilator starts an exam, the agent locks the PC down to the rules
  of the exam profile, opens the exam page full screen, saves every answer on the PC and sends it to the server, and
  signs everything with the PC's own key. When the exam ends, it puts the PC back as it was.

Everything stays on the school's network. Nothing is sent to the internet, and there is no camera or microphone.

## Setting it up

1. On the computer that runs exams, turn the server on and make the school admin account:

   ```sh
   sudo systemctl enable --now khoj-exam-server
   ```

   Then open `http://127.0.0.1:8761/` on that computer. The first visit asks for the admin account. From the command
   line instead: `echo 'password' | sudo khoj-exam useradd -state /var/lib/khoj-exam-server admin`.

   The console opens only on the server's own screen. To use it from another computer, add its address to
   `-admin-from` in a drop-in for `khoj-exam-server.service`.
2. On every lab PC, point the agent at the server in `/etc/khoj/exam.conf` (a copy of `/usr/lib/khoj-os/exam/exam.conf`):

   ```sh
   SERVER=http://10.42.0.1:8761
   ```

   Each lab PC then shows up under **Lab computers** in the console, with its host name and key fingerprint. The agent
   starts as soon as the file is there (`khoj-exam-agent.path`), with no restart. A PC with no `exam.conf` (and no
   earlier exam in `/var/lib/khoj-exam`) does not run the agent at all.
3. In the console: add invigilators (**People**), a seat plan per lab, questions (**Question bank**), a paper and, if the
   ready-made profiles don't fit, an exam profile.

## Roles

| Role | Can |
|---|---|
| School admin | Everything below, plus exam profiles, seat plans, people, accepting a reinstalled PC's new key, the audit log and dashboard tokens |
| Invigilator | Question bank and papers, create, start, pause, extend and end exams, pause, resume, extend or submit one seat, let a student in on another PC, marking, reports |
| Student | Types a roll number on the lab PC and sits the exam. No account and no password |

Every action in the console goes into the audit log (`/var/lib/khoj-exam-server/audit.log`). Each line carries the
hash of the line before it, so a changed or removed line shows up as a broken chain on the **Audit log** page.

## Exam profiles

A profile is a reusable set of rules. Three come ready: **Board IT practical**, **Unit test MCQ** and **Open-book
research**. A profile sets:

| Area | Choices |
|---|---|
| Apps | Any of Books, Wikipedia, Coding (Python), LibreOffice Writer and Calc, or none. The tutor, Ask and the open browser are always off |
| Internet | Off, or only listed sites (`example.org`, `*.example.org`) |
| Devices | USB storage, printing, screenshots, copy and paste between apps: each on or off |
| Timing | Duration; fixed start (every clock starts with the exam) or flexible (each starts at sign-in); latest sign-in; breaks after so many minutes |
| Extra time | For the whole exam (invigilator), per seat in the seat plan (accommodations), or per student during the exam |
| Order | Questions and options shuffled per student, or fixed |
| Moving through the paper | One question per page or all on one page; going back on or off; a review list before submitting |
| Saving | How often answers go to the server (2 to 60 seconds). Answers are saved on the PC as the student types |
| Power cut or lost connection | That student's clock pauses, or keeps running |
| Accessibility | Larger text, screen readers, read aloud (for students with the read-aloud accommodation in the seat plan) |
| Language | English, Hindi, or both side by side |
| Calculator | None, basic or scientific, on the exam page |
| Rough-work pad | On or off. It stays on the PC and is never marked |
| Signals for the invigilator | Leaving the exam page, idle time. **There is no camera, no microphone, no screen capture and no keystroke log.** Disconnects, power cuts and refused pastes are always logged |
| Results | Shown to the student right after submitting, after the teacher releases them, or never |
| Marking | Multiple choice and numeric answers are marked automatically, with optional negative marks. Short answers and practicals go to the marking queue with their rubric |

## The question bank

Import CSV, JSON or Markdown in the console. Text can be English, Hindi or both. Questions are tagged by class, subject
and chapter. Images are uploaded separately (**Upload an image**) and named in the question's `image` field. Examples:
`samples/class10-it.md`, `samples/class8-science.csv`, `samples/class6-maths.json`.

Question types: `mcq` (one correct option), `numeric` (a number, with a tolerance), `short` (a typed answer, marked by a
teacher) and `practical` (a program or task typed in a code box, with starter code, marked against a rubric).

- **CSV** columns: `id,type,class,subject,chapter,marks,negative,text_en,text_hi,option1_en,option1_hi,...,option8_hi,answer,tolerance,image,rubric,starter`.
  `answer` is the correct option's letter (A to H) or the number. `rubric` is `text | marks; text | marks`, and a text can
  be `English / Hindi`. Only `type` and some text are required; a missing id gets one.
- **JSON**: `{ "questions": [ { "id", "type", "text": { "en", "hi" }, "options": [ { "en", "hi" } ], "correct": 0,
  "value": 3.14, "tolerance": 0.01, "marks": 1, "negative": 0.25, "rubric": [ { "text": { "en" }, "marks": 2 } ],
  "starter": "...", "image": "...", "tags": { "class": 10, "subject", "chapter" } } ] }`, or just the array.
- **Markdown**: a `## id` line starts each question, then `key: value` lines (`type`, `class`, `subject`, `chapter`,
  `marks`, `negative`, `en`, `hi`, `answer`, `tolerance`, `image`, `rubric: text | marks`, `starter:` followed by a fenced
  code block) and options as `- [ ] English | Hindi`, with `- [x]` for the correct one.

Lines that can't be imported are listed with their line number; the rest go in.

## Seat plans

A seat plan is a CSV: `seat,row,col,device,roll,name,extra_minutes,read_aloud,large_text`. `device` is the lab PC's host
name (or its device id). `roll` and `name` may be empty, and then any roll number can sit there. Example:
`samples/lab-a.csv`.

When a student signs in on a seat that belongs to someone else, after the latest sign-in time, or on a different PC from
where they started (a PC that broke), the console shows **Needs you** on that seat and the invigilator lets them in or
refuses. A student who moves PC keeps their answers and their time.

## During the exam

The console shows the lab as a floor plan: each seat with its roll number, status (answering, submitted,
disconnected, needs you, paused, on a break, not started, absent), time left and how often the student left the page.
Choosing a seat shows its computer, lockdown state and event log, and the actions for that seat.

On the lab PC, the exam page shows the paper in one calm column, the time left as a number and as a bar, whether the
answers are saved, and a map of the questions. It works on its own when the server can't be reached: answers stay on
the PC and go to the server when it is back.

**Power cuts.** Answers are written to disk on the PC as the student types (`/var/lib/khoj-exam/attempt.json`, written
atomically and synced). When the PC comes back, the agent locks it down again before the page opens, and the student
carries on from where they were, with the time the profile allows: paused while the PC was off, or not.

## Translations

The exam page and the console keep their words in `exam/i18n/<locale>.json` (the shared format, `docs/i18n.md`).
English and Hindi are complete; the other six languages fall back as the shared loader does. The catalogs are built
into `khoj-exam` and served at `/i18n/` by the agent and the server. Paper text is not in the catalogs: it comes from
the question bank, in English, Hindi or both.

## Lockdown

While an exam runs on a PC, the agent:

- loads an nftables table (`inet khoj_exam`) so the student's programs reach only the exam page, the apps the profile
  allows, and the allowlisted sites. The tutor is refused. The rest of the system (updates, policyd) is not affected.
  A plain web address the student tries is answered with a calm "This site is closed during the exam" page instead
  of a browser error;
- blocks USB storage with a runtime udev rule and modprobe rule, and turns off any USB stick already in;
- sends the kiosk to the exam page;
- tells khoj-policyd (`POST /v1/exam` on its admin socket) so the browser policy allows only the exam's sites, and
  printing, screenshots, clipboard and downloads follow the profile. The invigilator sees whether policyd acknowledged it.

A student who mistypes their roll number waits for the invigilator, and can also press "Go back and type it again"
on that screen, which takes the request back.

All of it is runtime state under `/run`: a reboot outside an exam leaves nothing behind. If something goes wrong, the
school admin can unlock a PC with `sudo khoj-exam unlock`.

## Integrity

- Every lab PC has its own Ed25519 key (`/var/lib/khoj-exam/device.key`). Every message to the server, the final
  submission included, carries a timestamp and the PC's signature. The server keeps the first key it saw for each PC; a
  different key is refused until the school admin accepts it (after reinstalling a PC).
- Each seat has an event log (sign-in, leaving the page, idle, disconnect, reconnect, power cut, paste refused,
  invigilator actions), hash-chained like the audit log.
- The report marks each student's submission as signed and valid, missing or invalid. **Signed submissions (JSON)** has
  every submission exactly as the PC signed it, with the public keys, for anyone to check later.

## Marking and reports

Multiple choice and numeric questions are marked as soon as they are submitted. Short answers and practicals appear in
**Marking**, question by question, with the rubric to tick; students show by roll number only.

**Reports** show, per exam:

- per student: total, percentage, grade (CBSE nine-point A1 to E, Kerala A+ to E, or none), pass at 33%, signature,
  times they left the page;
- per question (item analysis): difficulty (share of marks scored), discrimination (top 27% against bottom 27%), how
  many chose each option, and a flag for questions that are too hard, too easy, don't separate students, or look
  miskeyed;
- for the class: sat, passed, mean, median, highest, lowest, grades.

Downloads: results (CSV, PDF), mark sheet in the school register layout (CSV, PDF), question analysis (CSV), event logs
(CSV) and signed submissions (JSON). CSV files are UTF-8 with a byte-order mark, so spreadsheets show Hindi correctly.
PDFs use the standard PDF fonts, which have no Devanagari, so Hindi text appears only in the CSV files and the console.

The school dashboard can show a read-only summary (exam names, states, class averages, no names or roll numbers) with a
token from **People**, **Dashboard summary**.

## Program and files

One program, `khoj-exam`:

| Command | Does |
|---|---|
| `khoj-exam server` | The exam server and console. State in `/var/lib/khoj-exam-server` |
| `khoj-exam agent` | The lab PC agent and the exam page on `127.0.0.1:8760`. State in `/var/lib/khoj-exam` |
| `khoj-exam useradd [-role admin\|invigilator] NAME` | Adds a console account (password on stdin), with the server stopped |
| `khoj-exam unlock` | Lifts the lockdown on this PC now |
| `khoj-exam fingerprint` | This PC's key fingerprint, to compare with the console |

| Path | What |
|---|---|
| `cmd/khoj-exam` | The program |
| `internal/server` | Server, console API, exam clock, marking |
| `internal/agent` | Lab PC agent and the exam page's API |
| `internal/lockdown` | Firewall, USB, kiosk and policyd |
| `internal/bank` | CSV, JSON and Markdown import |
| `internal/report` | Scores, item analysis, CSV and PDF |
| `internal/sign`, `internal/store` | Signatures and hash chains; atomic files |
| `www/student`, `www/admin` | The exam page and the console |
| `systemd`, `conf` | Units, the kiosk drop-in, tmpfiles, the default config |
| `samples` | Example question banks, seat plan and profiles |
| `tests` | The end-to-end test (`.github/workflows/exam.yml`) |

## Tests

Everything is built and tested in GitHub Actions (`.github/workflows/exam.yml`), never on a developer machine: Go unit
tests, an install check, and an end-to-end run with an exam server and three lab PCs in containers. The end-to-end run
applies two different profiles and checks each one's rules (sites, apps, USB, clipboard, layout, clock on power cut,
results), kills a lab PC mid-exam and resumes it, then marks, releases and checks every export. Screenshots of every
screen are in the run's `exam-screenshots` artifact.
