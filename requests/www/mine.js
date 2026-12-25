// My requests: what the child asked for and the answers, an "extra time on a day" form, and, when the computer
// can't reach the dashboard or school, a way for a grown-up here to answer with their PIN.
import { ready, mountMoreTime, t, api, applyText, what, outcome, applied, errorText, state, who, lang, onLang, el } from '/requests/rq.js';
import * as K from '/shared/khoj-os.js';

const $ = (s) => document.querySelector(s);
let data = null;
let pickedDay = null, pickedMin = 60;
let answering = null;

const iso = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
const dayName = (d, i) => i === 0 ? t('date.today') : i === 1 ? t('date.tomorrow')
  : d.toLocaleDateString(lang() + '-IN', { weekday: 'short', day: 'numeric', month: 'short' });
const when = (s) => new Date(s).toLocaleString(lang() + '-IN', { weekday: 'short', hour: 'numeric', minute: '2-digit' });

function row(r) {
  const li = el('li', { class: 'rq-item', 'data-state': state(r), 'data-testid': `request-${r.id}` });
  const mark = el('span', { class: 'rq-mark', 'aria-hidden': 'true' });
  const body = el('div', { class: 'rq-item-body' },
    el('p', { class: 'rq-what', text: what(r) }),
    el('p', { class: 'rq-out', text: outcome(r), 'data-testid': 'outcome' }));
  const a = applied(r);
  if (a) body.append(el('p', { class: 'rq-applied', text: a }));
  if (r.reason) body.append(el('p', { class: 'rq-reason-text', text: t('mine.reason', { reason: r.reason }) }));
  body.append(el('p', { class: 'rq-when', text: when(r.created_at) }));
  li.append(mark, body);
  if (r.state === 'pending') {
    const acts = el('div', { class: 'rq-item-acts' });
    if (r.relay === 'local' || r.relay === 'queued') {
      acts.append(el('button', { type: 'button', class: 'k-btn', 'data-testid': 'answer-here', text: t('here.open'), onclick: () => openHere(r) }));
    }
    acts.append(el('button', {
      type: 'button', class: 'k-btn rq-take-back', text: t('mine.cancel'), 'data-testid': 'take-back',
      onclick: async () => {
        const yes = await K.confirm({ title: t('mine.cancel.q'), body: what(r), ok: t('mine.cancel.yes'), cancel: t('mine.cancel.no') });
        if (!yes) return;
        try { await api.cancel(r.id); } catch (e) { banner(errorText(e)); }
        refresh();
      },
    }));
    li.append(acts);
  }
  return li;
}

function banner(text) { const b = $('#banner'); b.textContent = text; b.hidden = !text; }

function render() {
  applyText(document);
  document.documentElement.lang = lang();
  document.title = t('mine.title');
  const list = data?.requests || [];
  $('#list').replaceChildren(...list.map(row));
  $('#empty').hidden = list.length > 0;
  const can = data?.can_ask?.extra_hours;
  $('#day').hidden = !data || !data.policy_available;
  $('#day-sub').textContent = can && !can.allowed ? t('err.exam_mode') : t('day.sub', { who: who(can?.approver) });
  $('#day-form').hidden = !!(can && !can.allowed);
  if (data && !data.policy_available) banner(t('err.unavailable'));
  else if (data && data.linked && !data.linked.dashboard && !data.linked.school) banner(t('mine.unlinked'));
  else banner('');
  // Days: today and the next 6; minutes: 15 to 2 hours.
  const days = $('#days');
  const today = new Date();
  days.replaceChildren(...Array.from({ length: 7 }, (_, i) => {
    const d = new Date(today.getFullYear(), today.getMonth(), today.getDate() + i);
    const v = iso(d);
    if (pickedDay == null) pickedDay = iso(new Date(today.getFullYear(), today.getMonth(), today.getDate() + 1));
    return el('button', { type: 'button', role: 'radio', class: 'rq-pick', 'aria-checked': String(v === pickedDay), 'data-testid': `day-${i}`,
      text: dayName(d, i), onclick: () => { pickedDay = v; render(); } });
  }));
  $('#mins').replaceChildren(...[15, 30, 60, 90, 120].map(m => el('button', {
    type: 'button', role: 'radio', class: 'rq-pick', 'aria-checked': String(m === pickedMin), 'data-testid': `min-${m}`,
    text: t('day.min', { n: m }), onclick: () => { pickedMin = m; render(); } })));
}

async function refresh() {
  try { data = await api.list(); } catch (e) { data = null; banner(errorText(e)); }
  render();
}

$('#day-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const st = $('#day-status');
  const btn = $('#day-send');
  btn.disabled = true;
  try {
    const r = await api.ask({ kind: 'extra_hours', minutes: pickedMin, date: pickedDay, reason: $('#reason').value.trim() });
    st.dataset.state = state(r);
    st.textContent = outcome(r);
    $('#reason').value = '';
  } catch (err) {
    st.dataset.state = 'error';
    st.textContent = err.code === 'bad_reason' ? t('err.bad_reason') : errorText(err);
  }
  btn.disabled = false;
  refresh();
});

// A grown-up answers here (the computer can't reach the dashboard or school).
const dlg = $('#here');
function openHere(r) {
  answering = r;
  $('#here-what').textContent = what(r);
  $('#here-err').textContent = '';
  $('#here-pin').value = '';
  dlg.showModal();
  $('#here-pin').focus();
}
$('#here-cancel').addEventListener('click', () => dlg.close());
$('#here-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const decision = e.submitter?.value === 'deny' ? 'deny' : 'approve';
  try {
    await api.decide(answering.id, decision, $('#here-pin').value);
    dlg.close();
    refresh();
  } catch (err) {
    $('#here-err').textContent = err.code === 'not_your_decision' ? t('err.not_your_decision.who', { who: who(answering.approver) }) : errorText(err);
    $('#here-pin').value = '';
    $('#here-pin').focus();
  }
});

onLang(render);
await ready;
await refresh();
await mountMoreTime($('#more'), { onApproved: refresh });
document.body.dataset.ready = '1';
(location.hash === '#more' ? $('#more button') || $('#title') : $('#title')).focus();
setInterval(refresh, 5000);
