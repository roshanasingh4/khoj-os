#!/usr/bin/env python3
"""Release gate from the opt-in health counts (docs/beta/health-signals.md).

Asks the feedback receiver's GET /v1/health/summary for one channel and version, and says whether that version may be
promoted (for example beta to stable). The counts are totals from computers whose guardian or school turned them on;
no computer, school or child is in them.

    release-gate.py --url https://feedback.example.org --channel beta --version 2026.12.3-beta

Thresholds (flags, or the environment variables in brackets):
    --max-rollback-pct     [KHOJ_GATE_MAX_ROLLBACK_PCT]   default 2.0   rollbacks / first boots of the version
    --min-boot-success-pct [KHOJ_GATE_MIN_BOOT_PCT]       default 97.0  boots that reached the student's screen
    --max-crashes-per-100  [KHOJ_GATE_MAX_CRASHES]        default 5.0   Khoj service crashes per 100 boots
    --min-trials           [KHOJ_GATE_MIN_TRIALS]         default 20    first boots needed before any decision
    --days                 [KHOJ_GATE_DAYS]               default 14

Exit codes: 0 pass, 1 fail (a threshold is crossed), 2 not enough data (too few trials, or the receiver hides the
numbers because fewer than its -min-reports computers sent counts), 3 the receiver could not be asked.
Release workflows should treat 2 as "wait" unless the owner overrides it. Output is Markdown, for a job summary.
"""
import argparse
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request


def env_float(name, default):
    try:
        return float(os.environ.get(name, default))
    except ValueError:
        return default


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--url", default=os.environ.get("KHOJ_HEALTH_URL", ""), help="the receiver's base URL")
    ap.add_argument("--channel", required=True, choices=["canary", "beta", "stable"])
    ap.add_argument("--version", required=True)
    ap.add_argument("--days", type=int, default=int(env_float("KHOJ_GATE_DAYS", 14)))
    ap.add_argument("--max-rollback-pct", type=float, default=env_float("KHOJ_GATE_MAX_ROLLBACK_PCT", 2.0))
    ap.add_argument("--min-boot-success-pct", type=float, default=env_float("KHOJ_GATE_MIN_BOOT_PCT", 97.0))
    ap.add_argument("--max-crashes-per-100", type=float, default=env_float("KHOJ_GATE_MAX_CRASHES", 5.0))
    ap.add_argument("--min-trials", type=int, default=int(env_float("KHOJ_GATE_MIN_TRIALS", 20)))
    a = ap.parse_args()

    if not a.url.startswith(("https://", "http://127.0.0.1", "http://localhost")):
        print("release gate: no receiver URL (https) given; set KHOJ_HEALTH_URL")
        return 3
    q = urllib.parse.urlencode({"channel": a.channel, "version": a.version, "days": a.days})
    url = a.url.rstrip("/") + "/v1/health/summary?" + q
    try:
        with urllib.request.urlopen(urllib.request.Request(url, headers={"Accept": "application/json"}), timeout=30) as r:
            data = json.load(r)
    except (urllib.error.URLError, ValueError, TimeoutError) as e:
        print(f"release gate: could not ask the receiver: {e}")
        return 3

    vs = next((v for v in data.get("versions", []) if v.get("version") == a.version), None)
    print(f"### Release gate: {a.channel} {a.version} (last {a.days} days)\n")
    if vs is None:
        print("No computer on this channel has sent counts for this version yet.")
        return 2
    if vs.get("suppressed"):
        print(f"Fewer than {data.get('min_reports')} computers sent counts, so the receiver shows no numbers.")
        return 2

    trials = vs.get("trials") or 0
    rows = [
        ("first boots of this version", trials, f">= {a.min_trials}", trials >= a.min_trials),
        ("rollbacks", f"{vs.get('rollbacks')} ({vs.get('rollback_pct')}%)", f"<= {a.max_rollback_pct}%",
         vs.get("rollback_pct") is None or vs["rollback_pct"] <= a.max_rollback_pct),
        ("boots that reached the screen", f"{vs.get('boots_good')} of {vs.get('boots')} ({vs.get('boot_success_pct')}%)",
         f">= {a.min_boot_success_pct}%",
         vs.get("boot_success_pct") is None or vs["boot_success_pct"] >= a.min_boot_success_pct),
        ("Khoj service crashes per 100 boots", vs.get("crashes_per_100_boots"), f"<= {a.max_crashes_per_100}",
         vs.get("crashes_per_100_boots") is None or vs["crashes_per_100_boots"] <= a.max_crashes_per_100),
    ]
    print("| Check | Value | Needed | |\n|---|---|---|---|")
    for name, val, need, ok in rows:
        print(f"| {name} | {val} | {need} | {'pass' if ok else 'FAIL'} |")
    crashes = vs.get("crashes") or {}
    if crashes:
        top = sorted(crashes.items(), key=lambda kv: -kv[1])[:8]
        print("\nCrashes by component: " + ", ".join(f"{c} {n}" for c, n in top))
    print(f"\nComputers that sent counts: {vs.get('reports')}")

    if trials < a.min_trials:
        print("\nNot enough first boots yet to decide.")
        return 2
    if not all(ok for *_, ok in rows[1:]):
        print("\n**Do not promote this version.**")
        return 1
    print("\nThe counts allow promoting this version.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
