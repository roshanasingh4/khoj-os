// The desks drawn on the blackboard (remote and teacher screen), and the strings they share.
import { addStrings, t, esc } from '/shared/khoj-os.js';

addStrings({
  en: {
    'seat.offline': 'Off', 'seat.locked': 'Locked', 'seat.showing': 'Showing', 'seat.free': 'No one signed in',
    'seat.answered': '{n} answered', 'seats.none': 'No computers in this class yet.',
    'seats.online': '{on} of {n} computers on', 'pair.code': 'To add computers, open Classroom on each one and type',
    'pair.closed': 'Adding computers is off.',
  },
  hi: {
    'seat.offline': 'बंद', 'seat.locked': 'लॉक', 'seat.showing': 'दिखा रहे', 'seat.free': 'कोई नहीं बैठा',
    'seat.answered': '{n} जवाब', 'seats.none': 'इस कक्षा में अभी कोई कंप्यूटर नहीं है।',
    'seats.online': '{n} में से {on} कंप्यूटर चालू', 'pair.code': 'कंप्यूटर जोड़ने के लिए हर कंप्यूटर पर कक्षा खोलें और लिखें',
    'pair.closed': 'कंप्यूटर जोड़ना बंद है।',
  },
});

export const cicon = (name, cls = '') =>
  `<svg class="k-icon ${cls}" aria-hidden="true" focusable="false"><use href="/classroom/lib/icons.svg#${name}"></use></svg>`;

export function seatState(s, quiz) {
  if (!s.online) return 'offline';
  if (s.locked || s.lock_wanted) return 'locked';
  if (quiz && s.answered >= quiz) return 'done';
  if (s.showing) return 'showing';
  return 'on';
}

/** Desks as buttons. selected: Set of ids (or null for display-only). quizQuestions: number, while a quiz runs. */
export function renderSeats(el, seats, { selected = null, quizQuestions = 0 } = {}) {
  el.classList.toggle('is-many', seats.length > 12);
  if (!seats.length) { el.innerHTML = `<li><p class="c-board-empty">${esc(t('seats.none'))}</p></li>`; return; }
  el.innerHTML = seats.map(s => {
    const st = seatState(s, quizQuestions);
    const who = !s.online ? t('seat.offline')
      : quizQuestions ? t('seat.answered', { n: s.answered || 0 })
      : s.students?.length ? s.students.join(', ')
      : st === 'locked' ? t('seat.locked') : s.showing ? t('seat.showing') : t('seat.free');
    const mark = st === 'locked' ? cicon('lock', 'c-seat-mark') : st === 'showing' ? cicon('show', 'c-seat-mark') : '';
    const sel = selected ? ` aria-pressed="${selected.has(s.id)}"` : ' tabindex="-1"';
    const label = `${s.name}: ${who}`;
    return `<li><button class="c-seat" type="button" data-id="${esc(s.id)}" data-state="${st}"${sel} aria-label="${esc(label)}">
      <span class="c-seat-name">${esc(shortName(s.name))}</span><span class="c-seat-who">${esc(who)}</span>${mark}</button></li>`;
  }).join('');
}

/** "Lab PC 07" reads as "PC 07" on a small desk. */
export function shortName(n) {
  return String(n || '').replace(/^(lab|computer)\s+/i, '');
}
