// Onboarding, placement, daily practice and the end-of-session summary.
import { t, esc, icon, toast } from '/shared/khoj-os.js';
import * as store from '../store.js';
import { app, day, h, n, skillTitle, strandName, loadProfile, postDaily, startTimer, stopTimer, impactOn } from '../ctx.js';
import { checkpointLevels, addCheckpoint } from '../engine/impact.js';
import { renderItem, answerText } from '../item.js';
import { makeItem, guessRate } from '../engine/items.js';
import { check } from '../engine/answer.js';
import { applyAnswer, newSkillState } from '../engine/mastery.js';
import { startPlacement, nextPlacementSkill, recordPlacement, placementResult, initialStates } from '../engine/placement.js';
import { newSession, planNext, recordInSession, sessionOver } from '../engine/session.js';
import { nextGoals } from '../engine/progress.js';
import { L } from '../i18n.js';

const newSeed = () => (Math.random() * 2 ** 32) >>> 0;
const sessKey = () => 'session:' + app.profile.id;
const plKey = () => 'placement:' + app.profile.id;

/* ---------------- Onboarding ---------------- */
export function viewNew(nav) {
  let cls = null;
  app.main.innerHTML = `
    <div class="k-page pr-narrow">
      <h1 class="k-h1">${h('onb.title')}</h1>
      <p class="k-lede">${h('onb.lede')}</p>
      <form class="onb" novalidate>
        <label class="k-field"><span class="k-field-label">${h('onb.name')}</span>
          <input class="k-input" name="name" maxlength="40" autocomplete="off" spellcheck="false" data-testid="name"></label>
        <fieldset class="onb-class"><legend class="k-field-label">${h('onb.class')}</legend>
          <div class="k-seg" role="radiogroup">${[1, 2, 3, 4, 5, 6, 7, 8].map(c =>
            `<button type="button" role="radio" aria-checked="false" data-c="${c}" data-testid="class-${c}">${esc(n(c))}</button>`).join('')}</div>
        </fieldset>
        <div class="row">
          <button class="k-btn k-btn--primary" type="submit" disabled data-testid="onb-start">${h('onb.start')}</button>
          ${app.profile ? `<button class="k-btn k-btn--quiet" type="button" data-back>${h('onb.cancel')}</button>` : ''}
        </div>
      </form>
    </div>`;
  const form = app.main.querySelector('form'), start = form.querySelector('[type=submit]');
  form.querySelectorAll('[data-c]').forEach(b => b.addEventListener('click', () => {
    form.querySelectorAll('[data-c]').forEach(x => x.setAttribute('aria-checked', 'false'));
    b.setAttribute('aria-checked', 'true'); cls = Number(b.dataset.c); start.disabled = false;
  }));
  form.querySelector('[data-back]')?.addEventListener('click', () => nav('#/home'));
  form.addEventListener('submit', async e => {
    e.preventDefault();
    if (!cls) return;
    const p = { id: 'p' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6), name: form.name.value.trim(), cls,
      created: day(), minutes: 15, track: 'mix', placed: false };
    await store.putProfile(p);
    await store.setMeta('placement:' + p.id, { state: startPlacement(cls), current: null });
    await loadProfile(p.id);
    nav('#/placement');
  });
  form.name.focus();
}

/* ---------------- Placement ---------------- */
export async function viewPlacement(nav) {
  let rec = await store.getMeta(plKey());
  if (!rec) { rec = { state: startPlacement(app.profile.cls), current: null }; await store.setMeta(plKey(), rec); }
  startTimer(s => store.saveAnswer({ pid: app.profile.id, day: day(), seconds: s }));

  const showNext = async () => {
    if (rec.current && !app.graph.get(rec.current.sid)) rec.current = null;
    const sid = rec.current?.sid ?? nextPlacementSkill(rec.state, app.graph);
    if (!sid || rec.state.phase === 'done') return finish();
    if (!rec.current) { rec.current = { sid, seed: newSeed() }; await store.setMeta(plKey(), rec); }
    const skill = app.graph.get(sid), item = makeItem(skill, rec.current.seed);
    app.main.innerHTML = `
      <div class="k-page pr-q">
        <header class="q-head"><h1 class="q-title">${h('pl.title')}</h1>
          <p class="q-count" data-testid="pl-count">${h('pl.progress', { n: n(rec.state.asked.length + 1) })}</p></header>
        <div class="q" data-testid="item" data-sid="${esc(sid)}"></div>
        <p class="q-note">${h('pl.note')}</p>
        <div class="q-actions">
          <button class="k-btn k-btn--primary" type="button" data-go data-testid="check">${h('pl.next')}</button>
          <button class="k-btn k-btn--quiet" type="button" data-skip data-testid="skip">${h('pl.skip')}</button>
        </div>
      </div>`;
    const ctl = renderItem(app.main.querySelector('.q'), item, { onEnter: () => submit(false) });
    ctl.actions().append(app.main.querySelector('.q-actions'));
    app.item = { item, ctl, skill };
    ctl.focus();
    let busy = false;
    const submit = async skip => {
      if (busy) return;
      let correct = false;
      if (!skip) {
        const res = check(item.answer, ctl.response());
        if (res.status === 'retry') { ctl.feedback(`<p>${h('q.retry.' + (res.why === 'empty' ? 'empty' : res.why in RETRY ? res.why : 'format'))}</p>`, 'retry'); return; }
        correct = res.status === 'right';
      }
      busy = true;
      rec.state = recordPlacement(rec.state, app.graph, { sid, correct, guess: skip ? 0 : guessRate(item) });
      rec.current = null;
      await store.saveAnswer({ pid: app.profile.id, day: day(), attempt: { sid, correct, hinted: false, bucket: 'placement' }, meta: { [plKey()]: rec } });
      showNext();
    };
    app.main.querySelector('[data-go]').addEventListener('click', () => submit(false));
    app.main.querySelector('[data-skip]').addEventListener('click', () => submit(true));
  };

  const finish = async () => {
    stopTimer();
    const result = placementResult(rec.state, app.graph);
    // School impact reports: the first test is the baseline; after that at most one checkpoint per term counts.
    // Levels come from this test's answers alone. Kept on this computer; only class totals are handed on.
    if (app.profile.counted !== false && await impactOn()) {
      const cpKey = 'checkpoints:' + app.profile.id;
      const list = addCheckpoint((await store.getMeta(cpKey)) ?? [], { date: day(), grade: app.profile.cls, levels: checkpointLevels(rec.state, app.graph, day()) });
      if (list) await store.setMeta(cpKey, list);
    }
    if (rec.check) {
      // A term check measures; it does not change what the student practises.
      await store.setMeta(plKey(), undefined);
    } else {
      const fresh = initialStates(rec.state, app.graph, day());
      // Skills learnt by practice before stay learnt when placement is done again.
      for (const [sid, old] of app.states) if (old.mastered && !old.placed && fresh.has(sid) && !fresh.get(sid).mastered) fresh.set(sid, old);
      app.profile = { ...app.profile, placed: true, theta: result.theta, placedOn: day() };
      await store.saveStates(app.profile.id, fresh, { [plKey()]: undefined, [sessKey()]: undefined });
      await store.putProfile(app.profile);
      app.states = fresh;
    }
    postDaily();
    const goals = nextGoals(app.graph, app.states, 3);
    app.item = null;
    app.main.innerHTML = `
      <div class="k-page pr-narrow" data-testid="placement-done" data-theta="${result.theta}" data-level="${result.workingClass}">
        <h1 class="k-h1">${h('pl.done.title')}</h1>
        <p class="k-lede">${h('pl.done.lede')}</p>
        <ul class="goals">${goals.map(goalCard).join('')}</ul>
        <button class="k-btn k-btn--primary" type="button" data-testid="to-home">${h('pl.done.go')}</button>
      </div>`;
    app.main.querySelector('button').addEventListener('click', () => nav('#/home'));
    app.main.querySelector('button').focus();
  };
  showNext();
}
const RETRY = { format: 1, decimal: 1, fraction: 1, mixed: 1, simplest: 1, expanded: 1, factored: 1 };

export const goalCard = s => `<li class="goal"><span class="goal-class">${h('map.class', { n: n(s.grade) })}</span>
  <span class="goal-title">${esc(skillTitle(s))}</span><span class="goal-strand">${esc(strandName(s.strand))}</span></li>`;

/* ---------------- Daily practice ---------------- */
export async function viewSession(nav, { more = false } = {}) {
  const pid = app.profile.id;
  let session = await store.getMeta(sessKey());
  if (!session || session.day !== day() || (session.done && more)) {
    session = newSession({ day: day(), track: app.profile.track ?? 'mix', minutes: session?.day === day() && session.done ? 5 : app.profile.minutes ?? 15 });
    await store.setMeta(sessKey(), session);
  }
  if (session.done) return viewSummary(nav, session);
  if (app.wantSkill && app.graph.get(app.wantSkill)) {
    // "Practise this" on the skill map: that skill comes next.
    const sid = app.wantSkill, st = app.states.get(sid);
    session.current = { sid, bucket: st?.mastered ? 'review' : 'learn', seed: newSeed(), hints: 0 };
    await store.setMeta(sessKey(), session);
  }
  app.wantSkill = null;
  startTimer(async s => {
    session.active += s;
    await store.saveAnswer({ pid, day: day(), seconds: s, meta: { [sessKey()]: session } });
  });

  const showNext = async () => {
    if (session.current && !app.graph.get(session.current.sid)) session.current = null;
    if (!session.current) {
      if (sessionOver(session)) return end();
      const plan = planNext(app.graph, app.states, session, app.profile.cls, day());
      if (!plan) return end();
      session.current = { ...plan, seed: newSeed(), hints: 0 };
      if (plan.bucket === 'step' && session.focus?.first) { session.current.first = true; delete session.focus.first; }
      await store.setMeta(sessKey(), session);
    }
    const cur = session.current, skill = app.graph.get(cur.sid), item = makeItem(skill, cur.seed);
    const tag = { review: t('q.review'), learn: t('q.new'), grade: t('q.class'), step: t('q.new') }[cur.bucket];
    const total = session.target, done = Math.min(total, session.active + (app.timer?.pending() ?? 0));
    app.main.innerHTML = `
      <div class="k-page pr-q">
        <header class="q-head">
          <h1 class="q-title">${esc(skillTitle(skill))}</h1>
          <div class="q-time"><span class="q-time-l" id="q-time-l">${h('home.today.min', { n: n(Math.floor(done / 60)), t: n(Math.round(total / 60)) })}</span>
            <span class="k-progress" role="progressbar" aria-labelledby="q-time-l" aria-valuemin="0" aria-valuemax="${total}" aria-valuenow="${done}"
              aria-valuetext="${esc(t('q.time'))}: ${esc(t('home.today.min', { n: n(Math.floor(done / 60)), t: n(Math.round(total / 60)) }))}"><span style="--k-fill:${Math.round(100 * done / total)}%"></span></span></div>
          <button class="k-btn k-btn--quiet q-leave" type="button" data-leave>${h('q.leave')}</button>
        </header>
        ${cur.bucket === 'step' && cur.first ? `<p class="q-step">${h('q.step')}</p>` : ''}
        <div class="q" data-testid="item" data-sid="${esc(cur.sid)}"></div>
        <div class="q-actions">
          <button class="k-btn k-btn--primary" type="button" data-check data-testid="check">${h('q.check')}</button>
          <button class="k-btn" type="button" data-hint data-testid="hint">${icon('info')}<span>${h('q.hint')}</span></button>
        </div>
      </div>`;
    const ctl = renderItem(app.main.querySelector('.q'), item, { tag, onEnter: () => submit() });
    ctl.actions().append(app.main.querySelector('.q-actions'));
    app.item = { item, ctl, skill };
    ctl.showHints(cur.hints);
    ctl.focus();
    const hintBtn = app.main.querySelector('[data-hint]'), checkBtn = app.main.querySelector('[data-check]');
    const hintLabel = () => {
      hintBtn.hidden = cur.hints >= (item.hints?.length ?? 0);
      hintBtn.querySelector('span').textContent = t(cur.hints ? 'q.hint.more' : 'q.hint');
    };
    hintLabel();
    hintBtn.addEventListener('click', async () => {
      cur.hints += 1; ctl.showHints(cur.hints); hintLabel();
      await store.setMeta(sessKey(), session);
    });
    app.main.querySelector('[data-leave]').addEventListener('click', () => { app.timer?.flush(); nav('#/home'); });
    let answered = false;
    const submit = async () => {
      if (answered) return;
      const res = check(item.answer, ctl.response());
      if (res.status === 'retry') { ctl.feedback(`<p>${h('q.retry.' + (res.why in RETRY || res.why === 'empty' ? res.why : 'format'))}</p>`, 'retry'); return; }
      answered = true;
      const correct = res.status === 'right', hinted = cur.hints > 0;
      const before = app.states.get(cur.sid) ?? newSkillState(cur.sid, 0.2);
      const { state, event } = applyAnswer(before, { correct, hinted, guess: guessRate(item), day: day(), review: cur.bucket === 'review' });
      app.states.set(cur.sid, state);
      const bucket = cur.bucket;
      recordInSession(app.graph, app.states, session, { sid: cur.sid, bucket, correct, event });
      if (session.focus?.bucket === 'step' && session.focus.remaining === 3 && bucket !== 'step') session.focus.first = true;
      await store.saveAnswer({ pid, day: day(), state, attempt: { sid: cur.sid, correct, hinted, bucket },
        items: 1, right: correct && !hinted ? 1 : 0, mastered: event === 'mastered' ? 1 : 0, meta: { [sessKey()]: session } });
      ctl.lock();
      if (correct) ctl.markChoices(); else ctl.markWrong();
      const over = sessionOver({ ...session, active: session.active + (app.timer?.pending() ?? 0) });
      const mastered = event === 'mastered' ? `<p class="fb-mastered" data-testid="mastered">${icon('check')}<span>${h('q.mastered', { skill: skillTitle(cur.sid) })}</span></p>` : '';
      ctl.feedback(correct
        ? `<p class="fb-title" data-testid="fb-right">${icon('check')}<span>${h(hinted ? 'q.right.hint' : 'q.right')}</span></p>${mastered}`
        : `<p class="fb-title" data-testid="fb-wrong">${h('q.wrong')}</p>${ctl.steps()}<p class="fb-answer">${esc(t('q.wrong.answer', { a: n(answerText(item)) }))}</p>`,
      correct ? 'right' : 'wrong');
      hintBtn.hidden = true;
      checkBtn.textContent = t(over ? 'q.finish' : 'q.next');
      checkBtn.dataset.testid = 'next';
      checkBtn.replaceWith(checkBtn.cloneNode(true));
      const nb = app.main.querySelector('[data-check]');
      nb.addEventListener('click', () => showNext());
      nb.focus();
    };
    checkBtn.addEventListener('click', submit);
  };

  const end = async () => {
    stopTimer();
    session.done = true; session.current = null;
    await store.saveAnswer({ pid, day: day(), sessions: 1, meta: { [sessKey()]: session } });
    postDaily();
    viewSummary(nav, session);
  };
  showNext();
}

export function viewSummary(nav, session) {
  app.item = null;
  const learnt = session.masteredNow ?? [];
  app.main.innerHTML = `
    <div class="k-page pr-narrow" data-testid="summary">
      <h1 class="k-h1">${h('sum.title')}</h1>
      <ul class="sum-stats">
        <li><strong>${esc(n(Math.max(1, Math.round(session.active / 60))))}</strong><span>${h('sum.minutes', { n: '' }).trim()}</span></li>
        <li><strong>${esc(n(session.items))}</strong><span>${h('sum.items', { n: '' }).trim()}</span></li>
        <li><strong>${esc(n(session.right))}</strong><span>${h('sum.right', { n: '' }).trim()}</span></li>
      </ul>
      <h2 class="k-h2">${h('sum.learnt')}</h2>
      ${learnt.length ? `<ul class="goals">${learnt.map(sid => goalCard(app.graph.get(sid))).join('')}</ul>` : `<p class="muted">${h('sum.none')}</p>`}
      <h2 class="k-h2">${h('sum.next')}</h2>
      <ul class="goals">${nextGoals(app.graph, app.states, 3).map(goalCard).join('')}</ul>
      <button class="k-btn k-btn--primary" type="button" data-testid="sum-home">${h('sum.home')}</button>
    </div>`;
  app.main.querySelector('[data-testid=sum-home]').addEventListener('click', () => nav('#/home'));
}

export { L };
