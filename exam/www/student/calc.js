// The exam calculator: basic or scientific, as the exam profile says. It evaluates with its own small parser
// (no eval, which the page's CSP forbids anyway).
const FN = {
  sin: x => Math.sin(x), cos: x => Math.cos(x), tan: x => Math.tan(x),
  log: x => Math.log10(x), ln: x => Math.log(x), sqrt: x => Math.sqrt(x),
};

export function evaluate(src, deg = true) {
  const toks = [];
  const re = /\s*(\d+(?:\.\d*)?|\.\d+|π|e|sin|cos|tan|log|ln|sqrt|√|[-+×÷*/^()%!])/y;
  let m;
  re.lastIndex = 0;
  while (re.lastIndex < src.length) {
    const at = re.lastIndex;
    m = re.exec(src);
    if (!m) { if (/^\s*$/.test(src.slice(at))) break; throw new Error('syntax'); }
    toks.push(m[1] === '√' ? 'sqrt' : m[1] === '×' ? '*' : m[1] === '÷' ? '/' : m[1]);
  }
  let i = 0;
  const peek = () => toks[i];
  const next = () => toks[i++];
  const trig = (f, x) => (['sin', 'cos', 'tan'].includes(f) && deg ? FN[f](x * Math.PI / 180) : FN[f](x));
  // expr := term (('+'|'-') term)*   term := unary (('*'|'/') unary)*   unary := '-' unary | power
  // power := postfix ('^' unary)?    postfix := atom ('%'|'!')*        atom := number | const | fn atom | '(' expr ')'
  function expr() {
    let v = term();
    while (peek() === '+' || peek() === '-') { const op = next(); const r = term(); v = op === '+' ? v + r : v - r; }
    return v;
  }
  function term() {
    let v = unary();
    for (;;) {
      if (peek() === '*' || peek() === '/') { const op = next(); const r = unary(); v = op === '*' ? v * r : v / r; }
      else if (peek() === '(' || /^[\d.πe]/.test(peek() || '') || FN[peek()]) v *= unary(); // 2π, 3(4)
      else return v;
    }
  }
  function unary() { if (peek() === '-') { next(); return -unary(); } if (peek() === '+') { next(); return unary(); } return power(); }
  function power() { const b = postfix(); if (peek() === '^') { next(); return Math.pow(b, unary()); } return b; }
  function postfix() {
    let v = atom();
    for (;;) {
      if (peek() === '%') { next(); v /= 100; }
      else if (peek() === '!') { next(); if (v < 0 || v > 170 || !Number.isInteger(v)) throw new Error('domain'); let f = 1; for (let k = 2; k <= v; k++) f *= k; v = f; }
      else return v;
    }
  }
  function atom() {
    const t = next();
    if (t === undefined) throw new Error('syntax');
    if (t === '(') { const v = expr(); if (next() !== ')') throw new Error('syntax'); return v; }
    if (t === 'π') return Math.PI;
    if (t === 'e') return Math.E;
    if (FN[t]) return trig(t, atom());
    const n = Number(t);
    if (Number.isNaN(n)) throw new Error('syntax');
    return n;
  }
  const v = expr();
  if (i !== toks.length) throw new Error('syntax');
  if (!Number.isFinite(v)) throw new Error('domain');
  return v;
}

export function format(v) {
  if (Math.abs(v) >= 1e12 || (v !== 0 && Math.abs(v) < 1e-9)) return v.toExponential(8).replace(/\.?0+e/, 'e');
  return String(Math.round(v * 1e10) / 1e10);
}

const BASIC = ['7', '8', '9', '÷', '4', '5', '6', '×', '1', '2', '3', '-', '0', '.', '%', '+', 'C', '⌫', '±', '='];
const SCI = ['sin', 'cos', 'tan', 'π', 'C', 'log', 'ln', '√', '^', '⌫', '(', ')', '!', 'e', '÷', '7', '8', '9', '×', '-', '4', '5', '6', '+', '%',
  '1', '2', '3', '0', '.', '±', 'deg', '=', '', ''];

// mount(el, kind, t): draws the calculator into el. t translates labels.
export function mount(el, kind, t) {
  const keys = kind === 'scientific' ? SCI : BASIC;
  let src = '', deg = true;
  el.innerHTML = `<div class="ex-calc-out" aria-live="polite"><small></small><b>0</b></div>
    <div class="ex-calc-keys ${kind === 'scientific' ? 'sci' : ''}">${keys.map(k => k ? `<button type="button" data-k="${k}" class="${/[÷×\-+^%=]/.test(k) && k.length === 1 ? (k === '=' ? 'eq' : 'op') : ''}">${k}</button>` : '<span></span>').join('')}</div>`;
  const small = el.querySelector('small'), big = el.querySelector('b');
  const show = (res) => { small.textContent = src; big.textContent = res ?? (src ? '' : '0'); };
  el.querySelector('.ex-calc-keys').addEventListener('click', e => {
    const k = e.target.closest('button')?.dataset.k;
    if (!k) return;
    if (k === 'C') src = '';
    else if (k === '⌫') src = src.replace(/(sin|cos|tan|log|ln)\($|.$/u, '');
    else if (k === 'deg') { deg = !deg; e.target.textContent = deg ? 'deg' : 'rad'; }
    else if (k === '±') src = src.startsWith('-(') && src.endsWith(')') ? src.slice(2, -1) : src ? `-(${src})` : '-';
    else if (k === '=') {
      try { const v = format(evaluate(src, deg)); show(v); src = v; return; } catch { show(t('calc.error')); return; }
    } else src += ['sin', 'cos', 'tan', 'log', 'ln', '√'].includes(k) ? `${k}(` : k;
    show();
  });
  show();
}
