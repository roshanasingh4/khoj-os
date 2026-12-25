# The Khoj OS beta programme

Khoj OS goes onto computers that children use for school, so a new version has to be tried on real computers before it
reaches them. Testers do that: families with a spare or shared computer at home, and pilot schools with a lab.

This folder is for testers, and for the people who run the programme.

| Page | For |
|---|---|
| [Joining](joining.md) | home testers and pilot schools: who can join, how, and how to leave |
| [What you get and what we collect](what-we-collect.md) | everyone: exactly what leaves a tester's computer, and what never does |
| [Consent form](consent-form.md) | pilot schools and guardians: a form to fill in before a computer joins (English and Hindi) |
| [Test checklist](test-checklist.md) | testers: what to try on each new version |
| [Health counts](health-signals.md) | the release team: the opt-in daily counts and how they gate a release |

Testers report problems with **Send feedback** on the computer itself, or with the
[beta test report](https://github.com/roshanasingh4/khoj-os/issues/new?template=beta-test-report.yml) issue form after
working through the checklist.

## The three channels

Every computer follows one update channel. It is set in **Settings > Software updates** behind the guardian PIN (the
school admin's PIN on a school computer), or on the dashboard for a linked computer.

| Channel | Gets | Who should use it |
|---|---|---|
| **Stable** | versions that were on Beta for about two weeks without problems | every computer a child needs for school. The default. |
| **Beta** | new versions about a week after Canary | home testers and pilot school labs |
| **Canary** | every version that passes the automatic tests, the day it is made | developers and spare test machines only. Things will break. |

A new version always starts on Canary. The release team moves it to Beta, then to Stable, using what testers report
and the [health counts](health-signals.md). The same signed version moves from channel to channel: nothing is rebuilt.

Switching to a faster channel looks for that channel's version straight away. Switching to a slower one never goes back
to an older version: the computer keeps what it has until the slower channel passes it. If a new version does not
start, the computer goes back to the one before by itself (see the guide "Updates and going back to an older version").

Older images call the first channel `dev`. It is the same as Canary, and computers set to `dev` show Canary.

## How it fits together

- **On the computer:** `beta/` (service `khoj-beta`, `127.0.0.1:8756`): the Send feedback app, the Software updates page
  and the opt-in health counts. See [`beta/README.md`](../../beta/README.md).
- **The feedback receiver:** `beta/server/`, a small Go server the project runs. It checks and scrubs every report again
  and files it as an issue in a **private** GitHub repository (GitHub stores it outside India). Health counts are
  kept as totals in a file on the receiver. Volunteers upload reports saved on USB sticks on its
  `/upload` page.
- **Contracts:** `docs/contracts.md`, "Beta programme".
