#!/usr/bin/env python3
"""Release guards: what must never be in a public Khoj OS image (CI only; see release/README.md).

  sudo guard.py --scan MOUNT [--scan MOUNT ...] [--manifest books-manifest.json ...] [--allowlist FILE] [--report FILE]

Each --scan is a mounted partition of the image (the root partition with its OSTree deployment, the EFI partition).
Exits 1 if anything is found that the allowlist does not cover. Checks:
  ncert-text     the notice printed on every NCERT page, or an NCERT reprint line, in any file
  ncert-hash     a file whose sha256 is a known NCERT PDF or zip (books-manifest.json)
  ncert-file     NCERT book file names (e.g. fecu101.pdf, fecu1dd.zip) or a books search index
  restricted     content whose licence forbids redistribution (non-commercial voices)
  test-only      the integration test hooks (remote debugging, port forwards, test keys)
  private-path   a developer's home folder path in a Khoj OS file
  secret         private keys, access tokens, credential files, SSH host keys, passwords, a machine-id
Matches are reported by file and offset only; the matched text is never printed.
"""
import argparse
import fnmatch
import hashlib
import json
import os
import re
import stat
import sys

CHUNK = 8 << 20
OVERLAP = 512
# Pieces are joined so that this file does not match itself (ci/check-files.py and this guard).
NCERT_NOTICE = re.compile(rb"(?i)not\s+to\s+be\s+re" + rb"-?published")
NCERT_REPRINT = re.compile(rb"Reprint\s+20\d\d\s*[-\xe2\x80\x93]+\s*\d\d")
NCERT_NAME = re.compile(rb"(?i)\bNCERT\b|National\s+Council\s+of\s+Educational")
NCERT_FILE = re.compile(r"(?i)^[a-z]{4}\d{3}( \(\d+\))?\.pdf$|^[a-z]{4}\d(dd|ps|an|a1)\.zip$")
BOOKS_INDEX = re.compile(r"(^|/)books/(data/)?index/(manifest\.json|class\d+\.(json|emb))$")

# A whole PEM or armored key: the BEGIN line, optional headers (Proc-Type:, Version:), then key data. Programs that
# read keys (libgnutls, libssh, NetworkManager, the MIME database) contain the BEGIN text alone; that is not a key.
PRIVATE_KEY = re.compile(rb"-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED |PGP )?PRIVATE KEY" + rb"(?: BLOCK)?-----"
                         rb"\r?\n(?:[A-Za-z-]+: [^\r\n]*\r?\n)*(?:\r?\n)?[A-Za-z0-9+/=]{60,}")
TOKENS = [
    ("GitHub token", re.compile(rb"\bgh[pousr]_[A-Za-z0-9]{36}\b|\bgithub_pat_[A-Za-z0-9_]{60,}")),
    ("AWS key", re.compile(rb"\b(?:AKIA|ASIA)[0-9A-Z]{16}\b")),
    ("Slack token", re.compile(rb"\bxox[abprs]-[0-9A-Za-z-]{10,}")),
    ("Google API key", re.compile(rb"\bAIza[0-9A-Za-z_-]{35}\b")),
    ("Hugging Face token", re.compile(rb"\bhf_[A-Za-z]{34}\b")),
    ("API secret key", re.compile(rb"\bsk-(?:ant-|proj-|live_)[A-Za-z0-9_-]{24,}")),
]
SECRET_NAMES = re.compile(r"(?i)^(id_(rsa|dsa|ecdsa|ed25519)|\.env|\.netrc|\.git-credentials|\.pgpass|"
                          r"credentials(\.json)?|.*\.secret\.asc|secring\.gpg|private-keys-v1\.d|ci-key\.asc)$")
SSH_HOST_KEY = re.compile(r"(^|/)etc/ssh/ssh_host_[a-z0-9]+_key$")
MAC_HOME = re.compile(rb"/" + rb"Users/[A-Za-z0-9._-]+")
LINUX_HOME = re.compile(rb"(?<![\w.-])/home/([A-Za-z0-9._-]+)")
GENERIC_HOMES = {b"student", b"runner", b"user", b"username", b"khoj", b"build", b"builder", b"ubuntu", b"debian",
                 b"root", b"web_user"}  # web_user: Emscripten's virtual home folder, in every Emscripten build
# Not systemd-socket-proxyd by itself: Khoj services use it on loopback too (khoj-wiki-proxy). The test forwards are
# the khoj-test-* units (ci/integration/rootfs-hook), caught by name.
TEST_MARK = re.compile(rb"--remote-debugging-port|khoj-os-test")
RESTRICTED_NAMES = re.compile(r"(?i)hi_IN-(pratham|priyamvada)")
# Khoj OS's own files (paths in the deployment): private paths and test hooks are looked for here.
KHOJ_PATHS = re.compile(r"^(usr/(share|lib)/khoj-os|usr/bin/khoj|usr/sbin/khoj|usr/lib/systemd/(system|user)/khoj|"
                        r"usr/share/doc/khoj-os|usr/local/|usr/etc/khoj|etc/khoj|usr/lib/khoj)")
# Third-party files inside Khoj paths (licence texts copied from Debian and upstream, vendored libraries): their
# own authors' paths are not ours, so the private-path and test-marker checks skip them.
THIRD_PARTY_IN_KHOJ = re.compile(r"^usr/share/doc/khoj-os/LICENSES/|^usr/share/khoj-os/www/about/licences/|/vendor/|"
                                 r"/site-packages/|/dist-packages/|/python/piper")
TEXT_SCAN_MAX = 64 << 20


class Report:
    def __init__(self, allow):
        self.allow = allow
        self.found = []
        self.allowed = []

    def add(self, check, path, detail):
        item = (check, path, detail)
        if any(c == check and fnmatch.fnmatchcase(path, g) for c, g in self.allow):
            self.allowed.append(item)
        else:
            self.found.append(item)


def load_allowlist(path):
    rules = []
    if path and os.path.exists(path):
        with open(path, encoding="utf-8") as f:
            for n, line in enumerate(f, 1):
                line = line.split("#", 1)[0].strip()
                if not line:
                    continue
                parts = line.split(None, 1)
                if len(parts) != 2:
                    raise SystemExit(f"{path}:{n}: want '<check> <glob>'")
                if parts[0] in {"ncert-text", "ncert-hash", "ncert-file"}:
                    raise SystemExit(f"{path}:{n}: NCERT checks cannot be allowlisted")
                rules.append((parts[0], parts[1].strip()))
    return rules


def known_hashes(paths):
    hashes, sizes = {}, set()
    for p in paths:
        try:
            with open(p, encoding="utf-8") as f:
                m = json.load(f)
        except (OSError, ValueError):
            continue
        for b in m.get("books", []):
            for f in b.get("files", []) + ([b["zip"]] if isinstance(b.get("zip"), dict) else []):
                h = (f.get("sha256") or "").lower()
                if len(h) == 64:
                    hashes[h] = f.get("name", "?")
                    if f.get("size"):
                        sizes.add(int(f["size"]))
    return hashes, sizes


def walk(top, first=None):
    """Regular files under top (first the folder `first`), each inode once."""
    seen = set()
    roots = [first, top] if first else [top]
    for r in roots:
        for dirpath, dirnames, filenames in os.walk(r):
            dirnames.sort()
            for name in sorted(filenames):
                p = os.path.join(dirpath, name)
                try:
                    st = os.lstat(p)
                except OSError:
                    continue
                if not stat.S_ISREG(st.st_mode) or (st.st_dev, st.st_ino) in seen:
                    continue
                seen.add((st.st_dev, st.st_ino))
                yield p, st
            for d in dirnames:
                if d == ".git" or (d.endswith(".git") and os.path.isfile(os.path.join(dirpath, d, "HEAD"))):
                    yield os.path.join(dirpath, d), None


def scan_file(p, size):
    """Yields (kind, offset) for content matches in one pass over the file."""
    is_text = None
    window = b""
    off = 0
    with open(p, "rb") as f:
        while True:
            chunk = f.read(CHUNK)
            if not chunk:
                break
            if is_text is None:
                is_text = b"\0" not in chunk[:8192]
            buf = window + chunk
            base = off - len(window)
            for m in NCERT_NOTICE.finditer(buf):
                yield "ncert-notice", base + m.start(), is_text
            for m in NCERT_REPRINT.finditer(buf):
                lo, hi = max(0, m.start() - 65536), m.end() + 65536
                if NCERT_NAME.search(buf, lo, hi):
                    yield "ncert-reprint", base + m.start(), is_text
            for m in PRIVATE_KEY.finditer(buf):
                yield "private-key", base + m.start(), is_text
            if size <= TEXT_SCAN_MAX:
                for label, rx in TOKENS:
                    for m in rx.finditer(buf):
                        yield "token:" + label, base + m.start(), is_text
            yield "_buf", buf, is_text
            off += len(chunk)
            window = buf[-OVERLAP:]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--scan", action="append", required=True)
    ap.add_argument("--manifest", action="append", default=[])
    ap.add_argument("--allowlist")
    ap.add_argument("--report")
    a = ap.parse_args()
    rep = Report(load_allowlist(a.allowlist))
    manifests = list(a.manifest)
    deployments = []
    for top in a.scan:
        d = os.path.join(top, "ostree", "deploy", "khoj", "deploy")
        if os.path.isdir(d):
            deployments += [os.path.join(d, x) for x in sorted(os.listdir(d)) if x.endswith(".0")]
    for dep in deployments:
        m = os.path.join(dep, "usr", "share", "khoj-os", "books", "books-manifest.json")
        if os.path.exists(m):
            manifests.append(m)
    hashes, sizes = known_hashes(manifests)
    print(f"guard: {len(hashes)} known NCERT file hashes from {len(manifests)} manifest(s); "
          f"deployments: {', '.join(os.path.basename(d) for d in deployments) or 'none'}", file=sys.stderr)
    if not deployments:
        rep.add("structure", "-", "no OSTree deployment found in the image")

    files = 0
    total = 0
    for top in a.scan:
        first = deployments[0] if deployments and deployments[0].startswith(top + os.sep) else None
        for p, st in walk(top, first):
            rel_top = os.path.relpath(p, top)
            rel = rel_top
            for dep in deployments:
                if p.startswith(dep + os.sep):
                    rel = os.path.relpath(p, dep)
            name = os.path.basename(p)
            if st is None:
                rep.add("private-path", rel, "a git repository folder is in the image")
                continue
            files += 1
            total += st.st_size
            # Names.
            if NCERT_FILE.match(name):
                rep.add("ncert-file", rel, "NCERT book file name")
            if BOOKS_INDEX.search(rel) and "demo" not in rel:
                rep.add("ncert-file", rel, "a books search index (made from NCERT books)")
            if RESTRICTED_NAMES.search(name):
                rep.add("restricted", rel, "non-commercial Piper voice (CC BY-NC-SA)")
            if SECRET_NAMES.match(name):
                rep.add("secret", rel, "credential or private key file name")
            if SSH_HOST_KEY.search(rel):
                rep.add("secret", rel, "SSH host key baked into the image (every computer would share it)")
            if rel.startswith("usr/lib/khoj-os-test/") or "/zz-integration-test/" in "/" + rel or \
                    name.startswith("khoj-test-"):
                rep.add("test-only", rel, "integration test hook file")
            if rel in ("usr/etc/machine-id", "etc/machine-id") and st.st_size > 1:
                rep.add("secret", rel, "machine-id is set (every computer would share it)")
            if rel in ("usr/etc/shadow", "etc/shadow"):
                try:
                    with open(p, encoding="utf-8", errors="replace") as f:
                        for line in f:
                            parts = line.split(":")
                            if len(parts) > 1 and parts[1].startswith("$"):
                                rep.add("secret", rel, f"account '{parts[0]}' has a password in the image")
                except OSError as e:
                    rep.add("secret", rel, f"cannot read: {e}")
            # Known NCERT files by hash.
            if hashes and (st.st_size in sizes or name.lower().endswith((".pdf", ".zip"))):
                h = hashlib.sha256()
                with open(p, "rb") as f:
                    for b in iter(lambda: f.read(CHUNK), b""):
                        h.update(b)
                if h.hexdigest() in hashes:
                    rep.add("ncert-hash", rel, f"same sha256 as NCERT file {hashes[h.hexdigest()]}")
            # Contents.
            khoj = bool(KHOJ_PATHS.match(rel)) and not THIRD_PARTY_IN_KHOJ.search(rel)
            try:
                for kind, val, is_text in scan_file(p, st.st_size):
                    if kind == "_buf":
                        if khoj:
                            if MAC_HOME.search(val):
                                rep.add("private-path", rel, "a macOS home folder path")
                            for m in LINUX_HOME.finditer(val):
                                if m[1] not in GENERIC_HOMES:
                                    rep.add("private-path", rel, "a personal /home path")
                                    break
                            if is_text and TEST_MARK.search(val):
                                rep.add("test-only", rel, "remote debugging, port forward or test marker")
                        continue
                    if kind in ("ncert-notice", "ncert-reprint"):
                        rep.add("ncert-text", rel, f"NCERT page text at byte {val}")
                    elif kind == "private-key":
                        rep.add("secret", rel, f"private key at byte {val}")
                    elif kind.startswith("token:") and (is_text or khoj):
                        rep.add("secret", rel, f"{kind[6:]} at byte {val}")
            except OSError as e:
                rep.add("structure", rel, f"cannot read: {e}")

    # One line per file and check.
    def dedupe(items):
        out, seen = [], set()
        for c, p, d in items:
            if (c, p) not in seen:
                seen.add((c, p))
                out.append((c, p, d))
        return out

    found, allowed = dedupe(rep.found), dedupe(rep.allowed)
    lines = [f"### Release guards: {'FAILED' if found else 'passed'}", "",
             f"Scanned {files} files ({total / 1e9:.2f} GB) in {', '.join(a.scan)}; "
             f"{len(hashes)} known NCERT file hashes.", ""]
    if found:
        lines += ["| Check | File | What |", "|---|---|---|"] + [f"| {c} | `{p}` | {d} |" for c, p, d in found] + [""]
    if allowed:
        lines += [f"{len(allowed)} allowlisted match(es) (release/guard-allowlist.txt):", ""]
        lines += [f"- {c}: `{p}`" for c, p, _ in allowed[:200]] + [""]
    text = "\n".join(lines)
    print(text)
    if a.report:
        with open(a.report, "w", encoding="utf-8") as f:
            f.write(text + "\n")
    for c, p, d in found:
        print(f"::error title=release guard ({c})::{p}: {d}")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
