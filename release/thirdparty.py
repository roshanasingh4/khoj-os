#!/usr/bin/env python3
"""The non-Debian parts of the image (release/third-party.tsv): resolve their pinned versions and fetch their licence
texts (CI only; run by release/ci-prebuild.sh).

  thirdparty.py resolve --repo DIR --out FILE --licences DIR --version V [--browser-version V] [--strict]

The output TSV has the columns id, name, version, kind, licence, source, licence_url, terms, notes, licence_file.
deb:<glob> versions stay as they are; the image hook fills them in from the image's package database.
"""
import argparse
import fnmatch
import json
import os
import re
import shutil
import sys
import time
import urllib.request

COLUMNS = ["id", "name", "version_from", "kind", "licence", "source", "licence_url", "terms", "notes"]
OUT_COLUMNS = ["id", "name", "version", "kind", "licence", "source", "licence_url", "terms", "notes", "licence_file"]
TERMS = {"ok", "copyleft", "conditions", "restricted"}


def parse(path):
    rows = []
    with open(path, encoding="utf-8") as f:
        for n, line in enumerate(f, 1):
            line = line.rstrip("\n")
            if not line.strip() or line.startswith("#"):
                continue
            parts = line.split("\t")
            if len(parts) < len(COLUMNS) - 1:
                raise SystemExit(f"{path}:{n}: want {len(COLUMNS)} tab-separated columns, got {len(parts)}")
            parts += [""] * (len(COLUMNS) - len(parts))
            row = dict(zip(COLUMNS, parts))
            if row["terms"] not in TERMS:
                raise SystemExit(f"{path}:{n}: terms must be one of {sorted(TERMS)}")
            rows.append(row)
    return rows


def read_sh_var(path, var):
    pat = re.compile(r"^\s*" + re.escape(var) + r"=['\"]?([^'\"\s#]+)")
    with open(path, encoding="utf-8") as f:
        for line in f:
            m = pat.match(line)
            if m:
                return m[1]
    return None


def read_json_path(path, dotted):
    with open(path, encoding="utf-8") as f:
        v = json.load(f)
    for key in dotted.split("."):
        v = v[int(key)] if isinstance(v, list) else v[key]
    return str(v)


def read_tsv_rev(path):
    with open(path, encoding="utf-8") as f:
        for line in f:
            m = re.match(r"^#\s*revision\s+(\S+)", line)
            if m:
                return m[1]
    return None


def resolve_version(row, repo, release_version, browser_version):
    kind, _, arg = row["version_from"].partition(":")
    try:
        if kind == "fixed":
            return release_version if arg == "release" else arg
        if kind == "sh":
            f, _, var = arg.rpartition(":")
            return read_sh_var(os.path.join(repo, f), var)
        if kind == "json":
            f, _, p = arg.partition(":")
            return read_json_path(os.path.join(repo, f), p)
        if kind == "tsv-rev":
            return read_tsv_rev(os.path.join(repo, arg))
        if kind == "deb":
            # Filled in from the image's package database by the image hook.
            return row["version_from"]
    except (OSError, KeyError, IndexError, ValueError) as e:
        print(f"thirdparty: {row['id']}: cannot read the version from {row['version_from']}: {e}", file=sys.stderr)
        return None
    print(f"thirdparty: {row['id']}: unknown version_from {row['version_from']}", file=sys.stderr)
    return None


def fetch(url, dest):
    req = urllib.request.Request(url, headers={"User-Agent": "khoj-os-release"})
    for attempt in range(4):
        try:
            with urllib.request.urlopen(req, timeout=60) as r, open(dest + ".part", "wb") as f:
                shutil.copyfileobj(r, f)
            os.replace(dest + ".part", dest)
            return True
        except OSError as e:
            print(f"thirdparty: {url}: {e} (try {attempt + 1})", file=sys.stderr)
            time.sleep(3 * (attempt + 1))
    return False


def resolve(args):
    rows = parse(os.path.join(args.repo, "release", "third-party.tsv"))
    os.makedirs(args.licences, exist_ok=True)
    problems = []
    out = []
    for row in rows:
        version = resolve_version(row, args.repo, args.version, args.browser_version)
        if not version:
            problems.append(f"{row['id']}: no version")
            version = "unknown"
        url = row["licence_url"]
        licence_file = ""
        # Only the browser's release is known before the image is built (its latest release, a tag like 0.3.0). Its
        # package version is its Chromium version (159.0.8154.113-1), which is not a tag of the browser's repo.
        known = args.browser_version if version.startswith("deb:") and args.browser_version and \
            fnmatch.fnmatchcase("khoj", version[4:]) else ""
        if url and url != "-":
            dest = os.path.join(args.licences, row["id"] + ".txt")
            if url.startswith("local:"):
                shutil.copyfile(os.path.join(args.repo, url[len("local:"):]), dest)
                licence_file = row["id"] + ".txt"
            else:
                if version.startswith("deb:"):
                    url = url.replace("{version}", known) if known else \
                        url.replace("v{version}", "HEAD").replace("{version}", "HEAD")
                else:
                    url = url.replace("{version}", version)
                if fetch(url, dest):
                    licence_file = row["id"] + ".txt"
                else:
                    problems.append(f"{row['id']}: licence text {url} could not be fetched")
            row["licence_url"] = url
        # deb: rows keep {version} in the source and the image hook fills it in, except the browser's: its source is
        # the release tag.
        source = row["source"].replace("{version}", known) if known else \
            row["source"] if version.startswith("deb:") else row["source"].replace("{version}", version)
        out.append([row["id"], row["name"], version, row["kind"], row["licence"], source, row["licence_url"],
                    row["terms"], row["notes"], licence_file])
    with open(args.out, "w", encoding="utf-8") as f:
        f.write("\t".join(OUT_COLUMNS) + "\n")
        for r in out:
            f.write("\t".join(c.replace("\t", " ") for c in r) + "\n")
    for p in problems:
        level = "error" if args.strict else "warning"
        print(f"::{level}::release third-party: {p}")
    return 1 if (problems and args.strict) else 0


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    r = sub.add_parser("resolve")
    r.add_argument("--repo", default=".")
    r.add_argument("--out", required=True)
    r.add_argument("--licences", required=True)
    r.add_argument("--version", required=True)
    r.add_argument("--browser-version", default="")
    r.add_argument("--strict", action="store_true")
    a = ap.parse_args()
    sys.exit(resolve(a))


if __name__ == "__main__":
    main()
