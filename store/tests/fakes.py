#!/usr/bin/env python3
"""Stand-ins for the services Khoj Apps talks to, for store.yml only (never shipped):

  khoj-policyd   127.0.0.1:8731  GET /v1/state (from DIR/state.json, read on every call), POST /v1/pin/check (PIN 2580)
  requests/      127.0.0.1:8748  POST /v1/requests, GET /v1/requests/{id}, POST /v1/requests/{id}/cancel, and for
                                 the tests only POST /test/answer {"app": ..., "state": "approved"|"denied"}
  khoj-web       127.0.0.1:8730  GET /api/policyd/v1/state and /api/system/* (the system bar), minimal answers

  python3 -I fakes.py DIR
DIR/requests.json is the requests service's list, so a test can read what the store sent.
"""
import json
import os
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

DIR = sys.argv[1] if len(sys.argv) > 1 else "."
PIN = "2580"
LOCK = threading.Lock()
os.makedirs(DIR, exist_ok=True)


def state():
    try:
        with open(os.path.join(DIR, "state.json")) as f:
            return json.load(f)
    except (OSError, ValueError):
        return {"onboarded": True, "mode": "family", "language": "en", "now_allowed": True,
                "policy": {"version": 1, "install_allowed": False, "allowed_apps": [], "exam_mode": False}}


def requests():
    try:
        with open(os.path.join(DIR, "requests.json")) as f:
            return json.load(f)
    except (OSError, ValueError):
        return []


def save_requests(rs):
    tmp = os.path.join(DIR, "requests.json.tmp")
    with open(tmp, "w") as f:
        json.dump(rs, f, indent=1)
    os.replace(tmp, os.path.join(DIR, "requests.json"))


class Base(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        sys.stderr.write("%s %s\n" % (self.server.server_address[1], fmt % args))

    def send(self, code, body=None, headers=()):
        data = b"" if body is None else json.dumps(body).encode()
        self.send_response(code)
        for k, v in headers:
            self.send_header(k, v)
        if body is not None:
            self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def body(self):
        n = int(self.headers.get("Content-Length") or 0)
        try:
            return json.loads(self.rfile.read(n) or b"{}")
        except ValueError:
            return {}


class Policyd(Base):
    fails = 0

    def do_GET(self):
        if self.path == "/v1/state":
            return self.send(200, state())
        self.send(404, {"error": "not_found"})

    def do_POST(self):
        if self.path != "/v1/pin/check":
            return self.send(404, {"error": "not_found"})
        if self.body().get("guardian_pin") == PIN:
            Policyd.fails = 0
            return self.send(204)
        Policyd.fails += 1
        if Policyd.fails >= 5:
            return self.send(429, {"error": "rate_limited", "retry_after": 30}, [("Retry-After", "30")])
        self.send(403, {"error": "pin_wrong", "attempts_left": 5 - Policyd.fails})


class Requests(Base):
    def do_GET(self):
        if self.path.startswith("/v1/requests/"):
            rid = self.path.rsplit("/", 1)[1]
            with LOCK:
                for r in requests():
                    if r["id"] == rid:
                        return self.send(200, r)
        if self.path == "/v1/requests":
            with LOCK:
                return self.send(200, {"requests": requests()})
        self.send(404, {"error": "not_found"})

    def do_POST(self):
        b = self.body()
        with LOCK:
            rs = requests()
            if self.path == "/v1/requests":
                if b.get("kind") != "app_install" or not b.get("app"):
                    return self.send(400, {"error": "bad_request"})
                r = {"id": "req-%d" % (len(rs) + 1), "kind": "app_install", "app": b["app"], "name": b.get("name"),
                     "from": b.get("from"), "state": "pending", "approver": "parent",
                     "created": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
                rs.append(r)
                save_requests(rs)
                return self.send(201, r)
            if self.path.startswith("/v1/requests/") and self.path.endswith("/cancel"):
                rid = self.path.split("/")[3]
                for r in rs:
                    if r["id"] == rid and r["state"] == "pending":
                        r["state"] = "cancelled"
                        save_requests(rs)
                        return self.send(200, r)
                return self.send(404, {"error": "not_found"})
            if self.path.startswith("/v1/requests/") and self.path.endswith("/applied"):
                rid = self.path.split("/")[3]
                for r in rs:
                    if r["id"] == rid:
                        r["applied"] = b.get("result")
                        save_requests(rs)
                        return self.send(200, r)
                return self.send(404, {"error": "not_found"})
            if self.path == "/test/answer":
                for r in rs:
                    if r["app"] == b.get("app") and r["state"] == "pending":
                        r["state"] = b.get("state", "approved")
                save_requests(rs)
                return self.send(200, {"requests": rs})
        self.send(404, {"error": "not_found"})


class Web(Base):
    def do_GET(self):
        if self.path == "/api/policyd/v1/state":
            return self.send(200, state())
        if self.path.startswith("/api/system/"):
            return self.send(200, {"volume": 60, "muted": False, "battery": None, "network": {"state": "offline"}})
        self.send(404, {"error": "not_found"})

    def do_POST(self):
        self.send(404, {"error": "not_found"})


for port, h in ((8731, Policyd), (8748, Requests), (8730, Web)):
    srv = ThreadingHTTPServer(("127.0.0.1", port), h)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
print("fakes ready", flush=True)
threading.Event().wait()
