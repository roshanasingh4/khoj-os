#!/usr/bin/env python3
"""A stand-in for khoj-policyd's local HTTP API on 127.0.0.1:8731, for the headless screenshots in CI.
The state is read from the JSON file given as the first argument on every request, so the test can change it
(time over, exam mode) while the shell runs. /v1/apps/allowed refuses the apps listed in "blocked"."""
import json
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

STATE = sys.argv[1]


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
        if self.path in ("/v1/extend", "/v1/pin/check"):
            if body.get("guardian_pin") == "2468":
                return self.send(200, {"ok": True})
            return self.send(403, {"error": "pin_wrong", "attempts_left": 4})
        self.send(404, {"error": "not_found"})

    def log_message(self, fmt, *args):
        sys.stderr.write("mock-policyd: " + fmt % args + "\n")


ThreadingHTTPServer(("127.0.0.1", 8731), H).serve_forever()
