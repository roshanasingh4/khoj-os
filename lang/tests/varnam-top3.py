#!/usr/bin/env python3
"""Checks GoVarnam's phonetic suggestions: each Latin word must give the expected word among the first three
suggestions, as Fcitx5 shows them: libgovarnam's varnam_transliterate (the library fcitx5-varnam uses), with
fcitx5-varnam's settings as Khoj OS sets them (lang/ime/fcitx5/conf/varnam.conf over fcitx5-varnam 0.0.2's defaults)
and its list as it is, duplicates included.

usage: varnam-top3.py <scheme.vst> <learnings file> <pattern=word>...
Prints the first five suggestions for each pattern; exits 1 if any expected word is not in the first three.
The learnings file is opened read-write by libgovarnam (it may add its WAL files); pass a copy to keep one intact.
"""
import ctypes
import ctypes.util
import glob
import os
import sys

VARNAM_SUCCESS = 0
# c-shared.h's keys, and fcitx5-varnam 0.0.2's options for them (varnam_engine.cpp) with their defaults.
OPTIONS = {"Strictly Follow Scheme": (107, 0), "Dictionary Suggestions Limit": (104, 4),
           "Pattern Dictionary Suggestions Limit": (105, 3), "Tokenizer Suggestions Limit": (106, 10)}
CONF = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "ime", "fcitx5", "conf", "varnam.conf")


def fcitx5_config(path=CONF):
    values = {key: default for key, default in OPTIONS.values()}
    with open(path, encoding="utf-8") as f:
        for line in f:
            name, _, value = line.partition("=")
            if name.strip() in OPTIONS:
                v = value.strip()
                values[OPTIONS[name.strip()][0]] = 1 if v == "True" else 0 if v == "False" else int(v)
    return values


class Suggestion(ctypes.Structure):
    _fields_ = [("Word", ctypes.c_char_p), ("Weight", ctypes.c_int), ("LearnedOn", ctypes.c_int)]


def library():
    name = ctypes.util.find_library("govarnam")
    if not name:
        found = sorted(glob.glob("/usr/lib/*/libgovarnam.so*") + glob.glob("/usr/lib/libgovarnam.so*"))
        if not found:
            sys.exit("libgovarnam not found")
        name = found[0]
    lib = ctypes.CDLL(name)
    lib.varnam_init.argtypes = [ctypes.c_char_p, ctypes.c_char_p, ctypes.POINTER(ctypes.c_int)]
    # The result is a varray, read with libgovarnam's own varray_length and varray_get (as fcitx5-varnam does).
    lib.varnam_transliterate.argtypes = [ctypes.c_int, ctypes.c_int, ctypes.c_char_p, ctypes.POINTER(ctypes.c_void_p)]
    lib.varray_length.argtypes = [ctypes.c_void_p]
    lib.varray_length.restype = ctypes.c_int
    lib.varray_get.argtypes = [ctypes.c_void_p, ctypes.c_int]
    lib.varray_get.restype = ctypes.c_void_p
    lib.varnam_get_last_error.argtypes = [ctypes.c_int]
    lib.varnam_get_last_error.restype = ctypes.c_char_p
    lib.varnam_close.argtypes = [ctypes.c_int]
    lib.varnam_config.argtypes = [ctypes.c_int, ctypes.c_int, ctypes.c_int]
    return lib


class Varnam:
    def __init__(self, vst, learnings):
        self.lib = library()
        self.handle = ctypes.c_int()
        if self.lib.varnam_init(vst.encode(), learnings.encode(), ctypes.byref(self.handle)) != VARNAM_SUCCESS:
            err = self.lib.varnam_get_last_error(self.handle.value)
            sys.exit(f"varnam_init {vst} {learnings}: {err.decode() if err else 'failed'}")
        for key, value in fcitx5_config().items():
            self.lib.varnam_config(self.handle.value, key, value)

    def suggestions(self, pattern):
        out = ctypes.c_void_p()
        rv = self.lib.varnam_transliterate(self.handle.value, 1, pattern.encode(), ctypes.byref(out))
        if rv != VARNAM_SUCCESS or not out.value:
            print(f"varnam_transliterate {pattern}: {rv}", file=sys.stderr)
            return []
        words = []
        for i in range(self.lib.varray_length(out)):
            ptr = self.lib.varray_get(out, i)
            if ptr:
                w = ctypes.cast(ptr, ctypes.POINTER(Suggestion)).contents.Word
                words.append(w.decode("utf-8") if w else "")
        return words

    def close(self):
        self.lib.varnam_close(self.handle.value)


def main():
    if len(sys.argv) < 4:
        sys.exit(__doc__)
    v = Varnam(sys.argv[1], sys.argv[2])
    ok = True
    for spec in sys.argv[3:]:
        pattern, want = spec.split("=", 1)
        sugs = v.suggestions(pattern)
        rank = sugs.index(want) + 1 if want in sugs else 0
        good = 0 < rank <= 3
        ok &= good
        print(f"{'PASS' if good else 'FAIL'} top3 {pattern} -> {want}: "
              f"{'#' + str(rank) if rank else 'missing'} of {' '.join(sugs[:5])}")
    v.close()
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
