#!/usr/bin/env python3
"""A stand-in for khoj-policyd's local HTTP API on 127.0.0.1:8731, for the headless screenshots in CI.
The state is read from the JSON file given as the first argument on every request, so the test can change it
(time over, exam mode) while the shell runs. /v1/apps/allowed refuses the apps listed in "blocked".

POST /v1/focus takes the foreground app reports (docs/contracts.md, "Foreground app reports") and counts the
seconds each app is in front by the contract's rule: a report counts for 45 s; the app in front is the session's
app unless it is khoj-browser, else the shell's app, else khoj-browser. "focus_rules" in the state file gives the
answer for an app ({"allowed": false, "reason": "app_limit"} or {"warning": true, "minutes_left": 5}).
GET /mock/focus returns the counted seconds, for the test."""
import json
import re
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

STATE = sys.argv[1]
APP_ID = re.compile(r"^[A-Za-z][A-Za-z0-9_.-]{0,127}$")
switches = []
lock = threading.Lock()
reports = {}      # source -> (app, monotonic time)
seconds = {}      # app -> seconds in front
counted_to = time.monotonic()
log = []


def front(now):
    live = {s: a for s, (a, t) in reports.items() if now - t <= 45}
    if "session" in live and live["session"] and live["session"] != "khoj-browser":
        return live["session"]
    if live.get("shell"):
        return live["shell"]
    return "khoj-browser" if live else None


def count(now):
    global counted_to
    app = front(counted_to)
    if app:
        seconds[app] = seconds.get(app, 0.0) + (now - counted_to)
    counted_to = now


class H(BaseHTTPRequestHandler):
    def send(self, code, obj):
        body = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        st = json.load(open(STATE))
        u = urlparse(self.path)
        if u.path == "/mock/focus":
            with lock:
                count(time.monotonic())
                return self.send(200, {"seconds": seconds, "front": front(time.monotonic()), "reports": log[-20:]})
        if u.path == "/mock/capture":   # a page for capture-test.py (the browser's screen sharing)
            body = b"<!doctype html><title>capture</title><p>capture test</p>"
            self.send_response(200)
            self.send_header("Content-Type", "text/html")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            return self.wfile.write(body)
        if u.path == "/mock/switches":
            return self.send(200, {"count": len(switches)})
        if u.path == "/mock/start":   # khoj-web's Start feed, for khoj-shell's Start and Today panel (KHOJ_START_FEED)
            return self.send(200, st.get("start_feed", {}))
        if u.path == "/v1/state":
            return self.send(200, st["state"])
        if u.path == "/v1/apps/allowed":
            app = parse_qs(u.query).get("app", [""])[0]
            if not st["state"].get("now_allowed", True):
                return self.send(200, {"app": app, "allowed": False, "reason": "time_over"})
            if app in st.get("blocked", {}):
                return self.send(200, {"app": app, "allowed": False, "reason": st["blocked"][app]})
            return self.send(200, {"app": app, "allowed": True, "reason": None})
        self.send(404, {"error": "not_found"})

    def do_POST(self):
        n = int(self.headers.get("Content-Length") or 0)
        body = json.loads(self.rfile.read(n) or b"{}")
        if self.path == "/mock/session/end":   # khoj-profiles' POST /v1/session/end (KHOJ_PROFILES_PORT/_PATH)
            if body != {} or self.headers.get("Origin") or self.headers.get("Content-Type") != "application/json":
                return self.send(400, {"error": "bad_switch"})
            with lock:
                switches.append(time.time())
            return self.send(202, {})
        if self.path == "/v1/focus":
            src, app = body.get("source"), body.get("app")
            if src not in ("shell", "session"):
                return self.send(400, {"error": "bad_source"})
            if app is not None and not (isinstance(app, str) and APP_ID.match(app)):
                return self.send(400, {"error": "bad_app"})
            with lock:
                now = time.monotonic()
                count(now)
                reports[src] = (app, now)
                log.append([src, app])
            ans = {"app": app, "allowed": True, "reason": None, "minutes_left": None, "warning": False}
            ans.update(json.load(open(STATE)).get("focus_rules", {}).get(app or "", {}))
            return self.send(200, ans)
        if self.path in ("/v1/extend", "/v1/pin/check"):
            if body.get("guardian_pin") == "2468":
                return self.send(200, {"ok": True})
            return self.send(403, {"error": "pin_wrong", "attempts_left": 4})
        self.send(404, {"error": "not_found"})

    def log_message(self, fmt, *args):
        sys.stderr.write("mock-policyd: " + fmt % args + "\n")


ThreadingHTTPServer(("127.0.0.1", 8731), H).serve_forever()
