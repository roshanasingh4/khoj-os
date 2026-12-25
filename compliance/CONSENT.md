# Guardian consent, withdrawal and erasure

> **DRAFT. A template, not legal advice.** To be reviewed by a lawyer. The analysis of Rule 10 below explains how the
> design is meant to work; it is not an opinion that the design is compliant.

## 1. The flow

1. **Setup on the computer (`web/www/setup/`, step "Guardian consent").** Before the computer is set up, the guardian
   reads a short layered notice and ticks the declaration for the place chosen in setup: at home "I am this child's
   parent or legal guardian, and I agree"; in a school "I am setting up this computer for the school. The school collects
   the parents' consent itself. I agree." (see section 3, point 3). Without the tick, setup cannot continue. The computer stores which notice version was agreed
   to, in which language, and when (`consent` in policyd's `state.json`). This is consent for what stays **on the
   computer**.
2. **Linking with the dashboard (QR code or pairing code).** Nothing about the child leaves the computer until a guardian
   links it. With a QR code, the guardian signs in to **their own dashboard account** on their phone, reads the same short
   notice, ticks the same declaration and approves the computer. The dashboard records who approved, when, and which
   notice (`os_devices.consent_by`, `consent_at`, `consent_notice`). **That linking record is the consent artefact** for
   what goes to the dashboard. With a pairing code, the code itself was made by a signed-in guardian on the dashboard,
   so the same account made the decision; the dashboard records the code's creator.
3. **Using the computer.** The dashboard receives the computer's name, the hour of its last check-in and, per day, its
   minutes (in all and per app), the help count (`safety_alerts`) and the clock-change count (DATA-MAP decisions C1, C13,
   C14). Warning screens and blocked sites stay on the computer. Nothing else.
4. **Withdraw or erase**, at any time, from either side:
   - **On the dashboard:** the computer's page, "Delete this child's data". It unlinks the computer and deletes
     everything the dashboard holds about it: the name, rules, daily totals, the consent record, link requests, and the
     name in the audit log.
   - **On the computer:** Guardian settings, "Delete my child's data" (PIN needed). It deletes the daily totals, extra
     time and the consent record on the computer, resets the computer's name, unlinks, and asks the dashboard to delete
     its copy (`POST /api/devices/erase`). If the dashboard cannot be reached, the computer keeps asking until it can.
   - **Unlinking** on either side also deletes the dashboard's copy, because unlinking withdraws consent for the
     dashboard to hold the data.

The interfaces are in `docs/contracts.md` ("Guardian consent and erasure").

## 2. The notices

Short and layered: the first layer fits on one screen, the second opens on request. The text below is the text in the
code (`web/www/setup/i18n/en.json` and `hi.json`, keys `privacy.*`, and
`dashboard/internal/web/messages_osdevices.go`); change both together. `ui-setup.yml` checks that every line of the en and hi
Layer 1 is the screen's text, word for word. The notice
version is `2026-12-v1`; bump it when the meaning changes, so the stored consent says which text was agreed to.

### Layer 1 (English)

**Before your child uses this computer.** A parent or guardian should read this. It takes a minute.

- **Stored on this computer.** Computer time each day (kept 35 days), the computer's name, the rules and your PIN
  (stored only in scrambled form, never the PIN itself). Websites, searches, questions to the tutor and files stay
  here. Khoj never sends them anywhere. [Only when a mobile number was given:] Your mobile number, if you gave one, is
  kept here only to help you recover the PIN.
- **Sent to your dashboard, only if you link one.** Daily totals only: the minutes used each day (in all and per app),
  how many times your child asked for help, and how many times the clock was changed. The computer's name. Never which
  websites, and never the screen, typing or questions.
- **Your rights.** You can see this data, correct it, delete it and withdraw your consent at any time. In Parent and
  teacher settings on this computer (Delete my child's data), or on your dashboard.

Home: [ ] I am this child's parent or legal guardian, and I agree.
School: [ ] I am setting up this computer for the school. The school collects the parents' consent itself. I agree.

### Layer 1 (हिन्दी)

**आपका बच्चा इस कंप्यूटर का इस्तेमाल करे, उससे पहले।** माता-पिता या कानूनी संरक्षक इसे पढ़ें। एक मिनट लगेगा।

- **इस कंप्यूटर पर रखा जाता है।** हर दिन का कंप्यूटर समय (35 दिन तक), कंप्यूटर का नाम, नियम और आपका PIN (सिर्फ़ बदले
  हुए रूप में, असली PIN कभी नहीं)। वेबसाइटें, खोज, ट्यूटर से पूछे सवाल और फ़ाइलें यहीं रहती हैं। Khoj इन्हें कभी कहीं
  नहीं भेजता। [सिर्फ़ तब, जब मोबाइल नंबर दिया गया हो:] आपका मोबाइल नंबर, अगर दिया है, सिर्फ़ PIN वापस पाने में मदद के
  लिए यहाँ रखा जाता है।
- **आपके डैशबोर्ड पर जाता है, सिर्फ़ तब जब आप उसे जोड़ें।** सिर्फ़ रोज़ के कुल आँकड़े: हर दिन इस्तेमाल हुए मिनट (कुल
  और हर ऐप के), आपके बच्चे ने कितनी बार मदद माँगी, और घड़ी कितनी बार बदली गई। कंप्यूटर का नाम। कौन-सी वेबसाइटें खुलीं,
  स्क्रीन, टाइपिंग या सवाल, यह कभी नहीं जाता।
- **आपके अधिकार।** आप कभी भी यह डेटा देख, सुधार और मिटा सकते हैं, और अपनी सहमति वापस ले सकते हैं। इस कंप्यूटर की
  माता-पिता वाली सेटिंग में (मेरे बच्चे का डेटा मिटाएँ), या अपने डैशबोर्ड पर।

घर: [ ] मैं इस बच्चे का/की माता-पिता या कानूनी संरक्षक हूँ, और मैं सहमत हूँ।
स्कूल: [ ] मैं यह कंप्यूटर स्कूल के लिए सेट कर रहा/रही हूँ। माता-पिता की सहमति स्कूल खुद लेता है। मैं सहमत हूँ।

The Marathi and Gujarati Layer 1 is the setup screen's own lines (`web/www/setup/i18n/mr.json`, `gu.json`, keys
`privacy.*`), word for word; change the catalogs and this section together. Their Layer 2 follows the en Layer 2
below. Both are a draft translation [NR], pending lawyer and native-speaker review; the English governs if they differ.

### Layer 1 (मराठी)

**तुमच्या मुलाने हा कॉम्प्युटर वापरण्याआधी.** हे आई, वडील किंवा कायदेशीर पालकांनी वाचावे. एक मिनिट लागेल.

- **या कॉम्प्युटरवर ठेवले जाते.** रोजचा कॉम्प्युटर वेळ (35 दिवस ठेवला जातो), कॉम्प्युटरचे नाव, नियम आणि तुमचा PIN (फक्त बदललेल्या स्वरूपात, खरा PIN कधीच नाही). वेबसाइट, शोध, ट्यूटरला विचारलेले प्रश्न आणि फाइल्स इथेच राहतात. Khoj ते कधीही कुठेही पाठवत नाही. तुम्ही
  मोबाइल नंबर दिला असेल, तर तो फक्त PIN परत मिळवायला मदत म्हणून इथे ठेवला जातो.
- **तुमच्या डॅशबोर्डला पाठवले जाते, फक्त तुम्ही तो जोडला तर.** फक्त रोजची एकूण माहिती: रोज किती मिनिटे वापरला (एकूण आणि
  प्रत्येक ॲपची), तुमच्या मुलाने किती वेळा मदत मागितली, आणि घड्याळ किती वेळा बदलले गेले. कॉम्प्युटरचे नाव. कोणत्या
  वेबसाइट पाहिल्या हे कधीच नाही, आणि स्क्रीन, टायपिंग किंवा प्रश्न कधीच नाहीत.
- **तुमचे हक्क.** तुम्ही ही माहिती कधीही पाहू शकता, दुरुस्त करू शकता, हटवू शकता आणि तुमची संमती मागे घेऊ शकता. या कॉम्प्युटरवरील पालक आणि शिक्षक सेटिंग्जमध्ये (माझ्या मुलाची माहिती हटवा), किंवा तुमच्या डॅशबोर्डवर.

घर: [ ] या मुलाचे आई, वडील किंवा कायदेशीर पालक म्हणून मला हे मान्य आहे.
शाळा: [ ] मी हा कॉम्प्युटर शाळेसाठी सेट करत आहे. पालकांची संमती शाळा स्वतः घेते. मला हे मान्य आहे.

### Layer 2 (मराठी, "पूर्ण सूचना वाचा")

- **कोण जबाबदार आहे.** तुमच्या मुलाच्या माहितीसाठी Khoj चा कोणताही कंपनी सर्व्हर नाही. तुमचा डॅशबोर्ड जे चालवतात
  (तुमचे कुटुंब, शाळा किंवा NGO) ते त्यातील माहितीसाठी जबाबदार आहेत. फक्त बीटा आवृत्तीवर, कोणीतरी अभिप्रायाचा अहवाल
  पूर्ण पाहून ‘पाठवा’ दाबले, तर तो Khoj प्रकल्पाकडे जातो; मुलाचे स्वतःचे शब्द किंवा चित्र फक्त तुम्ही तुमचा PIN टाकल्यानंतरच
  (DATA-MAP 1.5, finding B1). Khoj प्रकल्प अहवाल GitHub वर ठेवतो, जे ते भारताबाहेर साठवते (B2). त्यांची गोपनीयता सूचना आणि तक्रार
  निवारणाचा संपर्क त्यांच्याकडे मागा.
- **कुटुंब फिल्टर.** कुटुंब फिल्टर चालू असताना (सुरुवातीला तो चालू असतो), ब्राउझर उघडत असलेल्या वेबसाइटची नावे
  प्रौढांच्या साइट बंद करण्यासाठी Cloudflare for Families ही DNS सेवा तपासते. तुम्ही तो नियमांमध्ये बंद करू शकता.
- **शोध.** ब्राउझरमध्ये टाइप केलेले शोध कोणत्याही कॉम्प्युटरप्रमाणे सर्च इंजिनकडे जातात. SafeSearch चालू असते.
- **शाळेचे कॉम्प्युटर.** शाळेच्या लॅबमध्ये अनेक मुले एक कॉम्प्युटर वापरतात. त्यावरचा ब्राउझरचा इतिहास पुढच्या मुलाला
  दिसू शकतो.
- **किती काळ.** या कॉम्प्युटरवर: 35 दिवसांची रोजची एकूण माहिती. डॅशबोर्डवर: तो चालवणारे ठरवतील तितका काळ (सुरुवातीला
  400 दिवस), किंवा तुम्ही ती हटवेपर्यंत.

### Layer 1 (ગુજરાતી)

**તમારું બાળક આ કમ્પ્યુટર વાપરે તે પહેલાં.** બાળકની માતા, પિતા કે કાયદેસર વાલીએ આ વાંચવું. એક મિનિટ લાગશે.

- **આ કમ્પ્યુટર પર રાખવામાં આવે છે.** રોજનો કમ્પ્યુટર સમય (35 દિવસ રાખવામાં આવે છે), કમ્પ્યુટરનું નામ, નિયમો અને તમારો
  PIN (ફક્ત બદલેલા રૂપમાં, અસલ PIN ક્યારેય નહીં). વેબસાઇટ, શોધ, ટ્યુટરને પૂછેલા પ્રશ્નો અને ફાઇલો અહીં જ રહે છે. Khoj તેમને ક્યારેય ક્યાંય મોકલતું
  નથી. તમે મોબાઇલ નંબર આપ્યો હોય, તો તે ફક્ત PIN પાછો મેળવવામાં મદદ માટે અહીં રખાય છે.
- **તમારા ડેશબોર્ડ પર મોકલાય છે, ફક્ત જો તમે તેને જોડો તો.** ફક્ત રોજનો કુલ હિસાબ: રોજ કેટલી મિનિટ વપરાયું (કુલ અને દરેક
  ઍપની), તમારા બાળકે કેટલી વાર મદદ માગી, અને ઘડિયાળ કેટલી વાર બદલવામાં આવી. કમ્પ્યુટરનું નામ. કઈ વેબસાઇટ જોઈ તે ક્યારેય
  નહીં, અને સ્ક્રીન, ટાઇપિંગ કે પ્રશ્નો ક્યારેય નહીં.
- **તમારા હક.** તમે આ માહિતી ક્યારેય પણ જોઈ શકો છો, સુધારી શકો છો, કાઢી નાખી શકો છો અને તમારી સંમતિ પાછી ખેંચી શકો છો. આ કમ્પ્યુટર પર વાલી અને શિક્ષક સેટિંગ્સમાં (મારા બાળકની માહિતી કાઢી નાખો), અથવા તમારા ડેશબોર્ડ પર.

ઘર: [ ] હું આ બાળકની માતા, પિતા કે કાયદેસર વાલી છું, અને હું સંમત છું.
શાળા: [ ] હું આ કમ્પ્યુટર શાળા માટે સેટ કરી રહ્યો/રહી છું. વાલીઓની સંમતિ શાળા પોતે લે છે. હું સંમત છું.

### Layer 2 (ગુજરાતી, "આખી સૂચના વાંચો")

- **કોણ જવાબદાર છે.** તમારા બાળકની માહિતી માટે Khoj નું કોઈ કંપની સર્વર નથી. તમારું ડેશબોર્ડ જે ચલાવે છે (તમારું
  કુટુંબ, શાળા કે NGO) તે તેમાંની માહિતી માટે જવાબદાર છે. ફક્ત બીટા આવૃત્તિ પર, કોઈ પ્રતિસાદનો અહેવાલ આખો જોઈને
  ‘મોકલો’ દબાવે, તો તે Khoj પ્રોજેક્ટને જાય છે; બાળકના પોતાના શબ્દો કે ચિત્ર ફક્ત તમે તમારો PIN નાખો પછી જ
  (DATA-MAP 1.5, finding B1). Khoj પ્રોજેક્ટ અહેવાલો GitHub પર રાખે છે, જે તેને ભારતની બહાર સાચવે છે (B2). તેમની ગોપનીયતા સૂચના અને ફરિયાદ નિવારણનો
  સંપર્ક તેમની પાસે માગો.
- **કુટુંબ ફિલ્ટર.** કુટુંબ ફિલ્ટર ચાલુ હોય ત્યારે (શરૂઆતમાં તે ચાલુ હોય છે), બ્રાઉઝર જે વેબસાઇટ ખોલે તેનાં નામ પુખ્ત
  વયની સાઇટ બંધ કરવા માટે Cloudflare for Families નામની DNS સેવા તપાસે છે. તમે તેને નિયમોમાં બંધ કરી શકો છો.
- **શોધ.** બ્રાઉઝરમાં ટાઇપ કરેલી શોધ કોઈ પણ કમ્પ્યુટરની જેમ સર્ચ એન્જિન પાસે જાય છે. SafeSearch ચાલુ હોય છે.
- **શાળાનાં કમ્પ્યુટર.** શાળાની લૅબમાં ઘણાં બાળકો એક કમ્પ્યુટર વાપરે છે. તેના પરનો બ્રાઉઝરનો ઇતિહાસ પછીનું બાળક જોઈ
  શકે છે.
- **કેટલો સમય.** આ કમ્પ્યુટર પર: 35 દિવસનો રોજનો કુલ હિસાબ. ડેશબોર્ડ પર: તેને ચલાવનાર નક્કી કરે તેટલો સમય (શરૂઆતમાં
  400 દિવસ), અથવા તમે તેને કાઢી નાખો ત્યાં સુધી.

### Layer 2 ("Read the full notice")

- **Who is responsible.** Khoj has no company server for your child's data. Whoever runs your dashboard (your family,
  school or NGO) is responsible for the data it holds. Only on a beta build, a feedback report goes to the Khoj project
  when someone presses Send, after seeing all of it; a child's own words or picture only after you enter your PIN
  (DATA-MAP 1.5, finding B1). The Khoj project keeps reports on GitHub, which stores them outside India (B2). Ask them for their privacy notice and grievance contact.
- **Family filter.** When the family filter is on (the default), the names of websites the browser opens are checked
  by Cloudflare for Families, a DNS service, to block adult sites. You can turn it off in the rules.
- **Searches.** Searches typed in the browser go to the search engine, as on any computer. SafeSearch is turned on.
- **School computers.** In a school lab several children share a computer. The browser's history on it can be seen by
  the next child.
- **How long.** On this computer: 35 days of daily totals. On the dashboard: as long as its operator sets (400 days by
  default), or until you delete it.

## 3. Rule 10: verifiable consent of a parent

DPDP Act s.9(1) and Rule 10 ask the Data Fiduciary to take technical and organisational measures so that verifiable
consent of the parent is obtained before a child's personal data is processed, with due diligence that the person
identifying as the parent is an identifiable adult. Rule 10 lets the fiduciary rely on reliable details of identity and
age that it already has, or that are voluntarily provided, or on a virtual token from an authorised entity (such as a
Digital Locker service provider).

How the design is meant to meet it:

| Rule 10 element | How Khoj does it | Confidence |
|---|---|---|
| Consent before processing | Nothing leaves the computer before linking; the dashboard holds nothing about a computer until a signed-in guardian approves it with the consent tick. On the computer, setup stops at the consent step without the tick. | Good |
| The person is the parent | The guardian ticks a declaration. Approval needs a dashboard account. The dashboard has **no open sign-up**: an account exists only because the operator (the school admin, or the family itself) invited that email address. | Partial: see below |
| The parent is an identifiable adult, using details the fiduciary already holds | **School:** the school invites parents from its own admission records, which already hold the parent's identity and the child's relationship to them. The invitation is "reliable details of identity available with the Data Fiduciary". **Family:** the parent who installs the dashboard is the operator and the account holder; there is no third party to verify against. | Partial: see below |
| Verifiable record | `os_devices.consent_by` (account email), `consent_at`, `consent_notice` (version), plus the audit log entry "approved computer". The computer keeps its own record of the setup consent. | Good |
| Withdrawal as easy as giving consent | One control on each side; it deletes the data, not only stops it. | Good |

**Where it is uncertain (for the lawyer):**

1. **Who is the fiduciary in family use.** When a parent runs a dashboard for their own child at home, processing may
   fall under the personal or domestic purpose exclusion in s.3(c)(i), so the Act may not apply at all. If it does
   apply, the parent is both the fiduciary and the person giving consent, and "verifying" themselves is circular.
2. **No age check.** The dashboard does not check that the account holder is over 18. For schools, the inviting school's
   records are meant to cover this; the DPA template asks the school to invite only parents or guardians whose identity
   and relationship it holds on record. Whether an emailed invitation plus a declaration is enough "due diligence", or
   whether a token such as DigiLocker is expected, is not settled.
3. **Teachers approving lab computers.** In a school lab the teacher or admin approves the computer, not each parent.
   That is consent for the computer, not for each child on it. Schools must collect parental consent through their own
   enrolment process (paper or digital) before children use the lab, and the DPA template says so. The Fourth Schedule
   exemption for educational institutions covers some tracking and monitoring "for educational activities" and
   "safety"; it does not remove the need for consent, and it belongs to the school, not to Khoj.
4. **Shared computers.** The OS records time per computer, not per child. In a family with siblings, one consent covers
   the computer; that is only consistent if the guardian of each child using it agrees.
5. **Pairing code flow.** The code is made by a signed-in guardian, but the declaration tick is shown only on the QR
   link page. The pairing-code page on the dashboard (`server/` in the browser repository) should show the same notice
   and tick before it makes a code.
6. **Exam mode, run hours and site rules** are restrictions applied by the guardian, not monitoring. The dashboard's
   "last seen" time (DATA-MAP finding C1) is closer to monitoring and should be coarsened.

## 4. What "really deletes" means

| Place | Deleted by "Delete my child's data" | Kept, and why |
|---|---|---|
| Dashboard database | The `devices` row and, by cascade, `os_devices` (rules, consent record), `os_usage` (daily totals), browser tables `days`, `day_minutes`; every `device_claims` row for that computer; the computer's name in `audit_log` entries is replaced with "erased computer" | One audit entry "erased a computer" with the guardian's email and time, as the record that the request was carried out (Rule 6 logs) |
| SQLite files | `secure_delete` is on, so deleted rows are overwritten in the database file; the WAL is checkpointed after an erase | Operator backups. The privacy notice template tells operators to keep backups no longer than 30 days, so erased data leaves backups within 30 days |
| The computer | Daily totals, extra time, the consent record, the link and device token; the computer's name becomes "Khoj OS computer" | The guardian PIN, home or school, language and the current rules, so the computer stays set up and protected. The browser's own history is cleared in the browser (its owner should add this to the same control). |
