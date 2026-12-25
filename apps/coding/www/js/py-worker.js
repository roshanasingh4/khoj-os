// Runs Python (Pyodide, served from vendor/) off the main thread, so a long loop never freezes the screen.
// Messages in: { type: "run", id, code }. Out: ready | failed | out { text, stream } | done { id, error }.
import { loadPyodide } from "../vendor/pyodide/pyodide.mjs";

const indexURL = new URL("../vendor/pyodide/", import.meta.url).href;
let py;
try {
  py = await loadPyodide({ indexURL });
  py.setStdout({ batched: (text) => postMessage({ type: "out", stream: "out", text: text + "\n" }) });
  py.setStderr({ batched: (text) => postMessage({ type: "out", stream: "err", text: text + "\n" }) });
  py.setStdin({ stdin: () => null });
  postMessage({ type: "ready" });
} catch (e) {
  postMessage({ type: "failed", error: String(e) });
}

// Show only the student's part of a traceback, not Pyodide's own frames.
function tidy(message) {
  const lines = String(message).split("\n");
  const start = lines.findIndex((l) => l.includes('File "<exec>"'));
  return (start >= 0 ? ["Traceback (most recent call last):", ...lines.slice(start)] : lines).join("\n").trim();
}

onmessage = async ({ data }) => {
  if (data.type !== "run" || !py) return;
  const globals = py.globals.get("dict")();
  try {
    await py.runPythonAsync(data.code, { globals });
    postMessage({ type: "done", id: data.id });
  } catch (e) {
    const msg = tidy(e.message || e);
    postMessage({ type: "done", id: data.id, error: msg, noInput: /EOFError/.test(msg) });
  } finally {
    globals.destroy();
  }
};
