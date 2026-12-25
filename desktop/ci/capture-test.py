#!/usr/bin/env python3
"""The browser's screen sharing under labwc (desktop.yml): Chromium on Wayland asks for the screen with
getDisplayMedia, as beta/'s "Take a picture of the screen" does, which goes through xdg-desktop-portal and
xdg-desktop-portal-wlr (whole screen, no picker program) over PipeWire. Driven over the DevTools protocol, so the
call has a user gesture like a button press. Prints the frame size and exits 0, or says what went wrong and exits 1.
Usage: capture-test.py <devtools port> <page url>"""
import base64, json, os, socket, struct, sys, time, urllib.request

port, page = int(sys.argv[1]), sys.argv[2]


def target():
    for _ in range(60):
        try:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/json/list", timeout=2) as r:
                for t in json.load(r):
                    if t.get("type") == "page" and t.get("url", "").startswith(page):
                        return t["webSocketDebuggerUrl"]
        except OSError:
            pass
        time.sleep(0.5)
    sys.exit("capture: the page never showed up in DevTools")


class WS:  # just enough of RFC 6455 for one DevTools session (text frames, client masking)
    def __init__(self, url):
        rest = url.split("://", 1)[1]
        hostport, path = rest.split("/", 1)
        host, p = hostport.split(":")
        self.s = socket.create_connection((host, int(p)), timeout=60)
        key = base64.b64encode(os.urandom(16)).decode()
        self.s.sendall((f"GET /{path} HTTP/1.1\r\nHost: {hostport}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
                        f"Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n\r\n").encode())
        head = b""
        while b"\r\n\r\n" not in head:
            head += self.s.recv(1)
        if b" 101 " not in head.split(b"\r\n")[0]:
            sys.exit(f"capture: DevTools refused the socket: {head[:80]!r}")

    def send(self, obj):
        data = json.dumps(obj).encode()
        mask = os.urandom(4)
        n = len(data)
        hdr = bytes([0x81]) + (bytes([0x80 | n]) if n < 126 else bytes([0x80 | 126]) + struct.pack(">H", n))
        self.s.sendall(hdr + mask + bytes(b ^ mask[i % 4] for i, b in enumerate(data)))

    def _read(self, n):
        buf = b""
        while len(buf) < n:
            chunk = self.s.recv(n - len(buf))
            if not chunk:
                sys.exit("capture: DevTools closed the socket")
            buf += chunk
        return buf

    def recv(self):
        msg = b""
        while True:
            b0, b1 = self._read(2)
            n = b1 & 0x7F
            if n == 126:
                n = struct.unpack(">H", self._read(2))[0]
            elif n == 127:
                n = struct.unpack(">Q", self._read(8))[0]
            msg += self._read(n)
            if b0 & 0x80:
                return json.loads(msg)


ws = WS(target())
ws.send({"id": 1, "method": "Runtime.evaluate", "params": {
    "expression": "navigator.mediaDevices.getDisplayMedia({video: true}).then(s => {"
                  " const t = s.getVideoTracks()[0], c = t.getSettings(); t.stop();"
                  " return c.width + 'x' + c.height + ' ' + (c.displaySurface || ''); })",
    "awaitPromise": True, "userGesture": True, "returnByValue": True}})
while True:
    m = ws.recv()
    if m.get("id") != 1:
        continue
    r = m.get("result", {})
    if "exceptionDetails" in r:
        sys.exit("capture: getDisplayMedia failed: " + r["exceptionDetails"].get("exception", {}).get("description", str(r)))
    v = r.get("result", {}).get("value", "")
    print("capture:", v)
    w = int(v.split("x")[0]) if v[:1].isdigit() else 0
    sys.exit(0 if w > 0 else 1)
