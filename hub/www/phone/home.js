// The phone home page of the classroom hub.
import { bindLang } from './strings.js';

bindLang(document.getElementById('lang'));

// The tutor is off in exam mode: say so before anyone opens it.
fetch('/tutor/v1/status', { cache: 'no-store' })
  .then(r => (r.ok ? r.json() : null))
  .then(st => {
    if (!st?.exam_mode) return;
    // Greyed out and not a link: the tutor can't answer until the exam is over.
    const card = document.getElementById('app-ask');
    card.removeAttribute('href');
    card.setAttribute('aria-disabled', 'true');
    card.classList.add('is-off');
    document.getElementById('ask-note').hidden = false;
  })
  .catch(() => {});
