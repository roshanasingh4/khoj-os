#!/usr/bin/env python3
"""Stand-ins for the classroom agent (127.0.0.1:8742) and the screen reader switch (127.0.0.1:8751), for the headless
screenshots in CI (desktop/ci/screens.sh). The classroom lock is on while /tmp/teacher-lock exists (its text is the
teacher's message). Nothing here is real."""
import json
import os
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

SR = {"enabled": False, "running": False, "available": True, "keyboard_monitor": True, "keys": {}}


class H(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def send(self, obj, code=200):
        b = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def do_GET(self):
        port = self.server.server_address[1]
        if port == 8742 and self.path == "/api/classroom/state":
            lock = None
            if os.path.exists("/tmp/teacher-lock"):
                lock = {"message": open("/tmp/teacher-lock", encoding="utf-8").read().strip()}
            return self.send({"installed": True, "paired": True, "class_name": "Class 7", "exam": False,
                              "lock": lock, "show": None, "quiz": None})
        if port == 8751 and self.path == "/v1/screen-reader":
            return self.send(SR)
        self.send({"error": "not_found"}, 404)

    def do_POST(self):
        if self.server.server_address[1] == 8751 and self.path == "/v1/screen-reader":
            n = int(self.headers.get("Content-Length") or 0)
            SR["enabled"] = SR["running"] = bool(json.loads(self.rfile.read(n) or b"{}").get("enabled"))
            return self.send(SR)
        self.send({"error": "not_found"}, 404)


for p in (8742, 8751):
    s = ThreadingHTTPServer(("127.0.0.1", p), H)
    threading.Thread(target=s.serve_forever, daemon=True).start()
print("mock-agents: ready", flush=True)
threading.Event().wait()
