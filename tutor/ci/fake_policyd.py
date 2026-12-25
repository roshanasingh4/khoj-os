#!/usr/bin/env python3
"""A stand-in for khoj-policyd's GET /v1/apps/allowed and GET /v1/state (CI only). Exam mode
is on while the file given as the first argument contains "1"."""
import http.server, json, sys

EXAM_FILE = sys.argv[1]

class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            exam = open(EXAM_FILE).read().strip() == "1"
        except OSError:
            exam = False
        if self.path.startswith("/v1/apps/allowed"):
            body = json.dumps({"app": "khoj-tutor", "allowed": not exam, "reason": "exam_mode" if exam else None}).encode()
            return self.reply(body)
        if self.path != "/v1/state":
            self.send_response(404); self.end_headers(); return
        body = json.dumps({"onboarded": True, "mode": "home", "language": "en", "linked": False,
                           "dashboard_url": None, "device_id": "ci", "device_name": "ci",
                           "policy": {"version": 1, "exam_mode": exam,
                                      "allowed_apps": ["khoj-browser", "khoj-books", "khoj-tutor"]},
                           "now_allowed": True, "next_change": None}).encode()
        self.reply(body)

    def reply(self, body):
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *a):
        pass

http.server.ThreadingHTTPServer(("127.0.0.1", 8731), H).serve_forever()
