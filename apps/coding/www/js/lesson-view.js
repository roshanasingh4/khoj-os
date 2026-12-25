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

// "Start this lesson again": asks first, then clears this lesson's saved work (saveKey) and loads the starter again.
function restartButton(saveKey, el) {
  const btn = el("button", "k-button k-restart", t("restart"));
  btn.type = "button";
  btn.onclick = () => {
    const dialog = el("dialog", "k-dialog");
    const title = el("h2", null, t("restartTitle"));
    title.id = "k-restart-title";
    dialog.setAttribute("aria-labelledby", title.id);
    const row = el("div", "k-dialog-buttons");
    const cancel = el("button", "k-button", t("restartCancel"));
    const ok = el("button", "k-button k-danger", t("restartOk"));
    cancel.type = ok.type = "button";
    cancel.onclick = () => dialog.close();
    ok.onclick = () => {
      try { localStorage.removeItem(saveKey); } catch {}
      location.reload();
    };
    row.append(cancel, ok);
    dialog.append(title, el("p", null, t("restartBody")), row);
    dialog.addEventListener("close", () => { dialog.remove(); btn.focus(); });
    document.body.append(dialog);
    dialog.showModal();
    cancel.focus();
  };
  return btn;
}

export function renderLesson(lessons, index, article, picker, saveKey) {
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
  if (saveKey) article.append(restartButton(saveKey, el));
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
