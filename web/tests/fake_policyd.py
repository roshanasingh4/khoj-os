"""A stand-in for khoj-policyd's HTTP API, for the screenshot job.
  python3 fake_policyd.py <port> <state.json>   (the state file is re-read on every request)"""
import http.server, sys

port, state = int(sys.argv[1]), sys.argv[2]


class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path.split('?')[0] != '/v1/state':
            self.send_error(404)
            return
        body = open(state, 'rb').read()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        # The shell's foreground app report: always allowed, no warning.
        if self.path != '/v1/focus':
            self.send_error(404)
            return
        import json
        n = int(self.headers.get('Content-Length') or 0)
        app = json.loads(self.rfile.read(n) or b'{}').get('app')
        body = json.dumps({"app": app, "allowed": True, "reason": None, "minutes_left": None, "warning": False}).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *a):
        pass


http.server.ThreadingHTTPServer(('127.0.0.1', port), H).serve_forever()
