#!/usr/bin/env python3
"""Source manifest, SOURCES.md, the written offer and the licence flags for a Khoj OS release (CI only).

  sources.py manifest --deploy DIR --tag TAG --version V --channel C --commit SHA --out DIR
      DIR is the image's OSTree deployment (mounted read-only). Reads the package database
      (usr/share/dpkg/database/status) and usr/share/doc/khoj-os/LICENSES/third-party.tsv. Writes to --out:
        source-manifest.tsv, source-manifest.json   every binary package, its source package, version and the
                                                    snapshot.debian.org URL of that exact source
        SOURCES.md                                  how to get every source; the non-Debian parts and their licences
        WRITTEN-OFFER.txt                           the written offer for GPL and other copyleft code
        licence-flags.md                            what needs attention (non-free firmware, model weights,
                                                    restricted terms, copyleft parts whose source we must attach)
  sources.py fetch --manifest source-manifest.tsv --out DIR
      Downloads every Debian source package (.dsc and its files) at the exact version, from deb.debian.org when it
      still has it, else from snapshot.debian.org, and checks each file's sha1 against the snapshot archive.
"""
import argparse
import concurrent.futures
import fnmatch
import glob
import hashlib
import json
import os
import re
import shutil
import sys
import time
import urllib.parse
import urllib.request

SNAPSHOT = "https://snapshot.debian.org"
REPO_URL = "https://github.com/roshanasingh4/khoj-os"
FIELDS = ["package", "version", "architecture", "source", "source_version", "section", "origin", "source_url"]


def parse_status(path):
    pkgs = []
    cur = {}

    def flush():
        if cur.get("Package") and cur.get("Status", "").endswith(" installed"):
            src = cur.get("Source", "") or cur["Package"]
            sv = cur.get("Version", "")
            if " (" in src and src.endswith(")"):
                src, sv = src[:-1].split(" (", 1)
            pkgs.append({"package": cur["Package"], "version": cur.get("Version", ""),
                         "architecture": cur.get("Architecture", ""), "source": src.strip(), "source_version": sv,
                         "section": cur.get("Section", ""), "maintainer": cur.get("Maintainer", "")})

    with open(path, encoding="utf-8", errors="replace") as f:
        key = None
        for line in f:
            line = line.rstrip("\n")
            if not line:
                flush()
                cur = {}
                key = None
                continue
            if line[0] in " \t":
                continue  # continuation lines (descriptions, conffiles)
            key, _, val = line.partition(":")
            cur[key] = val.strip()
        flush()
    return sorted(pkgs, key=lambda p: (p["source"], p["package"]))


def read_tsv(path):
    rows = []
    try:
        with open(path, encoding="utf-8") as f:
            header = f.readline().rstrip("\n").split("\t")
            for line in f:
                parts = line.rstrip("\n").split("\t")
                rows.append(dict(zip(header, parts + [""] * (len(header) - len(parts)))))
    except FileNotFoundError:
        pass
    return rows


def snapshot_url(src, ver):
    return f"{SNAPSHOT}/package/{urllib.parse.quote(src, safe='')}/{urllib.parse.quote(ver, safe='')}/"


def classify(p, khoj_globs):
    """debian | khoj (built by Khoj OS from Debian source) | third-party (a .deb from elsewhere)."""
    if any(fnmatch.fnmatchcase(p["package"], g) for g in khoj_globs):
        return "third-party"
    if "+khoj" in p["version"]:
        return "khoj"
    return "debian"


def manifest(a):
    status = os.path.join(a.deploy, "usr/share/dpkg/database/status")
    if not os.path.exists(status):
        status = os.path.join(a.deploy, "var/lib/dpkg/status")
    pkgs = parse_status(status)
    lic_dir = os.path.join(a.deploy, "usr/share/doc/khoj-os/LICENSES")
    third = read_tsv(os.path.join(lic_dir, "third-party.tsv"))
    debs = {r["package"]: r for r in read_tsv(os.path.join(lic_dir, "debian-packages.tsv"))}
    # .debs that are not Debian's at all: the Khoj browser.
    khoj_globs = ["khoj", "khoj-*"]
    tag_url = f"{REPO_URL}/releases/tag/{a.tag}"
    rows = []
    for p in pkgs:
        origin = classify(p, khoj_globs)
        sv = p["source_version"]
        if origin == "debian":
            url = snapshot_url(p["source"], sv)
        elif origin == "khoj":
            base = sv.split("+khoj")[0]
            url = f"{snapshot_url(p['source'], base)} + patches in {REPO_URL}/tree/{a.tag}"
        else:
            url = "see third-party.tsv"
        rows.append({**p, "origin": origin, "source_url": url,
                     "licences": debs.get(p["package"], {}).get("licences", "")})
    os.makedirs(a.out, exist_ok=True)
    with open(os.path.join(a.out, "source-manifest.tsv"), "w", encoding="utf-8") as f:
        f.write("\t".join(FIELDS + ["licences"]) + "\n")
        for r in rows:
            f.write("\t".join(str(r.get(k, "")).replace("\t", " ") for k in FIELDS + ["licences"]) + "\n")
    sources = sorted({(r["source"], r["source_version"]) for r in rows if r["origin"] == "debian"})
    with open(os.path.join(a.out, "source-manifest.json"), "w", encoding="utf-8") as f:
        json.dump({"version": a.version, "channel": a.channel, "tag": a.tag, "commit": a.commit,
                   "debian_source_packages": len(sources), "binary_packages": rows, "third_party": third,
                   "khoj_os_source": f"{REPO_URL}/tree/{a.commit}"}, f, indent=1)

    # Flags.
    flags = []
    for r in rows:
        sec = r["section"]
        if sec.startswith("non-free-firmware"):
            flags.append(("Non-free firmware", f"`{r['package']}` {r['version']}",
                          "Binary-only firmware. Its licence allows redistribution of the unmodified files (Debian "
                          f"checks this) but there is no source. Terms: LICENSES/debian/{r['package']}.txt."))
        elif sec.startswith("non-free") or sec.startswith("contrib"):
            flags.append(("Non-free or contrib", f"`{r['package']}` {r['version']}",
                          f"Debian section {sec}. Check the terms in LICENSES/debian/{r['package']}.txt."))
        if r["origin"] != "debian":
            flags.append(("Not from Debian", f"`{r['package']}` {r['version']}",
                          "Built or packaged outside Debian; see SOURCES.md for its source."))
    for t in third:
        terms = t.get("terms", "")
        what = f"{t.get('name', t.get('id'))} ({t.get('version', '?')})"
        if terms == "restricted":
            flags.append(("Must never be in a public image", what,
                          f"{t.get('licence')}: {t.get('notes')} The release guard checked that it is not."))
        elif t.get("kind") == "model":
            flags.append(("Model weights", what, f"{t.get('licence')}. {t.get('notes')}"))
        elif terms == "copyleft":
            flags.append(("Copyleft, source must be offered", what, f"{t.get('licence')}. Source: {t.get('source')}"))
        elif terms == "conditions":
            flags.append(("Conditions", what, f"{t.get('licence')}. {t.get('notes')}"))
    with open(os.path.join(a.out, "licence-flags.md"), "w", encoding="utf-8") as f:
        f.write(f"# Licence flags for Khoj OS {a.version} ({a.channel})\n\n")
        f.write("Items that need attention before or after a release. Nothing here forbids distributing this image;"
                " anything that would is caught by the release guard instead.\n\n")
        f.write("| Flag | What | Why |\n|---|---|---|\n")
        for kind, what, why in flags:
            f.write(f"| {kind} | {what} | {why.replace('|', '/')} |\n")

    offer = written_offer(a)
    with open(os.path.join(a.out, "WRITTEN-OFFER.txt"), "w", encoding="utf-8") as f:
        f.write(offer)

    with open(os.path.join(a.out, "SOURCES.md"), "w", encoding="utf-8") as f:
        f.write(f"""# Sources for Khoj OS {a.version} ({a.channel})

Khoj OS is free software, built from Debian and other free software. This release is `{a.tag}`, built from
commit `{a.commit}`. Every file needed to get the corresponding source code is listed here and published with the
release: {tag_url}

## Khoj OS itself

The source of every Khoj OS component (BSD 3-Clause, `LICENSE`) is this repository at the release tag:
{REPO_URL}/tree/{a.tag} . GitHub also attaches a source archive of the tag to the release page.

## Debian packages ({len(sources)} source packages, {sum(1 for r in rows if r['origin'] == 'debian')} binary packages)

`source-manifest.tsv` lists every binary package in the image with its source package, the exact source version
and the snapshot.debian.org page for that source. The Debian snapshot archive keeps every source package that was
ever in Debian, so these links stay valid. To download them all on a Debian or Ubuntu computer (`sudo apt install
devscripts` gives you `debsnap`):

```sh
awk -F'\\t' 'NR > 1 && $7 == "debian" {{ print $4, $5 }}' source-manifest.tsv | sort -u |
  while read -r src ver; do debsnap --force -d "sources/$src" "$src" "$ver"; done
```

`release/sources.py fetch --manifest source-manifest.tsv --out sources/` in the Khoj OS repository does the same
and checks every file against the snapshot archive's checksums.
""")
        if a.debian_sources_attached:
            f.write("\nThis release also carries a copy of every Debian source package, as the "
                    "`debian-sources.tar.part-*` assets (join them with `cat`, then `tar -x`).\n")
        khoj = [r for r in rows if r["origin"] == "khoj"]
        if khoj:
            f.write("\n### Debian packages rebuilt by Khoj OS\n\n")
            for r in khoj:
                f.write(f"- `{r['package']}` {r['version']}: {r['source_url']}\n")
        f.write("\n## Parts that do not come from Debian\n\n| Part | Version | Licence | Source | Terms |\n"
                "|---|---|---|---|---|\n")
        for t in third:
            f.write(f"| {t.get('name', '')} | {t.get('version', '')} | {t.get('licence', '')} | "
                    f"{t.get('source', '').replace('|', '/')} | {t.get('terms', '')} |\n")
        f.write(f"""
Copyleft parts whose source is not kept by Debian are attached to the release as well (for example
`piper_tts-*.tar.gz` and `kiwix-tools-*.tar.xz`); `SHA256SUMS` lists them.

## Licence texts

Every licence text is in the image under `/usr/share/doc/khoj-os/LICENSES/` and on the About page
(Settings, About, Licences). `licence-flags.md` lists what needs attention.

## Written offer

{offer}""")
    print(f"sources: {len(rows)} binary packages, {len(sources)} Debian source packages, {len(third)} third-party "
          f"entries, {len(flags)} flags", file=sys.stderr)
    return 0


def written_offer(a):
    return f"""Written offer for the source code of Khoj OS {a.version} ({a.channel}), release {a.tag}

For at least three years after we last distribute this version of Khoj OS, and for as long as we offer spare parts
or support for it, we will give anyone who asks a complete machine-readable copy of the corresponding source code
of every program in it that is under the GNU GPL, the GNU LGPL or another licence that requires this, on a medium
customarily used for software interchange, for a charge no more than our cost of physically performing this
distribution. The same source is also available at no charge from the release page and the places listed in
SOURCES.md.

To ask for it, open an issue titled "Source request: Khoj OS {a.version}" at {REPO_URL}/issues , or write to the
contact address given on the release page. This offer is valid for anyone in receipt of this information.
"""


def fetch_one(src, ver, out):
    q = f"{SNAPSHOT}/mr/package/{urllib.parse.quote(src, safe='')}/{urllib.parse.quote(ver, safe='')}/srcfiles?fileinfo=1"
    info = json.loads(get(q))
    dest = os.path.join(out, src, ver)
    os.makedirs(dest, exist_ok=True)
    for h in [r["hash"] for r in info.get("result", [])]:
        fi = info["fileinfo"][h][0]
        target = os.path.join(dest, fi["name"])
        if os.path.exists(target) and sha1(target) == h:
            continue
        urls = []
        archive = {"debian": "https://deb.debian.org/debian",
                   "debian-security": "https://deb.debian.org/debian-security"}.get(fi.get("archive_name", ""))
        if archive and fi.get("path"):
            urls.append(f"{archive}{fi['path']}/{urllib.parse.quote(fi['name'])}")
        urls.append(f"{SNAPSHOT}/file/{h}")
        for u in urls:
            try:
                with open(target, "wb") as f:
                    f.write(get(u))
            except OSError:
                continue
            if sha1(target) == h:
                break
        else:
            raise OSError(f"{src} {ver}: {fi['name']}: no copy with sha1 {h}")
    return src, ver


def get(url):
    for attempt in range(5):
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "khoj-os-release"})
            with urllib.request.urlopen(req, timeout=300) as r:
                return r.read()
        except OSError as e:
            if attempt == 4:
                raise
            print(f"sources: {url}: {e}; retrying", file=sys.stderr)
            time.sleep(5 * (attempt + 1))
    raise OSError(url)


def sha1(path):
    h = hashlib.sha1()
    with open(path, "rb") as f:
        for b in iter(lambda: f.read(1 << 20), b""):
            h.update(b)
    return h.hexdigest()


def fetch(a):
    rows = [r for r in read_tsv(a.manifest) if r.get("origin") == "debian"]
    if a.only:
        names = set()
        with open(a.only, encoding="utf-8") as f:
            for line in f:
                line = line.split("#", 1)[0].strip()
                if line:
                    names.add(line)
        rebuilt = {x for r in read_tsv(a.manifest) if r.get("origin") == "khoj" for x in (r["source"], r["package"])}
        for n in sorted(names & rebuilt):
            print(f"sources: {n} is rebuilt by Khoj OS; its source comes from <folder>/out/sources/ (check-rebuilt)")
        names -= rebuilt
        rows = [r for r in rows if r["source"] in names or r["package"] in names]
        missing = names - {r["source"] for r in rows} - {r["package"] for r in rows}
        for n in sorted(missing):
            print(f"::warning::sources: {n} (from {a.only}) is not in this image")
    wanted = sorted({(r["source"], r["source_version"]) for r in rows})
    print(f"sources: fetching {len(wanted)} Debian source packages", file=sys.stderr)
    failed = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as ex:
        futs = {ex.submit(fetch_one, s, v, a.out): (s, v) for s, v in wanted}
        for fut in concurrent.futures.as_completed(futs):
            try:
                fut.result()
            except (OSError, ValueError, KeyError) as e:
                failed.append(f"{futs[fut][0]} {futs[fut][1]}: {e}")
    for f in failed:
        print(f"::error::sources: {f}")
    return 1 if failed else 0


def check_rebuilt(a):
    """Every Debian package Khoj OS rebuilt with its own patches (a +khoj version, for example the AGPL libgovarnam1
    and cage from lang/) must go out with its corresponding source: Debian's source package (.dsc and its tarballs),
    each of Khoj's <folder>/<source>/*.patch, and the build scripts <folder>/ci/build-<source>.sh and <folder>/<source>/*.sh. Components put them
    in <folder>/out/sources/; with --fill, whatever is missing is taken from snapshot.debian.org (the version before
    +khoj) and from the repo. Anything still missing fails, whatever the licence."""
    os.makedirs(a.sources_dir, exist_ok=True)
    rows = read_tsv(a.manifest)
    rebuilt = {}
    for r in rows:
        if r.get("origin") == "khoj":
            rebuilt.setdefault(r["source"], r["source_version"])
    bad = 0
    for src, ver in sorted(rebuilt.items()):
        files = set(os.listdir(a.sources_dir))
        have_dsc = any(f.startswith(src + "_") and f.endswith(".dsc") for f in files)
        if not have_dsc and a.fill:
            base = ver.split("+khoj")[0]
            tmp = os.path.join(a.sources_dir, ".fetch")
            try:
                fetch_one(src, base, tmp)
                d = os.path.join(tmp, src, base)
                for f in os.listdir(d):
                    shutil.move(os.path.join(d, f), os.path.join(a.sources_dir, f))
                print(f"sources: {src}: Debian source {base} fetched from snapshot.debian.org")
            except (OSError, ValueError, KeyError) as e:
                print(f"sources: {src} {base}: could not fetch the Debian source: {e}")
            finally:
                shutil.rmtree(tmp, ignore_errors=True)
        # The scripts used to build it too (GPL: "the scripts used to control compilation"), wherever the component
        # keeps them: <folder>/ci/build-<source>.sh or <folder>/<source>/*.sh (a11y/labwc/build-deb.sh).
        extras = sorted(set(glob.glob(os.path.join(a.repo, "*", src, "*.patch")) +
                            glob.glob(os.path.join(a.repo, "*", src, "*.sh")) +
                            glob.glob(os.path.join(a.repo, "*", "ci", f"build-{src}.sh"))))
        for x in extras:
            name = os.path.basename(x)
            if name not in os.listdir(a.sources_dir) and a.fill:
                shutil.copy2(x, os.path.join(a.sources_dir, name))
        files = set(os.listdir(a.sources_dir))
        dsc = sorted(f for f in files if f.startswith(src + "_") and f.endswith(".dsc"))
        tars = sorted(f for f in files if f.startswith(src + "_") and ".tar." in f)
        lost = [os.path.basename(x) for x in extras if os.path.basename(x) not in files]
        if dsc and tars and not lost:
            print(f"sources: {src} {ver} (rebuilt): {', '.join(dsc + tars + [os.path.basename(x) for x in extras])}")
            continue
        what = ([] if dsc and tars else ["Debian's source package"]) + lost
        print(f"::error::sources: {src} {ver} is rebuilt by Khoj OS but its source is incomplete: missing "
              f"{', '.join(what)} (put them in <folder>/out/sources/)")
        bad += 1
    return 1 if bad else 0


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    m = sub.add_parser("manifest")
    m.add_argument("--deploy", required=True)
    m.add_argument("--tag", required=True)
    m.add_argument("--version", required=True)
    m.add_argument("--channel", required=True)
    m.add_argument("--commit", required=True)
    m.add_argument("--out", required=True)
    m.add_argument("--debian-sources-attached", action="store_true")
    f = sub.add_parser("fetch")
    f.add_argument("--manifest", required=True)
    f.add_argument("--out", required=True)
    f.add_argument("--only", help="fetch only these source (or binary) packages, one per line")
    c = sub.add_parser("check-rebuilt")
    c.add_argument("--manifest", required=True)
    c.add_argument("--sources-dir", required=True)
    c.add_argument("--repo", default=".")
    c.add_argument("--fill", action="store_true", help="fetch or copy what components did not provide")
    a = ap.parse_args()
    sys.exit({"manifest": manifest, "fetch": fetch, "check-rebuilt": check_rebuilt}[a.cmd](a))


if __name__ == "__main__":
    main()
