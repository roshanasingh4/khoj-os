// The lesson notebook on the left, and the lesson picker in the top bar. Shared by both apps.
import { t, pick } from "./i18n.js";

export function lessonFromURL(lessons) {
  const id = new URLSearchParams(location.search).get("lesson");
  return Math.max(0, lessons.findIndex((l) => l.id === id));
}

export function goToLesson(lessons, index) {
  const u = new URL(location.href);
  u.searchParams.set("lesson", lessons[index].id);
  location.replace(u);
}

export function renderLesson(lessons, index, article, picker) {
  const lesson = lessons[index];
  picker.replaceChildren(...lessons.map((l, i) => new Option(`${t("lesson")} ${i + 1}: ${pick(l.title)}`, String(i), false, i === index)));
  picker.onchange = () => goToLesson(lessons, Number(picker.value));

  const el = (tag, cls, text) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
  // `code` in lesson text is shown as code.
  const rich = (tag, cls, text) => {
    const n = el(tag, cls);
    for (const [i, part] of text.split(/(\b[a-z_]+\([^)]*\)|"[^"]*"|\b[a-z_]+ = \S+)/).entries()) {
      n.append(i % 2 ? el("code", null, part) : part);
    }
    return n;
  };

  const nav = el("div", "k-lesson-nav");
  const prev = el("button", "k-button", t("prev"));
  const next = el("button", "k-button", t("next"));
  prev.disabled = index === 0;
  next.disabled = index === lessons.length - 1;
  prev.onclick = () => goToLesson(lessons, index - 1);
  next.onclick = () => goToLesson(lessons, index + 1);
  nav.append(prev, next);

  const done = el("p", "k-done", t("done"));
  done.hidden = true;
  done.setAttribute("role", "status");
  article.replaceChildren(
    el("span", "k-step", String(index + 1)),
    el("h2", null, pick(lesson.title)),
    rich("p", null, pick(lesson.body)),
    rich("p", "k-try", pick(lesson.task)),
    done,
    nav,
  );
  return {
    lesson,
    // Done only when the task is finished: never for the starter's own output.
    check(output) {
      if (output == null) { done.hidden = true; return; }
      const text = output.replace(/\s+$/, "");
      const out = text.split("\n").map((l) => l.replace(/\s+$/, ""));
      const ok = text !== lesson.starter &&
        (lesson.rule ? lesson.rule(out) : lesson.expected != null && out.join("\n") === lesson.expected);
      done.hidden = !ok;
    },
  };
}
