#!/usr/bin/env python3
"""Privacy scan for the public Khoj OS repo (runs in GitHub Actions, see ci/README.md).

Scans every tracked file (content and path), every line added by the commits in --range, and the
messages and identities of those commits. Exits 1 if anything is found.

Checks: local-path, email, phone, ai-credit, denylist, identity.
Secrets are left to gitleaks (.gitleaks.toml).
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
INLINE_ALLOW = "privacy-scan: allow"
MAX_SCAN_BYTES = 5 * 1024 * 1024  # bigger files fail ci/check-files.py anyway

# Patterns are split into pieces so that this file does not match itself.
MAC_HOME = re.compile("/" + "Users" + r"/[^/\s\"'`)]+")
WIN_HOME = re.compile(r"(?i)\b[a-z]:(?:\\\\|\\|/)+" + "users" + r"(?:\\\\|\\|/)+[^\\/\s\"'`]+")
LINUX_HOME = re.compile(r"(?<![\w.-])/" + "home" + r"/([A-Za-z0-9._-]+)")
# Account names that are not people: the OS student account, CI runners, documentation placeholders.
GENERIC_HOMES = {"student", "runner", "user", "username", "khoj", "build", "builder", "ubuntu", "debian"}

EMAIL = re.compile(r"(?<![\w.%+-])[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}(?![\w-])")
NOREPLY_DOMAIN = "users.noreply" + ".github.com"
ALLOWED_ADDRESSES = {"noreply@" + "github.com", "git@" + "github.com"}
PLACEHOLDER_DOMAINS = {"example.com", "example.org", "example.net"}
PLACEHOLDER_TLDS = {"example", "invalid", "test", "localhost"}
# systemd template units (getty@tty1.service) and similar look like addresses but are not.
UNIT_SUFFIXES = {"service", "socket", "target", "timer", "mount", "automount", "path", "slice", "scope",
                 "device", "swap"}

PHONE_ALWAYS = [
    # Indian mobile numbers with the country code
    re.compile(r"(?<![\w+])(?:\+91|0091)[\s.-]?[6-9]\d{4}[\s.-]?\d{5}(?!\w)"),
    # other international numbers: plus sign, country code, then 2 to 4 groups of digits
    re.compile(r"(?<![\w+])\+[1-9]\d{0,2}[\s.-]?\(?\d{1,4}\)?(?:[\s.-]\d{2,5}){2,4}(?![\w.-])"),
    # North American style: area code in brackets, then 3 and 4 digits
    re.compile(r"(?<![\w(])\(\d{3}\)\s?\d{3}-\d{4}(?!\w)"),
]
# A bare 10-digit mobile number is only reported on a line that talks about phones, to keep false positives low.
# Same for 5 + 5 digits with a space or dash, the usual way Indian mobile numbers are written.
PHONE_BARE = re.compile(r"(?<![\w.+-])[6-9]\d{4}[ -]?\d{5}(?![\w.-])")
PHONE_CONTEXT = re.compile(r"(?i)phone|mobile|\bmob\b|\btel\b|whats\s?app|contact|\bcall\b|\bsms\b|"
                           "\u092b\u093c\u094b\u0928|\u092b\u094b\u0928|\u092e\u094b\u092c\u093e\u0907\u0932")

# The owner does not allow AI credit lines. These two are never allowlisted.
AI_CREDIT = re.compile("(?i)" + "cla" + "ude|co-" + "authored-" + "by")


def load_allowlist():
    rules = []
    if not os.path.exists(ALLOWLIST_FILE):
        return rules
    with open(ALLOWLIST_FILE, encoding="utf-8") as f:
        for n, line in enumerate(f, 1):
            line = line.split("#", 1)[0].strip()
            if not line:
                continue
            parts = line.split(None, 1)
            if len(parts) != 2 or parts[0] not in {"local-path", "email", "phone", "denylist"}:
                print(f"ci/privacy-allowlist.txt:{n}: bad entry {line!r} (want '<check> <glob>')")
                sys.exit(2)
            rules.append((parts[0], parts[1].strip()))
    return rules


ALLOW = load_allowlist()


def allowed(check, path):
    return any(c == check and fnmatch.fnmatchcase(path, g) for c, g in ALLOW)


def email_ok(addr):
    addr = addr.lower()
    domain = addr.rsplit("@", 1)[1]
    if addr in ALLOWED_ADDRESSES or domain == NOREPLY_DOMAIN:
        return True
    if domain in PLACEHOLDER_DOMAINS or any(domain.endswith("." + d) for d in PLACEHOLDER_DOMAINS):
        return True
    tld = domain.rsplit(".", 1)[-1]
    return tld in PLACEHOLDER_TLDS or tld in UNIT_SUFFIXES


def mask(s):
    """Show enough to find the line, not enough to republish the data in the public log."""
    if "@" in s:
        local, domain = s.split("@", 1)
        return local[:1] + "***@" + domain
    digits = re.sub(r"\D", "", s)
    if len(digits) >= 7 and not s.startswith("/"):
        return s[:3] + "***" + s[-2:]
    return s


def denylist():
    raw = os.environ.get("PRIVACY_DENYLIST", "")
    terms = [t.strip() for t in raw.splitlines() if t.strip()]
    return [re.compile(re.escape(t), re.IGNORECASE) for t in terms]


DENY = denylist()


def scan_text(text, path):
    """Yield (check, match) for one line or one block of text."""
    m = AI_CREDIT.search(text)
    if m:
        yield "ai-credit", m.group(0)
    for rx in DENY:
        if rx.search(text) and not allowed("denylist", path):
            yield "denylist", "<redacted term>"
    if INLINE_ALLOW in text:
        return
    if not allowed("local-path", path):
        for rx in (MAC_HOME, WIN_HOME):
            for m in rx.finditer(text):
                yield "local-path", m.group(0)
        for m in LINUX_HOME.finditer(text):
            if m.group(1) not in GENERIC_HOMES:
                yield "local-path", m.group(0)
    if not allowed("email", path):
        for m in EMAIL.finditer(text):
            if not email_ok(m.group(0)):
                yield "email", m.group(0)
    if not allowed("phone", path):
        for rx in PHONE_ALWAYS:
            for m in rx.finditer(text):
                yield "phone", m.group(0)
        if PHONE_CONTEXT.search(text):
            for m in PHONE_BARE.finditer(text):
                yield "phone", m.group(0)


class Report:
    def __init__(self):
        self.count = 0

    def add(self, where, line, check, match, path=None):
        self.count += 1
        shown = match if check in ("ai-credit", "local-path") else mask(match)
        msg = f"{check}: {shown!r} in {where}"
        if path and line:
            print(f"::error file={path},line={line},title=privacy-scan {check}::{msg}")
        print(f"{where}{':' + str(line) if line else ''}: {check}: {shown}")


def git(*args):
    return subprocess.run(["git", *args], cwd=ROOT, capture_output=True, check=True).stdout


def scan_tracked(report):
    files = git("ls-files", "-z").decode("utf-8", "surrogateescape").split("\0")
    for path in filter(None, files):
        for check, match in scan_text(path, path):
            report.add(f"file name {path}", None, check, match)
        full = os.path.join(ROOT, path)
        if os.path.islink(full) or not os.path.isfile(full) or os.path.getsize(full) > MAX_SCAN_BYTES:
            continue
        with open(full, "rb") as f:
            data = f.read()
        if b"\0" in data[:8192]:
            continue  # binary; ci/check-files.py decides whether it may be committed at all
        text = data.decode("utf-8", "replace")
        for n, line in enumerate(text.splitlines(), 1):
            for check, match in scan_text(line, path):
                report.add(path, n, check, match, path)


def identity_ok(email, committer):
    email = email.lower()
    if email.endswith("@" + NOREPLY_DOMAIN):
        return True
    # Commits made or merged on github.com are committed by GitHub itself.
    return committer and email == "noreply@" + "github.com"


def scan_range(report, rng):
    revs = git("rev-list", rng).decode().split()
    print(f"Checking {len(revs)} commit(s) in {rng}")
    for rev in revs:
        short = rev[:10]
        meta = git("show", "-s", "--format=%an%x00%ae%x00%cn%x00%ce%x00%B", rev).decode("utf-8", "replace")
        an, ae, cn, ce, body = meta.split("\0", 4)
        if not identity_ok(ae, False):
            report.add(f"commit {short}", None, "identity", f"author email {mask(ae)} is not a {NOREPLY_DOMAIN} address")
        if not identity_ok(ce, True):
            report.add(f"commit {short}", None, "identity", f"committer email {mask(ce)} is not a {NOREPLY_DOMAIN} address")
        for check, match in scan_text(f"{an} {cn}", ""):
            if check == "ai-credit":
                report.add(f"commit {short} author/committer name", None, check, match)
        for n, line in enumerate(body.splitlines(), 1):
            for check, match in scan_text(line, ""):
                report.add(f"commit {short} message", n, check, match)
        # Lines added by this commit: catches data added and removed again inside one push.
        patch = git("show", "--format=", "--no-color", "--unified=0", "--no-ext-diff", "--no-renames", rev)
        path = None
        for raw in patch.decode("utf-8", "replace").splitlines():
            if raw.startswith("+++ "):
                path = raw[6:] if raw.startswith("+++ b/") else None
            elif raw.startswith("+") and path:
                for check, match in scan_text(raw[1:], path):
                    report.add(f"commit {short} {path} (added line)", None, check, match)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--range", help="commits to check, e.g. A..B or C^!")
    ap.add_argument("--no-files", action="store_true", help="skip the tracked-file scan")
    args = ap.parse_args()
    report = Report()
    if not args.no_files:
        scan_tracked(report)
    if args.range:
        scan_range(report, args.range)
    if DENY:
        print(f"Denylist: {len(DENY)} term(s) from PRIVACY_DENYLIST")
    if report.count:
        print(f"\nprivacy-scan: {report.count} finding(s). See ci/README.md for how to fix or allowlist.")
        return 1
    print("privacy-scan: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main())
