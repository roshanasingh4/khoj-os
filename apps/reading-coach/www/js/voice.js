// The coach's voice: the reading layer's engines (apps/reader-mode), khoj-tts with Piper voices first, then eSpeak NG
// in WebAssembly (Hindi and English). Word times come from the engine, or are estimated from pauses in the audio.

let engines = null;
const ready = new Map();

async function load() {
  if (engines) return engines;
  try {
    const m = await import('/reader-mode/lib/tts.js');
    engines = [new m.LocalTTS(['api/tts']), new m.EspeakTTS(new URL('/reader-mode/espeak/espeak-worker.js', location.href))];
  } catch {
    engines = [];
  }
  return engines;
}

async function engineFor(lang) {
  if (ready.has(lang)) return ready.get(lang);
  const p = (async () => {
    for (const e of await load()) {
      if (e.name === 'espeak' && lang !== 'hi' && lang !== 'en') continue;
      try { if (await e.ready(lang)) return e; } catch { /* next */ }
    }
    return null;
  })();
  ready.set(lang, p);
  return p;
}

export async function canSpeak(lang) { return !!(await engineFor(lang)); }

let current = null;

/** Stop whatever the coach is saying. */
export function hush() {
  if (!current) return;
  const c = current;
  current = null;
  c.audio.pause();
  URL.revokeObjectURL(c.url);
  cancelAnimationFrame(c.raf);
  c.onEnd?.(true);
}

/**
 * Say text in lang. onMark(start, end) is called with UTF-16 offsets of the word being said, as it is said.
 * Resolves when the speech ends (true if it was stopped). Rejects if no voice can speak the language.
 */
export async function say(text, lang, { rate = 1, onMark, onStart } = {}) {
  hush();
  const e = await engineFor(lang);
  if (!e) throw Object.assign(new Error('no_voice'), { code: 'no_voice' });
  const r = await e.synth(text, { lang, unit: 'word', rate });
  return new Promise(resolve => {
    const audio = new Audio(r.url);
    audio.playbackRate = rate;
    const c = { audio, url: r.url, raf: 0, onEnd: stopped => resolve(!!stopped) };
    current = c;
    let k = -1;
    const tick = () => {
      const ms = audio.currentTime * 1000;
      while (k + 1 < r.marks.length && r.marks[k + 1].ms <= ms + 40) {
        k++;
        onMark?.(r.marks[k].start, r.marks[k].end);
      }
      c.raf = requestAnimationFrame(tick);
    };
    audio.onplay = () => { onStart?.(); c.raf = requestAnimationFrame(tick); };
    audio.onended = audio.onerror = () => {
      if (current !== c) return;
      current = null;
      cancelAnimationFrame(c.raf);
      URL.revokeObjectURL(r.url);
      resolve(false);
    };
    audio.play().catch(() => { current = null; resolve(true); });
  });
}
