# Measuring whether Khoj OS helps students learn, without tracking any child

Funders, states and schools will ask whether Khoj OS helped. This folder answers that question with **group totals
only**. Each lab computer adds up its own day. The school's hub adds up the computers. A class appears in a report only
when it has at least 10 students, and every number carries deliberate statistical noise. Nothing that describes one
child (an answer, a test result, a name, a profile, a time of day) ever leaves the computer it was made on.

This document covers what is measured, how it is added up, how consent works, what the numbers can and cannot claim,
and how to run a pilot that can show cause and effect. The field-level contract is in `docs/contracts.md`, under
"Impact reports".

> **Status.** The aggregator, the report, the privacy checks and the CI simulation are built. Three pieces belong to
> other components and are asked for in the contract: the practice app writes the day totals, the fleet agent signs
> and delivers them, and the school dashboard records the opt-in and mounts the page. Until they land, real computers
> send nothing, and the only reports are the simulated ones CI makes.

## 1. What is measured

| Outcome | Definition | Where it is computed | Reported as |
|---|---|---|---|
| **Learning level, overall** | The level from the practice app's placement test (`apps/practice/`, an ASER-style screen and then an adaptive test on the skill graph). Level *L* (0 to 8) means the student has the maths of Class *L*: the test's estimate θ is on the class scale, and the level is ⌊θ⌋. Level 0 is "below Class 1". | On the computer, at each checkpoint | Per class: how many students are at each level, at the start of the year and now (the same students) |
| **Learning level per area** | The same test, read per area of the skill graph: the highest class up to which every skill of the area is placed as mastered, using the test's answers only and not practice history. Areas: **number** (strands N, A, M: numbers, addition and subtraction, multiplication and division), **fractions** (F, D, P: fractions, decimals, ratio and percent), **measure** (L, G: measurement, time, money, shapes), **algebra** (E, I, T, S: algebra, integers, factors and powers, data). | On the computer | Per class and area: how many students moved down 1 or more, stayed, moved up 1, moved up 2 or more |
| **Practice time** | Minutes in the practice app, each student capped at 120 minutes a week before anything is added up. | On the computer | Per class: minutes per student per week, with its noise margin. Whole school: hours |
| **Books read** | NCERT books opened and minutes reading them, per computer per day. | On the computer (khoj-web) | Whole school only |
| **Lab use** | Minutes each computer was on and in use, and minutes per app category (the fleet categories). | On the computer (fleet agent) | Whole school only |

**Checkpoints.** A student's first test is their baseline. After that, the practice app offers one checkpoint test per
term and counts **at most one per student per term**. Terms are fixed for every school, so a computer can work out the
term without asking anyone:

| Term | Dates |
|---|---|
| T1 | 1 April to 31 July |
| T2 | 1 August to 30 November |
| T3 | 1 December to 31 March |

A report for term T compares, for the students who took a checkpoint in T and had an earlier baseline, their baseline
level with their level in T. These are the same students at both points, so the comparison is not distorted by who
joined or left. Students who took their first test in T appear separately as "starting levels".

**"On track"** for a student in Class *g* means level *g − 1* or higher: they have the maths of the class below, so they
can work on their own class's maths. This is the usual way ASER and similar surveys read grade-level learning.

**What is not measured, on purpose:** item answers, time per question, which skills a child struggles with, attendance,
gender, caste, religion, disability, names, roll numbers, browsing, or anything predicted about a child. A
measurement that needs any of these belongs in an independent assessment with its own consent (section 6), not in the
OS.

## 2. How it is added up

```text
 lab computer (each one)                         school hub or server                       out of the school
 ─────────────────────────                       ────────────────────                       ─────────────────
 practice app (IndexedDB, per profile)
   │ day totals per class, checkpoint counts
   ▼
 impact day record  ── signed with the computer's ──►  inbox/<device>.jsonl
 (no profile, no item)    fleet key, chained by day      │
                                                         ▼
                                                    khoj-impact release (nightly)
                                                      verify signatures and chains
                                                      add up by class, per term
                                                      leave out groups under 10
                                                      add noise (differential privacy)
                                                      release each term once
                                                         │
                                                         ▼
                                                    reports/<term>.json  ── signed ──►  school dashboard page,
                                                    (hub's fleet key)                    PDF and CSV for funders
```

1. **On the computer.** For each day, the practice app writes one total per class on that computer: how many practice
   profiles are counted, how many practised, capped minutes, items answered, skills mastered. It also writes how many
   checkpoints were finished, by class, area, baseline level and new level. A profile's own history never leaves the
   app. A computer with one student in a class still sends that class's total to the hub. That is why the hub is the
   first place anything is shown, and why the hub shows nothing under 10.
2. **The day record** (`impact/record`) is signed with the computer's fleet key (ed25519, the same key and envelope as
   fleet day records) and carries a sequence number and the hash of the previous day. A hub that dropped, edited or
   reordered a day would break the chain. Fields outside the schema are refused.
3. **On the hub**, `khoj-impact release` runs nightly. It reads the inbox, verifies every record and chain, and counts
   what did not verify. Then, for each term that ended at least 14 days ago and has not been released, it adds the
   records up by class, applies the rules in section 3, signs the report with the hub's fleet key, and writes it once.
4. **A term is released once.** Its noise is drawn once and the file is never rewritten. Running the job again returns
   the same file byte for byte, so nobody can average fresh noise away by asking again. Records that arrive later are
   not added.
5. **Retention.** Day records are removed from the hub 400 days after their date. A per-computer anchor (the last
   removed record's sequence number and hash) keeps the remaining chain checkable. Released reports are aggregates and
   are kept.

## 3. Privacy: minimum group size and differential privacy

### Minimum group size, k = 10

A group is shown only when it has **at least 10 practice profiles**. There are three groups per class:

- **paired**: took this term's checkpoint and had a baseline;
- **new**: took their first test this term;
- **usage**: counted profiles in the class.

A smaller group is left out, and the report lists only which class and group was left out, never its size. The classes
left out of usage are added together as one group, and that group joins the school's total when it reaches 10. There
is no school-wide level distribution, so a class left out can't be found by subtracting the others from a total.
School books and lab figures need at least **3 computers** and 10 profiles. A school may raise k; the aggregator
refuses anything under 10.

### Differential privacy

Every count in a report gets **two-sided geometric noise** (the discrete Laplace mechanism), from the operating
system's cryptographic random source. A count that one student can change by at most Δ gets noise with
P(x) ∝ exp(−ε·|x|/Δ). This is ε-differentially private for that count. In plain words: the report looks almost the
same whether or not any one child took part, so it can't reveal that child's result, even to someone who knows every
other child's result.

**Unit of privacy:** one practice profile, for the whole term. Neighbouring datasets differ by adding or removing one
profile.

| Statistic | Δ (one profile changes it by) | ε | 95% noise margin |
|---|---|---|---|
| Baseline level distribution (paired), each level | 1 | 0.5 | ±6 students per level |
| Level distribution this term (paired), or starting levels (new) | 1 | 0.5 | ±6 per level |
| Gains, per area (5 areas, 4 bins each) | 1 per area | 0.2 each, 1.0 in all | ±15 students per bin |
| Practice minutes per class | 120 min × weeks in the term (19 for T1: 2,280 min) | 0.5 | ±13,700 min for a class over the term, about ±16 min per student per week for 45 students |
| Group sizes (n) | not noised | none | exact |
| Books, lab minutes | not per student: the computer's own counters | none | exact, school level only, 3 or more computers |

- **Per term, per student:** ε = 0.5 + 0.5 + 1.0 + 0.5 = **2.5**. The two level distributions cost the most for a
  paired student. A new student spends only the starting-levels part. Classes are disjoint, so they don't add up
  (parallel composition).
- **Per year:** three terms, **ε = 7.5**. The aggregator keeps a per-year total and refuses a release that would go
  over the cap (7.5, or lower if the school chooses).
- These are honest, not small, numbers. They sit between the values used in published deployments (for example the
  2020 US Census redistricting data spent about ε = 17 on its person tables) and the textbook ε ≤ 1. They protect each child's
  results by plausible deniability, but not perfectly. We picked them so a class of 40 still gets a readable
  distribution. Schools may lower any ε, never raise it.
- **Margins.** The report gives the 95% margin for each statistic, and the page and the PDF show them in the caveats
  and the number tables. Differences smaller than the margin mean nothing.
- **Clamping** negative noisy counts to 0 is post-processing and costs no privacy. It biases near-empty levels
  slightly upward; the CSV keeps the clamped values.

**What the noise does not cover, stated openly:**

- Group sizes are exact. They reveal how many profiles took part in a class, which is the participation a school
  already reports through UDISE+ enrolment. They don't reveal any child's result.
- Books and lab figures are machine counters, not student data, so they get no noise. They are shown only at school
  level and only with 3 or more computers, so a single home-like computer can't be read.
- Inside the school, the hub holds the computers' day records for 400 days. A computer with one child of a class sends
  that class's totals for that child. The hub is the school's own machine. It shows these records to nobody, and
  only `khoj-impact release` reads them. The school is the Data Fiduciary for them (`compliance/DATA-MAP.md`).
- Repeated releases can't redraw noise (section 2, point 4). Across terms, privacy loss adds up, which is why there
  is a yearly cap.

### What CI enforces on every report

The workflow (`.github/workflows/impact.yml`) simulates three schools of synthetic students. They are a large school, a
small school whose classes 2 and 4 fall under 10, and a school with only two computers. CI then fails if:

- any report shows a group under k, or k under 10 (`khoj-impact check`);
- any report has a field outside the schema, or any of a deny list of per-student keys (`student`, `roll`,
  `device_id`, `answers`, ...) anywhere in it; the checker is also run on deliberately bad reports and must refuse them;
- any exported CSV row describes a group under k (`khoj-impact check-csv`);
- any noisy count is further from the simulated truth than its bound at p = 10⁻⁹ (`khoj-impact compare`), or fewer
  than 20% of counts carry noise (noise switched off);
- the suppressed groups differ from the truth's groups under k;
- a signature does not verify, a changed report verifies, or another hub's key is accepted;
- a forged day record is not rejected, a dropped day is not reported, or a second run changes a released file.

The noise itself is unit-tested for mean, variance, tail share and the e^ε probability ratio.

## 4. Consent

**The school opts in.** Impact reports are off until the school turns them on in the school dashboard. Turning them on
writes `/etc/khoj/impact.json` on the hub with `opt_in = { by, at, notice }`: who decided as a role (for example "Head
teacher", never a name), the date, and the version of the guardian notice used (`impact-2026-12-v1`). Without it,
the release job does nothing and the page has no reports. A school opts out by turning it off. Released reports stay
until the school deletes them.

**Guardians are told, and can say no for their child.** Before the school opts in, it gives guardians the notice
below, on paper or through its usual channel, alongside the consent the school already collects for lab use
(`compliance/CONSENT.md`). A guardian who says no tells the teacher. The teacher marks that child's practice profile
"not counted", behind the teacher PIN in the practice app. From then on the computer leaves that profile out of every
total. Erasing a child's data (`POST /v1/erase`, or deleting the practice profile) also removes the profile from future
totals. Past released reports can't be changed. They contain no data about that child that could be taken out: the
child is part of a noisy total, by design.

**Guardian notice (English)**

> **Measuring learning at our school.** Our school uses Khoj OS computers for maths practice. To see whether this
> helps, the computers count, for each class, how many students are at each maths level at the start of the year and
> each term, and how much time is spent practising and reading. Only totals for groups of 10 or more students are
> ever reported, and a small random amount is added to every number so that no child can be picked out. Your child's
> name, answers and test results never leave the computer. The totals are kept by the school and may be shared with
> the school's education department or funders. You can ask the teacher to leave your child out of the totals at any
> time; it does not affect your child's use of the computers.

**अभिभावकों के लिए सूचना (हिन्दी)**

> **हमारे स्कूल में सीखने का आकलन।** हमारा स्कूल गणित के अभ्यास के लिए Khoj OS कंप्यूटरों का उपयोग करता है। यह
> जानने के लिए कि इससे मदद मिलती है या नहीं, कंप्यूटर हर कक्षा के लिए गिनते हैं कि साल की शुरुआत में और हर सत्र में
> कितने छात्र गणित के किस स्तर पर हैं, और अभ्यास और पढ़ाई में कितना समय लगा। केवल 10 या अधिक छात्रों के समूहों के
> योग ही बताए जाते हैं, और हर संख्या में थोड़ा-सा यादृच्छिक अंतर जोड़ा जाता है ताकि किसी बच्चे की पहचान न हो सके।
> आपके बच्चे का नाम, उत्तर और टेस्ट के परिणाम कंप्यूटर से बाहर नहीं जाते। ये योग स्कूल के पास रहते हैं और स्कूल के
> शिक्षा विभाग या सहयोग देने वाली संस्थाओं के साथ साझा किए जा सकते हैं। आप कभी भी शिक्षक से कह सकते हैं कि आपके बच्चे
> को इन योगों में न गिना जाए; इससे आपके बच्चे के कंप्यूटर उपयोग पर कोई असर नहीं पड़ेगा।

**Why this is not tracking under the DPDP Act.** Section 9(3) of the Digital Personal Data Protection Act, 2023 bars
tracking, behavioural monitoring and targeted advertising directed at children. This design does none of those:

- no record about a child leaves the child's computer;
- the hub never forms a profile of a child;
- reports are noisy totals of 10 or more;
- nothing is predicted about anyone, and nothing is used to target content or ads.

The Fourth Schedule exemption for educational institutions covers monitoring "for the educational activities of such
institution". It belongs to the school, it is narrow, and this design does not rely on it. A lawyer should review the
notice and this section before the first pilot. The children's provisions of the DPDP Rules, 2025 apply from 13 May
2027.

## 5. What the reports can and cannot claim

**They can say:**

- Among students who used practice and took both tests, this many were on track for their class at the start of the
  year, and this many now.
- Students moved this many levels in each area, as a distribution.
- This much practice and reading happened, and this much the lab was used.
- The report came unaltered from this school's hub. Anyone with the hub's public key can check it
  (`khoj-impact verify --pubkey`).

**They cannot say:**

- **That Khoj OS caused the change.** Students also learn from teachers, textbooks, tuition and getting older.
  Levels rise over a year even with no computer. A before-and-after comparison inside Khoj schools has no
  counterfactual. Practice time and gains will be correlated, but students who practise more differ in many other
  ways. That is correlation, not dose and response.
- That the whole class improved. Students who stopped practising or never took a second test are not in the paired
  group. They are often the ones who struggle most, so paired results usually look better than the class as a whole.
- That small differences are real. Every count is within its noise margin, and the test itself has error: an adaptive
  test that stops at a standard error of about 0.4 levels can move a student one level either way. Students also get
  used to the test format.
- Anything about one child, one teacher or one computer. The report is built so that it can't.
- Comparisons between schools as rankings. Schools differ in intake, and the noise is per school.

**Also:**

- Students are counted by practice profile. A student with profiles on two computers is counted twice. Schools should
  keep each student on one computer, or (later) use hub-synced profiles.
- Area levels come from one test that walks the skill graph, so they are less exact than the overall level.

## 6. A pilot evaluation that can show cause and effect

The OS can measure outcomes only in schools that use it, so **the causal comparison needs an independent test that
is given the same way in every school, Khoj or not**. The OS's own reports then serve as process data (use, dose,
trajectory), not as the primary outcome.

**Recommended design: a randomised phased rollout (stepped wedge, two waves).**

1. Take the schools a funder or state is ready to equip, for example 40 government upper primary schools in one or
   two districts. Pair them by block and by baseline learning level.
2. Within each pair, a lottery decides which school gets Khoj OS labs in **wave 1** (this year) and which in **wave 2**
   (next year). Every school gets the labs, so the comparison is fair and acceptable to the state; the wave-2 schools
   are the comparison group for one year.
3. **Baseline** (start of the year) and **endline** (end of the year): an independent assessor gives a short paper or
   one-to-one ASER-style maths test (ASER's arithmetic tool, or a NAS or PARAKH-aligned paper) to a random sample of
   about 40 students per school, across Classes 3 to 8, in **both** arms. Assessors should not know which arm a school is in.
   The assessment collects its own consent and holds its own data. Khoj OS never sees it.
4. **Analysis:** endline score on arm, controlling for baseline score and pair (ANCOVA), with standard errors
   clustered by school and a randomisation-inference check. Report effects in standard deviations.
5. **Power, roughly:** 20 schools per arm, about 40 tested students per school, intra-school correlation 0.2, and a
   baseline that explains half the variance give a minimum detectable effect of about 0.29 SD (80% power, 5% level).
   40 schools per arm gives about 0.21 SD. For scale, the Delhi Mindspark trial (Muralidharan, Singh and Ganimian,
   *American Economic Review* 2019) found about 0.37 SD in maths in four and a half months. A smaller effect at scale
   is likely; plan for 0.2 to 0.3.

**If randomisation isn't possible**, compare wave-1 schools with matched schools that start later. The matching
uses block, school size and baseline scores from the same independent test. Use difference-in-differences, and say
plainly that the result is weaker evidence.

**What Khoj's own reports add in a pilot:** whether the labs were used, how much practice happened, and how
levels moved inside the Khoj schools. These are the "did it get used" and "for whom" questions every evaluation needs
alongside the impact estimate.

## 7. Pre-registration notes

Register before the endline data exist, on the AEA RCT Registry or RIDIE (3ie), and publish the plan:

- **Primary outcome:** maths score on the independent endline test, in SD of the comparison group, Classes 3 to 8.
- **Secondary outcomes:**
  - the share of students at grade level ("on track") on the independent test;
  - the same by class band (3 to 5 and 6 to 8).
- **Process measures (not outcomes):** practice minutes per student per week, books opened, lab hours, and the share
  of Khoj students with two checkpoints, all from the Khoj reports.
- **Estimator:**
  - ANCOVA with pair fixed effects, standard errors clustered at the school;
  - randomisation inference as a robustness check;
  - intention to treat by assigned wave. Treatment on the treated, with lab use as the instrument, as a secondary
    analysis.
- **Pre-specified heterogeneity:**
  - by baseline level (bottom third against the rest);
  - by class band;
  - by gender, from the independent assessment only (Khoj OS does not collect gender).
- **Multiple comparisons:** secondary outcomes reported with sharpened q-values.
- **Attrition:** report it by arm. If it differs by more than 5 points, add Lee bounds.
- **Stopping and deviations:** no interim analysis of outcomes. Any change to this plan is logged with its date and
  reason.
- **What the Khoj reports will not be used for:** they are not the primary outcome, they are not compared across arms
  (comparison schools have none), and they are never linked to the independent test at the student level.
- **Privacy settings are part of the plan:** k = 10, ε = 2.5 per term, a 7.5 yearly cap, and a 120-minute weekly
  practice cap, fixed before the pilot starts.

## 8. Running it

```sh
khoj-impact release --config /usr/lib/khoj-os/impact/impact.json --config /etc/khoj/impact.json   # nightly timer
khoj-impact verify --pubkey <hub key, base64> report.json     # anyone, anywhere
khoj-impact check report.json                                 # the privacy check CI runs
khoj-impact serve                                             # the page on 127.0.0.1:8752/impact/
```

- `khoj-impact.service` serves the read-only page and `GET /api/impact/v1/reports[/<term>]`.
- `khoj-impact-release.timer` releases finished terms each night.
- Both run only once `/etc/khoj/impact.json` exists.
- The school dashboard mounts the page at `/impact/` and proxies the API (contract).
- The page verifies each report's signature itself, in the browser, before drawing it. "Save as PDF" prints the page
  as an A4 report with the number tables. "Download CSV" writes every released count with its group size and margin.
