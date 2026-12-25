# Data processing agreement (template)

> **DRAFT. A template, not legal advice.** To be reviewed by a lawyer before use. Replace everything in `[brackets]`.
> Use it when a school or NGO (the Data Fiduciary) has another organisation host, run or support its Khoj dashboard or
> its Khoj OS computers (the Data Processor), for example an NGO that runs dashboards for several schools, an IT vendor
> or an AMC provider. The Khoj project itself never receives personal data and is not a party.

**Between**

[SCHOOL OR NGO NAME], [ADDRESS] (the **Fiduciary**), and

[PROCESSOR NAME], [ADDRESS] (the **Processor**).

Date: [DATE]. Linked to: [SERVICE AGREEMENT / MoU / WORK ORDER, with its date].

## 1. Definitions

Words defined in the Digital Personal Data Protection Act, 2023 (the **Act**) and the Digital Personal Data Protection
Rules, 2025 (the **Rules**) have the same meaning here. **Service** means [hosting and operating the Khoj dashboard at
DASHBOARD ADDRESS / installing and maintaining Khoj OS computers at SITES]. **Personal Data** means the data in Annex A.

## 2. Roles

2.1 The Fiduciary decides the purpose and means of processing. The Processor processes Personal Data only on the
Fiduciary's documented instructions (this agreement, and written instructions from [ROLE]) and only to provide the
Service.

2.2 The Processor will not use Personal Data for its own purposes, including product improvement, analytics,
advertising, profiling or training models, and will not sell or share it.

2.3 The Processor will not track, monitor the behaviour of, or target advertising at children (s.9(3) of the Act). It
will not enable any feature that sends data about a child beyond what Annex A lists.

## 3. Children's data and consent

3.1 The Fiduciary is responsible for obtaining verifiable parental consent (Rule 10). It will invite to the dashboard
only parents, guardians and staff whose identity it holds on record.

3.2 The Processor will not create dashboard accounts, approve computers or change rules except on the Fiduciary's
written instruction.

## 4. Security (Rule 6)

The Processor will keep at least these safeguards, and the ones in `SECURITY-SAFEGUARDS.md` marked as the operator's:

- HTTPS only, with a valid certificate; the database and backups encrypted at rest;
- access to the server limited to named people, with individual accounts and two-factor sign-in where available;
- security updates applied within [14] days, and within [72] hours for critical ones;
- server and access logs, and the dashboard audit log, kept for **at least one year** and protected from change;
- backups at least [daily], kept for no more than [30] days, with a restore tested every [6] months;
- no copy of Personal Data on personal devices or outside India [unless the Fiduciary agrees in writing].

## 5. Personnel and sub-processors

5.1 Only staff who need access for the Service have it, and they are bound by confidentiality.

5.2 The Processor will not use a sub-processor (including a cloud host) without the Fiduciary's prior written consent.
Approved sub-processors are listed in Annex B. The Processor will put the same obligations on each sub-processor and
remains responsible for them.

## 6. Breaches (Rule 7)

6.1 The Processor will tell the Fiduciary of any personal data breach **without delay and in any case within [6] hours**
of becoming aware of it, at [CONTACT], with what is known, and will update it as more is learned.

6.2 The Processor will help the Fiduciary inform the Data Protection Board and the affected parents within the times in
the Rules (an intimation without delay and a detailed report within 72 hours), following `BREACH-RUNBOOK.md`, and will
keep the evidence.

## 7. Rights requests

The Processor will help the Fiduciary answer requests to access, correct, erase or withdraw consent, within [3] working
days of being asked. Erasure means deletion from the live database and from backups when they expire, never only
hiding.

## 8. Retention and end of the Service

8.1 Personal Data is kept only as Annex A says.

8.2 When the Service ends, the Processor will, at the Fiduciary's choice, return the database in a usable format and
then delete all copies within [30] days, and confirm deletion in writing.

## 9. Audits

The Fiduciary may check the Processor's compliance, once a year or after a breach, with [15] days' notice, or rely on a
report by an independent auditor (for example a CERT-In empanelled auditor).

## 10. Liability and law

[Liability, indemnity, governing law (India) and courts at [CITY]: align with the main service agreement.]

Signed for the Fiduciary: [NAME, ROLE, DATE]

Signed for the Processor: [NAME, ROLE, DATE]

---

## Annex A: Personal Data

| | |
|---|---|
| Data principals | Children using Khoj OS computers; their parents and guardians; teachers and staff with dashboard accounts |
| Personal Data | Computer name (may contain a child's first name) and random id; rules set by guardians; computer minutes per day; last check-in time; guardian and staff email addresses, password hashes and sessions; group (family or class) names; audit log. See `DATA-MAP.md`, section 2 |
| Not collected | Browsing history, searches, screen contents, keystrokes, messages, files, tutor questions, location |
| Purpose | Applying computer rules set by guardians, and showing guardians daily computer time |
| Retention | Daily minutes: [400] days; audit log: 1 year; other data: until the computer is unlinked or the account closed; backups: [30] days |
| Location | [CITY, India / CLOUD REGION] |

## Annex B: Approved sub-processors

| Name | What it does | Location |
|---|---|---|
| [CLOUD HOST] | [Virtual server for the dashboard] | [Region] |
