import { onLang, applyI18n } from '/shared/khoj-os.js';
import { ready, call, avatar } from '/p/common.js';

await ready; // the strings (i18n catalogs)

onLang(() => applyI18n());
const go = document.getElementById('go');
call('/profiles').then(r => {
  const me = r.ok && r.data.profiles.find(p => p.active);
  if (me) {
    document.getElementById('me').innerHTML = avatar(me.avatar);
    if (me.kind === 'parent') document.getElementById('stay').href = '/parent/';
  }
});
go.addEventListener('click', async () => {
  go.disabled = true;
  const r = await call('/session/end', { method: 'POST', body: {} });
  if (!r.ok) go.disabled = false;
});
go.focus();
