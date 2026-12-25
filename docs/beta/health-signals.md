# Health counts: crash and boot signals for release decisions

The release team needs to know whether a new version starts, stays up and does not roll back on real computers before
moving it from Canary to Beta to Stable. Khoj OS must not track children to find out. These counts are the whole
answer: **opt-in, aggregate, and nothing that identifies a computer or a person.**

## What a computer sends

Only when a guardian (guardian PIN), a school admin (school admin PIN) or the linked dashboard (policy field
`health_reports`) turned on *Help test Khoj OS* in Settings > Software updates. The dashboard's choice wins over the
local one. Once a day, at a random minute, khoj-beta sends one report for each whole day since the last one it sent
(at most 7), to `HEALTH_URL/v1/health` (default `FEEDBACK_URL`):

```json
{ "schema": 1, "kind": "khoj-health", "day": "2026-12-24", "channel": "beta", "version": "2026.12.24.3",
  "boots": 3, "boots_good": 3, "trials": { "2026.12.24.3": 1 }, "rollbacks": {}, "crashes": { "khoj-tutor": 1 } }
```

| Field | Source on the computer |
|---|---|
| `day` | the local date the counts are for (never today, never a time of day) |
| `channel`, `version` | the policy's `update_channel`; khoj-update's `booted_version`, else os-release `IMAGE_VERSION` |
| `boots`, `boots_good` | khoj-update's boot log: boots that day, and boots marked good (the student's session started) |
| `trials`, `rollbacks` | the boot log: first boots of a new version, and versions rolled back, by version |
| `crashes` | the journal's "process exited" records (`MESSAGE_ID=98e322203f7a4ed290d09fe03c09fe15`) for `khoj-*` units that were killed, dumped core or exited non-zero; the unit name without `.service` or `@instance` |

There is no device id, token, machine id, IP address, time of day or user name in it; the receiver rejects any
unknown field. Component names must match `khoj-[a-z0-9-]{1,40}`. The request carries no cookie and no
`Authorization`. Turning the counts off stops sending at once; the first report after turning on covers the day it was
turned on (the day before, when the dashboard turned it on), never earlier days.

**Asked of `updates/`:** append one line per event to `/var/lib/khoj-update/boot-log` (mode 0644, kept to 400 lines):
`<RFC3339 time> <boot|good|trial|rollback> <version> <channel>`. `boot` at every boot, `good` when the boot is marked
good, `trial` at the first boot of a newly deployed version, `rollback` when GRUB fell back to the previous
deployment. The time is used only to pick the day; it is never sent.

## What the receiver keeps

`beta/server/` adds each report to totals per **day, channel and version** in a file on the receiver
(`health-totals.json` in its state folder; not GitHub) and throws the report away. It keeps no address (rate limits are in memory only, 500 an hour per address) and nothing per computer.
Totals older than 120 days are dropped.

`GET /v1/health/summary?channel=beta[&version=V][&days=30]` returns, per version: computers that sent counts
(`reports`), boots, good boots and `boot_success_pct`, `trials`, `rollbacks` and `rollback_pct` (rollbacks / trials),
crashes per component and `crashes_per_100_boots`. A version with fewer than `-min-reports` (default 5) contributing
reports shows no numbers (`"suppressed": true`), so a single school or family never stands out.

## How a release uses them

`beta/release-gate.py --url <receiver> --channel beta --version <V>` checks one version:

| Check | Default | Flag / environment |
|---|---|---|
| first boots of the version, before any decision | at least 20 | `--min-trials`, `KHOJ_GATE_MIN_TRIALS` |
| rollbacks / first boots | at most 2 % | `--max-rollback-pct`, `KHOJ_GATE_MAX_ROLLBACK_PCT` |
| boots that reached the student's screen | at least 97 % | `--min-boot-success-pct`, `KHOJ_GATE_MIN_BOOT_PCT` |
| Khoj service crashes per 100 boots | at most 5 | `--max-crashes-per-100`, `KHOJ_GATE_MAX_CRASHES` |

Exit 0: promote. 1: do not promote. 2: not enough data yet (wait, or the owner decides). 3: the receiver could not be
asked. It prints a Markdown table for the job summary.

**Asked of `release/` and `updates/`:** before `promote` moves `stable` to a version (and, if wanted, `beta`), run the
gate for the channel it comes from, when the repository variable `KHOJ_HEALTH_URL` is set. Fail on exit 1; on 2,
continue only with an explicit `force` input. The beta test reports (`beta-test-report` label) and open
`area:*` feedback issues for that version are the other half of the decision; the gate does not read them.

**Asked of `fleet/` and `dashboard/`:** nothing per computer is shared with the beta programme. A school's own lab
report (fleet) stays with the school. The dashboard's `health_reports` policy field (bool, default false) is the only
link: a school admin sets it per lab, a guardian per computer.
