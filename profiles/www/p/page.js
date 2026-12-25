// Top row of the Parent corner and manager pages: language, switch profile and read-aloud buttons.
import { t, setLang, onLang, applyI18n, confirm } from '/shared/khoj-os.js';
import { call, wireLang, speak, hasVoice } from '/p/common.js';

export function wirePage() {
  const lang = document.getElementById('lang');
  if (lang) wireLang(lang, setLang, onLang);
  onLang(() => applyI18n());
  const sw = document.getElementById('switch');
  if (sw) sw.addEventListener('click', switchProfile);
  wireSpeak();
  onLang(wireSpeak);
}

export async function switchProfile() {
  const ok = await confirm({ title: t('kp.switch.title'), body: t('kp.switch.body2'), ok: t('kp.switch.go'), cancel: t('kp.switch.cancel') });
  if (!ok) return;
  await call('/session/end', { method: 'POST', body: {} });
}

/** Buttons with data-say="key" (or data-say-text) read aloud; they hide when the computer has no voice. */
async function wireSpeak() {
  const btns = document.querySelectorAll('[data-say]');
  const ok = await hasVoice();
  btns.forEach(b => {
    b.hidden = !ok;
    if (!b.dataset.wired) {
      b.dataset.wired = '1';
      b.addEventListener('click', (e) => {
        e.preventDefault(); e.stopPropagation();
        const keys = b.dataset.say.split(' ');
        speak(keys.map(k => t(k)).join('. '));
      });
    }
  });
}
