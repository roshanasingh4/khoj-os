"""Tiny Chrome DevTools Protocol client for the IME test: evaluates an expression in the first page.

usage: python3 cdp.py <port> <js expression>     prints the result value (strings raw, other values as JSON)
"""
import json
import sys
import time
import urllib.request

import websocket  # python3-websocket


def page_ws(port):
    for _ in range(100):
        try:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/json/list", timeout=2) as r:
                pages = [p for p in json.load(r) if p.get("type") == "page"]
            if pages:
                return pages[0]["webSocketDebuggerUrl"]
        except OSError:
            pass
        time.sleep(0.3)
    raise SystemExit("cdp: no page")


def main():
    port, expr = sys.argv[1], sys.argv[2]
    ws = websocket.create_connection(page_ws(port), timeout=10, suppress_origin=True)
    ws.send(json.dumps({"id": 1, "method": "Runtime.evaluate", "params": {"expression": expr, "returnByValue": True}}))
    while True:
        msg = json.loads(ws.recv())
        if msg.get("id") == 1:
            break
    ws.close()
    result = msg.get("result", {}).get("result", {})
    value = result.get("value")
    print(value if isinstance(value, str) else json.dumps(value, ensure_ascii=False))


if __name__ == "__main__":
    main()
