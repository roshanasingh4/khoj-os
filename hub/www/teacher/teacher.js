// Teacher view of the classroom hub (http://127.0.0.1:8736/): how many phones are connected, how they join,
// and starting or stopping the hub with the guardian PIN. It never shows which phones they are.
import { t, addStrings, onLang, dialog, toast, api, setRouter } from '/shared/khoj-os.js';
import { qrSvg } from './qr.js';

addStrings({
  en: {
    'th.title': 'Classroom hub', 'th.now': 'Now',
    'th.lede': 'Phones in this room join this computer\'s Wi-Fi and use the books, Wikipedia, coding and the tutor. No internet is needed.',
    'th.start': 'Start the hub', 'th.stop': 'Stop the hub',
    'th.on': 'The hub is on', 'th.off': 'The hub is off', 'th.starting': 'Starting the hub…', 'th.stopping': 'Stopping the hub…',
    'th.failed': 'The hub couldn\'t start',
    'th.phones': 'phones connected', 'th.phone': 'phone connected', 'th.max': 'Room for up to {n} phones.',
    'th.adapter.usb-wifi': 'Wi-Fi from the USB adapter.', 'th.adapter.ethernet': 'Through the access point on the network cable.',
    'th.adapter.onboard-wifi': 'Wi-Fi from this computer\'s own adapter, which serves about 10 phones. A USB Wi-Fi adapter or an access point serves the whole class.',
    'th.why.exam_mode': 'Exam mode is on, so the hub stays off.',
    'th.why.policy_off': 'The school\'s settings keep the hub off on this computer.',
    'th.why.policy_unavailable': 'Khoj can\'t read this computer\'s settings right now, so the hub stays off. Restart the computer if this doesn\'t clear.',
    'th.why.no_adapter': 'No Wi-Fi adapter here can make a hotspot. Plug in a USB Wi-Fi adapter, or connect an access point to the network port.',
    'th.why.no_ap_support': 'This Wi-Fi adapter couldn\'t make a hotspot. Try a USB Wi-Fi adapter.',
    'th.why.network_failed': 'The classroom network couldn\'t be set up. Check the adapter or cable and start again.',
    'th.why.no_firewall': 'The classroom network was not started because its firewall could not be set up. Restart the computer; if it happens again, the system needs repair.',
    'th.timekey': 'Clock key for the lab computers (hub time):',
    'th.why.policy_on': 'The school\'s settings keep the hub on.',
    'th.join': 'How students join',
    'th.step1': 'Scan the code with the phone camera, or join this Wi-Fi:', 'th.ssid': 'Wi-Fi', 'th.password': 'Password',
    'th.step2': 'Khoj opens by itself. If it doesn\'t, open the browser and type',
    'th.qr': 'Wi-Fi code for {ssid}',
    'th.privacy': 'Khoj only counts phones. It doesn\'t see whose they are, and it keeps no record of what anyone reads or asks.',
    'th.pin.start': 'Start the classroom hub?', 'th.pin.stop': 'Stop the classroom hub?',
    'th.pin.body': 'Enter the guardian PIN.', 'th.pin.stop.body': 'Phones will lose the books and the tutor. Enter the guardian PIN.',
    'th.pin': 'Guardian PIN', 'th.pin.wrong': 'That PIN isn\'t right.', 'th.pin.left': 'That PIN isn\'t right. {n} tries left.',
    'th.pin.wait': 'Too many wrong PINs. Try again in {n} minutes.', 'th.err': 'That didn\'t work. Try again.',
  },
  hi: {
    'th.title': 'कक्षा हब', 'th.now': 'अभी',
    'th.lede': 'इस कमरे के फ़ोन इस कंप्यूटर के वाई-फ़ाई से जुड़कर किताबें, विकिपीडिया, कोडिंग और ट्यूटर चलाते हैं। इंटरनेट की ज़रूरत नहीं।',
    'th.start': 'हब चालू करें', 'th.stop': 'हब बंद करें',
    'th.on': 'हब चालू है', 'th.off': 'हब बंद है', 'th.starting': 'हब चालू हो रहा है…', 'th.stopping': 'हब बंद हो रहा है…',
    'th.failed': 'हब चालू नहीं हो पाया',
    'th.phones': 'फ़ोन जुड़े हैं', 'th.phone': 'फ़ोन जुड़ा है', 'th.max': '{n} फ़ोन तक जुड़ सकते हैं।',
    'th.adapter.usb-wifi': 'USB अडैप्टर से वाई-फ़ाई।', 'th.adapter.ethernet': 'नेटवर्क केबल पर लगे ऐक्सेस पॉइंट से।',
    'th.adapter.onboard-wifi': 'इस कंप्यूटर के अपने अडैप्टर से वाई-फ़ाई, जो लगभग 10 फ़ोन चला पाता है। USB वाई-फ़ाई अडैप्टर या ऐक्सेस पॉइंट पूरी कक्षा चला सकता है।',
    'th.why.exam_mode': 'परीक्षा मोड चालू है, इसलिए हब बंद रहेगा।',
    'th.why.policy_off': 'स्कूल की सेटिंग्स इस कंप्यूटर पर हब बंद रखती हैं।',
    'th.why.policy_unavailable': 'Khoj अभी इस कंप्यूटर की सेटिंग्स नहीं पढ़ पा रहा, इसलिए हब बंद रहेगा। ठीक न हो तो कंप्यूटर फिर से चालू करें।',
    'th.why.no_adapter': 'यहाँ कोई वाई-फ़ाई अडैप्टर हॉटस्पॉट नहीं बना सकता। USB वाई-फ़ाई अडैप्टर लगाएँ, या नेटवर्क पोर्ट से ऐक्सेस पॉइंट जोड़ें।',
    'th.why.no_ap_support': 'यह वाई-फ़ाई अडैप्टर हॉटस्पॉट नहीं बना पाया। USB वाई-फ़ाई अडैप्टर आज़माएँ।',
    'th.why.network_failed': 'कक्षा का नेटवर्क नहीं बन पाया। अडैप्टर या केबल जाँचकर फिर चालू करें।',
    'th.why.no_firewall': 'कक्षा का नेटवर्क चालू नहीं हुआ, क्योंकि उसका फ़ायरवॉल नहीं बन पाया। कंप्यूटर फिर से चालू करें; दोबारा हो तो सिस्टम की मरम्मत ज़रूरी है।',
    'th.timekey': 'लैब कंप्यूटरों के लिए घड़ी की कुंजी (हब का समय):',
    'th.why.policy_on': 'स्कूल की सेटिंग्स हब को चालू रखती हैं।',
    'th.join': 'छात्र कैसे जुड़ें',
    'th.step1': 'फ़ोन के कैमरे से कोड स्कैन करें, या इस वाई-फ़ाई से जुड़ें:', 'th.ssid': 'वाई-फ़ाई', 'th.password': 'पासवर्ड',
    'th.step2': 'Khoj अपने आप खुलता है। न खुले, तो ब्राउज़र खोलकर लिखें',
    'th.qr': '{ssid} का वाई-फ़ाई कोड',
    'th.privacy': 'Khoj सिर्फ़ फ़ोन गिनता है। उसे नहीं पता कि फ़ोन किसके हैं, और वह कोई रिकॉर्ड नहीं रखता कि किसने क्या पढ़ा या पूछा।',
    'th.pin.start': 'कक्षा हब चालू करें?', 'th.pin.stop': 'कक्षा हब बंद करें?',
    'th.pin.body': 'अभिभावक PIN डालें।', 'th.pin.stop.body': 'फ़ोन पर किताबें और ट्यूटर बंद हो जाएँगे। अभिभावक PIN डालें।',
    'th.pin': 'अभिभावक PIN', 'th.pin.wrong': 'PIN सही नहीं है।', 'th.pin.left': 'PIN सही नहीं है। {n} कोशिश बाकी।',
    'th.pin.wait': 'बहुत बार गलत PIN। {n} मिनट बाद कोशिश करें।', 'th.err': 'यह नहीं हो पाया। फिर कोशिश करें।',
  },
});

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
  $('ssid').textContent = st.ssid;
  $('password').textContent = st.password.replace(/(\d{4})(?=\d)/g, '$1 ');
  const code = wifiQR(st.ssid, st.password);
  if (code !== qrFor) { $('qr').innerHTML = qrSvg(code, { label: t('th.qr', { ssid: st.ssid }) }); qrFor = code; }
}

async function refresh() {
  try { st = await api('/v1/status', { timeout: 6000 }); render(); } catch { /* keep the last state */ }
}

async function toggle() {
  const start = !(st.state === 'on' || st.state === 'starting');
  const r = await dialog({
    title: t(start ? 'th.pin.start' : 'th.pin.stop'), body: t(start ? 'th.pin.body' : 'th.pin.stop.body'), iconName: 'lock',
    fields: [{ id: 'pin', label: t('th.pin'), type: 'password' }],
    actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t(start ? 'th.start' : 'th.stop'), kind: start ? 'primary' : 'danger' }],
  });
  if (r.action !== 'ok' || !r.values.pin) return;
  $('action').disabled = true;
  try {
    st = await api(start ? '/v1/start' : '/v1/stop', { method: 'POST', body: { guardian_pin: r.values.pin }, timeout: 15000 });
    render();
  } catch (e) {
    let title = t('th.err');
    if (e.code === 'pin_wrong') title = Number.isFinite(e.data?.attempts_left) ? t('th.pin.left', { n: e.data.attempts_left }) : t('th.pin.wrong');
    else if (e.code === 'rate_limited') title = t('th.pin.wait', { n: 15 });
    else if (e.code === 'not_allowed') { await refresh(); return; }
    toast({ kind: 'error', title });
  } finally { refresh(); }
}

$('action').addEventListener('click', toggle);
onLang(render);
refresh();
setInterval(refresh, 4000);
