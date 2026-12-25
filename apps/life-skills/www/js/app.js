// Life skills: the home screen, the mission screen and its badge, and the route to My Documents.
import { addStrings, addCatalog, t, onLang, setRouter, applyI18n, confirm } from '/shared/khoj-os.js';
import { h, tx, ic, note, closeNote } from './ui.js';
import * as store from './store.js';
import { runQuiz } from './quiz.js';
import { missions } from './missions/index.js';
import { renderDocs } from './docs.js';

addStrings({
  en: {
    'app.title': 'Life skills',
    'home.title': 'Practise the online tasks you will really need',
    'home.lede': 'Forms, email, photo uploads, PDFs and staying safe from scams. Every website here is a practice copy, so mistakes are fine.',
    'home.progress': '{n} of {total} badges earned',
    'home.missions': 'Missions',
    'home.minutes': 'About {n} min',
    'home.earned': 'Badge earned',
    'home.inprogress': '{n} of {total} tasks done',
    'home.start': 'Start',
    'home.again': 'Do it again',
    'home.badges': 'Your badges',
    'home.badges.none': 'Finish a mission and pass its quiz to earn its badge. Badges stay on this computer.',
    'home.docs': 'My Documents',
    'home.docs.body': 'Keep scans of your marksheets and certificates in one place, named well and small enough to upload.',
    'home.docs.open': 'Open My Documents',
    'practice.label': 'Practice — not a real website',
    'mission.back': 'All missions',
    'mission.tasks': 'Your tasks',
    'mission.quiz': 'Take the quiz',
    'mission.quiz.locked': 'Finish the tasks to open the quiz.',
    'mission.restart': 'Start again',
    'mission.restart.q': 'Clear your ticks for this mission? Your badge stays.',
    'mission.restart.ok': 'Clear ticks',
    'mission.taskdone': 'Done: {task}',
    'badge.title': 'Badge earned: {name}',
    'badge.body': 'You finished every task and passed the quiz. This badge is saved on this computer.',
    'badge.next': 'Next mission',
    'badge.home': 'All missions',
    'quiz.count': 'Question {n} of {total}',
    'quiz.right': 'Right.',
    'quiz.wrong': 'Not quite.',
    'quiz.next': 'Next question',
    'quiz.finish': 'Finish',
    'notfound': 'This page is not part of Life skills.',
  },
  hi: {
    'app.title': 'जीवन कौशल',
    'home.title': 'वे ऑनलाइन काम सीखें जो सच में काम आएँगे',
    'home.lede': 'फ़ॉर्म, ईमेल, फ़ोटो अपलोड, PDF और ठगी से बचाव। यहाँ की हर वेबसाइट अभ्यास के लिए है, इसलिए गलती से डरें नहीं।',
    'home.progress': '{total} में से {n} बैज मिले',
    'home.missions': 'मिशन',
    'home.minutes': 'लगभग {n} मिनट',
    'home.earned': 'बैज मिल गया',
    'home.inprogress': '{total} में से {n} काम पूरे',
    'home.start': 'शुरू करें',
    'home.again': 'फिर से करें',
    'home.badges': 'आपके बैज',
    'home.badges.none': 'कोई मिशन पूरा करें और उसकी क्विज़ पास करें, तो उसका बैज मिलेगा। बैज इसी कंप्यूटर पर रहते हैं।',
    'home.docs': 'मेरे दस्तावेज़',
    'home.docs.body': 'अपनी मार्कशीट और प्रमाणपत्रों की स्कैन एक जगह रखें, सही नाम और अपलोड लायक छोटे आकार में।',
    'home.docs.open': 'मेरे दस्तावेज़ खोलें',
    'practice.label': 'अभ्यास — यह असली वेबसाइट नहीं है',
    'mission.back': 'सभी मिशन',
    'mission.tasks': 'आपके काम',
    'mission.quiz': 'क्विज़ दें',
    'mission.quiz.locked': 'क्विज़ खोलने के लिए सारे काम पूरे करें।',
    'mission.restart': 'फिर से शुरू करें',
    'mission.restart.q': 'इस मिशन के टिक हट जाएँगे। आपका बैज रहेगा।',
    'mission.restart.ok': 'टिक हटाएँ',
    'mission.taskdone': 'पूरा हुआ: {task}',
    'badge.title': 'बैज मिला: {name}',
    'badge.body': 'आपने सारे काम पूरे किए और क्विज़ पास की। यह बैज इसी कंप्यूटर पर सहेजा गया है।',
    'badge.next': 'अगला मिशन',
    'badge.home': 'सभी मिशन',
    'quiz.count': '{total} में से सवाल {n}',
    'quiz.right': 'सही।',
    'quiz.wrong': 'ऐसा नहीं।',
    'quiz.next': 'अगला सवाल',
    'quiz.finish': 'पूरा करें',
    'notfound': 'यह पेज जीवन कौशल का हिस्सा नहीं है।',
  },
});
for (const m of missions) addStrings(m.strings);
// The catalogs in ../i18n/<locale>.json (docs/i18n.md) are the source of the text: loaded last, they replace the
// English and Hindi above and add every other language. (The inline strings can go once nothing reads m.strings.)
await addCatalog(new URL('../i18n/', import.meta.url).pathname);

const view = document.getElementById('view');
let current = null; // { route, cleanup }

// The system bar's Home button: inside the shell '/' is the shell; on our own port it is khoj-web's home.
setRouter(path => {
  if (path === '/' && location.port === '8739') {
    location.assign(`http://${location.hostname}:8730/`);
    return true;
  }
  return false;
});

function route() {
  const hash = location.hash.replace(/^#\/?/, '');
  const [name, arg] = hash.split('/');
  current?.cleanup?.();
  current = null;
  closeNote();
  document.title = t('app.title');
  if (!name) renderHome();
  else if (name === 'docs') current = { cleanup: renderDocs(view) };
  else if (name === 'm' && missions.find(m => m.id === arg)) renderMission(missions.find(m => m.id === arg));
  else view.replaceChildren(h('div', { class: 'k-page' }, tx('notfound', 'p', { class: 'k-lede' })));
  applyI18n(view);
  view.focus({ preventScroll: true });
  scrollTo(0, 0);
}

// ---------- Home ----------

function badgeStamp(m, earned) {
  return h('div', { class: `ls-stamp ls-tone-${m.tone} ${earned ? 'is-earned' : ''}`, 'data-test': `stamp-${m.id}`,
    title: t(`${m.id}.title`) }, ic(m.icon), h('span', { class: 'k-visually-hidden' }, tx(`${m.id}.title`)));
}

function renderHome() {
  const got = store.badges();
  const n = missions.filter(m => got[m.id]).length;
  const rows = missions.map(m => {
    const done = store.doneTasks(m.id).size;
    const earned = Boolean(got[m.id]);
    const state = earned ? tx('home.earned', 'span', { class: 'ls-row-state is-earned' })
      : done ? h('span', { class: 'ls-row-state' }, t('home.inprogress', { n: done, total: m.tasks.length }))
        : h('span', { class: 'ls-row-state' }, t('home.minutes', { n: m.minutes }));
    return h('li', {}, h('a', { class: `ls-row ls-tone-${m.tone}`, href: `#/m/${m.id}`, 'data-test': `mission-${m.id}` },
      h('span', { class: 'ls-row-icon' }, ic(m.icon)),
      h('span', { class: 'ls-row-text' }, tx(`${m.id}.title`, 'span', { class: 'ls-row-title' }),
        tx(`${m.id}.desc`, 'span', { class: 'ls-row-desc' })),
      state,
      ic('chevron-right', 'ls-row-go')));
  });
  view.replaceChildren(h('div', { class: 'k-page ls-home' },
    h('header', { class: 'ls-hero' },
      tx('home.title', 'h1', { class: 'ls-hero-title' }),
      tx('home.lede', 'p', { class: 'k-lede' })),
    h('div', { class: 'ls-home-grid' },
      h('section', { class: 'ls-missions', 'aria-labelledby': 'ls-missions-h' },
        tx('home.missions', 'h2', { class: 'k-h2', id: 'ls-missions-h' }),
        h('ul', { class: 'ls-rows' }, rows)),
      h('aside', { class: 'ls-side' },
        h('a', { class: 'ls-docs-card', href: '#/docs', 'data-test': 'open-docs' },
          ic('folder', 'ls-docs-icon'),
          tx('home.docs', 'span', { class: 'k-h2' }),
          tx('home.docs.body', 'span', { class: 'ls-docs-body' }),
          h('span', { class: 'k-btn k-btn--primary' }, tx('home.docs.open'))),
        h('section', { class: 'ls-shelf', 'aria-labelledby': 'ls-shelf-h' },
          tx('home.badges', 'h2', { class: 'k-h2', id: 'ls-shelf-h' }),
          h('p', { class: 'ls-shelf-count', 'data-test': 'badge-count' }, t('home.progress', { n, total: missions.length })),
          h('div', { class: 'ls-stamps' }, missions.map(m => badgeStamp(m, got[m.id]))),
          n ? null : tx('home.badges.none', 'p', { class: 'ls-shelf-none' }))))));
}

// ---------- Mission ----------

function renderMission(m) {
  const done = store.doneTasks(m.id);
  const list = h('ol', { class: 'ls-tasks' });
  const quizBtn = h('button', { class: 'k-btn k-btn--primary', 'data-test': 'start-quiz', disabled: true, onclick: startQuiz },
    tx('mission.quiz'));
  const lockedNote = tx('mission.quiz.locked', 'p', { class: 'ls-guide-note' });
  const stage = h('div', { class: 'ls-stage' });

  const drawTasks = () => {
    list.replaceChildren(...m.tasks.map(task => h('li', {
      class: done.has(task) ? 'is-done' : '', 'data-test': `task-${task}`, 'data-done': done.has(task) ? '1' : '0',
    }, h('span', { class: 'ls-task-mark', 'aria-hidden': 'true' }, done.has(task) ? ic('check') : null),
    h('span', { class: 'ls-task-text' }, tx(`${m.id}.task.${task}`, 'span', { class: 'ls-task-title' }),
      m.strings.en[`${m.id}.tip.${task}`] ? tx(`${m.id}.tip.${task}`, 'span', { class: 'ls-task-tip' }) : null),
    h('span', { class: 'k-visually-hidden' }, done.has(task) ? ' ✓' : ''))));
    const all = m.tasks.every(x => done.has(x));
    quizBtn.disabled = !all;
    lockedNote.hidden = all;
  };

  const api = {
    complete(task) {
      if (done.has(task)) return;
      done.add(task);
      store.markTask(m.id, task);
      drawTasks();
      note({ title: t('mission.taskdone', { task: t(`${m.id}.task.${task}`) }), iconName: 'check', timeout: 3500 });
    },
    isDone: task => done.has(task),
  };

  async function restart() {
    if (done.size && !await confirm({ title: t('mission.restart.q'), ok: t('mission.restart.ok'), cancel: t('cancel') })) return;
    store.resetMission(m.id);
    route();
  }

  function startQuiz() {
    const card = h('div', { class: 'k-card ls-quiz-card' });
    stage.replaceChildren(card);
    quizBtn.disabled = true;
    runQuiz(card, m.quiz).then(() => {
      store.giveBadge(m.id);
      showBadge(m, stage);
    });
  }

  view.replaceChildren(h('div', { class: `k-page ls-mission-page ls-tone-${m.tone}`, 'data-mission': m.id },
    h('header', { class: 'ls-mhead' },
      h('a', { class: 'k-btn k-btn--quiet ls-back', href: '#/' }, ic('chevron-left'), tx('mission.back')),
      h('div', { class: 'ls-mhead-title' }, h('span', { class: 'ls-mhead-icon' }, ic(m.icon)),
        tx(`${m.id}.title`, 'h1', { class: 'k-h1' })),
      tx(`${m.id}.desc`, 'p', { class: 'k-lede' })),
    h('div', { class: 'ls-mission' },
      h('aside', { class: 'ls-guide', 'aria-labelledby': 'ls-tasks-h' },
        tx('mission.tasks', 'h2', { class: 'k-h2', id: 'ls-tasks-h' }),
        list, lockedNote,
        h('div', { class: 'ls-guide-actions' }, quizBtn,
          h('button', { class: 'k-btn k-btn--quiet', 'data-test': 'mission-restart', onclick: restart }, tx('mission.restart')))),
      stage)));
  drawTasks();
  const cleanup = m.render(stage, api);
  current = { cleanup };
}

function showBadge(m, stage) {
  const i = missions.indexOf(m);
  const next = missions.find((x, n) => n > i && !store.hasBadge(x.id)) || missions.find(x => !store.hasBadge(x.id));
  const nameEl = h('h2', { class: 'ls-badge-title', tabindex: '-1' }, t('badge.title', { name: t(`${m.id}.title`) }));
  stage.replaceChildren(h('div', { class: 'k-card ls-badge', 'data-test': 'badge-earned' },
    h('div', { class: `ls-stamp ls-stamp--big ls-tone-${m.tone} is-earned is-new` }, ic(m.icon)),
    nameEl,
    tx('badge.body', 'p', { class: 'k-lede' }),
    h('div', { class: 'ls-badge-actions' },
      next ? h('a', { class: 'k-btn k-btn--primary', href: `#/m/${next.id}` }, tx('badge.next')) : null,
      h('a', { class: 'k-btn', href: '#/' }, tx('badge.home')))));
  nameEl.focus();
}

onLang(() => {
  // Static text follows the language through data-i18n. Counts built with t() are redrawn on the home screen.
  if (!location.hash.replace(/^#\/?/, '')) route();
  document.title = t('app.title');
});
addEventListener('hashchange', route);
route();
