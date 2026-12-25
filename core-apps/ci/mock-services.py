#!/usr/bin/env python3
"""Stand-ins for the local services Khoj Settings talks to, for the headless screenshots in CI (core-apps.yml):

    mock-services.py <state.json>

  127.0.0.1:8731  khoj-policyd: /v1/state, /v1/apps/allowed, /v1/pin/check, /v1/policy, /v1/extend, /v1/pin,
                  /v1/update (with checked_at, check_result) and /v1/update/check, as in docs/contracts.md:
                  202 {"started": true} (the stand-in check finishes 3 s later: up to date), 409 updates_paused,
                  429 rate_limited within a minute, 503 update_unavailable while state.json's "check_fail" is
                  true. The guardian PIN is 2468.
  127.0.0.1:8730  khoj-web's /api/system/*: status, wifi (three networks), wifi/connect, wifi/forget, volume, power, a11y
  127.0.0.1:8740  khoj-profiles: /v1/profiles, /v1/active, /v1/session/end

Everything is read from and written back to the state file on each request, so the test script can switch the
device to school mode or exam mode between screenshots."""
import json
import sys
import threading
import time
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

STATE = sys.argv[1]
PIN = "2468"
LOCK = threading.Lock()


def load():
    with open(STATE, encoding="utf-8") as f:
        return json.load(f)


def save(d):
    with open(STATE, "w", encoding="utf-8") as f:
        json.dump(d, f, ensure_ascii=False, indent=1)


class Base(BaseHTTPRequestHandler):
    name = "mock"

    def send(self, code, obj=None):
        body = b"" if obj is None else json.dumps(obj, ensure_ascii=False).encode()
        self.send_response(code)
        if obj is not None:
            self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def body(self):
        n = int(self.headers.get("Content-Length") or 0)
        try:
            return json.loads(self.rfile.read(n) or b"{}")
        except ValueError:
            return {}

    def log_message(self, fmt, *args):
        sys.stderr.write(f"{self.name}: " + fmt % args + "\n")

    def do_GET(self):
        with LOCK:
            self.route("GET", {})

    def do_POST(self):
        b = self.body()
        with LOCK:
            self.route("POST", b)

    def do_PUT(self):
        b = self.body()
        with LOCK:
            self.route("PUT", b)


def utc(rfc3339):
    """checked_at as policyd answers it: RFC 3339 in UTC, or None."""
    try:
        return datetime.fromisoformat(rfc3339).astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    except (TypeError, ValueError):
        return None


def check_done():
    with LOCK:
        d = load()
        d["update"].update({"state": "idle", "check_result": "up_to_date",
                            "checked_at": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")})
        save(d)


class Policyd(Base):
    name = "mock-policyd"
    last_check = 0.0

    def pin_ok(self, b):
        if b.get("guardian_pin") == PIN:
            return True
        if not b.get("guardian_pin"):
            self.send(401, {"error": "pin_required"})
        else:
            self.send(403, {"error": "pin_wrong", "attempts_left": 4})
        return False

    def route(self, m, b):
        d = load()
        s = d["state"]
        u = urlparse(self.path)
        p = u.path
        if m == "GET" and p == "/v1/state":
            return self.send(200, s)
        if m == "GET" and p == "/v1/apps/allowed":
            app = parse_qs(u.query).get("app", [""])[0]
            if not s.get("now_allowed", True):
                return self.send(200, {"app": app, "allowed": False, "reason": "time_over"})
            return self.send(200, {"app": app, "allowed": True, "reason": None})
        if m == "GET" and p == "/v1/update":
            pol = s["policy"]
            st = d["update"]
            return self.send(200, {"channel": pol.get("update_channel", "stable"),
                                   "paused": pol.get("updates_paused", False),
                                   "night_only": pol.get("update_night_only", False),
                                   "checked_at": utc(st.get("checked_at")), "check_result": st.get("check_result"),
                                   "status": st})
        if m == "POST" and p == "/v1/update/check":
            if s["policy"].get("updates_paused"):
                return self.send(409, {"error": "updates_paused"})
            wait = 60 - (time.monotonic() - Policyd.last_check)
            if Policyd.last_check and wait > 0:
                return self.send(429, {"error": "rate_limited", "retry_after": int(wait) + 1})
            if d.get("check_fail"):
                return self.send(503, {"error": "update_unavailable"})
            Policyd.last_check = time.monotonic()
            d["update"]["state"] = "checking"
            save(d)
            threading.Timer(3, check_done).start()
            return self.send(202, {"started": True})
        if m == "POST" and p == "/v1/pin/check":
            return self.send(204) if self.pin_ok(b) else None
        if not self.pin_ok(b):
            return None
        if m == "PUT" and p == "/v1/policy":
            if s.get("linked"):
                return self.send(409, {"error": "linked"})
            s["policy"] = b.get("policy", s["policy"])
            save(d)
            return self.send(200, s)
        if m == "PUT" and p == "/v1/update":
            names = {"channel": "update_channel", "paused": "updates_paused", "night_only": "update_night_only"}
            for k, v in names.items():
                if k in b:
                    s["policy"][v] = b[k]
            save(d)
            return self.send(200, {"ok": True})
        if m == "POST" and p == "/v1/extend":
            if s.get("time_left_minutes") is not None:
                s["time_left_minutes"] += int(b.get("minutes", 0))
            save(d)
            return self.send(200, s)
        if m == "POST" and p == "/v1/pin":
            return self.send(200, s)
        self.send(404, {"error": "not_found"})


class Web(Base):
    name = "mock-web"

    def route(self, m, b):
        d = load()
        w = d["web"]
        p = urlparse(self.path).path
        if m == "GET" and p == "/api/system/status":
            return self.send(200, {"network": w["network"], "volume": w["volume"], "battery": w.get("battery")})
        if m == "GET" and p == "/api/system/wifi":
            return self.send(200, {"available": True, "networks": w["networks"]})
        if m == "POST" and p == "/api/system/wifi/connect":
            return self.send(202, {"ok": True})
        if m == "POST" and p == "/api/system/wifi/forget":
            for n in w["networks"]:
                if n["ssid"] == b.get("ssid"):
                    n["saved"] = False
            save(d)
            return self.send(200, {"ok": True})
        if m == "POST" and p == "/api/system/volume":
            w["volume"].update({k: v for k, v in b.items() if k in ("percent", "muted")})
            save(d)
            return self.send(200, w["volume"])
        if p == "/api/system/a11y":
            if m == "PUT":
                w["a11y"] = {**w.get("a11y", {}), **b}
                save(d)
            return self.send(200, w.get("a11y", {}))
        if m == "POST" and p == "/api/system/power":
            return self.send(202, {"ok": True})
        self.send(404, {"error": "not_found"})


class Profiles(Base):
    name = "mock-profiles"

    def route(self, m, b):
        d = load()
        p = urlparse(self.path).path
        ps = d["profiles"]
        if m == "GET" and p == "/v1/profiles":
            act = next((x["id"] for x in ps if x.get("active")), None)
            return self.send(200, {"profiles": ps, "active": act, "picker": False})
        if m == "GET" and p == "/v1/active":
            return self.send(200, {"profile": next((x for x in ps if x.get("active")), None), "picker": False})
        if m == "POST" and p == "/v1/session/end":
            return self.send(202, {"ok": True})
        self.send(404, {"error": "not_found"})


for port, h in ((8731, Policyd), (8730, Web), (8740, Profiles)):
    srv = ThreadingHTTPServer(("127.0.0.1", port), h)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
threading.Event().wait()
