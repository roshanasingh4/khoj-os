// Narration and sound cues.
//
// Narration uses khoj-tts, the read-aloud service on this computer (docs/contracts.md, "Read-aloud API"). The page
// is served by khoj-web, whose CSP allows only same-origin fetches, so it asks khoj-web's `/api/tts/*` proxy first
// and the service's own address second. If neither answers, the tour stays silent: every step also works from the
// pictures, the animation and the text, so nothing waits for speech. Text is never stored; answers are kept in
// memory only, for "Say it again".
//
// Sound cues are made with Web Audio (no files): a soft tick, a two-note chime for success, a low bump for "try
// again" and a short rising run for the badge.

const ENDPOINTS = ['/api/tts/v1/speak', 'http://127.0.0.1:8738/v1/speak'];
const VOICE_KEY = 'khoj.tour.voice';
const SOUND_KEY = 'khoj.tour.sound';
const RETRY_MS = 60_000;

let endpoint = null;        // index of the endpoint that worked
let deadUntil = 0;          // no endpoint answered: stay silent until then
let audio = null;
let seq = 0;
const cache = new Map();    // `${lang}\n${text}` -> object URL (most recent 40)
const listeners = new Set();
let status = 'idle';        // idle | loading | speaking | silent | off

let voiceDefault = true;  // lab computers start with the voice off (thirty computers talking at once is chaos)
export const voiceOn = () => { const v = localStorage.getItem(VOICE_KEY); return v ? v !== 'off' : voiceDefault; };
export function setVoiceDefault(on) { voiceDefault = !!on; setStatus(voiceOn() ? 'idle' : 'off'); }
export const soundOn = () => localStorage.getItem(SOUND_KEY) !== 'off';
export function setVoice(on) { localStorage.setItem(VOICE_KEY, on ? 'on' : 'off'); if (!on) stop(); setStatus(on ? 'idle' : 'off'); }
export function setSound(on) { localStorage.setItem(SOUND_KEY, on ? 'on' : 'off'); }
export function onVoice(fn) { listeners.add(fn); fn(status); return () => listeners.delete(fn); }

function setStatus(s) {
  status = s;
  document.documentElement.dataset.voice = s;
  for (const fn of listeners) fn(s);
}
setStatus(voiceOn() ? 'idle' : 'off');

export function stop() {
  seq++;
  if (audio) { audio.pause(); audio.removeAttribute('src'); audio = null; }
  if (status === 'speaking' || status === 'loading') setStatus('idle');
}

async function fetchSpeech(text, lang) {
  const order = endpoint == null ? ENDPOINTS.map((_, i) => i) : [endpoint, ...ENDPOINTS.map((_, i) => i).filter(i => i !== endpoint)];
  for (const i of order) {
    const ctl = new AbortController();
    const timer = setTimeout(() => ctl.abort(), 8000);
    try {
      const res = await fetch(ENDPOINTS[i], {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, signal: ctl.signal, credentials: 'omit',
        body: JSON.stringify({ text, lang, rate: 0.92 }),
      });
      if (res.status === 429) return null;                    // busy: skip this line, keep the endpoint
      if (!res.ok || !(res.headers.get('Content-Type') || '').startsWith('audio/')) continue;
      endpoint = i;
      return URL.createObjectURL(await res.blob());
    } catch (_) {
      // CSP refusal, connection refused or timeout: try the next address.
    } finally { clearTimeout(timer); }
  }
  endpoint = null;
  deadUntil = Date.now() + RETRY_MS;
  return undefined;
}

/** Speak `text` with the voice for `lang` (a code khoj-tts knows: 'en' | 'hi'). Resolves when speech ends, is replaced, or can't be played. */
export async function say(text, lang) {
  stop();
  if (!voiceOn() || !text) return;
  if (Date.now() < deadUntil) { setStatus('silent'); return; }
  const my = seq;
  const key = `${lang}\n${text}`;
  let url = cache.get(key);
  if (!url) {
    setStatus('loading');
    url = await fetchSpeech(text, lang);
    if (my !== seq) return;
    if (url === undefined) { setStatus('silent'); return; }
    if (url === null) { setStatus('idle'); return; }
    cache.set(key, url);
    if (cache.size > 40) { const [k, u] = cache.entries().next().value; URL.revokeObjectURL(u); cache.delete(k); }
  }
  if (my !== seq) return;
  audio = new Audio(url);
  setStatus('speaking');
  await new Promise(resolve => {
    audio.onended = audio.onerror = resolve;
    audio.play().catch(resolve);
  });
  if (my === seq) { audio = null; setStatus('idle'); }
}

/* ---------- Sound cues ---------- */
let ctx = null;
function ac() {
  if (!soundOn()) return null;
  try {
    ctx ??= new AudioContext();
    if (ctx.state === 'suspended') ctx.resume();
    return ctx;
  } catch (_) { return null; }
}
function tone(c, { f, t = 0, d = .18, type = 'sine', g = .14, to }) {
  const o = c.createOscillator(), v = c.createGain();
  const t0 = c.currentTime + t;
  o.type = type;
  o.frequency.setValueAtTime(f, t0);
  if (to) o.frequency.exponentialRampToValueAtTime(to, t0 + d);
  v.gain.setValueAtTime(0, t0);
  v.gain.linearRampToValueAtTime(g, t0 + .012);
  v.gain.exponentialRampToValueAtTime(.0001, t0 + d);
  o.connect(v).connect(c.destination);
  o.start(t0); o.stop(t0 + d + .02);
}
// Notes from a major pentatonic on D, so any two cues sound good together.
const N = { D5: 587.3, E5: 659.3, Fs5: 740, A5: 880, B5: 987.8, D6: 1174.7, E6: 1318.5 };
export const sfx = {
  tick() { const c = ac(); if (c) tone(c, { f: 1500, d: .05, type: 'triangle', g: .05 }); },
  pop() { const c = ac(); if (c) { tone(c, { f: N.A5, d: .12, g: .09 }); tone(c, { f: N.D6, t: .05, d: .14, g: .06 }); } },
  ok() { const c = ac(); if (c) { tone(c, { f: N.D5, d: .22 }); tone(c, { f: N.A5, t: .09, d: .32 }); } },
  step() { const c = ac(); if (c) { tone(c, { f: N.Fs5, d: .2 }); tone(c, { f: N.A5, t: .08, d: .2 }); tone(c, { f: N.D6, t: .16, d: .42, g: .12 }); } },
  no() { const c = ac(); if (c) tone(c, { f: 220, to: 160, d: .22, type: 'triangle', g: .12 }); },
  badge() {
    const c = ac(); if (!c) return;
    [N.D5, N.E5, N.Fs5, N.A5, N.B5, N.D6].forEach((f, i) => tone(c, { f, t: i * .085, d: .3, g: .1 }));
    tone(c, { f: N.D6, t: .55, d: .9, g: .12 }); tone(c, { f: N.A5, t: .55, d: .9, g: .08 });
  },
};
