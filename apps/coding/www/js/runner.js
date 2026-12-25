// Starts the Python worker and runs code in it. Stop ends the worker and starts a fresh one.
export class PythonRunner {
  constructor({ onState, onOutput }) {
    this.onState = onState;
    this.onOutput = onOutput;
    this.nextId = 1;
    this.pending = null;
    this.start();
  }

  start() {
    this.ready = false;
    this.onState("loading");
    this.worker = new Worker(new URL("./py-worker.js", import.meta.url), { type: "module" });
    this.worker.onmessage = ({ data }) => {
      if (data.type === "ready") { this.ready = true; this.onState("ready"); }
      else if (data.type === "failed") { this.onState("failed", data.error); }
      else if (data.type === "out") { this.onOutput(data.text, data.stream); }
      else if (data.type === "done" && this.pending && this.pending.id === data.id) {
        const p = this.pending;
        this.pending = null;
        p.resolve(data);
      }
    };
    this.worker.onerror = (e) => this.onState("failed", e.message);
  }

  run(code) {
    if (!this.ready || this.pending) return Promise.resolve(null);
    const id = this.nextId++;
    return new Promise((resolve) => {
      this.pending = { id, resolve };
      this.worker.postMessage({ type: "run", id, code });
    });
  }

  stop() {
    this.worker.terminate();
    if (this.pending) { this.pending.resolve({ stopped: true }); this.pending = null; }
    this.start();
  }
}

// Output panel shared by both apps: caps the number of lines so a runaway loop cannot fill memory.
export class OutputPanel {
  constructor(pre, statusEl, t) {
    this.pre = pre;
    this.statusEl = statusEl;
    this.t = t;
    this.text = "";
    this.lines = 0;
  }
  clear() { this.pre.textContent = ""; this.text = ""; this.lines = 0; }
  status(key) { this.statusEl.textContent = this.t(key); this.statusEl.dataset.state = key; }
  write(text, cls) {
    if (this.lines > 2000) return;
    this.lines += (text.match(/\n/g) || []).length;
    if (!cls) this.text += text;
    const span = document.createElement("span");
    if (cls) span.className = cls;
    span.textContent = this.lines > 2000 ? text + "…\n" : text;
    this.pre.append(span);
    this.pre.scrollTop = this.pre.scrollHeight;
  }
}

// Runs code and reports the result in the panel. Returns the printed text, or null if the run failed.
export async function runInto(runner, panel, code) {
  panel.clear();
  panel.status("running");
  const res = await runner.run(code);
  if (!res) return null;
  if (res.stopped) { panel.status("stopped"); return null; }
  if (res.error) {
    panel.write(res.error + "\n", "k-err");
    if (res.noInput) panel.write(panel.t("noInput") + "\n", "k-hint");
    panel.status("finished");
    return null;
  }
  if (!panel.text) panel.write(panel.t("noOutput") + "\n", "k-hint");
  panel.status("finished");
  return panel.text;
}
