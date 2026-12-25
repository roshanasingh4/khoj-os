// Python playground: lesson on the left, editor and output on the right.
import { t, applyStrings } from "./i18n.js";
import { pythonLessons } from "./lessons.js";
import { lessonFromURL, renderLesson } from "./lesson-view.js";
import { PythonRunner, OutputPanel, runInto } from "./runner.js";

applyStrings();
const $ = (id) => document.getElementById(id);
const code = $("code"), gutter = $("gutter"), runBtn = $("run"), stopBtn = $("stop");
const panel = new OutputPanel($("output"), $("status"), t);

const index = lessonFromURL(pythonLessons);
const saveKey = `khoj.coding.py.${pythonLessons[index].id}`;
const view = renderLesson(pythonLessons, index, $("lesson"), $("lesson-picker"), saveKey);
let saved = null;
try { saved = localStorage.getItem(saveKey); } catch {}
code.value = saved ?? view.lesson.code;

function updateGutter() {
  const n = code.value.split("\n").length;
  gutter.textContent = Array.from({ length: n }, (_, i) => i + 1).join("\n");
  gutter.scrollTop = code.scrollTop;
}
code.addEventListener("scroll", () => { gutter.scrollTop = code.scrollTop; });
code.addEventListener("input", () => {
  updateGutter();
  try { localStorage.setItem(saveKey, code.value); } catch {}
});
updateGutter();

// Editing keys: Tab indents by 4 spaces, Enter keeps the indent (and adds one after ":"), Ctrl+Enter runs.
function insert(text) {
  code.setRangeText(text, code.selectionStart, code.selectionEnd, "end");
  code.dispatchEvent(new Event("input"));
}
code.addEventListener("keydown", (e) => {
  if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); run(); return; }
  if (e.key === "Tab" && !e.shiftKey) { e.preventDefault(); insert("    "); return; }
  if (e.key === "Enter") {
    const before = code.value.slice(0, code.selectionStart);
    const line = before.slice(before.lastIndexOf("\n") + 1);
    let indent = line.match(/^\s*/)[0];
    if (/:\s*$/.test(line)) indent += "    ";
    e.preventDefault();
    insert("\n" + indent);
  }
});

const runner = new PythonRunner({
  onState: (state) => {
    runBtn.disabled = state !== "ready";
    stopBtn.hidden = true;
    if (state === "failed") { panel.clear(); panel.write(t("failed") + "\n", "k-err"); }
    panel.status(state);
  },
  onOutput: (text, stream) => panel.write(text, stream === "err" ? "k-err" : null),
});

async function run() {
  if (runBtn.disabled) return;
  runBtn.disabled = true;
  stopBtn.hidden = false;
  const out = await runInto(runner, panel, code.value);
  stopBtn.hidden = true;
  runBtn.disabled = !runner.ready;
  view.check(out);
}
runBtn.addEventListener("click", run);
stopBtn.addEventListener("click", () => runner.stop());
