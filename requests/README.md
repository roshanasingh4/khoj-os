# Requests

One system for everything a child asks for on a Khoj OS computer: **more time now** (15, 30 or 60 minutes), **an app**
from Khoj Apps, **a blocked website** (only its domain, and only if the child chooses to share it) and **extra time
on a day** (with an optional short reason). The contract is in [docs/contracts.md](../docs/contracts.md), "Requests".

| Part | What it is |
|---|---|
| `requests` (this folder's Go package) | The model, routing by device mode, rate limits, expiry, automatic answers, the audit log, the device and approver APIs and the approver pages. Mounted by `dashboard/` (and by `school/`). |
| `device/`, `cmd/khoj-requests` | The service on the computer (`khoj-requests.service`, root, sandboxed, `127.0.0.1:8748`): takes the child's asks, sends them to the parent dashboard or the school, long-polls for the answer and carries it out through khoj-policyd's admin socket. Not started at boot: `khoj-requests.socket` starts it on the first request, and it exits after 10 minutes without one once no request has work left on the computer (waiting for an answer, being carried out or reported). |
| `www/` | `rq.js` (the Ask pieces for the time-over screen, the 5-minute warning and the blocked-site screen), **My requests** (`/requests/`) and the offline "a grown-up answers here" PIN dialog. |
| `i18n/` | The catalogs for both sides, in the shared format ([docs/i18n.md](../docs/i18n.md)). |
| `cmd/requests-demo` | The package as a parent dashboard and a school's at once, with made-up accounts: CI's end-to-end run only. |

## Who answers

| Computer | More time, extra hours | App install | Site |
|---|---|---|---|
| Family (`family`) | parent | parent | parent |
| School lab (`school_lab`) | teacher or lab in-charge | school admin | teacher |
| Take-home (`school_issued`), school hours | teacher | school admin | teacher |
| Take-home, at home | parent | school admin | teacher |

In exam mode (the policy's `exam_mode`, the school's exam switch or modes' `exam` context, on either side) no request
can be made. A school admin may answer a teacher's request; a teacher never answers an install; a parent never answers
a school's request.

## Safeguards

- Rate limits per computer and kind (more time 3 an hour, sites 5, apps 5, extra hours 3), on the computer and on the
  server; `429 rate_limited` with `retry_after`.
- Expiry: more time 15 minutes, sites 1 hour, apps and extra hours 24 hours (extra hours at the end of their day).
- Automatic answers per family group or school: "yes up to N minutes" (optionally on some days), "yes to apps tagged
  Learning" (tags come from the store catalog in the image, never from the screen), "yes to these sites", "never
  between two dates" (exam week). A "not now" rule always wins.
- Offline: an unlinked or offline computer keeps the request; a grown-up answers on it with the guardian PIN (or the
  school admin's credentials), checked by khoj-policyd. The lab in-charge's PIN can't approve an install.
- The child sees who decided ("Approved by Mummy", "Your teacher said not now") in every UI language; approvers see
  the history of every request and answer for their computers.
- Who may see a request is who may see the computer (an admin, or a member of its group); anything else is `404`.

## Tests

`.github/workflows/requests.yml`: Go tests for routing per mode, rate limits, expiry, rules, exam blocking,
authorization and IDOR, quick actions, the device service against a fake khoj-policyd and a real server, and the parent
dashboard with its SQLite store; then an end-to-end run with real khoj-policyd and khoj-requests (child asks for
30 minutes, the parent approves, the time is extended within seconds; a school lab install the teacher can't approve
and the admin can) with screenshots in the `requests-screenshots` artifact.
