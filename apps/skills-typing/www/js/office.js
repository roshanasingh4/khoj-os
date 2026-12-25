// Office practice: the tasks, grouped by LibreOffice app.
import { boot, store, t, esc, icon, serverInfo, appIcon } from './app.js';
import { getLang, onLang } from '/shared/khoj-os.js';
import { TASKS } from './tasks.js';

async function render() {
  const l = store.learner();
  const lang = getLang();
  const info = await serverInfo();
  const groups = ['writer', 'calc', 'impress'].map(app => `
    <section class="sk-group">
      <h2 class="sk-group-title">${appIcon(app)}${esc(t('office.' + app))}</h2>
      <ol class="sk-tasks">${TASKS.filter(x => x.app === app).map(x => {
        const r = l.tasks[x.id];
        const status = r?.done ? `<span class="sk-done">${icon('check')}${esc(t('office.done'))}</span>`
          : r ? esc(t('office.progress', { a: r.score, b: r.total })) : esc(t('office.steps', { n: x.steps.length }));
        return `<li><a class="sk-task${r?.done ? ' is-done' : ''}" href="task.html?id=${x.id}" data-task="${x.id}">
          <span class="sk-task-t">${esc(x.title[lang])}</span>
          <span class="sk-task-i">${esc(x.intro[lang])}</span>
          <span class="sk-task-s">${status}</span></a></li>`;
      }).join('')}</ol>
    </section>`).join('');
  document.getElementById('office').innerHTML = `
    <h1 class="k-h1">${esc(t('nav.office'))}</h1>
    <p class="k-lede">${esc(t('office.lede'))}</p>
    ${info.libreoffice === false ? `<p class="sk-note">${icon('info')}${esc(t('office.nolo'))}</p>` : ''}
    <div class="sk-groups">${groups}</div>`;
}

(async () => {
  await boot('office');
  await render();
  onLang(render);
})();
