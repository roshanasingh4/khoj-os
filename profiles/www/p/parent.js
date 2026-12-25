// Parent corner home: big tiles with read-aloud, a SafeSearch web search, and the children's time today.
import { t, esc, onLang, formatDuration } from '/shared/khoj-os.js';
import { ready, call, avatar, displayName } from '/p/common.js';
import { wirePage } from '/p/page.js';

await ready; // the strings (i18n catalogs)

wirePage();
const $ = (s) => document.querySelector(s);
let data = null;

$('#search').addEventListener('submit', (e) => {
  e.preventDefault();
  const q = $('#q').value.trim();
  if (!q) return;
  // Google with SafeSearch on; the browser policy forces it as well.
  location.assign('https://www.google.com/search?safe=active&q=' + encodeURIComponent(q));
});

function render() {
  if (!data) return;
  const me = data.profiles.find(p => p.active);
  if (me) {
    $('#me').innerHTML = avatar(me.avatar);
    $('#hello').textContent = me.name ? t('pc.hello', { name: me.name }) : t('pc.title');
  }
  const kids = data.profiles.filter(p => p.kind === 'student');
  $('#kids').innerHTML = kids.length ? kids.map(p => {
    const used = formatDuration(p.used_minutes_today);
    const limit = p.daily_limit_minutes == null ? null : p.daily_limit_minutes + (p.extra_minutes_today || 0);
    const text = limit == null ? t('pc.kids.used', { used }) : t('pc.kids.usedLeft', { used, left: formatDuration(p.time_left_minutes ?? 0) });
    const fill = limit ? Math.min(100, Math.round(100 * p.used_minutes_today / limit)) : 0;
    return `<div class="kp-kid">${avatar(p.avatar)}<span class="kp-kid-name">${esc(displayName(p))}</span>
      <span class="kp-kid-time">${esc(text)}</span>${limit ? `<span class="kp-meter" aria-hidden="true"><span style="--k-fill:${fill}%"></span></span>` : ''}</div>`;
  }).join('') : `<p class="kp-empty">${esc(t('pc.kids.none'))}</p>`;
}

async function load() {
  const r = await call('/profiles', { timeout: 8000 });
  if (r.ok) { data = r.data; render(); }
}
onLang(render);
load();
setInterval(load, 60000);
