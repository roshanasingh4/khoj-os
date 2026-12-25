#!/usr/bin/env python3
"""Write NOTICE.txt, the combined notices of one Khoj OS release.

    notice.py --repo . --third-party dist/third-party.tsv --version V --tag T --commit SHA
              [--sources-dir DIR] > NOTICE.txt

It has: what Khoj OS itself is under; every non-Debian part in the image (third-party.tsv) with its version,
licence and source; the full licence notes of each component (`<folder>/LICENSES.md`, which carry the notices that
must stay with the voices, the firmware terms and so on) and any `NOTICE*` file a component keeps; where the Debian
packages' copyright files are; and which source archives are attached to the release. The licence texts themselves
are in the image under /usr/share/doc/khoj-os/LICENSES and on the About page (/about/).
"""
import argparse
import csv
import os
import subprocess
import sys

SKIP_DIRS = {".git", ".github", "node_modules", ".work", ".cache", "out", "dist", "ci"}


def component_files(repo):
    out = []
    for path in subprocess.run(["git", "-C", repo, "ls-files"], capture_output=True, text=True,
                               check=True).stdout.splitlines():
        parts = path.split("/")
        if len(parts) < 2 or any(p in SKIP_DIRS for p in parts[:-1]) or parts[0].startswith(("zz-", "zy-")):
            continue
        name = parts[-1]
        if name == "LICENSES.md" or name.startswith("NOTICE"):
            out.append(path)
    return sorted(out)


def rule(title):
    return f"\n{'=' * 100}\n{title}\n{'=' * 100}\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", default=".")
    ap.add_argument("--third-party", required=True)
    ap.add_argument("--version", required=True)
    ap.add_argument("--tag", required=True)
    ap.add_argument("--commit", required=True)
    ap.add_argument("--sources-dir", help="the source archives attached to the release")
    a = ap.parse_args()
    w = sys.stdout.write

    w(f"Khoj OS {a.version} ({a.tag}), built from commit {a.commit}\n")
    w("NOTICE: the licences and notices of everything in this release.\n\n")
    w("Khoj OS's own code is under the licence in LICENSE at the root of its repository\n"
      "(https://github.com/roshanasingh4/khoj-os). The image is mostly Debian 13 (trixie) packages, each under its own\n"
      "licence; the parts that do not come from Debian are listed below. Full licence texts: in the image under\n"
      "/usr/share/doc/khoj-os/LICENSES (README.txt there explains the layout), and on the About page (/about/).\n")

    w(rule("Parts that are not Debian packages (third-party.tsv)"))
    with open(a.third_party, encoding="utf-8") as f:
        rows = list(csv.DictReader(f, delimiter="\t"))
    for r in rows:
        if r.get("terms") == "restricted":
            continue  # not in a public image (the release guards check this)
        w(f"\n{r['name']} {r['version']}\n  Licence: {r['licence']}\n  Source: {r['source']}\n")
        if r.get("licence_url"):
            w(f"  Licence text: {r['licence_url']}\n")
        if r.get("notes"):
            w(f"  Notes: {r['notes']}\n")
    held = [r["name"] for r in rows if r.get("terms") == "restricted"]
    if held:
        w("\nNot in this image, because their terms do not allow it in a public image: " + ", ".join(held) + ".\n")

    w(rule("Debian packages"))
    w("Each Debian package's copyright and licence file is in the image at /usr/share/doc/<package>/copyright, and\n"
      "is collected in /usr/share/doc/khoj-os/LICENSES/debian/. source-manifest.tsv (a release asset) lists every\n"
      "package with its exact version and its source on snapshot.debian.org; SOURCES.md and WRITTEN-OFFER.txt say\n"
      "how to get the source.\n")

    if a.sources_dir and os.path.isdir(a.sources_dir):
        names = sorted(os.listdir(a.sources_dir))
        if names:
            w(rule("Source archives attached to this release"))
            for n in names:
                w(f"  {n}\n")

    for path in component_files(a.repo):
        w(rule(f"{path} (component licence notes, verbatim)"))
        with open(os.path.join(a.repo, path), encoding="utf-8", errors="replace") as f:
            w(f.read().rstrip("\n") + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main())
