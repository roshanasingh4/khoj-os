// Speech engines for read-aloud. Each turns a chunk of text into audio plus timing marks.
//   1. LocalTTS: khoj-tts, the Piper read-aloud service owned by lang/ (docs/contracts.md, "Indian languages"), through
//      khoj-web's same-origin proxy /api/tts/ or directly at http://127.0.0.1:8738/.
//   2. EspeakTTS: eSpeak NG compiled to WebAssembly, in a worker, on this page. Offline, small, robotic but clear.
//   3. WebSpeechTTS: the browser's speechSynthesis (speech-dispatcher on Linux), used only when both are missing.
// Marks are { type: 'word'|'syllable', start, end, ms }: UTF-16 offsets into the chunk text and the time in the audio.

import { words, codePointToIndex } from './segment.js';
import { estimateMarks, parseWav } from './align.js';

async function fetchJSON(url, opts = {}, timeout = 4000) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const res = await fetch(url, { ...opts, signal: ctl.signal, cache: 'no-store' });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { status: res.status, code: data.error });
    return data;
  } finally { clearTimeout(timer); }
}

function b64ToBlob(b64, mime) {
  const bin = atob(b64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new Blob([bytes], { type: mime });
}

/** 16-bit mono PCM to a WAV blob. */
export function wavBlob(samples, sampleRate) {
  const n = samples.length, buf = new ArrayBuffer(44 + n * 2), v = new DataView(buf);
  const str = (o, s) => { for (let i = 0; i < s.length; i++) v.setUint8(o + i, s.charCodeAt(i)); };
  str(0, 'RIFF'); v.setUint32(4, 36 + n * 2, true); str(8, 'WAVE'); str(12, 'fmt ');
  v.setUint32(16, 16, true); v.setUint16(20, 1, true); v.setUint16(22, 1, true);
  v.setUint32(24, sampleRate, true); v.setUint32(28, sampleRate * 2, true); v.setUint16(32, 2, true); v.setUint16(34, 16, true);
  str(36, 'data'); v.setUint32(40, n * 2, true);
  new Int16Array(buf, 44).set(samples);
  return new Blob([buf], { type: 'audio/wav' });
}

/** Keep marks inside the text and in time order. */
function cleanMarks(marks, text) {
  return (marks || [])
    .filter(m => Number.isFinite(m.start) && Number.isFinite(m.end) && Number.isFinite(m.ms))
    .map(m => ({ type: m.type === 'syllable' ? 'syllable' : 'word', start: Math.max(0, m.start | 0), end: Math.min(text.length, m.end | 0), ms: Math.max(0, m.ms) }))
    .filter(m => m.end > m.start)
    .sort((a, b) => a.ms - b.ms || a.start - b.start);
}

export class LocalTTS {
  constructor(bases = ['/api/tts', 'http://127.0.0.1:8738']) { this.bases = bases; this.base = null; this.name = 'local'; this.marks = []; }

  async ready(lang) {
    if (this.base) return this.langs?.includes(lang) ?? true;
    for (const b of this.bases) {
      try {
        const st = await fetchJSON(`${b}/v1/status`, {}, 1500);
        const langs = st.languages || (st.voices || []).map(v => v.lang);
        this.base = b;
        this.langs = langs.length ? langs : null;
        this.marks = Array.isArray(st.marks) ? st.marks : [];   // proposed in docs/contracts.md; v1 has none
        this.maxText = st.max_text || 5000;
        return !this.langs || this.langs.includes(lang);
      } catch { /* try the next address */ }
    }
    return false;
  }

  async synth(text, { lang, unit }) {
    const body = { text, lang };
    if (this.marks.includes('word')) body.marks = unit === 'syllable' && this.marks.includes('syllable') ? 'syllable' : 'word';
    const ctl = new AbortController();
    const timer = setTimeout(() => ctl.abort(), 60000);
    let res;
    try {
      res = await fetch(`${this.base}/v1/speak`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), signal: ctl.signal, cache: 'no-store' });
    } finally { clearTimeout(timer); }
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw Object.assign(new Error(err.error || res.statusText), { status: res.status, code: err.error });
    }
    const type = res.headers.get('Content-Type') || '';
    // While a language's Piper voice is not installed yet, khoj-tts reads with eSpeak NG and says how the download is going.
    const betterVoice = res.headers.get('X-Khoj-Better-Voice-State') || null;
    if (type.includes('json')) {
      const d = await res.json();
      return { url: URL.createObjectURL(b64ToBlob(d.audio, d.mime || 'audio/wav')), marks: cleanMarks(d.marks, text), durationMs: d.duration_ms || null, betterVoice };
    }
    // Plain audio (khoj-tts v1): estimate the word times from the pauses in the audio.
    const buf = await res.arrayBuffer();
    let pcm = parseWav(buf);
    if (!pcm && typeof OfflineAudioContext !== 'undefined') {
      const ab = await new OfflineAudioContext(1, 1, 22050).decodeAudioData(buf.slice(0));
      pcm = { samples: ab.getChannelData(0), sampleRate: ab.sampleRate };
    }
    const durationMs = pcm ? Math.round(pcm.samples.length / pcm.sampleRate * 1000) : (+res.headers.get('X-Khoj-Audio-Seconds') * 1000 || null);
    const marks = pcm ? estimateMarks(text, pcm.samples, pcm.sampleRate) : [];
    return { url: URL.createObjectURL(new Blob([buf], { type: type || 'audio/wav' })), marks: cleanMarks(marks, text), durationMs, estimated: true, betterVoice };
  }
}

export class EspeakTTS {
  constructor(workerUrl = new URL('../espeak/espeak-worker.js', import.meta.url)) { this.workerUrl = workerUrl; this.name = 'espeak'; this.worker = null; this.seq = 0; this.wait = new Map(); }

  ready() {
    if (this.readyP) return this.readyP;
    this.readyP = new Promise(resolve => {
      let w;
      try { w = new Worker(this.workerUrl, { type: 'module' }); } catch { resolve(false); return; }
      const timer = setTimeout(() => { w.terminate(); resolve(false); }, 20000);
      w.onmessage = e => {
        const m = e.data;
        if (m.type === 'ready') { clearTimeout(timer); this.worker = w; resolve(true); return; }
        if (m.type === 'error' && m.id == null) { clearTimeout(timer); w.terminate(); resolve(false); return; }
        const p = this.wait.get(m.id);
        if (!p) return;
        this.wait.delete(m.id);
        if (m.type === 'error') p.reject(new Error(m.error)); else p.resolve(m);
      };
      w.onerror = () => { clearTimeout(timer); resolve(false); };
      w.postMessage({ cmd: 'init' });
    });
    return this.readyP;
  }

  async synth(text, { lang }) {
    const id = ++this.seq;
    const r = await new Promise((resolve, reject) => {
      this.wait.set(id, { resolve, reject });
      this.worker.postMessage({ cmd: 'synth', id, text, voice: lang === 'hi' ? 'hi' : 'en', rate: lang === 'hi' ? 150 : 165 });
    });
    const samples = new Int16Array(r.samples);
    // eSpeak NG reports each word by its position in code points (counted from 1) and its time in the audio.
    const ws = words(text);
    const marks = [];
    for (const ev of r.events) {
      const at = codePointToIndex(text, Math.max(0, ev.pos - 1));
      const w = ws.find(x => at >= x.start && at < x.end) || ws.find(x => x.start >= at);
      if (w && !marks.some(m => m.start === w.start)) marks.push({ type: 'word', start: w.start, end: w.end, ms: ev.ms });
    }
    return { url: URL.createObjectURL(wavBlob(samples, r.sampleRate)), marks: cleanMarks(marks, text), durationMs: Math.round(samples.length / r.sampleRate * 1000) };
  }
}

/** speechSynthesis: no audio file, so marks arrive live through onMark. */
export class WebSpeechTTS {
  constructor() { this.name = 'webspeech'; this.live = true; }
  async ready(lang) {
    if (typeof speechSynthesis === 'undefined') return false;
    let vs = speechSynthesis.getVoices();
    if (!vs.length) {
      await new Promise(r => { speechSynthesis.addEventListener('voiceschanged', r, { once: true }); setTimeout(r, 1500); });
      vs = speechSynthesis.getVoices();
    }
    this.voices = vs;
    return vs.some(v => v.lang?.toLowerCase().startsWith(lang));
  }
  speak(text, { lang, rate, onMark, onEnd, onError }) {
    const u = new SpeechSynthesisUtterance(text);
    u.lang = lang === 'hi' ? 'hi-IN' : 'en-IN';
    u.voice = this.voices.find(v => v.lang?.toLowerCase().startsWith(lang)) || null;
    u.rate = rate;
    const ws = words(text);
    u.onboundary = e => {
      if (e.name && e.name !== 'word') return;
      const w = ws.find(x => e.charIndex >= x.start && e.charIndex < x.end) || ws.find(x => x.start >= e.charIndex);
      if (w) onMark({ type: 'word', start: w.start, end: w.end, ms: e.elapsedTime });
    };
    u.onend = () => onEnd();
    u.onerror = e => (e.error === 'interrupted' || e.error === 'canceled' ? onEnd(true) : onError(new Error(e.error)));
    speechSynthesis.speak(u);
    return { pause: () => speechSynthesis.pause(), resume: () => speechSynthesis.resume(), cancel: () => speechSynthesis.cancel() };
  }
}

/** The engines in the order they are tried. */
export function defaultEngines(opts = {}) {
  return [new LocalTTS(opts.ttsBases), new EspeakTTS(opts.espeakWorker), new WebSpeechTTS()];
}
