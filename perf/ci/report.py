#!/usr/bin/env python3
"""Turn perf/ci/bench.mjs's raw.json into report.json and summary.md, and check perf/budgets.json.

Memory "used" is MemTotal - MemAvailable (what the kernel could not hand to a new program without swapping), in MiB.
zram's compressed pages are kernel memory, so they are inside "used" too.

Exit status: 1 if a budget with "enforce": true is over (or could not be measured), else 0. Budgets that are not
enforced yet print a GitHub warning instead.
"""
import argparse
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PERF = os.path.dirname(HERE)


def sections(text):
    out, cur = {}, None
    for line in (text or "").splitlines():
        if line.startswith("@@ "):
            cur = line[3:].split()[0]
            out.setdefault(cur, [])
        elif cur:
            out[cur].append(line)
    return out


def kv_kib(lines):
    d = {}
    for line in lines:
        m = re.match(r"(\w+(?:\(\w+\))?):\s+(\d+)", line)
        if m:
            d[m.group(1)] = int(m.group(2))
    return d


def mib(kib):
    return None if kib is None else round(kib / 1024, 1)


def unit_name(path):
    # system.slice/khoj-web.service/ -> khoj-web.service
    parts = [p for p in path.split("/") if p]
    return parts[-1] if parts else path


def classify(comm, args):
    a = args or ""
    if "/opt/khoj/" in a or "/usr/lib/opt/khoj/" in a:
        m = re.search(r"--type=([\w-]+)", a)
        kind = m.group(1) if m else "browser"
        if kind == "renderer" and "--extension-process" in a:
            kind = "extension"
        return "browser:" + kind
    if "llama-server" in comm or "llama-server" in a:
        return "llama-server"
    return comm


def parse_snap(text):
    s = sections(text)
    if not s:
        return None
    mem = kv_kib(s.get("meminfo", []))
    total, avail = mem.get("MemTotal"), mem.get("MemAvailable")
    swap_used = (mem.get("SwapTotal", 0) - mem.get("SwapFree", 0)) if "SwapTotal" in mem else None
    snap = {
        "uptime_s": None,
        "mem_total_mib": mib(total),
        "used_mib": mib(total - avail) if total and avail is not None else None,
        "available_mib": mib(avail),
        "free_mib": mib(mem.get("MemFree")),
        "cached_mib": mib(mem.get("Cached")),
        "shmem_mib": mib(mem.get("Shmem")),
        "anon_mib": mib((mem.get("Active(anon)", 0) + mem.get("Inactive(anon)", 0))),
        "swap_used_mib": mib(swap_used),
    }
    t = s.get("time", [])
    if len(t) >= 2:
        snap["uptime_s"] = float(t[1].split()[0])
    vm = {}
    for line in s.get("vmstat", []):
        p = line.split()
        if len(p) == 2:
            vm[p[0]] = int(p[1])
    snap["vmstat"] = vm
    zram = []
    for line in s.get("zram", []):
        p = line.split()
        # name disksize algos orig_data compr_data mem_used mem_limit mem_used_max same_pages pages_compacted ...
        if len(p) >= 9:
            algo = re.search(r"\[(\w+)\]", p[2])
            zram.append({"dev": p[0], "disksize_mib": mib(int(p[1]) // 1024), "algo": algo.group(1) if algo else p[2],
                         "orig_mib": mib(int(p[3]) // 1024), "compr_mib": mib(int(p[4]) // 1024),
                         "mem_used_mib": mib(int(p[5]) // 1024), "mem_used_max_mib": mib(int(p[7]) // 1024)})
    snap["zram"] = zram
    snap["swaps"] = s.get("swaps", [])
    psi = {}
    for line in s.get("psi", []):
        p = line.split()
        if len(p) >= 3:
            psi[f"{p[0]}_{p[1]}_avg10"] = float(p[2].split("=")[1])
    snap["psi"] = psi
    cg = {}
    for line in s.get("cgroups", []):
        p = line.split()
        if len(p) >= 5:
            def num(x):
                return int(x) if x.isdigit() else None
            cur, peak, swp = num(p[1]), num(p[2]), num(p[3])
            cg[unit_name(p[0])] = {"current_mib": mib(cur // 1024) if cur is not None else None,
                                   "peak_mib": mib(peak // 1024) if peak is not None else None,
                                   "swap_mib": mib(swp // 1024) if swp is not None else None,
                                   "oom_kill": num(p[4])}
    snap["cgroups"] = cg
    procs, groups, clk = [], {}, 100
    for line in s.get("procs", []):
        if line.startswith("clk_tck "):
            clk = int(line.split()[1])
            continue
        p = line.split(None, 7)
        if len(p) < 7 or not p[3].isdigit():
            continue
        pid, uid, st, pss, rss, swp, comm = p[:7]
        args = p[7] if len(p) > 7 else ""
        kind = classify(comm, args)
        procs.append({"pid": int(pid), "kind": kind, "pss_kib": int(pss), "swap_kib": int(swp) if swp.isdigit() else 0,
                      "start_s": int(st) / clk if st.isdigit() else None})
        g = groups.setdefault(kind, {"n": 0, "pss_kib": 0, "swap_kib": 0})
        g["n"] += 1
        g["pss_kib"] += int(pss)
        g["swap_kib"] += int(swp) if swp.isdigit() else 0
    browser = [x for x in procs if x["kind"].startswith("browser:")]
    snap["browser_pss_mib"] = mib(sum(x["pss_kib"] for x in browser))
    snap["browser_processes"] = len(browser)
    snap["browser_start_s"] = min((x["start_s"] for x in browser if x["start_s"] is not None), default=None)
    snap["top"] = sorted(({"name": k, "n": v["n"], "pss_mib": mib(v["pss_kib"]), "swap_mib": mib(v["swap_kib"])}
                          for k, v in groups.items()), key=lambda x: -x["pss_mib"])[:15]
    snap["oom_lines"] = [x for x in s.get("oom", []) if x.strip()]
    rs = {}
    for line in s.get("restarts", []):
        p = line.split()
        if len(p) >= 2:
            rs[p[0]] = {"restarts": int(p[1]) if p[1].isdigit() else None, "state": p[2] if len(p) > 2 else None}
    snap["units"] = rs
    snap["failed_units"] = [x.split()[0] for x in s.get("failed", []) if x.strip()]
    snap["sysctl"] = dict(x.split(None, 1) for x in s.get("sysctl", []) if len(x.split(None, 1)) == 2)
    snap["oomd"] = (s.get("oomd") or ["?"])[0]
    return snap


def dur(txt):
    """'1min 2.345s' / '812ms' / '3.2s' -> seconds."""
    total, found = 0.0, False
    for v, u in re.findall(r"([\d.]+)\s*(min|ms|s|us|µs)\b", txt):
        found = True
        total += float(v) * {"min": 60, "s": 1, "ms": 1e-3, "us": 1e-6, "µs": 1e-6}[u]
    return round(total, 2) if found else None


def parse_analyze(text):
    s = sections(text)
    out = {"raw": (s.get("analyze") or [""])[:3]}
    line = " ".join(s.get("analyze", []))
    m = re.search(r"Startup finished in (.*?)= ([^\n]+?)(?:\s+graphical|\s+multi-user|$)", line)
    if m:
        for part in m.group(1).split("+"):
            pm = re.match(r"\s*(.+?)\s+\((\w[\w ]*)\)", part.strip())
            if pm:
                out[pm.group(2).strip().replace(" ", "_") + "_s"] = dur(pm.group(1))
        out["total_s"] = dur(m.group(2))
    g = re.search(r"graphical\.target reached after (.+?) in userspace", line)
    if g:
        out["graphical_target_s"] = dur(g.group(1))
    out["blame"] = []
    for b in s.get("blame", []):
        bm = re.match(r"\s*(.+?)\s+(\S+\.(?:service|mount|socket|target|swap|timer|scope))$", b)
        # The boot report waits for the browser on purpose; device units only mirror udev.
        if bm and bm.group(2) != "khoj-boot-report.service" and len(out["blame"]) < 15:
            out["blame"].append({"unit": bm.group(2), "s": dur(bm.group(1))})
    out["critical_chain"] = [x for x in s.get("chain", []) if x.strip()][:25]
    sysl = s.get("system", [])
    out["kernel"] = sysl[0] if sysl else None
    out["cpus"] = sysl[1] if len(sysl) > 1 else None
    out["cpu_model"] = sysl[3].split(":", 1)[-1].strip() if len(sysl) > 3 else None
    return out


def boot_report(step, since_host_s=0.0):
    if not step:
        return None
    a = parse_analyze(step.get("analyze", ""))
    snap = parse_snap(step.get("snap", "")) or {}
    k = step.get("kiosk") or {}
    kernel_start = 0.0  # uptime counts from the kernel's start; firmware and GRUB are not included
    r = {
        "kernel_s": a.get("kernel_s"), "initrd_s": a.get("initrd_s"), "userspace_s": a.get("userspace_s"),
        "systemd_total_s": a.get("total_s"), "graphical_target_s": None,
        "browser_start_s": snap.get("browser_start_s"),
        "kiosk_page_start_s": rnd(k.get("page_start_s")), "kiosk_fcp_s": rnd(k.get("fcp_s")),
        "kiosk_ready_s": rnd(k.get("load_s")), "kiosk_url_path": url_path(k.get("url")),
        "host_marker_s": rnd(((step.get("marker") or {}).get("host_s") or 0) - since_host_s)
        if (step.get("marker") or {}).get("host_s") is not None else None,
        "marker_ok": (step.get("marker") or {}).get("ok"),
        "blame": a.get("blame"), "critical_chain": a.get("critical_chain"),
        "restart_loops": [x.strip() for x in sections(step.get("bootlog", "")).get("restart_loops", []) if x.strip()],
        "failed_units": [x.split()[0] for x in sections(step.get("bootlog", "")).get("failed", []) if x.strip()],
        "boot_report": (step.get("marker") or {}).get("report"),
        "kernel": a.get("kernel"), "cpu_model": a.get("cpu_model"), "systemd_analyze": a.get("raw"),
    }
    if a.get("graphical_target_s") is not None:
        # "graphical.target reached after X in userspace": add kernel and initrd to count from the kernel's start.
        r["graphical_target_s"] = round(kernel_start + (a.get("kernel_s") or 0) + (a.get("initrd_s") or 0)
                                        + a["graphical_target_s"], 2)
    return r


def rnd(x, n=2):
    return None if x is None else round(x, n)


def url_path(u):
    if not u:
        return None
    m = re.match(r"\w+://[^/]+(/[^?#]*)?", u)
    return (m.group(1) or "/") if m else u[:40]


def mem_brief(snap):
    if not snap:
        return None
    keys = ["used_mib", "available_mib", "free_mib", "cached_mib", "shmem_mib", "anon_mib", "swap_used_mib",
            "browser_pss_mib", "browser_processes", "zram", "psi", "top"]
    out = {k: snap.get(k) for k in keys}
    out["units"] = {k: v for k, v in (snap.get("cgroups") or {}).items()
                    if k.startswith("khoj") or k in ("session-1.scope",)}
    return out


def samples(text):
    rows = []
    for line in sections(text).get("samples", []):
        p = line.split()
        if len(p) >= 6:
            up, t, a, st, sf, z = float(p[0]), int(p[1]), int(p[2]), int(p[3]), int(p[4]), int(p[5])
            rows.append({"t": up, "used_mib": mib(t - a), "swap_used_mib": mib(st - sf), "zram_mib": round(z / 2**20, 1)})
    return rows


def window(rows, t0, t1):
    return [r for r in rows if (t0 is None or r["t"] >= t0) and (t1 is None or r["t"] <= t1)]


def peak(rows, key):
    vals = [r[key] for r in rows if r.get(key) is not None]
    return max(vals) if vals else None


def get(d, path):
    for k in path.split("."):
        if isinstance(d, list):
            d = next((x for x in d if x.get("name") == k), None)
        elif isinstance(d, dict):
            d = d.get(k)
        else:
            return None
        if d is None:
            return None
    return d


def build(raw, vm):
    st = raw.get("steps", {})
    rep = {"schema": 1, "commit": os.environ.get("GITHUB_SHA", "")[:12] or None,
           "run_url": os.environ.get("RUN_URL"), "date": raw.get("started"), "vm": vm,
           "errors": raw.get("errors", [])}
    rep["boot"] = {"first": boot_report(st.get("boot1")),
                   "second": boot_report(st.get("boot2"), st.get("reboot_host_s") or 0.0)}
    rep["onboarding"] = st.get("onboarding")
    idle = parse_snap((st.get("idle") or {}).get("snap"))
    books_snap = parse_snap((st.get("books_search") or {}).get("snap"))
    final = parse_snap((st.get("final") or {}).get("snap"))
    tut = st.get("tutor") or {}
    gen = parse_snap((tut.get("cold") or {}).get("snap_generating"))
    rows = samples(st.get("samples", ""))
    books_t = books_snap.get("uptime_s") if books_snap else None
    tutor_rows = window(rows, books_t, None)
    rep["memory"] = {
        "idle": mem_brief(idle),
        "after_apps": mem_brief(parse_snap(st.get("apps_snap"))),
        "books_search": mem_brief(books_snap),
        "tutor_generating": mem_brief(gen),
        "tutor_peak_used_mib": peak(tutor_rows, "used_mib"),
        "books_tutor_peak_used_mib": peak(rows, "used_mib"),
        "peak_swap_used_mib": peak(rows, "swap_used_mib"),
        "final": mem_brief(final),
        "samples": len(rows),
    }
    bs = st.get("books_search") or {}
    rep["books_search"] = {"results": bs.get("results"), "search_ms": bs.get("search_ms"), "error": bs.get("error")}

    def ask(a):
        if not a:
            return None
        keep = ["http", "ttft_ms", "done_ms", "refused", "reason", "model", "passages_used", "citations",
                "timings", "answer_chars", "error", "events"]
        return {k: a.get(k) for k in keep}
    rep["tutor"] = {"cold": ask(tut.get("cold")), "warm": ask(tut.get("warm")),
                    "status": (tut.get("status_after") or {}).get("body")}
    rep["apps"] = [{k: a.get(k) for k in ("name", "ok", "status", "load_ms", "ready_ms", "idle_ms", "error")}
                   | {"nav": {k: v for k, v in (a.get("nav") or {}).items() if k != "final_url"},
                      "final_path": url_path((a.get("nav") or {}).get("final_url"))}
                   for a in st.get("apps", [])]
    z = (final or {}).get("zram") or []
    rep["zram"] = {"devices": z, "peak_mem_used_mib": max((d.get("mem_used_max_mib") or 0 for d in z), default=None),
                   "peak_sampled_mib": peak(rows, "zram_mib"), "swappiness": (final or {}).get("sysctl", {}).get("vm.swappiness"),
                   "sysctl": (final or {}).get("sysctl")}
    cg_kills = {k: v["oom_kill"] for k, v in ((final or {}).get("cgroups") or {}).items() if v.get("oom_kill")}
    restarts = {k: v["restarts"] for k, v in ((final or {}).get("units") or {}).items() if v.get("restarts")}
    kills = ((final or {}).get("vmstat") or {}).get("oom_kill")
    crashes = (st.get("final") or {}).get("crashes") or []
    rep["oom"] = {
        "measured": final is not None,
        "fired": None if final is None else bool(kills or cg_kills or (final or {}).get("oom_lines") or crashes),
        "kernel_oom_kills": kills, "cgroup_oom_kills": cg_kills, "unit_restarts": restarts,
        "renderer_crashes": len(crashes), "log": (final or {}).get("oom_lines", [])[:20],
        "systemd_oomd": (final or {}).get("oomd"),
        "failed_units": (final or {}).get("failed_units"),
    }
    return rep


def check_budgets(rep, budgets):
    res = []
    for name, b in budgets.items():
        if name.startswith("_"):
            continue
        v = get(rep, b["metric"])
        if "max" in b:
            ok = v is not None and v <= b["max"]
            limit = f"<= {b['max']}"
        else:
            ok = v is not None and v == b["equals"]
            limit = f"== {json.dumps(b['equals'])}"
        res.append({"name": name, "metric": b["metric"], "value": v, "limit": limit, "ok": ok,
                    "enforce": bool(b.get("enforce")), "unit": b.get("unit", "")})
    return res


def fmt(v, unit=""):
    if v is None:
        return "n/a"
    if isinstance(v, bool):
        return "yes" if v else "no"
    if isinstance(v, float):
        v = round(v, 1)
    return f"{v}{(' ' + unit) if unit else ''}"


def delta(cur, base, path):
    b = get(base, path) if base else None
    c = get(cur, path)
    if not isinstance(b, (int, float)) or not isinstance(c, (int, float)) or isinstance(b, bool):
        return ""
    d = c - b
    return f" ({'+' if d >= 0 else ''}{round(d, 1)})"


def summary(rep, base):
    L = []
    w = L.append
    vm = rep["vm"]
    w("## Khoj OS performance on a 4 GB, 2-core PC (QEMU/KVM)")
    w("")
    w(f"VM: {vm.get('mem_mib')} MiB, {vm.get('cpus')} vCPUs, disk throttled to {int(vm.get('disk_bps', 0)) // 10**6} MB/s and "
      f"{vm.get('disk_iops')} IOPS, CPU quota {vm.get('cpu_quota')}. Commit `{rep.get('commit')}`."
      + (" Differences in brackets are against `perf/baseline.json`." if base else ""))
    comp = [c for c in rep.get("components") or [] if ":" in c or c.startswith("khoj-browser")]
    if rep.get("label") or comp:
        w("")
        w("; ".join(([f"**{rep['label']}**"] if rep.get("label") else []) + comp))
    if rep.get("failed_hooks"):
        w("")
        w(f"Left out (component hook failed): {', '.join(rep['failed_hooks'])}. The numbers are without them.")
    w("")
    w("### Budgets")
    w("")
    w("| Budget | Value | Limit | Result |")
    w("|---|---|---|---|")
    for b in rep["budgets"]:
        res = "pass" if b["ok"] else ("FAIL" if b["enforce"] else "over (warning)")
        w(f"| {b['name']} | {fmt(b['value'], b['unit'])}{delta(rep, base, b['metric'])} | {b['limit']} {b['unit']} | {res} |")
    w("")
    w("### Boot (seconds from the kernel's start; firmware and GRUB not included)")
    w("")
    w("| | kernel | initrd | userspace | graphical.target | browser process | kiosk page loaded | host: start or reboot to marker |")
    w("|---|---|---|---|---|---|---|---|")
    for k, label in (("first", "first boot"), ("second", "second boot (budgeted)")):
        b = rep["boot"].get(k) or {}
        w(f"| {label} | {fmt(b.get('kernel_s'))} | {fmt(b.get('initrd_s'))} | {fmt(b.get('userspace_s'))} | "
          f"{fmt(b.get('graphical_target_s'))} | {fmt(b.get('browser_start_s'))} | "
          f"{fmt(b.get('kiosk_ready_s'))}{delta(rep, base, 'boot.' + k + '.kiosk_ready_s')} | {fmt(b.get('host_marker_s'))} |")
    b2 = rep["boot"].get("second") or {}
    for k in ("first", "second"):
        b = rep["boot"].get(k) or {}
        if b.get("restart_loops"):
            w("")
            w(f"Crash-looping during the {k} boot (restarts): " + ", ".join(f"`{x}`" for x in b["restart_loops"][:8]))
        if b.get("failed_units"):
            w("")
            w(f"Failed units after the {k} boot: " + ", ".join(f"`{x}`" for x in b["failed_units"][:12]))
    if b2.get("blame"):
        w("")
        w("Slowest units on the second boot: " + ", ".join(f"`{x['unit']}` {x['s']} s" for x in b2["blame"][:8]))
    w("")
    w("### Memory (used = MemTotal - MemAvailable, MiB)")
    w("")
    w("| State | Used | Available | Swap used | Browser PSS (processes) |")
    w("|---|---|---|---|---|")
    m = rep["memory"]
    for k, label in (("idle", "idle, home screen"), ("after_apps", "home again, after opening every app"),
                     ("books_search", "Books with search open"),
                     ("tutor_generating", "tutor answering (Books open)"), ("final", "after the tutor")):
        s = m.get(k) or {}
        w(f"| {label} | {fmt(s.get('used_mib'))}{delta(rep, base, 'memory.' + k + '.used_mib')} | {fmt(s.get('available_mib'))} | "
          f"{fmt(s.get('swap_used_mib'))} | {fmt(s.get('browser_pss_mib'))} ({fmt(s.get('browser_processes'))}) |")
    w(f"| peak while the tutor answered | {fmt(m.get('tutor_peak_used_mib'))}{delta(rep, base, 'memory.tutor_peak_used_mib')} | | "
      f"{fmt(m.get('peak_swap_used_mib'))} | |")
    idle = m.get("idle") or {}
    if idle.get("top"):
        w("")
        w("Idle, by process (PSS MiB): " + ", ".join(f"{x['name']} {x['pss_mib']}" + (f" (x{x['n']})" if x["n"] > 1 else "")
                                                     for x in idle["top"][:10]))
    w("")
    w("### Tutor")
    w("")
    w("| Question | Time to first token | Whole answer | Model load | Prompt tokens/s | Tokens/s | Refused |")
    w("|---|---|---|---|---|---|---|")
    for k in ("cold", "warm"):
        a = rep["tutor"].get(k) or {}
        t = a.get("timings") or {}
        w(f"| {k} | {fmt(a.get('ttft_ms'), 'ms')}{delta(rep, base, 'tutor.' + k + '.ttft_ms')} | {fmt(a.get('done_ms'), 'ms')} | "
          f"{fmt(t.get('load_ms'), 'ms')} | {fmt(t.get('prompt_tokens_per_second'))} | {fmt(t.get('tokens_per_second'))} | "
          f"{fmt(a.get('refused'))}{(' ' + str(a.get('error'))) if a.get('error') else ''} |")
    w("")
    w("### App open times (cold, from the home screen, in the kiosk)")
    w("")
    w("| App | load event | ready | network idle | first paint | transferred | Result |")
    w("|---|---|---|---|---|---|---|")
    for a in rep["apps"]:
        n = a.get("nav") or {}
        w(f"| {a['name']} | {fmt(a.get('load_ms'), 'ms')}{delta(rep, base, 'apps.' + a['name'] + '.load_ms')} | "
          f"{fmt(a.get('ready_ms'), 'ms')} | {fmt(a.get('idle_ms'), 'ms')} | {fmt(rnd(n.get('fcp'), 0), 'ms')} | "
          f"{fmt(n.get('transfer_kb'), 'KiB')} | {'ok' if a.get('ok') else 'failed ' + str(a.get('error') or a.get('status'))} |")
    bs = rep["books_search"]
    w("")
    w(f"Books search: {fmt(bs.get('results'))} results in {fmt(bs.get('search_ms'), 'ms')} (first search: loads the model)"
      + (f", error: {bs['error']}" if bs.get("error") else "") + ".")
    w("")
    w("### zram and OOM")
    w("")
    z = rep["zram"]
    devs = ", ".join(f"{d['dev']} {d['disksize_mib']} MiB {d['algo']}, {d['orig_mib']} MiB stored in {d['mem_used_mib']} MiB"
                     for d in z.get("devices") or []) or "no zram device"
    w(f"- zram: {devs}; peak RAM used by zram {fmt(z.get('peak_mem_used_mib'))} MiB; swappiness {fmt(z.get('swappiness'))}.")
    o = rep["oom"]
    w(f"- OOM killer fired: **{fmt(o.get('fired'))}** (kernel OOM kills {fmt(o.get('kernel_oom_kills'))}, cgroup kills "
      f"{o.get('cgroup_oom_kills') or 'none'}, renderer crashes {o.get('renderer_crashes')}, unit restarts "
      f"{o.get('unit_restarts') or 'none'}, systemd-oomd {o.get('systemd_oomd')}).")
    if o.get("failed_units"):
        w(f"- Failed units: {', '.join(o['failed_units'])}")
    if rep.get("errors"):
        w("")
        w("### Bench errors")
        w("")
        for e in rep["errors"]:
            w(f"- {e}")
    return "\n".join(L) + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("raw")
    ap.add_argument("--out", default="perf-out")
    ap.add_argument("--vm", default="")
    ap.add_argument("--label", default="")
    ap.add_argument("--components", default="")
    ap.add_argument("--failed-hooks", default="")
    ap.add_argument("--budgets", default=os.path.join(PERF, "budgets.json"))
    ap.add_argument("--baseline", default=os.path.join(PERF, "baseline.json"))
    a = ap.parse_args()
    vm = {}
    for kv in filter(None, a.vm.split(",")):
        k, v = kv.split("=", 1)
        vm[k] = int(v) if v.isdigit() else v
    try:
        with open(a.raw, encoding="utf-8") as f:
            raw = json.load(f)
    except (OSError, ValueError) as e:
        raw = {"steps": {}, "errors": [f"no raw results: {e}"]}
    with open(a.budgets, encoding="utf-8") as f:
        budgets = json.load(f)
    base = None
    if os.path.exists(a.baseline):
        with open(a.baseline, encoding="utf-8") as f:
            base = json.load(f)
    rep = build(raw, vm)
    rep["label"] = a.label or None
    if a.components and os.path.exists(a.components):
        with open(a.components, encoding="utf-8") as f:
            rep["components"] = [x.strip() for x in f if x.strip()]
    rep["failed_hooks"] = []
    if a.failed_hooks and os.path.exists(a.failed_hooks):
        with open(a.failed_hooks, encoding="utf-8") as f:
            rep["failed_hooks"] = [x.strip() for x in f if x.strip()]
    rep["budgets"] = check_budgets(rep, budgets)
    os.makedirs(a.out, exist_ok=True)
    with open(os.path.join(a.out, "report.json"), "w", encoding="utf-8") as f:
        json.dump(rep, f, indent=1)
        f.write("\n")
    md = summary(rep, base)
    with open(os.path.join(a.out, "summary.md"), "w", encoding="utf-8") as f:
        f.write(md)
    print(md)
    fail = False
    for b in rep["budgets"]:
        if b["ok"]:
            continue
        msg = f"perf budget {b['name']}: {fmt(b['value'], b['unit'])}, limit {b['limit']} {b['unit']}"
        if b["enforce"]:
            print(f"::error title=perf budget::{msg}")
            fail = True
        else:
            print(f"::warning title=perf budget::{msg} (warning until this budget is enforced in perf/budgets.json)")
    sys.exit(1 if fail else 0)


if __name__ == "__main__":
    main()
