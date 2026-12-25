// Practice text for Marathi, Gujarati, Bengali, Tamil, Telugu and Kannada, written for Khoj OS. Each word and
// sentence is [as typed with Khoj phonetic, in the script]; the InScript lessons use the script side. School words
// follow i18n/glossary/<lang>.md. The tests check transliterate(roman, lang) === the script side for every pair.

export const INDIC_TEXT = {
  mr: {
    words: [
      ['aaee', 'आई'], ['baabaa', 'बाबा'], ['shaaLaa', 'शाळा'], ['pustak', 'पुस्तक'], ['vidyaarthee', 'विद्यार्थी'],
      ['shikShak', 'शिक्षक'], ['prashn', 'प्रश्न'], ['uttar', 'उत्तर'], ['dhaDaa', 'धडा'], ['saraav', 'सराव'],
      ['paaNee', 'पाणी'], ['ghar', 'घर'], ['jhaaD', 'झाड'], ['phool', 'फूल'], ['doodh', 'दूध'], ['bhaakaree', 'भाकरी'],
      ['aakaash', 'आकाश'], ['paaoos', 'पाऊस'], ['divas', 'दिवस'], ['mitra', 'मित्र'], ['maraaThee', 'मराठी'],
      ['mee', 'मी'], ['tumhee', 'तुम्ही'], ['naav', 'नाव'], ['kheL', 'खेळ'], ['mule', 'मुले'], ['sakaaL', 'सकाळ'],
      ['raatr', 'रात्र'], ['gaav', 'गाव'], ['aaMbaa', 'आंबा'], ['nadee', 'नदी'], ['maasaa', 'मासा'],
      ['pakShee', 'पक्षी'], ['maaMjar', 'मांजर'], ['kutraa', 'कुत्रा'], ['kaam', 'काम'],
    ],
    sentences: [
      ['mee roj shaaLet jaato.', 'मी रोज शाळेत जातो.'],
      ['aamachyaa gaavaat ek moThee nadee aahe.', 'आमच्या गावात एक मोठी नदी आहे.'],
      ['maajhe naav seemaa aahe.', 'माझे नाव सीमा आहे.'],
      ['paavasaaLyaat shetaat hirave gavat yete.', 'पावसाळ्यात शेतात हिरवे गवत येते.'],
      ['aajee aamhaalaa roj ek goShT saaMgate.', 'आजी आम्हाला रोज एक गोष्ट सांगते.'],
    ],
  },
  gu: {
    words: [
      ['maa', 'મા'], ['pitaa', 'પિતા'], ['shaaLaa', 'શાળા'], ['pustak', 'પુસ્તક'], ['vidyaarthee', 'વિદ્યાર્થી'],
      ['shikShak', 'શિક્ષક'], ['prashn', 'પ્રશ્ન'], ['javaab', 'જવાબ'], ['paaTh', 'પાઠ'], ['paaNee', 'પાણી'],
      ['ghar', 'ઘર'], ['jhaaD', 'ઝાડ'], ['phool', 'ફૂલ'], ['doodh', 'દૂધ'], ['roTalee', 'રોટલી'], ['aakaash', 'આકાશ'],
      ['varasaad', 'વરસાદ'], ['divas', 'દિવસ'], ['mitra', 'મિત્ર'], ['gujaraatee', 'ગુજરાતી'], ['huM', 'હું'],
      ['tame', 'તમે'], ['naam', 'નામ'], ['ramat', 'રમત'], ['baaLak', 'બાળક'], ['savaar', 'સવાર'], ['raat', 'રાત'],
      ['gaam', 'ગામ'], ['keree', 'કેરી'], ['nadee', 'નદી'], ['maachhalee', 'માછલી'], ['pakShee', 'પક્ષી'],
      ['bilaaDee', 'બિલાડી'], ['kootaro', 'કૂતરો'], ['kaam', 'કામ'], ['samay', 'સમય'],
    ],
    sentences: [
      ['huM roj shaaLaae jaauM chhuM.', 'હું રોજ શાળાએ જાઉં છું.'],
      ['amaaraa gaamamaaM ek moTuM taLaav chhe.', 'અમારા ગામમાં એક મોટું તળાવ છે.'],
      ['maaruM naam neetaa chhe.', 'મારું નામ નીતા છે.'],
      ['chomaasaamaaM khetaramaaM leeluM ghaas ooge chhe.', 'ચોમાસામાં ખેતરમાં લીલું ઘાસ ઊગે છે.'],
      ['daadee amane roj ek vaartaa kahe chhe.', 'દાદી અમને રોજ એક વાર્તા કહે છે.'],
    ],
  },
  bn: {
    words: [
      ['aami', 'আমি'], ['tumi', 'তুমি'], ['jal', 'জল'], ['maa', 'মা'], ['baabaa', 'বাবা'],
      ['bhaai', 'ভাই'], ['bon', 'বোন'], ['daadaa', 'দাদা'], ['didi', 'দিদি'], ['ghar', 'ঘর'], ['baarri', 'বাড়ি'],
      ['skul', 'স্কুল'], ['nadee', 'নদী'], ['gaachh', 'গাছ'], ['phul', 'ফুল'], ['paakhi', 'পাখি'], ['maachh', 'মাছ'],
      ['bhaat', 'ভাত'], ['dudh', 'দুধ'], ['aakaash', 'আকাশ'], ['sakaal', 'সকাল'], ['raat', 'রাত'], ['din', 'দিন'],
      ['bandhu', 'বন্ধু'], ['khelaa', 'খেলা'], ['parraa', 'পড়া'], ['lekhaa', 'লেখা'], ['kalam', 'কলম'],
      ['khaataa', 'খাতা'], ['shikShak', 'শিক্ষক'], ['prashn', 'প্রশ্ন'], ['uttar', 'উত্তর'], ['paaTh', 'পাঠ'],
      ['baaMlaa', 'বাংলা'], ['bhaarat', 'ভারত'], ['graam', 'গ্রাম'], ['shahar', 'শহর'], ['maaTh', 'মাঠ'],
      ['chaa~d', 'চাঁদ'], ['meYe', 'মেয়ে'], ['chhele', 'ছেলে'], ['Taakaa', 'টাকা'], ['bRiShTi', 'বৃষ্টি'],
    ],
    sentences: [
      ['aami roj skule yaai.', 'আমি রোজ স্কুলে যাই।'],
      ['aamaader graame ekaTaa barr pukur aachhe.', 'আমাদের গ্রামে একটা বড় পুকুর আছে।'],
      ['aamaar naam rinaa.', 'আমার নাম রিনা।'],
      ['barShaaY maaThe sabuj ghaas gajaaY.', 'বর্ষায় মাঠে সবুজ ঘাস গজায়।'],
      ['didimaa aamaader roj ekaTaa galp balen.', 'দিদিমা আমাদের রোজ একটা গল্প বলেন।'],
    ],
  },
  ta: {
    words: [
      ['ammaa', 'அம்மா'], ['appaa', 'அப்பா'], ['paLLi', 'பள்ளி'], ['maaNavar', 'மாணவர்'], ['aachiriyar', 'ஆசிரியர்'],
      ['puththakam', 'புத்தகம்'], ['paaTam', 'பாடம்'], ['kELvi', 'கேள்வி'], ['viTai', 'விடை'], ['payiRchi', 'பயிற்சி'],
      ['thaNNeer', 'தண்ணீர்'], ['maram', 'மரம்'], ['poo', 'பூ'], ['naay', 'நாய்'], ['poonai', 'பூனை'], ['veeTu', 'வீடு'],
      ['kaTal', 'கடல்'], ['mazhai', 'மழை'], ['kaalai', 'காலை'], ['iravu', 'இரவு'], ['pakal', 'பகல்'],
      ['naNpan', 'நண்பன்'], ['naan', 'நான்'], ['nee', 'நீ'], ['thamizh', 'தமிழ்'], ['kaNini', 'கணினி'],
      ['vaNakkam', 'வணக்கம்'], ['nanRi', 'நன்றி'], ['peyar', 'பெயர்'], ['kaN', 'கண்'], ['kai', 'கை'],
      ['paal', 'பால்'], ['chORu', 'சோறு'], ['pazham', 'பழம்'], ['meen', 'மீன்'], ['paRavai', 'பறவை'], ['aaRu', 'ஆறு'],
      ['oor', 'ஊர்'], ['theru', 'தெரு'], ['pEnaa', 'பேனா'],
    ],
    sentences: [
      ['naan thinamum paLLikkuch chelkiREn.', 'நான் தினமும் பள்ளிக்குச் செல்கிறேன்.'],
      ['engkaL ooril oru periya kuLam irukkiRathu.', 'எங்கள் ஊரில் ஒரு பெரிய குளம் இருக்கிறது.'],
      ['en peyar meenaa.', 'என் பெயர் மீனா.'],
      ['mazhaikkaalaththil vayalil pachchaip pul vaLarum.', 'மழைக்காலத்தில் வயலில் பச்சைப் புல் வளரும்.'],
      ['paaTTi thinamum engkaLukku oru kathai cholkiRaar.', 'பாட்டி தினமும் எங்களுக்கு ஒரு கதை சொல்கிறார்.'],
    ],
  },
  te: {
    words: [
      ['amma', 'అమ్మ'], ['naanna', 'నాన్న'], ['pustakaM', 'పుస్తకం'], ['paaThashaala', 'పాఠశాల'],
      ['vidyaarthi', 'విద్యార్థి'], ['prashna', 'ప్రశ్న'], ['javaabu', 'జవాబు'], ['paaThaM', 'పాఠం'],
      ['abhyaasaM', 'అభ్యాసం'], ['neeru', 'నీరు'], ['illu', 'ఇల్లు'], ['cheTTu', 'చెట్టు'], ['puvvu', 'పువ్వు'],
      ['paalu', 'పాలు'], ['annaM', 'అన్నం'], ['aakaashaM', 'ఆకాశం'], ['varShaM', 'వర్షం'], ['rOju', 'రోజు'],
      ['snEhituDu', 'స్నేహితుడు'], ['telugu', 'తెలుగు'], ['nEnu', 'నేను'], ['meeru', 'మీరు'], ['pEru', 'పేరు'],
      ['baDi', 'బడి'], ['aaTa', 'ఆట'], ['pillalu', 'పిల్లలు'], ['udayaM', 'ఉదయం'], ['raatri', 'రాత్రి'],
      ['graamaM', 'గ్రామం'], ['koora', 'కూర'], ['paMDu', 'పండు'], ['nadi', 'నది'], ['chEpa', 'చేప'],
      ['pakShi', 'పక్షి'], ['samayaM', 'సమయం'], ['kaagitaM', 'కాగితం'],
    ],
    sentences: [
      ['nEnu rOjoo baDiki veLtaanu.', 'నేను రోజూ బడికి వెళ్తాను.'],
      ['maa oorilO oka pedda cheruvu uMdi.', 'మా ఊరిలో ఒక పెద్ద చెరువు ఉంది.'],
      ['naa pEru raadha.', 'నా పేరు రాధ.'],
      ['varShaakaalaMlO polaallO pachchani gaDDi perugutuMdi.', 'వర్షాకాలంలో పొలాల్లో పచ్చని గడ్డి పెరుగుతుంది.'],
      ['ammamma rOjoo maaku oka katha chebutuMdi.', 'అమ్మమ్మ రోజూ మాకు ఒక కథ చెబుతుంది.'],
    ],
  },
  kn: {
    words: [
      ['amma', 'ಅಮ್ಮ'], ['appa', 'ಅಪ್ಪ'], ['shaale', 'ಶಾಲೆ'], ['pustaka', 'ಪುಸ್ತಕ'], ['vidyaarthi', 'ವಿದ್ಯಾರ್ಥಿ'],
      ['shikShakaru', 'ಶಿಕ್ಷಕರು'], ['prashne', 'ಪ್ರಶ್ನೆ'], ['uttara', 'ಉತ್ತರ'], ['paaTha', 'ಪಾಠ'], ['abhyaasa', 'ಅಭ್ಯಾಸ'],
      ['neeru', 'ನೀರು'], ['mane', 'ಮನೆ'], ['mara', 'ಮರ'], ['hoovu', 'ಹೂವು'], ['haalu', 'ಹಾಲು'], ['anna', 'ಅನ್ನ'],
      ['aakaasha', 'ಆಕಾಶ'], ['maLe', 'ಮಳೆ'], ['dina', 'ದಿನ'], ['snEhita', 'ಸ್ನೇಹಿತ'], ['kannaDa', 'ಕನ್ನಡ'],
      ['naanu', 'ನಾನು'], ['neevu', 'ನೀವು'], ['hesaru', 'ಹೆಸರು'], ['aaTa', 'ಆಟ'], ['makkaLu', 'ಮಕ್ಕಳು'],
      ['beLigge', 'ಬೆಳಿಗ್ಗೆ'], ['raatri', 'ರಾತ್ರಿ'], ['ooru', 'ಊರು'], ['haNNu', 'ಹಣ್ಣು'], ['nadi', 'ನದಿ'],
      ['meenu', 'ಮೀನು'], ['hakki', 'ಹಕ್ಕಿ'], ['bekku', 'ಬೆಕ್ಕು'], ['naayi', 'ನಾಯಿ'], ['samaya', 'ಸಮಯ'],
    ],
    sentences: [
      ['naanu pratidina shaalege hOguttEne.', 'ನಾನು ಪ್ರತಿದಿನ ಶಾಲೆಗೆ ಹೋಗುತ್ತೇನೆ.'],
      ['namma oorinalli oMdu doDDa kere ide.', 'ನಮ್ಮ ಊರಿನಲ್ಲಿ ಒಂದು ದೊಡ್ಡ ಕೆರೆ ಇದೆ.'],
      ['nanna hesaru lataa.', 'ನನ್ನ ಹೆಸರು ಲತಾ.'],
      ['maLegaaladalli holadalli hasiru hullu beLeyuttade.', 'ಮಳೆಗಾಲದಲ್ಲಿ ಹೊಲದಲ್ಲಿ ಹಸಿರು ಹುಲ್ಲು ಬೆಳೆಯುತ್ತದೆ.'],
      ['ajji pratidina namage oMdu kathe hELuttaare.', 'ಅಜ್ಜಿ ಪ್ರತಿದಿನ ನಮಗೆ ಒಂದು ಕಥೆ ಹೇಳುತ್ತಾರೆ.'],
    ],
  },
};
