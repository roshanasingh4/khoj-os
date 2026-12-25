// Teacher view of the classroom hub (http://127.0.0.1:8736/): how many phones are connected, how they join,
// and starting or stopping the hub with the parent or teacher PIN. It never shows which phones they are.
import { t, addStrings, addCatalog, onLang, api, setRouter, esc, icon } from '/shared/khoj-os.js';
import { qrSvg } from './qr.js';

addStrings({
  en: {
    'th.title': 'Phones in class', 'th.now': 'Now',
    'th.lede': 'Phones in this room join this computer\'s Wi-Fi and use the books, Wikipedia, coding and the tutor. No internet is needed.',
    'th.start': 'Turn on Phones in class', 'th.stop': 'Turn off Phones in class',
    'th.on': 'On: phones can join', 'th.off': 'Off: phones can\'t join', 'th.starting': 'Turning on…', 'th.stopping': 'Turning off…',
    'th.failed': 'Phones in class couldn\'t turn on',
    'th.phones': 'phones connected', 'th.phone': 'phone connected', 'th.max': 'Room for up to {n} phones.',
    'th.adapter.usb-wifi': 'Wi-Fi from the USB adapter.', 'th.adapter.ethernet': 'Through the access point on the network cable.',
    'th.adapter.onboard-wifi': 'Wi-Fi from this computer\'s own adapter, which serves about 10 phones. A USB Wi-Fi adapter or an access point serves the whole class.',
    'th.why.exam_mode': 'Exam mode is on, so phones can\'t join. To turn it off, go to Settings, then Exam mode.',
    'th.why.policy_off': 'The school\'s settings keep Phones in class off on this computer.',
    'th.why.policy_unavailable': 'Khoj can\'t read this computer\'s settings right now, so phones can\'t join. Restart the computer if this doesn\'t clear.',
    'th.why.no_adapter': 'No Wi-Fi adapter here can make a hotspot. Plug in a USB Wi-Fi adapter, or connect an access point to the network port.',
    'th.why.no_ap_support': 'This Wi-Fi adapter couldn\'t make a hotspot. Try a USB Wi-Fi adapter.',
    'th.why.network_failed': 'The classroom network couldn\'t be set up. Check the adapter or cable and start again.',
    'th.why.no_firewall': 'The classroom network was not started because its firewall could not be set up. Restart the computer; if it happens again, the system needs repair.',
    'th.timekey': 'Clock key for the lab computers (time from this computer):', 'th.timekey.show': 'Details for lab computers',
    'th.why.policy_on': 'The school\'s settings keep Phones in class on.',
    'th.join': 'How students join', 'th.join.off': 'Turn on Phones in class first, then students can join.',
    'th.step1': 'Scan the code with the phone camera, or join this Wi-Fi:', 'th.ssid': 'Wi-Fi', 'th.password': 'Password',
    'th.step2': 'Khoj opens by itself. If it doesn\'t, open the browser and type',
    'th.qr': 'Wi-Fi code for {ssid}', 'th.pass.hint': 'Type it without spaces.',
    'th.big': 'Show code on full screen', 'th.big.close': 'Close',
    'th.privacy': 'Khoj only counts phones. It doesn\'t see whose they are, and it keeps no record of what anyone reads or asks.',
    'th.pin.start': 'Turn on Phones in class?', 'th.pin.stop': 'Turn off Phones in class?',
    'th.pin.body': 'Enter the parent or teacher PIN (set when this computer was first started).',
    'th.pin.stop.body': 'Phones will lose the books and the tutor. Enter the parent or teacher PIN.',
    'th.pin': 'Parent or teacher PIN', 'th.pin.show': 'Show PIN', 'th.pin.wrong': 'Wrong PIN.', 'th.pin.left': 'Wrong PIN. {n} tries left.',
    'th.pin.wait': 'Too many wrong PINs. Try again in {n} minutes.', 'th.err': 'That didn\'t work. Try again.',
  },
  hi: {
    'th.title': 'कक्षा के फ़ोन', 'th.now': 'अभी',
    'th.lede': 'इस कमरे के फ़ोन इस कंप्यूटर के वाई-फ़ाई से जुड़कर किताबें, विकिपीडिया, कोडिंग और ट्यूटर चलाते हैं। इंटरनेट की ज़रूरत नहीं।',
    'th.start': 'कक्षा के फ़ोन चालू करें', 'th.stop': 'कक्षा के फ़ोन बंद करें',
    'th.on': 'चालू है: फ़ोन जुड़ सकते हैं', 'th.off': 'बंद है: फ़ोन नहीं जुड़ सकते', 'th.starting': 'चालू हो रहा है…', 'th.stopping': 'बंद हो रहा है…',
    'th.failed': '“कक्षा के फ़ोन” चालू नहीं हो पाया',
    'th.phones': 'फ़ोन जुड़े हैं', 'th.phone': 'फ़ोन जुड़ा है', 'th.max': '{n} फ़ोन तक जुड़ सकते हैं।',
    'th.adapter.usb-wifi': 'USB अडैप्टर से वाई-फ़ाई।', 'th.adapter.ethernet': 'नेटवर्क केबल पर लगे ऐक्सेस पॉइंट से।',
    'th.adapter.onboard-wifi': 'इस कंप्यूटर के अपने अडैप्टर से वाई-फ़ाई, जो लगभग 10 फ़ोन चला पाता है। USB वाई-फ़ाई अडैप्टर या ऐक्सेस पॉइंट पूरी कक्षा चला सकता है।',
    'th.why.exam_mode': 'परीक्षा मोड चालू है, इसलिए फ़ोन नहीं जुड़ सकते। बंद करने के लिए सेटिंग्स में “परीक्षा मोड” खोलें।',
    'th.why.policy_off': 'स्कूल की सेटिंग्स इस कंप्यूटर पर “कक्षा के फ़ोन” बंद रखती हैं।',
    'th.why.policy_unavailable': 'Khoj अभी इस कंप्यूटर की सेटिंग्स नहीं पढ़ पा रहा, इसलिए फ़ोन नहीं जुड़ सकते। ठीक न हो तो कंप्यूटर फिर से चालू करें।',
    'th.why.no_adapter': 'यहाँ कोई वाई-फ़ाई अडैप्टर हॉटस्पॉट नहीं बना सकता। USB वाई-फ़ाई अडैप्टर लगाएँ, या नेटवर्क पोर्ट से ऐक्सेस पॉइंट जोड़ें।',
    'th.why.no_ap_support': 'यह वाई-फ़ाई अडैप्टर हॉटस्पॉट नहीं बना पाया। USB वाई-फ़ाई अडैप्टर आज़माएँ।',
    'th.why.network_failed': 'कक्षा का नेटवर्क नहीं बन पाया। अडैप्टर या केबल जाँचकर फिर चालू करें।',
    'th.why.no_firewall': 'कक्षा का नेटवर्क चालू नहीं हुआ, क्योंकि उसका फ़ायरवॉल नहीं बन पाया। कंप्यूटर फिर से चालू करें; दोबारा हो तो सिस्टम की मरम्मत ज़रूरी है।',
    'th.timekey': 'लैब कंप्यूटरों के लिए घड़ी की कुंजी (इस कंप्यूटर का समय):', 'th.timekey.show': 'लैब कंप्यूटरों के लिए जानकारी',
    'th.why.policy_on': 'स्कूल की सेटिंग्स “कक्षा के फ़ोन” चालू रखती हैं।',
    'th.join': 'छात्र कैसे जुड़ें', 'th.join.off': 'पहले “कक्षा के फ़ोन” चालू करें, फिर छात्र जुड़ पाएँगे।',
    'th.step1': 'फ़ोन के कैमरे से कोड स्कैन करें, या इस वाई-फ़ाई से जुड़ें:', 'th.ssid': 'वाई-फ़ाई', 'th.password': 'पासवर्ड',
    'th.step2': 'Khoj अपने आप खुलता है। न खुले, तो ब्राउज़र खोलकर लिखें',
    'th.qr': '{ssid} का वाई-फ़ाई कोड', 'th.pass.hint': 'बिना स्पेस के लिखें।',
    'th.big': 'कोड बड़ा दिखाएँ', 'th.big.close': 'बंद करें',
    'th.privacy': 'Khoj सिर्फ़ फ़ोन गिनता है। उसे नहीं पता कि फ़ोन किसके हैं, और वह कोई रिकॉर्ड नहीं रखता कि किसने क्या पढ़ा या पूछा।',
    'th.pin.start': 'कक्षा के फ़ोन चालू करें?', 'th.pin.stop': 'कक्षा के फ़ोन बंद करें?',
    'th.pin.body': 'माता-पिता या टीचर का पिन डालें (जो कंप्यूटर पहली बार चालू करते समय बना था)।',
    'th.pin.stop.body': 'फ़ोन पर किताबें और ट्यूटर बंद हो जाएँगे। माता-पिता या टीचर का पिन डालें।',
    'th.pin': 'माता-पिता या टीचर का पिन', 'th.pin.show': 'पिन दिखाएँ', 'th.pin.wrong': 'पिन गलत है।', 'th.pin.left': 'पिन गलत है। {n} बार और कोशिश कर सकते हैं।',
    'th.pin.wait': 'बहुत बार गलत पिन डाला गया। {n} मिनट बाद फिर कोशिश करें।', 'th.err': 'यह नहीं हो पाया। फिर कोशिश करें।',
  },
});

// The other six languages (en and hi are the table above, extracted to the same folder).
await addCatalog('/i18n/');

// The system bar's Home button goes back to the Khoj home on khoj-web.
setRouter(path => { if (path === '/') { location.assign('http://127.0.0.1:8730/'); return true; } return false; });

const $ = id => document.getElementById(id);
let st = null, qrFor = '';

function wifiQR(ssid, pass) {
  const e = s => s.replace(/([\\;,:"])/g, '\\$1');
  return `WIFI:T:WPA;S:${e(ssid)};P:${e(pass)};;`;
}

function render() {
  if (!st) return;
  const now = $('now');
  now.dataset.state = st.state;
  $('state-text').textContent = t('th.' + st.state);
  $('count').textContent = st.state === 'on' ? st.clients : 0;
  $('count-label').textContent = t(st.clients === 1 && st.state === 'on' ? 'th.phone' : 'th.phones');
  const why = st.reason || (st.policy === 'on' ? 'policy_on' : '');
  $('reason').hidden = !why;
  $('reason').textContent = why ? t('th.why.' + why) : '';
  const meta = [];
  if (st.state === 'on' && st.adapter) meta.push(t('th.adapter.' + st.adapter));
  if (st.state === 'on' && st.max_clients) meta.push(t('th.max', { n: st.max_clients }));
  $('meta').textContent = meta.join(' ');
  const on = st.state === 'on' || st.state === 'starting';
  const btn = $('action');
  btn.textContent = t(on ? 'th.stop' : 'th.start');
  btn.className = 'k-btn th-action ' + (on ? '' : 'k-btn--primary');
  btn.disabled = st.state === 'stopping' || (!on && !st.allowed) || (on && st.policy === 'on');
  $('timekey-row').hidden = !st.time_key;
  $('timekey').textContent = st.time_key || '';
  // Off: the code and password don't work yet, so the card says to turn it on first.
  $('join').dataset.off = String(st.state !== 'on');
  $('join-off').hidden = st.state === 'on';
  $('ssid').textContent = st.ssid;
  const grouped = st.password.replace(/(\d{4})(?=\d)/g, '$1 ');
  $('password').textContent = $('big-password').textContent = grouped;
  $('big-ssid').textContent = st.ssid;
  $('big-open').disabled = st.state !== 'on';
  if (st.state !== 'on' && $('big').open) $('big').close();
  const code = wifiQR(st.ssid, st.password);
  if (code !== qrFor) {
    const svg = qrSvg(code, { label: t('th.qr', { ssid: st.ssid }) });
    $('qr').innerHTML = $('big-qr').innerHTML = svg;
    qrFor = code;
  }
}

async function refresh() {
  try { st = await api('/v1/status', { timeout: 6000 }); render(); } catch { /* keep the last state */ }
}

// Like the shared api(), but keeps the server's reply on the error (attempts_left, retry_after), which the
// wrong-PIN message needs.
async function post(path, body, timeout) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const res = await fetch(path, {
      method: 'POST', signal: ctl.signal, cache: 'no-store',
      headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { status: res.status, code: data.error, data });
    return data;
  } finally { clearTimeout(timer); }
}

function pinError(e) {
  const d = e.data || {};
  const wait = () => t('th.pin.wait', { n: Math.max(1, Math.ceil((d.retry_after || 900) / 60)) });
  if (e.code === 'rate_limited' || (e.code === 'pin_wrong' && d.attempts_left === 0 && d.retry_after)) return wait();
  if (e.code === 'pin_wrong') return Number.isFinite(d.attempts_left) ? t('th.pin.left', { n: d.attempts_left }) : t('th.pin.wrong');
  return t('th.err');
}

// The PIN dialog stays open until the PIN is right (or the teacher cancels), and says what went wrong inside it.
function toggle() {
  const start = !(st.state === 'on' || st.state === 'starting');
  const d = document.createElement('dialog');
  d.className = 'k-dialog th-pin';
  d.setAttribute('aria-labelledby', 'pin-t');
  d.setAttribute('aria-describedby', 'pin-b');
  d.innerHTML = `${icon('lock', 'k-dialog-icon')}
    <h2 class="k-dialog-title" id="pin-t">${esc(t(start ? 'th.pin.start' : 'th.pin.stop'))}</h2>
    <p class="k-dialog-body" id="pin-b">${esc(t(start ? 'th.pin.body' : 'th.pin.stop.body'))}</p>
    <form class="th-pin-form" novalidate>
      <div class="k-dialog-fields">
        <label class="k-field"><span class="k-field-label">${esc(t('th.pin'))}</span>
          <input class="k-input th-pin-input" name="pin" type="password" inputmode="numeric" autocomplete="off" spellcheck="false"
            aria-describedby="pin-err" required></label>
        <p class="k-field-error th-pin-err" id="pin-err" role="alert" hidden></p>
        <label class="k-check"><input type="checkbox" name="show"> ${esc(t('th.pin.show'))}</label>
      </div>
      <div class="k-dialog-actions">
        <button class="k-btn" type="button" value="cancel">${esc(t('cancel'))}</button>
        <button class="k-btn ${start ? 'k-btn--primary' : 'k-btn--danger'}" type="submit">${esc(t(start ? 'th.start' : 'th.stop'))}</button>
      </div>
    </form>`;
  const form = d.querySelector('form'), input = d.querySelector('.th-pin-input'), err = d.querySelector('.th-pin-err');
  const ok = form.querySelector('[type="submit"]');
  d.querySelector('[name="show"]').addEventListener('change', e => { input.type = e.target.checked ? 'text' : 'password'; });
  d.querySelector('[value="cancel"]').addEventListener('click', () => d.close());
  d.addEventListener('close', () => { d.remove(); refresh(); });
  const say = msg => { err.textContent = msg; err.hidden = !msg; input.setAttribute('aria-invalid', msg ? 'true' : 'false'); };
  form.addEventListener('submit', async e => {
    e.preventDefault();
    if (ok.disabled) return;
    const pin = input.value;
    if (!pin) { input.focus(); return; }
    ok.disabled = true; say('');
    try {
      st = await post(start ? '/v1/start' : '/v1/stop', { guardian_pin: pin }, 15000);
      render();
      d.close();
    } catch (e) {
      if (e.code === 'not_allowed') { d.close(); return; }
      say(pinError(e));
      input.value = ''; input.focus();
    } finally { ok.disabled = false; }
  });
  document.body.append(d);
  d.showModal();
  input.focus();
}

$('action').addEventListener('click', toggle);
// Full screen: Esc or the Close button goes back (a <dialog> closes on Esc by itself).
$('big-open').addEventListener('click', () => { $('big').showModal(); $('big-close').focus(); });
$('big-close').addEventListener('click', () => $('big').close());
onLang(render);
refresh();
setInterval(refresh, 4000);
