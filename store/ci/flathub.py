#!/usr/bin/env python3
"""Flathub metadata for the Khoj Apps catalog (GitHub Actions only; run with python3 -I).

  flathub.py meta CATALOG OUTDIR       fetch each app's AppStream data, icon and screenshots from Flathub's API and
                                       write OUTDIR/catalog.json (the curated catalog plus sizes, runtime, version,
                                       description, developer) with OUTDIR/icons/ and OUTDIR/shots/
  flathub.py licences CATALOG [OUT]    the licence check: every app must exist on Flathub, not be end-of-life, carry
                                       exactly the licence recorded in the catalog, and be free software unless the
                                       catalog records a reviewed exception; its content rating must suit the ages
                                       given. Writes a Markdown report to OUT (or stdout). Exit 1 on any failure.

Only public Flathub endpoints are used, with a generic User-Agent. Nothing about the device or user is sent.
"""
import html
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request

API = "https://flathub.org/api/v2"
UA = "khoj-os-store-ci/1"
MAX_SHOTS = 4
CATEGORIES = {"khoj", "maths", "science", "languages", "art", "coding", "tools"}
# OARS levels, and the youngest age each level of any attribute is fine for (a simplified OARS-to-age map).
LEVEL_AGE = {"none": 0, "mild": 3, "moderate": 13, "intense": 18}


def get(url, binary=False, tries=4):
    for i in range(tries):
        try:
            req = urllib.request.Request(url, headers={"User-Agent": UA})
            with urllib.request.urlopen(req, timeout=60) as r:
                data = r.read()
            return data if binary else json.loads(data.decode("utf-8"), strict=False)
        except urllib.error.HTTPError as e:
            if e.code == 404:
                return None
            err = e
        except Exception as e:  # network blips on the runner
            err = e
        time.sleep(2 + 3 * i)
    raise RuntimeError(f"{url}: {err}")


def load(path):
    with open(path, encoding="utf-8") as f:
        cat = json.load(f)
    ids = [a["id"] for a in cat["apps"]]
    if len(ids) != len(set(ids)):
        sys.exit("catalog: duplicate app ids")
    for a in cat["apps"]:
        if not re.fullmatch(r"[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+){2,}", a["id"]):
            sys.exit(f"catalog: bad id {a['id']}")
        bad = set(a["categories"]) - CATEGORIES
        if bad or not a["categories"]:
            sys.exit(f"catalog: {a['id']}: bad categories {sorted(bad)}")
        if not (a["summary"].get("en") and a["summary"].get("hi")):
            sys.exit(f"catalog: {a['id']}: needs an English and a Hindi summary")
        if a["offline"] not in ("yes", "partly"):
            sys.exit(f"catalog: {a['id']}: offline must be yes or partly")
        if a["offline"] == "partly" and not a.get("offline_note"):
            sys.exit(f"catalog: {a['id']}: offline partly needs an offline_note")
    return cat


def blocks(desc):
    """AppStream description markup (p, ul/ol, li, em, code) to [{"p": text} | {"ul": [text]}]."""
    out = []
    desc = desc or ""
    for m in re.finditer(r"<(p|ul|ol)>(.*?)</\1>", desc, re.S):
        tag, body = m.group(1), m.group(2)
        clean = lambda s: re.sub(r"\s+", " ", html.unescape(re.sub(r"<[^>]+>", "", s))).strip()
        if tag == "p":
            t = clean(body)
            if t:
                out.append({"p": t})
        else:
            items = [clean(li) for li in re.findall(r"<li>(.*?)</li>", body, re.S)]
            items = [i for i in items if i]
            if items:
                out.append({"ul": items})
    return out[:8]


def pick_shot(shot):
    """The screenshot size closest to 752 px wide (enough for a 1366 px screen, small on disk)."""
    best, score = None, None
    for s in shot.get("sizes") or []:
        try:
            w = int(s["width"])
        except (KeyError, ValueError):
            continue
        sc = abs(w - 752) + (0 if w >= 600 else 2000)
        if score is None or sc < score:
            best, score = s["src"], sc
    return best


def ext_of(url):
    e = os.path.splitext(url.split("?")[0])[1].lower()
    return e if e in (".png", ".jpg", ".jpeg", ".webp") else ".png"


def oars_age(appstream):
    """The youngest age Flathub's content rating suits: its own minimumAge when it gives one; otherwise from the
    levels, where "unknown" (the app did not say) counts as no rating rather than the worst case."""
    det = (appstream.get("content_rating_details") or {}).get("en_US") or {}
    if isinstance(det.get("minimumAge"), int):
        return det["minimumAge"]
    age = 0
    for c in det.get("categories") or []:
        age = max(age, LEVEL_AGE.get(c.get("level") or "none", 0))
    return age


def rating_reasons(appstream):
    det = (appstream.get("content_rating_details") or {}).get("en_US") or {}
    return [f"{c.get('id')}: {c.get('description')}" for c in det.get("categories") or []
            if c.get("level") in ("moderate", "intense")]


def cmd_meta(src, outdir):
    cat = load(src)
    os.makedirs(os.path.join(outdir, "icons"), exist_ok=True)
    os.makedirs(os.path.join(outdir, "shots"), exist_ok=True)
    runtimes = {}
    for a in cat["apps"]:
        aid = a["id"]
        if a.get("remote", "khoj-apps") != "khoj-apps":
            continue  # Made by Khoj: metadata comes with the app (store/made-by-khoj/)
        st = get(f"{API}/appstream/{aid}")
        sm = get(f"{API}/summary/{aid}")
        if not st or "name" not in st or not sm:
            print(f"warning: {aid}: not on Flathub", file=sys.stderr)
            continue
        meta = sm.get("metadata") or {}
        a["name"] = st["name"]
        a["developer"] = st.get("developer_name") or ""
        a["description"] = blocks(st.get("description"))
        a["licence_flathub"] = st.get("project_license") or ""
        a["licence_free"] = bool(st.get("is_free_license"))
        a["download_size"] = int(sm.get("download_size") or 0)
        a["installed_size"] = int(sm.get("installed_size") or 0)
        a["runtime"] = meta.get("runtime") or ""
        a["network"] = "network" in ((meta.get("permissions") or {}).get("shared") or [])
        rel = st.get("releases") or []
        a["version"] = (rel[0].get("version") if rel else "") or ""
        a["homepage"] = (st.get("urls") or {}).get("homepage") or ""
        a["oars_age"] = oars_age(st)
        if a["runtime"] and a["runtime"] not in runtimes:
            runtimes[a["runtime"]] = {
                "name": meta.get("runtimeName") or a["runtime"].split("/")[0],
                "installed_size": int(meta.get("runtimeInstalledSize") or 0),
                "download_size": 0,
            }
        icon = st.get("icon")
        if icon:
            p = f"icons/{aid}{ext_of(icon)}"
            with open(os.path.join(outdir, p), "wb") as f:
                f.write(get(icon, binary=True))
            a["icon"] = p
        shots = []
        for i, sh in enumerate((st.get("screenshots") or [])[:MAX_SHOTS]):
            url = pick_shot(sh)
            if not url:
                continue
            p = f"shots/{aid}-{i + 1}{ext_of(url)}"
            with open(os.path.join(outdir, p), "wb") as f:
                f.write(get(url, binary=True))
            shots.append(p)
        a["screenshots"] = shots
        print(f"{aid}: {a['name']}, {a['licence_flathub']}, {a['download_size'] // 1024} KiB, {len(shots)} screenshots")
    cat["runtimes"] = runtimes
    cat["generated"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    with open(os.path.join(outdir, "catalog.json"), "w", encoding="utf-8") as f:
        json.dump(cat, f, ensure_ascii=False, indent=1)


def cmd_licences(src, out=None):
    cat = load(src)
    rows, failed = [], 0
    for a in cat["apps"]:
        aid, want = a["id"], a["licence"]
        if a.get("remote", "khoj-apps") != "khoj-apps":
            ok = bool(want)
            failed += not ok
            rows.append(f"| {'ok' if ok else 'FAIL'} | `{aid}` | `{want}` | Made by Khoj | {a['ages']}+ | {'' if ok else 'no licence'} |")
            continue
        st = get(f"{API}/appstream/{aid}")
        problems = []
        if not st or "name" not in st:
            problems.append("not on Flathub")
            got, free, age = "?", False, 0
        else:
            got, free, age = st.get("project_license") or "", bool(st.get("is_free_license")), oars_age(st)
            if st.get("is_eol"):
                problems.append("end of life")
            if got != want:
                problems.append(f"licence changed to {got!r} (catalog says {want!r}): review it, then update the catalog")
            if not free and not a.get("licence_exception"):
                problems.append("not free software, and the catalog records no reviewed exception")
            if not free and not a.get("licence_note"):
                problems.append("not free software: needs a licence_note for the app page")
            if age > a["ages"] and not a.get("rating_exception"):
                why = "; ".join(rating_reasons(st))
                problems.append(f"content rating suits ages {age}+ ({why}), catalog says {a['ages']}+: "
                                "raise the age, or record a reviewed rating_exception")
        ok = not problems
        failed += not ok
        kind = "free software" if free else ("exception: " + a.get("licence_exception", "")[:60] + "…" if a.get("licence_exception") else "not free")
        rows.append(f"| {'ok' if ok else 'FAIL'} | `{aid}` | `{got}` | {kind} | {a['ages']}+ | {'; '.join(problems)} |")
    report = "\n".join([
        "### Khoj Apps licence check", "",
        f"{len(cat['apps'])} apps, {failed} failing.", "",
        "| | App | Licence on Flathub | Kind | Ages | Problems |", "|---|---|---|---|---|---|", *rows, ""])
    if out:
        with open(out, "a", encoding="utf-8") as f:
            f.write(report)
    print(report)
    return 1 if failed else 0


if __name__ == "__main__":
    if len(sys.argv) >= 4 and sys.argv[1] == "meta":
        cmd_meta(sys.argv[2], sys.argv[3])
    elif len(sys.argv) >= 3 and sys.argv[1] == "licences":
        sys.exit(cmd_licences(sys.argv[2], sys.argv[3] if len(sys.argv) > 3 else None))
    else:
        sys.exit(__doc__)
