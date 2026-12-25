// The on-screen keyboard: real key positions, keys tinted by the finger that presses them, the next key raised.
import { ROWS, FINGER, HOME_KEYS, capLabels, leftHand } from './layouts.js';
import { esc } from '/shared/khoj-os.js';

const NAMES = { Backspace: '⌫', Tab: 'Tab', CapsLock: 'Caps', Enter: 'Enter', ShiftLeft: 'Shift', ShiftRight: 'Shift', Space: '' };

export class Keyboard {
  constructor(el, layout) {
    this.el = el;
    this.layout = layout;
    this.render();
  }
  render() {
    this.el.classList.add('sk-kb');
    this.el.dataset.layout = this.layout;
    this.el.setAttribute('aria-hidden', 'true');
    this.el.innerHTML = ROWS.map(row => `<div class="sk-kb-row">${row.map(([code, w]) => {
      const lab = capLabels(this.layout, code);
      const f = FINGER[code] || 'none';
      const inner = NAMES[code] !== undefined
        ? `<span class="sk-cap-name">${NAMES[code]}</span>`
        : lab ? `<span class="sk-cap-top">${esc(lab[1] && lab[1] !== lab[0].toUpperCase() ? lab[1] : '')}</span><span class="sk-cap-main">${esc(lab[0])}</span>` : '';
      return `<div class="sk-key f-${f}${HOME_KEYS.has(code) ? ' is-home' : ''}" data-code="${code}" style="--w:${w}">${inner}</div>`;
    }).join('')}</div>`).join('');
    this.keys = new Map([...this.el.querySelectorAll('.sk-key')].map(k => [k.dataset.code, k]));
  }
  /** Raise the key to press next (and the Shift key on the other hand). */
  show(next) {
    this.el.querySelectorAll('.is-next').forEach(k => k.classList.remove('is-next'));
    if (!next) return;
    this.keys.get(next.code)?.classList.add('is-next');
    if (next.shift) this.keys.get(leftHand(next.code) ? 'ShiftRight' : 'ShiftLeft')?.classList.add('is-next');
  }
  flash(code, ok) {
    const k = this.keys.get(code);
    if (!k) return;
    const c = ok ? 'is-hit' : 'is-miss';
    k.classList.remove('is-hit', 'is-miss');
    void k.offsetWidth; // restart the animation
    k.classList.add(c);
    setTimeout(() => k.classList.remove(c), 260);
  }
}
