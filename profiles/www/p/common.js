// Family profiles: strings, avatars and API helpers shared by the picker, the Parent corner and the manager.
import { addStrings, t, esc, getLang, formatTime, formatDuration } from '/shared/khoj-os.js';

export const API = '/api/profiles/v1';

addStrings({
  en: {
    'kp.who': 'Who is using the computer?',
    'kp.turn.now': "It's {name}'s turn until {time}.",
    'kp.turn.next': 'Next: {name} at {time}',
    'kp.left': '{t} left today',
    'kp.nolimit': 'No time limit today',
    'kp.over': 'Time is over for today',
    'kp.hours': 'Opens at {time}',
    'kp.hours.closed': 'Not now',
    'kp.notturn': "{name}'s turn now",
    'kp.device': 'Computer time is over',
    'kp.using': 'Using now',
    'kp.student': 'Student',
    'kp.unnamed': 'Student',
    'kp.parent': 'Parent corner',
    'kp.parent.sub': 'For parents and family',
    'kp.manage': 'Add or change profiles',
    'kp.notice.daily_limit': "{name}'s time is over for today.",
    'kp.notice.run_hours': "{name}'s computer hours are over.",
    'kp.notice.turn': "{name}'s turn is over. Now it's {next}'s turn.",
    'kp.notice.turn2': "{name}'s turn is over.",
    'kp.notice.switched': '{name} has switched off.',
    'kp.notice.removed': "{name}'s profile was removed.",
    'kp.pin.title': 'Hi {name}! Type your PIN.',
    'kp.pin.parent': 'Parent corner: type your PIN or the guardian PIN.',
    'kp.pin.wrong': 'That PIN is not right. {n} tries left.',
    'kp.pin.wrong0': 'That PIN is not right.',
    'kp.pin.wait': 'Too many tries. Try again in {s} seconds.',
    'kp.pin.ok': 'Open',
    'kp.pin.clear': 'Clear',
    'kp.pin.back': 'Delete one digit',
    'kp.cancel': 'Cancel',
    'kp.opening': 'Opening {name}\u2019s computer\u2026',
    'kp.err.not_allowed': '{name} cannot use the computer now.',
    'kp.err.generic': 'Something went wrong. Try again.',
    'kp.err.unavailable': 'The profiles service is not answering. Wait a moment and try again.',
    'kp.err.state': 'The profiles file is damaged. A guardian can repair it from the admin console.',
    'kp.switch': 'Switch profile',
    'kp.switch.title': 'Switch to another profile?',
    'kp.switch.body': 'Your work is saved in your profile. The profile picker will open.',
    'kp.switch.go': 'Switch profile',
    'kp.switch.cancel': 'Stay here',
    'kp.lang': 'हिन्दी',
    'kp.lang.label': 'Show in Hindi',
    // Parent corner
    'pc.title': 'Parent corner',
    'pc.hello': 'Namaste, {name}',
    'pc.search': 'Search the web',
    'pc.search.go': 'Search',
    'pc.search.hint': 'Search results are SafeSearch filtered.',
    'pc.say': 'Read aloud',
    'pc.web': 'The web',
    'pc.web.body': 'Open websites. Results are safe-filtered.',
    'pc.schemes': 'Government schemes',
    'pc.schemes.body': 'Official portals for schemes, documents and jobs.',
    'pc.letters': 'Learn letters',
    'pc.letters.body': 'Hindi and English letters and numbers, with sound.',
    'pc.resume': 'Make a resume',
    'pc.resume.body': 'Fill in your details and print a neat resume.',
    'pc.books': "Children's books",
    'pc.books.body': 'The NCERT books your children read.',
    'pc.kids': "Children's time today",
    'pc.kids.used': '{used} used',
    'pc.kids.usedLeft': '{used} used, {left} left',
    'pc.kids.none': 'No child profiles yet.',
    'pc.home': 'Parent corner',
    'pc.back': 'Back to Parent corner',
    'pc.backHint': 'To come back from a website, press Alt and the left arrow key together.',
    // Schemes
    'sc.title': 'Government schemes',
    'sc.lede': 'Only official government portals are listed. Never pay anyone to apply for a scheme.',
    'sc.find': 'Find schemes for your family',
    'sc.money': 'Money, farming and work',
    'sc.health': 'Health',
    'sc.docs': 'Documents and services',
    'sc.study': "Children's studies",
    'sc.jobs': 'Jobs and skills',
    'sc.home': 'Housing and food',
    // Letters
    'lt.title': 'Learn letters',
    'lt.lede': 'Tap a letter to see a word and hear it.',
    'lt.hindi': 'Hindi vowels',
    'lt.hindiC': 'Hindi consonants',
    'lt.english': 'English letters',
    'lt.numbers': 'Numbers',
    'lt.more': 'More learning: ULLAS, the government adult literacy programme',
    'lt.listen': 'Listen',
    // Resume
    'rs.title': 'Make a resume',
    'rs.lede': 'What you type stays on this computer, in your profile.',
    'rs.name': 'Full name',
    'rs.phone': 'Phone number',
    'rs.email': 'Email (if you have one)',
    'rs.place': 'Village or town, district',
    'rs.goal': 'Work you are looking for',
    'rs.skills': 'Skills (one per line)',
    'rs.work': 'Work experience (one job per line)',
    'rs.edu': 'Education (one per line)',
    'rs.langs': 'Languages you know',
    'rs.print': 'Print or save as PDF',
    'rs.clear': 'Clear all',
    'rs.clear.ask': 'Clear everything you typed?',
    'rs.h.goal': 'Looking for',
    'rs.h.skills': 'Skills',
    'rs.h.work': 'Work experience',
    'rs.h.edu': 'Education',
    'rs.h.langs': 'Languages',
    'rs.empty': 'Your resume appears here as you type.',
    'rs.lang': 'Resume headings in',
    // Manager
    'm.title': 'Family profiles',
    'm.lock': 'Type the guardian PIN to add or change profiles.',
    'm.pin': 'Guardian PIN',
    'm.unlock': 'Unlock',
    'm.checking': 'Checking\u2026',
    'm.profiles': 'Profiles',
    'm.add': 'Add a profile',
    'm.edit': 'Change',
    'm.remove': 'Remove',
    'm.remove.ask': 'Remove {name}\u2019s profile?',
    'm.remove.body': 'They will not be able to sign in. Their files are kept on the computer, and a guardian can ask for them.',
    'm.extend': '+30 min today',
    'm.extended': '{name} has 30 more minutes today.',
    'm.kind.student': 'Child',
    'm.kind.parent': 'Adult (Parent corner)',
    'm.meta.limit': '{used} used of {limit} today',
    'm.meta.nolimit': '{used} used today, no limit',
    'm.meta.parent': 'Adult, no limits, SafeSearch on',
    'm.meta.pin': 'PIN set',
    'm.meta.dash': 'Set on the dashboard',
    'm.f.name': 'Name',
    'm.f.who': 'Who is it for?',
    'm.f.avatar': 'Picture',
    'm.f.pin': '4-digit PIN (optional)',
    'm.f.session': 'Opens in',
    'm.session.auto': 'Automatic (children: the desktop; Parent corner: full screen)',
    'm.session.desktop': 'The desktop, with windows',
    'm.session.kiosk': 'Full screen, one app at a time',
    'm.f.pin.hint': 'Keeps brothers and sisters out of each other\u2019s profile. Leave empty for none.',
    'm.f.pin.keep': 'Leave empty to keep the current PIN.',
    'm.f.pin.clear': 'Remove the PIN',
    'm.f.parentpin': 'Own 4-digit PIN (optional)',
    'm.f.parentpin.hint': 'The guardian PIN always opens the Parent corner too.',
    'm.f.limit': 'Daily computer time',
    'm.f.limit.device': 'Same as the computer',
    'm.f.limit.none': 'No limit',
    'm.f.hours': 'When can they use it?',
    'm.f.hours.device': 'Same hours as the computer',
    'm.f.hours.own': 'Their own hours',
    'm.f.hours.add': 'Add hours',
    'm.f.hours.from': 'From',
    'm.f.hours.to': 'To',
    'm.f.hours.remove': 'Remove these hours',
    'm.f.apps': 'Apps they can use',
    'm.f.apps.device': 'Same apps as the computer',
    'm.save': 'Save profile',
    'm.saved': 'Saved.',
    'm.cancel': 'Cancel',
    'm.done': 'Done',
    'm.toPicker': 'Go to the profile picker',
    'm.lockAgain': 'Lock',
    'm.rota': 'Turns (fair share)',
    'm.rota.lede': 'Give each child the same time in the evening. The order changes every day, so nobody always goes first.',
    'm.rota.from': 'Evening from',
    'm.rota.to': 'to',
    'm.rota.kids': 'Children taking turns',
    'm.rota.days': 'Days',
    'm.rota.strict': 'Only the child whose turn it is can use the computer',
    'm.rota.split': 'Split fairly',
    'm.rota.clear': 'Stop turns',
    'm.rota.each': 'Each child gets {m} minutes.',
    'm.rota.today': 'Today',
    'm.rota.none': 'No turns set.',
    'm.rota.needTwo': 'Choose at least two children.',
    'm.err.bad_profile': 'Check {field}: {reason}.',
    'm.err.too_many_profiles': 'A computer can have at most 8 profiles.',
    'm.err.user_failed': 'The computer could not make the profile. Try again.',
    'm.err.linked': 'This is set on the family dashboard.',
    'm.err.extend_limit': 'No more extra time can be added today.',
    'm.err.window': 'The evening window is too short for that many children.',
    'm.err.overlap': 'Two turns are at the same time.',
    'day.mon': 'Mon', 'day.tue': 'Tue', 'day.wed': 'Wed', 'day.thu': 'Thu', 'day.fri': 'Fri', 'day.sat': 'Sat', 'day.sun': 'Sun',
    'app.khoj-books': 'Books', 'app.khoj-tutor': 'Ask (tutor)', 'app.khoj-coding': 'Coding', 'app.khoj-wiki': 'Wikipedia', 'app.khoj-lifeskills': 'Life skills',
    'av.kite': 'Kite', 'av.lotus': 'Lotus', 'av.star': 'Star', 'av.sun': 'Sun', 'av.moon': 'Moon', 'av.leaf': 'Leaf',
    'av.peacock': 'Peacock feather', 'av.drum': 'Drum', 'av.mango': 'Mango', 'av.boat': 'Boat',
  },
  hi: {
    'kp.who': 'कंप्यूटर कौन चला रहा है?',
    'kp.turn.now': 'अभी {name} की बारी है, {time} तक।',
    'kp.turn.next': 'अगली बारी: {name}, {time} पर',
    'kp.left': 'आज {t} बाकी',
    'kp.nolimit': 'आज समय की कोई सीमा नहीं',
    'kp.over': 'आज का समय खत्म',
    'kp.hours': '{time} पर खुलेगा',
    'kp.hours.closed': 'अभी नहीं',
    'kp.notturn': 'अभी {name} की बारी',
    'kp.device': 'कंप्यूटर का समय खत्म',
    'kp.using': 'अभी चल रहा है',
    'kp.student': 'विद्यार्थी',
    'kp.unnamed': 'विद्यार्थी',
    'kp.parent': 'अभिभावक कोना',
    'kp.parent.sub': 'माता-पिता और परिवार के लिए',
    'kp.manage': 'प्रोफ़ाइल जोड़ें या बदलें',
    'kp.notice.daily_limit': '{name} का आज का समय खत्म हो गया।',
    'kp.notice.run_hours': '{name} के कंप्यूटर के घंटे खत्म हो गए।',
    'kp.notice.turn': '{name} की बारी खत्म। अब {next} की बारी है।',
    'kp.notice.turn2': '{name} की बारी खत्म।',
    'kp.notice.switched': '{name} ने प्रोफ़ाइल बंद की।',
    'kp.notice.removed': '{name} की प्रोफ़ाइल हटा दी गई।',
    'kp.pin.title': 'नमस्ते {name}! अपना पिन लिखो।',
    'kp.pin.parent': 'अभिभावक कोना: अपना पिन या अभिभावक पिन लिखें।',
    'kp.pin.wrong': 'पिन सही नहीं है। {n} कोशिशें बाकी।',
    'kp.pin.wrong0': 'पिन सही नहीं है।',
    'kp.pin.wait': 'बहुत कोशिशें हो गईं। {s} सेकंड बाद फिर कोशिश करें।',
    'kp.pin.ok': 'खोलें',
    'kp.pin.clear': 'मिटाएँ',
    'kp.pin.back': 'एक अंक मिटाएँ',
    'kp.cancel': 'रद्द करें',
    'kp.opening': '{name} का कंप्यूटर खुल रहा है\u2026',
    'kp.err.not_allowed': '{name} अभी कंप्यूटर नहीं चला सकते।',
    'kp.err.generic': 'कुछ गड़बड़ हुई। फिर कोशिश करें।',
    'kp.err.unavailable': 'प्रोफ़ाइल सेवा जवाब नहीं दे रही। थोड़ा रुककर फिर कोशिश करें।',
    'kp.err.state': 'प्रोफ़ाइल की फ़ाइल खराब है। अभिभावक इसे एडमिन कंसोल से ठीक कर सकते हैं।',
    'kp.switch': 'प्रोफ़ाइल बदलें',
    'kp.switch.title': 'दूसरी प्रोफ़ाइल पर जाएँ?',
    'kp.switch.body': 'आपका काम आपकी प्रोफ़ाइल में सहेजा रहेगा। प्रोफ़ाइल चुनने की स्क्रीन खुलेगी।',
    'kp.switch.go': 'प्रोफ़ाइल बदलें',
    'kp.switch.cancel': 'यहीं रहें',
    'kp.lang': 'English',
    'kp.lang.label': 'Show in English',
    'pc.title': 'अभिभावक कोना',
    'pc.hello': 'नमस्ते, {name}',
    'pc.search': 'इंटरनेट पर खोजें',
    'pc.search.go': 'खोजें',
    'pc.search.hint': 'खोज के नतीजे सुरक्षित (SafeSearch) छाने जाते हैं।',
    'pc.say': 'सुनें',
    'pc.web': 'इंटरनेट',
    'pc.web.body': 'वेबसाइटें खोलें। नतीजे सुरक्षित छाने जाते हैं।',
    'pc.schemes': 'सरकारी योजनाएँ',
    'pc.schemes.body': 'योजनाओं, दस्तावेज़ों और नौकरियों के सरकारी पोर्टल।',
    'pc.letters': 'अक्षर सीखें',
    'pc.letters.body': 'हिंदी और अंग्रेज़ी के अक्षर और गिनती, आवाज़ के साथ।',
    'pc.resume': 'बायोडाटा बनाएँ',
    'pc.resume.body': 'अपनी जानकारी भरें और साफ़ बायोडाटा छापें।',
    'pc.books': 'बच्चों की किताबें',
    'pc.books.body': 'आपके बच्चे जो NCERT किताबें पढ़ते हैं।',
    'pc.kids': 'बच्चों का आज का समय',
    'pc.kids.used': '{used} चला',
    'pc.kids.usedLeft': '{used} चला, {left} बाकी',
    'pc.kids.none': 'अभी बच्चों की कोई प्रोफ़ाइल नहीं।',
    'pc.home': 'अभिभावक कोना',
    'pc.back': 'अभिभावक कोने पर वापस',
    'pc.backHint': 'किसी वेबसाइट से वापस आने के लिए Alt और बायाँ तीर एक साथ दबाएँ।',
    'sc.title': 'सरकारी योजनाएँ',
    'sc.lede': 'यहाँ सिर्फ़ सरकारी पोर्टल हैं। किसी योजना के लिए आवेदन करने के पैसे किसी को न दें।',
    'sc.find': 'अपने परिवार के लिए योजनाएँ खोजें',
    'sc.money': 'पैसा, खेती और काम',
    'sc.health': 'स्वास्थ्य',
    'sc.docs': 'दस्तावेज़ और सेवाएँ',
    'sc.study': 'बच्चों की पढ़ाई',
    'sc.jobs': 'नौकरी और हुनर',
    'sc.home': 'घर और राशन',
    'lt.title': 'अक्षर सीखें',
    'lt.lede': 'किसी अक्षर को छुएँ, उसका शब्द देखें और सुनें।',
    'lt.hindi': 'हिंदी स्वर',
    'lt.hindiC': 'हिंदी व्यंजन',
    'lt.english': 'अंग्रेज़ी अक्षर',
    'lt.numbers': 'गिनती',
    'lt.more': 'और सीखें: उल्लास (ULLAS), सरकार का प्रौढ़ साक्षरता कार्यक्रम',
    'lt.listen': 'सुनें',
    'rs.title': 'बायोडाटा बनाएँ',
    'rs.lede': 'आप जो लिखेंगे वह इसी कंप्यूटर पर, आपकी प्रोफ़ाइल में रहेगा।',
    'rs.name': 'पूरा नाम',
    'rs.phone': 'फ़ोन नंबर',
    'rs.email': 'ईमेल (अगर है)',
    'rs.place': 'गाँव या शहर, ज़िला',
    'rs.goal': 'आप कौन-सा काम ढूँढ रहे हैं',
    'rs.skills': 'हुनर (हर लाइन में एक)',
    'rs.work': 'काम का अनुभव (हर लाइन में एक काम)',
    'rs.edu': 'पढ़ाई (हर लाइन में एक)',
    'rs.langs': 'आपको आने वाली भाषाएँ',
    'rs.print': 'छापें या PDF सहेजें',
    'rs.clear': 'सब मिटाएँ',
    'rs.clear.ask': 'आपने जो लिखा, सब मिटा दें?',
    'rs.h.goal': 'काम की तलाश',
    'rs.h.skills': 'हुनर',
    'rs.h.work': 'काम का अनुभव',
    'rs.h.edu': 'पढ़ाई',
    'rs.h.langs': 'भाषाएँ',
    'rs.empty': 'लिखते ही आपका बायोडाटा यहाँ दिखेगा।',
    'rs.lang': 'बायोडाटा के शीर्षक',
    'm.title': 'परिवार की प्रोफ़ाइलें',
    'm.lock': 'प्रोफ़ाइल जोड़ने या बदलने के लिए अभिभावक पिन लिखें।',
    'm.pin': 'अभिभावक पिन',
    'm.unlock': 'खोलें',
    'm.checking': 'जाँच हो रही है\u2026',
    'm.profiles': 'प्रोफ़ाइलें',
    'm.add': 'प्रोफ़ाइल जोड़ें',
    'm.edit': 'बदलें',
    'm.remove': 'हटाएँ',
    'm.remove.ask': '{name} की प्रोफ़ाइल हटाएँ?',
    'm.remove.body': 'वे साइन इन नहीं कर पाएँगे। उनकी फ़ाइलें कंप्यूटर पर रहेंगी, अभिभावक उन्हें माँग सकते हैं।',
    'm.extend': 'आज +30 मिनट',
    'm.extended': '{name} को आज 30 मिनट और मिले।',
    'm.kind.student': 'बच्चा',
    'm.kind.parent': 'बड़े (अभिभावक कोना)',
    'm.meta.limit': 'आज {limit} में से {used} चला',
    'm.meta.nolimit': 'आज {used} चला, कोई सीमा नहीं',
    'm.meta.parent': 'बड़े, कोई सीमा नहीं, SafeSearch चालू',
    'm.meta.pin': 'पिन लगा है',
    'm.meta.dash': 'डैशबोर्ड से तय',
    'm.f.name': 'नाम',
    'm.f.who': 'यह किसके लिए है?',
    'm.f.avatar': 'चित्र',
    'm.f.pin': '4 अंकों का पिन (चाहें तो)',
    'm.f.session': 'कहाँ खुले',
    'm.session.auto': 'अपने आप (बच्चे: डेस्कटॉप; अभिभावक कोना: पूरी स्क्रीन)',
    'm.session.desktop': 'डेस्कटॉप, खिड़कियों के साथ',
    'm.session.kiosk': 'पूरी स्क्रीन, एक बार में एक ऐप',
    'm.f.pin.hint': 'भाई-बहन एक-दूसरे की प्रोफ़ाइल न खोलें। न चाहें तो खाली छोड़ें।',
    'm.f.pin.keep': 'अभी वाला पिन रखने के लिए खाली छोड़ें।',
    'm.f.pin.clear': 'पिन हटाएँ',
    'm.f.parentpin': 'अपना 4 अंकों का पिन (चाहें तो)',
    'm.f.parentpin.hint': 'अभिभावक पिन से भी अभिभावक कोना खुलता है।',
    'm.f.limit': 'रोज़ कंप्यूटर का समय',
    'm.f.limit.device': 'कंप्यूटर जितना',
    'm.f.limit.none': 'कोई सीमा नहीं',
    'm.f.hours': 'कब चला सकते हैं?',
    'm.f.hours.device': 'कंप्यूटर वाले घंटे',
    'm.f.hours.own': 'उनके अपने घंटे',
    'm.f.hours.add': 'घंटे जोड़ें',
    'm.f.hours.from': 'से',
    'm.f.hours.to': 'तक',
    'm.f.hours.remove': 'ये घंटे हटाएँ',
    'm.f.apps': 'वे कौन-से ऐप चला सकते हैं',
    'm.f.apps.device': 'कंप्यूटर वाले ऐप',
    'm.save': 'प्रोफ़ाइल सहेजें',
    'm.saved': 'सहेज लिया।',
    'm.cancel': 'रद्द करें',
    'm.done': 'हो गया',
    'm.toPicker': 'प्रोफ़ाइल चुनने की स्क्रीन पर जाएँ',
    'm.lockAgain': 'बंद करें',
    'm.rota': 'बारी (बराबर समय)',
    'm.rota.lede': 'शाम को हर बच्चे को बराबर समय दें। क्रम हर दिन बदलता है, ताकि कोई हमेशा पहले न जाए।',
    'm.rota.from': 'शाम',
    'm.rota.to': 'से',
    'm.rota.kids': 'बारी लेने वाले बच्चे',
    'm.rota.days': 'दिन',
    'm.rota.strict': 'सिर्फ़ जिसकी बारी हो, वही कंप्यूटर चला सके',
    'm.rota.split': 'बराबर बाँटें',
    'm.rota.clear': 'बारी बंद करें',
    'm.rota.each': 'हर बच्चे को {m} मिनट मिलेंगे।',
    'm.rota.today': 'आज',
    'm.rota.none': 'कोई बारी तय नहीं।',
    'm.rota.needTwo': 'कम से कम दो बच्चे चुनें।',
    'm.err.bad_profile': '{field} जाँचें: {reason}।',
    'm.err.too_many_profiles': 'एक कंप्यूटर पर ज़्यादा से ज़्यादा 8 प्रोफ़ाइलें हो सकती हैं।',
    'm.err.user_failed': 'कंप्यूटर प्रोफ़ाइल नहीं बना पाया। फिर कोशिश करें।',
    'm.err.linked': 'यह परिवार के डैशबोर्ड से तय होता है।',
    'm.err.extend_limit': 'आज और समय नहीं जोड़ा जा सकता।',
    'm.err.window': 'इतने बच्चों के लिए शाम का समय बहुत कम है।',
    'm.err.overlap': 'दो बारियाँ एक ही समय पर हैं।',
    'day.mon': 'सोम', 'day.tue': 'मंगल', 'day.wed': 'बुध', 'day.thu': 'गुरु', 'day.fri': 'शुक्र', 'day.sat': 'शनि', 'day.sun': 'रवि',
    'app.khoj-books': 'किताबें', 'app.khoj-tutor': 'पूछें (ट्यूटर)', 'app.khoj-coding': 'कोडिंग', 'app.khoj-wiki': 'विकिपीडिया', 'app.khoj-lifeskills': 'जीवन कौशल',
    'av.kite': 'पतंग', 'av.lotus': 'कमल', 'av.star': 'तारा', 'av.sun': 'सूरज', 'av.moon': 'चाँद', 'av.leaf': 'पत्ता',
    'av.peacock': 'मोरपंख', 'av.drum': 'ढोलक', 'av.mango': 'आम', 'av.boat': 'नाव',
  },
});

export const DAYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];
export const APPS = ['khoj-books', 'khoj-tutor', 'khoj-coding', 'khoj-wiki', 'khoj-lifeskills'];

/** JSON request to the profiles API. Resolves { ok, status, data }; never throws. */
export async function call(path, { method = 'GET', body, timeout = 40000 } = {}) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const res = await fetch(API + path, {
      method, signal: ctl.signal, cache: 'no-store',
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
    const data = res.status === 204 ? {} : await res.json().catch(() => ({}));
    return { ok: res.ok, status: res.status, data };
  } catch {
    return { ok: false, status: 0, data: { error: 'unavailable' } };
  } finally { clearTimeout(timer); }
}

export function displayName(p) {
  return p.name || (p.kind === 'parent' ? t('kp.parent') : t('kp.unnamed'));
}

export function avatar(name, label = '') {
  const a = /^[a-z]+$/.test(name || '') ? name : 'kite';
  const aria = label ? `role="img" aria-label="${esc(label)}"` : 'aria-hidden="true"';
  return `<span class="kp-av" data-av="${a}" ${aria}><svg aria-hidden="true" focusable="false"><use href="/p/avatars.svg#${a}"></use></svg></span>`;
}

export function picon(name, cls = '') {
  return `<svg class="k-icon ${cls}" aria-hidden="true" focusable="false"><use href="/p/avatars.svg#${name}"></use></svg>`;
}

export function hm(iso) { return formatTime(new Date(iso)); }
export { formatDuration };

/** A short status line for a profile on the picker. */
export function statusLine(p, byId) {
  if (p.kind === 'parent') return t('kp.parent.sub');
  if (p.active) return t('kp.using');
  if (!p.now_allowed) {
    switch (p.blocked_reason) {
      case 'daily_limit': return t('kp.over');
      case 'run_hours': return p.next_change ? t('kp.hours', { time: hm(p.next_change) }) : t('kp.hours.closed');
      case 'turn': return '';
      case 'device': return t('kp.device');
      default: return t('kp.hours.closed');
    }
  }
  if (p.time_left_minutes == null) return t('kp.nolimit');
  return t('kp.left', { t: formatDuration(p.time_left_minutes) });
}

/** Read text aloud. Uses khoj-tts (Piper voices on this computer, through /api/tts/), else the browser's own voices. */
let ttsStatus = null;
let audio = null;
async function tts() {
  if (ttsStatus) return ttsStatus;
  try {
    const r = await fetch('/api/tts/v1/status', { cache: 'no-store' });
    ttsStatus = r.ok ? await r.json() : { languages: [] };
  } catch { ttsStatus = { languages: [] }; }
  return ttsStatus;
}
function browserVoice(lang) {
  if (!('speechSynthesis' in window)) return null;
  const want = lang === 'hi' ? 'hi' : 'en';
  const voices = speechSynthesis.getVoices();
  return voices.find(x => x.lang?.toLowerCase().startsWith(want + '-in')) || voices.find(x => x.lang?.toLowerCase().startsWith(want)) || null;
}
export async function speak(text, lang = getLang()) {
  const st = await tts();
  if (st.languages?.includes(lang)) {
    try {
      const r = await fetch('/api/tts/v1/speak', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ text, lang, rate: 0.9 }) });
      if (r.ok) {
        audio?.pause();
        audio = new Audio(URL.createObjectURL(await r.blob()));
        audio.addEventListener('ended', () => URL.revokeObjectURL(audio.src), { once: true });
        await audio.play();
        return true;
      }
    } catch { /* fall back to the browser's voices */ }
  }
  const v = browserVoice(lang);
  if (!v) return false;
  speechSynthesis.cancel();
  const u = new SpeechSynthesisUtterance(text);
  u.voice = v; u.lang = v.lang; u.rate = 0.9;
  speechSynthesis.speak(u);
  return true;
}
/** Resolves true when the computer can read aloud in the language (khoj-tts, or a browser voice). */
export async function hasVoice(lang = getLang()) {
  const st = await tts();
  if (st.languages?.includes(lang)) return true;
  if (!('speechSynthesis' in window)) return false;
  if (browserVoice(lang)) return true;
  return new Promise(res => {
    const done = () => res(!!browserVoice(lang));
    speechSynthesis.addEventListener('voiceschanged', done, { once: true });
    setTimeout(done, 1500);
  });
}

/** A language toggle button (English <-> Hindi). */
export function wireLang(btn, setLang, onLang) {
  const paint = () => { btn.textContent = t('kp.lang'); btn.setAttribute('aria-label', t('kp.lang.label')); btn.lang = getLang() === 'en' ? 'hi' : 'en'; };
  btn.addEventListener('click', () => setLang(getLang() === 'en' ? 'hi' : 'en'));
  onLang(paint); paint();
}
