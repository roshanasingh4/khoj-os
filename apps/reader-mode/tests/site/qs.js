// Test page: the quick settings tiles for high contrast and large text, with design system parts to show them on.
import { mountTiles } from '/reader-mode/quick-settings.js';
import { setLang } from '/reader-mode/reader-mode.js';

const lang = new URLSearchParams(location.search).get('lang') === 'hi' ? 'hi' : 'en';
window.KhojOS.addStrings({
  en: { 'qs.title': 'Settings', 'qs.panel': 'Quick settings', 'qs.demo': 'How screens look', 'qs.text': 'Books work without internet.',
    'qs.field': 'Search the books', 'qs.ph': 'For example, photosynthesis', 'qs.ok': 'Search', 'qs.cancel': 'Cancel' },
  hi: { 'qs.title': 'सेटिंग', 'qs.panel': 'झटपट सेटिंग', 'qs.demo': 'स्क्रीन कैसी दिखती है', 'qs.text': 'किताबें बिना इंटरनेट के चलती हैं।',
    'qs.field': 'किताबों में खोजें', 'qs.ph': 'जैसे, प्रकाश संश्लेषण', 'qs.ok': 'खोजें', 'qs.cancel': 'रद्द करें' },
});
await window.KhojOS.setLang(lang, false);
await setLang(lang);
mountTiles(document.getElementById('tiles'));
document.documentElement.dataset.ready = '1';
