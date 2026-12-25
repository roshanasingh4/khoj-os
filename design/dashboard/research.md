# Parent dashboard research: first principles for Indian parents

Research note for redesigning the Khoj OS parent dashboard, December 2026. The previous direction was modelled on
developer dashboards (Geist, Linear, Stripe) and was rejected as not ready for real families. This note starts again from
the people who will use it and from the apps they already trust.

Items marked "(press)" were seen only in press or secondary write-ups, not in a primary source.

## Who uses it

- Parents in low-to-middle-income homes, rural and urban. Often Hindi-first, often low digital literacy. The mother often
  has the least access to a phone of anyone at home.
- A budget Android phone: 720p screen (360 CSS px wide), 2 to 3 GB of RAM, patchy 4G, data counted.
- They already use, daily: a UPI app (PhonePe, Google Pay, Paytm), WhatsApp, YouTube, sometimes Meesho, JioCinema and a
  government app (DigiLocker, UMANG).
- They come to the dashboard with a worry and a moment: "is she on the computer right now?", "give him 30 more
  minutes", "stop it now, it's dinner", "exams start Monday". Not to manage settings.
- In India most low-literacy users are set up by someone else (a child, a spouse, a shopkeeper). In one Microsoft
  Research study, 23 of 30 low-literate smartphone users depended on such an intermediary to get started and keep
  going, and 20 of 30 used WhatsApp voice messages instead of typing
  ([Gupta, Mehta, Punj, Medhi Thies, COMPASS 2022](https://www.microsoft.com/en-us/research/wp-content/uploads/2022/05/compass22-34-taps.pdf)).
  Here the intermediary is often the child, the same person the controls are about. So the design must make it easy for
  the parent to check what they see, and hard to be talked into a wrong tap.

## What the apps they trust do

### UPI apps (PhonePe, Google Pay, Paytm)

- **The same thing in the same place.** PhonePe's design team writes that users fear losing familiarity more than they
  want new features, that a changed label or button causes hesitation (especially around money), and that their 2025
  redesign therefore kept the most frequent actions (send to a contact, bank transfer, check balance) at the top of home
  and moved the QR scanner to a large button in the thumb zone
  ([PhonePe Design, "Move fast, don't break trust"](https://design.phonepe.com/stories/behind-phonepe-redesign)).
  **For us:** three actions, always in the same order, always on the child's card: Lock, Add time, Pause internet.
- **A person, not an account, is the unit.** Google Pay's home is a grid of people's faces; you tap a face and see your
  history with that person. **For us:** the child's face is the entry point. Computers are secondary.
- **Round icon buttons with a short label under them.** The "quick actions" row of every UPI app: a 48 to 56 px circle
  with a pictogram and one or two words. Users scan icons first and read second (SARAL G4, below). **For us:** the action
  row is three large tiles with an icon and a two-word label.
- **The full-screen result.** After paying, the screen fills with one colour, a big tick, the amount and the name, and
  (Paytm, PhonePe) a sound. Merchants trust the Paytm Soundbox because they hear the confirmation and do not have to read
  it ([TechCrunch](https://techcrunch.com/2023/09/04/indian-fintechs-amplify-sound-box-pitches-to-woo-merchants), press).
  Google says it added notifications and SMS alerts so first-time users could follow where money goes
  ([Google India blog](https://india.googleblog.com/2019/07/whats-under-hood-security-on-google-pay.html)).
  **For us:** every remote action ends on a full-screen result with a big mark, what happened in one sentence, when, and on
  which computer, plus whether the computer has confirmed it.
- **The amount and the person are on the confirm screen, in large type.** People check the name before they press pay.
  CGAP's India research found that confirmation messages were often missing or poorly done in Indian financial apps
  ([CGAP](https://cgap.org/node/1600)). **For us:** confirmation sheets say who and what in one big line ("Lock the
  home computer now?") and what the child will see.
- **Language is chosen first and switchable everywhere.** Google Pay launched in eight Indian languages and later added
  Hinglish ([Google, Tez launch](https://blog.google/around-the-globe/google-asia/introducing-tez/),
  [TechCrunch 2021](https://techcrunch.com/2021/11/17/google-pay-to-add-hinglish-support-in-india-enable-merchants-to-create-digital-storefronts/)).
  The Hindi these apps use is everyday Hindi with English loanwords in Devanagari ("लॉक", "ऐप", "इंटरनेट"), not
  textbook Hindi.

### WhatsApp

- A flat structure: chats, status, calls side by side, no deep menus. SARAL's evaluators cite it as the example of a
  linear hierarchy (G7). Voice notes for anyone who does not want to type.
- The words are plain. Evaluators noted that "broadcast" confused semi-literate users while "group" did not (SARAL G5).
- **For us:** four tabs and no screen deeper than two levels. Nothing needs typing except a name. Every key screen has a
  "listen" button that reads it aloud.

### Meesho

- Meesho builds for people who came online through WhatsApp and Facebook and says simplicity matters more to them than
  visual design; it added eight vernacular languages and uses video to explain features
  ([Meesho tech blog](https://medium.com/meesho-tech/videos-and-social-commerce-a709d5f4856),
  [Meesho, 8 languages](https://meesho.io/blog/meesho-adds-8-new-vernacular-languages-to-its-platform)).
- **For us:** help is short videos and voice, not a FAQ page.

### Government apps (DigiLocker, UMANG) and the UX4G design system

- These apps prove the Hindi toggle is expected, but store listings show weak accessibility and user reviews complain of
  language support that breaks further in ([UMANG listing](https://apps.apple.com/in/app/umang/id1236448857)); myScheme
  states that its Hindi content is not accessible ([myScheme](https://www.myscheme.gov.in/accessibility-statement)).
- The government's own UX4G design system uses Noto Sans, a 16 px minimum for body text, line height of at least 1.5,
  and **1.8 for Devanagari** so matras clear the line above ([UX4G typography](https://www.ux4g.gov.in/foundations/typography)).
- **For us:** Noto Sans and Noto Sans Devanagari (the Khoj OS fonts), body 16 px, Hindi line height 1.7 to 1.8,
  nothing under 13 px.

### Parental controls: Google Family Link, Samsung Kids, Apple Screen Time

- Family Link's 2025 redesign put everything about time in one Screen Time tab with large cards for the device (with a
  Lock shortcut), time limits and schedules, and merged app limits and the daily limit into one control
  ([Google](https://blog.google/technology/families/family-link-updates-february-2025/),
  [9to5Google](https://9to5google.com/2025/02/12/family-link-redesign-2025/)). It added "Today only" limits that override
  the usual ones. One App Store reviewer complained that "Add bonus time" had moved off the front screen after the
  update (press). **For us:** "Add time" stays on the front screen.
- Apple's "Ask for more time" lets a parent approve 15 minutes, 1 hour or all day from a message
  ([Apple](https://support.apple.com/guide/child-safety/dq4vly6fq1je)). Fixed choices, not a number field. **For us:** add
  15, 30 or 60 minutes as three big choices (what the device contract allows).
- Samsung Kids hides parental controls behind a PIN and groups them as screen time, bedtime, allowed content and
  profiles ([Samsung](https://www.samsung.com/au/support/apps-services/what-parental-controls-are-available-in-samsung-kids/)).

### Research on parental controls

- A review of 75 commercial parental-control apps found most were restrictive and invasive, favouring parental authority
  over teen autonomy; heavy monitoring strains trust; parents and teens preferred a co-managed design
  ([Wisniewski et al., via Ghosh et al. CHI 2018](https://www.eecs.ucf.edu/~jjl/pubs/pn1838-ghoshA.pdf),
  [Circle of Trust, NSF PAR](https://par.nsf.gov/biblio/10213815-circle-trust-new-approach-mobile-online-safety-families)).
- India's DPDP Rules, 2025 bar tracking and behavioural monitoring of children except where exempt. Khoj sends only daily
  minutes (and minutes per app), never sites, screens or messages (`docs/contracts.md`).
- **For us:** the dashboard shows time, never content, and says so in one plain line on the child's page. The tone is
  "your child's day", not "surveillance". Lock is framed as a pause ("dinner time"), with the child's lock screen copy
  shown to the parent before they press it.

## India-specific research on low literacy

The SARAL framework (Srivastava, Kapania, Tuli and Singh, CSCW 2021, [DOI 10.1145/3449210](https://doi.org/10.1145/3449210))
condenses two decades of HCI work into 13 guidelines for smartphone UIs that low-literate users can use. Each one, with
what it means here:

| SARAL | Guideline | Here |
|---|---|---|
| G1 | Multiple modes: text, audio, video | Every key screen has "Listen"; help is voice and video first |
| G2 | Use numbers; low-literate users are comfortable with numbers | Time is always a number ("1 h 10 min"), never only a bar |
| G3 | Minimal, clean screens | One status, three actions, then quiet rows |
| G4 | Visual cues: colour-coding, bold, highlighting | The child's card is tinted by state: green can use, amber almost over, grey over, red locked. Always with words |
| G5 | Avoid jargon | "Computer time", not "session"; "Safe internet", not "DNS filter"; "Link", not "enrol" |
| G6 | Break information down | One topic per screen; rules split into presets and then rows |
| G7 | Flat navigation | Four tabs, at most two levels |
| G8 | Help reachable from every screen | A Help tab, and a "?" on the app bar of every screen |
| G9 | Short, simple instructions | Help topics are one task each, under a minute |
| G10 | Audio and video tutorials | Help is a list of short videos and a voice guide |
| G11 | Culturally responsive design | Hindi first, everyday Hindi, plain numerals, school days, exam weeks and holidays as presets |
| G12 | Leverage human facilitators | "Add someone from your family" on Help, so a relative can set it up and help |
| G13 | Customisation | Child photo and name; presets saved per child |

Microsoft Research's text-free UI work (Medhi et al.) found that text interfaces were unusable for first-time
low-literate users and error-prone for literate novices, and that semi-abstract graphics with voice feedback worked best;
it also reported fear and mistrust of technology in the communities studied
([Medhi Thies 2015 monograph](https://courses.cs.washington.edu/courses/cse490c/18au/readings/medhi-thies-2015.pdf),
[MSR project](https://www.microsoft.com/en-us/research/project/uis-low-literate-users/)). IIT Kharagpur's 2026 UPI fraud
study found that in-flow nudges raised correct decisions from 65% to 83%
([Asia CCS 2026](https://cse.iitkgp.ac.in/~mainack/publications/upifraud-2026-asiaccs.pdf)). Cues at the moment of the
decision work.

## Fear of doing something wrong

Low-confidence users are afraid of breaking something, sending something they cannot undo, or being blamed. What reduces
that fear, from the sources above:

1. **Say what will happen before, and what happened after.** Before: a sheet with one big sentence and what the child
   will see. After: a full-screen result, like a payment receipt.
2. **Say how to undo it, on the same sheet.** "You can unlock it any time from here."
3. **Make the safe choice the easy one.** The cancel button is full width and labelled ("Not now"), not a small X.
4. **Never surprise.** Presets show their contents in plain words before they are chosen. Nothing saves silently;
   "Saved" is shown in words.
5. **Show the computer's answer.** Commands travel to a computer that may be off. The result says "Done on the
   computer" or "The computer is off. It will lock when it is turned on in the next 10 minutes."
6. **Familiar shapes.** Bottom tabs, bottom sheets, a big primary button at the bottom of the thumb zone, a tick on
   success: the patterns of UPI apps and Android itself.

## Principles for direction A, "the familiar app"

1. **The child is the screen.** Their photo and name are at the centre of home; everything else is about them.
2. **One sentence of status, one number of time.** "Riya can use the computer now. 1 h 10 min left today."
3. **Three actions, always in the same place.** Lock now, Add time, Pause internet.
4. **Every consequential tap is a sheet, and every sheet ends in a receipt.**
5. **Rules are choices, not a form.** Pick School days, Exam week or Holidays; then adjust with toggles and steppers.
6. **Hindi first, everyday Hindi.** English one tap away. Hindi gets more line height, never smaller text.
7. **An icon on every row.** Icons in coloured circles, labels under or beside them, never icon alone.
8. **Listen everywhere.** A speaker button reads the status and the weekly report aloud.
9. **Time, never content.** The dashboard knows minutes. It says so.
10. **Light on the phone.** No web fonts beyond the OS pair, no images except the child's photo, a few KB of CSS, works
    on 2G after the first load.
