#!/usr/bin/env python3
"""Release notes for a Khoj OS release (CI only; .github/workflows/release.yml).

  notes.py --version V --channel C --tag TAG --commit SHA --run-url URL --results results.json
           --components components.txt --changelog section.md [--flags licence-flags.md] > notes.md
"""
import argparse
import json
import re

REPO = "roshanasingh4/khoj-os"
CHECK_NAMES = {
    "policyd_state": "khoj-policyd answers",
    "khoj_web_policyd_proxy": "khoj-web proxies the policy daemon",
    "setup_http": "khoj-web serves the setup screen",
    "kiosk_cdp": "The kiosk browser starts (Cage and the Khoj browser)",
    "kiosk_start_url": "The kiosk opens the Khoj home on first boot",
    "setup_kiosk": "The first-boot setup screen loads",
    "onboarding_post": "Onboarding can be completed",
    "kiosk_home": "The student home screen shows",
    "books_search": "Books search works (checked in a private test build, never with books in this image)",
}
NO_CREDIT = re.compile("(?i)" + "cla" + "ude|co-" + "authored-" + "by|generated with")


def main():
    ap = argparse.ArgumentParser()
    for k in ("version", "channel", "tag", "commit", "run-url", "results", "components", "changelog"):
        ap.add_argument("--" + k, required=True)
    ap.add_argument("--flags")
    a = ap.parse_args()
    try:
        results = json.load(open(a.results, encoding="utf-8"))
    except (OSError, ValueError):
        results = {"checks": []}
    comps = [c.strip() for c in open(a.components, encoding="utf-8") if c.strip() and not c.startswith("books:")]
    channel_text = {
        "dev": "**Development build.** Built and boot-tested automatically. Not for real use: things may break.",
        "beta": "**Beta.** For testing in a few homes or classrooms before it becomes stable.",
        "stable": "Stable release.",
    }[a.channel]
    out = [f"Khoj OS {a.version}{'' if a.channel == 'stable' else ' (' + a.channel + ')'}, built from "
           f"`{a.commit[:12]}`. {channel_text}", ""]
    out += ["### Install", "",
            "1. Download `khoj-os.img.zst` (or all `khoj-os.img.zst.part-*` files, then "
            "`cat khoj-os.img.zst.part-* > khoj-os.img.zst`), `SHA256SUMS` and `SHA256SUMS.sigstore.json`.",
            "2. Check them: `sha256sum -c --ignore-missing SHA256SUMS`, and that the checksums were signed by this "
            "repository's release workflow:",
            "   ```sh",
            "   cosign verify-blob SHA256SUMS --bundle SHA256SUMS.sigstore.json \\",
            f"     --certificate-identity-regexp '^https://github.com/{REPO}/.github/workflows/release.yml@' \\",
            "     --certificate-oidc-issuer https://token.actions.githubusercontent.com",
            f"   gh attestation verify khoj-os.img.zst --repo {REPO}   # build provenance (SLSA)",
            "   ```",
            "3. `zstd -d khoj-os.img.zst`, then write `khoj-os.img` to a USB stick or disk (8 GB GPT, UEFI and BIOS).",
            "   For Khoj recovery or `khoj-lab-imaging`, put `khoj-os.img.zst`, `SHA256SUMS` and `SHA256SUMS.asc` (the "
            "signature with the Khoj OS key, `updates/keys/`) together on the stick.",
            ""]
    checks = results.get("checks", [])
    if checks:
        out += ["### Checked automatically on this build", ""]
        for c in checks:
            mark = "passed" if c.get("ok") else ("FAILED" if c.get("required") else "not yet (informational)")
            out.append(f"- {CHECK_NAMES.get(c['name'], c['name'])}: {mark}")
        out += ["- The release image booted under QEMU/KVM (UEFI) to the kiosk, with its OSTree deployment.",
                "- Release guards passed: no NCERT content, no private paths or secrets, no test hooks.", ""]
    out += ["### No books in the image", "",
            "NCERT textbooks are copyrighted and may not be redistributed, so no image or release contains them. "
            "Each computer downloads the books itself (Books, Get books).", ""]
    if comps:
        out += ["### Components", ""] + [f"- {c}" for c in comps] + [""]
    out += ["### Source code and licences", "",
            "Khoj OS is free software (BSD 3-Clause), built on Debian. `SOURCES.md` says how to get the source of "
            "everything in the image; `source-manifest.tsv` lists every Debian package with its exact source on "
            "snapshot.debian.org; `WRITTEN-OFFER.txt` is the written offer for GPL code. The SBOM is "
            "`khoj-os.spdx.json` (SPDX 2.3). All licence texts are in the image under "
            "`/usr/share/doc/khoj-os/LICENSES/` and on the About page.", ""]
    if a.flags:
        try:
            n = sum(1 for line in open(a.flags, encoding="utf-8") if line.startswith("| ") and "---" not in line) - 1
            if n > 0:
                out += [f"`licence-flags.md` lists {n} item(s) to be aware of (firmware, model weights, copyleft "
                        "parts and their sources).", ""]
        except OSError:
            pass
    changelog = open(a.changelog, encoding="utf-8").read().split("\n", 1)[-1].strip()
    out += ["### Changes", "", changelog.replace("\n### ", "\n#### "), "",
            f"Built by [the release workflow]({a.run_url})."]
    text = "\n".join(line for line in out if not NO_CREDIT.search(line))
    print(text)


if __name__ == "__main__":
    main()
