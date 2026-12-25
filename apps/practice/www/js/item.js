// One question on the board: the prompt, the big sum in chalk, a picture, and the answer area with a keypad.
import { t, esc, icon, getLang } from '/shared/khoj-os.js';
import { renderVisual } from './engine/visual.js';
import { L, D } from './i18n.js';

const KEYS = {
  int: ['7', '8', '9', '4', '5', '6', '1', '2', '3', '−', '0', '⌫'],
  num: ['7', '8', '9', '4', '5', '6', '1', '2', '3', '.', '0', '/', ' ', '−', '⌫'],
  pct: ['7', '8', '9', '4', '5', '6', '1', '2', '3', '.', '0', '⌫'],
  ratio: ['7', '8', '9', '4', '5', '6', '1', '2', '3', ':', '0', '⌫'],
  time: ['7', '8', '9', '4', '5', '6', '1', '2', '3', ':', '0', '⌫'],
};

function keysFor(spec, item) {
  if (spec.kind === 'expr') {
    const vars = [...new Set((item.big ?? '').match(/[a-z]/g) ?? ['x'])].slice(0, 3);
    // Three digit columns in calculator order, operators in the fourth: 7 8 9 + / 4 5 6 − / 1 2 3 ² / 0 ( ) ⌫, then letters.
    return ['7', '8', '9', '+', '4', '5', '6', '−', '1', '2', '3', '²', '0', '(', ')', '⌫', ...vars];
  }
  return KEYS[spec.kind === 'frac' ? 'num' : spec.kind] ?? KEYS.num;
}

const show = s => esc(D(s));

/**
 * Render an item into `el`. Returns { response(), lock(), showHints(n), feedback(html), focus() }.
 * opts: { tag (small label above the prompt), onEnter }
 */
export function renderItem(el, item, opts = {}) {
  const spec = item.answer;
  const lang = getLang();
  const isChoice = spec.kind === 'choice';
  const parts = spec.kind === 'multi' ? spec.parts : [{ key: '_', spec }];
  const visual = item.visual ? renderVisual(item.visual, lang) : '';
  el.innerHTML = `
    <section class="board" aria-labelledby="q-prompt">
      ${opts.tag ? `<p class="board-tag">${esc(opts.tag)}</p>` : ''}
      <p class="board-prompt" id="q-prompt">${show(L(item.prompt))}</p>
      ${item.big ? `<p class="board-big" data-testid="big">${show(item.big)}</p>` : ''}
      ${visual ? `<div class="board-visual">${visual}</div>` : ''}
      <div class="board-ledge" aria-hidden="true"></div>
    </section>
    <div class="answer" data-kind="${spec.kind}">
      ${isChoice ? `<div class="choices" role="radiogroup" aria-labelledby="q-prompt">
          ${item.choices.map((c, i) => `<button type="button" class="choice" role="radio" aria-checked="false" data-i="${i}" data-testid="choice">${show(L(c))}</button>`).join('')}
        </div>`
      : `<div class="fields">${parts.map(p => `
          <label class="field-ans"><span class="field-ans-label">${esc(p.label ? L(p.label) : t('q.answer'))}</span>
            <input class="ans-input" data-key="${p.key}" inputmode="text" autocomplete="off" spellcheck="false" enterkeyhint="done" data-testid="answer"></label>`).join('')}
        </div>
        <div class="keypad" role="group" aria-label="${esc(t('q.keypad'))}">
          ${keysFor(parts[0].spec, item).map(k => `<button type="button" class="key${k === '⌫' ? ' key--del' : ''}${k === ' ' ? ' key--space' : ''}" data-k="${esc(k)}" tabindex="-1"
            ${k === '⌫' ? `aria-label="${esc(t('q.del'))}"` : k === ' ' ? `aria-label="${esc(t('q.space'))}" title="${esc(t('q.space'))}"` : ''}>${k === ' ' ? '␣' : esc(D(k))}</button>`).join('')}
        </div>`}
      <div class="q-actions-slot"></div>
    </div>
    <div class="hints" aria-live="polite"></div>
    <div class="feedback" aria-live="polite"></div>`;

  let chosen = null, lastInput = el.querySelector('.ans-input');
  el.querySelectorAll('.choice').forEach(b => b.addEventListener('click', () => {
    if (el.classList.contains('is-locked')) return;
    el.querySelectorAll('.choice').forEach(x => x.setAttribute('aria-checked', 'false'));
    b.setAttribute('aria-checked', 'true');
    chosen = Number(b.dataset.i);
  }));
  el.querySelectorAll('.ans-input').forEach(inp => {
    inp.addEventListener('focus', () => { lastInput = inp; });
    inp.addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); opts.onEnter?.(); } });
  });
  el.querySelectorAll('.key').forEach(k => k.addEventListener('click', () => {
    if (el.classList.contains('is-locked') || !lastInput) return;
    const v = k.dataset.k;
    if (v === '⌫') lastInput.value = lastInput.value.slice(0, -1);
    else lastInput.value += v === '−' ? '-' : v === '²' ? '^2' : v;
    lastInput.focus();
  }));

  return {
    response() {
      if (isChoice) return chosen;
      const vals = Object.fromEntries([...el.querySelectorAll('.ans-input')].map(i => [i.dataset.key, i.value]));
      return spec.kind === 'multi' ? vals : vals._;
    },
    setResponse(v) {
      if (isChoice) { el.querySelector(`.choice[data-i="${v}"]`)?.click(); return; }
      const inputs = [...el.querySelectorAll('.ans-input')];
      if (spec.kind === 'multi') inputs.forEach(i => { i.value = v[i.dataset.key] ?? ''; });
      else inputs[0].value = v;
    },
    lock() {
      el.classList.add('is-locked');
      el.querySelectorAll('.ans-input').forEach(i => { i.readOnly = true; });
      el.querySelectorAll('.choice, .key').forEach(b => { b.disabled = true; });
    },
    markChoices() {
      if (!isChoice) return;
      el.querySelector(`.choice[data-i="${spec.value}"]`)?.classList.add('is-right');
      const wrong = chosen !== null && chosen !== spec.value ? el.querySelector(`.choice[data-i="${chosen}"]`) : null;
      if (wrong) {
        wrong.classList.add('is-wrong');
        wrong.insertAdjacentHTML('beforeend', `<span class="choice-tag"><span aria-hidden="true">✗</span> ${esc(t('q.yours'))}</span>`);
      }
    },
    /** Mark typed answers that were wrong: a red border, ✗ and "Your answer". */
    markWrong() {
      if (isChoice) return this.markChoices();
      el.querySelectorAll('.ans-input').forEach(i => { i.classList.add('is-wrong'); i.setAttribute('aria-invalid', 'true'); });
      el.querySelector('.fields')?.insertAdjacentHTML('afterbegin', `<p class="ans-tag" data-testid="your-answer"><span aria-hidden="true">✗</span> ${esc(t('q.yours'))}</p>`);
    },
    /** Where the view puts its Check and Hint buttons: right under the keypad. */
    actions: () => el.querySelector('.q-actions-slot'),
    showHints(n) {
      el.querySelector('.hints').innerHTML = (item.hints ?? []).slice(0, n).map(h =>
        `<p class="hint">${icon('info')}<span>${show(L(h))}</span></p>`).join('');
    },
    feedback(html, kind = '') {
      const f = el.querySelector('.feedback');
      f.className = 'feedback' + (kind ? ' feedback--' + kind : '');
      f.innerHTML = html;
    },
    steps() {
      return `<ol class="steps">${(item.steps ?? []).map(s => `<li>${show(L(s))}</li>`).join('')}</ol>`;
    },
    focus() { (el.querySelector('.ans-input') || el.querySelector('.choice'))?.focus(); },
  };
}

/** Text for the correct answer, for "The answer is …". */
export function answerText(item) {
  const s = item.answer;
  if (s.kind === 'choice') return L(item.choices[s.value]);
  if (s.kind === 'multi') return s.parts.map(p => `${L(p.label)} ${p.spec.display}`).join(', ');
  return s.display;
}
