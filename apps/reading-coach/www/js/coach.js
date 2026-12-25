// The coach on this computer (khoj-reading, 127.0.0.1:8749): it follows the reading word by word. Audio goes there
// in pieces over loopback and is dropped once heard.

async function call(path, { method = 'GET', body, type, timeout = 15000 } = {}) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const headers = {};
    if (body !== undefined) headers['Content-Type'] = type || 'application/json';
    const res = await fetch(path, {
      method, headers, signal: ctl.signal, cache: 'no-store',
      body: body === undefined ? undefined : (type ? body : JSON.stringify(body)),
    });
    if (res.status === 204) return null;
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { status: res.status, code: data.error });
    return data;
  } finally { clearTimeout(timer); }
}

export const status = () => call('api/v1/status', { timeout: 5000 });
export const progress = () => call('api/v1/progress');
export const eraseProgress = () => call('api/v1/progress', { method: 'DELETE' });

/** One reading of one page. onLive({ current, marks, heard }) after every piece the coach hears. */
export class Reading {
  static async start({ lang, level, text, onLive }) {
    const r = await call('api/v1/sessions', { method: 'POST', body: { lang, level, text }, timeout: 30000 });
    return new Reading(r, onLive);
  }

  constructor(r, onLive) {
    this.id = r.id;
    this.tokens = r.tokens;
    this.onLive = onLive;
    this.queue = [];
    this.busy = null;
    this.closed = false;
  }

  /** Queue a piece of audio (Int16Array). While a request is on its way, pieces wait and go together. */
  push(pcm) {
    if (this.closed) return;
    this.queue.push(pcm);
    if (!this.busy) this.busy = this.pump().finally(() => { this.busy = null; });
  }

  async pump() {
    while (this.queue.length && !this.closed) {
      let n = 0;
      const take = [];
      while (this.queue.length && n + this.queue[0].length <= 32000) { n += this.queue[0].length; take.push(this.queue.shift()); }
      if (!take.length) take.push(this.queue.shift().subarray(0, 32000));
      const all = new Int16Array(take.reduce((a, b) => a + b.length, 0));
      let o = 0;
      for (const t of take) { all.set(t, o); o += t.length; }
      try {
        const live = await call(`api/v1/sessions/${this.id}/audio`, { method: 'POST', body: all.buffer, type: 'application/octet-stream' });
        if (!this.closed) this.onLive?.(live);
      } catch (e) {
        if (e.status === 404 || e.status === 410 || e.status === 413) { this.closed = true; this.onLive?.({ error: e.code || 'ended' }); }
      }
    }
  }

  /** Finish: wait for the audio on its way, then get the marks and the numbers. save keeps the numbers for progress. */
  async end(save = true) {
    if (this.busy) await this.busy;
    this.closed = true;
    return call(`api/v1/sessions/${this.id}/end`, { method: 'POST', body: { save }, timeout: 30000 });
  }

  cancel() {
    this.closed = true;
    this.queue = [];
    call(`api/v1/sessions/${this.id}`, { method: 'DELETE' }).catch(() => {});
  }
}

/** Book passages from the NCERT books downloaded on this computer (khoj-web), never shipped with the OS. */
export async function bookShelf() {
  try {
    const m = await call('books/data/index/manifest.json', { timeout: 8000 });
    return Array.isArray(m) ? m : [];
  } catch { return []; }
}

export async function bookChapter(cls, file) {
  const entries = await call(`books/data/index/class${cls}.json`, { timeout: 30000 });
  return (Array.isArray(entries) ? entries : []).filter(e => e.file === file).sort((a, b) => a.pdf_page - b.pdf_page || a.id - b.id);
}
