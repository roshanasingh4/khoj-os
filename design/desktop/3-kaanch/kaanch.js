// Kaanch mockups. Each HTML file sets data-screen, data-theme and data-lang on <body>;
// this script paints the wallpaper, the icon set and the screen from one string table.
(function () {
  const B = document.body;
  const screenName = B.dataset.screen;
  const theme = B.dataset.theme;
  const lang = B.dataset.lang;
  const dark = theme === 'dark';
  const compact = innerWidth < 1200;
  if (compact) B.classList.add('compact');
  B.classList.add(theme);
  if (B.dataset.fx === 'low') B.classList.add('lowfx');
  document.documentElement.lang = lang;

  /* ---------------- strings ---------------- */
  const S = {
    en: {
      browser: 'Browser', books: 'Books', ask: 'Ask', wiki: 'Wikipedia', python: 'Python', blocks: 'Blocks', files: 'Files', settings: 'Settings', calc: 'Calculator', notes: 'Notes',
      atlas: 'Atlas', paint: 'Paint', typing: 'Typing', clock: 'Clock',
      time: dark ? '7:40 pm' : '4:35 pm', timeBig: dark ? '7:40' : '4:35', date: 'Tue, 8 Dec', dateLong: 'Tuesday, 8 December',
      left: dark ? '20 min left' : '1 h 25 min left', leftLong: dark ? '20 minutes of computer time left' : '1 hour 25 minutes of computer time left',
      until: dark ? 'The computer locks at 8:00 pm' : 'Today until 6:00 pm', leftLock: 'Computer time left today',
      leftLockVal: dark ? '20 min, until 8:00 pm' : '1 h 25 min, until 6:00 pm',
      bookTitle: 'Science, Class 7', chapter: 'Chapter 1', chapterName: 'Nutrition in Plants', q: 'photosynthesis', results: '1 of 4',
      contents: 'Contents', searchTab: 'Search', inBook: '4 results in this book',
      hits: [
        ['Chapter 1', 'p. 3', 'Using the energy of sunlight, leaves make food. This process is called <mark>photosynthesis</mark>.'],
        ['Chapter 1', 'p. 3', 'During <mark>photosynthesis</mark>, plants also give out oxygen.'],
        ['Chapter 1', 'p. 5', 'Leaves of other colours also carry out <mark>photosynthesis</mark>.'],
        ['Chapter 10', 'p. 112', 'Oxygen released in <mark>photosynthesis</mark> is used by animals.'],
      ],
      pageH: 'How do plants make their food?',
      pageP1: 'Green plants make their own food. The leaves take in carbon dioxide from the air, and the roots bring up water from the soil. Using the energy of sunlight, the green pigment chlorophyll helps turn these into food. This process is called <mark class="cur">photosynthesis</mark>.',
      pageP2: 'During <mark>photosynthesis</mark>, plants also give out oxygen, which almost every living thing needs to breathe.',
      figCap: 'Fig. 1.2 Sunlight, water and carbon dioxide reach the leaf. Food and oxygen are made.',
      actH: 'Activity 1.1', actP: 'Cover part of a leaf on a potted plant with black paper. After two days, test the leaf with iodine and compare both parts.',
      page: 'Page 3',
      askQ: 'Why do green plants need sunlight?',
      askA1: 'Plants use the energy of sunlight to make food. In the leaves, <b>chlorophyll</b> traps sunlight and uses it to turn water and carbon dioxide into food. This is called <b>photosynthesis</b>.',
      askA2: 'Oxygen is given out at the same time. Without sunlight a plant cannot make new food, so it slowly uses up what it has stored.',
      citeT: 'Science, Class 7', citeS: 'Chapter 1, Nutrition in Plants, page 3', openPage: 'Open page',
      fromBooks: 'Answered from the NCERT books on this computer', composer: 'Ask about your books', sugg: ['Explain with an example', 'Quiz me on this', 'Say it in Hindi'], newChat: 'New question',
      lsearch: 'Search apps, books and settings', pinned: 'All apps', recentH: 'Continue where you left off', showAll: 'Show all',
      recent: [['books', 'Science, Class 7', 'Chapter 1, page 3'], ['python', 'shapes.py', 'Edited 20 minutes ago'], ['notes', 'Homework, Tuesday', 'Edited at 3:10 pm']],
      user: 'Aarav', userSub: 'Class 7, student account', lock: 'Lock', power: 'Power',
      wifi: 'Wi-Fi', wifiSub: 'Home Wi-Fi', bt: 'Bluetooth', btSub: 'Off', night: 'Night light', nightSub: dark ? 'On until 7:00 am' : 'Starts at 7:00 pm',
      focus: 'Study focus', focusSub: 'Hides alerts', language: 'Language', bright: 'Brightness', vol: 'Sound',
      battery: '82%, about 3 h left', kbd: 'Hindi keys: Inscript',
      notifications: 'Notifications', clearAll: 'Clear all', month: 'December 2026', today: 'Today',
      days: ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su'],
      n: [
        ['time', 'Computer time', 'now', dark ? '20 minutes left today' : '1 hour 25 minutes left today', dark ? 'Save your work. The computer locks at 8:00 pm.' : 'The computer locks at 6:00 pm. A parent can add more time.', 'Ask a parent for more time'],
        ['books', 'Books', '3:58 pm', 'New book: Mathematics, Class 7', 'Copied from the school lab server. It works offline.', ''],
        ['notes', 'Notes', '3:10 pm', 'Science homework for Wednesday', 'Write five lines on photosynthesis, with a drawing of a leaf.', ''],
        ['settings', 'Updates', '9:02 am', 'Khoj OS is up to date', 'Security fixes were installed last night. Nothing else to do.', ''],
      ],
      searchSettings: 'Search settings',
      sNav: [['wifi', '#2D6FE0', 'Wi-Fi and internet'], ['bt', '#3B82F6', 'Bluetooth'], ['display', '#7C5CE0', 'Display and wallpaper'], ['volume', '#E0508C', 'Sound'], ['globe', '#E59A1A', 'Language and keyboard'], ['shield', '#0D9488', 'Parental controls'], ['user', '#E5772A', 'People'], ['refresh', '#22A06B', 'Updates'], ['disk', '#6B7280', 'Storage'], ['info', '#6B7280', 'About this computer']],
      pinH: 'Parental controls are locked', pinS: 'Enter the parent PIN to change hours, limits and apps.', pinForgot: 'Forgot the PIN? Use the recovery code from setup.',
      pcH: 'Parental controls', pcS: 'Choose when Aarav can use this computer and which apps open.',
      unlocked: 'Unlocked with the parent PIN', lockNow: 'Lock',
      runH: 'Run hours', runS: 'The computer only starts inside these hours.', edit: 'Edit hours',
      wd: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'], axis: ['6 am', '9', '12 pm', '3', '6', '9 pm'],
      limH: 'Daily limit', limS: 'Total time across all apps.', school: 'School days', schoolS: 'Monday to Friday', weekend: 'Weekends and holidays', weekendS: 'From the school calendar',
      warn: 'Warn 10 minutes before', warnS: 'Shows a reminder to save work', hm: (h, m) => `${h} h${m ? ` ${m} min` : ''}`,
      instH: 'Install lock', instS: 'Ask for the parent PIN to install or remove apps', pinChange: 'Change PIN',
      appsH: 'Allowed apps', appsS: 'Turned off apps stay installed but will not open.',
      appRows: [['browser', 'Browser', 'Safe search', 1], ['books', 'Books', 'All classes', 1], ['ask', 'Ask', 'From your books', 1], ['wiki', 'Wikipedia', 'Offline copy', 1], ['python', 'Python', 'Always', 1], ['blocks', 'Blocks', 'Always', 1], ['paint', 'Paint', 'Weekends only', 1], ['typing', 'Typing', 'Always', 1], ['games', 'Games', 'Off', 0], ['atlas', 'Atlas', 'Always', 1]],
    },
    hi: {
      browser: 'ब्राउज़र', books: 'किताबें', ask: 'पूछें', wiki: 'विकिपीडिया', python: 'पायथन', blocks: 'ब्लॉक्स', files: 'फ़ाइलें', settings: 'सेटिंग्स', calc: 'कैलकुलेटर', notes: 'नोट्स',
      atlas: 'एटलस', paint: 'पेंट', typing: 'टाइपिंग', clock: 'घड़ी',
      time: dark ? 'शाम 7:40' : 'शाम 4:35', timeBig: dark ? '7:40' : '4:35', date: 'मंगल, 8 दिसंबर', dateLong: 'मंगलवार, 8 दिसंबर',
      left: dark ? '20 मिनट बाकी' : '1 घंटा 25 मिनट बाकी', leftLong: dark ? 'कंप्यूटर का 20 मिनट समय बाकी' : 'कंप्यूटर का 1 घंटा 25 मिनट समय बाकी',
      until: dark ? 'रात 8:00 बजे कंप्यूटर लॉक होगा' : 'आज शाम 6:00 बजे तक', leftLock: 'आज कंप्यूटर का बाकी समय',
      leftLockVal: dark ? '20 मिनट, रात 8:00 बजे तक' : '1 घंटा 25 मिनट, शाम 6:00 बजे तक',
      bookTitle: 'विज्ञान, कक्षा 7', chapter: 'अध्याय 1', chapterName: 'पादपों में पोषण', q: 'प्रकाश संश्लेषण', results: '4 में से 1',
      contents: 'विषय सूची', searchTab: 'खोज', inBook: 'इस किताब में 4 नतीजे',
      hits: [
        ['अध्याय 1', 'पृ. 3', 'सूर्य के प्रकाश की ऊर्जा से पत्तियाँ भोजन बनाती हैं। इसे <mark>प्रकाश संश्लेषण</mark> कहते हैं।'],
        ['अध्याय 1', 'पृ. 3', '<mark>प्रकाश संश्लेषण</mark> के समय पादप ऑक्सीजन छोड़ते हैं।'],
        ['अध्याय 1', 'पृ. 5', 'दूसरे रंग की पत्तियाँ भी <mark>प्रकाश संश्लेषण</mark> करती हैं।'],
        ['अध्याय 10', 'पृ. 112', '<mark>प्रकाश संश्लेषण</mark> से निकली ऑक्सीजन जंतु लेते हैं।'],
      ],
      pageH: 'पादप अपना भोजन कैसे बनाते हैं?',
      pageP1: 'हरे पादप अपना भोजन स्वयं बनाते हैं। पत्तियाँ हवा से कार्बन डाइऑक्साइड लेती हैं और जड़ें मिट्टी से पानी ऊपर लाती हैं। सूर्य के प्रकाश की ऊर्जा से हरा वर्णक क्लोरोफ़िल इन्हें भोजन में बदलता है। इस प्रक्रम को <mark class="cur">प्रकाश संश्लेषण</mark> कहते हैं।',
      pageP2: '<mark>प्रकाश संश्लेषण</mark> के समय पादप ऑक्सीजन भी छोड़ते हैं, जो लगभग सभी सजीवों को साँस लेने के लिए चाहिए।',
      figCap: 'चित्र 1.2 पत्ती तक सूर्य का प्रकाश, पानी और कार्बन डाइऑक्साइड पहुँचते हैं। भोजन और ऑक्सीजन बनते हैं।',
      actH: 'क्रियाकलाप 1.1', actP: 'गमले के पौधे की एक पत्ती का कुछ भाग काले कागज़ से ढक दें। दो दिन बाद आयोडीन से जाँचें और दोनों भागों की तुलना करें।',
      page: 'पृष्ठ 3',
      askQ: 'हरे पादपों को सूर्य का प्रकाश क्यों चाहिए?',
      askA1: 'पादप सूर्य के प्रकाश की ऊर्जा से भोजन बनाते हैं। पत्तियों में <b>क्लोरोफ़िल</b> प्रकाश को सोखता है और पानी व कार्बन डाइऑक्साइड को भोजन में बदलता है। इसे <b>प्रकाश संश्लेषण</b> कहते हैं।',
      askA2: 'इसी समय ऑक्सीजन निकलती है। प्रकाश के बिना पादप नया भोजन नहीं बना पाता और धीरे-धीरे जमा भोजन खर्च करता है।',
      citeT: 'विज्ञान, कक्षा 7', citeS: 'अध्याय 1, पादपों में पोषण, पृष्ठ 3', openPage: 'पृष्ठ खोलें',
      fromBooks: 'इस कंप्यूटर में रखी NCERT किताबों से उत्तर', composer: 'अपनी किताबों के बारे में पूछें', sugg: ['उदाहरण से समझाएँ', 'इस पर सवाल पूछें', 'अंग्रेज़ी में बताएँ'], newChat: 'नया सवाल',
      lsearch: 'ऐप, किताबें और सेटिंग्स खोजें', pinned: 'सभी ऐप', recentH: 'जहाँ छोड़ा था, वहीं से', showAll: 'सब देखें',
      recent: [['books', 'विज्ञान, कक्षा 7', 'अध्याय 1, पृष्ठ 3'], ['python', 'shapes.py', '20 मिनट पहले बदली'], ['notes', 'गृहकार्य, मंगलवार', 'दोपहर 3:10 पर बदला']],
      user: 'आरव', userSub: 'कक्षा 7, विद्यार्थी खाता', lock: 'लॉक', power: 'पावर',
      wifi: 'वाई-फ़ाई', wifiSub: 'Home Wi-Fi', bt: 'ब्लूटूथ', btSub: 'बंद', night: 'नाइट लाइट', nightSub: dark ? 'सुबह 7:00 तक चालू' : 'शाम 7:00 से',
      focus: 'पढ़ाई का समय', focusSub: 'सूचनाएँ छिपाता है', language: 'भाषा', bright: 'चमक', vol: 'आवाज़',
      battery: '82%, लगभग 3 घंटे बाकी', kbd: 'हिंदी कीबोर्ड: इनस्क्रिप्ट',
      notifications: 'सूचनाएँ', clearAll: 'सब हटाएँ', month: 'दिसंबर 2026', today: 'आज',
      days: ['सोम', 'मंगल', 'बुध', 'गुरु', 'शुक्र', 'शनि', 'रवि'],
      n: [
        ['time', 'कंप्यूटर का समय', 'अभी', dark ? 'आज 20 मिनट बाकी' : 'आज 1 घंटा 25 मिनट बाकी', dark ? 'अपना काम सहेज लें। रात 8:00 बजे कंप्यूटर लॉक होगा।' : 'शाम 6:00 बजे कंप्यूटर लॉक होगा। माता-पिता समय बढ़ा सकते हैं।', 'और समय माँगें'],
        ['books', 'किताबें', '3:58', 'नई किताब: गणित, कक्षा 7', 'स्कूल लैब के सर्वर से आई। बिना इंटरनेट चलती है।', ''],
        ['notes', 'नोट्स', '3:10', 'बुधवार का विज्ञान गृहकार्य', 'प्रकाश संश्लेषण पर पाँच पंक्तियाँ लिखें, पत्ती का चित्र भी बनाएँ।', ''],
        ['settings', 'अपडेट', '9:02', 'Khoj OS अप-टू-डेट है', 'कल रात सुरक्षा सुधार लग गए। और कुछ नहीं करना है।', ''],
      ],
      searchSettings: 'सेटिंग्स खोजें',
      sNav: [['wifi', '#2D6FE0', 'वाई-फ़ाई और इंटरनेट'], ['bt', '#3B82F6', 'ब्लूटूथ'], ['display', '#7C5CE0', 'डिस्प्ले और वॉलपेपर'], ['volume', '#E0508C', 'आवाज़'], ['globe', '#E59A1A', 'भाषा और कीबोर्ड'], ['shield', '#0D9488', 'अभिभावक नियंत्रण'], ['user', '#E5772A', 'लोग'], ['refresh', '#22A06B', 'अपडेट'], ['disk', '#6B7280', 'स्टोरेज'], ['info', '#6B7280', 'इस कंप्यूटर के बारे में']],
      pinH: 'अभिभावक नियंत्रण लॉक है', pinS: 'घंटे, सीमा और ऐप बदलने के लिए अभिभावक PIN डालें।', pinForgot: 'PIN भूल गए? सेटअप के समय मिला रिकवरी कोड डालें।',
      pcH: 'अभिभावक नियंत्रण', pcS: 'तय करें कि आरव कब कंप्यूटर चला सकता है और कौन-से ऐप खुलेंगे।',
      unlocked: 'अभिभावक PIN से खुला है', lockNow: 'लॉक करें',
      runH: 'चलने के घंटे', runS: 'कंप्यूटर सिर्फ़ इन्हीं घंटों में चालू होता है।', edit: 'घंटे बदलें',
      wd: ['सोम', 'मंगल', 'बुध', 'गुरु', 'शुक्र', 'शनि', 'रवि'], axis: ['सुबह 6', '9', 'दोपहर 12', '3', '6', 'रात 9'],
      limH: 'रोज़ की सीमा', limS: 'सभी ऐप का कुल समय।', school: 'स्कूल के दिन', schoolS: 'सोमवार से शुक्रवार', weekend: 'छुट्टी और सप्ताहांत', weekendS: 'स्कूल कैलेंडर के अनुसार',
      warn: '10 मिनट पहले बताएँ', warnS: 'काम सहेजने की याद दिलाता है', hm: (h, m) => `${h} घंटे${m ? ` ${m} मिनट` : ''}`,
      instH: 'इंस्टॉल लॉक', instS: 'ऐप इंस्टॉल करने या हटाने के लिए अभिभावक PIN माँगें', pinChange: 'PIN बदलें',
      appsH: 'चलने वाले ऐप', appsS: 'बंद किए गए ऐप इंस्टॉल रहते हैं, पर खुलते नहीं।',
      appRows: [['browser', 'ब्राउज़र', 'सुरक्षित खोज', 1], ['books', 'किताबें', 'सभी कक्षाएँ', 1], ['ask', 'पूछें', 'किताबों से', 1], ['wiki', 'विकिपीडिया', 'ऑफ़लाइन कॉपी', 1], ['python', 'पायथन', 'हमेशा', 1], ['blocks', 'ब्लॉक्स', 'हमेशा', 1], ['paint', 'पेंट', 'सिर्फ़ सप्ताहांत', 1], ['typing', 'टाइपिंग', 'हमेशा', 1], ['games', 'गेम', 'बंद', 0], ['atlas', 'एटलस', 'हमेशा', 1]],
    },
  };
  const t = S[lang];

  /* ---------------- line glyphs (24 grid) ---------------- */
  const G = {
    wifi: '<path d="M2.6 9.2a14 14 0 0 1 18.8 0"/><path d="M5.6 12.6a9.4 9.4 0 0 1 12.8 0"/><path d="M8.7 15.9a4.8 4.8 0 0 1 6.6 0"/><circle cx="12" cy="19.2" r="1.3" class="fill"/>',
    volume: '<path d="M4 9.4h3.4L12 5.6v12.8l-4.6-3.8H4z" class="fill"/><path d="M15.6 9.2a4 4 0 0 1 0 5.6"/><path d="M18.2 6.6a7.8 7.8 0 0 1 0 10.8"/>',
    battery: '<rect x="2.6" y="7.2" width="17" height="9.6" rx="2.8"/><path d="M21.6 10.6v2.8"/><rect x="4.6" y="9.2" width="11" height="5.6" rx="1.3" class="fill"/>',
    bell: '<path d="M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 1.8h-15z"/><path d="M10 20.5a2.2 2.2 0 0 0 4 0"/>',
    search: '<circle cx="10.8" cy="10.8" r="6.3"/><path d="M15.6 15.6l4.6 4.6"/>',
    left: '<path d="M14.5 5.5L8 12l6.5 6.5"/>', right: '<path d="M9.5 5.5L16 12l-6.5 6.5"/>',
    up: '<path d="M6 14.5L12 8.5l6 6"/>', down: '<path d="M6 9.5l6 6 6-6"/>',
    min: '<path d="M6 12h12"/>', max: '<path d="M14 5.5h4.5V10"/><path d="M10 18.5H5.5V14"/><path d="M18.5 5.5L13.5 10.5"/><path d="M5.5 18.5l5-5"/>',
    close: '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11"/>',
    mic: '<rect x="9" y="3.5" width="6" height="11" rx="3"/><path d="M5.8 11.5a6.2 6.2 0 0 0 12.4 0"/><path d="M12 17.8v2.7"/>',
    send: '<path d="M12 19V5.5"/><path d="M6.5 11L12 5.5l5.5 5.5"/>',
    lock: '<rect x="5" y="10.5" width="14" height="9.5" rx="2.4"/><path d="M8.3 10.5V8a3.7 3.7 0 0 1 7.4 0v2.5"/>',
    unlock: '<rect x="5" y="10.5" width="14" height="9.5" rx="2.4"/><path d="M8.3 10.5V8a3.7 3.7 0 0 1 7.2-1.2"/>',
    power: '<path d="M12 3.8v7.5"/><path d="M7.2 6.6a7.3 7.3 0 1 0 9.6 0"/>',
    bt: '<path d="M7 7.5l10 9-5 4V3.5l5 4-10 9"/>',
    moon: '<path d="M19 14.5A7.5 7.5 0 0 1 9.5 5a7.5 7.5 0 1 0 9.5 9.5z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.8v2M12 19.2v2M2.8 12h2M19.2 12h2M5.5 5.5l1.4 1.4M17.1 17.1l1.4 1.4M5.5 18.5l1.4-1.4M17.1 6.9l1.4-1.4"/>',
    focus: '<path d="M12 6.5C10 5 7 4.6 3.6 5.1v12.8c3.4-.5 6.4 0 8.4 1.5 2-1.5 5-2 8.4-1.5V5.1C17 4.6 14 5 12 6.5z"/><path d="M12 6.5v12.9"/>',
    check: '<path d="M5.5 12.5l4 4 9-9"/>', plus: '<path d="M12 6v12M6 12h12"/>', minus: '<path d="M6 12h12"/>',
    gear: '<circle cx="12" cy="12" r="3.2"/><path d="M12 3.2l1.6 2.3 2.7-.7.6 2.8 2.7.9-.8 2.7 1.9 2.1-2.2 1.7.4 2.8-2.8.2-1.1 2.6-2.5-1.3-2.5 1.3-1.1-2.6-2.8-.2.4-2.8-2.2-1.7 1.9-2.1-.8-2.7 2.7-.9.6-2.8 2.7.7z"/>',
    display: '<rect x="3" y="4.5" width="18" height="12" rx="2.2"/><path d="M9 20h6M12 16.5V20"/>',
    globe: '<circle cx="12" cy="12" r="8.6"/><path d="M3.4 12h17.2"/><path d="M12 3.4c2.4 2.5 3.5 5.4 3.5 8.6s-1.1 6.1-3.5 8.6c-2.4-2.5-3.5-5.4-3.5-8.6s1.1-6.1 3.5-8.6z"/>',
    shield: '<path d="M12 3.2l7 2.8v5.4c0 4.4-3 7.8-7 9.4-4-1.6-7-5-7-9.4V6z"/><path d="M8.8 12l2.3 2.3 4.2-4.4"/>',
    user: '<circle cx="12" cy="8.5" r="3.8"/><path d="M4.8 20c.9-3.9 3.8-6 7.2-6s6.3 2.1 7.2 6"/>',
    refresh: '<path d="M19 12a7 7 0 1 1-2.1-5"/><path d="M19.2 4.2v3.8h-3.8"/>',
    disk: '<rect x="3.5" y="5" width="17" height="14" rx="2.6"/><path d="M3.5 13.5h17"/><circle cx="16.8" cy="16.3" r=".9" class="fill"/>',
    info: '<circle cx="12" cy="12" r="8.6"/><path d="M12 11v5.4"/><circle cx="12" cy="7.8" r="1.1" class="fill"/>',
    book: '<path d="M5 4.5h10.5A3.5 3.5 0 0 1 19 8v11.5H8.5A3.5 3.5 0 0 1 5 16z"/><path d="M5 16a3.5 3.5 0 0 1 3.5-3.5H19"/>',
    sparkle: '<path d="M12 3.5l2 6.5 6.5 2-6.5 2-2 6.5-2-6.5-6.5-2 6.5-2z" class="fill"/>',
    pencil: '<path d="M4.5 19.5l1-4.2L15.8 5a2 2 0 0 1 2.9 0l.3.3a2 2 0 0 1 0 2.9L8.7 18.5z"/><path d="M13.8 7l3.2 3.2"/>',
    hourglass: '<path d="M7 3.8h10M7 20.2h10M8 3.8c0 4.4 8 4.4 8 8.2s-8 3.8-8 8.2M16 3.8c0 4.4-8 4.4-8 8.2s8 3.8 8 8.2"/>',
  };
  const g = (n, cls = '') => `<svg class="i ${cls}" viewBox="0 0 24 24" aria-hidden="true">${G[n]}</svg>`;

  /* ---------------- app icon set (64 grid) ---------------- */
  const SQ = 'M32 2.5c19.6 0 29.5 9.9 29.5 29.5S51.6 61.5 32 61.5 2.5 51.6 2.5 32 12.4 2.5 32 2.5z';
  const gear = (() => {
    let d = ''; const n = 9;
    for (let i = 0; i < n * 2; i++) {
      const a0 = (i / (n * 2)) * Math.PI * 2 - Math.PI / 2, a1 = ((i + 1) / (n * 2)) * Math.PI * 2 - Math.PI / 2;
      const r = i % 2 ? 15 : 19.5, w = i % 2 ? 0 : 0.06;
      const p = (a, rr) => `${(32 + rr * Math.cos(a)).toFixed(2)} ${(32 + rr * Math.sin(a)).toFixed(2)}`;
      d += (i ? 'L' : 'M') + p(a0 + w, r) + 'L' + p(a1 - w, r);
    }
    return d + 'Z';
  })();
  const grad = (id, a, b, x2 = 0, y2 = 1) => `<linearGradient id="${id}" x1="0" y1="0" x2="${x2}" y2="${y2}"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient>`;
  const sheen = `<path d="${SQ}" fill="url(#sheen)"/><path d="${SQ}" fill="none" stroke="rgba(255,255,255,.35)" stroke-width="1"/>`;
  const tile = (id, body) => `<symbol id="ic-${id}" viewBox="0 0 64 64"><path d="${SQ}" fill="url(#g-${id})"/>${body}${sheen}</symbol>`;
  const defs = `
  <defs>
    <linearGradient id="sheen" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".28"/><stop offset=".5" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#000" stop-opacity=".08"/></linearGradient>
    ${grad('g-books', '#FFCB52', '#E8741A')}${grad('g-ask', '#2F6CE0', '#0B2A66', 1, 1)}${grad('g-wiki', '#FFFFFF', '#DDE1E8')}
    ${grad('g-python', '#2B3A5C', '#121A2E')}${grad('g-blocks', '#9A6BFF', '#5A23C8', 1, 1)}${grad('g-files', '#5CC0FA', '#1D74D6')}
    ${grad('g-settings', '#A4ACBA', '#596274')}${grad('g-calc', '#33C28F', '#0B7F60', 1, 1)}${grad('g-notes', '#FFF6CF', '#FFDF6E')}
    ${grad('g-atlas', '#4CD2B4', '#0E7C86', 1, 1)}${grad('g-paint', '#FF7A8A', '#D62E5C', 1, 1)}${grad('g-typing', '#4E5A70', '#262D3B')}${grad('g-clock', '#FFB547', '#F06A2A', 1, 1)}${grad('g-games', '#FF8A5B', '#E0433B', 1, 1)}
    ${grad('kbg', '#1446A0', '#0B2A66', 1, 1)}${grad('knorth', '#2DD4BF', '#0D9488')}
  </defs>
  <symbol id="ic-browser" viewBox="0 0 64 64"><circle cx="32" cy="32" r="29.5" fill="url(#kbg)"/><circle cx="32" cy="32" r="22.5" fill="none" stroke="#fff" stroke-opacity=".92" stroke-width="2.6"/><g fill="#fff" fill-opacity=".92"><rect x="30.7" y="5" width="2.6" height="5.6" rx="1.3"/><rect x="30.7" y="53.4" width="2.6" height="5.6" rx="1.3"/><rect x="5" y="30.7" width="5.6" height="2.6" rx="1.3"/><rect x="53.4" y="30.7" width="5.6" height="2.6" rx="1.3"/></g><g transform="rotate(35 32 32)"><path d="M32 13 L37.5 32 L26.5 32 Z" fill="url(#knorth)"/><path d="M32 51 L37.5 32 L26.5 32 Z" fill="#E6EEF9"/></g><circle cx="32" cy="32" r="3.2" fill="#0B2A66" stroke="#fff" stroke-width="1.4"/><circle cx="32" cy="32" r="29.5" fill="url(#sheen)"/></symbol>
  ${tile('books', '<path d="M12.5 20.5c7-2.4 13.2-1.8 19.5 2.3v22.7c-6.3-4-12.5-4.7-19.5-2.3z" fill="#fff"/><path d="M51.5 20.5c-7-2.4-13.2-1.8-19.5 2.3v22.7c6.3-4 12.5-4.7 19.5-2.3z" fill="#FFF3DD"/><path d="M41 19.6v11l3.2-2.3 3.2 2.3V19.4c-2.1-.2-4.2-.1-6.4.2z" fill="#0D9488"/><path d="M16.5 27.5c4-1 8-.7 11.5 1M16.5 33c4-1 8-.7 11.5 1M16.5 38.5c4-1 8-.7 11.5 1" stroke="#F2A541" stroke-width="1.6" stroke-linecap="round" fill="none"/>')}
  ${tile('ask', '<path d="M18 15.5h28a6.5 6.5 0 0 1 6.5 6.5v15a6.5 6.5 0 0 1-6.5 6.5H31l-9.5 7.5v-7.5H18a6.5 6.5 0 0 1-6.5-6.5V22a6.5 6.5 0 0 1 6.5-6.5z" fill="#fff"/><path d="M32 19.5l2.6 7.9 7.9 2.6-7.9 2.6-2.6 7.9-2.6-7.9-7.9-2.6 7.9-2.6z" fill="url(#knorth)"/>')}
  ${tile('wiki', '<g fill="none" stroke="#3A404C" stroke-width="2.2" stroke-linecap="round"><circle cx="32" cy="32" r="19"/><ellipse cx="32" cy="32" rx="8.5" ry="19"/><path d="M13 32h38M16.5 22h31M16.5 42h31"/></g><path d="M32 13a19 19 0 0 1 17.5 9H40.5C39.3 17.5 36 13.8 32 13z" fill="#0D9488"/><path d="M14.5 42h9.3c1.4 4.6 4.4 8.2 8.2 9A19 19 0 0 1 14.5 42z" fill="#E59A1A"/>')}
  ${tile('python', '<path d="M17 22l10 9-10 9" stroke="#FFD54A" stroke-width="4.4" stroke-linecap="round" stroke-linejoin="round" fill="none"/><path d="M31 41.5h15" stroke="#6FA8FF" stroke-width="4.4" stroke-linecap="round"/><circle cx="48" cy="19" r="3" fill="#6FA8FF"/><circle cx="41" cy="19" r="3" fill="#FFD54A"/>')}
  ${tile('blocks', '<path d="M14 30h8.5a3.5 3.5 0 0 1 7 0H36a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H16a2 2 0 0 1-2-2z" fill="#fff"/><path d="M28 15h8.5a3.5 3.5 0 0 1 7 0H48a2 2 0 0 1 2 2v11.5H43.5a3.5 3.5 0 0 0-7 0H28z" fill="#FFB547"/><path d="M41 33.5h7a2 2 0 0 1 2 2v10.5a2 2 0 0 1-2 2h-7z" fill="#C9B2FF"/>')}
  ${tile('files', '<path d="M12 20a4 4 0 0 1 4-4h10l4.5 4.5H48a4 4 0 0 1 4 4V27H12z" fill="#fff" fill-opacity=".72"/><path d="M12 25.5h40v18a4.5 4.5 0 0 1-4.5 4.5h-31a4.5 4.5 0 0 1-4.5-4.5z" fill="#fff"/><path d="M12 31h40" stroke="#BFE3FB" stroke-width="1.2"/>')}
  ${tile('settings', `<path d="${gear}" fill="#fff"/><circle cx="32" cy="32" r="8" fill="url(#g-settings)"/><circle cx="32" cy="32" r="3" fill="#fff"/>`)}
  ${tile('calc', '<g fill="#fff"><rect x="14" y="14" width="16" height="16" rx="4.5" fill-opacity=".95"/><rect x="34" y="14" width="16" height="16" rx="4.5" fill-opacity=".95"/><rect x="14" y="34" width="16" height="16" rx="4.5" fill-opacity=".95"/><rect x="34" y="34" width="16" height="16" rx="4.5" fill="#FFD54A"/></g><g stroke="#0B7F60" stroke-width="2.6" stroke-linecap="round"><path d="M22 18.5v7M18.5 22h7M38.5 22h7M18.8 38.8l6.4 6.4M25.2 38.8l-6.4 6.4"/><path d="M38.5 40h7M38.5 44.2h7" stroke="#7A4B00"/></g>')}
  ${tile('notes', '<path d="M2.5 32C2.5 12.4 12.4 2.5 32 2.5s29.5 9.9 29.5 29.5V18H2.5z" fill="none"/><path d="M8 14.5c4-6 12-8.3 24-8.3s20 2.3 24 8.3z" fill="#F2A33A"/><g stroke="#C59A3E" stroke-width="1.6" stroke-linecap="round"><path d="M15 26h34M15 34h34M15 42h22"/></g><path d="M41 47.5l1.2-5 10-10a2.2 2.2 0 0 1 3.1 3.1l-10 10z" fill="#1446A0"/>')}
  ${tile('atlas', '<path d="M14 19l11-4 14 5 11-4v29l-11 4-14-5-11 4z" fill="#fff" fill-opacity=".95"/><path d="M25 15v29M39 20v29" stroke="#9EE6D6" stroke-width="1.4"/><circle cx="33" cy="29" r="4.5" fill="#E5484D"/><path d="M33 33.5l-3.2-4.2h6.4z" fill="#E5484D"/>')}
  ${tile('paint', '<path d="M32 12c-11 0-20 8.5-20 19 0 8 6 10 9 8 3-2 5-1 5.5 2 .8 5 3.3 8 9.5 7 9.5-1.5 16-9 16-17.5C52 20 43 12 32 12z" fill="#fff"/><circle cx="23" cy="26" r="3.6" fill="#1D74D6"/><circle cx="32" cy="21" r="3.6" fill="#F2A33A"/><circle cx="41.5" cy="25.5" r="3.6" fill="#0D9488"/><circle cx="43" cy="35.5" r="3.6" fill="#7C5CE0"/>')}
  ${tile('typing', '<rect x="10" y="20" width="44" height="26" rx="5" fill="#fff" fill-opacity=".96"/><g fill="#4E5A70"><rect x="15" y="25" width="5" height="4.5" rx="1"/><rect x="22" y="25" width="5" height="4.5" rx="1"/><rect x="29" y="25" width="5" height="4.5" rx="1"/><rect x="36" y="25" width="5" height="4.5" rx="1"/><rect x="43" y="25" width="6" height="4.5" rx="1"/><rect x="15" y="32" width="5" height="4.5" rx="1"/><rect x="22" y="32" width="5" height="4.5" rx="1"/><rect x="29" y="32" width="5" height="4.5" rx="1" fill="#0D9488"/><rect x="36" y="32" width="5" height="4.5" rx="1"/><rect x="43" y="32" width="6" height="4.5" rx="1"/><rect x="21" y="39" width="22" height="3.6" rx="1.2"/></g>')}
  ${tile('clock', '<circle cx="32" cy="32" r="19" fill="#fff"/><path d="M32 20v12l8 5" stroke="#1D2129" stroke-width="3.2" stroke-linecap="round" fill="none"/><circle cx="32" cy="32" r="2.4" fill="#F06A2A"/>')}
  ${tile('games', '<path d="M21 22h22c6 0 10 5 11 12l1 6c.6 4-3.6 6.4-6.6 3.8L43 39H21l-5.4 4.8c-3 2.6-7.2.2-6.6-3.8l1-6c1-7 5-12 11-12z" fill="#fff"/><path d="M21 27v8M17 31h8" stroke="#E0433B" stroke-width="2.6" stroke-linecap="round"/><circle cx="41" cy="28.5" r="2.4" fill="#1D74D6"/><circle cx="46" cy="33.5" r="2.4" fill="#0D9488"/>')}
  <symbol id="launch" viewBox="0 0 30 30"><rect x="3" y="3" width="10.5" height="10.5" rx="3.6" fill="currentColor"/><rect x="16.5" y="3" width="10.5" height="10.5" rx="5.25" fill="url(#knorth)"/><rect x="3" y="16.5" width="10.5" height="10.5" rx="3.6" fill="currentColor"/><rect x="16.5" y="16.5" width="10.5" height="10.5" rx="3.6" fill="currentColor"/></symbol>
  <symbol id="leaf" viewBox="0 0 200 118">
    <rect width="200" height="118" fill="${dark ? '#1B2433' : '#EAF4FB'}"/>
    <circle cx="26" cy="24" r="11" fill="#FFC233"/><g stroke="#FFC233" stroke-width="2" stroke-linecap="round"><path d="M26 6v4M26 38v4M8 24h4M40 24h4M13.5 11.5l3 3M35.5 33.5l3 3M13.5 36.5l3-3M35.5 14.5l3-3"/></g>
    <path d="M44 34l34 22" stroke="#E5A100" stroke-width="2" stroke-dasharray="4 3"/><path d="M74 51l6 6-8 1" fill="none" stroke="#E5A100" stroke-width="2"/>
    <path d="M70 92c10-34 40-52 92-58-4 44-34 70-84 66z" fill="#3BA55C"/><path d="M78 98c22-20 46-38 80-60" stroke="#2A7F45" stroke-width="2" fill="none"/>
    <path d="M110 74c6-6 12-11 18-15M98 84c5-3 10-6 14-10M124 64c8-2 14-4 18-6" stroke="#2A7F45" stroke-width="1.4" fill="none"/>
    <text x="150" y="20" font-family="Anek Latin" font-size="11" font-weight="600" fill="${dark ? '#9DBCFF' : '#1446A0'}">CO₂</text><path d="M160 24c-6 6-10 12-12 18" stroke="${dark ? '#9DBCFF' : '#1446A0'}" stroke-width="1.6" fill="none"/>
    <text x="38" y="112" font-family="Anek Latin" font-size="11" font-weight="600" fill="${dark ? '#7FD3FF' : '#1D74D6'}">H₂O</text><path d="M62 108c6-2 10-5 14-10" stroke="${dark ? '#7FD3FF' : '#1D74D6'}" stroke-width="1.6" fill="none"/>
    <text x="170" y="104" font-family="Anek Latin" font-size="11" font-weight="600" fill="#0D9488">O₂</text><path d="M150 84c6 6 12 10 18 12" stroke="#0D9488" stroke-width="1.6" fill="none"/>
  </symbol>`;
  const ic = (n) => `<svg class="ic" viewBox="0 0 64 64" aria-hidden="true"><use href="#ic-${n}"/></svg>`;

  /* ---------------- wallpaper: Sahyadri, painted in layers ---------------- */
  function rng(seed) { return () => { seed |= 0; seed = (seed + 0x6D2B79F5) | 0; let x = Math.imul(seed ^ (seed >>> 15), 1 | seed); x = (x + Math.imul(x ^ (x >>> 7), 61 | x)) ^ x; return ((x ^ (x >>> 14)) >>> 0) / 4294967296; }; }
  // A ridge line as heights every 10 units; mesa clamps the tops flat, like the Deccan plateaus.
  function ridgeY(base, amp, seed, mesa, W = 1600) {
    const r = rng(seed);
    const waves = [0, 1, 2, 3].map((k) => ({ f: (0.0016 + r() * 0.002) * (k + 1) * 1.6, p: r() * 6.28, a: amp / (k + 1.2) }));
    const top = base - amp * mesa, ys = [];
    for (let x = 0; x <= W + 10; x += 10) {
      let y = base;
      for (const w of waves) y -= w.a * Math.sin(x * w.f + w.p);
      y += (r() - 0.5) * amp * 0.06;
      if (mesa) y = Math.max(y, top);
      ys.push(y);
    }
    return ys;
  }
  const ridgePath = (ys, W = 1600, H = 900) => `M0 ${H} ` + ys.map((y, i) => `L${i * 10} ${y.toFixed(1)}`).join(' ') + ` L${W} ${H} Z`;
  const at = (ys, x) => ys[Math.max(0, Math.min(ys.length - 1, Math.round(x / 10)))];
  // A hill fort on the longest flat top of a ridge: walls with round bastions, in the ridge colour.
  function fort(ys, colour) {
    let best = [0, 0], run = 0;
    for (let i = 1; i < ys.length; i++) { if (Math.abs(ys[i] - ys[i - 1]) < 0.5) { run++; if (run > best[1] && i * 10 > 250 && i * 10 < 1350) best = [i - run, run]; } else run = 0; }
    const x0 = best[0] * 10 + 30, w = Math.min(best[1] * 10 - 60, 220), y = ys[best[0]] + 0.5;
    if (w < 80) return '';
    let d = `<g fill="${colour}"><rect x="${x0}" y="${y - 9}" width="${w}" height="10"/>`;
    for (let k = 0; k <= 4; k++) { const bx = x0 + (w * k) / 4; d += `<rect x="${bx - 6}" y="${y - 15}" width="12" height="16" rx="5"/>`; }
    d += `<rect x="${x0 + w * 0.42}" y="${y - 26}" width="${w * 0.16}" height="18" rx="2"/><path d="M${x0 + w * 0.5 - 8} ${y - 26} q8 -12 16 0z"/>`;
    for (let k = 0; k < Math.floor(w / 9); k++) d += `<rect x="${x0 + 3 + k * 9}" y="${y - 12}" width="5" height="4"/>`;
    return d + '</g>';
  }
  function wallpaper() {
    const W = 1600, H = 900;
    const P = dark ? {
      sky: ['#050A22', '#121A4E', '#2D2E72', '#5A3F86'],
      layers: ['#3A3D86', '#2D3175', '#232864', '#1A1F52', '#131742', '#0D1033', '#070A22'],
      mist: '#7E7FD6', mistO: 0.16,
    } : {
      sky: ['#6E9FDB', '#A8C6EA', '#E7DCE6', '#FFD9B0'],
      layers: ['#C7C3E0', '#A9AED8', '#8A93C9', '#6B78B6', '#4D5C9E', '#304286', '#1A2B6B'],
      mist: '#FFFFFF', mistO: 0.42,
    };
    const bases = [470, 520, 570, 625, 680, 745, 820];
    const amps = [60, 70, 62, 70, 64, 70, 58];
    const mesas = [0.55, 0.4, 0.6, 0.35, 0.5, 0, 0];
    let s = `<svg class="wall" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" preserveAspectRatio="xMidYMid slice" aria-hidden="true"><defs>
      <linearGradient id="sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${P.sky[0]}"/><stop offset=".38" stop-color="${P.sky[1]}"/><stop offset=".62" stop-color="${P.sky[2]}"/><stop offset=".82" stop-color="${P.sky[3]}"/></linearGradient>
      <radialGradient id="glow" cx="${dark ? .74 : .68}" cy="${dark ? .2 : .5}" r=".55"><stop offset="0" stop-color="${dark ? '#B9C4FF' : '#FFF1D6'}" stop-opacity="${dark ? .28 : .95}"/><stop offset=".35" stop-color="${dark ? '#7C7FE0' : '#FFD7A6'}" stop-opacity="${dark ? .12 : .45}"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></radialGradient>
      <linearGradient id="mist" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${P.mist}" stop-opacity="0"/><stop offset=".5" stop-color="${P.mist}" stop-opacity="${P.mistO}"/><stop offset="1" stop-color="${P.mist}" stop-opacity="0"/></linearGradient>
      <radialGradient id="lamp"><stop offset="0" stop-color="#FFD58A" stop-opacity=".9"/><stop offset="1" stop-color="#FFB040" stop-opacity="0"/></radialGradient>
      <linearGradient id="river" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${dark ? '#8E8FE6' : '#FFF4E2'}" stop-opacity="${dark ? .35 : .9}"/><stop offset="1" stop-color="${dark ? '#5050A8' : '#FFD6A6'}" stop-opacity="${dark ? .1 : .5}"/></linearGradient>
    </defs><rect width="${W}" height="${H}" fill="url(#sky)"/><rect width="${W}" height="${H}" fill="url(#glow)"/>`;
    if (dark) {
      const r = rng(7);
      for (let i = 0; i < 170; i++) { const x = r() * W, y = r() * 420, z = r(); s += `<circle cx="${x.toFixed(0)}" cy="${y.toFixed(0)}" r="${(0.5 + z * 1.1).toFixed(2)}" fill="#fff" opacity="${(0.25 + z * 0.6 * (1 - y / 520)).toFixed(2)}"/>`; }
      s += `<mask id="moon"><rect width="${W}" height="${H}" fill="#fff"/><circle cx="1206" cy="160" r="31" fill="#000"/></mask><radialGradient id="mglow"><stop offset="0" stop-color="#C9CCFF" stop-opacity=".22"/><stop offset="1" stop-color="#C9CCFF" stop-opacity="0"/></radialGradient><circle cx="1190" cy="170" r="110" fill="url(#mglow)"/><circle cx="1190" cy="170" r="34" fill="#F4F1FF" mask="url(#moon)"/>`;
    } else {
      s += `<circle cx="1088" cy="452" r="46" fill="#FFF7E8"/><circle cx="1088" cy="452" r="70" fill="#FFF2DA" opacity=".35"/>`;
      s += `<filter id="cl" x="-20%" y="-200%" width="140%" height="500%"><feGaussianBlur stdDeviation="7"/></filter><g fill="#fff" opacity=".6" filter="url(#cl)"><ellipse cx="300" cy="240" rx="230" ry="14"/><ellipse cx="430" cy="262" rx="170" ry="9"/><ellipse cx="220" cy="258" rx="90" ry="8"/><ellipse cx="1320" cy="300" rx="210" ry="10"/><ellipse cx="1240" cy="316" rx="120" ry="7"/></g>`;
      s += `<g fill="none" stroke="#3B4A82" stroke-width="2.2" stroke-linecap="round" opacity=".55"><path d="M860 330q8-7 15 0q7-7 15 0"/><path d="M900 352q6-5 11 0q6-5 11 0"/><path d="M836 362q5-4 9 0q5-4 9 0"/></g>`;
    }
    const ys = P.layers.map((c, i) => ridgeY(bases[i], amps[i], 11 + i * 17, mesas[i]));
    P.layers.forEach((c, i) => {
      s += `<path d="${ridgePath(ys[i])}" fill="${c}"/>`;
      if (i === 1) s += fort(ys[i], c);
      if (i < P.layers.length - 1) s += `<rect x="0" y="${bases[i] - 30}" width="${W}" height="110" fill="url(#mist)"/>`;
      if (dark && (i === 3 || i === 4)) {
        const r = rng(3 + i);
        for (let k = 0; k < 40; k++) {
          const x = 60 + r() * 1480, y0 = at(ys[i], x) + 10, y1 = at(ys[i + 1], x) - 8;
          if (y1 - y0 < 6) continue;
          const y = y0 + r() * Math.min(30, y1 - y0);
          s += `<circle cx="${x.toFixed(0)}" cy="${y.toFixed(0)}" r="8" fill="url(#lamp)" opacity=".8"/><circle cx="${x.toFixed(0)}" cy="${y.toFixed(0)}" r="1.3" fill="#FFE3A6"/>`;
        }
      }
    });
    return s + '</svg>';
  }
  function mica() {
    const w = wallpaper().replace('<rect width=', '<filter id="mb" x="0" y="0" width="1" height="1"><feGaussianBlur stdDeviation="36" edgeMode="duplicate"/></filter><g filter="url(#mb)"><rect width=').replace(/<\/svg>$/, '</g></svg>');
    return `url("data:image/svg+xml,${encodeURIComponent(w)}")`;
  }

  /* ---------------- pieces ---------------- */
  const apps = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'notes', 'calc', 'settings'];
  function ring(frac, size = 22, stroke = 3) {
    const r = (size - stroke) / 2, c = 2 * Math.PI * r, low = frac < 0.2;
    return `<svg class="ring" viewBox="0 0 ${size} ${size}" style="width:${size}px;height:${size}px"><circle cx="${size / 2}" cy="${size / 2}" r="${r}" fill="none" stroke="var(--track)" stroke-width="${stroke}"/><circle cx="${size / 2}" cy="${size / 2}" r="${r}" fill="none" stroke="${low ? 'var(--haldi)' : 'var(--north)'}" stroke-width="${stroke}" stroke-linecap="round" stroke-dasharray="${(c * frac).toFixed(1)} ${c.toFixed(1)}" transform="rotate(-90 ${size / 2} ${size / 2})"/></svg>`;
  }
  const frac = dark ? 0.13 : 0.57;
  function shelf(running, front, launchOn) {
    return `<nav class="shelf glass">
      <div class="launch ${launchOn ? 'on' : ''}"><svg viewBox="0 0 30 30" style="color:var(--text)"><use href="#launch"/></svg></div>
      <div class="sep"></div>
      ${apps.map((a) => `<div class="app ${running.includes(a) ? 'run' : ''} ${a === front ? 'front' : ''}">${ic(a)}</div>`).join('')}
    </nav>`;
  }
  function tray(active) {
    return `<div class="tray glass">
      <div class="chip status ${active === 'time' ? 'on' : ''}">${ring(frac)}</div>
      <div class="chip status ${active === 'qs' ? 'on' : ''}">${g('wifi')}${g('volume')}${g('battery')}<span class="pct">82%</span></div>
      <div class="chip lang">${lang === 'hi' ? '<b>हि</b>' : '<b>EN</b>'}</div>
      <div class="chip clock dot ${active === 'nc' ? 'on' : ''}"><span class="t">${t.time}</span><span class="d">${t.date}</span></div>
    </div>`;
  }
  function winCtl() { return `<div class="ctl"><span>${g('min')}</span><span>${g('max')}</span><span class="x">${g('close')}</span></div>`; }
  function booksWin(back) {
    return `<section class="win ${back ? 'back' : ''}" style="${compact ? 'left:10px;top:10px;width:660px;height:512px' : 'left:28px;top:26px;width:820px;height:574px'}">
      <header class="bar">
        <div class="title">${ic('books')}${t.books}</div>
        <span class="tb">${g('left')}</span><span class="tb dim">${g('right')}</span>
        <div class="crumb">${t.bookTitle}, ${t.chapter}</div>
        <div class="search focus" style="width:270px">${g('search')}<span class="q">${t.q}</span><span class="n">${t.results}</span><span class="step"><span>${g('up')}</span><span>${g('down')}</span></span></div>
        ${winCtl()}
      </header>
      <div class="body">
        <aside class="side" style="width:${compact ? 220 : 262}px">
          <div style="display:flex;gap:10px;align-items:center;padding:2px 4px 12px">
            <div class="cite" style="all:unset;display:block"><div class="cover" style="width:30px;height:40px;border-radius:3px 5px 5px 3px;background:linear-gradient(160deg,#F7C55A,#E0861C);box-shadow:inset 3px 0 0 rgba(0,0,0,.15),0 2px 4px rgba(0,0,0,.18)"></div></div>
            <div><b style="font-size:var(--body);font-weight:600;display:block">${t.bookTitle}</b><span style="font-size:var(--cap);color:var(--text-2)">NCERT</span></div>
          </div>
          <div class="seg" style="margin:0 2px 10px"><span>${t.contents}</span><span class="on">${t.searchTab}</span></div>
          <h4>${t.inBook}</h4>
          <div class="hits">${t.hits.map((h, i) => `<div class="hit ${i ? '' : 'sel'}"><div class="where">${h[0]}<span>${h[1]}</span></div>${h[2]}</div>`).join('')}</div>
        </aside>
        <div class="pagewell"><article class="page">
          <div class="kicker">${t.chapter}, ${t.chapterName}<span>${t.page}</span></div>
          <h2>${t.pageH}</h2>
          <p>${t.pageP1}</p>
          <div class="fig"><svg viewBox="0 0 200 118"><use href="#leaf"/></svg><div class="cap">${t.figCap}</div></div>
          <p>${t.pageP2}</p>
          <h3>${t.actH}</h3><p>${t.actP}</p>
        </article></div>
      </div>
    </section>`;
  }
  function askWin(back) {
    return `<section class="win ask ${back ? 'back' : ''}" style="${compact ? 'left:592px;top:52px;width:424px;height:476px' : 'left:770px;top:96px;width:520px;height:520px'}">
      <header class="bar"><div class="title">${ic('ask')}${t.ask}</div><div class="grow"></div><span class="btn">${g('plus')}${t.newChat}</span>${winCtl()}</header>
      <div class="chat">
        <div class="qbub">${t.askQ}</div>
        <div class="ans">
          <svg class="av ic" viewBox="0 0 64 64"><use href="#ic-ask"/></svg>
          <div class="txt"><p>${t.askA1}</p><p>${t.askA2}</p>
            <div class="cite"><div class="cover"></div><div class="meta"><b>${t.citeT}</b><span>${t.citeS}</span></div><span class="btn">${g('book')}${t.openPage}</span></div>
            <div class="note">${g('check')}${t.fromBooks}</div>
          </div>
        </div>
        <div class="sugg">${t.sugg.map((x) => `<span>${x}</span>`).join('')}</div>
      </div>
      <div class="composer"><span class="ph">${t.composer}</span><span class="round">${g('mic')}</span><span class="round go">${g('send')}</span></div>
    </section>`;
  }
  const desktopBase = (front = 'ask') => wallpaper() + booksWin(front !== 'books') + askWin(front !== 'ask');

  function launcher() {
    const all = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'notes', 'calc', 'settings', 'atlas', 'paint', 'typing', 'clock'];
    return `<div class="scrim"></div><div class="panel launcher glass strong">
      <div class="lsearch">${g('search')}<span class="caret"></span><span>${t.lsearch}</span><span class="kbd">Super</span></div>
      <div class="lhead"><h5>${t.pinned}</h5></div>
      <div class="grid">${all.map((a, i) => `<div class="g ${i === 1 ? 'sel' : ''}">${ic(a)}<span>${t[a]}</span></div>`).join('')}</div>
      <div class="lhead"><h5>${t.recentH}</h5><span>${t.showAll}</span></div>
      <div class="recent">${t.recent.map((r) => `<div class="r">${ic(r[0])}<div style="min-width:0"><b>${r[1]}</b><span>${r[2]}</span></div></div>`).join('')}</div>
      <div class="lfoot"><div class="who"><div class="avatar">${lang === 'hi' ? 'आ' : 'A'}</div><div>${t.user}<span>${t.userSub}</span></div></div>
        <span class="pbtn">${g('lock')}</span><span class="pbtn">${g('power')}</span></div>
    </div>`;
  }
  function quick() {
    const tileH = (k, cls, icn, a, b) => `<div class="tile ${cls}"><span class="k">${g(icn)}</span><div><b>${a}</b><span>${b}</span></div></div>`;
    return `<div class="panel qs glass strong">
      <div class="qrow">
        <div class="mod tiles">${tileH('w', 'on', 'wifi', t.wifi, t.wifiSub)}${tileH('b', '', 'bt', t.bt, t.btSub)}${tileH('n', dark ? 'on' : '', 'moon', t.night, t.nightSub)}</div>
        <div style="display:flex;flex-direction:column;gap:10px">
          <div class="mod">${tileH('f', 'teal on', 'focus', t.focus, t.focusSub)}</div>
          <div class="mod"><h6>${t.language}</h6><div class="seg"><span class="${lang === 'en' ? 'on' : ''}">English</span><span class="${lang === 'hi' ? 'on' : ''}" style="font-family:var(--hi)">हिंदी</span></div></div>
        </div>
      </div>
      <div class="mod"><h6>${t.bright}</h6><div class="slider"><div class="lane"><i style="width:${dark ? 46 : 72}%"></i>${g('sun')}</div><span class="val">${dark ? 46 : 72}%</span></div>
        <h6 style="margin-top:8px">${t.vol}</h6><div class="slider"><div class="lane"><i style="width:38%"></i>${g('volume')}</div><span class="val">38%</span></div></div>
      <div class="mod timeleft">${ring(frac, 46, 5)}<div><b>${t.leftLong}</b><span>${t.until}</span></div></div>
      <div class="qfoot"><div class="bat">${g('battery')}${t.battery}</div><span class="pbtn">${g('gear')}</span><span class="pbtn">${g('lock')}</span><span class="pbtn">${g('power')}</span></div>
    </div>`;
  }
  function notif() {
    const weeks = [[30, 1, 2, 3, 4, 5, 6], [7, 8, 9, 10, 11, 12, 13], [14, 15, 16, 17, 18, 19, 20], [21, 22, 23, 24, 25, 26, 27], [28, 29, 30, 31, 1, 2, 3]];
    const cal = `<div class="card cal"><div class="mh"><b>${t.month}</b><span>${t.dateLong}</span></div><table><tr>${t.days.map((d) => `<th>${d}</th>`).join('')}</tr>${weeks.map((w, wi) => `<tr>${w.map((d) => { const o = (wi === 0 && d > 20) || (wi === 4 && d < 7); const cls = o ? 'o' : d === 8 ? 't' : [11, 18, 24].includes(d) ? 'ev' : ''; return `<td class="${cls}">${d === 8 && !o ? `<span>${d}</span>` : d}</td>`; }).join('')}</tr>`).join('')}</table></div>`;
    const card = (n, i) => {
      const icon = n[0] === 'time' ? `<div style="width:34px;height:34px;display:grid;place-items:center;border-radius:11px;background:var(--north-soft)">${ring(frac, 24, 3.4)}</div>` : ic(n[0]);
      return `<div class="card ncard ">${icon}<div class="c"><div class="top"><b>${n[1]}</b><span>${n[2]}</span></div><h6>${n[3]}</h6><p>${n[4]}</p>${n[5] ? `<div class="acts"><span class="btn">${n[5]}</span></div>` : ''}</div></div>`;
    };
    return `<div class="panel nc glass strong">${cal}<div class="nhead"><b>${t.notifications}</b><span>${t.clearAll}</span></div>${t.n.map(card).join('')}</div>`;
  }
  function lock() {
    return wallpaper() + `<div class="lockdim"></div>
      <div class="lockclock"><div class="d">${t.dateLong}</div><div class="t">${t.timeBig}</div></div>
      <div class="lockuser"><div class="avatar">${lang === 'hi' ? 'आ' : 'A'}</div><div class="nm">${t.user}</div><div class="cls">${lang === 'hi' ? 'कक्षा 7' : 'Class 7'}</div>
        <div class="pw"><span class="ph">${lang === 'hi' ? 'पासवर्ड डालें' : 'Enter password'}</span><span class="go">${g('right')}</span></div>
        <div class="left glass strong">${ring(frac, 30, 4)}<div><b>${t.leftLock}</b><span>${t.leftLockVal}</span></div></div>
      </div>
      <div class="lockbar"><span class="lchip">${lang === 'hi' ? 'हि' : 'EN'}</span><span class="lchip">${g('wifi')}${g('battery')}82%</span><span class="pbtn">${g('power')}</span></div>`;
  }
  function settings(pin) {
    const pos = (h) => ((h - 6) / 16) * 100;
    const sched = [[[7, 8], [16, 20]], [[7, 8], [16, 20]], [[7, 8], [16, 20]], [[7, 8], [16, 20]], [[7, 8], [16, 21]], [[9, 12], [15, 20.5]], [[9, 13], [16, 19]]];
    const dur = (b) => b.reduce((s, [a, c]) => s + c - a, 0);
    const fmt = (h) => { const hh = Math.floor(h), mm = Math.round((h - hh) * 60); return t.hm(hh, mm); };
    const week = sched.map((b, i) => `<span class="dn ${i > 4 ? 'we' : ''}">${t.wd[i]}</span><div class="tr">${b.map(([a, c]) => `<i style="left:${pos(a)}%;width:${pos(c) - pos(a)}%"></i>`).join('')}</div><span class="tot">${fmt(dur(b))}</span>`).join('');
    const axis = `<span></span><div class="axis">${t.axis.map((a, i) => `<span style="left:${(i * 3 / 16) * 100}%;${i === 0 ? 'transform:none' : ''}">${a}</span>`).join('')}</div><span></span>`;
    return wallpaper() + `<section class="win settings" style="left:48px;top:14px;width:1270px;height:672px">
      <header class="bar"><div class="title">${ic('settings')}${t.settings}</div><div class="grow"></div>${winCtl()}</header>
      <div class="body">
        <aside class="side"><div class="search">${g('search')}<span>${t.searchSettings}</span></div>
          ${t.sNav.map(([i, c, n]) => `<div class="row ${i === 'shield' ? 'sel' : ''}"><span class="sico" style="background:${c}">${g(i)}</span>${n}</div>`).join('')}
        </aside>
        <div class="pane">${pin ? pinCard() : `
          <div class="phead"><span class="sico big" style="background:#0D9488">${g('shield')}</span><div><h1>${t.pcH}</h1><p>${t.pcS}</p></div>
            <div class="unlock">${g('unlock')}${t.unlocked}<span class="btn">${g('lock')}${t.lockNow}</span></div></div>
          <div class="cols">
            <div>
              <div class="group"><h3>${t.runH}<span>${t.edit}</span></h3><div class="sub">${t.runS}</div><div class="week">${axis}${week}</div></div>
            </div>
            <div>
              <div class="group"><h3>${t.limH}</h3><div class="sub" style="margin-bottom:2px">${t.limS}</div>
                <div class="limit"><div><b>${t.school}</b><span class="s">${t.schoolS}</span></div><div class="stepper"><span>${g('minus')}</span><b>${t.hm(2, 30)}</b><span>${g('plus')}</span></div></div>
                <div class="limit"><div><b>${t.weekend}</b><span class="s">${t.weekendS}</span></div><div class="stepper"><span>${g('minus')}</span><b>${t.hm(4, 0)}</b><span>${g('plus')}</span></div></div>
                <div class="limit"><div><b>${t.warn}</b><span class="s">${t.warnS}</span></div><span class="tog on"></span></div>
              </div>
              <div class="group"><h3>${t.instH}<span>${t.pinChange}</span></h3>
                <div class="srow"><div class="c"><b>${t.instS}</b></div><span class="tog on"></span></div>
              </div>
            </div>
          </div>
          <div class="group" style="margin-top:12px"><h3>${t.appsH}</h3><div class="sub" style="margin-bottom:2px">${t.appsS}</div>
            <div class="apps">${t.appRows.map(([i, n, s, on]) => `<div class="srow">${ic(i)}<div class="c"><b>${n}</b><span class="s">${s}</span></div><span class="tog ${on ? 'on' : ''}"></span></div>`).join('')}</div>
          </div>
        `}</div>
      </div>
    </section>`;
  }

  function pinCard() {
    return `<div class="pin"><span class="sico big" style="background:#0D9488">${g('shield')}</span>
      <h1>${t.pinH}</h1><p>${t.pinS}</p>
      <div class="boxes"><i class="f"></i><i class="f"></i><i class="cur"></i><i></i></div>
      <div class="pad">${[1, 2, 3, 4, 5, 6, 7, 8, 9, '', 0, '⌫'].map((k) => `<span class="${k === '' ? 'blank' : ''}">${k}</span>`).join('')}</div>
      <p class="forgot">${t.pinForgot}</p></div>`;
  }

  /* ---------------- compose ---------------- */
  let html = '';
  const running = ['browser', 'books', 'ask'];
  switch (screenName) {
    case 'desktop': html = desktopBase() + shelf(running, 'ask') + tray(); break;
    case 'launcher': html = desktopBase() + launcher() + shelf(running, 'ask', true) + tray(); break;
    case 'quick': html = desktopBase() + quick() + shelf(running, 'ask') + tray('qs'); break;
    case 'notifications': html = desktopBase() + notif() + shelf(running, 'ask') + tray('nc'); break;
    case 'lock': html = lock(); break;
    case 'pin': html = settings(true) + shelf([...running, 'settings'], 'settings') + tray(); break;
    case 'parental': html = settings() + shelf([...running, 'settings'], 'settings') + tray(); break;
  }
  document.getElementById('root').innerHTML = `<svg class="defs" aria-hidden="true">${defs}</svg><div class="screen">${html}</div>`;
  document.querySelector('.screen').style.setProperty('--mica', mica());
})();
