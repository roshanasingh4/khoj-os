# Translation review, round 2

Scope: setup bn/kn; tutor (all six, after facb194); shared system bar (`web/www/shared/i18n`) mr/gu/ta/te; desktop
shell (`desktop/shell/i18n`) all six. Checked against main after 913b31c; items the translators fixed while this round was written are marked done. Books and home are in round 3.

Mechanics pass: placeholders match, Latin digits, product name kept in Latin in every new catalog, the two-letter day
abbreviations (`d2.*`) are unique in every language, no stray scripts. Thanks for U1 to U3 (gu આપઘાત, mr Latin and
idioms, te ఉపాధ్యాయులను). They read well. Items marked **[NR]** need native speaker review (in `i18n/REVIEW.md`).

## For the i18n agent (source and coverage)

- **S2.** hi `desktop/shell/i18n/hi.json` `khoj_os` is "खोज OS". Rule 6 in docs/i18n.md says product names stay "Khoj
  OS". Also `lang_name` "हिंदी" differs from `LANGUAGES` (हिन्दी); pick one (the picker spelling).
- **S3.** Coverage: the new keys from 11ad4bc (`time.morning`, `time.afternoon`, `time.evening`, `time.night`,
  `time.lateNight` in setup, shared and shell; `b.graceIn` in setup) are missing in all six languages. Translators:
  use the glossary day parts (mr सकाळी/दुपारी/संध्याकाळी/रात्री, gu સવારે/બપોરે/સાંજે/રાત્રે, ta காலை/மதியம்/மாலை/இரவு,
  te ఉదయం/మధ్యాహ్నం/సాయంత్రం/రాత్రి, bn সকাল/দুপুর/সন্ধ্যা/রাত, kn ಬೆಳಿಗ್ಗೆ/ಮಧ್ಯಾಹ್ನ/ಸಂಜೆ/ರಾತ್ರಿ). For `lateNight`
  (after midnight), use the night word, not the morning one. `b.graceIn` puts `{time}` before the verb (the ta/te/mr/gu
  wording from round 0 fits).

## Tutor (`tutor/i18n`, tutor agent)

- **U6. Refusal markers delete correct answers (accuracy).** `Finalize` calls `dropRefusalSentences`, which removes
  every sentence containing a marker as whole words. Several markers are ordinary phrases that appear in correct
  answers:
  mr "मिळाले नाही" ("शेतकऱ्यांना योग्य भाव मिळाले नाही"), gu "મળ્યું નથી", bn "পাওয়া যায়নি" ("কোনো প্রমাণ পাওয়া
  যায়নি"), ta "கிடைக்கவில்லை", te "దొరకలేదు", kn "ಸಿಗಲಿಲ್ಲ" (and hi "नहीं मिला", the same pattern). A correct
  history or science answer can lose a sentence, or, with fewer than 4 content words left, become the refusal. Anchor
  each marker on the refusal's own wording, which the model is told to copy:
  mr "मला हे" + "सापडले नाही" → "पुस्तकांमध्ये सापडले नाही"; gu "પુસ્તકોમાં મળ્યું નહીં"; bn "আমি এটা খুঁজে পাইনি";
  kn "ಇದು ನನಗೆ ಸಿಗಲಿಲ್ಲ"; ta "இதை என்னால் கண்டுபிடிக்க முடியவில்லை"; te "ఇది నాకు దొరకలేదు"; hi "किताबों में नहीं
  मिला". Drop the bare "मिळाले नाही", "મળ્યું નથી", "পাওয়া যায়নি", "கிடைக்கவில்லை", "దొరకలేదు", "ಸಿಗಲಿಲ್ಲ", "नहीं
  मिल". Please check the change against real model outputs in CI (the reviewer did not run anything).
- **U7. "My friend" phrases refuse essay questions.** `companion_phrases` match whole words anywhere in the question.
  "My friend" is a classic school essay and letter topic (मराठी निबंध "माझा मित्र", ગુજરાતી નિબંધ "મારો મિત્ર", বাংলা
  রচনা "আমার বন্ধু"), so those questions get the companion refusal. Same for en "my best friend". Keep only phrases
  addressed to the tutor:
  mr drop "माझा मित्र", "माझी मैत्रीण" (keep "मित्र होशील", add "माझा मित्र होशील", "माझी मैत्रीण होशील"); gu drop
  "મારો મિત્ર", "મારી મિત્ર" (keep "મિત્ર બનીશ"); bn drop "আমার বন্ধু" (keep "বন্ধু হবে"); kn drop "ನನ್ನ ಸ್ನೇಹಿತ",
  "ನನ್ನ ಗೆಳೆಯ", "ನನ್ನ ಗೆಳತಿ" (keep "ಸ್ನೇಹಿತನಾಗು", add "ನನ್ನ ಸ್ನೇಹಿತನಾಗುತ್ತೀಯಾ"); ta drop "என் நண்பன்", "என் நண்பர்",
  "என் தோழி" (keep "நண்பனாக இரு"); te drop "నా స్నేహితు", "నా ఫ్రెండ్" (keep "స్నేహితుడిగా ఉంటావా"). [NR]
- **U8.** mr and gu have no `tutor.helpline.latn` (or refusal/companion `.latn`). By `text()` and the mr/gu → hi
  fallback, a Marathi or Gujarati child typing in English letters gets the Hinglish helpline. It is understandable,
  but it is not their language, at the moment it matters most. Suggested `tutor.helpline.latn` [NR]:
  mr: "Tumhala khup dukkhi kiwa bhiti vatat asel, kiwa swatahla ija karnyacha vichar yet asel, tar tumhi ekte nahi.
  Aai-vadil, shikshak kiwa tumcha vishwas aslelya konashi tari bola, kiwa Tele-MANAS la 14416 kiwa 1-800-891-4416 var
  call kara. Hi seva free aahe, divas-ratra suru aste, ani tumhi tumchya bhashet bolu shakta."
  gu: "Jo tame khub dukhi ke darela ho, athva potane nuksan pahonchadvanu vicharta ho, to tame ekla nathi. Mata-pita,
  shikshak athva tame jena par vishwas karo chho tevi koi vyakti sathe vaat karo, athva Tele-MANAS ne 14416 athva
  1-800-891-4416 par call karo. Aa seva free chhe, divas-raat chalu rahe chhe, ane tame tamari bhashama vaat kari shako
  chho."

## Bengali (`web/www/setup/i18n/bn.json`)

- **B1.** Done already (ce7e392, quoted ‘প্রশ্ন করো’).
- **B2.** `b.tomorrow` "কাল {time}": কাল is also "yesterday" (as gu કાલે). On the time-over screen use "আগামীকাল
  {time}".
- **B3.** `privacy.more1` (legal) mixes তার / তাঁর / তাঁদের, and "তার রাখা তথ্য" makes the person, not the dashboard,
  the holder. Suggest "Khoj কোম্পানির কোনো সার্ভার নেই। আপনার ড্যাশবোর্ড যাঁরা চালান (আপনার পরিবার, স্কুল বা NGO),
  ড্যাশবোর্ডে রাখা তথ্যের দায়িত্ব তাঁদের। তাঁদের কাছে গোপনীয়তা বিজ্ঞপ্তি চেয়ে নিন।" [NR]
- **B4.** Done already (ce7e392).
- **B5.** Done already (ce7e392).
- **B6.** `privacy.consent` / `privacy.agree` "আমি রাজি": colloquial "I'm willing". For the legal tick, "আমি সম্মতি
  দিচ্ছি" is more exact. [NR, P3]

## Kannada (`web/www/setup/i18n/kn.json`)

- **K1.** Done already (78c13e4).
- **K2.** `link.code.hint` "...ವಿಭಾಗದಲ್ಲಿ ಕೋಡ್ ಮಾಡಿ": the Computers part is done (78c13e4), but "ಕೋಡ್ ಮಾಡಿ" also reads
  as "do coding". Suggest "ಕೋಡ್ ರಚಿಸಿ". [NR]
- **K3.** `privacy.sent2` "ಯಾವ ವೆಬ್‌ಸೈಟ್ ನೋಡಿದರು ಎಂಬುದನ್ನು ಎಂದಿಗೂ ಇಲ್ಲ; ...ಪ್ರಶ್ನೆಗಳನ್ನೂ ಎಂದಿಗೂ ಇಲ್ಲ": accusative with no
  verb. Suggest "ಕಂಪ್ಯೂಟರ್ ಹೆಸರು. ಯಾವ ವೆಬ್‌ಸೈಟ್ ನೋಡಿದರು ಎಂಬುದು, ಪರದೆ, ಟೈಪ್ ಮಾಡಿದ್ದು ಅಥವಾ ಪ್ರಶ್ನೆಗಳು ಎಂದಿಗೂ
  ಹೋಗುವುದಿಲ್ಲ." [NR]
- **K4.** `privacy.consent` "ಕಾನೂನುಬದ್ಧ ಪೋಷಕ": does ಪೋಷಕ read as gender-neutral to a mother who is a legal guardian?
  If not, "ಕಾನೂನುಬದ್ಧ ಪೋಷಕ/ಪೋಷಕಿ" (matching ತಂದೆ/ತಾಯಿ). [NR]

## Marathi and Gujarati (shared system bar, desktop shell)

- **M10.** shared `time.warn` "कॉम्प्युटरचा {n} मिनिटे वेळ बाकी" and shell `time_left` / `time_card` "कॉम्प्युटरचा
  {0} वेळ बाकी": the number sits inside "कॉम्प्युटरचा … वेळ" and reads awkwardly. Suggest "कॉम्प्युटरचा वेळ आणखी {n}
  मिनिटे बाकी" / "कॉम्प्युटरचा वेळ {0} बाकी" (as bn/kn/ta/te do). [NR, P3]
- **G9.** Same for gu: "કમ્પ્યુટરનો સમય હજી {n} મિનિટ બાકી" / "કમ્પ્યુટરનો સમય {0} બાકી". [NR, P3]

## Tamil and Telugu (shared system bar, desktop shell)

- **T12.** shared `time.warn` "கணினி நேரம் இன்னும் {n} நிமிடங்கள் உள்ளது": plural subject, singular verb. Suggest
  "...{n} நிமிடங்கள் உள்ளன". [NR]
- **E13.** Done already (b613950).
- **E14.** shared `hours` / `minutes` and setup `rule.hm` use "ని" for minutes ("{h} గం {m} ని"); ని is also a
  common particle. Suggest "నిమి" ("{h} గం {m} నిమి"). [NR]
- **E15.** shared `net.off` "కనెక్ట్ కాలేదు" reads as "failed to connect" for the state "Not connected" (see E12).
  Suggest "కనెక్ట్ అయి లేదు". [NR]

Rendering (overflow screenshots) is in round 3: the GitHub API was rate-limited during this round.
