// The short quiz at the end of each mission. A wrong answer shows why, and the student tries again.
import { t } from '/shared/khoj-os.js';
import { h, tx, ic } from './ui.js';

/**
 * questions: [{ q: key, options: [key...], answer: index, why: key }]
 * Resolves when every question has been answered correctly.
 */
export function runQuiz(el, questions) {
  return new Promise(resolve => {
    let i = 0;
    const box = h('div', { class: 'ls-quiz', 'data-test': 'quiz' });
    el.replaceChildren(box);
    const show = () => {
      const q = questions[i];
      const feedback = h('div', { class: 'ls-quiz-why', role: 'status', 'aria-live': 'polite' });
      const next = h('button', { class: 'k-btn k-btn--primary', hidden: true, 'data-test': 'quiz-next',
        onclick: () => { i++; if (i < questions.length) show(); else resolve(); } },
      tx(i + 1 < questions.length ? 'quiz.next' : 'quiz.finish'));
      const opts = q.options.map((key, n) => h('button', {
        class: 'ls-quiz-opt', 'data-test': `quiz-opt-${n}`, 'data-correct': n === q.answer ? '1' : null,
        onclick: e => {
          const b = e.currentTarget;
          if (n === q.answer) {
            b.classList.add('is-right');
            opts.forEach(o => { o.disabled = true; });
            feedback.className = 'ls-quiz-why is-right';
            feedback.replaceChildren(ic('check'), h('span', {}, tx('quiz.right', 'strong'), ' ', tx(q.why)));
            next.hidden = false;
            next.focus();
          } else {
            b.classList.add('is-wrong');
            b.disabled = true;
            feedback.className = 'ls-quiz-why is-wrong';
            feedback.replaceChildren(ic('info'), h('span', {}, tx('quiz.wrong', 'strong'), ' ', tx(q.why)));
          }
        },
      }, h('span', { class: 'ls-quiz-letter', 'aria-hidden': 'true' }, 'ABCD'[n]), tx(key)));
      box.replaceChildren(
        h('p', { class: 'ls-quiz-count' }, t('quiz.count', { n: i + 1, total: questions.length })),
        h('h2', { class: 'k-h2 ls-quiz-q' }, tx(q.q)),
        h('div', { class: 'ls-quiz-opts' }, opts),
        feedback,
        h('div', { class: 'ls-quiz-actions' }, next));
      box.querySelector('.ls-quiz-q').setAttribute('tabindex', '-1');
      box.querySelector('.ls-quiz-q').focus();
    };
    show();
  });
}
