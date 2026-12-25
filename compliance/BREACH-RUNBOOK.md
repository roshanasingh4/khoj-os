# Personal data breach runbook

> **DRAFT. A template, not legal advice.** To be reviewed by a lawyer before use. Replace everything in `[brackets]`.
> For the operator of a Khoj dashboard (school, NGO or family) and anyone who runs it for them.

A **personal data breach** is any unauthorised processing, or accidental disclosure, acquisition, sharing, use,
alteration, destruction or loss of access to personal data that compromises its confidentiality, integrity or
availability. Examples for Khoj:

- someone signs in to the dashboard who should not (a leaked password, a shared account, a former teacher);
- the dashboard database or a backup is copied, lost or left readable on the internet;
- the server is compromised;
- a computer is approved into the wrong family or class, so another guardian sees its name and daily time;
- a lost or stolen Khoj OS computer (it holds daily times, its name, the device token and, in the browser, history).

Under Rule 7 the Data Fiduciary must tell the **Data Protection Board** without delay and send a detailed report within
**72 hours** of becoming aware, and must tell **each affected person** without delay, in plain language. Treat every
suspected breach as real until you know otherwise.

## Roles

| Role | Who | Contact |
|---|---|---|
| Incident lead (decides, keeps the timeline) | [NAME / ROLE] | [incident@your-organisation.example] |
| Technical lead (server, dashboard) | [NAME / ROLE] | [ ] |
| Grievance officer (talks to parents) | [NAME / ROLE] | [grievance@your-organisation.example] |
| Processor, if someone hosts the dashboard | [PROCESSOR] | [ ] (must tell you within the time in the DPA) |
| Legal adviser | [NAME] | [ ] |

## Timeline

Write down the time you **became aware**: the 72 hours start then.

### First hour: contain

1. Start a written log: time, who, what was seen, what was done. Keep it for at least one year.
2. **Stop the leak** without destroying evidence:
   - A compromised account: change its password, or delete the account; sign out all sessions (restart the dashboard
     with sessions cleared, or delete rows from `sessions`).
   - A wrongly approved computer: open it on the dashboard and use "Delete this child's data"; relink it to the right
     group.
   - A compromised server: take it off the internet (firewall or stop the service). Do not wipe it yet.
   - A lost computer: on the dashboard, "Delete this child's data" for it. This revokes its device token.
3. Take copies for evidence: the dashboard's audit log (`audit_log` table), server and access logs, the database file
   (keep it encrypted and access-limited).
4. Tell the incident lead and, if someone hosts the dashboard, the processor (or the fiduciary, if you are the
   processor).

### Within 24 hours: assess

5. Work out: what data, how many children and guardians, which families or classes, since when, whether it was
   encrypted, and whether it was actually seen or copied. `DATA-MAP.md` lists what each table holds.
6. Decide the risk to the children and guardians. Daily minutes and a computer's name are low sensitivity, but a child's
   name with a school and class can help scammers (fake scholarship calls are common). Guardian emails can be used for
   phishing.
7. **Tell the Data Protection Board without delay** with what you know: description, nature, extent, timing, location
   and likely impact. Use the Board's online form ([BOARD PORTAL LINK, to be confirmed]).
8. **Tell each affected guardian without delay**, in plain language, in English and their language (template below).
9. Check whether CERT-In must also be told (its 2022 directions set 6 hours for certain cyber incidents) and do so.

### Within 72 hours: report

10. Send the Board the **detailed report**: the facts, the events and causes, the steps taken to reduce the risk, who
    was responsible if known, the steps to stop it happening again, and the notices sent to affected people.
11. Fix the cause (patch, rotate secrets, change access, move hosting) and record the fix.

### Afterwards

12. Review within two weeks: what went wrong, what will change. Update this runbook and `SECURITY-SAFEGUARDS.md`.
13. Keep the log, evidence and reports for at least one year.

## Notice to guardians (template)

> **Subject: About your child's Khoj computer data / आपके बच्चे के Khoj कंप्यूटर डेटा के बारे में**
>
> Dear parent or guardian,
>
> On [DATE] we found that [WHAT HAPPENED, in one sentence]. It affected [WHAT DATA: for example the name of your child's
> computer and its daily computer time] from [DATES]. It did **not** include [websites, searches, messages, photos or
> passwords], because the dashboard does not hold them.
>
> What we have done: [STEPS]. What you can do: [for example change your dashboard password; be careful of calls or
> messages that mention your child's school and ask for money or OTPs].
>
> Questions: [GRIEVANCE OFFICER], [grievance@your-organisation.example].
>
> [Same text in Hindi or the family's language.]

## Contacts to fill in before going live

- Data Protection Board portal and email: [ ]
- CERT-In incident reporting: [ ]
- Hosting provider support: [ ]
