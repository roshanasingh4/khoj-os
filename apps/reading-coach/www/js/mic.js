// The microphone, at 16 kHz mono, in quarter-second pieces of 16-bit PCM. The pieces go to the coach on this
// computer and are dropped there. Only if the child turns on "Hear myself", a copy is kept in this page's memory so
// it can be played back; it is thrown away when the page changes or closes, and never saved.

export const RATE = 16000;

export class Mic {
  constructor() { this.ctx = null; this.stream = null; this.node = null; this.kept = null; this.muted = false; }

  static supported() { return !!(navigator.mediaDevices?.getUserMedia && window.AudioWorkletNode); }

  /** Start listening. onPiece(Int16Array) gets each piece; onLevel(0..1) the loudness, for the listening ring. */
  async start({ onPiece, onLevel, keep = false }) {
    this.stream = await navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, echoCancellation: true, noiseSuppression: false, autoGainControl: true }, // noise suppression smears the words the recogniser needs
    });
    this.ctx = new AudioContext({ sampleRate: RATE, latencyHint: 'interactive' });
    await this.ctx.audioWorklet.addModule(new URL('./pcm-worklet.js', import.meta.url));
    const src = this.ctx.createMediaStreamSource(this.stream);
    this.node = new AudioWorkletNode(this.ctx, 'khoj-pcm', { processorOptions: { frame: RATE / 4 } });
    const sink = this.ctx.createGain();
    sink.gain.value = 0; // the worklet must be pulled; nothing is played
    src.connect(this.node).connect(sink).connect(this.ctx.destination);
    this.kept = keep ? [] : null;
    this.node.port.onmessage = e => {
      const { pcm, rms } = e.data;
      onLevel?.(Math.min(1, rms * 6));
      if (this.muted) return; // while the coach itself is speaking
      const out = new Int16Array(pcm.length);
      for (let i = 0; i < pcm.length; i++) {
        const s = Math.max(-1, Math.min(1, pcm[i]));
        out[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
      }
      this.kept?.push(out);
      onPiece(out);
    };
    if (this.ctx.state === 'suspended') await this.ctx.resume();
  }

  async stop() {
    this.node?.port.postMessage('stop');
    this.stream?.getTracks().forEach(t => t.stop());
    try { await this.ctx?.close(); } catch { /* already closed */ }
    this.ctx = this.stream = this.node = null;
  }

  /** The kept recording as a WAV blob URL, or null. The caller revokes it. */
  recording() {
    if (!this.kept?.length) return null;
    const n = this.kept.reduce((a, b) => a + b.length, 0);
    const buf = new ArrayBuffer(44 + n * 2), v = new DataView(buf);
    const str = (o, s) => { for (let i = 0; i < s.length; i++) v.setUint8(o + i, s.charCodeAt(i)); };
    str(0, 'RIFF'); v.setUint32(4, 36 + n * 2, true); str(8, 'WAVE'); str(12, 'fmt ');
    v.setUint32(16, 16, true); v.setUint16(20, 1, true); v.setUint16(22, 1, true);
    v.setUint32(24, RATE, true); v.setUint32(28, RATE * 2, true); v.setUint16(32, 2, true); v.setUint16(34, 16, true);
    str(36, 'data'); v.setUint32(40, n * 2, true);
    let o = 0;
    const pcm = new Int16Array(buf, 44);
    for (const k of this.kept) { pcm.set(k, o); o += k.length; }
    return URL.createObjectURL(new Blob([buf], { type: 'audio/wav' }));
  }

  /** Forget the kept recording. */
  forget() { this.kept = null; }
}
