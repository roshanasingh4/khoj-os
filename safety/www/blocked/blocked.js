// Blocked screen: a site could not be opened. The extension opens it as /safety/blocked/#h=<host>&e=<error>.
// khoj-policyd says, on this computer, whether its DNS filter blocks the host and in which category.
import { api } from '/shared/khoj-os.js';
import { t, onLang, hashHost, wireLang, countEvent, goBack, uncomfortable } from '/safety/safety.js';

const CATS = ['gambling', 'adult', 'malware', 'phishing'];
const host = hashHost();
let cat = 'unknown';

function render() {
  document.getElementById('host').textContent = host;
  document.getElementById('address').hidden = !host;
  document.getElementById('address').classList.toggle('is-unknown', cat === 'unknown');
  document.getElementById('tag').textContent = t(cat === 'unknown' ? 'b.label.unknown' : 'b.label');
  document.getElementById('title').textContent = t('b.title.' + cat);
  document.getElementById('body').textContent = t('b.body.' + cat);
  document.getElementById('uncomfortable').hidden = cat !== 'adult' && cat !== 'unknown';
  document.title = t('b.title.' + cat);
}
render();
onLang(render);
wireLang(document.getElementById('lang'));
document.getElementById('back').addEventListener('click', goBack);
document.getElementById('uncomfortable').addEventListener('click', uncomfortable);

if (host) {
  try {
    const r = await api(`/api/policyd/v1/safety/lookup?host=${encodeURIComponent(host)}`, { timeout: 3000 });
    if (r?.blocked && CATS.includes(r.category)) {
      cat = r.category;
      render();
      countEvent('blocked', `${host}.${Math.floor(Date.now() / 60000)}`);
    }
  } catch { /* policyd unreachable or older: the neutral text stays */ }
}
// Asking is offered only for a site this computer's rules block (not a safety category: adult, malware, phishing,
// gambling never get an Ask). Only the domain is sent, and only after the child chooses to share it.
if (host && cat === 'unknown') {
  const box = document.getElementById('rq-site');
  import('/requests/rq.js').then(m => { box.hidden = false; return m.mountSite(box, host); }).catch(() => { box.hidden = true; });
}
document.body.dataset.ready = cat;
document.getElementById('title').focus();
