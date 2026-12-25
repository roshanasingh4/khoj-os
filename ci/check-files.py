#!/usr/bin/env python3
"""Large files, documents and book data that must not be in the public repo (see ci/README.md).

Checks every tracked file, and with --range every file added by those commits (so a file added and
deleted again in one push is still caught). Exits 1 on any finding.

Checks:
  file-size   any file over 5 MiB
  file-type   documents, e-books, archives, databases, model weights, disk images, compiled binaries
  book-data   NCERT content: book files, extracted book text, files named after NCERT that are not code
"""
import argparse
import fnmatch
import os
import re
import subprocess
import sys

ROOT = subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                      check=True).stdout.strip()
ALLOWLIST_FILE = os.path.join(ROOT, "ci", "privacy-allowlist.txt")
MAX_BYTES = 5 * 1024 * 1024
MAX_DATA_TEXT_BYTES = 1024 * 1024

FORBIDDEN_EXT = {
    # documents and e-books
    "pdf", "epub", "mobi", "azw", "azw3", "kfx", "djvu", "djv", "fb2", "cbz", "cbr", "xps", "oxps", "chm", "ps",
    "doc", "docx", "odt", "ppt", "pptx", "odp", "rtf",
    # offline content packs, archives, databases
    "zim", "zip", "7z", "rar", "tar", "gz", "tgz", "bz2", "xz", "zst", "lz4",
    "sqlite", "sqlite3", "db",
    # model weights and disk images (built or downloaded in CI, never committed)
    "gguf", "ggml", "safetensors", "onnx", "pt", "pth", "ckpt", "bin", "img", "iso", "qcow2", "vmdk", "deb",
}
MAGIC = [
    (b"%PDF-", "PDF document"),
    (b"PK\x03\x04", "ZIP archive (or EPUB/Office file)"),
    (b"\x7fELF", "compiled ELF binary"),
    (b"SQLite format 3\x00", "SQLite database"),
    (b"GGUF", "GGUF model file"),
    (b"\x1f\x8b", "gzip archive"),
    (b"\xfd7zXZ\x00", "xz archive"),
    (b"(\xb5/\xfd", "zstd archive"),
    (b"7z\xbc\xaf\x27\x1c", "7z archive"),
    (b"Rar!", "RAR archive"),
    (b"ZIM\x04", "ZIM archive"),
]
# Text extracted from NCERT books carries this footer on every page.
BOOK_TEXT = re.compile(rb"(?i)not\s+to\s+be\s+re-?published")
DATA_TEXT_EXT = {"txt", "json", "jsonl", "ndjson", "csv", "tsv", "xml"}
CODE_EXT = {"go", "sh", "py", "js", "mjs", "ts", "css", "html", "md", "yml", "yaml", "toml", "service", "conf",
            "svg", "mod", "sum"}


def load_allowlist():
    rules = []
    if os.path.exists(ALLOWLIST_FILE):
        with open(ALLOWLIST_FILE, encoding="utf-8") as f:
            for line in f:
                parts = line.split("#", 1)[0].split(None, 1)
                if len(parts) == 2 and parts[0] in {"file-size", "file-type", "book-data"}:
                    rules.append((parts[0], parts[1].strip()))
    return rules


ALLOW = load_allowlist()


def allowed(check, path):
    return any(c == check and fnmatch.fnmatchcase(path, g) for c, g in ALLOW)


def check_blob(path, size, head, read_all):
    """Yield (check, reason). head = first bytes, read_all() = whole content (called only when needed)."""
    name = os.path.basename(path).lower()
    ext = name.rsplit(".", 1)[1] if "." in name else ""
    if size > MAX_BYTES:
        yield "file-size", f"{size / 1048576:.1f} MiB (limit 5 MiB)"
    if ext in FORBIDDEN_EXT:
        yield "file-type", f".{ext} files are not allowed"
    else:
        for magic, what in MAGIC:
            if head.startswith(magic):
                yield "file-type", what
                break
    if "ncert" in path.lower() and ext not in CODE_EXT:
        yield "book-data", "file named after NCERT that is not code or docs"
    if size <= MAX_BYTES and b"\0" not in head[:8192]:
        if BOOK_TEXT.search(read_all()):
            yield "book-data", "contains NCERT book text"
        if ext in DATA_TEXT_EXT and size > MAX_DATA_TEXT_BYTES:
            yield "book-data", f"{size / 1048576:.1f} MiB text data file (limit 1 MiB)"


def git(*args, inp=None):
    return subprocess.run(["git", *args], cwd=ROOT, capture_output=True, check=True, input=inp).stdout


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--range")
    args = ap.parse_args()
    findings = 0

    def report(where, path, check, reason):
        nonlocal findings
        if allowed(check, path):
            print(f"allowlisted: {where}: {check}: {reason}")
            return
        findings += 1
        print(f"::error file={path},title=check-files {check}::{reason}")
        print(f"{where}: {check}: {reason}")

    for path in filter(None, git("ls-files", "-z").decode("utf-8", "surrogateescape").split("\0")):
        full = os.path.join(ROOT, path)
        if os.path.islink(full) or not os.path.isfile(full):
            continue
        size = os.path.getsize(full)
        with open(full, "rb") as f:
            head = f.read(8192)

        def read_all(full=full):
            with open(full, "rb") as f:
                return f.read()
        for check, reason in check_blob(path, size, head, read_all):
            report(path, path, check, reason)

    if args.range:
        # Every blob added by the commits in the range, with the path it was added at.
        out = git("log", "--format=", "--raw", "--no-renames", "--diff-filter=AM", "-z", args.range)
        fields = [f.strip("\n") for f in out.decode("utf-8", "surrogateescape").split("\0")]
        seen = set()
        for i, meta in enumerate(fields[:-1]):
            if not meta.startswith(":"):
                continue
            parts, path = meta.split(), fields[i + 1]
            blob = parts[3]
            if (blob, path) in seen or parts[1] == "160000":  # 160000 = submodule
                continue
            seen.add((blob, path))
            size = int(git("cat-file", "-s", blob).decode())
            if size <= MAX_BYTES:
                data = git("cat-file", "blob", blob)
            else:
                with subprocess.Popen(["git", "cat-file", "blob", blob], cwd=ROOT, stdout=subprocess.PIPE) as p:
                    data = p.stdout.read(8192)
                    p.kill()
            for check, reason in check_blob(path, size, data[:8192], lambda data=data: data):
                report(f"history {blob[:10]} {path}", path, check, reason)

    if findings:
        print(f"\ncheck-files: {findings} finding(s). See ci/README.md.")
        return 1
    print("check-files: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main())
