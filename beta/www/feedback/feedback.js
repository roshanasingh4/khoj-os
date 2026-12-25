// Send feedback: four steps (what, words, picture, check and send). Nothing leaves the computer until the person
// has seen the whole report on the last step and pressed Send; Save to a USB stick writes the same report as a file.
import { addStrings, t, applyI18n, api, esc, getLang, onLang, toast, icon } from '/shared/khoj-os.js';

const ICONS = '/img/beta-icons.svg';
const ic = (n, cls = '') => `<svg class="k-icon ${cls}" aria-hidden="true" focusable="false"><use href="${ICONS}#${n}"></use></svg>`;
const CATS = ['books', 'ask', 'wifi', 'sound', 'screen', 'slow', 'updates', 'rules', 'linking', 'typing', 'idea', 'other'];
const MAX_PX = 1600;           // pictures are made at most this wide or high before they are shown and sent
const MAX_BYTES = 2_500_000;   // then saved as JPEG if the PNG is bigger than this

addStrings({
  en: {
    'fb.title': 'Send feedback',
    'fb.lede': 'Tell the Khoj OS team what went wrong, or what would make the computer better. You will see everything before it is sent.',
    'fb.step1': 'What', 'fb.step2': 'Your words', 'fb.step3': 'Picture', 'fb.step4': 'Check and send',
    'fb.steps': 'Steps',
    'fb.who': 'Who is writing?',
    'fb.role.student': 'Student', 'fb.role.guardian': 'Parent or guardian', 'fb.role.teacher': 'Teacher',
    'fb.what': 'What is it about?',
    'cat.books': 'Books', 'cat.ask': 'Ask the tutor', 'cat.wifi': 'Wi-Fi and internet', 'cat.sound': 'Sound',
    'cat.screen': 'Screen', 'cat.slow': 'Slow or stuck', 'cat.updates': 'Updates', 'cat.rules': 'Time and rules',
    'cat.linking': 'Linking a phone', 'cat.typing': 'Typing in Hindi', 'cat.idea': 'An idea', 'cat.other': 'Something else',
    'fb.saved.link': 'Send a report saved on a USB stick',
    'fb.words': 'What happened?',
    'fb.words.idea': 'What is your idea?',
    'hint.books': 'Which class and book? What did you see on the screen?',
    'hint.ask': 'What did you ask? What did the tutor answer?',
    'hint.wifi': 'Does the Wi-Fi name show? Does a phone work on the same Wi-Fi?',
    'hint.sound': 'Is there no sound at all, or only in one app?',
    'hint.screen': 'What looks wrong: colours, size, flicker?',
    'hint.slow': 'What were you doing when it became slow or stopped?',
    'hint.updates': 'What did the update say? Did the computer restart?',
    'hint.rules': 'Which rule did not work as you set it?',
    'hint.linking': 'What happened after scanning the QR code?',
    'hint.typing': 'Which keys did you press, and what came out?',
    'hint.idea': 'What should the computer do?',
    'hint.other': 'Tell us in a few words.',
    'fb.words.note': 'Do not write names, phone numbers or passwords. Ctrl+Space types in Hindi.',
    'fb.often': 'How often?', 'often.once': 'Once', 'often.sometimes': 'Sometimes', 'often.always': 'Every time',
    'fb.shot': 'Add a picture of the screen',
    'fb.shot.optional': 'This is up to you. A picture helps us see the problem.',
    'fb.shot.how': 'Press Print Screen to take a picture of the screen. It is saved in your Pictures folder.',
    'fb.shot.choose': 'Choose a picture',
    'fb.shot.cover': 'Cover part of it', 'fb.shot.covering': 'Drag over anything private to cover it',
    'fb.shot.undo': 'Undo', 'fb.shot.remove': 'Remove picture',
    'fb.shot.consent': 'I have looked at this picture. It shows no faces, names, passwords or anything private, and I agree to send it.',
    'fb.shot.bad': 'This picture could not be opened. Choose a PNG or JPEG picture.',
    'fb.next': 'Next', 'fb.back': 'Back', 'fb.skip': 'Next, without a picture',
    'fb.check': 'Check what will be sent',
    'fb.check.lede': 'This is everything in the report. Nothing else is sent.',
    'fb.part.yours': 'From you', 'fb.part.computer': 'Added by this computer',
    'fb.nowords': 'Nothing written',
    'fb.attach': 'Attach a system report',
    'fb.attach.why': 'It helps the team find the cause. It has no names, addresses or what anyone did on the computer.',
    'fb.sys.version': 'Khoj OS version', 'fb.sys.channel': 'Update channel', 'fb.sys.update': 'Update state',
    'fb.sys.mode': 'Used at', 'fb.sys.linked': 'Linked to a dashboard', 'fb.sys.session': 'Screen',
    'fb.sys.uptime': 'On for', 'fb.sys.hardware': 'Hardware', 'fb.sys.failed': 'Services that stopped',
    'fb.sys.journal': 'Recent errors', 'fb.sys.none': 'None',
    'mode.home': 'Home', 'mode.school': 'School', 'yes': 'Yes', 'no': 'No',
    'session.kiosk': 'Full screen', 'session.desktop': 'Desktop',
    'ch.stable': 'Stable', 'ch.beta': 'Beta', 'ch.canary': 'Canary',
    'fb.journal.count': '{n} lines',
    'fb.hidden': 'To keep this private, the computer took out: {list}.',
    'fb.hidden.none': 'The computer checked this report for names, addresses and numbers and found none.',
    'hide.computer': 'computer name', 'hide.name': 'name', 'hide.wifi': 'Wi-Fi name', 'hide.email': 'email address',
    'hide.url': 'web address', 'hide.ip': 'network address', 'hide.mac': 'device address', 'hide.phone': 'phone number',
    'hide.id-number': 'ID number', 'hide.number': 'long number', 'hide.secret': 'password or code', 'hide.user': 'account name',
    'hide.profile': 'profile name', 'hide.uuid': 'id', 'hide.id': 'id', 'hide.dashboard': 'dashboard name',
    'hide.private': 'private word', 'hide.drive': 'USB drive name', 'hide.path': 'file name',
    'hide.dropped_line': 'browser and typing lines', 'hide.other': 'other',
    'fb.raw': 'Show it exactly as the computer sends it',
    'fb.raw.note': 'The picture is shortened here to its size; it is the picture above.',
    'fb.size': 'Report {id} · {kb} KB',
    'fb.send': 'Send', 'fb.sending': 'Sending…', 'fb.save': 'Save to a USB stick', 'fb.saving': 'Saving…',
    'fb.preparing': 'Making the report…',
    'fb.nosend': 'Sending from this computer is not set up yet. Save the report to a USB stick and give it to your teacher.',
    'fb.sent': 'Sent. Thank you.',
    'fb.sent.body': 'The Khoj OS team will read it. If you need to talk about it, give this number to your teacher or a Khoj volunteer.',
    'fb.sent.ref': 'Report number',
    'fb.sent.dup': 'This report was already sent before.',
    'fb.saved': 'Saved to the USB stick',
    'fb.saved.body': 'Give the stick to your teacher or a Khoj volunteer. They can send it from any computer with internet.',
    'fb.saved.name': 'File name',
    'fb.again': 'Send another', 'fb.home': 'Done',
    'fb.exam': 'Feedback is off during exams',
    'fb.exam.body': 'You can send it after the exam.',
    'err.offline': 'This computer is not online. Save the report to a USB stick instead.',
    'err.rate_limited': 'Too many reports were sent just now. Try again in an hour, or save it to a USB stick.',
    'err.not_configured': 'Sending is not set up. Save the report to a USB stick.',
    'err.receiver_error': 'The report could not be delivered. Try again later, or save it to a USB stick.',
    'err.exam_mode': 'Feedback is off during exams.',
    'err.not_prepared': 'The report was made too long ago. It has been made again: check it and send.',
    'err.rejected': 'The report was not accepted. Save it to a USB stick and give it to your teacher.',
    'err.generic': 'Something went wrong. Try again.',
    'err.screenshot_too_large': 'The picture is too big. Choose a smaller one.',
    'err.save': 'The file could not be saved. Check that the USB stick is in and has space.',
    'fb.file.title': 'Send a saved report',
    'fb.file.lede': 'Choose a report file from a USB stick. Its name starts with khoj-feedback-. You will see it before it is sent.',
    'fb.file.choose': 'Choose a report file',
    'fb.file.bad': 'This is not a Khoj OS feedback file, or it was changed after it was saved.',
    'fb.minutes': '{n} min', 'fb.hours': '{h} h {m} min',
    'fb.shot.warn': 'Check the picture has no names, faces or messages. Black them out.',
    'fb.where': 'Reports are kept by the Khoj OS team on GitHub, a service that stores them on computers outside India.',
    'fb.consent.title': 'A parent or teacher needs to say yes',
    'fb.consent.body': 'A parent or teacher needs to say yes before your words and picture are sent. Ask them to read this page and enter their PIN.',
    'fb.consent.words': 'A parent or teacher needs to say yes before your words are sent. Ask them to read this page and enter their PIN.',
    'fb.consent.pin.guardian': 'Guardian PIN', 'fb.consent.pin.admin': 'School admin PIN',
    'fb.consent.basics': 'Send only what it is about and the system report',
    'fb.basics.note': 'Your words and picture are left out. Only what it is about and the system report will be sent.',
    'fb.basics.back': 'Put my words and picture back',
    'err.consent_required': 'A parent or teacher needs to enter their PIN first.',
    'err.pin_wrong': 'That PIN is not right.', 'err.pin_wrong_left': 'That PIN is not right. {n} tries left.',
    'err.pin_locked': 'Too many wrong PINs. Try again in {n} minutes.',
    'err.policyd_unavailable': 'The settings service is not answering. Restart the computer and try again.',
    'hw.sys_vendor': 'Maker', 'hw.product_name': 'Model', 'hw.product': 'Model', 'hw.cpu': 'Processor',
    'hw.cores': 'Processor cores', 'hw.avx2': 'AVX2 (for the tutor)', 'hw.ram_gb': 'Memory', 'hw.disk_gb': 'Disk',
    'hw.disk_free_gb': 'Disk free', 'hw.firmware': 'Start-up mode', 'hw.secure_boot': 'Secure Boot',
    'hw.graphics': 'Graphics', 'hw.wifi': 'Wi-Fi', 'hw.sound': 'Sound', 'hw.sound_cards': 'Sound cards', 'hw.battery': 'Battery',
  },
  hi: {
    'fb.title': 'फ़ीडबैक भेजें',
    'fb.lede': 'Khoj OS टीम को बताइए कि क्या गड़बड़ हुई, या कंप्यूटर को और अच्छा कैसे बनाया जाए। भेजने से पहले आप सब कुछ देख पाएँगे।',
    'fb.step1': 'किस बारे में', 'fb.step2': 'आपकी बात', 'fb.step3': 'तस्वीर', 'fb.step4': 'देखें और भेजें',
    'fb.steps': 'चरण',
    'fb.who': 'कौन लिख रहा है?',
    'fb.role.student': 'विद्यार्थी', 'fb.role.guardian': 'माता-पिता या अभिभावक', 'fb.role.teacher': 'शिक्षक',
    'fb.what': 'यह किस बारे में है?',
    'cat.books': 'किताबें', 'cat.ask': 'ट्यूटर से पूछें', 'cat.wifi': 'वाई-फ़ाई और इंटरनेट', 'cat.sound': 'आवाज़',
    'cat.screen': 'स्क्रीन', 'cat.slow': 'धीमा या अटका हुआ', 'cat.updates': 'अपडेट', 'cat.rules': 'समय और नियम',
    'cat.linking': 'फ़ोन से जोड़ना', 'cat.typing': 'हिंदी में टाइपिंग', 'cat.idea': 'एक सुझाव', 'cat.other': 'कुछ और',
    'fb.saved.link': 'USB स्टिक पर सेव की गई रिपोर्ट भेजें',
    'fb.words': 'क्या हुआ?',
    'fb.words.idea': 'आपका सुझाव क्या है?',
    'hint.books': 'कौन-सी कक्षा और कौन-सी किताब? स्क्रीन पर क्या दिखा?',
    'hint.ask': 'आपने क्या पूछा? ट्यूटर ने क्या जवाब दिया?',
    'hint.wifi': 'क्या वाई-फ़ाई का नाम दिखता है? क्या उसी वाई-फ़ाई पर फ़ोन चलता है?',
    'hint.sound': 'आवाज़ बिलकुल नहीं आती, या सिर्फ़ एक ऐप में नहीं आती?',
    'hint.screen': 'क्या ठीक नहीं दिखता: रंग, आकार, या स्क्रीन का झिलमिलाना?',
    'hint.slow': 'जब कंप्यूटर धीमा हुआ या रुक गया, तब आप क्या कर रहे थे?',
    'hint.updates': 'अपडेट ने क्या लिखा? क्या कंप्यूटर दोबारा चालू हुआ?',
    'hint.rules': 'कौन-सा नियम आपकी सेटिंग के हिसाब से नहीं चला?',
    'hint.linking': 'QR कोड स्कैन करने के बाद क्या हुआ?',
    'hint.typing': 'आपने कौन-सी कुंजियाँ दबाईं, और क्या लिखा गया?',
    'hint.idea': 'कंप्यूटर को क्या करना चाहिए?',
    'hint.other': 'कुछ शब्दों में बताइए।',
    'fb.words.note': 'नाम, फ़ोन नंबर या पासवर्ड न लिखें। Ctrl+Space दबाकर हिंदी में लिखें।',
    'fb.often': 'कितनी बार?', 'often.once': 'एक बार', 'often.sometimes': 'कभी-कभी', 'often.always': 'हर बार',
    'fb.shot': 'स्क्रीन की तस्वीर जोड़ें',
    'fb.shot.optional': 'यह आपकी मर्ज़ी है। तस्वीर से हमें समस्या समझने में मदद मिलती है।',
    'fb.shot.how': 'स्क्रीन की तस्वीर लेने के लिए Print Screen दबाएँ। वह आपके Pictures फ़ोल्डर में सेव हो जाती है।',
    'fb.shot.choose': 'तस्वीर चुनें',
    'fb.shot.cover': 'कुछ हिस्सा ढकें', 'fb.shot.covering': 'जो निजी हो, उस पर खींचकर उसे ढक दें',
    'fb.shot.undo': 'वापस लें', 'fb.shot.remove': 'तस्वीर हटाएँ',
    'fb.shot.consent': 'मैंने यह तस्वीर देख ली है। इसमें कोई चेहरा, नाम, पासवर्ड या निजी चीज़ नहीं है, और मैं इसे भेजने के लिए सहमत हूँ।',
    'fb.shot.bad': 'यह तस्वीर खुल नहीं पाई। PNG या JPEG तस्वीर चुनें।',
    'fb.next': 'आगे', 'fb.back': 'पीछे', 'fb.skip': 'बिना तस्वीर के आगे',
    'fb.check': 'देखें कि क्या भेजा जाएगा',
    'fb.check.lede': 'रिपोर्ट में बस इतना ही है। इसके अलावा कुछ नहीं भेजा जाता।',
    'fb.part.yours': 'आपकी ओर से', 'fb.part.computer': 'यह कंप्यूटर जोड़ता है',
    'fb.nowords': 'कुछ नहीं लिखा',
    'fb.attach': 'सिस्टम रिपोर्ट जोड़ें',
    'fb.attach.why': 'इससे टीम को कारण ढूँढने में मदद मिलती है। इसमें कोई नाम, पता, या कंप्यूटर पर किसने क्या किया, यह नहीं होता।',
    'fb.sys.version': 'Khoj OS संस्करण', 'fb.sys.channel': 'अपडेट चैनल', 'fb.sys.update': 'अपडेट की स्थिति',
    'fb.sys.mode': 'कहाँ इस्तेमाल होता है', 'fb.sys.linked': 'डैशबोर्ड से जुड़ा है', 'fb.sys.session': 'स्क्रीन',
    'fb.sys.uptime': 'कब से चालू है', 'fb.sys.hardware': 'हार्डवेयर', 'fb.sys.failed': 'जो सेवाएँ रुक गईं',
    'fb.sys.journal': 'हाल की गड़बड़ियाँ', 'fb.sys.none': 'कोई नहीं',
    'mode.home': 'घर', 'mode.school': 'स्कूल', 'yes': 'हाँ', 'no': 'नहीं',
    'session.kiosk': 'पूरी स्क्रीन', 'session.desktop': 'डेस्कटॉप',
    'ch.stable': 'स्थिर (Stable)', 'ch.beta': 'बीटा (Beta)', 'ch.canary': 'कैनरी (Canary)',
    'fb.journal.count': '{n} पंक्तियाँ',
    'fb.hidden': 'इसे निजी रखने के लिए कंप्यूटर ने ये हटा दिए: {list}।',
    'fb.hidden.none': 'कंप्यूटर ने इस रिपोर्ट में नाम, पते और नंबर खोजे, कुछ नहीं मिला।',
    'hide.computer': 'कंप्यूटर का नाम', 'hide.name': 'नाम', 'hide.wifi': 'वाई-फ़ाई का नाम', 'hide.email': 'ईमेल पता',
    'hide.url': 'वेब पता', 'hide.ip': 'नेटवर्क पता', 'hide.mac': 'डिवाइस पता', 'hide.phone': 'फ़ोन नंबर',
    'hide.id-number': 'पहचान नंबर', 'hide.number': 'लंबा नंबर', 'hide.secret': 'पासवर्ड या कोड', 'hide.user': 'खाते का नाम',
    'hide.profile': 'प्रोफ़ाइल का नाम', 'hide.uuid': 'आईडी', 'hide.id': 'आईडी', 'hide.dashboard': 'डैशबोर्ड का नाम',
    'hide.private': 'निजी शब्द', 'hide.drive': 'USB ड्राइव का नाम', 'hide.path': 'फ़ाइल का नाम',
    'hide.dropped_line': 'ब्राउज़र और टाइपिंग की पंक्तियाँ', 'hide.other': 'अन्य',
    'fb.raw': 'ठीक वैसा दिखाएँ जैसा कंप्यूटर भेजता है',
    'fb.raw.note': 'यहाँ तस्वीर को उसके आकार में छोटा करके दिखाया गया है; यह ऊपर वाली ही तस्वीर है।',
    'fb.size': 'रिपोर्ट {id} · {kb} KB',
    'fb.send': 'भेजें', 'fb.sending': 'भेजी जा रही है…', 'fb.save': 'USB स्टिक पर सेव करें', 'fb.saving': 'सेव हो रही है…',
    'fb.preparing': 'रिपोर्ट बन रही है…',
    'fb.nosend': 'इस कंप्यूटर से भेजना अभी शुरू नहीं हुआ है। रिपोर्ट USB स्टिक पर सेव करके अपने शिक्षक को दें।',
    'fb.sent': 'भेज दी गई। धन्यवाद।',
    'fb.sent.body': 'Khoj OS टीम इसे पढ़ेगी। इस बारे में बात करनी हो, तो यह नंबर अपने शिक्षक या Khoj स्वयंसेवक को दें।',
    'fb.sent.ref': 'रिपोर्ट नंबर',
    'fb.sent.dup': 'यह रिपोर्ट पहले ही भेजी जा चुकी थी।',
    'fb.saved': 'USB स्टिक पर सेव हो गई',
    'fb.saved.body': 'स्टिक अपने शिक्षक या Khoj स्वयंसेवक को दें। वे इसे इंटरनेट वाले किसी भी कंप्यूटर से भेज सकते हैं।',
    'fb.saved.name': 'फ़ाइल का नाम',
    'fb.again': 'एक और भेजें', 'fb.home': 'हो गया',
    'fb.exam': 'परीक्षा के समय फ़ीडबैक बंद है',
    'fb.exam.body': 'परीक्षा के बाद भेज सकते हैं।',
    'err.offline': 'यह कंप्यूटर इंटरनेट से नहीं जुड़ा है। रिपोर्ट USB स्टिक पर सेव करें।',
    'err.rate_limited': 'अभी-अभी बहुत सारी रिपोर्ट भेजी गई हैं। एक घंटे बाद फिर कोशिश करें, या USB स्टिक पर सेव करें।',
    'err.not_configured': 'भेजना शुरू नहीं हुआ है। रिपोर्ट USB स्टिक पर सेव करें।',
    'err.receiver_error': 'रिपोर्ट पहुँच नहीं पाई। बाद में फिर कोशिश करें, या USB स्टिक पर सेव करें।',
    'err.exam_mode': 'परीक्षा के समय फ़ीडबैक बंद है।',
    'err.not_prepared': 'रिपोर्ट बहुत पहले बनी थी। उसे फिर से बना दिया गया है: देखें और भेजें।',
    'err.rejected': 'रिपोर्ट स्वीकार नहीं हुई। उसे USB स्टिक पर सेव करके अपने शिक्षक को दें।',
    'err.generic': 'कुछ गड़बड़ हो गई। फिर कोशिश करें।',
    'err.screenshot_too_large': 'तस्वीर बहुत बड़ी है। छोटी तस्वीर चुनें।',
    'err.save': 'फ़ाइल सेव नहीं हो पाई। देखें कि USB स्टिक लगी है और उसमें जगह है।',
    'fb.file.title': 'सेव की गई रिपोर्ट भेजें',
    'fb.file.lede': 'USB स्टिक से रिपोर्ट फ़ाइल चुनें। उसका नाम khoj-feedback- से शुरू होता है। भेजने से पहले आप उसे देखेंगे।',
    'fb.file.choose': 'रिपोर्ट फ़ाइल चुनें',
    'fb.file.bad': 'यह Khoj OS फ़ीडबैक फ़ाइल नहीं है, या सेव होने के बाद इसे बदला गया है।',
    'fb.minutes': '{n} मिनट', 'fb.hours': '{h} घंटे {m} मिनट',
    'fb.shot.warn': 'देख लें कि तस्वीर में कोई नाम, चेहरा या संदेश न हो। उन्हें काला कर दें।',
    'fb.where': 'Khoj OS टीम रिपोर्ट GitHub पर रखती है। यह सेवा उन्हें भारत के बाहर के कंप्यूटरों पर रखती है।',
    'fb.consent.title': 'माता-पिता या शिक्षक की हाँ ज़रूरी है',
    'fb.consent.body': 'आपकी बात और तस्वीर भेजने से पहले माता-पिता या शिक्षक की हाँ ज़रूरी है। उनसे यह पेज पढ़कर अपना PIN डालने को कहें।',
    'fb.consent.words': 'आपकी बात भेजने से पहले माता-पिता या शिक्षक की हाँ ज़रूरी है। उनसे यह पेज पढ़कर अपना PIN डालने को कहें।',
    'fb.consent.pin.guardian': 'अभिभावक PIN', 'fb.consent.pin.admin': 'स्कूल एडमिन PIN',
    'fb.consent.basics': 'सिर्फ़ विषय और सिस्टम रिपोर्ट भेजें',
    'fb.basics.note': 'आपकी बात और तस्वीर छोड़ दी गई हैं। सिर्फ़ विषय और सिस्टम रिपोर्ट भेजी जाएगी।',
    'fb.basics.back': 'मेरी बात और तस्वीर वापस जोड़ें',
    'err.consent_required': 'पहले माता-पिता या शिक्षक अपना PIN डालें।',
    'err.pin_wrong': 'यह PIN सही नहीं है।', 'err.pin_wrong_left': 'यह PIN सही नहीं है। {n} कोशिशें बाकी हैं।',
    'err.pin_locked': 'बहुत बार गलत PIN डाला गया। {n} मिनट बाद फिर कोशिश करें।',
    'err.policyd_unavailable': 'सेटिंग्स सेवा जवाब नहीं दे रही। कंप्यूटर दोबारा चालू करके फिर कोशिश करें।',
    'hw.sys_vendor': 'बनाने वाली कंपनी', 'hw.product_name': 'मॉडल', 'hw.product': 'मॉडल', 'hw.cpu': 'प्रोसेसर',
    'hw.cores': 'प्रोसेसर कोर', 'hw.avx2': 'AVX2 (ट्यूटर के लिए)', 'hw.ram_gb': 'मेमोरी', 'hw.disk_gb': 'डिस्क',
    'hw.disk_free_gb': 'डिस्क में खाली जगह', 'hw.firmware': 'चालू होने का तरीका', 'hw.secure_boot': 'Secure Boot',
    'hw.graphics': 'ग्राफ़िक्स', 'hw.wifi': 'वाई-फ़ाई', 'hw.sound': 'आवाज़', 'hw.sound_cards': 'साउंड कार्ड', 'hw.battery': 'बैटरी',
  },
  mr: {
    'fb.title': 'अभिप्राय पाठवा',
    'fb.lede': 'काय चुकले, किंवा कॉम्प्युटर आणखी चांगला कसा होईल, ते Khoj OS टीमला सांगा. पाठवण्याआधी तुम्हाला सर्व काही दिसेल.',
    'fb.step1': 'कशाबद्दल',
    'fb.step2': 'तुमचे शब्द',
    'fb.step3': 'चित्र',
    'fb.step4': 'तपासा आणि पाठवा',
    'fb.steps': 'पायऱ्या',
    'fb.who': 'कोण लिहीत आहे?',
    'fb.role.student': 'विद्यार्थी',
    'fb.role.guardian': 'पालक',
    'fb.role.teacher': 'शिक्षक',
    'fb.what': 'हे कशाबद्दल आहे?',
    'cat.books': 'पुस्तके',
    'cat.ask': 'ट्यूटरला विचारा',
    'cat.wifi': 'वाय-फाय आणि इंटरनेट',
    'cat.sound': 'आवाज',
    'cat.screen': 'स्क्रीन',
    'cat.slow': 'हळू किंवा अडकलेला',
    'cat.updates': 'अपडेट',
    'cat.rules': 'वेळ आणि नियम',
    'cat.linking': 'फोन जोडणे',
    'cat.typing': 'हिंदीत टायपिंग',
    'cat.idea': 'एक कल्पना',
    'cat.other': 'दुसरे काहीतरी',
    'fb.saved.link': 'USB स्टिकवर सेव्ह केलेला अहवाल पाठवा',
    'fb.words': 'काय झाले?',
    'fb.words.idea': 'तुमची कल्पना काय आहे?',
    'hint.books': 'कोणती इयत्ता आणि कोणते पुस्तक? स्क्रीनवर काय दिसले?',
    'hint.ask': 'तुम्ही काय विचारले? ट्यूटरने काय उत्तर दिले?',
    'hint.wifi': 'वाय-फायचे नाव दिसते का? त्याच वाय-फायवर फोन चालतो का?',
    'hint.sound': 'आवाज अजिबात नाही, की फक्त एका ॲपमध्ये नाही?',
    'hint.screen': 'काय चुकीचे दिसते: रंग, आकार, लुकलुकणे?',
    'hint.slow': 'तो हळू झाला किंवा थांबला तेव्हा तुम्ही काय करत होता?',
    'hint.updates': 'अपडेटने काय सांगितले? कॉम्प्युटर पुन्हा सुरू झाला का?',
    'hint.rules': 'कोणता नियम तुम्ही ठरवल्याप्रमाणे चालला नाही?',
    'hint.linking': 'QR कोड स्कॅन केल्यानंतर काय झाले?',
    'hint.typing': 'तुम्ही कोणती बटणे दाबली, आणि काय आले?',
    'hint.idea': 'कॉम्प्युटरने काय करायला हवे?',
    'hint.other': 'थोडक्यात सांगा.',
    'fb.words.note': 'नावे, फोन नंबर किंवा पासवर्ड लिहू नका. Ctrl+Space ने हिंदीत टाइप होते.',
    'fb.often': 'किती वेळा?',
    'often.once': 'एकदा',
    'often.sometimes': 'कधी कधी',
    'often.always': 'प्रत्येक वेळी',
    'fb.shot': 'स्क्रीनचे चित्र जोडा',
    'fb.shot.optional': 'हे तुमच्यावर आहे. चित्रामुळे आम्हाला अडचण समजायला मदत होते.',
    'fb.shot.how': 'स्क्रीनचे चित्र घेण्यासाठी Print Screen दाबा. ते तुमच्या Pictures फोल्डरमध्ये सेव्ह होते.',
    'fb.shot.choose': 'चित्र निवडा',
    'fb.shot.cover': 'काही भाग झाका',
    'fb.shot.covering': 'खाजगी असलेल्या कोणत्याही गोष्टीवर ओढून ती झाका',
    'fb.shot.undo': 'मागे घ्या',
    'fb.shot.remove': 'चित्र काढा',
    'fb.shot.consent': 'मी हे चित्र पाहिले आहे. त्यात चेहरे, नावे, पासवर्ड किंवा खाजगी काहीही नाही, आणि ते पाठवायला मला मान्य आहे.',
    'fb.shot.bad': 'हे चित्र उघडता आले नाही. PNG किंवा JPEG चित्र निवडा.',
    'fb.next': 'पुढे',
    'fb.back': 'मागे',
    'fb.skip': 'चित्राशिवाय पुढे',
    'fb.check': 'काय पाठवले जाईल ते तपासा',
    'fb.check.lede': 'अहवालात एवढेच आहे. याशिवाय काहीही पाठवले जात नाही.',
    'fb.part.yours': 'तुमच्याकडून',
    'fb.part.computer': 'या कॉम्प्युटरने जोडलेले',
    'fb.nowords': 'काहीही लिहिलेले नाही',
    'fb.attach': 'सिस्टमचा अहवाल जोडा',
    'fb.attach.why': 'त्यामुळे टीमला कारण शोधायला मदत होते. त्यात नावे, पत्ते किंवा कोणी कॉम्प्युटरवर काय केले हे नसते.',
    'fb.sys.version': 'Khoj OS आवृत्ती',
    'fb.sys.channel': 'अपडेट चॅनेल',
    'fb.sys.update': 'अपडेटची स्थिती',
    'fb.sys.mode': 'कुठे वापरला जातो',
    'fb.sys.linked': 'डॅशबोर्डला जोडलेला',
    'fb.sys.session': 'स्क्रीन',
    'fb.sys.uptime': 'किती वेळ चालू',
    'fb.sys.hardware': 'हार्डवेअर',
    'fb.sys.failed': 'बंद पडलेल्या सेवा',
    'fb.sys.journal': 'अलीकडच्या चुका',
    'fb.sys.none': 'काहीही नाही',
    'mode.home': 'घर',
    'mode.school': 'शाळा',
    'yes': 'हो',
    'no': 'नाही',
    'session.kiosk': 'पूर्ण स्क्रीन',
    'session.desktop': 'डेस्कटॉप',
    'ch.stable': 'Stable',
    'ch.beta': 'Beta',
    'ch.canary': 'Canary',
    'fb.journal.count': '{n, plural, one {# ओळ} other {# ओळी}}',
    'fb.hidden': 'खाजगी राहावे म्हणून कॉम्प्युटरने हे काढले: {list}.',
    'fb.hidden.none': 'कॉम्प्युटरने हा अहवाल नावे, पत्ते आणि नंबरसाठी तपासला, आणि त्यात काहीही सापडले नाही.',
    'hide.computer': 'कॉम्प्युटरचे नाव',
    'hide.name': 'नाव',
    'hide.wifi': 'वाय-फायचे नाव',
    'hide.email': 'ईमेल पत्ता',
    'hide.url': 'वेब पत्ता',
    'hide.ip': 'नेटवर्क पत्ता',
    'hide.mac': 'डिव्हाइसचा पत्ता',
    'hide.phone': 'फोन नंबर',
    'hide.id-number': 'ओळखपत्राचा नंबर',
    'hide.number': 'मोठा नंबर',
    'hide.secret': 'पासवर्ड किंवा कोड',
    'hide.user': 'खात्याचे नाव',
    'hide.profile': 'प्रोफाइलचे नाव',
    'hide.uuid': 'id',
    'hide.id': 'id',
    'hide.dashboard': 'डॅशबोर्डचे नाव',
    'hide.private': 'खाजगी शब्द',
    'hide.drive': 'USB ड्राइव्हचे नाव',
    'hide.path': 'फाइलचे नाव',
    'hide.dropped_line': 'ब्राउझर आणि टायपिंगच्या ओळी',
    'hide.other': 'इतर',
    'fb.raw': 'कॉम्प्युटर पाठवतो तसेच नेमके दाखवा',
    'fb.raw.note': 'इथे चित्र फक्त त्याच्या आकारापुरते छोटे दाखवले आहे; ते वरचेच चित्र आहे.',
    'fb.size': 'अहवाल {id} · {kb} KB',
    'fb.send': 'पाठवा',
    'fb.sending': 'पाठवत आहे…',
    'fb.save': 'USB स्टिकवर सेव्ह करा',
    'fb.saving': 'सेव्ह होत आहे…',
    'fb.preparing': 'अहवाल बनवत आहे…',
    'fb.nosend': 'या कॉम्प्युटरवरून पाठवणे अजून सेट केलेले नाही. अहवाल USB स्टिकवर सेव्ह करा आणि तुमच्या शिक्षकांना द्या.',
    'fb.sent': 'पाठवले. धन्यवाद.',
    'fb.sent.body': 'Khoj OS टीम तो वाचेल. याबद्दल बोलायचे असेल, तर हा नंबर तुमच्या शिक्षकांना किंवा Khoj स्वयंसेवकाला द्या.',
    'fb.sent.ref': 'अहवाल नंबर',
    'fb.sent.dup': 'हा अहवाल आधीच पाठवला गेला होता.',
    'fb.saved': 'USB स्टिकवर सेव्ह झाले',
    'fb.saved.body': 'ही स्टिक तुमच्या शिक्षकांना किंवा Khoj स्वयंसेवकाला द्या. ते इंटरनेट असलेल्या कोणत्याही कॉम्प्युटरवरून तो पाठवू शकतात.',
    'fb.saved.name': 'फाइलचे नाव',
    'fb.again': 'आणखी एक पाठवा',
    'fb.home': 'झाले',
    'fb.exam': 'परीक्षेच्या वेळी अभिप्राय बंद असतो',
    'fb.exam.body': 'परीक्षेनंतर तुम्ही तो पाठवू शकता.',
    'err.offline': 'हा कॉम्प्युटर इंटरनेटला जोडलेला नाही. त्याऐवजी अहवाल USB स्टिकवर सेव्ह करा.',
    'err.rate_limited': 'आत्ताच खूप अहवाल पाठवले गेले. एका तासाने पुन्हा प्रयत्न करा, किंवा USB स्टिकवर सेव्ह करा.',
    'err.not_configured': 'पाठवणे सेट केलेले नाही. अहवाल USB स्टिकवर सेव्ह करा.',
    'err.receiver_error': 'अहवाल पोहोचवता आला नाही. नंतर पुन्हा प्रयत्न करा, किंवा USB स्टिकवर सेव्ह करा.',
    'err.exam_mode': 'परीक्षेच्या वेळी अभिप्राय बंद असतो.',
    'err.not_prepared': 'अहवाल खूप आधी बनवला होता. तो पुन्हा बनवला आहे: तपासा आणि पाठवा.',
    'err.rejected': 'अहवाल स्वीकारला गेला नाही. तो USB स्टिकवर सेव्ह करा आणि तुमच्या शिक्षकांना द्या.',
    'err.generic': 'काहीतरी चुकले. पुन्हा प्रयत्न करा.',
    'err.screenshot_too_large': 'चित्र खूप मोठे आहे. लहान चित्र निवडा.',
    'err.save': 'फाइल सेव्ह करता आली नाही. USB स्टिक लावलेली आहे आणि त्यात जागा आहे ते तपासा.',
    'fb.file.title': 'सेव्ह केलेला अहवाल पाठवा',
    'fb.file.lede': 'USB स्टिकवरून अहवालाची फाइल निवडा. तिचे नाव khoj-feedback- ने सुरू होते. पाठवण्याआधी तुम्हाला ती दिसेल.',
    'fb.file.choose': 'अहवालाची फाइल निवडा',
    'fb.file.bad': 'ही Khoj OS अभिप्रायाची फाइल नाही, किंवा सेव्ह केल्यानंतर ती बदलली गेली.',
    'fb.minutes': '{n} मिनिटे',
    'fb.hours': '{h} तास {m} मिनिटे',
    'fb.shot.warn': 'चित्रात कोणतीही नावे, चेहरे किंवा संदेश नाहीत ना ते तपासा. असतील तर ते काळे करा.',
    'fb.where': 'Khoj OS टीम अहवाल GitHub वर ठेवते. ही सेवा ते भारताबाहेरच्या कॉम्प्युटरवर ठेवते.',
    'fb.consent.title': 'पालक किंवा शिक्षकांनी हो म्हणणे गरजेचे आहे',
    'fb.consent.body': 'तुमचे शब्द आणि चित्र पाठवण्याआधी पालक किंवा शिक्षकांनी हो म्हणणे गरजेचे आहे. त्यांना हे पान वाचून त्यांचा PIN टाकायला सांगा.',
    'fb.consent.words': 'तुमचे शब्द पाठवण्याआधी पालक किंवा शिक्षकांनी हो म्हणणे गरजेचे आहे. त्यांना हे पान वाचून त्यांचा PIN टाकायला सांगा.',
    'fb.consent.pin.guardian': 'पालक PIN',
    'fb.consent.pin.admin': 'शाळेच्या ॲडमिनचा PIN',
    'fb.consent.basics': 'फक्त विषय आणि सिस्टमचा अहवाल पाठवा',
    'fb.basics.note': 'तुमचे शब्द आणि चित्र वगळले आहेत. फक्त विषय आणि सिस्टमचा अहवाल पाठवला जाईल.',
    'fb.basics.back': 'माझे शब्द आणि चित्र परत जोडा',
    'err.consent_required': 'आधी पालक किंवा शिक्षकांनी त्यांचा PIN टाकणे गरजेचे आहे.',
    'err.pin_wrong': 'हा PIN बरोबर नाही.',
    'err.pin_wrong_left': 'हा PIN बरोबर नाही. {n, plural, one {# प्रयत्न बाकी आहे} other {# प्रयत्न बाकी आहेत}}.',
    'err.pin_locked': 'खूप वेळा चुकीचा PIN टाकला. {n, plural, one {# मिनिटाने} other {# मिनिटांनी}} पुन्हा प्रयत्न करा.',
    'err.policyd_unavailable': 'सेटिंग्जची सेवा उत्तर देत नाही. कॉम्प्युटर पुन्हा सुरू करा आणि पुन्हा प्रयत्न करा.',
    'hw.sys_vendor': 'बनवणारी कंपनी',
    'hw.product_name': 'मॉडेल',
    'hw.product': 'मॉडेल',
    'hw.cpu': 'प्रोसेसर',
    'hw.cores': 'प्रोसेसर कोअर',
    'hw.avx2': 'AVX2 (ट्यूटरसाठी)',
    'hw.ram_gb': 'मेमरी',
    'hw.disk_gb': 'डिस्क',
    'hw.disk_free_gb': 'डिस्कवरील रिकामी जागा',
    'hw.firmware': 'सुरू होण्याची पद्धत',
    'hw.secure_boot': 'Secure Boot',
    'hw.graphics': 'ग्राफिक्स',
    'hw.wifi': 'वाय-फाय',
    'hw.sound': 'आवाज',
    'hw.sound_cards': 'साउंड कार्ड',
    'hw.battery': 'बॅटरी',
  },
  gu: {
    'fb.title': 'પ્રતિસાદ મોકલો',
    'fb.lede': 'શું ખોટું થયું, કે કમ્પ્યુટર વધુ સારું કેવી રીતે બને, તે Khoj OS ટીમને કહો. મોકલતાં પહેલાં તમને બધું દેખાશે.',
    'fb.step1': 'શેના વિશે',
    'fb.step2': 'તમારા શબ્દો',
    'fb.step3': 'ચિત્ર',
    'fb.step4': 'તપાસો અને મોકલો',
    'fb.steps': 'પગલાં',
    'fb.who': 'કોણ લખે છે?',
    'fb.role.student': 'વિદ્યાર્થી',
    'fb.role.guardian': 'વાલી',
    'fb.role.teacher': 'શિક્ષક',
    'fb.what': 'આ શેના વિશે છે?',
    'cat.books': 'પુસ્તકો',
    'cat.ask': 'ટ્યુટરને પૂછો',
    'cat.wifi': 'વાઇ-ફાઇ અને ઇન્ટરનેટ',
    'cat.sound': 'અવાજ',
    'cat.screen': 'સ્ક્રીન',
    'cat.slow': 'ધીમું કે અટકેલું',
    'cat.updates': 'અપડેટ',
    'cat.rules': 'સમય અને નિયમો',
    'cat.linking': 'ફોન જોડવો',
    'cat.typing': 'હિન્દીમાં ટાઇપિંગ',
    'cat.idea': 'એક વિચાર',
    'cat.other': 'બીજું કંઈક',
    'fb.saved.link': 'USB સ્ટિક પર સાચવેલો અહેવાલ મોકલો',
    'fb.words': 'શું થયું?',
    'fb.words.idea': 'તમારો વિચાર શું છે?',
    'hint.books': 'કયું ધોરણ અને કયું પુસ્તક? સ્ક્રીન પર શું દેખાયું?',
    'hint.ask': 'તમે શું પૂછ્યું? ટ્યુટરે શું જવાબ આપ્યો?',
    'hint.wifi': 'વાઇ-ફાઇનું નામ દેખાય છે? એ જ વાઇ-ફાઇ પર ફોન ચાલે છે?',
    'hint.sound': 'અવાજ બિલકુલ નથી, કે ફક્ત એક ઍપમાં નથી?',
    'hint.screen': 'શું ખોટું દેખાય છે: રંગ, કદ, ઝબકવું?',
    'hint.slow': 'તે ધીમું થયું કે અટક્યું ત્યારે તમે શું કરતા હતા?',
    'hint.updates': 'અપડેટે શું કહ્યું? કમ્પ્યુટર ફરી શરૂ થયું?',
    'hint.rules': 'કયો નિયમ તમે નક્કી કર્યા પ્રમાણે ન ચાલ્યો?',
    'hint.linking': 'QR કોડ સ્કૅન કર્યા પછી શું થયું?',
    'hint.typing': 'તમે કયાં બટન દબાવ્યાં, અને શું આવ્યું?',
    'hint.idea': 'કમ્પ્યુટરે શું કરવું જોઈએ?',
    'hint.other': 'થોડા શબ્દોમાં કહો.',
    'fb.words.note': 'નામ, ફોન નંબર કે પાસવર્ડ લખશો નહીં. Ctrl+Space થી હિન્દીમાં ટાઇપ થાય છે.',
    'fb.often': 'કેટલી વાર?',
    'often.once': 'એક વાર',
    'often.sometimes': 'ક્યારેક',
    'often.always': 'દર વખતે',
    'fb.shot': 'સ્ક્રીનનું ચિત્ર ઉમેરો',
    'fb.shot.optional': 'આ તમારી મરજી છે. ચિત્રથી મુશ્કેલી સમજવામાં મદદ મળે છે.',
    'fb.shot.how': 'સ્ક્રીનનું ચિત્ર લેવા Print Screen દબાવો. તે તમારા Pictures ફોલ્ડરમાં સચવાય છે.',
    'fb.shot.choose': 'ચિત્ર પસંદ કરો',
    'fb.shot.cover': 'થોડો ભાગ ઢાંકો',
    'fb.shot.covering': 'ખાનગી હોય તેવી કોઈ પણ વસ્તુ પર ખેંચીને તેને ઢાંકો',
    'fb.shot.undo': 'પાછું લો',
    'fb.shot.remove': 'ચિત્ર કાઢો',
    'fb.shot.consent': 'મેં આ ચિત્ર જોયું છે. તેમાં ચહેરા, નામ, પાસવર્ડ કે ખાનગી કંઈ નથી, અને તે મોકલવા હું સંમત છું.',
    'fb.shot.bad': 'આ ચિત્ર ખોલી શકાયું નહીં. PNG કે JPEG ચિત્ર પસંદ કરો.',
    'fb.next': 'આગળ',
    'fb.back': 'પાછળ',
    'fb.skip': 'ચિત્ર વગર આગળ',
    'fb.check': 'શું મોકલાશે તે તપાસો',
    'fb.check.lede': 'અહેવાલમાં આટલું જ છે. બીજું કંઈ મોકલાતું નથી.',
    'fb.part.yours': 'તમારા તરફથી',
    'fb.part.computer': 'આ કમ્પ્યુટરે ઉમેરેલું',
    'fb.nowords': 'કંઈ લખ્યું નથી',
    'fb.attach': 'સિસ્ટમનો અહેવાલ ઉમેરો',
    'fb.attach.why': 'તેનાથી ટીમને કારણ શોધવામાં મદદ મળે છે. તેમાં નામ, સરનામાં કે કોઈએ કમ્પ્યુટર પર શું કર્યું તે નથી હોતું.',
    'fb.sys.version': 'Khoj OS આવૃત્તિ',
    'fb.sys.channel': 'અપડેટ ચૅનલ',
    'fb.sys.update': 'અપડેટની સ્થિતિ',
    'fb.sys.mode': 'ક્યાં વપરાય છે',
    'fb.sys.linked': 'ડેશબોર્ડ સાથે જોડાયેલું',
    'fb.sys.session': 'સ્ક્રીન',
    'fb.sys.uptime': 'કેટલો સમય ચાલુ',
    'fb.sys.hardware': 'હાર્ડવેર',
    'fb.sys.failed': 'બંધ પડેલી સેવાઓ',
    'fb.sys.journal': 'તાજેતરની ભૂલો',
    'fb.sys.none': 'કંઈ નહીં',
    'mode.home': 'ઘર',
    'mode.school': 'શાળા',
    'yes': 'હા',
    'no': 'ના',
    'session.kiosk': 'આખી સ્ક્રીન',
    'session.desktop': 'ડેસ્કટૉપ',
    'ch.stable': 'Stable',
    'ch.beta': 'Beta',
    'ch.canary': 'Canary',
    'fb.journal.count': '{n, plural, other {# લીટી}}',
    'fb.hidden': 'ખાનગી રહે તે માટે કમ્પ્યુટરે આ કાઢ્યું: {list}.',
    'fb.hidden.none': 'કમ્પ્યુટરે આ અહેવાલ નામ, સરનામાં અને નંબર માટે તપાસ્યો, અને તેમાં કંઈ ન મળ્યું.',
    'hide.computer': 'કમ્પ્યુટરનું નામ',
    'hide.name': 'નામ',
    'hide.wifi': 'વાઇ-ફાઇનું નામ',
    'hide.email': 'ઈમેલ સરનામું',
    'hide.url': 'વેબ સરનામું',
    'hide.ip': 'નેટવર્ક સરનામું',
    'hide.mac': 'ડિવાઇસનું સરનામું',
    'hide.phone': 'ફોન નંબર',
    'hide.id-number': 'ઓળખપત્રનો નંબર',
    'hide.number': 'લાંબો નંબર',
    'hide.secret': 'પાસવર્ડ કે કોડ',
    'hide.user': 'ખાતાનું નામ',
    'hide.profile': 'પ્રોફાઇલનું નામ',
    'hide.uuid': 'id',
    'hide.id': 'id',
    'hide.dashboard': 'ડેશબોર્ડનું નામ',
    'hide.private': 'ખાનગી શબ્દ',
    'hide.drive': 'USB ડ્રાઇવનું નામ',
    'hide.path': 'ફાઇલનું નામ',
    'hide.dropped_line': 'બ્રાઉઝર અને ટાઇપિંગની લીટીઓ',
    'hide.other': 'બીજું',
    'fb.raw': 'કમ્પ્યુટર મોકલે છે તેવું જ બરાબર બતાવો',
    'fb.raw.note': 'અહીં ચિત્ર ફક્ત તેના કદ જેટલું ટૂંકું બતાવ્યું છે; તે ઉપરનું જ ચિત્ર છે.',
    'fb.size': 'અહેવાલ {id} · {kb} KB',
    'fb.send': 'મોકલો',
    'fb.sending': 'મોકલી રહ્યા છીએ…',
    'fb.save': 'USB સ્ટિક પર સાચવો',
    'fb.saving': 'સાચવી રહ્યા છીએ…',
    'fb.preparing': 'અહેવાલ બનાવી રહ્યા છીએ…',
    'fb.nosend': 'આ કમ્પ્યુટર પરથી મોકલવાનું હજી સેટ નથી. અહેવાલ USB સ્ટિક પર સાચવો અને તમારા શિક્ષકને આપો.',
    'fb.sent': 'મોકલ્યું. આભાર.',
    'fb.sent.body': 'Khoj OS ટીમ તે વાંચશે. આ વિશે વાત કરવી હોય, તો આ નંબર તમારા શિક્ષકને કે Khoj સ્વયંસેવકને આપો.',
    'fb.sent.ref': 'અહેવાલ નંબર',
    'fb.sent.dup': 'આ અહેવાલ પહેલાં જ મોકલાઈ ગયો હતો.',
    'fb.saved': 'USB સ્ટિક પર સચવાઈ ગયું',
    'fb.saved.body': 'આ સ્ટિક તમારા શિક્ષકને કે Khoj સ્વયંસેવકને આપો. તે ઇન્ટરનેટવાળા કોઈ પણ કમ્પ્યુટર પરથી તેને મોકલી શકે છે.',
    'fb.saved.name': 'ફાઇલનું નામ',
    'fb.again': 'બીજો મોકલો',
    'fb.home': 'થઈ ગયું',
    'fb.exam': 'પરીક્ષા દરમિયાન પ્રતિસાદ બંધ હોય છે',
    'fb.exam.body': 'પરીક્ષા પછી તમે તે મોકલી શકો છો.',
    'err.offline': 'આ કમ્પ્યુટર ઇન્ટરનેટ સાથે જોડાયેલું નથી. તેને બદલે અહેવાલ USB સ્ટિક પર સાચવો.',
    'err.rate_limited': 'હમણાં જ ઘણા અહેવાલ મોકલાયા. એક કલાક પછી ફરી પ્રયાસ કરો, અથવા USB સ્ટિક પર સાચવો.',
    'err.not_configured': 'મોકલવાનું સેટ નથી. અહેવાલ USB સ્ટિક પર સાચવો.',
    'err.receiver_error': 'અહેવાલ પહોંચાડી શકાયો નહીં. પછીથી ફરી પ્રયાસ કરો, અથવા USB સ્ટિક પર સાચવો.',
    'err.exam_mode': 'પરીક્ષા દરમિયાન પ્રતિસાદ બંધ હોય છે.',
    'err.not_prepared': 'અહેવાલ ઘણા સમય પહેલાં બન્યો હતો. તે ફરી બનાવ્યો છે: તપાસો અને મોકલો.',
    'err.rejected': 'અહેવાલ સ્વીકારાયો નહીં. તેને USB સ્ટિક પર સાચવો અને તમારા શિક્ષકને આપો.',
    'err.generic': 'કંઈક ખોટું થયું. ફરી પ્રયાસ કરો.',
    'err.screenshot_too_large': 'ચિત્ર બહુ મોટું છે. નાનું ચિત્ર પસંદ કરો.',
    'err.save': 'ફાઇલ સાચવી શકાઈ નહીં. USB સ્ટિક લગાવેલી છે અને તેમાં જગ્યા છે તે તપાસો.',
    'fb.file.title': 'સાચવેલો અહેવાલ મોકલો',
    'fb.file.lede': 'USB સ્ટિકમાંથી અહેવાલની ફાઇલ પસંદ કરો. તેનું નામ khoj-feedback- થી શરૂ થાય છે. મોકલતાં પહેલાં તમને તે દેખાશે.',
    'fb.file.choose': 'અહેવાલની ફાઇલ પસંદ કરો',
    'fb.file.bad': 'આ Khoj OS પ્રતિસાદની ફાઇલ નથી, અથવા સાચવ્યા પછી તે બદલાઈ ગઈ.',
    'fb.minutes': '{n} મિનિટ',
    'fb.hours': '{h} કલાક {m} મિનિટ',
    'fb.shot.warn': 'ચિત્રમાં કોઈ નામ, ચહેરા કે સંદેશા નથી ને તે તપાસો. હોય તો તેને કાળા કરી દો.',
    'fb.where': 'Khoj OS ટીમ અહેવાલો GitHub પર રાખે છે. આ સેવા તેને ભારતની બહારનાં કમ્પ્યુટર પર રાખે છે.',
    'fb.consent.title': 'વાલી કે શિક્ષકની હા જરૂરી છે',
    'fb.consent.body': 'તમારા શબ્દો અને ચિત્ર મોકલતાં પહેલાં વાલી કે શિક્ષકની હા જરૂરી છે. તેમને આ પાનું વાંચીને તેમનો PIN નાખવા કહો.',
    'fb.consent.words': 'તમારા શબ્દો મોકલતાં પહેલાં વાલી કે શિક્ષકની હા જરૂરી છે. તેમને આ પાનું વાંચીને તેમનો PIN નાખવા કહો.',
    'fb.consent.pin.guardian': 'વાલી PIN',
    'fb.consent.pin.admin': 'શાળાના ઍડમિનનો PIN',
    'fb.consent.basics': 'ફક્ત વિષય અને સિસ્ટમનો અહેવાલ મોકલો',
    'fb.basics.note': 'તમારા શબ્દો અને ચિત્ર છોડી દીધાં છે. ફક્ત વિષય અને સિસ્ટમનો અહેવાલ મોકલાશે.',
    'fb.basics.back': 'મારા શબ્દો અને ચિત્ર પાછાં ઉમેરો',
    'err.consent_required': 'પહેલાં વાલી કે શિક્ષકે તેમનો PIN નાખવો જરૂરી છે.',
    'err.pin_wrong': 'આ PIN સાચો નથી.',
    'err.pin_wrong_left': 'આ PIN સાચો નથી. {n, plural, other {# પ્રયાસ બાકી છે}}.',
    'err.pin_locked': 'ઘણી વાર ખોટો PIN નાખ્યો. {n, plural, other {# મિનિટ પછી}} ફરી પ્રયાસ કરો.',
    'err.policyd_unavailable': 'સેટિંગ્સની સેવા જવાબ આપતી નથી. કમ્પ્યુટર ફરી શરૂ કરો અને ફરી પ્રયાસ કરો.',
    'hw.sys_vendor': 'બનાવનાર કંપની',
    'hw.product_name': 'મૉડલ',
    'hw.product': 'મૉડલ',
    'hw.cpu': 'પ્રોસેસર',
    'hw.cores': 'પ્રોસેસર કોર',
    'hw.avx2': 'AVX2 (ટ્યુટર માટે)',
    'hw.ram_gb': 'મેમરી',
    'hw.disk_gb': 'ડિસ્ક',
    'hw.disk_free_gb': 'ડિસ્કમાં ખાલી જગ્યા',
    'hw.firmware': 'શરૂ થવાની રીત',
    'hw.secure_boot': 'Secure Boot',
    'hw.graphics': 'ગ્રાફિક્સ',
    'hw.wifi': 'વાઇ-ફાઇ',
    'hw.sound': 'અવાજ',
    'hw.sound_cards': 'સાઉન્ડ કાર્ડ',
    'hw.battery': 'બૅટરી',
  },
});

const $ = (s, root = document) => root.querySelector(s);
const view = $('#view');
const S = {
  step: 1, role: '', category: '', howOften: '', description: '',
  shot: null,          // { canvas, covers: [], consent }
  includeSystem: true,
  basicsOnly: false,   // the person chose to send without their words and picture (no PIN needed)
  prepared: null,      // the prepare answer: { id, sha256, bytes, payload, file_name }
  saved: null,         // a saved file being sent: { text, payload }
  config: { sending: false, exam_mode: false },
};

function setStep(n) {
  S.step = n;
  document.querySelectorAll('#steps li').forEach(li => {
    const k = +li.dataset.step;
    if (k === n) li.setAttribute('aria-current', 'step'); else li.removeAttribute('aria-current');
    li.classList.toggle('is-done', k < n);
  });
  $('#steps').hidden = n === 0;
}

function render() {
  if (S.config.exam_mode) return renderExam();
  ({ 1: renderWhat, 2: renderWords, 3: renderPicture, 4: renderCheck })[S.step]?.();
  applyI18n(view);
}

function focusView() { view.focus({ preventScroll: true }); scrollTo({ top: 0 }); }

/* ---------- 1. What ---------- */
function renderWhat() {
  setStep(1);
  view.innerHTML = `
    <section class="b-section">
      <h2 class="b-label" id="who-l">${esc(t('fb.who'))}</h2>
      <div class="k-seg" role="radiogroup" aria-labelledby="who-l">
        ${['student', 'guardian', 'teacher'].map(r => `<button type="button" role="radio" data-role="${r}"
          aria-checked="${S.role === r}">${esc(t('fb.role.' + r))}</button>`).join('')}
      </div>
    </section>
    <section class="b-section">
      <h2 class="b-label">${esc(t('fb.what'))}</h2>
      <div class="b-tiles">
        ${CATS.map(c => `<button type="button" class="b-tile" data-cat="${c}" aria-pressed="${S.category === c}">
          ${ic(c)}<span class="b-tile-name">${esc(t('cat.' + c))}</span></button>`).join('')}
      </div>
    </section>
    <div class="b-actions"><button type="button" class="k-btn k-btn--quiet" id="open-saved">${ic('usb', 'b-icon-sm')}
      ${esc(t('fb.saved.link'))}</button></div>`;
  view.querySelectorAll('[data-role]').forEach(b => b.addEventListener('click', () => {
    S.role = S.role === b.dataset.role ? '' : b.dataset.role;
    view.querySelectorAll('[data-role]').forEach(x => x.setAttribute('aria-checked', String(x.dataset.role === S.role)));
  }));
  view.querySelectorAll('[data-cat]').forEach(b => b.addEventListener('click', () => {
    S.category = b.dataset.cat;
    S.prepared = null;
    render2();
  }));
  $('#open-saved').addEventListener('click', renderSavedPick);
}
function render2() { S.step = 2; render(); focusView(); $('#words')?.focus(); }

/* ---------- 2. Words ---------- */
function renderWords() {
  setStep(2);
  const idea = S.category === 'idea';
  view.innerHTML = `
    <section class="b-section">
      <label class="k-field">
        <span class="b-label">${ic(S.category, 'b-icon-sm')} ${esc(t(idea ? 'fb.words.idea' : 'fb.words'))}</span>
        <textarea id="words" class="b-textarea k-selectable" maxlength="2000" spellcheck="false"
          placeholder="${esc(t('hint.' + S.category))}">${esc(S.description)}</textarea>
        <span class="k-field-hint" style="display:flex;justify-content:space-between;gap:1rem">
          <span>${esc(t('fb.words.note'))}</span><span class="b-count" id="count"></span></span>
      </label>
    </section>
    ${idea ? '' : `<section class="b-section">
      <h2 class="b-label" id="often-l">${esc(t('fb.often'))}</h2>
      <div class="b-chips" role="radiogroup" aria-labelledby="often-l">
        ${['once', 'sometimes', 'always'].map(o => `<button type="button" class="k-chip" data-often="${o}"
          aria-pressed="${S.howOften === o}">${esc(t('often.' + o))}</button>`).join('')}
      </div></section>`}
    <div class="b-actions">
      <button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button>
      <span class="b-spacer"></span>
      <button type="button" class="k-btn k-btn--primary" id="next">${esc(t('fb.next'))}</button>
    </div>`;
  const ta = $('#words');
  const count = () => { $('#count').textContent = `${ta.value.length} / 2000`; };
  ta.addEventListener('input', () => { S.description = ta.value; S.prepared = null; count(); });
  count();
  view.querySelectorAll('[data-often]').forEach(b => b.addEventListener('click', () => {
    S.howOften = S.howOften === b.dataset.often ? '' : b.dataset.often;
    S.prepared = null;
    view.querySelectorAll('[data-often]').forEach(x => x.setAttribute('aria-pressed', String(x.dataset.often === S.howOften)));
  }));
  $('#back').addEventListener('click', () => { S.step = 1; render(); focusView(); });
  $('#next').addEventListener('click', () => { S.step = 3; render(); focusView(); });
}

/* ---------- 3. Picture ---------- */
function renderPicture() {
  setStep(3);
  const has = !!S.shot;
  view.innerHTML = `
    <section class="b-section">
      <h2 class="k-h2">${esc(t('fb.shot'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('fb.shot.optional'))}</p>
    </section>
    <section class="b-section">
      ${has ? `
        <div class="b-tools" role="toolbar">
          <button type="button" class="k-btn" id="cover" aria-pressed="false">${ic('cover', 'b-icon-sm')} ${esc(t('fb.shot.cover'))}</button>
          <button type="button" class="k-btn" id="undo" ${S.shot.covers.length ? '' : 'disabled'}>${ic('undo', 'b-icon-sm')} ${esc(t('fb.shot.undo'))}</button>
          <span class="b-spacer" style="flex:1"></span>
          <button type="button" class="k-btn k-btn--quiet" id="remove">${esc(t('fb.shot.remove'))}</button>
        </div>
        <div class="b-banner b-banner--warn" style="margin:1rem 0 0">${icon('alert')}<span>${esc(t('fb.shot.warn'))}</span></div>
        <p class="b-note" id="cover-hint" hidden>${esc(t('fb.shot.covering'))}</p>
        <div class="b-canvas-wrap is-off" id="wrap"></div>
        <div class="b-consent"><label class="k-check"><input type="checkbox" id="consent" ${S.shot.consent ? 'checked' : ''}>
          <span>${esc(t('fb.shot.consent'))}</span></label></div>` : `
        <div class="b-drop">
          ${ic('picture')}
          <p class="b-note">${esc(t('fb.shot.how'))}</p>
          <p class="b-note"><strong>${esc(t('fb.shot.warn'))}</strong></p>
          <label class="k-btn"><input type="file" id="pick" accept="image/png,image/jpeg" class="k-visually-hidden">
            ${esc(t('fb.shot.choose'))}</label>
        </div>`}
    </section>
    <div class="b-actions">
      <button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button>
      <span class="b-spacer"></span>
      <button type="button" class="k-btn k-btn--primary" id="next" ${has && !S.shot.consent ? 'disabled' : ''}>
        ${esc(t(has ? 'fb.check' : 'fb.skip'))}</button>
    </div>`;
  $('#back').addEventListener('click', () => { S.step = 2; render(); focusView(); });
  $('#next').addEventListener('click', () => { S.step = 4; render(); focusView(); });
  if (!has) {
    $('#pick').addEventListener('change', e => loadPicture(e.target.files[0]));
    return;
  }
  const wrap = $('#wrap');
  wrap.append(S.shot.canvas);
  drawShot();
  $('#consent').addEventListener('change', e => {
    S.shot.consent = e.target.checked;
    S.prepared = null;
    $('#next').disabled = !S.shot.consent;
  });
  $('#remove').addEventListener('click', () => { S.shot = null; S.prepared = null; render(); });
  $('#undo').addEventListener('click', () => {
    S.shot.covers.pop(); S.shot.consent = false; S.prepared = null; render();
  });
  const coverBtn = $('#cover');
  const setCovering = on => {
    S.shot.covering = on;
    coverBtn.setAttribute('aria-pressed', String(on));
    coverBtn.classList.toggle('k-btn--primary', on);
    wrap.classList.toggle('is-off', !on);
    $('#cover-hint').hidden = !on;
  };
  setCovering(!!S.shot.covering);
  coverBtn.addEventListener('click', () => setCovering(!S.shot.covering));
}

async function loadPicture(file) {
  if (!file) return;
  try {
    const bmp = await createImageBitmap(file);
    const scale = Math.min(1, MAX_PX / Math.max(bmp.width, bmp.height));
    const w = Math.max(1, Math.round(bmp.width * scale)), h = Math.max(1, Math.round(bmp.height * scale));
    const base = document.createElement('canvas');
    base.width = w; base.height = h;
    base.getContext('2d').drawImage(bmp, 0, 0, w, h);
    bmp.close?.();
    const canvas = document.createElement('canvas');
    canvas.width = w; canvas.height = h;
    canvas.setAttribute('aria-label', t('fb.shot'));
    S.shot = { base, canvas, covers: [], consent: false, covering: false };
    attachCovering(canvas);
    S.prepared = null;
    render();
  } catch {
    toast({ title: t('fb.shot.bad'), kind: 'error' });
  }
}

function drawShot(extra) {
  const { base, canvas, covers } = S.shot;
  const g = canvas.getContext('2d');
  g.drawImage(base, 0, 0);
  g.fillStyle = '#000';
  for (const r of extra ? [...covers, extra] : covers) g.fillRect(r.x, r.y, r.w, r.h);
}

// Drag a box over anything private; it is painted black into the picture itself before it is shown and sent.
function attachCovering(canvas) {
  const active = () => S.shot?.canvas === canvas && S.shot.covering;
  let start = null;
  const at = e => {
    const b = canvas.getBoundingClientRect();
    return { x: (e.clientX - b.left) * canvas.width / b.width, y: (e.clientY - b.top) * canvas.height / b.height };
  };
  const rect = (a, b) => ({ x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) });
  canvas.addEventListener('pointerdown', e => {
    if (!active()) return;
    start = at(e); canvas.setPointerCapture(e.pointerId);
  });
  canvas.addEventListener('pointermove', e => { if (start) drawShot(rect(start, at(e))); });
  canvas.addEventListener('pointerup', e => {
    if (!start) return;
    const r = rect(start, at(e));
    start = null;
    if (r.w > 3 && r.h > 3) {
      S.shot.covers.push(r);
      S.shot.consent = false; // a changed picture needs a new look
      S.prepared = null;
      if ($('#consent')) $('#consent').checked = false;
      if ($('#next')) $('#next').disabled = true;
      if ($('#undo')) $('#undo').disabled = false;
    }
    drawShot();
  });
}

function canvasBlob(canvas, type, q) { return new Promise(res => canvas.toBlob(res, type, q)); }
function blobBase64(blob) {
  return new Promise((res, rej) => {
    const r = new FileReader();
    r.onload = () => res(String(r.result).split(',')[1]);
    r.onerror = rej;
    r.readAsDataURL(blob);
  });
}
async function shotPayload() {
  if (!S.shot) return null;
  drawShot();
  let blob = await canvasBlob(S.shot.canvas, 'image/png');
  let type = 'image/png';
  if (blob.size > MAX_BYTES) { blob = await canvasBlob(S.shot.canvas, 'image/jpeg', 0.85); type = 'image/jpeg'; }
  return { type, width: S.shot.canvas.width, height: S.shot.canvas.height, data: await blobBase64(blob) };
}

/* ---------- 4. Check and send ---------- */
async function prepare() {
  const body = {
    category: S.category, role: S.role, how_often: S.category === 'idea' ? '' : S.howOften, language: getLang(),
    description: S.basicsOnly ? '' : S.description, include_system: S.includeSystem,
    screenshot: S.basicsOnly ? null : await shotPayload(), screenshot_consent: !S.basicsOnly && !!S.shot?.consent,
  };
  S.prepared = await api('/api/feedback/v1/prepare', { method: 'POST', body, timeout: 45000 });
}

async function renderCheck() {
  setStep(4);
  if (!S.prepared) {
    view.innerHTML = `<div class="b-actions" role="status"><span class="k-progress is-indeterminate"><span></span></span>
      <span class="b-note">${esc(t('fb.preparing'))}</span></div>`;
    try { await prepare(); } catch (e) { return showError(e, () => { S.step = 3; render(); }); }
  }
  drawCheck(S.prepared.payload, { canToggle: true, id: S.prepared.id, bytes: S.prepared.bytes });
}

function hiddenWords(hidden) {
  const byLabel = new Map(); // "uuid" and "id" read the same: count them together
  for (const [k, n] of Object.entries(hidden || {})) {
    if (!(n > 0)) continue;
    const label = t('hide.' + k) === 'hide.' + k ? t('hide.other') : t('hide.' + k);
    byLabel.set(label, (byLabel.get(label) || 0) + n);
  }
  const parts = [...byLabel].map(([label, n]) => `${n} × ${label}`);
  return parts.length ? t('fb.hidden', { list: parts.join(', ') }) : t('fb.hidden.none');
}

// Placeholders the scrubber wrote ("<phone>") are shown as marked words, so the person sees what was taken out.
function markHidden(text) {
  return esc(text).replace(/&lt;(computer|name|wifi|email|url|ip|mac|phone|id-number|number|secret|user|uuid|id|dashboard|private|drive|path)&gt;|kp-&lt;profile&gt;/g,
    (m, k) => `<span class="b-hide">${esc(t('hide.' + (k || 'profile')))}</span>`);
}

function fmtUptime(min) {
  if (min < 60) return t('fb.minutes', { n: min });
  return t('fb.hours', { h: Math.floor(min / 60), m: min % 60 });
}

// Hardware rows in a fixed, readable order; anything else the report has is shown under its own key.
const HW_ORDER = ['sys_vendor', 'product_name', 'product', 'cpu', 'cores', 'avx2', 'ram_gb', 'disk_gb', 'disk_free_gb',
  'firmware', 'secure_boot', 'graphics', 'wifi', 'sound', 'sound_cards', 'battery'];
function hardwareFacts(hw) {
  if (!hw || typeof hw !== 'object') return '';
  const rank = k => { const i = HW_ORDER.indexOf(k); return i < 0 ? 99 : i; };
  const rows = Object.entries(hw).filter(([k, v]) => k !== 'schema' && k !== 'source' && v !== null &&
    ['string', 'number', 'boolean'].includes(typeof v)).sort((a, b) => rank(a[0]) - rank(b[0])).slice(0, 16);
  return rows.map(([k, v]) => {
    const label = t('hw.' + k) === 'hw.' + k ? k.replace(/_/g, ' ') : t('hw.' + k);
    const unit = /_gb$/.test(k) && typeof v === 'number' ? ' GB' : '';
    return `<dt>${esc(label)}</dt><dd>${markHidden(typeof v === 'boolean' ? t(v ? 'yes' : 'no') : String(v) + unit)}</dd>`;
  }).join('');
}

function rawJSON(p) {
  const copy = JSON.parse(JSON.stringify(p));
  if (copy.screenshot?.data) copy.screenshot.data = `<${Math.round(copy.screenshot.data.length * 0.75 / 1024)} KB>`;
  return JSON.stringify(copy, null, 2);
}

function drawCheck(p, { canToggle, id, bytes, saved = false }) {
  const sys = p.system;
  const shot = p.screenshot ? `<figure class="b-shot" style="margin:1rem 0 0"><img alt="${esc(t('fb.shot'))}"
    src="data:${esc(p.screenshot.type)};base64,${p.screenshot.data}"></figure>` : '';
  const facts = [
    [t('fb.step1'), t('cat.' + p.category)],
    p.how_often ? [t('fb.often'), t('often.' + p.how_often)] : null,
    p.role ? [t('fb.who'), t('fb.role.' + p.role)] : null,
  ].filter(Boolean).map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join('');
  const sysPart = sys ? `
      <dl class="b-facts">
        <dt>${esc(t('fb.sys.version'))}</dt><dd class="k-num">${esc(sys.version)}${sys.commit ? ` <span class="b-mono">${esc(sys.commit)}</span>` : ''}</dd>
        <dt>${esc(t('fb.sys.channel'))}</dt><dd>${esc(t('ch.' + sys.channel))}</dd>
        <dt>${esc(t('fb.sys.update'))}</dt><dd>${esc(sys.update_state)}${sys.staged ? ` → ${esc(sys.staged)}` : ''}</dd>
        ${sys.mode ? `<dt>${esc(t('fb.sys.mode'))}</dt><dd>${esc(t('mode.' + sys.mode))}</dd>` : ''}
        <dt>${esc(t('fb.sys.linked'))}</dt><dd>${esc(t(sys.linked ? 'yes' : 'no'))}</dd>
        ${sys.session ? `<dt>${esc(t('fb.sys.session'))}</dt><dd>${esc(t('session.' + sys.session))}</dd>` : ''}
        <dt>${esc(t('fb.sys.uptime'))}</dt><dd class="k-num">${esc(fmtUptime(sys.uptime_minutes))}</dd>
        ${hardwareFacts(sys.hardware) ? `<dt>${esc(t('fb.sys.hardware'))}</dt><dd><dl class="b-facts">${hardwareFacts(sys.hardware)}</dl></dd>` : ''}
        <dt>${esc(t('fb.sys.failed'))}</dt><dd>${sys.failed_units.length ? sys.failed_units.map(markHidden).join(', ') : esc(t('fb.sys.none'))}</dd>
      </dl>
      <details class="b-more"><summary>${esc(t('fb.sys.journal'))}: ${esc(t('fb.journal.count', { n: sys.journal.length }))}</summary>
        <ul class="b-list">${sys.journal.map(j => `<li><span class="b-unit">${markHidden(j.unit)}</span>
          <span class="b-note k-num">${esc(j.time.replace('T', ' ').replace(':00Z', ' UTC'))}${j.count > 1 ? ` · ×${j.count}` : ''}</span><br>
          <span class="b-mono">${markHidden(j.message)}</span></li>`).join('') || `<li>${esc(t('fb.sys.none'))}</li>`}</ul>
      </details>` : `<p class="b-note">${esc(t('fb.attach.why'))}</p>`;

  view.innerHTML = `
    <section class="b-section">
      <h2 class="k-h2">${esc(t('fb.check'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('fb.check.lede'))}</p>
    </section>
    ${!S.config.sending ? `<div class="b-banner b-banner--warn" style="margin-top:1rem">${ic('usb')}<span>${esc(t('fb.nosend'))}</span></div>` : ''}
    <article class="b-slip" style="margin-top:1rem" aria-label="${esc(t('fb.check'))}">
      <div class="b-slip-part">
        <div class="b-slip-title">${esc(t('fb.part.yours'))}</div>
        <dl class="b-facts" style="margin-bottom:1rem">${facts}</dl>
        <div class="b-words" data-empty="${esc(t('fb.nowords'))}">${markHidden(p.description)}</div>
        ${shot}
      </div>
      <div class="b-tear" role="separator"></div>
      <div class="b-slip-part ${sys ? '' : 'b-off'}">
        <div class="b-slip-title"><span>${esc(t('fb.part.computer'))}</span>
          ${canToggle ? `<label class="k-check" style="min-height:auto"><input type="checkbox" id="attach" ${sys ? 'checked' : ''}>
            <small>${esc(t('fb.attach'))}</small></label>` : ''}</div>
        ${sysPart}
        <p class="b-hidden-note">${icon('check')}<span>${esc(hiddenWords(p.hidden))}</span></p>
        <details class="b-more"><summary>${esc(t('fb.raw'))}</summary>
          <p class="b-note">${esc(t('fb.raw.note'))}</p>
          <pre class="b-raw b-mono k-selectable">${esc(rawJSON(p))}</pre></details>
      </div>
      <div class="b-slip-foot"><span>${esc(t('fb.size', { id: (id || p.id).slice(0, 8), kb: Math.max(1, Math.round(bytes / 1024)) }))}</span>
        <span>${esc(p.created.replace('T', ' ').slice(0, 16))}</span></div>
    </article>
    <p class="b-note" style="margin-top:1rem">${esc(t('fb.where'))}</p>
    ${needsConsent(p) ? `
    <section class="b-consent-box" aria-labelledby="cons-t">
      <h3 class="k-h2" id="cons-t">${esc(t('fb.consent.title'))}</h3>
      <p>${esc(t(p.screenshot ? 'fb.consent.body' : 'fb.consent.words'))}</p>
      <label class="k-field"><span class="k-field-label">${esc(t(S.config.mode === 'school' ? 'fb.consent.pin.admin' : 'fb.consent.pin.guardian'))}</span>
        <input class="k-input" id="consent-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="64"></label>
      <p class="k-field-error" id="consent-err" role="alert" hidden></p>
      ${saved ? '' : `<button type="button" class="k-btn k-btn--quiet" id="basics">${esc(t('fb.consent.basics'))}</button>`}
    </section>` : ''}
    ${S.basicsOnly && !saved ? `<div class="b-banner" style="margin-top:1rem">${icon('info')}<span>${esc(t('fb.basics.note'))}
      <button type="button" class="k-btn k-btn--quiet" id="basics-back" style="margin-top:.5rem">${esc(t('fb.basics.back'))}</button></span></div>` : ''}
    <div class="b-actions">
      <button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button>
      <span class="b-spacer"></span>
      ${saved ? '' : `<button type="button" class="k-btn" id="save">${ic('usb', 'b-icon-sm')} ${esc(t('fb.save'))}</button>`}
      ${S.config.sending ? `<button type="button" class="k-btn k-btn--primary" id="send">${ic('send', 'b-icon-sm')} ${esc(t('fb.send'))}</button>` : ''}
    </div>`;
  $('#back').addEventListener('click', () => {
    if (saved) { S.saved = null; S.step = 1; } else S.step = 3;
    if (S.basicsOnly) { S.basicsOnly = false; S.prepared = null; }
    render(); focusView();
  });
  $('#basics')?.addEventListener('click', () => { S.basicsOnly = true; S.prepared = null; renderCheck(); });
  $('#basics-back')?.addEventListener('click', () => { S.basicsOnly = false; S.prepared = null; renderCheck(); });
  $('#attach')?.addEventListener('change', async e => {
    S.includeSystem = e.target.checked;
    S.prepared = null;
    renderCheck();
  });
  $('#save')?.addEventListener('click', saveToUSB);
  $('#send')?.addEventListener('click', saved ? sendSaved : send);
}

function busyButton(btn, key) {
  if (!btn) return () => {};
  const html = btn.innerHTML;
  btn.disabled = true;
  btn.textContent = t(key);
  return () => { btn.disabled = false; btn.innerHTML = html; };
}

// The report holds the person's words or a picture: a guardian or the school admin enters the PIN first (B1).
function needsConsent(p) { return !!(p && ((p.description || '').trim() || p.screenshot)); }

// The PIN from the check step, or null after saying it is missing.
function consentPIN() {
  const input = $('#consent-pin');
  if (!input) return '';
  const pin = input.value.trim();
  if (!pin) { consentError({ code: 'consent_required' }); input.focus(); return null; }
  return pin;
}
function consentError(e) {
  const box = $('#consent-err');
  if (!box) return false;
  let text;
  if (e.code === 'pin_wrong') text = e.data?.attempts_left != null ? t('err.pin_wrong_left', { n: e.data.attempts_left }) : t('err.pin_wrong');
  else if (e.code === 'rate_limited' && e.data?.retry_after) text = t('err.pin_locked', { n: Math.max(1, Math.ceil(e.data.retry_after / 60)) });
  else if (e.code === 'consent_required' || e.code === 'policyd_unavailable') text = t('err.' + e.code);
  else return false;
  box.textContent = text; box.hidden = false;
  $('#consent-pin')?.select();
  return true;
}

// POST that keeps the error body (attempts_left, retry_after); returns the Response for files.
async function post(path, body, { raw = false } = {}) {
  const res = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), cache: 'no-store' });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw Object.assign(new Error(data.error || res.statusText), { code: data.error, data, status: res.status });
  }
  return raw ? res : res.json();
}

async function send() {
  const pin = consentPIN();
  if (pin === null) return;
  const done = busyButton($('#send'), 'fb.sending');
  try {
    const r = await post('/api/feedback/v1/send', { id: S.prepared.id, sha256: S.prepared.sha256, ...(pin ? { guardian_pin: pin } : {}) });
    renderDone({ issue: r.issue, duplicate: r.duplicate });
  } catch (e) {
    done();
    if (e.code === 'not_prepared') { S.prepared = null; toast({ title: t('err.not_prepared'), kind: 'warn' }); return renderCheck(); }
    if (consentError(e)) return;
    showError(e);
  }
}

async function saveToUSB() {
  const pin = consentPIN();
  if (pin === null) return;
  const done = busyButton($('#save'), 'fb.saving');
  const { id, sha256, file_name: name } = S.prepared;
  try {
    const res = await post('/api/feedback/v1/file', { id, sha256, ...(pin ? { guardian_pin: pin } : {}) }, { raw: true });
    const blob = await res.blob();
    if (window.showSaveFilePicker) {
      let handle;
      try {
        handle = await window.showSaveFilePicker({ suggestedName: name, startIn: 'desktop',
          types: [{ description: 'Khoj OS feedback', accept: { 'application/json': ['.json'] } }] });
      } catch (e) { done(); if (e.name === 'AbortError') return; throw e; }
      const w = await handle.createWritable();
      await w.write(blob);
      await w.close();
    } else {
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = name;
      document.body.append(a);
      a.click();
      setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 2000);
    }
    renderDone({ savedName: name });
  } catch (e) {
    done();
    if (e.code === 'not_prepared') { S.prepared = null; toast({ title: t('err.not_prepared'), kind: 'warn' }); return renderCheck(); }
    if (consentError(e)) return;
    toast({ title: e.code === 'exam_mode' ? t('err.exam_mode') : t('err.save'), kind: 'error' });
  }
}

function errorText(e) {
  const c = e?.code || '';
  if (c.startsWith('rejected_')) return t('err.rejected');
  const k = 'err.' + c;
  return t(k) !== k ? t(k) : t('err.generic');
}

function showError(e, back) {
  toast({ title: errorText(e), kind: 'error', timeout: 9000 });
  if (back && !S.prepared) back();
}

/* ---------- Done ---------- */
function renderDone({ issue, duplicate, savedName }) {
  setStep(0);
  view.innerHTML = `
    <section class="b-done" role="status">
      <span class="b-done-mark">${savedName ? ic('usb') : icon('check')}</span>
      <h2 class="k-h1">${esc(t(savedName ? 'fb.saved' : 'fb.sent'))}</h2>
      <p class="k-lede" style="margin:0">${esc(t(savedName ? 'fb.saved.body' : 'fb.sent.body'))}</p>
      ${issue ? `<p class="b-note">${esc(t('fb.sent.ref'))}</p><p class="b-ref">${esc(String(issue))}</p>` : ''}
      ${duplicate ? `<p class="b-note">${esc(t('fb.sent.dup'))}</p>` : ''}
      ${savedName ? `<p class="b-note">${esc(t('fb.saved.name'))}</p><p class="b-mono k-selectable">${esc(savedName)}</p>` : ''}
      <div class="b-actions">
        <button type="button" class="k-btn" id="again">${esc(t('fb.again'))}</button>
        <a class="k-btn k-btn--primary" href="http://127.0.0.1:8730/" id="home">${esc(t('fb.home'))}</a>
      </div>
    </section>`;
  $('#again').addEventListener('click', reset);
  focusView();
}

function reset() {
  Object.assign(S, { step: 1, category: '', howOften: '', description: '', shot: null, includeSystem: true, basicsOnly: false, prepared: null, saved: null });
  render(); focusView();
}

/* ---------- A report saved on a USB stick ---------- */
function renderSavedPick() {
  setStep(0);
  view.innerHTML = `
    <section class="b-section">
      <h2 class="k-h2">${esc(t('fb.file.title'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('fb.file.lede'))}</p>
      <div class="b-drop" style="margin-top:1rem">${ic('file')}
        <label class="k-btn k-btn--primary"><input type="file" id="pick-file" accept=".json,application/json" class="k-visually-hidden">
          ${esc(t('fb.file.choose'))}</label></div>
    </section>
    <div class="b-actions"><button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button></div>`;
  $('#back').addEventListener('click', () => { S.step = 1; render(); focusView(); });
  $('#pick-file').addEventListener('change', async e => {
    const f = e.target.files[0];
    if (!f) return;
    try {
      if (f.size > 7 * 1024 * 1024) throw new Error('size');
      const text = await f.text();
      const file = JSON.parse(text);
      if (file.kind !== 'khoj-feedback-file' || !file.payload || file.payload.kind !== 'khoj-feedback') throw new Error('kind');
      S.saved = { text, payload: file.payload };
      setStep(4);
      drawCheck(file.payload, { canToggle: false, id: file.payload.id, bytes: text.length, saved: true });
      applyI18n(view);
    } catch {
      toast({ title: t('fb.file.bad'), kind: 'error' });
    }
  });
}

async function sendSaved() {
  const pin = consentPIN();
  if (pin === null) return;
  const done = busyButton($('#send'), 'fb.sending');
  try {
    const data = await post('/api/feedback/v1/send-file', { file: S.saved.text, ...(pin ? { guardian_pin: pin } : {}) });
    renderDone({ issue: data.issue, duplicate: data.duplicate });
  } catch (e) {
    done();
    if (consentError(e)) return;
    const bad = e.code === 'bad_checksum' || e.code === 'bad_file';
    toast({ title: bad ? t('fb.file.bad') : errorText(e), kind: 'error', timeout: 9000 });
  }
}

/* ---------- Exam mode ---------- */
function renderExam() {
  setStep(0);
  view.innerHTML = `<div class="b-banner b-banner--warn">${ic('rules')}<span><strong>${esc(t('fb.exam'))}</strong>${esc(t('fb.exam.body'))}</span></div>`;
}

/* ---------- Start ---------- */
async function start() {
  $('#steps').setAttribute('aria-label', t('fb.steps'));
  try { S.config = await api('/api/feedback/v1/config'); } catch { /* keep the defaults: save to USB still works */ }
  render();
}
onLang(() => {
  $('#steps').setAttribute('aria-label', t('fb.steps'));
  if (S.saved && S.step === 4) drawCheck(S.saved.payload, { canToggle: false, id: S.saved.payload.id, bytes: S.saved.text.length, saved: true });
  else if (S.step === 4 && S.prepared) drawCheck(S.prepared.payload, { canToggle: true, id: S.prepared.id, bytes: S.prepared.bytes });
  else if (S.step >= 1 && S.step <= 3) render();
  applyI18n(view);
});
start();
