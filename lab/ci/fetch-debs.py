#!/usr/bin/env python3
"""Download Debian packages and the ones they depend on, verified end to end against the signed archive.

InRelease is checked with gpgv and the Debian archive keyring, Packages.xz against the SHA256 in InRelease, each
.deb against the SHA256 in Packages. Packages that every Debian system has (Essential, Priority required) and
the base packages listed in BASE are not downloaded; lab/install-into-rootfs.sh also skips anything the image
already has. Used by lab/ci-prebuild.sh on the CI runner only.
"""
import argparse
import hashlib
import lzma
import os
import re
import subprocess
import sys
import tempfile
import urllib.request

MIRROR = "https://deb.debian.org/debian"
# In every Khoj OS image (recipes/rootfs.yaml): never unpacked from here.
BASE = {"systemd", "systemd-sysv", "udev", "libsystemd0", "libudev1", "dbus", "libc6", "libgcc-s1",
        "zlib1g", "libzstd1", "liblzma5", "adduser", "debconf", "init-system-helpers", "lsb-base",
        "sysvinit-utils", "perl-base", "python3", "procps"}


def fetch(url):
    req = urllib.request.Request(url, headers={"User-Agent": "khoj-os-ci"})
    with urllib.request.urlopen(req, timeout=120) as r:
        return r.read()


def stanzas(text):
    for block in text.split("\n\n"):
        fields, key = {}, None
        for line in block.splitlines():
            if line[:1] in (" ", "\t") and key:
                fields[key] += "\n" + line.strip()
            elif ":" in line:
                key, _, val = line.partition(":")
                fields[key] = val.strip()
        if fields:
            yield fields


def deps(field):
    """Depends field -> list of alternatives (lists of package names)."""
    out = []
    for group in filter(None, (g.strip() for g in field.split(","))):
        alts = []
        for alt in group.split("|"):
            name = re.sub(r"\(.*?\)|\[.*?\]|<.*?>", "", alt).strip().split(":")[0]
            if name:
                alts.append(name)
        out.append(alts)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--keyring", required=True)
    ap.add_argument("--suite", default="trixie")
    ap.add_argument("--arch", default="amd64")
    ap.add_argument("--out", required=True)
    ap.add_argument("packages", nargs="+")
    a = ap.parse_args()

    base = f"{MIRROR}/dists/{a.suite}"
    inrelease = fetch(f"{base}/InRelease")
    with tempfile.TemporaryDirectory() as tmp:
        p = os.path.join(tmp, "InRelease")
        with open(p, "wb") as f:
            f.write(inrelease)
        signed = subprocess.run(["gpgv", "--keyring", a.keyring, "--output", "-", p],
                                check=True, capture_output=True).stdout.decode()
    want = f"main/binary-{a.arch}/Packages.xz"
    sha = None
    in_sha = False
    for line in signed.splitlines():
        if not line.startswith(" "):
            in_sha = line.startswith("SHA256:")
            continue
        parts = line.split()
        if in_sha and len(parts) == 3 and parts[2] == want:
            sha = parts[0]
    if not sha:
        sys.exit(f"{want} not listed in InRelease")
    xz = fetch(f"{base}/{want}")
    if hashlib.sha256(xz).hexdigest() != sha:
        sys.exit("Packages.xz checksum mismatch")
    index, provides = {}, {}
    for s in stanzas(lzma.decompress(xz).decode("utf-8", "replace")):
        name = s.get("Package")
        if not name or name in index:
            continue
        index[name] = s
        for alts in deps(s.get("Provides", "")):
            for prov in alts:
                provides.setdefault(prov, name)

    def skip(name):
        s = index.get(name, {})
        return name in BASE or s.get("Essential") == "yes" or s.get("Priority") == "required"

    chosen, todo = [], list(a.packages)
    while todo:
        name = todo.pop(0)
        if name not in index:
            name = provides.get(name, name)
        if name in chosen or name not in index:
            if name not in index:
                sys.exit(f"package {name} not found in {a.suite}")
            continue
        chosen.append(name)
        s = index[name]
        for alts in deps(s.get("Pre-Depends", "")) + deps(s.get("Depends", "")):
            pick = next((x for x in alts if x in index), None) or next((provides[x] for x in alts if x in provides), None)
            if pick is None:
                sys.exit(f"{name}: cannot satisfy {' | '.join(alts)}")
            if not skip(pick) and pick not in chosen:
                todo.append(pick)

    os.makedirs(a.out, exist_ok=True)
    for name in chosen:
        s = index[name]
        data = fetch(f"{MIRROR}/{s['Filename']}")
        if hashlib.sha256(data).hexdigest() != s["SHA256"]:
            sys.exit(f"{name}: checksum mismatch")
        fn = os.path.join(a.out, os.path.basename(s["Filename"]))
        with open(fn, "wb") as f:
            f.write(data)
        print(f"{name} {s['Version']} {len(data)} bytes")


if __name__ == "__main__":
    main()
