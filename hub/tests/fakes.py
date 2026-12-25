"""Stand-ins for the local services behind the hub, for CI only (the runner has no tutor model, ZIMs or Pyodide).
  python3 -I fakes.py <state dir>
Serves, on 127.0.0.1: policyd (8731), tutor (8733), coding (8735), the hub's kiwix (8737) and khoj-web's system API
(8730). Every request seen is appended to <state dir>/seen.log, so CI can check what reached which service.
policyd's state is <state dir>/state.json, re-read on every request; the guardian PIN is 4826."""
import http.server, json, os, sys, threading, time

state_dir = sys.argv[1]
SEEN = os.path.join(state_dir, 'seen.log')
lock = threading.Lock()


def seen(port, method, path):
    with lock, open(SEEN, 'a') as f:
        f.write(f'{port} {method} {path}\n')


def handler(port):
    class H(http.server.BaseHTTPRequestHandler):
        protocol_version = 'HTTP/1.1'

        def send(self, code, body, ctype='application/json', extra=None):
            data = body if isinstance(body, bytes) else body.encode()
            self.send_response(code)
            self.send_header('Content-Type', ctype)
            self.send_header('Content-Length', str(len(data)))
            for k, v in (extra or {}).items():
                self.send_header(k, v)
            self.end_headers()
            if self.command != 'HEAD':
                self.wfile.write(data)

        def body(self):
            n = int(self.headers.get('Content-Length') or 0)
            return self.rfile.read(n) if n else b''

        def do_HEAD(self):
            self.do_GET()

        def do_GET(self):
            seen(port, 'GET', self.path)
            p = self.path.split('?')[0]
            if port in (8731, 8730) and p in ('/v1/state', '/api/policyd/v1/state'):
                return self.send(200, open(os.path.join(state_dir, 'state.json'), 'rb').read())
            if port == 8730 and p == '/api/system/status':
                return self.send(200, json.dumps({
                    'network': {'state': 'connected', 'kind': 'ethernet', 'ssid': None, 'strength': None},
                    'battery': None, 'volume': {'percent': 60, 'muted': False},
                    'power': {'can_poweroff': True, 'can_reboot': True}}))
            if port == 8733 and p == '/v1/status':
                st = json.load(open(os.path.join(state_dir, 'state.json')))
                return self.send(200, json.dumps({'state': 'idle', 'model': None, 'models': ['placeholder'], 'build': 'baseline',
                                                  'exam_mode': bool(st.get('policy', {}).get('exam_mode')), 'version': 'ci', 'llama_cpp': 'none'}))
            if port == 8735:
                if p == '/':
                    return self.send(200, '<!doctype html><title>Coding</title><h1>Khoj coding (CI stand-in)</h1>'
                                     '<a href="python.html">Python</a>', 'text/html')
                if p == '/python.html':
                    return self.send(200, '<!doctype html><h1>Python playground (CI stand-in)</h1>', 'text/html')
                if p == '/vendor':
                    return self.send(301, '', 'text/plain', {'Location': '/vendor/'})
            if port == 8737 and p.startswith('/wiki/'):
                return self.send(200, '<!doctype html><meta name="viewport" content="width=device-width">'
                                 '<title>Wikipedia</title><h1>विकिपीडिया (CI stand-in)</h1>'
                                 '<p><a href="/wiki/content/wikipedia_hi_all_mini/A/भारत">भारत</a></p>', 'text/html; charset=utf-8')
            self.send(404, '{"error":"not_found"}')

        def do_POST(self):
            seen(port, 'POST', self.path)
            raw = self.body()
            p = self.path.split('?')[0]
            if port == 8731 and p == '/v1/pin/check':
                ok = json.loads(raw or b'{}').get('guardian_pin') == '4826'
                return self.send(204, b'') if ok else self.send(403, '{"error":"pin_wrong","attempts_left":4}')
            if port == 8733 and p == '/v1/ask':
                req = json.loads(raw)
                with open(os.path.join(state_dir, 'ask.json'), 'w') as f:
                    json.dump(req, f, ensure_ascii=False)
                first = req['passages'][0]
                lines = [{'type': 'start', 'language': req['language'], 'maths': False},
                         {'type': 'status', 'state': 'loading'}]
                answer = (f"{first['text'].split('.')[0]}. [1]" if req['language'] == 'en'
                          else f"किताब के अनुसार: {first['text'].split('.')[0]}. [1]")
                lines += [{'type': 'delta', 'text': answer[:20]}, {'type': 'delta', 'text': answer[20:]},
                          {'type': 'done', 'answer': answer, 'refused': False,
                           'citations': [{'index': 1, 'id': first['id'], 'book': first['book'], 'chapter': str(first['chapter']), 'page': str(first['page'])}]}]
                self.send_response(200)
                self.send_header('Content-Type', 'application/x-ndjson')
                self.send_header('Transfer-Encoding', 'chunked')
                self.end_headers()
                for line in lines:
                    chunk = (json.dumps(line, ensure_ascii=False) + '\n').encode()
                    self.wfile.write(b'%x\r\n%s\r\n' % (len(chunk), chunk))
                    self.wfile.flush()
                    time.sleep(0.05)
                self.wfile.write(b'0\r\n\r\n')
                return
            self.send(404, '{"error":"not_found"}')

        def log_message(self, *a):
            pass
    return H


for port in (8730, 8731, 8733, 8735, 8737):
    srv = http.server.ThreadingHTTPServer(('127.0.0.1', port), handler(port))
    threading.Thread(target=srv.serve_forever, daemon=True).start()
print('fakes up', flush=True)
threading.Event().wait()
