// Warning screen: a page asked for a UPI PIN, OTP, card or bank details or an Aadhaar number.
// The extension opens it as /safety/warn/#k=<kinds>&h=<host>&t=<token>&l=<0|1>.
import { confirm, esc, icon } from '/shared/khoj-os.js';
import { t, onLang, hashParams, hashHost, wireLang, countEvent, goBack, bridge } from '/safety/safety.js';

const KINDS = ['upi_pin', 'card', 'bank', 'otp', 'aadhaar'];
const DOTS = { upi_pin: '• • • •', otp: '• • • • • •', card: '•••• •••• •••• ••••', bank: '•••••••••••', aadhaar: '•••• •••• ••••' };
const p = hashParams();
const kinds = (p.get('k') || '').split(',').filter(k => KINDS.includes(k));
if (!kinds.length) kinds.push('otp');
const host = hashHost(p);
const token = /^[0-9-]{1,80}$/.test(p.get('t') || '') ? p.get('t') : '';

function render() {
  const main = kinds[0];
  document.getElementById('specimen').innerHTML = kinds.slice(0, 3).map(k =>
    `<div class="s-field"><span class="s-field-stamp">${icon('close')}${esc(t('w.dont'))}</span>
      <span class="s-field-label">${esc(t('w.field.' + k))}</span><span class="s-field-box">${DOTS[k]}</span></div>`).join('');
  document.getElementById('where').innerHTML = host ? esc(t('w.on', { host: '\u0000' })).replace('\u0000', `<b>${esc(host)}</b>`) : '';
  document.getElementById('title').textContent = t('w.title.' + main);
  document.getElementById('why').innerHTML = kinds.map(k => `<p class="s-body">${esc(t('w.why.' + k))}</p>`).join('');
  document.title = t('w.title.' + main);
}
render();
onLang(render);
document.getElementById('lure').hidden = p.get('l') !== '1';
document.getElementById('title').focus();
wireLang(document.getElementById('lang'));
if (host) document.getElementById('check').href = `/safety/check/#h=${encodeURIComponent(host)}`;

countEvent('warning', token || 'none');

document.getElementById('back').addEventListener('click', () => {
  if (token) bridge('forget', { token }, 300);
  goBack();
});

// "Continue" is offered only when the extension's bridge is there to take the student back to the page.
const cont = document.getElementById('continue');
if (token) bridge('hello').then(r => { cont.hidden = !r?.ready; });
cont.addEventListener('click', async () => {
  const ok = await confirm({ title: t('w.continue.q'), body: t('w.continue.body'), ok: t('w.continue.ok'),
    cancel: t('w.continue.cancel'), iconName: 'alert' });
  if (!ok) return;
  const r = await bridge('continue', { token }, 1500);
  if (r && r.continued === false) { cont.hidden = true; document.getElementById('gone').hidden = false; }
});
