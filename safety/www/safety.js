// Shared code for the safety screens (/safety/...): strings in English and Hindi, and small helpers.
import { addStrings, t, getLang, setLang, onLang, api, esc } from '/shared/khoj-os.js';

addStrings({
  en: {
    's.lang': 'हिंदी',
    's.langLabel': 'हिंदी में देखें',
    's.brand': 'Khoj',
    's.back': 'Go back',
    's.home': 'Go to home',
    's.help': 'Get help',
    's.check': 'Is this site real?',
    's.uncomfortable': 'Something made me uncomfortable',
    's.ask': 'Don’t type anything here. Press “Go back”, then tell a grown-up you trust.',

    // Warning screen
    'w.on': 'On {host}',
    'w.field.upi_pin': 'UPI PIN',
    'w.field.otp': 'OTP',
    'w.field.card': 'Card number and CVV',
    'w.field.bank': 'Bank account and IFSC',
    'w.field.aadhaar': 'Aadhaar number',
    'w.dont': 'Don’t type this here',
    'w.title.upi_pin': 'This page wants your UPI PIN',
    'w.title.otp': 'This page wants a one-time code (OTP)',
    'w.title.card': 'This page wants card details',
    'w.title.bank': 'This page wants bank account details',
    'w.title.aadhaar': 'This page wants an Aadhaar number',
    'w.why.upi_pin': 'A UPI PIN is typed only inside a UPI app, when you pay. No website, prize or scholarship needs it.',
    'w.why.otp': 'An OTP is a secret code that opens an account. Type it only when you started the sign-in yourself, on a site you trust. Never tell it to anyone who asks for it.',
    'w.why.card': 'Card details are typed only by a grown-up, when they pay in a shop or app they trust. No website should ask you for a CVV or ATM PIN.',
    'w.why.bank': 'Account numbers and net banking passwords belong to a grown-up’s account. Only they should type them.',
    'w.why.aadhaar': 'Some fake scholarship and job sites ask for Aadhaar numbers. Type it only on a government site, with a grown-up.',
    'w.lure': 'This page also talks about prizes, refunds or scholarships. Scammers use words like these to rush you.',
    'w.continue': 'Continue with a grown-up',
    'w.continue.q': 'Is a grown-up you trust with you?',
    'w.continue.body': 'Continue only if they have checked this site. Khoj won’t warn about it again for 30 minutes.',
    'w.continue.ok': 'Yes, continue',
    'w.continue.cancel': 'No, go back',
    'w.gone': 'The page can’t be opened again from here. Go back and open it again.',

    // Blocked screen
    'b.title.gambling': 'Betting and gambling sites are blocked',
    'b.body.gambling': 'They are built so that players lose money, and they can be hard to stop. If someone asked you to join, play or pay, tell a grown-up.',
    'b.title.adult': 'This site is for adults only',
    'b.body.adult': 'It is blocked on this computer. If you saw something that upset you, it is not your fault. You can tell a grown-up or press the button below.',
    'b.title.malware': 'This site can harm the computer',
    'b.body.malware': 'It is known for viruses, harmful downloads or tricks that steal passwords. You don’t need to do anything. Press “Go back”.',
    'b.title.phishing': 'This site is a known trick',
    'b.body.phishing': 'It copies real sites or shops to take passwords and money. You don’t need to do anything. Press “Go back”.',
    'b.title.unknown': 'This site can’t be opened',
    'b.body.unknown': 'The internet may not be working, or the address may be spelt wrong. Check the spelling, or ask a grown-up.',
    'b.title.rules': 'This site is blocked',
    'b.body.rules': 'Your parent or teacher has blocked this site. You can ask them to open it.',
    'b.label': 'Blocked',
    'b.label.unknown': 'Not opened',

    // Is this real?
    'c.title': 'Is this site real?',
    'c.lede': 'Check a website before you type your details or pay. The check runs on this computer; nothing is sent anywhere.',
    'c.field': 'Website address',
    'c.placeholder': 'for example scholarships.gov.in',
    'c.go': 'Check',
    'c.invalid': 'Type a website address, like scholarships.gov.in.',
    'c.v.official': 'Official site',
    'c.v.official.gov': 'This is an official Government of India or state government site (it ends in gov.in or nic.in).',
    'c.v.official.listed': 'This is the official site of {name}.',
    'c.v.academic': 'A school or college site',
    'c.v.academic.body': 'Only Indian schools, colleges and universities can get addresses ending in ac.in or edu.in. It is not a government site, so check any scholarship it offers on scholarships.gov.in.',
    'c.v.lookalike': 'Not official, but it copies an official name',
    'c.v.lookalike.body': 'It uses “{word}” in its name, but it is not a gov.in or nic.in site or one of the official sites below. Fake scholarship and exam sites do this. Don’t pay or share details here.',
    'c.v.unknown': 'Not on the list of official sites',
    'c.v.unknown.body': 'This computer can’t tell if this site is real. Don’t type an OTP, UPI PIN, Aadhaar or bank details here unless a grown-up says it is OK.',
    'c.rules': 'Real scholarships',
    'c.rule1': 'are listed on scholarships.gov.in, the National Scholarship Portal.',
    'c.rule2': 'never ask for a fee to apply or to release the money.',
    'c.rule3': 'never ask for an OTP, UPI PIN or ATM PIN.',
    'c.list': 'Official sites',

    // Help
    'h.title': 'Help is one call away',
    'h.lede': 'These numbers are free and work from any phone, at any time. You can call yourself, or ask a grown-up you trust to call with you.',
    'h.1930.name': 'Cyber crime helpline',
    'h.1930.when': 'Money was taken online, or someone is threatening or blackmailing you. Call at once: the sooner you call, the more money can be stopped. You can also report at cybercrime.gov.in.',
    'h.14416.name': 'Tele-MANAS',
    'h.14416.when': 'You feel low, scared, stressed or alone. A trained counsellor listens, in your language.',
    'h.1098.name': 'Childline',
    'h.1098.when': 'Someone is hurting you, or you don’t feel safe at home, at school or online.',
    'h.112.name': 'Emergency',
    'h.112.when': 'Police, fire or ambulance, right now.',
    'h.photos.title': 'If someone asks for photos or money',
    'h.photos.body': 'Some people pretend to be friends, then ask for photos, or say they will share pictures unless you pay. Don’t pay and don’t send anything more. Keep the messages, tell a grown-up you trust and call 1930. It is never your fault.',
    'h.button.body': 'Closes what is on the screen and tells your grown-up that you asked for help. It does not tell them what you saw.',

    // Calm screen
    'k.title': 'You did the right thing',
    'k.closed': 'What was on the screen is closed.',
    'k.told': 'Your grown-up has been told that you asked for help. They were not told what you saw.',
    'k.notTold': 'This computer could not tell your grown-up. Please go and tell them, or call 1098.',
    'k.sending': 'Telling your grown-up…',
    'k.breathe': 'Breathe in slowly as the circle grows, and out as it shrinks.',
    'k.call': 'You can talk to someone now: 1098 Childline, 14416 Tele-MANAS.',
    'k.ok': 'I’m ready to go back to home',

    // Back and Home on outside pages (the extension's nav.js)
    'n.label': 'Back and Home',
    'n.back': 'Back',
    'n.home': 'Home',
    'n.home.title': 'Go to Khoj home',
    'n.back.none': 'There is no page to go back to',
    'n.show': 'Show Back and Home',
  },
  hi: {
    's.lang': 'English',
    's.langLabel': 'View in English',
    's.brand': 'Khoj',
    's.back': 'वापस जाएँ',
    's.home': 'होम पर जाएँ',
    's.help': 'मदद लें',
    's.check': 'क्या यह साइट असली है?',
    's.uncomfortable': 'कुछ देखकर मुझे अच्छा नहीं लगा',
    's.ask': 'यहाँ कुछ भी न लिखें। “वापस जाएँ” दबाएँ, फिर किसी भरोसेमंद बड़े को बताएँ।',

    'w.on': '{host} पर',
    'w.field.upi_pin': 'UPI पिन',
    'w.field.otp': 'OTP',
    'w.field.card': 'कार्ड नंबर और CVV',
    'w.field.bank': 'बैंक खाता और IFSC',
    'w.field.aadhaar': 'आधार नंबर',
    'w.dont': 'इसे यहाँ न डालें',
    'w.title.upi_pin': 'यह पेज आपका UPI पिन माँग रहा है',
    'w.title.otp': 'यह पेज एक OTP माँग रहा है',
    'w.title.card': 'यह पेज कार्ड की जानकारी माँग रहा है',
    'w.title.bank': 'यह पेज बैंक खाते की जानकारी माँग रहा है',
    'w.title.aadhaar': 'यह पेज आधार नंबर माँग रहा है',
    'w.why.upi_pin': 'UPI पिन सिर्फ़ UPI ऐप में, पैसे देते समय डाला जाता है। किसी वेबसाइट, इनाम या छात्रवृत्ति को इसकी ज़रूरत नहीं होती।',
    'w.why.otp': 'OTP एक गुप्त कोड है जिससे खाता खुलता है। इसे तभी डालें जब लॉग इन आपने खुद, किसी भरोसेमंद साइट पर शुरू किया हो। जो भी इसे माँगे, उसे कभी न बताएँ।',
    'w.why.card': 'कार्ड की जानकारी सिर्फ़ कोई बड़ा डालता है, जब वह किसी भरोसेमंद दुकान या ऐप में पैसे देता है। किसी वेबसाइट को आपसे CVV या ATM पिन नहीं माँगना चाहिए।',
    'w.why.bank': 'खाता नंबर और नेट बैंकिंग पासवर्ड किसी बड़े के खाते के हैं। इन्हें सिर्फ़ वही डालें।',
    'w.why.aadhaar': 'कुछ नकली छात्रवृत्ति और नौकरी वाली साइटें आधार नंबर माँगती हैं। इसे सिर्फ़ सरकारी साइट पर, किसी बड़े के साथ डालें।',
    'w.lure': 'यह पेज इनाम, रिफ़ंड या छात्रवृत्ति की बात भी करता है। ठग जल्दबाज़ी कराने के लिए ऐसे शब्दों का इस्तेमाल करते हैं।',
    'w.continue': 'किसी बड़े के साथ आगे बढ़ें',
    'w.continue.q': 'क्या कोई भरोसेमंद बड़ा आपके साथ है?',
    'w.continue.body': 'तभी आगे बढ़ें जब उन्होंने यह साइट जाँच ली हो। Khoj 30 मिनट तक इस साइट के बारे में फिर चेतावनी नहीं देगा।',
    'w.continue.ok': 'हाँ, आगे बढ़ें',
    'w.continue.cancel': 'नहीं, वापस जाएँ',
    'w.gone': 'यह पेज यहाँ से फिर नहीं खुल सकता। वापस जाकर इसे दोबारा खोलें।',

    'b.title.gambling': 'सट्टेबाज़ी और जुए की साइटें बंद हैं',
    'b.body.gambling': 'ये इस तरह बनाई जाती हैं कि खेलने वाले पैसे हारें, और इन्हें छोड़ना मुश्किल हो सकता है। अगर किसी ने आपसे जुड़ने, खेलने या पैसे देने को कहा है, तो किसी बड़े को बताएँ।',
    'b.title.adult': 'यह साइट सिर्फ़ बड़ों के लिए है',
    'b.body.adult': 'यह इस कंप्यूटर पर बंद है। अगर आपने कुछ ऐसा देखा जिससे आप परेशान हुए, तो इसमें आपकी कोई गलती नहीं है। आप किसी बड़े को बता सकते हैं या नीचे का बटन दबा सकते हैं।',
    'b.title.malware': 'यह साइट कंप्यूटर को नुकसान पहुँचा सकती है',
    'b.body.malware': 'यह वायरस, नुकसानदेह डाउनलोड या पासवर्ड चुराने वाली चालों के लिए जानी जाती है। आपको कुछ करने की ज़रूरत नहीं। “वापस जाएँ” दबाएँ।',
    'b.title.phishing': 'यह साइट एक जानी-मानी धोखाधड़ी है',
    'b.body.phishing': 'यह असली साइटों या दुकानों की नकल करके पासवर्ड और पैसे लेती है। आपको कुछ करने की ज़रूरत नहीं। “वापस जाएँ” दबाएँ।',
    'b.title.unknown': 'यह साइट नहीं खुल सकती',
    'b.body.unknown': 'शायद इंटरनेट नहीं चल रहा, या पते की स्पेलिंग गलत है। स्पेलिंग जाँचें, या किसी बड़े से पूछें।',
    'b.title.rules': 'यह साइट बंद है',
    'b.body.rules': 'आपके माता-पिता या टीचर ने यह साइट बंद की है। आप उनसे इसे खोलने के लिए कह सकते हैं।',
    'b.label': 'बंद',
    'b.label.unknown': 'नहीं खुली',

    'c.title': 'क्या यह साइट असली है?',
    'c.lede': 'अपनी जानकारी डालने या पैसे देने से पहले वेबसाइट जाँचें। जाँच इसी कंप्यूटर पर होती है; कुछ भी कहीं नहीं भेजा जाता।',
    'c.field': 'वेबसाइट का पता',
    'c.placeholder': 'जैसे scholarships.gov.in',
    'c.go': 'जाँचें',
    'c.invalid': 'वेबसाइट का पता लिखें, जैसे scholarships.gov.in।',
    'c.v.official': 'सरकारी (ऑफ़िशियल) साइट',
    'c.v.official.gov': 'यह भारत सरकार या किसी राज्य सरकार की ऑफ़िशियल साइट है (इसके अंत में gov.in या nic.in है)।',
    'c.v.official.listed': 'यह {name} की सरकारी (ऑफ़िशियल) साइट है।',
    'c.v.academic': 'किसी स्कूल या कॉलेज की साइट',
    'c.v.academic.body': 'ac.in या edu.in वाले पते सिर्फ़ भारतीय स्कूल, कॉलेज और विश्वविद्यालय ले सकते हैं। यह सरकारी साइट नहीं है, इसलिए इसकी किसी भी छात्रवृत्ति को scholarships.gov.in पर जाँचें।',
    'c.v.lookalike': 'सरकारी (ऑफ़िशियल) नहीं, पर किसी सरकारी नाम की नकल करती है',
    'c.v.lookalike.body': 'इसके नाम में “{word}” है, पर यह gov.in या nic.in साइट नहीं है, और नीचे दी गई सरकारी (ऑफ़िशियल) साइटों में भी नहीं है। नकली छात्रवृत्ति और परीक्षा साइटें ऐसा करती हैं। यहाँ पैसे न दें और जानकारी न डालें।',
    'c.v.unknown': 'सरकारी (ऑफ़िशियल) साइटों की सूची में नहीं',
    'c.v.unknown.body': 'यह कंप्यूटर नहीं बता सकता कि यह साइट असली है या नहीं। किसी बड़े के कहे बिना यहाँ OTP, UPI पिन, आधार या बैंक की जानकारी न डालें।',
    'c.rules': 'असली छात्रवृत्तियाँ',
    'c.rule1': 'scholarships.gov.in यानी राष्ट्रीय छात्रवृत्ति पोर्टल पर होती हैं।',
    'c.rule2': 'आवेदन करने या पैसा जारी करने के लिए कभी फ़ीस नहीं माँगतीं।',
    'c.rule3': 'कभी OTP, UPI पिन या ATM पिन नहीं माँगतीं।',
    'c.list': 'सरकारी (ऑफ़िशियल) साइटें',

    'h.title': 'मदद बस एक कॉल दूर है',
    'h.lede': 'ये नंबर मुफ़्त हैं और किसी भी फ़ोन से, किसी भी समय लगते हैं। आप खुद कॉल कर सकते हैं, या किसी भरोसेमंद बड़े से साथ में कॉल करने को कह सकते हैं।',
    'h.1930.name': 'साइबर अपराध हेल्पलाइन',
    'h.1930.when': 'ऑनलाइन पैसे चले गए, या कोई आपको धमका या ब्लैकमेल कर रहा है। तुरंत कॉल करें: जितनी जल्दी कॉल करेंगे, उतना ज़्यादा पैसा रोका जा सकता है। आप cybercrime.gov.in पर भी शिकायत कर सकते हैं।',
    'h.14416.name': 'टेली-मानस',
    'h.14416.when': 'आप उदास, डरे हुए, तनाव में या अकेला महसूस कर रहे हैं। एक प्रशिक्षित काउंसलर आपकी भाषा में सुनता है।',
    'h.1098.name': 'चाइल्डलाइन',
    'h.1098.when': 'कोई आपको चोट पहुँचा रहा है, या आप घर, स्कूल या ऑनलाइन सुरक्षित महसूस नहीं करते।',
    'h.112.name': 'आपातकाल',
    'h.112.when': 'पुलिस, फ़ायर या एम्बुलेंस, अभी।',
    'h.photos.title': 'अगर कोई तस्वीरें या पैसे माँगे',
    'h.photos.body': 'कुछ लोग दोस्त बनने का नाटक करते हैं, फिर तस्वीरें माँगते हैं, या कहते हैं कि पैसे न देने पर तस्वीरें फैला देंगे। पैसे न दें और कुछ भी और न भेजें। मैसेज रखें, किसी भरोसेमंद बड़े को बताएँ और 1930 पर कॉल करें। इसमें कभी आपकी गलती नहीं है।',
    'h.button.body': 'स्क्रीन पर जो है उसे बंद करता है और आपके बड़े को बताता है कि आपने मदद माँगी है। यह उन्हें नहीं बताता कि आपने क्या देखा।',

    'k.title': 'आपने सही किया',
    'k.closed': 'स्क्रीन पर जो था, वह बंद हो गया है।',
    'k.told': 'आपके बड़े को बताया गया है कि आपने मदद माँगी है। उन्हें यह नहीं बताया गया कि आपने क्या देखा।',
    'k.notTold': 'यह कंप्यूटर आपके बड़े को नहीं बता सका। कृपया जाकर उन्हें बताएँ, या 1098 पर कॉल करें।',
    'k.sending': 'आपके बड़े को बताया जा रहा है…',
    'k.breathe': 'घेरा बड़ा हो तो धीरे से साँस लें, छोटा हो तो छोड़ें।',
    'k.call': 'आप अभी किसी से बात कर सकते हैं: 1098 चाइल्डलाइन, 14416 टेली-मानस।',
    'k.ok': 'मैं होम पर लौटने के लिए तैयार हूँ',

    // Back and Home on outside pages (the extension's nav.js)
    'n.label': 'वापस और होम',
    'n.back': 'वापस',
    'n.home': 'होम',
    'n.home.title': 'Khoj होम पर जाएँ',
    'n.back.none': 'वापस जाने के लिए कोई पेज नहीं है',
    'n.show': 'वापस और होम दिखाएँ',
  },
});

/** The part of the address after '#', as key/value pairs. The safety screens get their details there, so they never
 *  reach any server, not even khoj-web. */
export function hashParams() {
  return new URLSearchParams(location.hash.slice(1));
}

/** A host name from the hash, or '' if it is not a plain host name. */
export function hashHost(p = hashParams()) {
  const h = (p.get('h') || '').toLowerCase();
  return /^[a-z0-9.-]{1,253}$/.test(h) && h.includes('.') ? h : '';
}

/** The language button on full-screen safety screens. */
export function wireLang(btn) {
  if (!btn) return;
  btn.addEventListener('click', () => setLang(getLang() === 'en' ? 'hi' : 'en'));
}

/** Count a safety event with khoj-policyd, once per id (a reload doesn't count twice). Only the kind is sent: no site,
 *  no address, no page content. Resolves the reply, or null when policyd can't take it. */
export async function countEvent(kind, id) {
  const key = `khoj.safety.counted.${kind}.${id}`;
  try { if (id && sessionStorage.getItem(key)) return JSON.parse(sessionStorage.getItem(key)); } catch { /* private storage off */ }
  try {
    const r = await api('/api/policyd/v1/safety/event', { method: 'POST', body: { kind } }) || {};
    try { if (id) sessionStorage.setItem(key, JSON.stringify(r)); } catch { /* ignore */ }
    return r;
  } catch { return null; }
}

/** Leave the screen: back in history if there is somewhere to go, else home. */
export function goBack() {
  if (history.length > 1) history.back();
  else location.assign('/');
}

/** Ask the extension's bridge (content script) something; resolves its reply or null after a short wait. */
export function bridge(cmd, extra = {}, wait = 600) {
  return new Promise(resolve => {
    const timer = setTimeout(() => { removeEventListener('message', on); resolve(null); }, wait);
    function on(e) {
      if (e.source !== window || e.origin !== location.origin || !e.data?.khojSafetyReply) return;
      clearTimeout(timer); removeEventListener('message', on); resolve(e.data);
    }
    addEventListener('message', on);
    window.postMessage({ khojSafety: cmd, ...extra }, location.origin);
  });
}

export function randomId() {
  return [...crypto.getRandomValues(new Uint8Array(8))].map(b => b.toString(16).padStart(2, '0')).join('');
}

/** Go to the calm screen, replacing this page in history so Back cannot bring the content back. */
export function uncomfortable() {
  location.replace(`/safety/calm/#a=${randomId()}`);
}

export { t, onLang, esc, getLang };
