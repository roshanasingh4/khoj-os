#!/usr/bin/env python3
"""Checks the Khoj Apps remote the way a device sets it up (CI only, in a debian:trixie container, as root).

  remote-check.py CATALOG FILTER GPGKEY

Adds the khoj-apps remote (Flathub's URL, Flathub's key, collection id org.flathub.Stable, the generated filter), then:
  - every catalog app must be visible through the filter, with its runtime;
  - no other app may be visible (the filter is the allowlist);
  - records each runtime's download size in CATALOG (runtimes.<ref>.download_size), for the app pages.
"""
import json
import subprocess
import sys

import gi

gi.require_version("Flatpak", "1.0")
from gi.repository import Flatpak  # noqa: E402

cat_path, filt, key = sys.argv[1:4]
with open(cat_path, encoding="utf-8") as f:
    cat = json.load(f)
rem = next(r for r in cat["remotes"] if r["name"] == "khoj-apps")
remote = rem["name"]
subprocess.run(["flatpak", "remote-delete", "--system", "--force", remote], stderr=subprocess.DEVNULL)
subprocess.run(["flatpak", "remote-add", "--system", "--title", rem["title"], "--collection-id", rem["collection_id"],
                "--filter", filt, "--gpg-import", key, remote, rem["url"]], check=True)

inst = Flatpak.Installation.new_system(None)
refs = inst.list_remote_refs_sync(remote, None)
apps = {r.get_name() for r in refs if r.get_kind() == Flatpak.RefKind.APP and r.get_arch() == "x86_64"}
runtimes = {f"{r.get_name()}/{r.get_arch()}/{r.get_branch()}": r for r in refs if r.get_kind() == Flatpak.RefKind.RUNTIME}
want = {a["id"] for a in cat["apps"] if a.get("remote", "khoj-apps") == remote}
problems = []
for a in sorted(want - apps):
    problems.append(f"{a}: not visible through the filter")
for a in sorted(apps - want):
    problems.append(f"{a}: visible but not in the catalog (the filter lets too much through)")
for a in cat["apps"]:
    if a["id"] not in want:
        continue
    rt = a.get("runtime")
    if rt and rt not in runtimes:
        problems.append(f"{a['id']}: its runtime {rt} is filtered out")
print(f"{len(apps)} apps and {len(runtimes)} runtimes visible through the filter")
for ref, info in (cat.get("runtimes") or {}).items():
    r = runtimes.get(ref)
    if r is None:
        continue
    info["download_size"] = int(r.get_download_size())
    info["installed_size"] = int(r.get_installed_size()) or info.get("installed_size", 0)
    print(f"runtime {ref}: download {info['download_size'] >> 20} MiB, installed {info['installed_size'] >> 20} MiB")
with open(cat_path, "w", encoding="utf-8") as f:
    json.dump(cat, f, ensure_ascii=False, indent=1)
for p in problems:
    print("problem:", p)
sys.exit(1 if problems else 0)
