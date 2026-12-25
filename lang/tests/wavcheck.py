"""Checks that a file is a 16-bit mono WAV with speech-like audio: a sane length and not silent.

usage: python3 wavcheck.py <file.wav> <min seconds> <max seconds>
"""
import array
import math
import sys
import wave


def main():
    path, lo, hi = sys.argv[1], float(sys.argv[2]), float(sys.argv[3])
    with wave.open(path, "rb") as w:
        rate, width, channels, frames = w.getframerate(), w.getsampwidth(), w.getnchannels(), w.getnframes()
        samples = array.array("h", w.readframes(frames))
    seconds = frames / rate
    rms = math.sqrt(sum(s * s for s in samples) / max(1, len(samples)))
    voiced = sum(1 for i in range(0, len(samples), 220) if abs(samples[i]) > 500) / max(1, len(samples) // 220)
    print(f"{path}: {rate} Hz, {width * 8} bit, {channels} ch, {seconds:.2f} s, rms {rms:.0f}, voiced {voiced:.0%}")
    ok = width == 2 and channels == 1 and rate >= 16000 and lo <= seconds <= hi and rms > 300 and voiced > 0.2
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
