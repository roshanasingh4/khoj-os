// eSpeak NG in a worker: the read-aloud fallback when the local TTS service is not running.
// espeak.mjs, espeak.wasm and espeak.data are built by apps/reader-mode/ci-prebuild.sh (eSpeak NG, GPL-3.0-or-later;
// see LICENSE.espeak-ng.txt next to them). Messages:
//   { cmd: 'init' }                                   -> { type: 'ready', sampleRate } or { type: 'error', error }
//   { cmd: 'synth', id, text, voice: 'hi'|'en', rate } -> { type: 'audio', id, samples: ArrayBuffer (Int16), sampleRate, events: [{ pos, ms }] }
let M = null, sampleRate = 0;

self.onmessage = async e => {
  const m = e.data;
  if (m.cmd === 'init') {
    try {
      const { default: factory } = await import('./espeak.mjs');
      M = await factory({ locateFile: f => new URL(f, import.meta.url).href });
      sampleRate = M._kh_init();
      if (sampleRate <= 0) throw new Error('espeak_Initialize failed');
      self.postMessage({ type: 'ready', sampleRate });
    } catch (err) {
      self.postMessage({ type: 'error', error: String(err && err.message || err) });
    }
    return;
  }
  if (m.cmd === 'synth') {
    try {
      if (M.ccall('kh_voice', 'number', ['string'], [m.voice]) !== 0) throw new Error('no voice ' + m.voice);
      M._kh_rate(m.rate | 0);
      const n = M.ccall('kh_synth', 'number', ['string'], [m.text]);
      if (n < 0) throw new Error('synth failed');
      const p = M._kh_samples() >> 1;
      const samples = M.HEAP16.slice(p, p + n);
      const ne = M._kh_nevents(), ep = M._kh_events() >> 2;
      const events = [];
      for (let i = 0; i < ne; i++) events.push({ pos: M.HEAP32[ep + i * 2], ms: M.HEAP32[ep + i * 2 + 1] });
      self.postMessage({ type: 'audio', id: m.id, samples: samples.buffer, sampleRate, events }, [samples.buffer]);
    } catch (err) {
      self.postMessage({ type: 'error', id: m.id, error: String(err && err.message || err) });
    }
  }
};
