// Strings for the reading layer, in English and Hindi. Uses the shared design system's language (khoj-os.js) when the
// page loads it, else localStorage['khoj.lang'], else the page's <html lang>.

const STRINGS = {
  en: {
    'rm.tools': 'Reading tools',
    'rm.play': 'Read aloud', 'rm.pause': 'Pause', 'rm.resume': 'Continue', 'rm.stop': 'Stop',
    'rm.ruler': 'Line focus', 'rm.smaller': 'Smaller text', 'rm.larger': 'Larger text',
    'rm.settings': 'Reading settings', 'rm.view': 'Reader view', 'rm.close': 'Close reader view',
    'rm.speed': 'Reading speed', 'rm.speed.n': '{n}×',
    'rm.unit': 'Follow along by', 'rm.unit.word': 'Word', 'rm.unit.syllable': 'Syllable (अक्षर)',
    'rm.unit.note': 'Syllables are shown for Hindi. English is shown word by word.',
    'rm.spacing': 'Space between letters and lines', 'rm.spacing.normal': 'Normal', 'rm.spacing.more': 'More', 'rm.spacing.most': 'Most',
    'rm.size': 'Text size', 'rm.size.n': '{n}%',
    'rm.voice': 'Voice', 'rm.voice.local': 'Khoj voice', 'rm.voice.espeak': 'eSpeak NG (simple voice, works offline)',
    'rm.voice.webspeech': 'System voice', 'rm.voice.none': 'No voice yet. It is picked when you press Read aloud.',
    'rm.keys': 'Keys: Space reads or pauses. Left and right arrows move word by word. Enter shows the meaning. Esc stops.',
    'rm.st.reading': 'Reading aloud', 'rm.st.paused': 'Paused', 'rm.st.stopped': 'Stopped', 'rm.st.done': 'Finished reading',
    'rm.st.novoice': 'Read aloud is not available on this computer. The text can still be read on screen.',
    'rm.st.failed': 'The voice stopped working. Press Read aloud to try again.',
    'rm.st.speed': 'Speed {n}×', 'rm.st.size': 'Text size {n}%', 'rm.st.spacing': 'Spacing: {v}',
    'rm.st.ruler.on': 'Line focus on', 'rm.st.ruler.off': 'Line focus off', 'rm.st.unit': 'Following by {v}',
    'rm.gloss': 'Meaning', 'rm.gloss.loading': 'Looking up “{w}”…', 'rm.gloss.none': 'No meaning found for “{w}”.',
    'rm.gloss.off': 'The dictionary is not installed on this computer.',
    'rm.gloss.hi': 'In English', 'rm.gloss.en': 'In Hindi',
    'rm.gloss.say': 'Say the word', 'rm.gloss.from': 'Read from here', 'rm.gloss.closeit': 'Close',
    'rm.gloss.source': 'From Wiktionary, CC BY-SA 4.0',
    'rm.view.empty': 'This page has no text to read. It may be a picture of a page.',
    'rm.view.from': 'Text taken from the book page. Some words may be out of order.',
    'pos.noun': 'noun', 'pos.verb': 'verb', 'pos.adj': 'adjective', 'pos.adv': 'adverb', 'pos.pron': 'pronoun',
    'pos.postp': 'postposition', 'pos.conj': 'conjunction', 'pos.intj': 'interjection', 'pos.num': 'number',
    'pos.det': 'determiner', 'pos.particle': 'particle', 'pos.phrase': 'phrase',
    'th.contrast': 'High contrast', 'th.large': 'Large text', 'th.on': 'On', 'th.off': 'Off',
    'th.contrast.on': 'High contrast on', 'th.contrast.off': 'High contrast off',
    'th.large.on': 'Large text on', 'th.large.off': 'Large text off',
  },
  hi: {
    'rm.tools': 'पढ़ने के साधन',
    'rm.play': 'पढ़कर सुनाएँ', 'rm.pause': 'रोकें', 'rm.resume': 'आगे सुनाएँ', 'rm.stop': 'बंद करें',
    'rm.ruler': 'लाइन पर ध्यान', 'rm.smaller': 'छोटे अक्षर', 'rm.larger': 'बड़े अक्षर',
    'rm.settings': 'पढ़ने की सेटिंग', 'rm.view': 'पढ़ने का दृश्य', 'rm.close': 'पढ़ने का दृश्य बंद करें',
    'rm.speed': 'पढ़ने की गति', 'rm.speed.n': '{n}×',
    'rm.unit': 'साथ-साथ कैसे दिखाएँ', 'rm.unit.word': 'शब्द', 'rm.unit.syllable': 'अक्षर',
    'rm.unit.note': 'हिन्दी में अक्षर दिखते हैं। अंग्रेज़ी में पूरा शब्द दिखता है।',
    'rm.spacing': 'अक्षरों और लाइनों के बीच दूरी', 'rm.spacing.normal': 'सामान्य', 'rm.spacing.more': 'ज़्यादा', 'rm.spacing.most': 'सबसे ज़्यादा',
    'rm.size': 'अक्षरों का आकार', 'rm.size.n': '{n}%',
    'rm.voice': 'आवाज़', 'rm.voice.local': 'Khoj की आवाज़', 'rm.voice.espeak': 'eSpeak NG (सादी आवाज़, बिना इंटरनेट)',
    'rm.voice.webspeech': 'सिस्टम की आवाज़', 'rm.voice.none': 'अभी कोई आवाज़ नहीं चुनी गई। "पढ़कर सुनाएँ" दबाने पर चुनी जाएगी।',
    'rm.keys': 'कुंजियाँ: स्पेस से पढ़ना शुरू करें या रोकें। दाएँ-बाएँ तीर से एक-एक शब्द आगे-पीछे जाएँ। एंटर से अर्थ देखें। Esc से बंद करें।',
    'rm.st.reading': 'पढ़कर सुना रहे हैं', 'rm.st.paused': 'रुका हुआ', 'rm.st.stopped': 'बंद किया', 'rm.st.done': 'पढ़ना पूरा हुआ',
    'rm.st.novoice': 'इस कंप्यूटर पर पढ़कर सुनाना उपलब्ध नहीं है। आप स्क्रीन पर पढ़ सकते हैं।',
    'rm.st.failed': 'आवाज़ रुक गई। फिर से कोशिश करने के लिए "पढ़कर सुनाएँ" दबाएँ।',
    'rm.st.speed': 'गति {n}×', 'rm.st.size': 'अक्षरों का आकार {n}%', 'rm.st.spacing': 'दूरी: {v}',
    'rm.st.ruler.on': 'लाइन पर ध्यान चालू', 'rm.st.ruler.off': 'लाइन पर ध्यान बंद', 'rm.st.unit': '{v} के साथ दिखा रहे हैं',
    'rm.gloss': 'अर्थ', 'rm.gloss.loading': '“{w}” का अर्थ खोज रहे हैं…', 'rm.gloss.none': '“{w}” का अर्थ नहीं मिला।',
    'rm.gloss.off': 'इस कंप्यूटर पर शब्दकोश नहीं है।',
    'rm.gloss.hi': 'अंग्रेज़ी में', 'rm.gloss.en': 'हिन्दी में',
    'rm.gloss.say': 'शब्द सुनें', 'rm.gloss.from': 'यहाँ से पढ़ें', 'rm.gloss.closeit': 'बंद करें',
    'rm.gloss.source': 'विक्शनरी से, CC BY-SA 4.0',
    'rm.view.empty': 'इस पेज पर पढ़ने लायक लिखावट नहीं है। हो सकता है यह पेज की तस्वीर हो।',
    'rm.view.from': 'यह लिखावट किताब के पेज से ली गई है। कुछ शब्द आगे-पीछे हो सकते हैं।',
    'pos.noun': 'संज्ञा', 'pos.verb': 'क्रिया', 'pos.adj': 'विशेषण', 'pos.adv': 'क्रियाविशेषण', 'pos.pron': 'सर्वनाम',
    'pos.postp': 'परसर्ग', 'pos.conj': 'समुच्चयबोधक', 'pos.intj': 'विस्मयादिबोधक', 'pos.num': 'संख्या',
    'pos.det': 'निर्धारक', 'pos.particle': 'निपात', 'pos.phrase': 'वाक्यांश',
    'th.contrast': 'हाई कंट्रास्ट', 'th.large': 'बड़े अक्षर', 'th.on': 'चालू', 'th.off': 'बंद',
    'th.contrast.on': 'हाई कंट्रास्ट चालू', 'th.contrast.off': 'हाई कंट्रास्ट बंद',
    'th.large.on': 'बड़े अक्षर चालू', 'th.large.off': 'बड़े अक्षर बंद',
  },
};

const listeners = new Set();
let forced = null;

export function getLang() {
  if (forced) return forced;
  const k = globalThis.KhojOS?.getLang?.();
  if (k === 'en' || k === 'hi') return k;
  try { const l = localStorage.getItem('khoj.lang'); if (l === 'en' || l === 'hi') return l; } catch { /* no storage */ }
  return (document.documentElement.lang || 'en').startsWith('hi') ? 'hi' : 'en';
}

/** Force the UI language (tests, pages without khoj-os.js). */
export function setLang(l) { forced = l === 'hi' ? 'hi' : l === 'en' ? 'en' : null; listeners.forEach(fn => fn(getLang())); }

export function onLang(fn) {
  listeners.add(fn);
  globalThis.KhojOS?.onLang?.(fn);
  return () => listeners.delete(fn);
}

export function t(key, vars = {}) {
  const s = STRINGS[getLang()]?.[key] ?? STRINGS.en[key] ?? key;
  return s.replace(/\{(\w+)\}/g, (_, k) => vars[k] ?? '');
}

export function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

const ICONS = new URL('../icons.svg', import.meta.url).pathname;
export function icon(name) {
  return `<svg class="rm-icon" aria-hidden="true" focusable="false"><use href="${ICONS}#${name}"></use></svg>`;
}
