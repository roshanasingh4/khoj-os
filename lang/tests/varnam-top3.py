#!/usr/bin/env python3
"""Checks GoVarnam's phonetic suggestions: each Latin word must give the expected word among the first three
suggestions, as Fcitx5 shows them: libgovarnam's varnam_transliterate (the library fcitx5-varnam uses), with
fcitx5-varnam 0.0.2's settings (dictionary 4, pattern dictionary 3, tokenizer 10, not strictly following the scheme)
and its list as it is, duplicates included.

usage: varnam-top3.py <scheme.vst> <learnings file> <pattern=word>...
Prints the first five suggestions for each pattern; exits 1 if any expected word is not in the first three.
The learnings file is opened read-write by libgovarnam (it may add its WAL files); pass a copy to keep one intact.
"""
import ctypes
import ctypes.util
import glob
import sys

VARNAM_SUCCESS = 0
# c-shared.h, and the values fcitx5-varnam 0.0.2 sets (varnam_engine.cpp, varnam_config.h defaults).
FCITX5_CONFIG = {107: 0, 104: 4, 105: 3, 106: 10}


class Varray(ctypes.Structure):
    _fields_ = [("memory", ctypes.POINTER(ctypes.c_void_p)), ("allocated", ctypes.c_size_t),
                ("used", ctypes.c_size_t), ("index", ctypes.c_int)]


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
    lib.varnam_transliterate.argtypes = [ctypes.c_int, ctypes.c_int, ctypes.c_char_p,
                                         ctypes.POINTER(ctypes.POINTER(Varray))]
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
        for key, value in FCITX5_CONFIG.items():
            self.lib.varnam_config(self.handle.value, key, value)

    def suggestions(self, pattern):
        out = ctypes.POINTER(Varray)()
        if self.lib.varnam_transliterate(self.handle.value, 1, pattern.encode(), ctypes.byref(out)) != VARNAM_SUCCESS:
            return []
        arr = out.contents
        words = []
        for i in range(arr.used):
            s = ctypes.cast(arr.memory[i], ctypes.POINTER(Suggestion)).contents
            words.append(s.Word.decode("utf-8"))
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
