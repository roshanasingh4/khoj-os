# Direction B: Baatcheet (बातचीत)

**Pitch:** the dashboard is a helper that talks to you. Each evening it says, in one or two plain sentences you can
hear, how each child's day went, and offers the two or three things you might want to do next as buttons.

Research: `../research-B.md` (low literacy, voice-first, IVR, WhatsApp) next to `../research.md`.

## The idea

A parent should not have to learn a settings app. Baatcheet borrows the *grammar* of a conversation, which every
WhatsApp user already knows, without copying anyone's look:

- **The helper speaks in notes.** One note per child per day, on a sheet of paper with the Abhrak dog-ear, written as a
  sentence ("आज आरव ने 1 घंटा 20 मिनट पढ़ाई की। 15 मिनट बाकी हैं।"), never as a dashboard of numbers.
- **Every note can be heard.** The Neel play button is the one bold element on the screen. While it plays, the words
  being spoken are highlighted so a slow reader can follow. Each note is 12 seconds or less, and its length shows
  before you press play.
- **You answer with a tap.** Quick replies under each note: "30 मिनट और दें", "अभी लॉक करें", "परीक्षा वाला हफ़्ता".
  What you chose appears as your reply, on the right, with what happened to it in words ("5:10 बजे कंप्यूटर पर हो गया").
- **Rules are questions.** "स्कूल के दिनों में आरव कंप्यूटर कब चला सकता है?" with two or three likely answers and a
  time picker on a day from sunrise to night. No form fields, no keyboards.
- **On Sunday, a letter.** The week as a short letter you can listen to, with one thing to do with your child.
- **Speak instead.** The microphone is the centre of the bottom bar, but voice is never the only way: every spoken
  command goes to the same confirmation as a tap.

## How it differs from direction A

A is the familiar app: four bottom tabs, the child at the centre of home, three actions always in the same place, and a
receipt after every action. B has no tabs and no fixed action bar: one feed that reads top to bottom like messages,
the spoken sentence and its play button as the hero instead of a status card, actions offered as replies only where
they make sense, and rules set by answering questions instead of choosing presets and toggles.

## Palette (from Abhrak)

| Name | Light | Dark | Use |
| --- | --- | --- | --- |
| Mica canvas | `#EAEFF6` | `#0D1322` | The feed behind the notes |
| Paper | `#FFFFFF` | `#182135` | Notes, the letter, sheets |
| Khoj Neel | `#1446A0` | `#8DB2FF` (ink `#0A1A3F`) | The play button, replies, chips, the allowed hours |
| Sui teal | `#0D9488` / `#0B7A6F` | `#2DD4BF` / `#5EE3D0` | Time left, "now", done |
| Haldi | `#E9A21F` / `#8A5A00` | `#F5B841` | Waiting, a new letter |
| Danger | `#C4314B` | `#FF8A9B` | Lock, a command that did not arrive |

## Type

Noto Sans and Noto Sans Devanagari (the OS fonts), 400 to 640. The daily sentence is the headline: 23 px on phones
(38 px line height in Hindi so matras clear), numbers in semibold, digits in both languages. Body 16 px English, 17 px
Hindi. Nothing under 12.5 px. No capitals for labels.

## Screens

Every screen is in Hindi and English, light and dark (`<screen>-<hi|en>-<light|dark>.html`), rendered at 360x800 and
390x844. `wide-*` is the desktop adaptation at 1366x768. All pages are drawn by `app.js` from one source, so the two
languages always match.

| File | What it shows |
| --- | --- |
| `onboard-*` | Pick a language by hearing it |
| `link-*` | Scan the QR code on the computer's screen |
| `link-approve-*` | Check the 4 numbers match, then "हाँ, यह मेरा कंप्यूटर है" |
| `home-*` | The evening feed: Aarav's note mid-playback, Meera's note, one question from the helper |
| `child-*` | One child: today, actions (add 15/30/60, lock, pause internet, exam week), your last reply, time per app, the week, rules as sentences |
| `rules-*` | Question 2 of 4: school-day hours with presets, a sunrise-to-night picker and the six school days |
| `apps-*` | Per-app limits with steppers, "holidays only", and when the computer picks it up |
| `confirm-*` | Lock now: what the child will see, and how to undo it |
| `letter-*` | The Sunday letter, with a listen button and one thing to do |
| `help-*` | Spoken answers, what you can and cannot see, helplines 1930 and 14416 |
| `empty-*` | No computer linked yet, three steps |
| `error-*` | No internet on the phone (stale data, said so), a command that did not arrive, one still waiting |
| `whatsapp-*` | Concept only: the same note as a WhatsApp message with 3 reply buttons |
| `wide-*` | Desktop: navigation rail, the feed, and the selected child beside it |

## Honest to the contract

The dashboard only knows daily minutes, minutes per app, the computer's state and safety counts (`docs/contracts.md`).
So the day strip shows the allowed hours and "now", never when the child was on; add-time offers 15, 30 and 60 minutes;
commands are retried for 10 minutes and the copy says so; policy changes reach the computer within 5 minutes.
