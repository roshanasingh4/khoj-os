# Compliance (DPDP Act 2023 and DPDP Rules 2025)

> **DRAFT. Templates only, not legal advice.** Every document in this folder is a starting point for the family, school
> or NGO that runs a Khoj dashboard. None of it has been reviewed by a lawyer yet. Have a lawyer who knows the Digital
> Personal Data Protection Act, 2023 and the DPDP Rules, 2025 review and adapt it before you rely on it.

Khoj OS has no company cloud and no telemetry. A computer sends data only to the dashboard that its family or school
links, and that dashboard is run by the family or school. Under the DPDP Act the organisation that runs the dashboard
(the school, the NGO or the family) decides why and how the child's data is processed, so it is the **Data Fiduciary**.
The Khoj project writes software; it does not receive any child's data.

The core duties of the Rules (notice, consent, children's data, security safeguards, breach reporting, retention and
rights) apply from **13 May 2027**. The aim is that a school can deploy Khoj OS before then and already meet them.

| Document | What it is for |
|---|---|
| [DATA-MAP.md](DATA-MAP.md) | Every piece of personal data the OS and the dashboard handle, where it lives, how long, who sees it. Problems found and fixes. |
| [CONSENT.md](CONSENT.md) | The guardian consent step in setup, the layered notices (English and Hindi), how linking is the consent record, Rule 10 analysis, and withdraw and erase. |
| [PRIVACY-NOTICE.md](PRIVACY-NOTICE.md) | Privacy notice template for a school, NGO or family that runs a dashboard. |
| [DPA-TEMPLATE.md](DPA-TEMPLATE.md) | Data processing agreement template, for when a school or NGO has someone else host or run its dashboard. |
| [BREACH-RUNBOOK.md](BREACH-RUNBOOK.md) | What to do in the first hour, 24 hours and 72 hours after a personal data breach. |
| [SECURITY-SAFEGUARDS.md](SECURITY-SAFEGUARDS.md) | The reasonable security safeguards (Rule 6) that the software provides, and the ones the operator must add. |
| [GRIEVANCE.md](GRIEVANCE.md) | Grievance and rights-request contact, with placeholders to fill in. |

The CI check [`.github/workflows/compliance.yml`](../.github/workflows/compliance.yml) runs [`scan.py`](scan.py) on every
push. It fails if code adds telemetry or analytics calls, or if a web page loads anything from a third-party host.
Allowed exceptions are listed, with reasons, in [`allowlist.txt`](allowlist.txt).
