# Dashboard research, direction B: the helper

Designer B's notes for the parent dashboard. They add to `research.md` (direction A) and look at one question: how should
a phone app talk to a parent who may not read comfortably, may prefer Hindi, and already lives in a messaging app?
Items marked "(press)" were seen only in a press or third-party summary. The SARAL guidelines and the fear-of-mistakes
notes in `research.md` apply to both directions and are not repeated here.

## 1. Low literacy: pictures and voice beat text

- **Text-only screens fail first-time low-literacy users.** Microsoft Research India compared text, spoken-dialogue and
  graphical phone interfaces with 90 low-literacy people in India, Kenya, the Philippines and South Africa. Text was
  unusable for first-time low-literacy users and error-prone for literate novices. Task completion was highest with
  the graphical interface; people who understood the spoken system finished faster.
  ([ACM ToCHI paper](https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/ToCHI2711_Medhi.pdf),
  [project page](https://www.microsoft.com/en-us/research/project/uis-low-literate-users/))
- **Menus deep in a hierarchy are the hard part, even without text.** In a test with 60 people from low-income
  communities in India, literacy and abstract-reasoning scores both predicted how well people navigated UI hierarchies,
  even text-free ones. ([CHI paper](https://www.microsoft.com/en-us/research/?p=164235))
- **Text-free designs were strongly preferred** in the job-search and map apps built through ethnography.
  ([Text-free UI](https://courses.cs.washington.edu/courses/cse490d/09au/papers/Text-FreeUI.pdf))
- **Speech and key presses complete tasks at similar rates** for low-literacy users; tech literacy mattered more than
  reading. ([Springer chapter](https://link.springer.com/chapter/10.1007/978-3-030-86065-3_22))

**What B does:** one flat feed, no tabs and no settings tree. Every sentence has a play button. Actions are pictured
chips with short verbs, not menu items. Rules are set one question at a time, so there is never a page of fields.

## 2. Voice-first: Google's Next Billion Users playbook

Google's voice playbook ([blog](https://blog.google/technology/next-billion-users/voice-users-playbook/)) says, for
people coming online with low literacy:

- make voice easy to find: a large, standard microphone that needs one tap;
- make spoken output easy to digest: short sentences, not long passages read aloud;
- support natural speech: pauses, and people switching between languages mid-sentence;
- known failures: accents misheard (users blame themselves and give up), fear of sounding uneducated, and privacy
  when others can overhear.

**What B does:**
- the microphone is the centre of the bottom bar, labelled "बोलकर कहें" / "Say it", never an icon alone;
- each spoken card is two sentences of 12 seconds or less, with the length shown before you press play;
- the words being spoken are highlighted, so a parent who reads slowly can follow along;
- everything spoken is also on screen, so the parent can read it in a crowded room.
- Voice input is always optional, with chips beside it, because a misheard command must never lock a child's computer.
  Any action heard by voice goes to the same confirmation as a tap.

## 3. IVR and voice forums

- Mobile Vaani (Gram Vaani) chose IVR because it works for people who cannot read; callers give a missed call and the
  server calls back, so it is free for them. ([GSMA case study](https://www.gsma.com/solutions-and-impact/connectivity-for-good/mobile-for-development/wp-content/uploads/2024/04/Language-and-Digital-Humanitarian-Action_CaseStudies_MobileVaani_R.pdf))
- Listening to long voice posts is tiring; voice forums added transcripts so people could read instead.
  ([Microsoft Research, voice forums](https://microsoft.com/en-us/research/uploads/prod/2012/06/Building-Scalable-and-Distributed-Voice-Forums-in-the-Developing-World.pdf))
- Prompts like "record after the beep" were often misunderstood: the wording of a prompt matters as much as its length.
  ([Gurgaon Idol](https://www.cse.iitd.ac.in/~aseth/gurgaonidol.pdf))

**What B does:** IVR's best idea is "one question, a few answers". The helper asks exactly one thing at a time and
offers 2 or 3 answers as chips ("स्कूल के बाद", "सिर्फ़ शाम को", "सुबह भी"), with "set it myself" as the time picker.
Audio is short, and the transcript is the card itself.

## 4. WhatsApp is where parents already are

- India is WhatsApp's largest market, about 536 million monthly users in 2025 by the most common estimate (press).
  Globally people send about 7 billion voice messages a day
  ([TechCrunch, 2022](https://techcrunch.com/2022/03/30/people-are-sending-7-billion-voice-messages-on-whatsapp-every-day)).
- Recent Indian health chatbots for low-literacy users were all built on WhatsApp with Hindi voice in and out: ASHABot
  for community health workers in Rajasthan ([paper](https://arxiv.org/html/2409.10913v3)), CataractBot in Bangalore
  ([paper](https://arxiv.org/html/2402.04620v4)). Studies with underserved women found the barriers were digital skill
  and trust, not the channel ([paper](https://arxiv.org/html/2502.15978v1)).
- School communication already runs on WhatsApp groups, with overload and misinformation (see `research.md`).
- WhatsApp's own constraints shape the concept: a business can only message people who opted in, interactive reply
  messages carry **at most 3 reply buttons**, and a button label is at most 20 characters
  ([Meta: reply buttons](https://developers.facebook.com/documentation/business-messaging/whatsapp/messages/interactive-reply-buttons-messages),
  [supported features](https://developers.facebook.com/documentation/business-messaging/whatsapp/direct-send/supported-features-and-limits/)).

**What B does:** the dashboard borrows the *grammar* parents know from messaging (a feed of short notes, quick replies,
a voice note, a reply that shows "delivered") but not its look: no green, no bubbles for the helper, no doodle
wallpaper. Every card is built to the WhatsApp limits (one short message, a voice note, 3 replies of 20 characters or
fewer), so the same evening note could later be sent on WhatsApp unchanged. That is shown as a concept only
(`whatsapp-*`): it needs opt-in, a business account, and a privacy review, because a message on a shared family phone
can be read by the child.

## 5. Speaking Hindi in the browser

- Web Speech `speechSynthesis` with `lang = "hi-IN"` is the standard way, but Chrome on Android reports languages, not
  installed voices, so a Hindi entry does not prove a voice exists; `localService` tells whether a voice works offline.
  ([Readium's survey](https://readium.org/speech/docs/WebSpeech.html))
- **Implication:** the dashboard should ship short recorded or server-made clips for the fixed sentences (they come from a
  small set of templates with numbers), and use the phone's voice only as a fallback. A 12-second Opus clip at 16 kbit/s
  is about 24 KB, cheap on patchy 4G, and can be cached for offline replay.

## 6. Grammar and tone in Hindi

Not from a source; found while writing.
- Hindi verbs carry gender. The helper never speaks in the first person ("मैं बताऊँगा/बताऊँगी"), and never guesses the
  parent's gender ("बताता/बताती हूँ"). Sentences use the passive ("यहाँ मिलेगा") or address the parent with आप.
- The parent is अभिभावक, as on the computer's lock screen ("आपके अभिभावक ने लॉक किया है"), so both ends say the same
  words.
- Numbers stay digits in both languages ("1 घंटा 20 मिनट"), because parents scan for the number.
- Six school days: many Indian schools open on Saturday, so the school-days question selects Monday to Saturday by default.

## 7. What the data allows (from `docs/contracts.md`)

The dashboard receives daily minutes and minutes per app, the computer's state, and counts of safety events. It never
receives times of day, sites or screens. So the day strip shows the allowed hours and "now", never when the child was
on the computer, and the letter talks about totals and apps, never subjects or websites. Add-time chips offer only
15, 30 and 60 minutes, and the error copy says commands are retried for 10 minutes, because those are the contract's limits.
