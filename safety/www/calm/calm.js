// Calm screen after "Something made me uncomfortable". The content is gone (the page was replaced in history), and
// khoj-policyd is asked to send the guardian a generic alert: only that the button was pressed, nothing about what was
// on the screen.
import { t, onLang, hashParams, wireLang, countEvent } from '/safety/safety.js';

wireLang(document.getElementById('lang'));
const id = (hashParams().get('a') || '').replace(/[^0-9a-f]/g, '').slice(0, 32) || 'none';
const status = document.getElementById('status');
let state = 'sending';
const render = () => { status.textContent = t(state === 'sent' ? 'k.told' : state === 'failed' ? 'k.notTold' : 'k.sending'); };
render();
onLang(render);
document.querySelector('h1').focus();

// Back must not bring the content back.
history.pushState(null, '', location.href);
addEventListener('popstate', () => history.pushState(null, '', location.href));

const r = await countEvent('alert', id);
state = r && r.notified ? 'sent' : 'failed';
render();
document.body.dataset.ready = state;
