# Usability review backlog

Ranked findings from the usability review of every Khoj OS screen. Each screen was reviewed as three people: a
9-year-old who has never used a computer, a Hindi-first parent who reads little, and a busy teacher with 40 students.

- **S1:** blocks or confuses a first-timer, or loses data.
- **S2:** slows or misleads.
- **S3:** polish.

Each item gives the screen, the problem, who it hurts, and the fix. Items marked **fixed** have landed on main. The
rest are for the owner of that folder. Round 1 used the CI screenshots from 25 December 2026 plus the source; the
dashboard, coding and life-skills captures predate some later commits, so recheck the visual items against the next
run.

## Across the whole OS

1. **[S1] Logo.** The rule is now in `design/IDENTITY.md` rule 2.
   - **The real logo:** the Khoj browser's compass, unchanged: a Neel disc, a white ring with four ticks, and a
     needle turned 35 degrees. It is never put in a tile and never given the folded corner; the folded corner
     belongs on app tiles only.
   - **Superseded:** round 1 of this review asked for a folded-corner tile. That advice is withdrawn.
   - **Still wrong:**
     - Places that use the bare needle (the desktop Start button) or plain text "Khoj"/"खोज" instead of the logo:
       safety, setup, guardian and time-over.
     - The store rail mark (stacked tiles) and its "Made by Khoj" tile (compass inside a folded tile).
     - The dashboard header (compass in a rounded square).
   - **Fix:** use `web/www/shared/khoj-logo.svg` (colour) or `icons.svg#khoj` (one colour), and
     `branding/logo/khoj-os-lockup-name-<bg>.svg` where the product name is needed.
   - **Name:** "Khoj OS" stays in Latin script in every language, Hindi included.

2. **[S1] Coloured side stripes remain.**
   - **Problem:** These all draw a coloured bar on one edge:
     - Toasts (`web/www/shared/khoj-os.css`, `inset 3px 0 0` in three variants) and the selected menu item (same file).
     - Desktop notifications (`desktop/theme/shell.css.in`, `.toast.now`).
     - Book cards (`.bk-spine`) and get-books warnings (`.gb-warn`).
     - The hub exam reason (`.th-reason`).
     - Life skills: the open email row, the scam result and the opened search result.
     - Safety: `.s-note` and `.s-photos`.
     - The profiles rota "now" row.
     - The Blockly category rows.
   - **Hurts:** the owner's visual rule.
   - **Fix:** Use a full 1 to 2 px border with a tinted background. Show the kind (ok, warning, error) by the icon colour.

3. **[S2] Click and touch targets are below 44 px.**
   - **Problem:**
     - Shared: `--k-target` is 36 px, and `.k-chip` and `.k-seg button` are 32 px.
     - Desktop shell: `.btn` is 26 px, `.icon-btn` 32 px and the calendar arrows 28 px.
     - Coding: buttons are 36 px.
     - Life skills: text buttons are 32 px.
     - Profiles: the "Add or change profiles" link is 36 px.
   - **Hurts:** children, and teachers on a touchpad.
   - **Fix:** `--k-target: 2.75rem`, and a 44 px minimum on every button, chip and icon button.

4. **[S2] Body text is too small for this audience.**
   - **Problem:** Hints, captions and status lines are 11 to 13 px across the desktop shell, dashboard, life skills,
     profiles and the PIN pad error. Devanagari at 13 px is hard to read.
   - **Hurts:** parents and children.
   - **Fix:** Secondary text at least 14 to 15 px. Body text 16 px, plus 1 to 2 px more and line-height 1.7 under
     `:lang(hi)`.

5. **[S2] "Guardian PIN" means nothing to a family or a lab.**
   - **Problem:** "अभिभावक" is formal, PIN is spelt both "PIN" and "पिन", and nothing says which PIN is meant.
   - **Hurts:** parents and teachers.
   - **Fix:** In English, "Parent or teacher PIN". In Hindi, "माता-पिता या टीचर का पिन". Spell it one way across the
     OS. Say once where it came from: "the PIN set when this computer was first started".

6. **[S2] Hindi time and duration formats are broken.**
   - **Problem:**
     - "1 घंटे" should be "1 घंटा".
     - "2 घंटे 00 मिनट" should be "2 घंटे".
     - The taskbar shows "1 घं 20 मि".
     - Hindi pages mix "9:00 PM" with "सुबह 6:00".
     - The dashboard shows "20:30" and "08:30 PM" on the same page.
     - The month is written "दिस॰".
   - **Hurts:** parents.
   - **Fix:** One shared formatter: सुबह, दोपहर, शाम, रात plus h:mm; घंटा or घंटे by count; drop zero minutes; full
     month names.

7. **[S2] There is no way to recover a forgotten guardian PIN.**
   - **Problem:** Nothing on setup, guardian, profiles or time-over says what to do if the PIN is forgotten.
   - **Hurts:** parents.
   - **Fix:** On the setup PIN step: "Write this PIN on paper and keep it safe." Under every PIN field, add a
     "Forgot the PIN?" link to the real recovery path.

## setup, guardian, blocked (`web/www/setup`, `guardian`, `blocked`)

1. **[S1] The link step comes first for families who have no dashboard.**
   - **Problem:** Most home families have no dashboard, but the step opens with an address field, and "Skip" is the
     weak button.
   - **Hurts:** parents.
   - **Fix:** Ask first: "Do you have a dashboard address from your school or NGO?" Primary button "No, continue" /
     "नहीं, आगे बढ़ें". Secondary "Yes, link now".

2. **[S2] Setup has nine steps, and the Wi-Fi step does nothing.**
   - **Problem:** The Wi-Fi step has no way to connect.
   - **Fix:** Put a Wi-Fi list in it, or drop the step.

3. **[S2] The guardian page opens on "Dashboard".**
   - **Fix:** Order the sections: Rules, Exam mode, Your child's data, then "Manage from a phone or school (optional)".

4. **[S2] "Save rules" is not sticky, and the idle lock throws edits away.**
   - **Fix:** Make the save bar sticky. Before the idle lock, ask "You have changes. Save them?"

5. **[S2] On the time-over screen, "Guardian: add 30 minutes" looks like the child's button.**
   - **Fix:** "For parents and teachers: add 30 minutes" / "माता-पिता या शिक्षक के लिए: 30 मिनट और दें".

6. **[S2] The consent sentence covers three roles at once.**
   - **Fix:** Word it by the home or school choice. Home: "I am the child's parent or guardian. I agree."

7. **[S2] The pairing-code hint says "under Devices".**
   - **Fix:** Use the dashboard's real label, "Computers" / "कंप्यूटर".

8. **[S2] Tamil and Telugu exist but cannot be chosen.**
   - **Fix:** Show four language buttons.

9. **[S3] Name length limits disagree.** The input allows 80 characters but the error says 64. Set `maxlength="64"`.

10. **[S3] Copy fixes.**
    - "New PIN" on first setup: drop "New".
    - "PIN (scrambled)": "PIN (kept secret)" / "पिन (गुप्त रूप में)".

## profiles (`profiles/`)

1. **[S1] Tapping a blocked profile only shakes it.**
   - **Fix:** Say why: "Aarav's time is over for today. Ask a parent for more time."

2. **[S1] The PIN pad lockout has no countdown, and the error is 13 px.**
   - **Fix:** Count down live: "Wait 25 seconds" / "25 सेकंड रुको". Make the error text bigger and bold.

3. **[S2] Hindi "to" field label is wrong.** In the turns form, `m.rota.to` is "से" ("from"). It should be "तक".

4. **[S2] One lock icon means two things.** It marks both "has a PIN" and "blocked". Use a key icon for "has a PIN".

5. **[S2] Errors use jargon and offer no retry.**
   - **Problem:** One error says "repair it from the admin console". There is no "Try again" button.
   - **Fix:** Plain copy plus a "Try again" button.

6. **[S2] The picker has no empty state.**
   - **Fix:** "No children added yet. Add a child."

7. **[S2] The parent PIN prompt mentions two PINs, and the pad takes 8 digits.**
   - **Fix:** "Type your PIN", with a small note that the parent or teacher PIN also works. Cap the pad at 6 digits.

8. **[S2] The parent corner tells parents to press Alt and the left arrow.**
   - **Fix:** Point to the on-screen Back button instead.

9. **[S2] Side stripe on the rota "now" row.** Remove it (`profiles.css`, `inset 4px 0 0`).

10. **[S3] Copy fixes.**
    - "{name} has switched off" becomes "{name} has finished".
    - "profile picker" becomes "Done".
    - Make the SafeSearch line plain Hindi.

## dashboard (`dashboard/`)

1. **[S1] The shipped look is the developer-dashboard style that `design/dashboard/research.md` rejected.**
   - **Problem:** Grey hairlines, 13 px hints, monospace host names.
   - **Fix:** Rebuild on direction A, Aangan: one card per child, three fixed big actions, ready-made routines.
     Borrow B's "सुनें" (listen) button and its one-question-at-a-time first setup.

2. **[S1] Switching language after a failed save loses the edits.**
   - **Problem:** The page is on the POST-only URL `/computers/{id}/policy`, so switching language there loses the
     edits.
   - **Fix:** Render the error at `/computers/{id}`, or strip `/policy` in `safeNext`.

3. **[S1] The rules page is about 6.5 phone screens long, with seven identical day rows.**
   - **Fix:** Show two groups, "School days" and "Sunday", with "Set each day" behind a disclosure. Put "Right now"
     (lock, add time, pause internet) above the fold.

4. **[S1] The approve form pre-fills the name "khoj-pc-21bd".**
   - **Fix:** Leave it empty, with the placeholder "Asha's computer" / "आशा का कंप्यूटर".

5. **[S2] Three different privacy statements contradict each other.**
   - **Fix:** Use one sentence everywhere: daily minutes, minutes per app, and how often a warning was shown. Never
     websites, screen, typing or questions.

6. **[S2] There is no "Link another computer" once one is linked.**

7. **[S2] The day meter has no legend, and red usage bars are explained only to screen readers.**

8. **[S2] Exam mode has no end date.**
   - **Problem:** The exam websites box also shows when exam mode is off.
   - **Fix:** Add "Until: today / tomorrow / pick a date". Show the box only while exam mode is on.

9. **[S2] Jargon in error and help text.**
   - "Check the server log" (`err.internal`).
   - "Ask your dashboard admin" (`login.forgot`, `link.noaccount`).
   - The midnight hint is unreadable (`os.time.midnight`).

10. **[S2] Fonts are not bundled.** iPhone and Windows parents get mismatched Devanagari. Self-host subsetted Noto
    Sans and Noto Sans Devanagari.

11. **[S3] Copy fixes.**
    - "Last check-in" becomes "Last online".
    - "No report" becomes "Not used, or no internet".
    - "Same as this device" becomes "Same as my phone".
    - "Other apps" becomes "For schools: other apps".

## design (`design/`)

1. **[S1] The Abhrak spec defines the Start button as the bare needle.**
   - **Problem:** `design/IDENTITY.md` rule 2 says the Start button is the full Khoj compass logo, never the bare
     needle.
   - **Fix:** Use the logo in `index.md` and `os.js`.

2. **[S2] The dashboard mockups say "studied" when the data is computer minutes.**
   - **Problem:** A's home card and B's feed both say "studied".
   - **Fix:** "used the computer" / "कंप्यूटर चलाया". The A HTML files are generated, so change `build.mjs` and
     regenerate them.

3. **[S2] Mock A uses a generic compass icon instead of the real Khoj logo.** Use `khoj-logo.svg` unchanged.

4. **[S2] The Abhrak quick settings sliders have no words.** Add "Brightness" / "चमक" and "Volume" / "आवाज़".

5. **Fixed:** In the Abhrak mock:
   - "Keep 9:00 pm" became "Install tonight at 9 pm".
   - "Run hours" became "When Meera can use the computer".
   - "Install lock" became "Ask for my PIN before adding apps".
   - "खोज ओएस" reverted to "Khoj OS": the product name stays in Latin script in every language.

## desktop shell (`desktop/`)

1. **[S1] Wrong logo and generic window icons.**
   - **Problem:** The Start button is the bare needle. Windows show a fallback "V" icon and the title "Khoj", not the
     app's name.
   - **Fix:** Use the symbol for Start. Give each app a `.desktop` file with the right `StartupWMClass` and icon, and
     a real page `<title>`.

2. **[S1] The lock screen's Unlock button looks like a PIN box.**
   - **Fix:** A filled 48 px button, "Start using the computer" / "कंप्यूटर चलाएँ".

3. **[S1] The time-over screen is a dead end.**
   - **Fix:** "Your work is saved. Ask a parent or teacher to type their PIN here for more time." Add "You can use the
     computer again tomorrow at …". Put a label on the power icon.

4. **[S1] Blocked-app notifications don't say which app.**
   - **Fix:** Use the app name as the title, and merge repeat notifications.

5. **[S2] The avatar cuts the vowel sign off the first letter.**
   - **Problem:** "वि" shows as "व".
   - **Fix:** Take a whole grapheme cluster.

6. **[S2] The device name shows as the student's subtitle.** "Class 7 · Khoj PC" stays English in Hindi mode.

7. **[S2] The language button shows two languages stacked.**
   - **Fix:** Name only the language it switches to.

8. **[S2] Quick settings: unclear time line and missing tiles.**
   - **Problem:** "Today ends at 8:58 am" is ambiguous.
   - **Fix:** "The computer locks at … today". Add the Large text and Volume tiles.

9. **[S2] "Pinned" is jargon.** Use "Your apps" / "आपके ऐप".

10. **[S3] Copy fixes.**
    - "त्वरित सेटिंग" becomes "झटपट सेटिंग".
    - The shell's `khoj_os` should read "Khoj OS" in Hindi too: the product name stays in Latin script.
    - The power dialog title should be "Turn off or lock the computer?".

## web: home, books, reader (`web/www`)

1. **[S1] The books shelf waits for search to be ready.**
   - **Problem:** After an import, "0 done, 3 to go" can sit for over 5 minutes, and the shelf shows nothing until it
     finishes.
   - **Fix:** Show the shelf as soon as chapters arrive. After 60 s with no progress: "You can read your books now;
     search will work later."

2. **[S2] Search results have no way back to the shelf.**
   - **Fix:** An "All books" button.

3. **[S2] Search results are 600-character blocks.**
   - **Fix:** About 220 characters. Make the whole card open the page, and make "Open page" the primary button.

4. **[S2] Reader problems.**
   - **Problem:** "Previous" is greyed out on "Page 11 of 12" with no reason given. The last page has no "Next
     chapter". On a phone the page text is about 6 px.
   - **Fix:** Label the greyed button "Start of chapter". Add "Next chapter" on the last page. Open at a readable zoom
     on phones.

5. **[S2] Get books gives no size or time estimate.**
   - **Problem:** "Downloading fecu103" shows a raw file code.
   - **Fix:** "about 380 MB" on each class and on the Download button. "Downloading your books: 2 of 14 chapters".

6. **[S2] The offline message has no "Connect to Wi-Fi" button.**

7. **[S2] Hindi "बंद करें" means both Close and Shut down.**
   - **Fix:** `power.off` "कंप्यूटर बंद करें".

8. **[S3] Copy fixes.**
   - "Class 6: 1 books" and "1 Chapters" need singular forms.
   - "यह Asha's computer है" mixes English into the Hindi sentence.
   - "Coming soon" tiles look tappable.
   - The power menu shows the shortcut "Alt+Shift+H" to children.

## hub (`hub/`)

1. **[S2] Wrong-PIN messages never show the tries left.**
   - **Problem:** `api()` drops the server's reply. The PIN dialog also closes.
   - **Fix:** Keep the reply on the error, and keep the dialog open.

2. **[S2] The QR code and password still show while the hub is off.**
   - **Fix:** Dim the join card: "Start the hub first, then students can join."

3. **[S2] The QR code is 176 px, too small for a projector.**
   - **Fix:** Add "Show code on full screen".

4. **[S2] "Ask the tutor" looks active during an exam.**
   - **Fix:** Grey it out, and check exam status when the ask page loads.

5. **[S2] Source links on ask are 12 px.**
   - **Fix:** An "Open page 22" button under each source.

6. **[S2] The PIN dialog is confusing.**
   - **Problem:** "Enter the guardian PIN" doesn't say which PIN, the field says "Show password", and there is no
     number pad.
   - **Fix:** "Settings PIN (set when this computer was first started)", "Show PIN", `inputmode="numeric"`.

7. **[S3] Teacher screen polish.**
   - The "on" dot is amber; make it green.
   - The password is shown with spaces; add "type it without spaces".
   - "Hub" is jargon; use "Phones in class".

## life skills (`apps/life-skills`)

1. **[S2] Date of birth shows mm/dd/yyyy.**
   - **Fix:** Day, month and year selects, or the `en-IN` locale.

2. **[S2] My Documents delete is permanent.**
   - **Fix:** Move to a trash, with "Undo" for about 10 seconds.

3. **[S2] The photo mission's main button is below the fold at 1366x768.** Stack the columns below 1400 px.

4. **[S2] The trap copy blames the child.**
   - **Problem:** "Stop. This is what the scammer wanted."
   - **Fix:** "Good thing this is practice." plus what to do next.

5. **[S2] Zoom is blocked** (`user-scalable=no`). Remove it.

6. **[S3] Polish.**
   - Toasts carry over between missions.
   - The chosen answer is not marked.
   - "Start again" clears ticks without asking.
   - "नकली जानकारी भरें" should be "अपने मन से कोई भी नाम-नंबर भरें".

## safety (`safety/`)

1. **[S2] The warning doesn't say what to do.**
   - **Fix:** "Don't type anything here. Press 'Go back', then tell a grown-up you trust." Keep Go back as the only
     primary button.

2. **[S2] Some reasons frighten instead of guiding.**
   - **Problem:** For example, "can empty a bank account".
   - **Fix:** End each reason with the rule: "A UPI PIN is typed only inside a UPI app, when you pay."

3. **[S2] Blocked-page text is jargon.**
   - **Problem:** It says "family filter" and "the computer may be offline".
   - **Fix:** Say what to do.

4. **[S2] "Something made me uncomfortable" is a small grey link.** Make it a 48 px button.

5. **[S2] The unknown-site verdict uses a double negative.**
   - **Fix:** "We can't tell if this site is real. Don't type an OTP, UPI PIN, Aadhaar or bank details unless a
     grown-up says it is OK."

6. **[S3] Help page.**
   - Put Childline 1098 first.
   - Add "Ask a grown-up to call from their phone".
   - Change the panic button's eye icon.

## coding (`apps/coding`)

1. **[S1] The lesson check is backwards.**
   - **Problem:** "Well done! Your output matches" shows for the untouched starter code, and disappears once the
     child does the task.
   - **Fix:** Make `expected` the finished task's output, or use a rule check. Update `tests/shots.mjs`.

2. **[S1] There is no OS bar and no labelled back button.**
   - **Fix:** Load the shared bar. Use "← Coding" at 44 px.

3. **[S2] Python errors are raw English tracebacks.**
   - **Fix:** One plain line by error type, with the details behind a toggle.

4. **[S2] There is no "Start this lesson again".**

5. **[S2] Blockly text is 12 px, and the categories have side stripes.**

6. **[S3] Hindi wording.**
   - "चर" becomes "डिब्बे (वेरिएबल)".
   - "तर्क" becomes "अगर-तो".
   - Use one form of address for the child ("तुम" or "आप").

## typing and office (`apps/skills-typing`)

1. **[S1] An office task takes about 8 steps across apps.**
   - **Fix:** An "Open in LibreOffice Writer" button after saving the starter file.

2. **[S2] Backspace is silently ignored.**
   - **Fix:** On the first press: "No need to delete. Just press the yellow key."

3. **[S2] The learner dialog is a list of buttons.**
   - **Problem:** 40 learners make 40 buttons, with Cancel in the middle, and no way to remove one.
   - **Fix:** Name chips with search, Cancel last, and "Remove learner" with a confirmation.

4. **[S2] Lesson stars are 8 px dots.**
   - **Fix:** ★ characters at body size.

5. **[S3] The office page says "CBSE IT (402)" and "ODF".**
   - **Fix:** "Practise for the computer (IT) practical exam in Class 9 and 10."

6. **Fixed:**
   - "WPM" became "words/min".
   - The wrong-format error now says what to press.
   - Hindi finger names are now plain words, not अनामिका or तर्जनी.
   - "धाराप्रवाह" became "तेज़".

## classroom (`classroom/`)

Taps for a teacher with 40 students, with the phone remote already paired:

| Task | Taps |
| --- | --- |
| Take attendance | 1 to 41: one per present student who did not sign in at a PC |
| Start a quiz | 2 |
| Lock all PCs | 2, or 3 if desks are still chosen from the Show tab |

1. **[S1] There is no "Mark everyone else present".** Add it above the register list.

2. **[S1, data loss] Editing the class list replaces the whole roster.**
   - **Problem:** Students are matched by exact name, so fixing a spelling breaks their history. Removing a line
     drops the student with no confirmation.
   - **Fix:** Match by roll number. Confirm before removing: "{n} students will be removed: …".

3. **[S1] On the PC, "Who is here" is 40 identical chips with no roll numbers.**
   - **Problem:** A 7th tap is silently ignored, and "Done" is small and hidden until a tap.
   - **Fix:** Show roll numbers on the chips. Make "Done" a full-width button that is always visible. Say "Up to 6
     names on one computer".

4. **[S2] Desks chosen on the Show tab carry over to Lock.**
   - **Fix:** Clear the choice on a tab change, or say "Lock 1 chosen computer".

5. **[S2] "End quiz" sits below every chart.** Make it sticky.

6. **[S2] Children are shown a raw IP address.**
   - **Problem:** "open http://172.18.0.2:8744/…".
   - **Fix:** Lead with the QR code.

7. **[S2] The board and pairing code take up to 46% of the phone screen after every PC has joined.** Collapse them.

8. **[S2] The PC quiz is hard to use.**
   - **Problem:** Previous and Next are about 31 px, and the score page has no ✓ or ✗ marks.
   - **Fix:** Bigger buttons and per-question marks.

9. **[S2] The paper quiz prints the answer key with the questions.**
   - **Fix:** A "Print answer key" checkbox, off by default.

10. **[S2] The quiz list has icon-only print and edit buttons.**
    - **Problem:** It also lists other classes' sample quizzes.
    - **Fix:** Add word labels, and filter by the class's grade.

11. **Fixed:**
    - The selection clear button "All" became "Send to all" / "सब पर भेजें".
    - The Hindi register count reads "5 / 6 हाज़िर".
    - "खोज पेज" (which reads as "search pages") became "Khoj OS के पेज".
    - The download toast says where the file went.
    - "No one signed in" became "Empty" / "खाली".
    - The leave-class dialog says who types the PIN.
    - "Done" became "Done, that is me".

## Fixed in round 2

- **coding:** the lesson check passes only when the task is done, and the test now proves it. Labelled Home and
  "← Coding" buttons at 44 px. Python errors open with one plain sentence. "Start this lesson again". Block text at
  16 px, with no category stripes. Plainer Hindi.
- **life skills:** date of birth uses Day, Month and Year lists. Delete goes to a trash, with Undo. The trap copy no
  longer blames the child. Zoom works. No side stripes. 44 px text buttons. "Start again" asks first.
- **safety:** calm copy that says exactly what to do. "Go back" is the only primary button. The "uncomfortable"
  control is a 48 px button. No side stripes. The help page lists 1098 first and tells the child they can call
  themselves.
- **classroom:** "Mark everyone else present", with Undo. Students keep their IDs when renamed, and removals are
  confirmed. Roll numbers on the chips. Desk selection clears on a tab change. A sticky "End quiz". The QR code comes
  first. The answer key prints only when asked. "Parent or teacher PIN".
- **typing:** a Backspace hint, ★ stars, a plain office intro, and a learner list with search and "Remove learner".
- **hub:** tries left on a wrong PIN, with the dialog kept open. A numeric pad and "Show PIN". "Phones in class"
  instead of "Hub". The join card dims while it is off. The exam state is clear on the phone. A full-screen join
  code. "Open page" buttons under each source.

Still open, needing a design decision:

- **typing:** "Open in LibreOffice". The server is a sandboxed system service, so it cannot start LibreOffice in the
  student's session. This needs a per-user helper or a browser setting.
- **coding:** the shared OS bar. Coding is served on its own port, so it uses its own Home button for now.
- **Other languages:** mr, gu, bn, kn, ta and te need retranslation wherever the en and hi meaning changed. That
  covers the safety, hub, classroom and typing office intros, and the life-skills trap copy.

## Round 3: new areas and checking the fixes

Round 3 used the CI screenshots from 25 December, about 09:00 UTC. Logo items follow `design/IDENTITY.md` rule 2.

### Checking the round 2 fixes

- **Verified:** almost every round 2 fix shows correctly in the screenshots, across coding, life skills, safety and hub.
- **Three fixes caused new problems, all now fixed:**
  - The coding Home link picked up the home page's `.k-home` padding and drew a large tab.
  - The hub join-card hint showed at the password's size, and the codes wrapped.
  - The phone language button was empty because the `bar.lang` key was missing.

### installer (`installer/`)

1. **[S1] The erase screen names what is lost only for a disk that already has Khoj OS.**
   - **Problem:** A Windows disk shows a partition table instead.
   - **Fix:** "This disk has Windows on it. Windows, its programs and every file saved on it (photos, documents,
     school work) will be deleted." / "इस डिस्क पर Windows है। Windows, उसके सारे प्रोग्राम और उसमें रखी हर फ़ाइल
     (फ़ोटो, डॉक्यूमेंट, स्कूल का काम) मिट जाएगी।" Put the partition table under "Details".
2. **[S1] At 1024x600 the erase screen cuts off the title and "Keep my disk".** This happens in every Indian
   language.
3. **[S1] Old wording.** "guardian PIN" in `done.n3`, and "guardian's settings" in `erase.khoj`.
4. **[S2] The disk list.**
   - The last disk card sits under the footer fade, and there is no scrollbar.
   - Cards show `/dev/nvme0n1` and "(NVMe)".
   - Fix: "Inside this computer" / "कंप्यूटर के अंदर", with the device name under "Details".
5. **[S2] The chosen disk has no tick.** The disabled Continue doesn't say why: add "Choose a disk above".
6. **[S2] The error screen offers only Restart.**
   - **Fix:** Add "Try again" and "Choose another disk", and say that other disks were not touched.
7. **[S2] The done screen says to remove the USB stick before Restart.** Reverse the order.
8. **[S2] A teacher installing 40 PCs takes about 8 actions per PC, and the language resets each time.**
   - **Fix:** Remember the language on the stick. Link to the lab imaging guide: "Setting up many computers?"
9. **[S2] Buttons and language pills are 40 px.** Make them 44 px.

### boot and recovery (`branding/`, `lab/`, `updates/`)

1. **[S1] The light splash at 1366x768 fell back to plain Plymouth.**
   - **Problem:** It showed three dots and an English passphrase prompt. Re-run the boot-shots job; if it happens
     again, debug the light theme at scale 1.0.
2. **[S1] The recovery and reimage scripts have Hindi problems.**
   - **Problem:** They say "खोज रिकवरी", and "खोज ओएस" appears 8 times. The name rule says "Khoj OS" and "Khoj रिकवरी".
     They also say "guardian PIN" in all three columns, and use Sanskritised Hindi ("संस्करण", "हस्ताक्षरित").
   - **Note:** `lab/ci/lab-test.sh:202` asserts "खोज रिकवरी", so the test changes in the same commit.
3. **[S1] Reimage asks the teacher to type a kernel disk name, such as "sda", from a raw `lsblk` list.**
   - **Fix:** Show a numbered list ("1 Inside this computer, 240 GB, has Windows"), and name what is lost before
     asking for YES.
4. **[S2] The GRUB menu is English-only, with 14 px grey hints.** Add a Latin-script Hindi line, 16 px, lighter
   grey.
5. **[S2] The GRUB menu opens only on Shift, but the docs say Esc.**
   - **Problem:** Many UEFI firmwares never report Shift.
   - **Fix:** Also open on a key press during a 1 s interruptible sleep, and make the docs match.
6. **[S2] Recovery options 3 and 7 refuse every image today.** Hide them, or mark them "not ready yet".

### store (`store/`)

1. **[S1] The remove dialog hides that a child's drawings are lost for good.**
   - **Fix:** "Anything made in it, like drawings, is deleted from this computer too."
2. **[S1] A wrong PIN closes the dialog and shows a corner toast.** Keep the dialog open and show the error under the
   field.
3. **[S1] "guardian" is used throughout.** Change it to "parent or teacher" (exact strings are in the round 3 report
   to the coordinator).
4. **[S2] Wrong logo.**
   - **Problem:** The rail mark is stacked tiles, and the "Made by Khoj" tile puts the compass inside a folded tile.
   - **Fix:** Use `khoj-logo.svg` unchanged.
5. **[S2] Side stripes.** `.st-notice` and `.st-notice--info` use `inset 3px 0 0`.
6. **[S2] Three different sizes on one app page.** For example, "Download: 898 MB" vs "Download 485 MB". Use one
   number.
7. **[S2] "Making a stick" asks the parent to run a `sudo` command.** Use a "Copy apps to a USB stick" button
   instead.
8. **[S2] The Install button has a dropdown chevron.**
9. **[S2] Practice is described as chapter practice, but it is maths for Class 1 to 8.**
10. **[S2] Zoom is blocked** (`user-scalable=no`).

### practice (`apps/practice/`)

1. **[S1] A wrong PIN gives no way forward.** Add "Try again, or ask the person who set up this computer."
2. **[S1] The child's wrong choice gets a dashed blue border.**
   - **Problem:** It looks like keyboard focus, and nothing marks it as wrong.
   - **Fix:** A solid red border, ✗, and "Your answer" / "आपका उत्तर".
3. **[S2] Side stripes.** On `.feedback--wrong`, `.feedback--retry` and `.q-step`.
4. **[S2] Check sits far below the keypad.**
   - **Problem:** A hint pushes it lower, and at 1024x600 it nearly leaves the screen. The progress bar has no label.
5. **[S2] The expression keypad's digit order is 7 8 9 4 / 5 6 1 2 / 3 0.**
   - **Problem:** That is neither phone nor calculator order.
   - **Fix:** Three digit columns, with a separate column for operators.
6. **[S2] The "␣" key has the English-only label "space".** Use "Gap" / "खाली जगह".
7. **[S2] Skill map problems.**
   - **Problem:** The squares are 24 px, the dialog is see-through, "State" is jargon, and the Hindi chapter name is
     in English.
   - **Fix:** Also add a "Practise this" button.
8. **[S2] "Right, with a hint" collides with "right angle".**
   - **Fix:** "Correct! You used a hint." The Hindi "अभी नहीं" should be "यह सही नहीं है".
9. **[S2] "guardian" is used throughout.** Change it to "parent or teacher".

### requests, exam, beta, remote control

1. **[S1] Remote control is silent on the child's side.**
   - **Problem:** When the internet is paused, the child sees "the internet may not be working". A remote lock is
     instant with no warning, and added time comes with no message.
   - **Fix:** Show toasts and a status pill: "Your parent or teacher paused the internet. Books and practice still
     work." Give a 60-second warning before a remote lock, and ask the parent to confirm the lock.
   - **Owners:** `web/www/shared`, `policyd`, `dashboard`.
2. **[S1] A site blocked by the parent's list says "the address may be spelt wrong".**
   - **Fix:** Give it its own reason: "Your parent or teacher has blocked this site. You can ask them to open it."
   - **Owner:** `safety`.
3. **[S1] Exam: a blocked site is a blank white page.**
   - **Fix:** "This is closed during the exam. Go back to your exam."
4. **[S1] Beta: "Guardian PIN" on the updates and feedback screens.**
5. **[S2] Requests problems.**
   - **Problem:**
     - Tapping 15/30/60 sends at once, with no confirm.
     - The Hindi is formal ("अनुरोध", "अभिभावक"), and time formats are mixed.
     - The parent rules form shows US mm/dd/yyyy dates and every field for every rule kind.
     - "Remove" has no confirm.
     - History shows emails and package ids.
6. **[S2] Exam problems.**
   - A mistyped roll number is a dead end: add "Not your roll number? Raise your hand."
   - The question map buttons are 36 px.
   - The teacher console shows "Policy daemon" and raw event lines; use "Rules applied ✓ Internet off ✓ USB off ✓".
   - The seat plan can be edited only as raw CSV.
   - The Hindi "के रूप में admin" is broken.
7. **[S2] Beta problems.**
   - **Problem:**
     - The feedback "Check what will be sent" step shows about 25 hardware rows and raw JSON.
     - The channel names "Stable / Beta / Canary" are jargon.
     - Toasts stack and don't fade.
     - The upload receiver has a side stripe (`beta/server/upload.go:28`).
8. **[S2] Dashboard: the confirmation "Done on the computer." doesn't say what was done.**

### A test blocks the PIN rename

`dashboard/internal/web/i18n_test.go:81` fails any Hindi string containing माता-पिता ("use अभिभावक"). This contradicts
the decision to use "माता-पिता या टीचर का पिन" and must be changed first.

### on-screen keyboard (`osk/`)

Every screenshot is 1366x768; the 1024x600 sizes are worked out from `key_h()`. 8 of the 76 OSK checks fail in CI.

1. **[S1] At the largest key size the keyboard covers about 74% of the screen.**
   - **Problem:** It hides the text box, so the child can't see what they type.
   - **Fix:** Apply the 55% limit in `key_h()` when the keyboard is shown, not only when it is built.
2. **[S1] Backspace does nothing in the browser.** The CI check `browser:backspace` fails.
3. **[S1] The keyboard doesn't open when a GTK text box is tapped.** The CI check `gtk:auto-show` fails.
4. **[S1] Email boxes keep the Hindi layout, and switch users can't send Space or Enter.**
5. **[S2] The Move, Settings and Hide buttons are icon-only and 40 px tall.**
   - **Problem:** Their names are tooltips, which never show on touch.
   - **Fix:** 44 px, with a word under Hide: "Close" / "बंद करें".
6. **[S2] The language key shows an 11 px caption that changes from screen to screen.**
   - **Fix:** Always show what it switches to, at 13 px or more: "ABC" or "अ आ".
7. **[S2] The join (halant) key has no word on it.**
   - **Problem:** Pressed, it turns the same blue as Enter. The hint shows a bare "्".
   - **Fix:** Label the key "Join" / "जोड़ें", and keep its haldi (turmeric yellow) colour when pressed.
8. **[S2] Settings labels are cut off.**
   - **Problem:** For example "Like the ...". Greyed-out selected options are dark text on dark blue.
   - **Fix:** Shorter copy and taller rows.
9. **[S2] The English layout leaves a band about 130 px high empty.** Size the panel by the number of rows.
10. **[S3] The nukta key is in the main rows, and the space bar caption is 13 px grey.**
    - The settings copy is stiff: use "Open when I tap a box", "Strong colours" / "गहरे रंग".

## Round 4: core apps, welcome tour, guides and fleet

The core-apps and guides captures are older than main, so recheck the visual items in those two sections against the
next run.

### core apps (`core-apps/`)

1. **[S1] Dark mode leaves window surfaces light while the text turns white.**
   - **Problem:** Settings, the calculator keys and the Files labels become unreadable.
   - **Fix:** Recheck after 163e02e2. Otherwise fix `theme/gen-gtk-css.py` and `settings.css`.
2. **[S1] Camera is a problem in both themes.**
   - **Problem:** The window is blank with an endless spinner, and the title and close button are white on light.
   - **Fix:** After 5 s, say "No camera found…".
3. **[S1] About shows plain text "Khoj OS" instead of the logo.**
   - **Problem:** The branding files are not installed in CI. `about_build()` drops the logo silently.
4. **[S1] "Guardian PIN" in 8 keys in the en and hi catalogs.**
   - **Problem:** It is also in four hi strings that use "खोज" as the product name: `net.hero.unavailable_sub`, `net.hero.pick`,
     `display.night_none`, `upd.feedback_sub`.
5. **[S2] The hero icon disc stretches into an empty pill.**
   - **Fix:** Delete `gtk_widget_set_hexpand(p->hero_icon, TRUE)` in `settings/src/ui.c`.
6. **[S2] School mode keeps the title "Parental controls".**
7. **[S2] Saved Wi-Fi networks cannot be forgotten.**
   - **Problem:** Network errors don't say what to do: `net.hero.no_internet`, `net.wifi_unknown`, `upd.check_failed`.
8. **[S2] Updates uses jargon.**
   - **Problem:** It says "Channel" and "Canary (testing)", and "Change" gives no hint that it needs the PIN.
9. **[S2] The 980x640 window cuts content at 1366x768, and gives no hint that it scrolls.**
10. **[S2] Broken icons, time and Hindi problems.**
    - **Problem:**
      - Notes, Calculator, Files and Photos show broken-image icons.
      - The daily limit is in minutes with ±1 steps, and times are 24-hour.
      - The Hindi is Sanskritised: सुगमता, आवर्धक, कुंजी.

### welcome tour (`apps/welcome-tour/`)

1. **[S1] The "Now I can…" card pushes "Go to home" below the screen.**
   - **Problem:** It happens at 1024x600, and for Tamil at 1366x768. Pin the actions to the bottom.
2. **[S1] The card praises steps the child skipped.**
   - **Problem:** Grey items can't be clicked. Make them "Try it" buttons, and speak the praise only when the steps
     were done.
3. **[S1] Wrong logo.**
   - **Problem:** The bare needle is used on the picker, the header, the mock home and the Start button.
   - **Fix:** Use the disc, and `#khoj` for Start.
4. **[S1] The product name is translated.**
   - **Problem:** "खोज को जानो" and "கோஜை".
   - **Fix:** "Khoj OS को जानो". English says "Explore Khoj", which should be "Explore Khoj OS".
5. **[S1] On the name step, the label and privacy line are covered.**
   - **Problem:** The highlight ring cuts the label, and the keyboard covers the privacy line.
6. **[S2] "Touch" and "छुओ" invite a first-timer to poke the screen.**
   - **Fix:** "Move the arrow onto…" / "तीर को … पर ले जाओ", and "Click".
7. **[S2] The Run button reads "Click Run".** Add the key `cd.run.btn`.
8. **[S2] "1.3 hrs left today".** Use the shared `formatDuration`: "1 hr 20 min".
9. **[S2] The guide needle looks like the mouse arrow.** Make it bigger, give it a gentle bob, and add a "Here" chip.
10. **[S2] Too many ways to go back and move on.**
    - **Problem:** There is a ←, a Back button, a Skip with a ⏯ icon, and the Hindi "छोड़ो" reads like "give up".
    - **Fix:** "Skip this stop" / "यह पड़ाव छोड़ो", plus a toast: "You can come back to it on the trail."
11. **[S2] The first step mixes a safety warning into "Hello".**
12. **[S2] Docked real apps don't match the steps.**
    - **Problem:** The highlight ring runs past the stage, the list numbering is doubled ("1. 1."), and the Explore
      hub shows raw app ids (kbruch, kmplot).
13. **[S2] One quick-settings step asks for three actions.**

### guides and help (`docs/guides/`, `help/`, dashboard /help)

1. **[S1] The forgotten-PIN guide for parents tells them to run `sudo khoj-policyd ctl …`.**
   - **Problem:** That is a product gap: there is no way to reset the PIN without a terminal.
   - **Fix:** For now, say "Ask the person who set up Khoj OS…".
2. **[S1] Pictures are missing or wrong.**
   - **Problem:** 57 of 121 pictures are missing, and "Picture coming soon" boxes appear in their place. Hide the box
     when a picture is missing, and drop "with a picture of the screen" from `help.intro`.
3. **[S1] Four OS guide pictures show the old green home screen.**
   - **Problem:** It has a magnifier logo and a side stripe (`os-home`, `os-books`, `os-search`, `os-wifi`).
4. **[S1] "guardian" appears 25 times in the guides.**
   - **Problem:** The Hindi is also mixed: "माता-पिता का PIN", "…टीचर PIN" and "…टीचर का पिन".
5. **[S1] The dashboard header logo is a folded tile with a needle.**
   - **Fix:** Inline `static/logo.svg`, the disc.
6. **[S2] Link a computer: step 1 holds four actions, and its pictures are out of order.**
7. **[S2] Stop-wiping (BIOS, PXE, Secure Boot) sits under "For parents".** Move it to admins.
8. **[S2] Getting started doesn't match the real screens.**
   - **Problem:** It says "Tap the Khoj sign", but the bar says **Home**. It says "Tap हिन्दी", but the bar shows the
     current language. The home tour tile and the time-left display don't exist.
9. **[S2] Search needs every word to match.**
   - **Problem:** It has no typo tolerance and no Hinglish synonyms, such as "pin bhool gaya". The empty state points
     to sections that are hidden.
10. **[S2] "Coming later" guides are mixed in with working ones.**
    - **Problem:** The classroom-hub guide also says a teacher can't start the hub alone.

### fleet (`fleet/`)

1. **[S1] Records that fail the tamper check count as "Not working" (red).**
   - **Problem:** The PC itself may be fine, and the hub says "Working".
   - **Fix:** Give it its own amber reason: "Some records were rejected. The computer may be fine."
2. **[S1] The PC page doesn't show the bad record that caused the red state.**
   - **Problem:** It is outside the 30-day table. Add a "Problems" card.
3. **[S1] Problem reasons have no next step.**
   - **Problem:** For example "Disk failing (sda)", "SMART failed", "UPS battery".
   - **Fix:** Add a "What to do" line for each.
4. **[S1] Wrong logo.** The district topbar is the bare needle and says "Khoj". The hub page has no logo.
5. **[S1] Phone import promises camera scanning even where the Scan button is hidden.**
   - **Problem:** iOS Safari and Firefox don't support it. Say what to do instead.
6. **[S2] The hub QR codes cycle every 900 ms with no pause, next or back.** The lead also has no district address.
7. **[S2] Hindi "बंद" (switched off) is used for "not working".** Use "खराब".
8. **[S2] Jargon.**
   - **Problem:** "SMART", "deployment 3f9a…", "(sda)", "run khoj-fleet-agent id", hex ids, SHA-256.
   - **Fix:** Put these under "Technical details".
9. **[S2] Re-importing the same PDF adds a duplicate row.**
   - **Problem:** It shows "0 new · 151 already held" with no notice, and the heading still says "Report checked and
     added". The plural is wrong: "1 problems".
10. **[S2] Adding 40 PCs has no "38 of 40 joined" view.**
    - **Problem:** Connecting a school hub to the district needs CLI steps and hand-edited files. Pushing an update
      isn't possible, and update state isn't shown.
