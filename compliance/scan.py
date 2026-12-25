#!/usr/bin/env python3
"""Compliance scan for Khoj OS (run by .github/workflows/compliance.yml, see compliance/README.md).

Fails (exit 1) if the code adds any of:

  telemetry     analytics, telemetry, crash-reporting or tracking calls and libraries, in any code file
  third-party   a URL to a host other than this computer, the classroom hub or an allowed host, in the web apps
                (pages, scripts, styles and templates that the browser loads)
  csp           a Content-Security-Policy that allows any source other than the page's own origin, loopback
                origins, data: and blob:

Allowed exceptions are in compliance/allowlist.txt, one per line: <check> <path-glob> [<host>]  # reason
--self-test checks that each pattern still catches a known-bad sample.
"""
import argparse
import fnmatch
import os
import re
import subprocess
import sys

ROOT = subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                      check=True).stdout.strip()
ALLOWLIST_FILE = os.path.join(ROOT, "compliance", "allowlist.txt")

CODE_EXT = {".go", ".js", ".mjs", ".cjs", ".ts", ".html", ".htm", ".css", ".svg", ".json", ".py", ".sh", ".service",
            ".conf", ".rules", ".yml", ".yaml", ".toml", ".tmpl", ".txt"}
# Prose and this folder describe what is forbidden; they are not code.
SKIP_PREFIXES = ("compliance/", "docs/", ".github/workflows/compliance.yml")
SKIP_EXT = {".md"}

# The web apps: everything the Khoj browser (or a phone on the classroom hub) loads.
WEB_GLOBS = ["web/www/*", "hub/www/*", "apps/*/www/*", "beta/www/*", "dashboard/internal/web/templates/*",
             "dashboard/internal/web/static/*", "school/internal/web/templates/*", "school/internal/web/static/*"]
WEB_EXT = {".html", ".htm", ".js", ".mjs", ".css", ".svg", ".json", ".tmpl"}

# Hosts that are not third parties: this computer, the classroom hub, and documentation-only names.
OWN_HOSTS = {"127.0.0.1", "localhost", "[::1]", "khoj.lan", "10.42.0.1"}
PLACEHOLDER_SUFFIXES = (".example", ".example.com", ".example.org", ".example.net", ".invalid", ".test", ".localhost")
# XML and SVG namespace names are identifiers, not requests. www.w3.org is allowed anywhere; the others only as the
# value of a namespace declaration (name="http://..."), as in ODF, OOXML or XMP files written by an app.
NAMESPACE_HOSTS = {"www.w3.org"}
NAMESPACE_DECL_HOSTS = {"purl.org", "ns.adobe.com", "schemas.openxmlformats.org", "schemas.microsoft.com", "xmlns.com",
                        "openoffice.org", "www.openoffice.org", "docs.oasis-open.org", "www.idpf.org"}
NAMESPACE_DECL = re.compile(r"([A-Za-z_][\w:.-]*)=\\?[\"']$")
LOADING_ATTRS = {"src", "href", "xlink:href", "action", "formaction", "data", "poster", "srcset", "background",
                 "manifest", "ping", "content", "url", "cite", "codebase"}

# Telemetry, analytics and tracking. Split so that this file does not match itself.
TELEMETRY = [
    ("Google Analytics", r"google-analytics\.com|googletagmanager\.com|\bgtag\s*\(|\bga\s*\(\s*['\"]create"),
    ("Segment", r"cdn\.segment\.(com|io)|api\.segment\.io|analytics-node|analytics-go|@segment/"),
    ("Mixpanel", r"\bmixpanel\b"),
    ("Amplitude", r"@amplitude/|api\.amplitude\.com|\bamplitude\.getInstance"),
    ("Sentry", r"\bsentry\.io\b|@sentry/|getsentry/|\bSentry\.init\b"),
    ("PostHog", r"\bposthog\b"),
    ("Plausible", r"plausible\.io"),
    ("Matomo or Piwik", r"\bmatomo\b|\bpiwik\b|_paq\.push"),
    ("Hotjar", r"\bhotjar\b"),
    ("Microsoft Clarity", r"clarity\.ms"),
    ("FullStory", r"\bfullstory\b"),
    ("LogRocket", r"\blogrocket\b"),
    ("Bugsnag", r"\bbugsnag\b"),
    ("New Relic", r"\bnewrelic\b|nr-data\.net"),
    ("Datadog", r"datadoghq\.(com|eu)|@datadog/browser"),
    ("Firebase Analytics or Crashlytics", r"firebase[/-]analytics|\bcrashlytics\b|getAnalytics\s*\("),
    ("App Center", r"appcenter\.ms|\bappcenter-analytics\b"),
    ("Umami", r"\bumami\b"),
    ("OpenTelemetry", r"opentelemetry"),
    ("Beacon", r"\bsendBeacon\s*\("),
    ("Tracking pixel or event", r"\b(track|log)Event\s*\(|/collect\?v=|\bfbq\s*\(|connect\.facebook\.net"),
    ("Telemetry endpoint", r"[\"'`/](telemetry|metrics|analytics)[\"'`/?]"),
    ("Chromium metrics on", r"MetricsReportingEnabled[\"']?\s*:\s*true|UrlKeyedAnonymizedDataCollectionEnabled[\"']?\s*:\s*true"),
]
TELEMETRY_RE = [(name, re.compile(rx, re.IGNORECASE)) for name, rx in TELEMETRY]

URL_RE = re.compile(r"(?:\b(?:https?|wss?|ftp):)?//(\[[0-9a-fA-F:]+\]|[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?"
                    r"(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)+)")
# A '//' that starts a JS comment is followed by a space or the end of the line, so it never matches URL_RE;
# '//' inside a word (a regex, a path join) is excluded by this guard on the character before it.
URL_PREFIX_OK = re.compile(r"(?:^|[\s\"'`(=,:\[{]|url\()$")

CSP_SOURCES_OK = {"'self'", "'none'", "'unsafe-inline'", "'wasm-unsafe-eval'", "'unsafe-eval'", "data:", "blob:",
                  "'strict-dynamic'"}
CSP_LOOPBACK = re.compile(r"^https?://(127\.0\.0\.1|localhost|\[::1\])(:\d+)?$")
CSP_DIRECTIVE = re.compile(r"\b(default|script|style|img|font|connect|media|object|frame|worker|child|manifest|"
                           r"prefetch|form-action|frame-ancestors|base-uri)(-src)?\b")
CSP_IN_HEADER = re.compile(r"Content-Security-Policy[\"']?\s*[,:]\s*((?:\"[^\"]*\"\s*\+?\s*)+)")
GO_CSP_CONST = re.compile(r"\b(?:const|var)\s+[A-Za-z_]*[cC]sp[A-Za-z_]*\s*=\s*((?:\"[^\"]*\"\s*\+?\s*)+)")
META_CSP = re.compile(r"http-equiv=[\"']Content-Security-Policy[\"']\s+content=[\"']([^\"']*)[\"']", re.IGNORECASE)


def load_allowlist():
    rules = []
    if not os.path.exists(ALLOWLIST_FILE):
        return rules
    with open(ALLOWLIST_FILE, encoding="utf-8") as f:
        for n, line in enumerate(f, 1):
            line = line.split("#", 1)[0].strip()
            if not line:
                continue
            parts = line.split()
            if len(parts) not in (2, 3) or parts[0] not in {"telemetry", "third-party", "csp"}:
                print(f"compliance/allowlist.txt:{n}: bad entry {line!r} (want '<check> <glob> [<host>]')")
                sys.exit(2)
            rules.append((parts[0], parts[1], parts[2] if len(parts) == 3 else None))
    return rules


ALLOW = load_allowlist()


def allowed(check, path, host=None):
    for c, glob, h in ALLOW:
        if c == check and fnmatch.fnmatchcase(path, glob) and (h is None or h == host):
            return True
    return False


def tracked_files():
    out = subprocess.run(["git", "ls-files", "-z"], cwd=ROOT, capture_output=True, check=True).stdout
    return [p for p in out.decode("utf-8", "replace").split("\0") if p]


def is_web(path):
    ext = os.path.splitext(path)[1].lower()
    return ext in WEB_EXT and any(fnmatch.fnmatchcase(path, g) for g in WEB_GLOBS)


def host_ok(host):
    h = host.lower().rstrip(".")
    return h in OWN_HOSTS or h in NAMESPACE_HOSTS or h.endswith(PLACEHOLDER_SUFFIXES) or h in {
        p.lstrip(".") for p in PLACEHOLDER_SUFFIXES}


def scan_telemetry(path, text, findings):
    for n, line in enumerate(text.splitlines(), 1):
        for name, rx in TELEMETRY_RE:
            if rx.search(line) and not allowed("telemetry", path):
                findings.append(("telemetry", path, n, f"{name}: {line.strip()[:120]}"))


def scan_hosts(path, text, findings):
    for n, line in enumerate(text.splitlines(), 1):
        for m in URL_RE.finditer(line):
            if not URL_PREFIX_OK.search(line[:m.start()]) and not m.group(0).lower().startswith(
                    ("http", "ws", "ftp")):
                continue
            host = m.group(1)
            if host_ok(host) or allowed("third-party", path, host.lower()):
                continue
            decl = NAMESPACE_DECL.search(line[:m.start()])
            if host.lower() in NAMESPACE_DECL_HOSTS and decl and decl.group(1).lower() not in LOADING_ATTRS:
                continue
            findings.append(("third-party", path, n, f"{host}: {line.strip()[:120]}"))


def join_go_literals(s):
    return "".join(re.findall(r"\"([^\"]*)\"", s))


def check_csp(path, n, policy, findings):
    for part in policy.split(";"):
        tokens = part.split()
        if not tokens:
            continue
        name, sources = tokens[0], tokens[1:]
        if not CSP_DIRECTIVE.fullmatch(name) and not name.endswith("-src"):
            continue  # sandbox, upgrade-insecure-requests and similar take no sources
        for src in sources:
            if src in CSP_SOURCES_OK or CSP_LOOPBACK.match(src):
                continue
            if allowed("csp", path, src):
                continue
            findings.append(("csp", path, n, f"{name} allows {src}"))


def scan_csp(path, text, findings):
    seen = set()
    for rx, literal in ((GO_CSP_CONST, True), (CSP_IN_HEADER, True), (META_CSP, False)):
        for m in rx.finditer(text):
            policy = join_go_literals(m.group(1)) if literal else m.group(1)
            if "-src" not in policy or policy in seen:
                continue
            seen.add(policy)
            check_csp(path, text.count("\n", 0, m.start()) + 1, policy, findings)


def scan_file(path, text, findings):
    ext = os.path.splitext(path)[1].lower()
    if ext in CODE_EXT or os.path.basename(path) in {"Dockerfile", "Makefile"}:
        scan_telemetry(path, text, findings)
    if is_web(path):
        scan_hosts(path, text, findings)
    if ext in {".go", ".html", ".htm", ".tmpl", ".js", ".mjs", ".conf"} and not path.endswith("_test.go"):
        scan_csp(path, text, findings)


def scan_repo():
    findings = []
    for path in tracked_files():
        if path.startswith(SKIP_PREFIXES) or os.path.splitext(path)[1].lower() in SKIP_EXT:
            continue
        # Tests may use bad samples on purpose; they are not shipped.
        if "/tests/" in path or "/tests-setup/" in path or path.endswith("_test.go") or path.startswith("ci/"):
            continue
        full = os.path.join(ROOT, path)
        if not os.path.isfile(full) or os.path.getsize(full) > 5 * 1024 * 1024:
            continue
        with open(full, "rb") as f:
            data = f.read()
        if b"\0" in data[:4096]:
            continue
        scan_file(path, data.decode("utf-8", "replace"), findings)
    return findings


def self_test():
    samples = [
        ("web/www/x.js", "gtag('config', 'G-1');", "telemetry"),
        ("web/www/x.html", '<script src="https://www.google' + '-analytics.com/analytics.js"></script>', "telemetry"),
        ("hub/internal/x.go", 'import "github.com/get' + 'sentry/sentry-go"', "telemetry"),
        ("web/www/x.js", "navigator.send" + "Beacon('/t', data);", "telemetry"),
        ("web/www/x.js", "fetch('/tele" + "metry', {method: 'POST'})", "telemetry"),
        ("apps/coding/www/x.html", '<link href="https://fonts.googleapis.com/css2?family=Noto">', "third-party"),
        ("web/www/x.css", "@import url(//cdn.jsdelivr.net/x.css);", "third-party"),
        ("dashboard/internal/web/templates/x.html", '<img src="https://pixel.example-ads.in/p.gif">', "third-party"),
        ("web/www/x.html", '<script src="https://purl.org/x.js"></script>', "third-party"),
        ("beta/www/feedback/x.js", 'fetch("https://feedback.khoj-receiver.in/v1/report")', "third-party"),
        ("web/internal/x.go", 'const csp = "default-src \'self\'; " +\n\t"script-src \'self\' https://cdn.example-cdn.in"',
         "csp"),
        ("web/www/x.html", '<meta http-equiv="Content-Security-Policy" content="default-src *">', "csp"),
    ]
    clean = [
        ("web/www/x.js", "fetch('/api/policyd/v1/state'); // see http://127.0.0.1:8731/", None),
        ("web/www/x.svg", '<svg xmlns="http://www.w3.org/2000/svg"></svg>', None),
        ("web/www/x.js", "const re = /a\\/\\/b/; const u = base + '//x';", None),
        ("web/internal/x.go", 'const csp = "default-src \'self\'; img-src \'self\' data: blob:; " +\n'
         '\t"frame-ancestors http://127.0.0.1:8730"', None),
        ("web/internal/x.go", "type classEntry struct{}", None),
        ("apps/skills-typing/www/js/odf.js", "const ns = ['dc=\"http://purl.org/dc/elements/1.1/\"'];", None),
    ]
    bad = 0
    for path, text, want in samples + clean:
        found = []
        scan_file(path, text, found)
        kinds = {f[0] for f in found}
        if want and want not in kinds:
            print(f"self-test: {want} not caught in {path}: {text!r}")
            bad += 1
        if not want and found:
            print(f"self-test: false positive in {path}: {found}")
            bad += 1
    print("self-test: ok" if not bad else f"self-test: {bad} failure(s)")
    return 1 if bad else 0


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--self-test", action="store_true")
    args = ap.parse_args()
    if args.self_test:
        return self_test()
    findings = scan_repo()
    for check, path, n, msg in findings:
        print(f"::error file={path},line={n}::{check}: {msg}")
        print(f"{path}:{n}: {check}: {msg}")
    if findings:
        print(f"\n{len(findings)} finding(s). Remove them, or if one is really needed, add it to compliance/allowlist.txt"
              " with a reason, and to compliance/DATA-MAP.md.")
        return 1
    print("compliance scan: no telemetry, no third-party hosts in the web apps, CSPs allow only this computer")
    return 0


if __name__ == "__main__":
    sys.exit(main())
