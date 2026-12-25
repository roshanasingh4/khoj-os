#!/usr/bin/env python3
"""Changelog for a Khoj OS release, from commit subjects (CI only; see release/README.md).

  changelog.py --to SHA [--from TAG] --version V --channel C [--date YYYY-MM-DD] [--update CHANGELOG.md]

Prints the release's section as Markdown. Subjects are grouped two ways:
  - Conventional Commits, "type(scope): subject" (feat, fix, perf, docs, ci, build, refactor, test, chore, revert)
  - component prefixes, "lang: subject" or "Tutor: subject" (the usual style in this repo)
Anything else is listed under "Other changes". Merge commits and the release workflow's own changelog commits are left
out. With --update, the section is also inserted into CHANGELOG.md below the "<!-- releases -->" marker.
"""
import argparse
import collections
import datetime
import re
import subprocess
import sys

CONVENTIONAL = re.compile(r"^(feat|fix|perf|refactor|docs|test|tests|ci|build|chore|style|revert)"
                          r"(?:\(([^)]{1,40})\))?(!)?:\s*(.+)$", re.I)
PREFIX = re.compile(r"^([A-Za-z][A-Za-z0-9 ./_-]{0,30}?):\s+(.+)$")
TYPE_TITLES = collections.OrderedDict([
    ("feat", "New features"), ("fix", "Fixes"), ("perf", "Performance"), ("revert", "Reverted"),
    ("docs", "Documentation"), ("refactor", "Code changes"), ("test", "Tests"), ("ci", "Build and CI"),
    ("build", "Build and CI"), ("chore", "Maintenance"), ("style", "Maintenance"),
])
# Component prefixes as people write them -> one heading each.
ALIASES = {
    "tutor": "Tutor", "khoj-tutor": "Tutor", "web": "Home, books and web UI", "khoj-web": "Home, books and web UI",
    "books": "Home, books and web UI", "setup": "Setup and onboarding", "onboarding": "Setup and onboarding",
    "guardian": "Setup and onboarding", "policyd": "Policies (khoj-policyd)", "khoj-policyd": "Policies (khoj-policyd)",
    "dashboard": "Parent dashboard", "hub": "Classroom hub", "lang": "Languages", "apps": "Offline apps",
    "wiki": "Offline apps", "coding": "Offline apps", "updates": "Updates", "khoj-update": "Updates",
    "image": "Image and boot", "recipes": "Image and boot", "scripts": "Image and boot", "overlay": "Image and boot",
    "boot": "Image and boot", "integration": "Integration tests", "ci": "Build and CI", "lint": "Build and CI",
    "release": "Releases and licences", "design": "Design", "desktop": "Desktop", "review": "Reviews",
    "review notes": "Reviews", "security review": "Reviews", "security": "Security", "docs": "Documentation",
    "readme": "Documentation", "plan": "Documentation", "contracts": "Documentation",
}
# The repo does not take AI credit lines; never copy one into a changelog (split so this file does not match itself).
NO_CREDIT = re.compile("(?i)" + "cla" + "ude|co-" + "authored-" + "by|generated with")
SKIP = re.compile(r"^(Merge (branch|pull request|remote-tracking)|Release v\S+: changelog)")


def git(*args):
    return subprocess.run(["git", *args], capture_output=True, text=True, check=True).stdout


def subjects(rev_from, rev_to):
    rng = f"{rev_from}..{rev_to}" if rev_from else rev_to
    out = git("log", "--no-merges", "--format=%h%x09%s", rng)
    for line in out.splitlines():
        sha, _, subject = line.partition("\t")
        subject = subject.strip()
        if not subject or SKIP.match(subject) or NO_CREDIT.search(subject):
            continue
        yield sha, subject


def group(items):
    by_type = collections.OrderedDict((t, []) for t in dict.fromkeys(TYPE_TITLES.values()))
    by_component = collections.defaultdict(list)
    other = []
    for sha, s in items:
        m = CONVENTIONAL.match(s)
        if m:
            kind = m[1].lower().rstrip("s") if m[1].lower() == "tests" else m[1].lower()
            scope = f"**{m[2]}:** " if m[2] else ""
            breaking = " (breaking)" if m[3] else ""
            by_type[TYPE_TITLES[kind]].append(f"{scope}{m[4]}{breaking} ({sha})")
            continue
        m = PREFIX.match(s)
        if m:
            key = m[1].strip().lower()
            title = ALIASES.get(key) or ALIASES.get(key.split()[0]) or m[1].strip()
            by_component[title].append(f"{m[2]} ({sha})")
            continue
        other.append(f"{s} ({sha})")
    return by_type, by_component, other


def section(version, channel, date, rev_from, rev_to):
    items = list(subjects(rev_from, rev_to))
    by_type, by_component, other = group(items)
    label = "" if channel == "stable" else f" ({channel})"
    lines = [f"## {version}{label}, {date}", ""]
    since = f"since `{rev_from}`" if rev_from else "since the start of the project"
    lines.append(f"{len(items)} changes {since}.")
    lines.append("")
    for title, entries in by_type.items():
        if entries:
            lines += [f"### {title}", ""] + [f"- {e}" for e in entries] + [""]
    for title in sorted(by_component):
        lines += [f"### {title}", ""] + [f"- {e}" for e in by_component[title]] + [""]
    if other:
        lines += ["### Other changes", ""] + [f"- {e}" for e in other] + [""]
    return "\n".join(lines).rstrip() + "\n"


def update(path, text):
    marker = "<!-- releases -->"
    try:
        old = open(path, encoding="utf-8").read()
    except FileNotFoundError:
        old = "# Changelog\n\n" + marker + "\n"
    if marker not in old:
        old = old.rstrip() + "\n\n" + marker + "\n"
    head, _, tail = old.partition(marker)
    with open(path, "w", encoding="utf-8") as f:
        f.write(head + marker + "\n\n" + text + ("\n" + tail.lstrip("\n") if tail.strip() else ""))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--from", dest="rev_from", default="")
    ap.add_argument("--to", dest="rev_to", default="HEAD")
    ap.add_argument("--version", required=True)
    ap.add_argument("--channel", required=True, choices=["dev", "beta", "stable"])
    ap.add_argument("--date", default=datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%d"))
    ap.add_argument("--update")
    a = ap.parse_args()
    text = section(a.version, a.channel, a.date, a.rev_from, a.rev_to)
    if a.update:
        update(a.update, text)
    sys.stdout.write(text)


if __name__ == "__main__":
    main()
