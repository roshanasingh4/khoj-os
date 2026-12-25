#!/usr/bin/env python3
"""Recognition accuracy of the reading coach, on readings synthesised with Piper (CI only).

For pages of the app's own content it makes readings a child might give:
  fluent   every word, at a normal pace
  skip     two words left out
  sub      two words replaced by other words
  slow     word by word with pauses (a beginning reader), one word left out and one replaced, a little room noise
and checks the coach's marks: every left-out or replaced word must be flagged (skipped or "practise"), and the
words read right must not be. It also runs the same audio through whisper.cpp (if given) and aligns its transcript
the same way, for comparison.

  python3 accuracy.py --bin bin/khoj-reading --models .work/eval --content content --voices voices \
      --lang hi --voice hi_IN-rohan-medium --out out/ [--whisper whisper-cli --whisper-model ggml-base.bin]

Writes out/<lang>/*.wav, out/results-<lang>.jsonl and prints a Markdown summary. Exit 1 if a gate fails.
"""
import argparse
import json
import os
import random
import subprocess
import sys
import tempfile
import time
import wave

import numpy as np

LEVEL_PAGES = [("sentences", 3), ("paragraph", 3), ("story", 4), ("words", 1)]


def _piper():
    try:
        import piper as m  # piper-tts 1.3 and later
    except ImportError:
        import piper_tts as m
    return m


def piper_voice(voices, vid):
    onnx = os.path.join(voices, vid + ".onnx")
    return _piper().PiperVoice.load(onnx, config_path=onnx + ".json")


def synth_pcm(voice, text, length_scale=1.0):
    """Float32 samples at the voice's rate (as khoj-tts makes them)."""
    import io

    buf = io.BytesIO()
    with wave.open(buf, "wb") as w:
        voice.synthesize_wav(text, w, syn_config=_piper().SynthesisConfig(length_scale=length_scale, sentence_silence=0.3))
    buf.seek(0)
    with wave.open(buf, "rb") as w:
        rate = w.getframerate()
        pcm = np.frombuffer(w.readframes(w.getnframes()), "<i2").astype(np.float32) / 32768
    return pcm, rate


def to16k(samples, rate):
    if rate == 16000:
        return samples
    n = int(round(len(samples) * 16000 / rate))
    x = np.linspace(0, len(samples) - 1, n)
    return np.interp(x, np.arange(len(samples)), samples).astype(np.float32)


def write_wav(path, samples):
    pcm = (np.clip(samples, -1, 1) * 32767).astype("<i2")
    with wave.open(path, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(16000)
        w.writeframes(pcm.tobytes())
    return len(pcm) / 16000


def run_eval(binp, models, lang, level, text, wav=None, hyp=None):
    with tempfile.NamedTemporaryFile("w", suffix=".txt", delete=False, encoding="utf-8") as f:
        f.write(text)
        tf = f.name
    cmd = [binp, "eval", "-models", models, "-lang", lang, "-level", level, "-text-file", tf]
    if wav:
        cmd += ["-wav", wav]
    if hyp is not None:
        cmd += ["-hyp", hyp]
    try:
        out = subprocess.run(cmd, check=True, capture_output=True, text=True, timeout=600).stdout
    finally:
        os.unlink(tf)
    return json.loads(out)


def pages_for(content, lang):
    idx = json.load(open(os.path.join(content, "index.json"), encoding="utf-8"))["languages"].get(lang, {})
    out = []
    for level, n in LEVEL_PAGES:
        got = 0
        for item_id in idx.get(level, []):
            item = json.load(open(os.path.join(content, lang, item_id + ".json"), encoding="utf-8"))
            for pi, page in enumerate(item["pages"]):
                words = page["text"].split()
                if level != "words" and len(words) < 6:
                    continue
                out.append({"id": f"{item_id}/{pi + 1}", "level": level, "text": page["text"]})
                got += 1
                break
            if got >= n:
                break
    return out


def word_pool(content, lang, avoid):
    pool = set()
    for root, _, files in os.walk(os.path.join(content, lang)):
        for fn in files:
            item = json.load(open(os.path.join(root, fn), encoding="utf-8"))
            for p in item["pages"]:
                for w in p["text"].split():
                    k = "".join(ch for ch in w if ch.isalnum() or ord(ch) > 0x900).lower()
                    if len(k) >= 3 and k not in avoid:
                        pool.add(k)
    return sorted(pool)


def plan(tokens, oov, rnd, n_skip, n_sub, pool):
    """Pick word positions to leave out and to replace: not the first or last, not unknown to the model, not next to
    the same word, and apart from each other."""
    if n_skip + n_sub == 0:
        return list(tokens), {}
    keys = [t.lower().strip(".,!?;:\"'()“”‘’।") for t in tokens]
    oovs = set(o.lower() for o in oov)
    ok = [i for i in range(1, len(tokens) - 1)
          if keys[i] and keys[i] not in oovs and keys[i - 1] != keys[i] != keys[i + 1] and keys.count(keys[i]) == 1]
    rnd.shuffle(ok)
    picked = []
    for i in ok:
        if all(abs(i - j) > 1 for j in picked):
            picked.append(i)
        if len(picked) == n_skip + n_sub:
            break
    skips, subs = sorted(picked[:n_skip]), sorted(picked[n_skip:n_skip + n_sub])
    spoken, edits = [], {}
    for i, t in enumerate(tokens):
        if i in skips:
            edits[i] = "skip"
            continue
        if i in subs:
            w = rnd.choice([p for p in pool if p not in keys]) if pool else "banana"
            edits[i] = "sub:" + w
            spoken.append(w)
            continue
        spoken.append(t)
    return spoken, edits


def score(marks, edits):
    r = {"n_edits": 0, "flagged": 0, "exact": 0, "others": 0, "false": 0}
    for i, m in enumerate(marks):
        e = edits.get(i)
        if e:
            r["n_edits"] += 1
            if m in "sm":
                r["flagged"] += 1
            if (e == "skip" and m == "s") or (e.startswith("sub") and m == "m"):
                r["exact"] += 1
        elif m != "u":
            r["others"] += 1
            if m in "sm":
                r["false"] += 1
    return r


def whisper_hyp(wbin, wmodel, lang, wav):
    t0 = time.monotonic()
    # whisper.cpp can print a token that splits a Devanagari letter's UTF-8 bytes: replace what does not decode
    # (it only makes that word wrong) rather than fail the run.
    out = subprocess.run([wbin, "-m", wmodel, "-f", wav, "-l", lang, "-t", "2", "-nt", "-np"],
                         capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=900)
    return " ".join(out.stdout.split()), time.monotonic() - t0


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--bin", required=True)
    ap.add_argument("--models", required=True, help="folder of <model name>/<lang>/ layouts (.work/eval)")
    ap.add_argument("--content", required=True)
    ap.add_argument("--voices", required=True)
    ap.add_argument("--lang", required=True)
    ap.add_argument("--voice", action="append", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--whisper")
    ap.add_argument("--whisper-model", action="append", default=[])
    ap.add_argument("--gate-model", default="", help="model that must pass the gates (the one the image ships)")
    ap.add_argument("--report-voice", action="append", default=[],
                    help="voice measured and shown but left out of the gates (a stand-in accent, not a real reader)")
    ap.add_argument("--perf", action="store_true", help="also time one long reading on CPUs 0 and 1, idle and with one busy")
    ap.add_argument("--min-detect", type=float, default=0.8)
    ap.add_argument("--max-false", type=float, default=0.08)
    a = ap.parse_args()

    lang = a.lang
    os.makedirs(os.path.join(a.out, lang), exist_ok=True)
    models = sorted(d for d in os.listdir(a.models) if os.path.isfile(os.path.join(a.models, d, lang, "model.json")))
    if not models:
        print(f"no model for {lang}", file=sys.stderr)
        return 1
    pages = pages_for(a.content, lang)
    rnd = random.Random(f"khoj-reading-{lang}")
    silence = os.path.join(a.out, lang, "silence.wav")
    write_wav(silence, np.zeros(8000, np.float32))
    rows = []
    fluent = []
    for vid in a.voice:
        voice = piper_voice(a.voices, vid)
        for page in pages:
            base = run_eval(a.bin, os.path.join(a.models, models[0]), lang, page["level"], page["text"], wav=silence)
            tokens, oov = base["tokens"], base.get("oov") or []
            keys = set(t.lower() for t in tokens)
            pool = word_pool(a.content, lang, keys)
            variants = [("fluent", 0, 0), ("skip", 2, 0), ("sub", 0, 2), ("slow", 1, 1)]
            if len(tokens) < 8:
                variants = [("fluent", 0, 0), ("skip", 1, 0), ("sub", 0, 1), ("slow", 1, 1)]
            for kind, ns, nb in variants:
                spoken, edits = plan(tokens, oov, rnd, ns, nb, pool)
                name = f"{page['id'].replace('/', '-')}-{vid}-{kind}"
                wav = os.path.join(a.out, lang, name + ".wav")
                if kind == "slow":
                    parts = []
                    rate = 22050
                    for w in spoken:
                        s, rate = synth_pcm(voice, w, 1.15)
                        parts.append(s)
                        parts.append(np.zeros(int(rate * rnd.uniform(0.35, 0.8)), np.float32))
                    samples = to16k(np.concatenate(parts), rate)
                    noise = np.random.default_rng(len(rows)).normal(0, 1, len(samples)).astype(np.float32)
                    samples = samples + noise * (np.sqrt(np.mean(samples ** 2)) / (10 ** (25 / 20)))
                else:
                    s, rate = synth_pcm(voice, " ".join(spoken), rnd.choice([0.95, 1.0, 1.1]))
                    samples = to16k(s, rate)
                secs = write_wav(wav, np.concatenate([np.zeros(4000, np.float32), samples, np.zeros(8000, np.float32)]))
                if kind == "fluent" and vid == a.voice[0] and page["level"] != "words":
                    fluent.append((page, samples))
                for m in models:
                    r = run_eval(a.bin, os.path.join(a.models, m), lang, page["level"], page["text"], wav=wav)
                    sc = score(r["marks"], {int(k): v for k, v in edits.items()})
                    rows.append({"lang": lang, "engine": "vosk", "model": m, "voice": vid, "page": page["id"],
                                 "level": page["level"], "kind": kind, "edits": edits, "marks": r["marks"],
                                 "tokens": tokens, "heard": r["heard"], "audio_seconds": secs, "rtf": r["rtf"],
                                 "cpu_rtf": r["cpu_rtf"], "rss": r["max_rss_mib"], "load": r["load_seconds"],
                                 "chunk_p95": r["chunk_ms_p95"], "lag": r["lag_seconds"], "wcpm": r["summary"]["wcpm"],
                                 **sc})
                for wm in a.whisper_model if a.whisper else []:
                    hyp, wall = whisper_hyp(a.whisper, wm, lang, wav)
                    r = run_eval(a.bin, os.path.join(a.models, models[0]), lang, page["level"], page["text"], hyp=hyp)
                    sc = score(r["marks"], {int(k): v for k, v in edits.items()})
                    rows.append({"lang": lang, "engine": "whisper.cpp", "model": os.path.basename(wm), "voice": vid,
                                 "page": page["id"], "level": page["level"], "kind": kind, "edits": edits,
                                 "marks": r["marks"], "tokens": tokens, "heard": hyp, "audio_seconds": secs,
                                 "rtf": wall / secs, "cpu_rtf": None, "rss": None, **sc})
    with open(os.path.join(a.out, f"results-{lang}.jsonl"), "w", encoding="utf-8") as f:
        for r in rows:
            f.write(json.dumps(r, ensure_ascii=False) + "\n")

    # Summary
    print(f"### {lang}: {len(pages)} pages x {len(a.voice)} voice(s) x 4 readings\n")
    print("| Engine | Model | Reading | Cases | Changed words flagged | Right kind | Right words flagged by mistake | RTF (median) | Peak RSS MiB |")
    print("|---|---|---|---|---|---|---|---|---|")
    failed = []
    groups = {}
    for r in rows:
        groups.setdefault((r["engine"], r["model"]), []).append(r)
    voices = sorted({r["voice"] for r in rows})
    for (eng, m), rs in groups.items():
        kinds = ["fluent", "skip", "sub", "slow", "all"] + ([f"all, {v}" for v in voices] if len(voices) > 1 else [])
        if a.report_voice:
            kinds.append("gated")
        for kind in kinds:
            if kind.startswith("all, "):
                sel = [r for r in rs if r["voice"] == kind[5:]]
            elif kind == "gated":
                sel = [r for r in rs if r["voice"] not in a.report_voice]
            else:
                sel = [r for r in rs if kind == "all" or r["kind"] == kind]
            e = sum(r["n_edits"] for r in sel)
            fl = sum(r["flagged"] for r in sel)
            ex = sum(r["exact"] for r in sel)
            ot = sum(r["others"] for r in sel)
            fa = sum(r["false"] for r in sel)
            rtf = sorted(r["rtf"] for r in sel)[len(sel) // 2] if sel else 0
            rss = max((r["rss"] or 0) for r in sel) if sel else 0
            det = fl / e if e else None
            far = fa / ot if ot else 0
            print(f"| {eng} | {m} | {kind} | {len(sel)} | {f'{fl}/{e} ({det:.0%})' if e else '-'} | "
                  f"{f'{ex}/{e}' if e else '-'} | {fa}/{ot} ({far:.1%}) | {rtf:.3f} | {rss:.0f} |")
            if kind == ("gated" if a.report_voice else "all") and eng == "vosk" and a.gate_model and m == a.gate_model:
                if det is not None and det < a.min_detect:
                    failed.append(f"{m}: {det:.0%} of changed words flagged (gate {a.min_detect:.0%})")
                if far > a.max_false:
                    failed.append(f"{m}: {far:.1%} of right words flagged (gate {a.max_false:.0%})")
    print()
    misses = [r for r in rows if r["engine"] == "vosk" and (r["flagged"] < r["n_edits"] or r["false"])][:12]
    if misses:
        print("<details><summary>Cases with a miss or a false flag</summary>\n")
        for r in misses:
            ed = ", ".join(f"{r['tokens'][int(i)]}={v}" for i, v in r["edits"].items())
            print(f"- `{r['model']}` {r['page']} {r['kind']} ({r['voice']}): edits [{ed}] marks `{r['marks']}` heard: {r['heard'][:160]}")
        print("\n</details>\n")
    if a.perf and fluent:
        perf(a, lang, models, fluent)
    for f_ in failed:
        print(f"::error::{lang}: {f_}", file=sys.stderr)
    return 1 if failed else 0


def perf(a, lang, models, fluent):
    """One long reading (the pages read one after another), on two CPUs as on a 2-core school PC: as fast as it goes,
    then at the speed of speech while idle and while another program keeps one of the two CPUs busy (the browser)."""
    text = "\n".join(p["text"] for p, _ in fluent)
    gap = np.zeros(8000, np.float32)
    samples = np.concatenate([x for _, s in fluent for x in (s, gap)])
    wav = os.path.join(a.out, lang, "long.wav")
    secs = write_wav(wav, samples)
    pin = ["taskset", "-c", "0,1"]
    print(f"#### {lang}: speed on 2 CPUs (one reading of {secs:.0f} s, {len(text.split())} words)\n")
    print("| Model | Run | Load s | RTF | CPU s per audio s | Piece ms p95 / max | Behind the voice, s | Peak RSS MiB | Words marked read |")
    print("|---|---|---|---|---|---|---|---|---|")
    for m in models:
        for run in ("fast", "speech pace, idle", "speech pace, 1 CPU busy"):
            burner = None
            if "busy" in run:
                burner = subprocess.Popen(["taskset", "-c", "0", "sh", "-c", "while :; do :; done"])
            try:
                cmd = pin + [a.bin, "eval", "-models", os.path.join(a.models, m), "-lang", lang, "-level", "story",
                             "-text", text, "-wav", wav] + ([] if run == "fast" else ["-realtime"])
                r = json.loads(subprocess.run(cmd, check=True, capture_output=True, text=True, timeout=1800).stdout)
            finally:
                if burner:
                    burner.kill()
            right = sum(ch in "cu" for ch in r["marks"]) / max(1, len(r["marks"]))
            print(f"| {m} | {run} | {r['load_seconds']:.2f} | {r['rtf']:.3f} | {r['cpu_rtf']:.3f} | "
                  f"{r['chunk_ms_p95']:.0f} / {r['chunk_ms_max']:.0f} | {r['lag_seconds']:.2f} | {r['max_rss_mib']:.0f} | {right:.0%} |")
            with open(os.path.join(a.out, f"perf-{lang}.jsonl"), "a", encoding="utf-8") as f:
                f.write(json.dumps({"lang": lang, "model": m, "run": run, "audio_seconds": secs, **{k: r[k] for k in (
                    "load_seconds", "rtf", "cpu_rtf", "chunk_ms_p95", "chunk_ms_max", "lag_seconds", "max_rss_mib")},
                    "right": right}) + "\n")
    print()


if __name__ == "__main__":
    sys.exit(main())
