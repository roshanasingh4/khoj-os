# khoj-profiles: family profiles

Most children in low-income homes share one device. On a Khoj OS computer each family member gets a profile: a
separate Linux user with its own home, browser profile, progress and time budget. A child's time is their own, a
sibling's turn cannot be taken, and the Parent corner gives adults the computer without the children's rules.

The API and the policy fields are in [docs/contracts.md](../docs/contracts.md) ("Family profiles").

## What it does

| Part | How |
|---|---|
| Profiles | Up to 8. Each one is a Linux user: `kp-<id>`, home `/var/home/kp-<id>` (mode 0700), in `video render input audio`. The image's own `student` user becomes the first profile, so a computer that had no profiles keeps the child's home and progress. A Parent corner profile is made with it. |
| Profile picker | The login screen, served by khoj-profiles at `http://127.0.0.1:8740/`. It shows each child's avatar, name and time left today (the ring around the avatar empties as time runs out), whose turn it is, and the Parent corner. A profile can have a 4-digit PIN. |
| Sessions | The desktop (`khoj-desktop.service`) or the kiosk (`khoj-kiosk.service`) runs as the chosen profile's user. Between sessions the kiosk runs the picker as `khoj-greeter`, a user with no profile data. |
| Per-profile rules | Daily limit, run hours and allowed apps per child. A rule left unset follows the device policy. When a child's time or hours are over, the session ends and the picker comes back, saying why. |
| Fair turns (rota) | The guardian splits an evening window equally between children, in 5-minute steps. The order turns by one each day, so no child always goes first or last. With "strict" on, only the child whose turn it is can start. |
| Parent corner | PIN-gated: its own PIN, or the guardian PIN. A voice-and-icon home in Hindi and English: web search (SafeSearch), government schemes (official portals only, checked in CI), learning letters in all eight Khoj languages (read aloud with khoj-tts: Piper or eSpeak NG), a resume maker, and the children's books. Its time is never counted against the children. |
| Guardian | `/manage/` (guardian PIN): add, change and remove profiles, give 30 more minutes, set fair turns. |
| Apps | Apps a child may not use are blocked for that child's user with nftables (`inet khoj_profiles`, `meta skuid`), on their local ports (tutor 8733, wiki 8734, coding 8735). |

## Choices

**Users: `useradd`, not `homectl`.** systemd-homed would need a password to unlock each home at every login, and it
encrypts or loops homes. That is too slow for a 4 GB PC and wrong for a kiosk with no passwords. `systemd-homed` is
also not in the image. `useradd` (from `passwd`, which is in the minimal base) runs in the privileged daemon, and only
after the guardian PIN is checked. On OSTree `/etc/passwd` is a normal three-way-merged file, so the users survive
updates. Removing a profile runs `userdel` and moves the home aside to `/var/home/.removed-kp-<id>-<time>`. The files
are kept, not deleted.

**Sessions: the image's own session units with runtime drop-ins, not greetd.** The image has two session units on
tty1: the kiosk (`khoj-kiosk.service`, Cage and the browser) and the desktop (`khoj-desktop.service`, labwc and
khoj-shell, from `desktop/`). Both ran as the one `student` user. greetd would need a package that is not in the image,
a second compositor for the greeter, and new start paths for both sessions. A templated `khoj-desktop@<user>.service`
would break khoj-policyd's restart and "is the session running" checks, which name the units. So khoj-profiles does what
a greeter does with the units the image already has:

1. `40-khoj-profiles.conf` (in `/usr`) orders both units after khoj-profiles.
2. The profile picker always runs in the kiosk, as `khoj-greeter`. A child opens the desktop by default (the kiosk when
   the image has no desktop); the Parent corner opens the kiosk, because its home is one full-screen page. The guardian
   can choose per profile ("Opens in" in the manager, `session` in the API).
3. For the chosen unit khoj-profiles writes `/run/systemd/system/<unit>.d/60-khoj-profile.conf`: `User=`,
   `KHOJ_START_URL` (the first page), `KHOJ_PROFILE`, the user's session bus address, and `Conflicts=`/`After=` on the
   other unit, so a restart stops the other session first. Both units also get `ConditionPathExists=/run/khoj/session/<unit>`
   (resetting the image's `khoj.session=` kernel condition), and only the chosen unit's flag file exists. So only that
   unit starts, at boot too, and khoj-policyd's `try-restart` of the kiosk never brings it back under the desktop.
4. Then `systemctl daemon-reload` and a restart of the chosen unit. logind gives the new user the seat, because both
   units have `PAMName=login`. Their `ExecStart` and flags stay their owners' own. khoj-policyd's time-over page still
   wins in the kiosk: its `EnvironmentFile` (`/run/khoj/kiosk.env`) overrides `Environment=`.

A switch takes one daemon-reload and one session restart (about 1 to 2 s on an old PC).

**Before onboarding nothing changes.** With no onboarding, khoj-profiles writes no drop-in. The kiosk runs as `student`
and khoj-web sends it to `/setup/`. The picker appears from the next boot after onboarding, or as soon as the guardian
opens it from `/manage/`.

**The UI is served by khoj-profiles** on its own origin (`127.0.0.1:8740`), with the same CSP and host checks as khoj-web.
It reads `/shared/` from khoj-web's files on disk and proxies `/api/policyd/*`, `/api/system/*`, `/api/tts/*` (to
khoj-tts), and the classroom hook and screen reader paths that `khoj-os.js` loads (`/classroom/*`, `/a11y/*` and their
`/api/` routes, to khoj-web), so the system bar, the shared lock, the teacher's lock and read-aloud work. khoj-web pages cannot call it (their CSP allows only `connect-src 'self'`), so the contract asks
khoj-web to proxy `/api/profiles/*`.

## Security

- Every guardian action sends the guardian PIN, which khoj-profiles checks with khoj-policyd's `POST /v1/pin/check`
  (the public port, so it counts towards policyd's wrong-PIN limit). Root can use the admin socket
  `/run/khoj/profiles.sock` (0600) without a PIN: `sudo khoj-profiles ctl GET /v1/profiles`.
- Kid PINs are 4 digits, kept as PBKDF2-SHA256 hashes. They only keep siblings out of each other's profiles. What
  protects them is the back-off: after 5 wrong tries each try waits 30 s, doubling up to an hour, and this survives
  restarts.
- Requests need a loopback `Host`. Writes need JSON, and an `Origin` that is khoj-profiles' or khoj-web's own, or none.
- Profile names are 1 to 24 characters, with no control characters and no `<` or `>`. Ids are `[a-z][a-z0-9]{0,15}`,
  so a user name can never be chosen freely.
- The state file (`/var/lib/khoj-profiles/state.json`, 0600, written atomically) fails closed. If it cannot be read, no
  profile can start until root repairs or removes it.
- Only minutes per profile per day are kept (62 days), and nothing leaves the computer except through khoj-policyd's
  usage report (contract).

## Files

| Path | What |
|---|---|
| `cmd/khoj-profiles` | The daemon, the UI server and `ctl` |
| `internal/daemon` | Profiles, sessions, time, rota, API |
| `internal/system` | `useradd`/`userdel`, the session drop-ins, nftables (and a dry-run double) |
| `internal/sched`, `kidpin`, `store`, `policyd` | Time ranges, kid PINs, the state file, the policyd client |
| `www/` | Picker (`/`), Parent corner (`/parent/`), manager (`/manage/`), `/switch` |
| `dist/` | Unit, session-unit drop-in, sysusers and tmpfiles |
| `ci/` | Container test, screenshot run, link check |

`ci-prebuild.sh` builds `bin/khoj-profiles`. `install-into-rootfs.sh` installs the binary, the UI in
`/usr/share/khoj-os/profiles`, the units and drop-in, sysusers and tmpfiles, and enables the service with a wants link
in `/usr`. The image needs `nftables` for the per-profile app rules (without it they are skipped and logged). It also
needs `passwd`, which is already in the base.

## Testing (GitHub Actions only)

`.github/workflows/profiles.yml`:

- **test**: gofmt, `go vet`, `go test -race`, shellcheck, the static build, the schemes link check, and the install into a
  scratch root.
- **container**: a Debian trixie systemd container laid out like the image, with the real kiosk and desktop units,
  khoj-policyd and nftables. Cage, the browser and labwc are stand-ins that record which user each session runs as. It
  checks:
  - the student session before onboarding, then the picker;
  - a child on the desktop as their own user with their own session bus, another child in the kiosk, and that only one
    session unit runs at a time (also after khoj-policyd's kiosk try-restart);
  - creating users through the API, PINs and back-off;
  - a 1-minute limit that ends a session, while a sibling's time is untouched;
  - per-user nftables blocking (the blocked child cannot reach the wiki port, the other child can);
  - the Parent corner's effective policy;
  - a daemon restart during a session;
  - extra time, usage, the fair split, and removal.
- **screenshots**: khoj-policyd, khoj-web and khoj-profiles in dry-run mode with a demo family. It takes Playwright
  screenshots of every screen, in English and Hindi, at 1366x768 and 1024x600. It fails on console or CSP errors,
  sideways scrolling and tap targets under 44 px (the guardian manager uses the shared kit's sizes). It also adds a profile through the manager and checks that it was saved.
