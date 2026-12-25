// Block coding: Blockly (vendor/blockly, loaded before this module) builds Python, which runs in Pyodide.
import { t, langChain, applyStrings } from "./i18n.js";
import { blockLessons } from "./lessons.js";
import { lessonFromURL, renderLesson } from "./lesson-view.js";
import { PythonRunner, OutputPanel, runInto } from "./runner.js";

const Blockly = window.Blockly;
const pythonGenerator = window.python.pythonGenerator;
applyStrings();

// Blockly's own block text (the words on the blocks) in the student's language, or the next one in its chain.
for (const l of langChain) {
  const ok = await new Promise((resolve) => {
    const s = document.createElement("script");
    s.src = `vendor/blockly/msg/${l}.js`;
    s.onload = () => resolve(true);
    s.onerror = () => { s.remove(); resolve(false); };
    document.head.append(s);
  });
  if (ok) {
    // Blockly's Hindi says "चर" for a variable; the lessons call it a box (डिब्बा).
    if (l === "hi") Blockly.Msg.NEW_VARIABLE = t("newVariable");
    break;
  }
}

const $ = (id) => document.getElementById(id);
const runBtn = $("run"), stopBtn = $("stop"), peek = $("peek");
const panel = new OutputPanel($("output"), $("status"), t);

const index = lessonFromURL(blockLessons);
const saveKey = `khoj.coding.blocks.${blockLessons[index].id}`;
const view = renderLesson(blockLessons, index, $("lesson"), $("lesson-picker"), saveKey);

// Blockly colours and fonts follow the design tokens.
const css = getComputedStyle(document.documentElement);
const token = (name) => css.getPropertyValue(name).trim();
const theme = Blockly.Theme.defineTheme("khoj", {
  base: Blockly.Themes.Classic,
  componentStyles: {
    workspaceBackgroundColour: token("--k-paper"),
    toolboxBackgroundColour: token("--k-surface"),
    toolboxForegroundColour: token("--k-text"),
    flyoutBackgroundColour: token("--k-surface"),
    flyoutForegroundColour: token("--k-text"),
    flyoutOpacity: 1,
    scrollbarColour: token("--k-line"),
    scrollbarOpacity: 0.8,
    insertionMarkerColour: token("--k-text"),
  },
  fontStyle: { family: token("--k-font"), weight: "600", size: 16 },
  startHats: false,
});

// Categories show their colour as a dot before the name, not as a stripe down one edge.
class DotCategory extends Blockly.ToolboxCategory {
  addColourBorder_(colour) {
    if (this.rowDiv_ && colour) this.rowDiv_.style.setProperty("--k-cat", colour);
  }
}
Blockly.registry.register(Blockly.registry.Type.TOOLBOX_ITEM, Blockly.ToolboxCategory.registrationName, DotCategory, true);

const cat = (name, colour, blocks) => ({
  kind: "category", name: t(name), colour,
  contents: blocks.map((b) => (typeof b === "string" ? { kind: "block", type: b } : b)),
});
const numShadow = (n) => ({ shadow: { type: "math_number", fields: { NUM: n } } });
const toolbox = {
  kind: "categoryToolbox",
  contents: [
    cat("toolboxWords", "160", [
      { kind: "block", type: "text_print", inputs: { TEXT: { shadow: { type: "text", fields: { TEXT: "namaste" } } } } },
      "text", "text_join",
    ]),
    cat("toolboxMaths", "230", ["math_number", { kind: "block", type: "math_arithmetic", inputs: { A: numShadow(1), B: numShadow(1) } }]),
    cat("toolboxLoops", "120", [
      { kind: "block", type: "controls_repeat_ext", inputs: { TIMES: numShadow(5) } },
      { kind: "block", type: "controls_for", inputs: { FROM: numShadow(1), TO: numShadow(10), BY: numShadow(1) } },
    ]),
    cat("toolboxLogic", "210", ["controls_if", "logic_compare"]),
    { kind: "category", name: t("toolboxVariables"), colour: "330", custom: "VARIABLE" },
  ],
};

const workspace = Blockly.inject($("workspace"), {
  toolbox, theme, renderer: "zelos",
  media: "vendor/blockly/media/",
  trashcan: true, sounds: false,
  move: { scrollbars: true, drag: true, wheel: true },
  zoom: { controls: true, wheel: false, startScale: 0.9 },
  rtl: false,
});

// Name the zoom buttons and the bin, for a tooltip and for screen readers.
const svgNS = "http://www.w3.org/2000/svg";
for (const [selector, key] of [[".blocklyZoomIn", "zoomIn"], [".blocklyZoomOut", "zoomOut"], [".blocklyZoomReset", "zoomReset"], [".blocklyTrash", "trash"]]) {
  for (const g of $("workspace").querySelectorAll(selector)) {
    const title = document.createElementNS(svgNS, "title");
    title.textContent = t(key);
    g.prepend(title);
    g.setAttribute("role", "button");
    g.setAttribute("aria-label", t(key));
  }
}

let saved = null;
try { saved = JSON.parse(localStorage.getItem(saveKey)); } catch {}
Blockly.serialization.workspaces.load(saved ?? view.lesson.blocks, workspace);

// Blockly starts the code with "i = None" for every variable. The loops set them anyway, so leave that line out of what
// the student sees and runs (line numbers in errors then match the code under the blocks).
const toPython = () => pythonGenerator.workspaceToCode(workspace).replace(/^(?:[A-Za-z_]\w* = None\n)+\n*/, "");
function refresh() { peek.textContent = toPython(); }
workspace.addChangeListener((e) => {
  if (e.isUiEvent) return;
  refresh();
  try { localStorage.setItem(saveKey, JSON.stringify(Blockly.serialization.workspaces.save(workspace))); } catch {}
});
refresh();

const runner = new PythonRunner({
  onState: (state) => {
    runBtn.disabled = state !== "ready";
    stopBtn.hidden = true;
    if (state === "failed") { panel.clear(); panel.write(t("failed") + "\n", "k-err"); }
    panel.status(state);
  },
  onOutput: (text, stream) => panel.write(text, stream === "err" ? "k-err" : null),
});

runBtn.addEventListener("click", async () => {
  runBtn.disabled = true;
  stopBtn.hidden = false;
  const out = await runInto(runner, panel, toPython());
  stopBtn.hidden = true;
  runBtn.disabled = !runner.ready;
  view.check(out);
});
stopBtn.addEventListener("click", () => runner.stop());
