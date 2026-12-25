#!/usr/bin/env python3
"""Khoj OS release versions (CI only; see release/README.md).

Versions are YYYY.MM.patch (UTC year and month of the release, patch counting up from 0 within the month across every
channel). Tags: stable vYYYY.MM.patch, beta vYYYY.MM.patch-beta, dev vYYYY.MM.patch-dev.

  version.py next CHANNEL            prints shell lines: version=, tag=, image_version=, prerelease=, previous_tag=
  version.py previous CHANNEL [TAG]  the newest tag on CHANNEL (older than TAG if given), or nothing
  version.py check VERSION CHANNEL   exits 1 if VERSION or CHANNEL is malformed
"""
import datetime
import re
import subprocess
import sys

CHANNELS = ("dev", "beta", "stable")
TAG = re.compile(r"^v(\d{4})\.(\d{2})\.(\d+)(?:-(dev|beta))?$")
VERSION = re.compile(r"^\d{4}\.(0[1-9]|1[0-2])\.(0|[1-9]\d*)$")


def tags():
    out = subprocess.run(["git", "tag", "-l", "v*"], capture_output=True, text=True, check=True).stdout
    found = []
    for t in out.split():
        m = TAG.match(t)
        if m:
            found.append((int(m[1]), int(m[2]), int(m[3]), m[4] or "stable", t))
    return sorted(found)


def tag_for(version, channel):
    return f"v{version}" if channel == "stable" else f"v{version}-{channel}"


def image_version(version, channel):
    return version if channel == "stable" else f"{version}-{channel}"


def previous(channel, before=None):
    best = None
    limit = None
    if before:
        m = TAG.match(before)
        if m:
            limit = (int(m[1]), int(m[2]), int(m[3]))
    for y, mo, p, ch, t in tags():
        if ch != channel or (limit and (y, mo, p) >= limit):
            continue
        best = t
    return best


def main(argv):
    if len(argv) < 2:
        print(__doc__, file=sys.stderr)
        return 2
    cmd = argv[1]
    if cmd == "check":
        ok = len(argv) == 4 and VERSION.match(argv[2]) and argv[3] in CHANNELS
        return 0 if ok else 1
    channel = argv[2] if len(argv) > 2 else ""
    if channel not in CHANNELS:
        print(f"version.py: channel must be one of {', '.join(CHANNELS)}", file=sys.stderr)
        return 2
    if cmd == "previous":
        p = previous(channel, argv[3] if len(argv) > 3 else None)
        if p:
            print(p)
        return 0
    if cmd != "next":
        print(__doc__, file=sys.stderr)
        return 2
    now = datetime.datetime.now(datetime.timezone.utc)
    used = [p for y, mo, p, _ch, _t in tags() if (y, mo) == (now.year, now.month)]
    patch = max(used) + 1 if used else 0
    version = f"{now.year:04d}.{now.month:02d}.{patch}"
    print(f"version={version}")
    print(f"tag={tag_for(version, channel)}")
    print(f"image_version={image_version(version, channel)}")
    print(f"prerelease={'false' if channel == 'stable' else 'true'}")
    print(f"previous_tag={previous(channel) or ''}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
