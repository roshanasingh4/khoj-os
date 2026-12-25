// Staying safe: never share an OTP, PIN or password; tell a grown-up; where the helplines are.
// Each question has two big picture answers. A wrong answer is never a dead end: it explains and lets you try again.
import { ic } from './art.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

export function choice(ctx, { msg, secret, right, wrong, okKey, badKey, rightIcon, wrongIcon, from, flip = false }) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="ex ex-safe">
    <div class="phone">
      <div class="phone-top"><span class="phone-avatar">${ic(from === 'game' ? 'star' : 'phone')}</span><span class="phone-from">${esc(t('s.unknown'))}</span></div>
      <p class="phone-msg">${esc(t(msg))}</p>
      ${secret ? `<div class="phone-secret" aria-hidden="true"><span>${secret}</span>${ic('lock')}</div>` : ''}
    </div>
    <div class="choices${flip ? ' is-flip' : ''}" role="group" aria-label="${esc(t(stage.dataset.title || msg))}">
      <button type="button" class="choice choice--yes" data-ok="1">${ic(rightIcon)}<span>${esc(t(right))}</span></button>
      <button type="button" class="choice choice--no" data-ok="0">${ic(wrongIcon)}<span>${esc(t(wrong))}</span></button>
    </div>
    <p class="safe-note" aria-hidden="true"></p>
  </div>`;
  const yes = stage.querySelector('.choice--yes');
  const no = stage.querySelector('.choice--no');
  const note = stage.querySelector('.safe-note');
  ctx.on(yes, 'click', () => {
    yes.classList.add('is-right');
    no.disabled = true;
    note.textContent = t(okKey);
    note.className = 'safe-note is-ok';
    ctx.say(t(okKey));
    ctx.announce(t(okKey), true);
    ctx.done({ quiet: true, delay: 4200 });
  });
  ctx.on(no, 'click', () => {
    note.textContent = t(badKey);
    note.className = 'safe-note is-bad';
    ctx.bad(no, t(badKey));
    ctx.point(yes);
  });
  ctx.point(null);
}

export function safetySteps() {
  return [
    { id: 'otp', title: 's.otp', say: 's.otp.say', pic: 'ic:lock', kind: 'safe', run: ctx => choice(ctx, {
      msg: 's.otp.msg', secret: '• • • •', right: 's.no', wrong: 's.yes', okKey: 's.no.ok', badKey: 's.yes.bad', rightIcon: 'stop', wrongIcon: 'share',
    }) },
    { id: 'pin', title: 's.pin', say: 's.pin.say', pic: 'ic:lock', kind: 'safe', run: ctx => choice(ctx, {
      msg: 's.pin.msg', secret: '* * * *', right: 's.no', wrong: 's.yes', okKey: 's.no.ok', badKey: 's.yes.bad', rightIcon: 'stop', wrongIcon: 'share', from: 'game', flip: true,
    }) },
    { id: 'tell', title: 's.tell', say: 's.tell.say', pic: 'ic:people', kind: 'safe', run: ctx => choice(ctx, {
      msg: 's.tell.msg', right: 's.tell.yes', wrong: 's.tell.no', okKey: 's.tell.ok', badKey: 's.tell.bad', rightIcon: 'people', wrongIcon: 'zip',
    }) },
    { id: 'help', title: 's.help', say: 's.help.say', pic: 'ic:call', kind: 'safe', run: helplines },
  ];
}

const LINES = [['1098', 'child'], ['112', 'siren'], ['1930', 'money'], ['14416', 'heart']];
function helplines(ctx) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="ex ex-help">
    <div class="lines">${LINES.map(([n, icon]) => `<button type="button" class="line" data-n="${n}" aria-pressed="false">
      <span class="line-ic">${ic(icon)}</span><span class="line-n k-num">${n}</span><span class="line-what">${esc(t(`s.h.${n}`))}</span>
      <span class="line-heard">${ic('check')}</span></button>`).join('')}</div>
    <p class="help-note">${ic('call')}<span>${esc(t('s.help.note'))}</span></p>
  </div>`;
  const btns = [...stage.querySelectorAll('.line')];
  const aim = () => { const b = btns.find(x => x.getAttribute('aria-pressed') !== 'true'); if (b) ctx.point(b); };
  for (const b of btns) ctx.on(b, 'click', () => {
    ctx.say(t(`s.h.${b.dataset.n}.say`));
    if (b.getAttribute('aria-pressed') === 'true') return;
    b.setAttribute('aria-pressed', 'true');
    ctx.good(b);
    if (btns.every(x => x.getAttribute('aria-pressed') === 'true')) ctx.done({ quiet: true, delay: 3600 });
    else aim();
  });
  aim();
}
