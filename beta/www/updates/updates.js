// Settings, Software updates: the version, the channel (stable, beta, canary), the last check, Check now, and
// switching channel with the guardian PIN (the school admin's PIN at school; on the dashboard when linked).
import { addStrings, t, applyI18n, api, esc, onLang, toast, dialog, formatTime, formatDate } from '/shared/khoj-os.js';

addStrings({
  en: {
    'up.settings': 'Settings', 'up.title': 'Software updates',
    'up.version': 'This computer runs Khoj OS',
    'up.unknown': 'Version not known',
    'up.check': 'Check for updates', 'up.checking': 'Checking…',
    'up.last': 'Last checked {when}', 'up.never': 'Not checked yet since the computer started',
    'up.from': 'from {source}', 'src.usb': 'a USB stick', 'src.lan': 'the school network', 'src.internet': 'the internet',
    'st.idle': 'Up to date', 'st.paused': 'Updates are paused by a guardian',
    'st.checking': 'Looking for updates…', 'st.downloading': 'Downloading the update…', 'st.staging': 'Getting the update ready…',
    'st.staged': 'Version {v} is ready. It starts the next time the computer starts.',
    'st.rebooting': 'Restarting to finish the update…', 'st.booting': 'Starting the new version…',
    'st.rolled_back': 'The last update did not start, so the computer went back to the version before. Nothing was lost.',
    'st.error': 'The last check did not finish. It will try again later.',
    'st.unknown': 'Update status is not available on this computer.',
    'res.up_to_date': 'Up to date', 'res.no_source': 'No update source was reachable', 'res.metered': 'Skipped on a mobile data connection',
    'up.restart': 'Restart now', 'up.restart.title': 'Restart to finish the update?',
    'up.restart.body': 'Save your work first. The computer restarts when nobody is using it, or now with the guardian PIN.',
    'up.restart.ok': 'The computer will restart in a moment.',
    'up.channel': 'Update channel',
    'up.channel.lede': 'A channel decides how soon this computer gets new versions.',
    'ch.stable': 'Stable', 'ch.beta': 'Beta', 'ch.canary': 'Canary',
    'pace.stable': 'Tested the longest. For every computer a child uses for school.',
    'pace.beta': 'New versions about a week before Stable. For testers at home and pilot schools.',
    'pace.canary': 'Every new version on the day it is made. Things will break.',
    'up.here': 'This computer',
    'up.switch': 'Switch to {ch}', 'up.switching': 'Switching…',
    'up.slower': 'This computer keeps its version until {ch} has a newer one. It never goes back to an older version.',
    'up.faster': 'The computer looks for the new channel\'s version straight away.',
    'up.pin.guardian': 'Guardian PIN', 'up.pin.admin': 'School admin PIN',
    'up.by.admin': 'At school, only the school admin can change the channel.',
    'up.by.dashboard': 'This computer is linked to {name}. Change the channel there, on the computer\'s page.',
    'up.dashboard': 'your dashboard',
    'up.cancel': 'Cancel',
    'can.title': 'Canary is for testing only',
    'can.1': 'Books, the tutor, Wi-Fi or sound may stop working after an update.',
    'can.2': 'The computer may need an update stick to be repaired.',
    'can.3': 'Never use Canary on a computer a child needs for school work or exams.',
    'can.ok': 'I understand. This is a spare computer for testing.',
    'up.switched': 'This computer now follows {ch}.',
    'err.pin_wrong': 'That PIN is not right.', 'err.pin_wrong_left': 'That PIN is not right. {n} tries left.',
    'err.rate_limited': 'Too many wrong PINs. Try again in {n} minutes.',
    'err.linked': 'This computer is linked to a dashboard. Change the channel there.',
    'err.not_kept': 'The PIN was right, but this version of Khoj OS cannot keep the channel yet. It needs an update first.',
    'err.policyd_unavailable': 'The settings service is not answering. Restart the computer and try again.',
    'err.paused': 'Updates are paused by a guardian.', 'err.busy': 'An update is already running.',
    'err.unavailable': 'Updates are not available on this computer.', 'err.generic': 'Something went wrong. Try again.',
    'err.pin_required': 'Enter the PIN.', 'err.nothing_staged': 'There is no update waiting.',
    'h.title': 'Help test Khoj OS',
    'h.lede': 'With your permission, this computer sends a few counts once a day. They help decide whether a new version is ready for everyone.',
    'h.on': 'Sending counts', 'h.off': 'Not sending',
    'h.what': 'What is sent, once a day:',
    'h.1': 'how many times the computer started, and how many starts reached the student\'s screen',
    'h.2': 'whether a new version failed to start and the computer went back to the old one',
    'h.3': 'how many times each Khoj service stopped by itself',
    'h.never': 'Never sent: names, the computer\'s name or id, addresses, what anyone did, typed, read or asked.',
    'h.example': 'See yesterday\'s counts, as they would be sent',
    'h.where': 'The counts go to the Khoj OS team\'s own server, which keeps only totals for all computers together.',
    'h.turn.on': 'Turn on', 'h.turn.off': 'Turn off',
    'h.policy': 'Set by the dashboard this computer is linked to.',
    'h.nosend': 'Sending is not set up on this computer, so nothing is sent even when this is on.',
    'h.dialog.on': 'Send daily counts?', 'h.dialog.off': 'Stop sending daily counts?',
    'h.done.on': 'Counts will be sent once a day, starting tomorrow.', 'h.done.off': 'Nothing more will be sent.',
    'fb.link': 'Something wrong? Send feedback',
    'ago.now': 'just now', 'ago.min': '{n} minutes ago', 'ago.hour': '{n} hours ago', 'ago.today': 'today at {t}',
    'ago.date': 'on {d} at {t}',
  },
  hi: {
    'up.settings': 'सेटिंग्स', 'up.title': 'सॉफ़्टवेयर अपडेट',
    'up.version': 'इस कंप्यूटर में Khoj OS का संस्करण',
    'up.unknown': 'संस्करण पता नहीं',
    'up.check': 'अपडेट खोजें', 'up.checking': 'खोजा जा रहा है…',
    'up.last': 'पिछली बार {when} देखा गया', 'up.never': 'कंप्यूटर चालू होने के बाद अभी तक नहीं देखा गया',
    'up.from': '{source} से', 'src.usb': 'USB स्टिक', 'src.lan': 'स्कूल नेटवर्क', 'src.internet': 'इंटरनेट',
    'st.idle': 'सब कुछ नया है', 'st.paused': 'अभिभावक ने अपडेट रोक रखे हैं',
    'st.checking': 'अपडेट खोजे जा रहे हैं…', 'st.downloading': 'अपडेट डाउनलोड हो रहा है…', 'st.staging': 'अपडेट तैयार हो रहा है…',
    'st.staged': 'संस्करण {v} तैयार है। कंप्यूटर अगली बार चालू होने पर यह शुरू होगा।',
    'st.rebooting': 'अपडेट पूरा करने के लिए कंप्यूटर दोबारा चालू हो रहा है…', 'st.booting': 'नया संस्करण शुरू हो रहा है…',
    'st.rolled_back': 'पिछला अपडेट शुरू नहीं हो पाया, इसलिए कंप्यूटर पहले वाले संस्करण पर लौट गया। कुछ भी नहीं खोया।',
    'st.error': 'पिछली खोज पूरी नहीं हुई। कंप्यूटर बाद में फिर कोशिश करेगा।',
    'st.unknown': 'इस कंप्यूटर पर अपडेट की जानकारी उपलब्ध नहीं है।',
    'res.up_to_date': 'सब कुछ नया है', 'res.no_source': 'अपडेट का कोई स्रोत नहीं मिला', 'res.metered': 'मोबाइल डेटा पर नहीं खोजा गया',
    'up.restart': 'अभी दोबारा चालू करें', 'up.restart.title': 'अपडेट पूरा करने के लिए दोबारा चालू करें?',
    'up.restart.body': 'पहले अपना काम सेव कर लें। जब कोई कंप्यूटर इस्तेमाल नहीं कर रहा होगा, तब यह अपने-आप दोबारा चालू होगा, या अभिभावक PIN से अभी।',
    'up.restart.ok': 'कंप्यूटर थोड़ी देर में दोबारा चालू होगा।',
    'up.channel': 'अपडेट चैनल',
    'up.channel.lede': 'चैनल तय करता है कि इस कंप्यूटर को नए संस्करण कितनी जल्दी मिलें।',
    'ch.stable': 'स्थिर (Stable)', 'ch.beta': 'बीटा (Beta)', 'ch.canary': 'कैनरी (Canary)',
    'pace.stable': 'सबसे लंबे समय तक जाँचा गया। हर उस कंप्यूटर के लिए जिसे बच्चा पढ़ाई के लिए इस्तेमाल करता है।',
    'pace.beta': 'नए संस्करण Stable से लगभग एक हफ़्ता पहले। घर पर जाँच करने वालों और पायलट स्कूलों के लिए।',
    'pace.canary': 'हर नया संस्करण उसी दिन। चीज़ें बिगड़ेंगी।',
    'up.here': 'यह कंप्यूटर',
    'up.switch': '{ch} पर जाएँ', 'up.switching': 'बदला जा रहा है…',
    'up.slower': 'जब तक {ch} में इससे नया संस्करण नहीं आता, यह कंप्यूटर अपना संस्करण रखेगा। यह कभी पुराने संस्करण पर नहीं लौटता।',
    'up.faster': 'कंप्यूटर नए चैनल का संस्करण तुरंत खोजेगा।',
    'up.pin.guardian': 'अभिभावक PIN', 'up.pin.admin': 'स्कूल एडमिन PIN',
    'up.by.admin': 'स्कूल में सिर्फ़ स्कूल एडमिन चैनल बदल सकते हैं।',
    'up.by.dashboard': 'यह कंप्यूटर {name} से जुड़ा है। चैनल वहीं, इस कंप्यूटर के पेज पर बदलें।',
    'up.dashboard': 'आपके डैशबोर्ड',
    'up.cancel': 'रद्द करें',
    'can.title': 'कैनरी सिर्फ़ जाँच के लिए है',
    'can.1': 'अपडेट के बाद किताबें, ट्यूटर, वाई-फ़ाई या आवाज़ काम करना बंद कर सकते हैं।',
    'can.2': 'कंप्यूटर ठीक करने के लिए अपडेट स्टिक की ज़रूरत पड़ सकती है।',
    'can.3': 'जिस कंप्यूटर की बच्चे को पढ़ाई या परीक्षा के लिए ज़रूरत है, उस पर कैनरी कभी न चलाएँ।',
    'can.ok': 'मैं समझता/समझती हूँ। यह जाँच के लिए अलग रखा कंप्यूटर है।',
    'up.switched': 'यह कंप्यूटर अब {ch} पर है।',
    'err.pin_wrong': 'यह PIN सही नहीं है।', 'err.pin_wrong_left': 'यह PIN सही नहीं है। {n} कोशिशें बाकी हैं।',
    'err.rate_limited': 'बहुत बार गलत PIN डाला गया। {n} मिनट बाद फिर कोशिश करें।',
    'err.linked': 'यह कंप्यूटर डैशबोर्ड से जुड़ा है। चैनल वहीं बदलें।',
    'err.not_kept': 'PIN सही था, पर Khoj OS का यह संस्करण अभी चैनल नहीं रख सकता। पहले इसे अपडेट करना होगा।',
    'err.policyd_unavailable': 'सेटिंग्स सेवा जवाब नहीं दे रही। कंप्यूटर दोबारा चालू करके फिर कोशिश करें।',
    'err.paused': 'अभिभावक ने अपडेट रोक रखे हैं।', 'err.busy': 'एक अपडेट पहले से चल रहा है।',
    'err.unavailable': 'इस कंप्यूटर पर अपडेट उपलब्ध नहीं हैं।', 'err.generic': 'कुछ गड़बड़ हो गई। फिर कोशिश करें।',
    'err.pin_required': 'PIN डालें।', 'err.nothing_staged': 'कोई अपडेट इंतज़ार में नहीं है।',
    'h.title': 'Khoj OS की जाँच में मदद करें',
    'h.lede': 'आपकी अनुमति से यह कंप्यूटर दिन में एक बार कुछ गिनतियाँ भेजता है। इनसे तय होता है कि नया संस्करण सबके लिए तैयार है या नहीं।',
    'h.on': 'गिनतियाँ भेजी जा रही हैं', 'h.off': 'नहीं भेजी जा रहीं',
    'h.what': 'दिन में एक बार यह भेजा जाता है:',
    'h.1': 'कंप्यूटर कितनी बार चालू हुआ, और उनमें से कितनी बार विद्यार्थी की स्क्रीन तक पहुँचा',
    'h.2': 'क्या कोई नया संस्करण शुरू नहीं हो पाया और कंप्यूटर पुराने पर लौट गया',
    'h.3': 'हर Khoj सेवा कितनी बार अपने-आप रुक गई',
    'h.never': 'कभी नहीं भेजा जाता: नाम, कंप्यूटर का नाम या आईडी, पते, किसी ने क्या किया, टाइप किया, पढ़ा या पूछा।',
    'h.example': 'कल की गिनतियाँ देखें, जैसी वे भेजी जाएँगी',
    'h.where': 'गिनतियाँ Khoj OS टीम के अपने सर्वर पर जाती हैं, जो सभी कंप्यूटरों की सिर्फ़ कुल संख्या रखता है।',
    'h.turn.on': 'चालू करें', 'h.turn.off': 'बंद करें',
    'h.policy': 'यह उस डैशबोर्ड से तय होता है जिससे यह कंप्यूटर जुड़ा है।',
    'h.nosend': 'इस कंप्यूटर पर भेजना शुरू नहीं हुआ है, इसलिए चालू होने पर भी कुछ नहीं भेजा जाता।',
    'h.dialog.on': 'रोज़ की गिनतियाँ भेजें?', 'h.dialog.off': 'रोज़ की गिनतियाँ भेजना बंद करें?',
    'h.done.on': 'कल से दिन में एक बार गिनतियाँ भेजी जाएँगी।', 'h.done.off': 'अब आगे कुछ नहीं भेजा जाएगा।',
    'fb.link': 'कुछ गड़बड़ है? फ़ीडबैक भेजें',
    'ago.now': 'अभी', 'ago.min': '{n} मिनट पहले', 'ago.hour': '{n} घंटे पहले', 'ago.today': 'आज {t} बजे',
    'ago.date': '{d} को {t} बजे',
  },
});

const $ = s => document.querySelector(s);
const view = $('#view');
const CHANNELS = ['stable', 'beta', 'canary'];
const SPEED = { stable: 0, beta: 1, canary: 2 };
let st = null, health = null, pick = null, timer = 0;

function ago(iso) {
  if (!iso) return null;
  const d = new Date(iso);
  if (isNaN(d)) return null;
  const min = Math.round((Date.now() - d) / 60000);
  if (min < 1) return t('ago.now');
  if (min < 60) return t('ago.min', { n: min });
  if (min < 6 * 60) return t('ago.hour', { n: Math.round(min / 60) });
  if (d.toDateString() === new Date().toDateString()) return t('ago.today', { t: formatTime(d) });
  return t('ago.date', { d: formatDate(d), t: formatTime(d) });
}

function stateLine(s) {
  let cls = 'is-ok', text;
  switch (s.state) {
    case 'checking': case 'downloading': case 'staging': case 'rebooting': case 'booting': cls = 'is-busy'; break;
    case 'staged': case 'paused': cls = 'is-warn'; break;
    case 'error': case 'rolled_back': cls = 'is-bad'; break;
    case 'unknown': cls = ''; break;
  }
  if (s.paused && s.state === 'idle') { s = { ...s, state: 'paused' }; cls = 'is-warn'; }
  text = t('st.' + s.state, { v: s.staged_version || '' });
  if (text === 'st.' + s.state) text = s.state;
  if (s.state === 'idle' && s.check_result && t('res.' + s.check_result) !== 'res.' + s.check_result) text = t('res.' + s.check_result);
  return `<span class="u-dot ${cls}"></span><span>${esc(text)}</span>`;
}

function pinLabel() { return t(st.change_with === 'admin_pin' ? 'up.pin.admin' : 'up.pin.guardian'); }

function errText(e) {
  if (e.code === 'pin_wrong' && e.data?.attempts_left != null) return t('err.pin_wrong_left', { n: e.data.attempts_left });
  if (e.code === 'rate_limited') return t('err.rate_limited', { n: Math.max(1, Math.ceil((e.data?.retry_after || 60) / 60)) });
  const k = 'err.' + e.code;
  return t(k) !== k ? t(k) : t('err.generic');
}

// Like api(), but keeps the error body (attempts_left, retry_after).
async function call(path, body) {
  const res = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), cache: 'no-store' });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { code: data.error, data, status: res.status });
  return data;
}

function render() {
  if (!st) return;
  const checked = ago(st.checked_at);
  const busy = ['checking', 'downloading', 'staging', 'rebooting', 'booting'].includes(st.state);
  const locked = st.change_with === 'dashboard';
  const name = st.server_name || t('up.dashboard');
  view.innerHTML = `
    <section class="u-hero" aria-labelledby="ver-l">
      <span class="u-version-label" id="ver-l">${esc(t('up.version'))}</span>
      <span class="u-version k-selectable">${esc(st.version === 'unknown' ? t('up.unknown') : st.version)}</span>
      <div class="u-state" role="status">${stateLine(st)}</div>
      <span class="u-meta">${esc(checked ? t('up.last', { when: checked }) : t('up.never'))}${st.source && st.state === 'staged' ? ' · ' + esc(t('up.from', { source: t('src.' + st.source) })) : ''}</span>
      <div class="b-actions" style="margin-top:.25rem">
        <button type="button" class="k-btn ${st.state === 'staged' ? '' : 'k-btn--primary'}" id="check" ${busy || !st.available || st.paused ? 'disabled' : ''}>
          ${esc(t(busy ? 'up.checking' : 'up.check'))}</button>
        ${st.state === 'staged' ? `<button type="button" class="k-btn k-btn--primary" id="restart">${esc(t('up.restart'))}</button>` : ''}
      </div>
    </section>

    <section class="b-section" aria-labelledby="ch-l">
      <h2 class="k-h2" id="ch-l">${esc(t('up.channel'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('up.channel.lede'))}</p>
      <div class="u-lane" role="group" aria-labelledby="ch-l">
        ${CHANNELS.map(c => `<button type="button" class="u-stop ${c === st.channel ? 'is-current' : ''}" data-ch="${c}"
            aria-pressed="${pick === c}" ${locked || c === st.channel ? 'disabled' : ''}
            aria-describedby="pace-${c}">
          <span class="u-stop-here">${c === st.channel ? esc(t('up.here')) : ''}</span>
          <span class="u-stop-name">${esc(t('ch.' + c))}</span>
          <span class="u-stop-pace" id="pace-${c}">${esc(t('pace.' + c))}</span>
        </button>`).join('')}
      </div>
      ${locked ? `<div class="b-banner" style="margin-top:1rem"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#info"></use></svg>
        <span>${esc(t('up.by.dashboard', { name }))}</span></div>` : ''}
      ${!locked && st.change_with === 'admin_pin' ? `<p class="b-note" style="margin-top:1rem">${esc(t('up.by.admin'))}</p>` : ''}
      <div id="panel"></div>
    </section>

    <section class="b-section" id="health"></section>
    <p class="b-section"><a class="k-btn k-btn--quiet" href="/feedback/">
      <svg class="k-icon b-icon-sm" aria-hidden="true"><use href="/img/beta-icons.svg#send"></use></svg> ${esc(t('fb.link'))}</a></p>`;
  $('#check')?.addEventListener('click', checkNow);
  $('#restart')?.addEventListener('click', restart);
  view.querySelectorAll('.u-stop:not(:disabled)').forEach(b => b.addEventListener('click', () => {
    pick = pick === b.dataset.ch ? null : b.dataset.ch;
    render();
    $('#pin')?.focus();
  }));
  renderPanel();
  renderHealth();
}

function renderPanel() {
  const box = $('#panel');
  if (!pick || !box) return;
  const canary = pick === 'canary';
  const slower = SPEED[pick] < SPEED[st.channel];
  box.innerHTML = `
    <form class="u-panel" id="switch" novalidate>
      <h3 class="k-h2">${esc(t('up.switch', { ch: t('ch.' + pick) }))}</h3>
      <p class="b-note">${esc(slower ? t('up.slower', { ch: t('ch.' + pick) }) : t('up.faster'))}</p>
      ${canary ? `<div class="u-warn" role="alert">
        <h3><svg class="k-icon b-icon-sm" aria-hidden="true"><use href="/shared/icons.svg#alert"></use></svg>${esc(t('can.title'))}</h3>
        <ul><li>${esc(t('can.1'))}</li><li>${esc(t('can.2'))}</li><li>${esc(t('can.3'))}</li></ul>
        <label class="k-check"><input type="checkbox" id="risk"> <span>${esc(t('can.ok'))}</span></label>
      </div>` : ''}
      <label class="k-field"><span class="k-field-label">${esc(pinLabel())}</span>
        <input class="k-input" id="pin" type="password" inputmode="numeric" autocomplete="off" minlength="4" maxlength="64"></label>
      <p class="k-field-error" id="pin-err" role="alert" hidden></p>
      <div class="b-actions" style="margin-top:0">
        <button type="button" class="k-btn" id="cancel">${esc(t('up.cancel'))}</button>
        <button type="submit" class="k-btn ${canary ? 'k-btn--danger' : 'k-btn--primary'}" id="go" ${canary ? 'disabled' : ''}>
          ${esc(t('up.switch', { ch: t('ch.' + pick) }))}</button>
      </div>
    </form>`;
  $('#risk')?.addEventListener('change', e => { $('#go').disabled = !e.target.checked; });
  $('#cancel').addEventListener('click', () => { pick = null; render(); });
  $('#switch').addEventListener('submit', async e => {
    e.preventDefault();
    const err = $('#pin-err');
    const pin = $('#pin').value.trim();
    if (!pin) { err.textContent = t('err.pin_required'); err.hidden = false; return; }
    const go = $('#go');
    go.disabled = true; go.textContent = t('up.switching');
    try {
      st = await call('/api/updates/v1/channel', { guardian_pin: pin, channel: pick, accept_risk: !!$('#risk')?.checked });
      const ch = pick;
      pick = null;
      render();
      toast({ title: t('up.switched', { ch: t('ch.' + ch) }), kind: 'info' });
      poll(3000);
    } catch (x) {
      err.textContent = errText(x); err.hidden = false;
      go.disabled = canary && !$('#risk')?.checked; go.textContent = t('up.switch', { ch: t('ch.' + pick) });
      $('#pin').select();
    }
  });
}

function renderHealth() {
  const box = $('#health');
  if (!box || !health) return;
  const on = health.opt_in, policy = health.source === 'policy';
  box.innerHTML = `
    <div class="u-card" aria-labelledby="h-l">
      <div class="u-switch-row">
        <h2 class="k-h2" id="h-l">${esc(t('h.title'))}</h2>
        <span class="u-pill ${on ? 'is-on' : ''}">${esc(t(on ? 'h.on' : 'h.off'))}</span>
      </div>
      <p class="b-note">${esc(t('h.lede'))}</p>
      <div><p class="b-label" style="margin:0 0 .25rem">${esc(t('h.what'))}</p>
        <ul class="b-list"><li>${esc(t('h.1'))}</li><li>${esc(t('h.2'))}</li><li>${esc(t('h.3'))}</li></ul></div>
      <p class="b-note">${esc(t('h.never'))} ${esc(t('h.where'))}</p>
      <details class="b-more" style="margin-top:0"><summary>${esc(t('h.example'))}</summary>
        <pre class="b-raw b-mono k-selectable">${esc(JSON.stringify(health.example, null, 2))}</pre></details>
      ${!health.sending ? `<p class="b-note">${esc(t('h.nosend'))}</p>` : ''}
      ${policy ? `<p class="b-note">${esc(t('h.policy'))}</p>` : `<div class="b-actions" style="margin-top:0">
        <button type="button" class="k-btn ${on ? '' : 'k-btn--primary'}" id="h-toggle">${esc(t(on ? 'h.turn.off' : 'h.turn.on'))}</button></div>`}
    </div>`;
  $('#h-toggle')?.addEventListener('click', async () => {
    const want = !on;
    const r = await dialog({ title: t(want ? 'h.dialog.on' : 'h.dialog.off'), body: want ? t('h.never') : '', iconName: 'info',
      fields: [{ id: 'pin', label: pinLabel(), type: 'password' }],
      actions: [{ id: 'cancel', label: t('up.cancel') }, { id: 'ok', label: t(want ? 'h.turn.on' : 'h.turn.off'), kind: 'primary' }] });
    if (r.action !== 'ok') return;
    try {
      await call('/api/health/v1/opt-in', { guardian_pin: r.values.pin, opt_in: want });
      health = await api('/api/health/v1');
      renderHealth();
      toast({ title: t(want ? 'h.done.on' : 'h.done.off') });
    } catch (x) { toast({ title: errText(x), kind: 'error' }); }
  });
}

async function checkNow() {
  const b = $('#check');
  b.disabled = true; b.textContent = t('up.checking');
  try { await call('/api/updates/v1/check', {}); st.state = 'checking'; render(); poll(2000); }
  catch (x) { toast({ title: errText(x), kind: 'error' }); render(); }
}

async function restart() {
  const r = await dialog({ title: t('up.restart.title'), body: t('up.restart.body'), iconName: 'restart',
    fields: [{ id: 'pin', label: pinLabel(), type: 'password' }],
    actions: [{ id: 'cancel', label: t('up.cancel') }, { id: 'ok', label: t('up.restart'), kind: 'primary' }] });
  if (r.action !== 'ok') return;
  try { await call('/api/updates/v1/restart', { guardian_pin: r.values.pin }); toast({ title: t('up.restart.ok') }); }
  catch (x) { toast({ title: errText(x), kind: 'error' }); }
}

async function load() {
  try { st = await api('/api/updates/v1/status'); } catch { st = st || { state: 'unknown', version: 'unknown', channel: 'stable', change_with: 'guardian_pin' }; }
  try { health = await api('/api/health/v1'); } catch { health = null; }
  // Keep a half-typed PIN: only redraw when nothing is being typed.
  if (!pick) render(); else { const h = $('#health'); if (h) renderHealth(); }
}

function poll(ms) {
  clearTimeout(timer);
  timer = setTimeout(async () => {
    await load();
    const busy = ['checking', 'downloading', 'staging', 'rebooting', 'booting'].includes(st?.state);
    poll(busy ? 3000 : 30000);
  }, ms);
}

onLang(() => { render(); applyI18n(); });
load().then(() => poll(30000));
