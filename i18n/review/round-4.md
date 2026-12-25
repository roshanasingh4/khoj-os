# Translation review, round 4

Scope: the safety screens (`safety/www/i18n`, 86 keys) and Help (`help/i18n`) in all six; a recheck of the tutor after
9ee9eee and 27c1b5b.

Mechanics: every helpline number (1930, 14416, 1-800-891-4416, 1098, 112) and every official address (cybercrime.gov.in,
scholarships.gov.in, gov.in, nic.in) in en appears unchanged in every translation of safety, help and tutor.

The safety translations are good in all six languages. The warnings are calm, not scolding. "It is not your fault"
and "It is never your fault" survive everywhere. The uncomfortable-button screens say plainly that the grown-up is
told *that* help was asked for, not *what* was seen. The tutor's U6 (markers anchored on the refusal template), U7 (no
essay-topic phrases) and U8 (mr/gu `.latn` helpline) are done in every language. Thanks.

## Safety: meaning (P1)

- **F1. mr, gu `h.1098.when`: "hurting" became "bothering".** en "Someone is hurting you" is the Childline trigger
  (abuse, violence). mr "कोणी तुम्हाला त्रास देत आहे" and gu "કોઈ તમને હેરાન કરે છે" mean "is troubling / harassing
  you", which is softer. A child who is being hit may not see themselves in it. hi says "चोट पहुँचा रहा"; kn, ta and te
  say "hurting". Suggest mr "कोणी तुम्हाला इजा करत आहे किंवा त्रास देत आहे, किंवा तुम्हाला घरी, शाळेत किंवा ऑनलाइन
  सुरक्षित वाटत नाही." and gu "કોઈ તમને નુકસાન પહોંચાડે છે કે હેરાન કરે છે, અથવા તમને ઘરે, શાળામાં કે ઑનલાઇન
  સલામત નથી લાગતું." [NR]
- **F2. ta `h.14416.when`: "low" became "tired".** "சோர்வாக" reads as tired or weary. The Tele-MANAS line is for
  feeling sad or low, and the tutor helpline already says "சோகமாக". Suggest "நீங்கள் சோகமாக, பயமாக, மன அழுத்தமாக
  அல்லது தனிமையாக உணர்கிறீர்கள். பயிற்சி பெற்ற ஆலோசகர் உங்கள் மொழியில் கேட்பார்." [NR]
- **F3. kn `h.14416.when` and `b.body.adult`: ಬೇಸರ** often means "bored / fed up", so "You feel low" and "something
  that upset you" read weakly. The tutor helpline uses "ದುಃಖ". Suggest `h.14416.when` "ನಿಮಗೆ ದುಃಖ, ಭಯ, ಒತ್ತಡ ಅಥವಾ
  ಒಂಟಿತನ ಅನಿಸುತ್ತಿದೆ. ..." and `b.body.adult` "ನಿಮಗೆ ಗಾಬರಿ ಅಥವಾ ಕಸಿವಿಸಿ ತಂದ ಏನನ್ನಾದರೂ ನೋಡಿದ್ದರೆ, ಅದು ನಿಮ್ಮ ತಪ್ಪಲ್ಲ.
  ..." [NR: the best word for "upset" here]
- **F4. ta `h.1930.when`: "blackmailing" is dropped.** "யாராவது உங்களை மிரட்டுகிறார்கள்" keeps "threatening" only, and
  blackmail (sextortion) is exactly the case 1930 is for. Suggest "...அல்லது யாராவது உங்களை மிரட்டுகிறார்கள் அல்லது
  பணம் கேட்டு மிரட்டுகிறார்கள் (பிளாக்மெயில்)." [NR]

## Safety: grammar (P2)

- **F5. bn `w.continue.body` "যদি তাঁরা এই সাইটটি দেখে নিয়েছেন"**: after যদি the perfect needs the conditional form.
  Suggest "শুধু তখনই এগোও, যদি তাঁরা এই সাইটটি দেখে নিয়ে থাকেন। Khoj 30 মিনিট এই সাইট নিয়ে আর সাবধান করবে না।"

## For the i18n agent (source, hi)

- **S6.** hi `safety/www/i18n/hi.json` `w.continue.body` writes the product name as "खोज" ("खोज 30 मिनट तक..."),
  against rule 6 (Khoj stays Latin), as in S2 for the shell. Suggest "Khoj 30 मिनट तक...".

## Still waiting

- Rendering: the GitHub Actions API has been rate-limited for this reviewer since round 2, so the overflow screenshots
  (`i18n-screens-<locale>`) are not reviewed yet. If anyone can look at the latest i18n run, the places most likely to
  clip are: Tamil and Kannada buttons on the safety warning (`w.continue`, `w.continue.ok`, `s.uncomfortable`),
  setup `privacy.agree`, and the shell's quick-settings tiles at 390 px.
