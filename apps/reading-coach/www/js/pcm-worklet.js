// Collects microphone audio into pieces of a quarter of a second (the AudioContext runs at 16 kHz) and posts each
// piece, with its loudness, to the page. Nothing is kept here.
class KhojPCM extends AudioWorkletProcessor {
  constructor(opts) {
    super();
    this.size = opts?.processorOptions?.frame || 4000;
    this.buf = new Float32Array(this.size);
    this.n = 0;
    this.on = true;
    this.port.onmessage = e => { if (e.data === 'stop') this.on = false; };
  }

  process(inputs) {
    const ch = inputs[0]?.[0];
    if (!this.on) return false;
    if (!ch) return true;
    let i = 0;
    while (i < ch.length) {
      const take = Math.min(ch.length - i, this.size - this.n);
      this.buf.set(ch.subarray(i, i + take), this.n);
      this.n += take;
      i += take;
      if (this.n === this.size) {
        let sum = 0;
        for (let k = 0; k < this.size; k++) sum += this.buf[k] * this.buf[k];
        const out = this.buf;
        this.port.postMessage({ pcm: out, rms: Math.sqrt(sum / this.size) }, [out.buffer]);
        this.buf = new Float32Array(this.size);
        this.n = 0;
      }
    }
    return true;
  }
}

registerProcessor('khoj-pcm', KhojPCM);
