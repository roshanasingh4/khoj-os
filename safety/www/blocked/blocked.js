// Blocked screen: a site could not be opened. The extension opens it as /safety/blocked/#h=<host>&e=<error>.
// khoj-policyd says, on this computer, whether its DNS filter blocks the host and in which category. A block with no
// safety category, or the browser's own ERR_BLOCKED_BY_ADMINISTRATOR (the parent's or teacher's site list, which
// policyd writes into the browser policy), is the "rules" cause: blocked by a grown-up, and the child may ask.
// Anything else is "unknown": the internet may be down or the address mistyped, so there is nothing to ask for.
import { api } from '/shared/khoj-os.js';
import { t, onLang, hashParams, hashHost, wireLang, countEvent, goBack, uncomfortable } from '/safety/safety.js';

const CATS = ['gambling', 'adult', 'malware', 'phishing'];
const p = hashParams();
const host = hashHost(p);
let cat = p.get('e') === 'ERR_BLOCKED_BY_ADMINISTRATOR' ? 'rules' : 'unknown';

function render() {
  document.getElementById('host').textContent = host;
  document.getElementById('address').hidden = !host;
  document.getElementById('address').classList.toggle('is-unknown', cat === 'unknown');
  document.getElementById('tag').textContent = t(cat === 'unknown' ? 'b.label.unknown' : 'b.label');
  document.getElementById('title').textContent = t('b.title.' + cat);
  document.getElementById('body').textContent = t('b.body.' + cat);
  document.getElementById('uncomfortable').hidden = !['adult', 'unknown', 'rules'].includes(cat);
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
    if (r?.blocked) {
      cat = CATS.includes(r.category) ? r.category : 'rules';
      render();
      countEvent('blocked', `${host}.${Math.floor(Date.now() / 60000)}`);
    }
  } catch { /* policyd unreachable or older: the neutral text stays */ }
}
// Asking is offered only for a site a grown-up's rules block: never for a safety category (adult, malware, phishing,
// gambling), and never when the site may simply be offline or mistyped. Only the domain is sent, and only after the
// child chooses to share it.
if (host && cat === 'rules') {
  const box = document.getElementById('rq-site');
  import('/requests/rq.js').then(m => { box.hidden = false; return m.mountSite(box, host); }).catch(() => { box.hidden = true; });
}
document.body.dataset.ready = cat;
document.getElementById('title').focus();
