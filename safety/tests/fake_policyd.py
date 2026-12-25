"""A stand-in for khoj-policyd's HTTP API, for the safety tests (GitHub Actions only).
  python3 -I fake_policyd.py <port>
Answers GET /v1/state, the safety endpoints from docs/contracts.md, khoj-requests' GET /api/requests/v1/requests
(an empty list) and GET /_test/counts for the tests."""
import http.server
import json
import sys
import threading
from urllib.parse import urlparse, parse_qs

port = int(sys.argv[1])
CATS = {'1xbet.com': 'gambling', 'adult.example': 'adult', 'malware.example': 'malware',
        'phish.example': 'phishing', 'blocked-bet.invalid': 'gambling'}
STATE = {"onboarded": True, "mode": "home", "language": "en", "linked": True, "dashboard_url": "https://dash.example.org",
         "device_id": "test", "device_name": "Test computer", "policy": {"version": 1}, "now_allowed": True,
         "next_change": None}
counts = {'warning': 0, 'blocked': 0, 'alert': 0}
lock = threading.Lock()


def lookup(host):
    host = host.lower().rstrip('.')
    parts = host.split('.')
    for i in range(len(parts) - 1):
        c = CATS.get('.'.join(parts[i:]))
        if c:
            return c
    return None


class H(http.server.BaseHTTPRequestHandler):
    def reply(self, code, obj=None):
        body = b'' if obj is None else json.dumps(obj).encode()
        self.send_response(code)
        if obj is not None:
            self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        u = urlparse(self.path)
        if u.path == '/v1/state':
            return self.reply(200, STATE)
        if u.path == '/v1/safety/lookup':
            host = parse_qs(u.query).get('host', [''])[0]
            c = lookup(host)
            return self.reply(200, {'blocked': c is not None, 'category': c, 'lists_version': '2026.12.24'})
        if u.path == '/api/requests/v1/requests':
            # khoj-requests, for the blocked screen's "Ask to open this site" (khoj-web proxies /api/requests here).
            return self.reply(200, {'requests': [], 'can_ask': {'site': {'allowed': True, 'approver': 'parent'}}})
        if u.path == '/_test/counts':
            with lock:
                return self.reply(200, counts)
        self.reply(404, {'error': 'not_found'})

    def do_POST(self):
        u = urlparse(self.path)
        n = int(self.headers.get('Content-Length') or 0)
        try:
            body = json.loads(self.rfile.read(n) or b'{}')
        except ValueError:
            return self.reply(400, {'error': 'bad_request'})
        if u.path != '/v1/safety/event':
            return self.reply(404, {'error': 'not_found'})
        if self.headers.get('Content-Type', '').split(';')[0] != 'application/json':
            return self.reply(415, {'error': 'unsupported_media_type'})
        kind = body.get('kind')
        if kind not in counts or set(body) != {'kind'}:
            return self.reply(400, {'error': 'bad_request'})
        with lock:
            counts[kind] += 1
        self.reply(200, {'counted': True, 'notified': kind == 'alert' and STATE['linked']})

    def log_message(self, *a):
        pass


http.server.ThreadingHTTPServer(('127.0.0.1', port), H).serve_forever()
