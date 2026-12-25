// "Find a chapter" in the real Books app. The brief asks that the child leave the practice world on day 1: when
// this computer has books, the stop opens the real home screen (khoj-web, same origin) in a frame filling the
// stage, and the tour stays docked beside it as a small voiced card.
//
// Progress is read from the frame's address, which is khoj-web's own route list (/, /books/, /books/page) and
// from the reader's scrolling. Apps can also tell the tour directly with /tour/signal.js (signal('chapter.open'),
// signal('chapter.read'), signal('chapter.close')), which posts { type: 'khoj:tour', event } to the parent.
// If there are no books, or the frame can't be read, the stop uses the practice home instead.

const GOALS = [
  { id: 'open', title: 'ch.open', say: 'ch.open.say', target: d => d.querySelector('a[href="/books/"], a[href^="/books/"]') },
  { id: 'chapter', title: 'ch.chapter', say: 'ch.chapter.say', target: d => d.querySelector('.bk-chapter, a[href^="/books/page"]') || d.querySelector('.bk-spine') },
  { id: 'read', title: 'ch.scroll', say: 'ch.scroll.say', target: d => d.querySelector('.rd-page, .rd canvas, .rd, main') },
  { id: 'close', title: 'ch.close', say: 'ch.close.say', target: d => d.querySelector('#rd-back') },
];

async function hasBooks() {
  const want = new URLSearchParams(location.search).get('real');
  if (want === '0') return false;
  if (want === '1') return true;
  try {
    const res = await fetch('/api/books/status', { cache: 'no-store' });
    if (!res.ok) return false;
    const s = await res.json();
    return (s.classes || []).some(c => (c.downloaded || c.files || 0) > 0);
  } catch (_) { return false; }
}

export async function dockedChapter() {
  if (!(await hasBooks())) return null;
  return [{ id: 'real', title: GOALS[0].title, say: GOALS[0].say, pic: 'tile:books', kind: 'dock', run }];
}

function run(ctx) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="dock">
    <iframe class="dock-frame" src="/" title="${t('home.title')}"></iframe>
    <ol class="dock-goals" aria-label="${t('ch.real')}">${GOALS.map((g, i) => `<li data-goal="${g.id}" class="${i === 0 ? 'is-now' : ''}"><span class="dg-n k-num" aria-hidden="true">${i + 1}</span><span>${t(g.title)}</span></li>`).join('')}</ol>
  </div>`;
  const frame = stage.querySelector('iframe');
  const items = [...stage.querySelectorAll('.dock-goals li')];
  let goal = 0;
  let readPage = null;
  const doc = () => { try { return frame.contentDocument; } catch (_) { return null; } };
  const path = () => { try { return frame.contentWindow.location.pathname; } catch (_) { return null; } };
  const aim = () => { const d = doc(); ctx.point(d ? GOALS[goal]?.target(d) || frame : frame); };
  const reach = id => {
    if (GOALS[goal]?.id !== id) return;
    items[goal].classList.remove('is-now');
    items[goal].classList.add('is-done');
    ctx.good(items[goal]);
    goal++;
    if (goal === GOALS.length) { ctx.point(null); ctx.done({ words: 'ch.done', delay: 2400 }); return; }
    items[goal].classList.add('is-now');
    ctx.retitle(GOALS[goal].title, GOALS[goal].say);
    aim();
  };
  const watch = () => {
    const p = path();
    if (p == null) return;
    if (goal === 0 && p.startsWith('/books')) reach('open');
    if (goal === 1 && p === '/books/page') reach('chapter');
    if (goal === 2 && p === '/books/page') {
      const pg = new URL(frame.contentWindow.location.href).searchParams.get('p');
      if (readPage == null) readPage = pg;
      if (rolled > 360 || (pg && pg !== readPage)) reach('read');
    }
    if (goal === 3 && p !== '/books/page') reach('close');
    if (goal < GOALS.length) { const d = doc(); const want = d && GOALS[goal].target(d); if (want && want !== aimed) { aimed = want; ctx.point(want); } }
  };
  let aimed = null;
  // Scrolling in the reader: the wheel, two fingers, or the arrow and Page Down keys, inside the frame.
  let rolled = 0;
  ctx.on(frame, 'load', () => {
    const d = doc();
    if (d) {
      d.addEventListener('wheel', e => { if (path() === '/books/page') rolled += Math.abs(e.deltaY); }, { capture: true, passive: true });
      d.addEventListener('keydown', e => { if (path() === '/books/page' && ['ArrowDown', 'PageDown', ' ', 'End'].includes(e.key)) rolled += 200; }, true);
      d.addEventListener('scroll', () => { if (path() === '/books/page') rolled += 60; }, { capture: true, passive: true });
    }
    watch(); aim();
  });
  ctx.every(watch, 300);
  ctx.on(window, 'message', e => {
    if (e.origin !== location.origin || e.data?.type !== 'khoj:tour') return;
    const ev = String(e.data.event || '');
    if (ev === 'chapter.open') { reach('open'); reach('chapter'); }
    if (ev === 'chapter.read') reach('read');
    if (ev === 'chapter.close') reach('close');
  });
}
