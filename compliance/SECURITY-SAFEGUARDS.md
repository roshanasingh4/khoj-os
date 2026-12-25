# Security safeguards summary (Rule 6)

> **DRAFT. A template, not legal advice.** To be reviewed by a lawyer and a security auditor before use.

Rule 6 asks a Data Fiduciary for reasonable security safeguards, at least: protecting data (for example by encryption,
obfuscation or masking), controlling access, logging and monitoring access, backups and continuity, keeping logs for one
year, and contractual safeguards with processors. This summary says what the Khoj software provides and what the
**operator** (who runs the dashboard) must add. Open findings are in `docs/security-review.md`.

## Built into the software

### Data minimisation (the main safeguard)

- No company cloud and no telemetry. A computer sends data only to the dashboard its guardian links, and only the
  computer's name and minutes per day (`docs/contracts.md`, "Privacy rules"; `DATA-MAP.md`).
- CI blocks new telemetry, analytics and third-party hosts in the web apps (`compliance.yml`), and personal data in the
  repository (`lint.yml`, privacy scan).

### On the computer

| Safeguard | How |
|---|---|
| Read-only system, atomic updates | OSTree; `/usr` is read-only |
| State readable by root only | `/var/lib/khoj-policyd` is 0700, files 0600 |
| Guardian PIN | Salted PBKDF2-SHA256; weak PINs refused; wrong-PIN limit with lockout |
| Local services | Bound to 127.0.0.1; Host and Origin checks; CSP with no inline scripts and no remote resources |
| Hardened services | systemd sandboxing (`ProtectSystem=strict`, `NoNewPrivileges`, dynamic users for web services) |
| Dashboard link | HTTPS required (plain HTTP only to localhost); no redirects followed, so the token goes nowhere else; the QR code holds a separate link code, not the secret |
| Logs | Stay on the computer; questions and answers are never logged |

### On the dashboard

| Safeguard | How |
|---|---|
| Passwords and secrets | Passwords hashed; session, device, invitation and pairing secrets stored only as SHA-256 hashes; device token created only when collected |
| Access control | No open sign-up (invitation only); admins and group members only; each guardian sees only their groups |
| Sessions | Expire after 7 days at most and sooner when idle; CSRF tokens; cross-origin protection |
| Rate limits | Sign-in, linking, link codes, policy fetches, usage reports |
| Logging | Audit log of linking, approval, rule changes, unlinking and erasure; request log without paths, queries or IP addresses |
| Erasure | "Delete this child's data" deletes rows and, with SQLite `secure_delete`, overwrites them in the file |
| Web pages | CSP allows only the dashboard's own origin; no third-party scripts, fonts or analytics |

## The operator must add

| Safeguard | Minimum |
|---|---|
| HTTPS | A valid certificate (the dashboard's own TLS, or a reverse proxy). Never run it on plain HTTP over a network |
| Encryption at rest | Full-disk encryption on the server; encrypted backups |
| Server access | Named accounts only, SSH keys, no shared passwords; two-factor sign-in on the hosting account |
| Updates | Security updates for the OS and the dashboard within 14 days (72 hours if critical) |
| Logs | Keep server, access and dashboard audit logs for **one year** and protect them from change. Set the dashboard's audit retention to at least 365 days |
| Monitoring | Alerts on repeated failed sign-ins and on the server being unreachable |
| Backups | Daily, encrypted, kept no longer than 30 days (so erased data leaves backups within 30 days); test a restore every 6 months |
| People | Remove accounts of staff who leave on the day they leave; review accounts each term |
| Processors | A data processing agreement (`DPA-TEMPLATE.md`) with anyone who hosts or runs the dashboard |
| Breaches | A named incident lead and the runbook (`BREACH-RUNBOOK.md`) |
| Computers | Keep lab computers physically secure; use "Delete this child's data" for a lost computer |
| Audit | An independent security audit (for example a CERT-In empanelled auditor) before a large deployment |

## Known gaps (from `docs/security-review.md` and `DATA-MAP.md`)

- Lab computers share one browser profile between children (S1).
- Disk encryption on the computers is not set up yet; someone with the computer and a USB stick can read its data (I4).
- The dashboard's audit log retention is not yet fixed at one year in this module (DATA-MAP C4).
- The "last seen" time on the dashboard is more precise than needed (DATA-MAP C1).
