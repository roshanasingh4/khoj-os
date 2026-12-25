#!/usr/bin/env python3
"""Adds Khoj OS's own components and the non-Debian parts to syft's SPDX JSON SBOM of the image (CI only).

  sbom.py --in syft.spdx.json --third-party third-party.tsv --components "web policyd ..." \
          --version V --tag TAG --commit SHA --out khoj-os.spdx.json

syft finds the Debian packages (dpkg database), Go modules in our binaries, and Python and npm packages it can see.
This adds one package per Khoj OS component (BSD-3-Clause, at the release tag) and one per third-party.tsv row
that is in the image, so the SBOM covers both the rootfs packages and our components.
"""
import argparse
import json
import re

REPO = "https://github.com/roshanasingh4/khoj-os"
LICENSE_REF = re.compile(r"LicenseRef-[A-Za-z0-9.-]+")


def spdx_id(s):
    return "SPDXRef-Khoj-" + re.sub(r"[^A-Za-z0-9.-]", "-", s)


def read_tsv(path):
    with open(path, encoding="utf-8") as f:
        header = f.readline().rstrip("\n").split("\t")
        return [dict(zip(header, line.rstrip("\n").split("\t"))) for line in f if line.strip()]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--in", dest="src", required=True)
    ap.add_argument("--third-party", required=True)
    ap.add_argument("--components", default="")
    ap.add_argument("--version", required=True)
    ap.add_argument("--tag", required=True)
    ap.add_argument("--commit", required=True)
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    with open(a.src, encoding="utf-8") as f:
        doc = json.load(f)
    doc["name"] = f"khoj-os-{a.version}"
    roots = list(doc.get("documentDescribes") or [])
    roots += [r["relatedSpdxElement"] for r in doc.get("relationships", [])
              if r.get("spdxElementId") == "SPDXRef-DOCUMENT" and r.get("relationshipType") == "DESCRIBES"]
    root = roots[0] if roots else "SPDXRef-DOCUMENT"
    pkgs = doc.setdefault("packages", [])
    rels = doc.setdefault("relationships", [])
    extracted = {e["licenseId"]: e for e in doc.get("hasExtractedLicensingInfos", [])}
    have = {p["SPDXID"] for p in pkgs}

    def add(pid, name, version, location, licence, comment, purl=None):
        if pid in have:
            return
        have.add(pid)
        p = {"name": name, "SPDXID": pid, "versionInfo": version, "downloadLocation": location or "NOASSERTION",
             "filesAnalyzed": False, "licenseConcluded": "NOASSERTION", "licenseDeclared": licence or "NOASSERTION",
             "copyrightText": "NOASSERTION", "comment": comment}
        if purl:
            p["externalRefs"] = [{"referenceCategory": "PACKAGE-MANAGER", "referenceType": "purl",
                                  "referenceLocator": purl}]
        pkgs.append(p)
        rels.append({"spdxElementId": root, "relationshipType": "CONTAINS", "relatedSpdxElement": pid})
        for ref in LICENSE_REF.findall(licence or ""):
            extracted.setdefault(ref, {"licenseId": ref, "name": ref,
                                       "extractedText": "See /usr/share/doc/khoj-os/LICENSES/ in the image."})

    for c in a.components.split():
        add(spdx_id("component-" + c), f"khoj-os-{c}", a.version, f"git+{REPO}@{a.commit}#{c}", "BSD-3-Clause",
            f"Khoj OS component {c}/, built from the release tag {a.tag}.",
            f"pkg:github/roshanasingh4/khoj-os@{a.tag}#{c}")
    for t in read_tsv(a.third_party):
        version = t.get("version", "")
        if t.get("terms") == "restricted" or version in ("", "not in this image", "none"):
            continue
        if t.get("id") == "khoj-os":
            continue
        loc = t.get("source", "").split(" ")[0]
        add(spdx_id(t["id"]), t.get("name", t["id"]), version, loc if loc.startswith("http") else "NOASSERTION",
            t.get("licence", ""), f"{t.get('kind', '')}: {t.get('notes', '')}".strip(": "))
    if extracted:
        doc["hasExtractedLicensingInfos"] = list(extracted.values())
    with open(a.out, "w", encoding="utf-8") as f:
        json.dump(doc, f, indent=1)
    print(f"sbom: {len(pkgs)} packages")


if __name__ == "__main__":
    main()
