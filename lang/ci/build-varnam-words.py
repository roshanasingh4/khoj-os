#!/usr/bin/env python3
"""Word lists for GoVarnam phonetic typing (hi, mr, gu), built in CI from the Dakshina dataset (Google Research,
CC BY-SA 4.0): word frequencies from its native-script Wikipedia text, and pattern => word pairs from its
romanization lexicons (how people actually write these words in Latin letters), plus lang/ime/varnam/<lang>-patterns.txt
(English loanwords used at school, written for Khoj OS). Never NCERT text.

  build-varnam-words.py fetch DEST --url URL --size N --md5 HEX [--sha256 HEX] --langs hi,mr,gu
      Streams the Dakshina tar once, checks its size, md5 (published by Google Cloud Storage) and sha256 (pinned in
      ci-prebuild.sh; printed if not yet pinned), and keeps only the files the langs need. DEST/STAMP records the
      tar's sha256 and each kept file's sha256, so a cached DEST is reused only if it still matches.
  build-varnam-words.py build --lang hi --vst hi.vst --dakshina DEST --out hi.vst.learnings [--patterns FILE]
                              [--max-words N] [--min-count N] [--check pattern=word ...]
      Runs inside debian:trixie with libgovarnam1: creates the learnings database with libgovarnam itself, learns
      the frequency report (varnam_learn_from_file, weights scaled like the varnamproject packs), adds the pattern
      pairs, and checks that each --check word is among the first three suggestions (tests/varnam-top3.py).
"""
import argparse
import collections
import ctypes
import gzip
import hashlib
import math
import os
import re
import shutil
import sqlite3
import subprocess
import sys
import tarfile
import tempfile
import time
import unicodedata
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
TOP3 = os.path.join(HERE, "..", "tests", "varnam-top3.py")
# Unicode blocks of the scripts (letters and marks only; digits and dandas are left out by category).
BLOCKS = {"hi": (0x0900, 0x097F), "mr": (0x0900, 0x097F), "gu": (0x0A80, 0x0AFF)}
ZWNJ, ZWJ = "\u200c", "\u200d"
LEARNT_MIN_WEIGHT = 30  # govarnam VARNAM_LEARNT_WORD_MIN_WEIGHT: a trained word that is not in the report


def wiki_name(lang):
    return f"{lang}.wiki-filt.train.text.shuf.txt.gz"


def wanted(name, langs):
    parts = name.split("/")
    if len(parts) < 3 or parts[-3] not in langs:
        return False
    lang, folder, base = parts[-3], parts[-2], parts[-1]
    return (folder == "lexicons" and base.startswith(f"{lang}.translit.sampled.") and base.endswith(".tsv")) or (
        folder == "native_script_wikipedia" and base == wiki_name(lang))


class HashingReader:
    def __init__(self, f):
        self.f, self.md5, self.sha256, self.n = f, hashlib.md5(), hashlib.sha256(), 0

    def read(self, size=-1):
        b = self.f.read(size)
        self.md5.update(b)
        self.sha256.update(b)
        self.n += len(b)
        return b


def file_sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def stamp_ok(dest, sha256, md5):
    try:
        with open(os.path.join(dest, "STAMP"), encoding="utf-8") as f:
            lines = f.read().split("\n")
    except FileNotFoundError:
        return False
    head = lines[0].split()
    if len(head) != 2 or (sha256 and head[0] != sha256) or head[1] != md5:
        return False
    for line in lines[1:]:
        if line.strip():
            digest, name = line.split("  ", 1)
            p = os.path.join(dest, name)
            if not os.path.isfile(p) or file_sha256(p) != digest:
                return False
    return True


def fetch(a):
    langs = set(a.langs.split(","))
    if stamp_ok(a.dest, a.sha256, a.md5) and all(
            os.path.isfile(os.path.join(a.dest, lang, wiki_name(lang))) for lang in langs):
        print(f"dakshina: cached in {a.dest}")
        return 0
    for attempt in range(1, 4):
        tmp = a.dest + ".new"
        shutil.rmtree(tmp, ignore_errors=True)
        os.makedirs(tmp)
        kept = []
        try:
            req = urllib.request.Request(a.url, headers={"User-Agent": "khoj-os-ci"})
            with urllib.request.urlopen(req, timeout=60) as r:  # noqa: S310 - pinned URL, checked below
                hr = HashingReader(r)
                with tarfile.open(fileobj=hr, mode="r|") as tar:
                    for m in tar:
                        if m.isfile() and wanted(m.name, langs):
                            lang, base = m.name.split("/")[-3], m.name.split("/")[-1]
                            os.makedirs(os.path.join(tmp, lang), exist_ok=True)
                            with tar.extractfile(m) as src, open(os.path.join(tmp, lang, base), "wb") as out:
                                shutil.copyfileobj(src, out, 1 << 20)
                            kept.append(f"{lang}/{base}")
                while hr.read(1 << 20):  # the rest of the stream, for the checksums
                    pass
        except (OSError, tarfile.TarError) as e:
            print(f"dakshina: attempt {attempt} failed: {e}", file=sys.stderr)
            time.sleep(10 * attempt)
            continue
        md5, sha256 = hr.md5.hexdigest(), hr.sha256.hexdigest()
        print(f"dakshina: {hr.n} bytes, md5 {md5}, sha256 {sha256}")
        if hr.n != a.size or md5 != a.md5 or (a.sha256 and sha256 != a.sha256):
            shutil.rmtree(tmp, ignore_errors=True)
            sys.exit("dakshina: size or checksum does not match the pins in ci-prebuild.sh")
        if not a.sha256:
            print(f"dakshina: sha256 not pinned yet; pin DAKSHINA_SHA256={sha256}")
        with open(os.path.join(tmp, "STAMP"), "w", encoding="utf-8") as f:
            f.write(f"{sha256} {md5}\n")
            for name in sorted(kept):
                f.write(f"{file_sha256(os.path.join(tmp, name))}  {name}\n")
        shutil.rmtree(a.dest, ignore_errors=True)
        os.rename(tmp, a.dest)
        for name in sorted(kept):
            print(f"  {name}: {os.path.getsize(os.path.join(a.dest, name)) // 1024} KiB")
        return 0
    sys.exit("dakshina: download failed")


def sanitize(word):
    # As govarnam's sanitizeWord: no leading ZWJ/ZWNJ, no trailing ZWNJ (and no danda, which is not a letter here).
    return word.lstrip(ZWJ + ZWNJ).rstrip(ZWNJ)


def is_word(word, lang):
    lo, hi = BLOCKS[lang]
    if len(word) < 2 or unicodedata.category(word[0]) != "Lo" or not lo <= ord(word[0]) <= hi:
        return False
    for ch in word:
        if ch in (ZWJ, ZWNJ):
            continue
        if not lo <= ord(ch) <= hi or unicodedata.category(ch) not in ("Lo", "Mn", "Mc"):
            return False
    return True


_WORD_RE = {}


def words_of(line, lang):
    rx = _WORD_RE.get(lang)
    if rx is None:
        lo, hi = BLOCKS[lang]
        chars = "".join(chr(c) for c in range(lo, hi + 1) if unicodedata.category(chr(c)) in ("Lo", "Mn", "Mc"))
        rx = _WORD_RE[lang] = re.compile("[" + re.escape(chars) + ZWJ + ZWNJ + "]+")
    return rx.findall(line)


def frequency_report(lang, wiki, max_words, min_count, path):
    counts = collections.Counter()
    with gzip.open(wiki, "rt", encoding="utf-8", errors="replace") as f:
        for line in f:
            for w in words_of(line, lang):
                w = sanitize(w)
                if is_word(w, lang):
                    counts[w] += 1
    top = [(w, c) for w, c in counts.most_common(max_words) if c >= min_count]
    # Weights 15..255 on a log scale of the counts (the varnamproject packs use 15..255 too).
    cmax, cmin = math.log(top[0][1]), math.log(top[-1][1])
    with open(path, "w", encoding="utf-8") as f:
        for w, c in top:
            weight = 15 + round(240 * (math.log(c) - cmin) / max(cmax - cmin, 1e-9))
            f.write(f"{w} {weight}\n")
    print(f"{lang}: {len(counts)} distinct words in the Wikipedia text, {len(top)} kept (count >= {min_count})")
    return len(top)


def pattern_pairs(lang, dakshina, extra):
    pairs = set()
    ldir = os.path.join(dakshina, lang)
    for name in sorted(os.listdir(ldir)):
        if name.startswith(f"{lang}.translit.sampled.") and name.endswith(".tsv"):
            with open(os.path.join(ldir, name), encoding="utf-8") as f:
                for line in f:
                    fields = line.rstrip("\n").split("\t")
                    if len(fields) >= 2:
                        word, roman = sanitize(fields[0].strip()), fields[1].strip().lower()
                        if roman.isascii() and roman.isalpha() and is_word(word, lang):
                            pairs.add((roman, word))
    lexicon, pairs = sorted(pairs), set()
    for path in extra:
        with open(path, encoding="utf-8") as f:
            for line in f:
                line = line.split("#", 1)[0].split()
                if len(line) == 2:
                    if not is_word(line[1], lang):
                        sys.exit(f"{path}: {line[1]} is not a {lang} word")
                    pairs.add((line[0].lower(), line[1]))
    print(f"{lang}: {len(lexicon)} pattern pairs from the Dakshina lexicons, {len(pairs)} from {extra or 'no file'}")
    return lexicon, sorted(pairs)


# Pruning, in worker processes (spawned, not forked: libgovarnam is a Go library). A lexicon pair is kept only if the
# dictionary does not already give its word among the first three suggestions: GoVarnam lists the longest patterns
# first, so every pattern that is not needed crowds out shorter ones (with a pattern for "schools", "school" is
# pushed down).
_worker = None


def _worker_init(vst, db):
    global _worker
    sys.path.insert(0, os.path.dirname(TOP3))
    top3 = __import__("varnam-top3")
    copy = os.path.join(tempfile.mkdtemp(), os.path.basename(db))
    shutil.copy(db, copy)
    _worker = top3.Varnam(vst, copy)


def _needed(chunk):
    return [(p, w) for p, w in chunk if w not in _worker.suggestions(p)[:3]]


def prune(vst, db, pairs, lang):
    import multiprocessing
    start = time.monotonic()
    chunks = [pairs[i:i + 500] for i in range(0, len(pairs), 500)]
    ctx = multiprocessing.get_context("spawn")
    with ctx.Pool(os.cpu_count() or 2, initializer=_worker_init, initargs=(vst, db)) as pool:
        needed = [pair for part in pool.imap(_needed, chunks) for pair in part]
    print(f"{lang}: {len(needed)} of {len(pairs)} lexicon pairs needed (the others the dictionary already finds), "
          f"{time.monotonic() - start:.0f} s")
    return needed


def build(a):
    sys.path.insert(0, os.path.dirname(TOP3))
    top3 = __import__("varnam-top3")
    work = tempfile.mkdtemp()
    report = os.path.join(work, "report.txt")
    n = frequency_report(a.lang, os.path.join(a.dakshina, a.lang, wiki_name(a.lang)), a.max_words, a.min_count,
                         report)
    lexicon, hand = pattern_pairs(a.lang, a.dakshina, a.patterns)
    db = os.path.join(work, os.path.basename(a.out))

    # The database is created and the report learned by libgovarnam itself (its schema, migrations, weights).
    v = top3.Varnam(a.vst, db)

    # The status it returns points into Go memory: only its return code is used; the counts come from the database.
    status = ctypes.c_void_p()
    v.lib.varnam_learn_from_file.argtypes = [ctypes.c_int, ctypes.c_char_p, ctypes.POINTER(ctypes.c_void_p)]
    if v.lib.varnam_learn_from_file(v.handle.value, report.encode(), ctypes.byref(status)) != 0:
        err = v.lib.varnam_get_last_error(v.handle.value)
        sys.exit(f"{a.lang}: varnam_learn_from_file failed: {err.decode() if err else '?'}")
    v.close()

    # The pairs' words first (a word not in the report gets the learnt minimum weight, as varnam_train gives it), then
    # only the pattern pairs the dictionary needs, in one transaction each.
    con = sqlite3.connect(db)
    now = int(time.time())
    with con:
        con.executemany("INSERT OR IGNORE INTO words(word, weight, learned_on) VALUES (?, ?, ?)",
                        ((w, LEARNT_MIN_WEIGHT, now) for _, w in lexicon + hand))
    con.close()
    pairs = sorted(set(prune(a.vst, db, lexicon, a.lang)) | set(hand))
    con = sqlite3.connect(db)
    with con:
        con.executemany("INSERT OR IGNORE INTO patterns(pattern, word_id) SELECT ?, id FROM words WHERE word = ?",
                        pairs)
        seed = hashlib.sha256()
        for path in [report] + a.patterns:
            seed.update(open(path, "rb").read())
        for p, w in pairs:
            seed.update(f"{p} {w}\n".encode())
        con.execute("INSERT OR REPLACE INTO metadata(key, value) VALUES ('khoj_seed', ?)", (seed.hexdigest(),))
    learned = con.execute("SELECT count(*) FROM words WHERE weight != ?", (LEARNT_MIN_WEIGHT,)).fetchone()[0]
    words = con.execute("SELECT count(*) FROM words").fetchone()[0]
    patterns = con.execute("SELECT count(*) FROM patterns").fetchone()[0]
    con.execute("PRAGMA journal_mode=DELETE")
    con.execute("VACUUM")
    con.close()
    for suffix in ("-wal", "-shm"):
        if os.path.exists(db + suffix):
            os.remove(db + suffix)
    print(f"{a.lang}: {words} words ({learned} weighted from the report of {n}), {patterns} patterns, "
          f"{os.path.getsize(db) // 1024} KiB")

    ok = True
    if a.check or a.report:
        probe = os.path.join(work, "probe")
        os.makedirs(probe)
        shutil.copy(db, probe)
        ok = subprocess.run([sys.executable, TOP3, a.vst, os.path.join(probe, os.path.basename(db))] + a.check,
                            check=False).returncode == 0 if a.check else True
        if a.report:  # report only: printed, never fails the build
            subprocess.run([sys.executable, TOP3, a.vst, os.path.join(probe, os.path.basename(db))] + a.report,
                           check=False)
        # Why a word is missed: is the pair in the lexicon, and how many longer patterns share its start (GoVarnam
        # gives the fcitx5 limit of patterns, longest first)?
        con = sqlite3.connect(os.path.join(probe, os.path.basename(db)))
        for spec in a.check + a.report:
            pat, want = spec.split("=", 1)
            have = con.execute("SELECT count(*) FROM patterns p JOIN words w ON w.id = p.word_id "
                               "WHERE p.pattern = ? AND w.word = ?", (pat, want)).fetchone()[0]
            longer = con.execute("SELECT count(*) FROM patterns WHERE pattern LIKE ? AND pattern != ?",
                                 (pat + "%", pat)).fetchone()[0]
            weight = con.execute("SELECT weight FROM words WHERE word = ?", (want,)).fetchone()
            print(f"  {pat} -> {want}: pattern pair {'present' if have else 'absent'}, {longer} longer patterns "
                  f"start with '{pat}', word weight {weight[0] if weight else 'none'}")
        con.close()
    os.makedirs(os.path.dirname(os.path.abspath(a.out)), exist_ok=True)
    shutil.copy(db, a.out + ".part")
    os.replace(a.out + ".part", a.out)
    shutil.rmtree(work, ignore_errors=True)
    return 0 if ok else 1


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)
    f = sub.add_parser("fetch")
    f.add_argument("dest")
    f.add_argument("--url", required=True)
    f.add_argument("--size", type=int, required=True)
    f.add_argument("--md5", required=True)
    f.add_argument("--sha256", default="")
    f.add_argument("--langs", required=True)
    b = sub.add_parser("build")
    b.add_argument("--lang", required=True, choices=sorted(BLOCKS))
    b.add_argument("--vst", required=True)
    b.add_argument("--dakshina", required=True)
    b.add_argument("--out", required=True)
    b.add_argument("--patterns", action="append", default=[])
    b.add_argument("--max-words", type=int, default=60000)
    b.add_argument("--min-count", type=int, default=3)
    b.add_argument("--check", nargs="*", default=[])
    b.add_argument("--report", nargs="*", default=[])
    a = p.parse_args()
    return fetch(a) if a.cmd == "fetch" else build(a)


if __name__ == "__main__":
    sys.exit(main())
