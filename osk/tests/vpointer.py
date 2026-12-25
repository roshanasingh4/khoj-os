#!/usr/bin/python3
"""A Wayland virtual pointer (zwlr_virtual_pointer_v1) for the keyboard's test: moves and clicks like a mouse or a
finger, so the keyboard is pressed the way a student presses it.

usage: vpointer.py WIDTH HEIGHT      then one command per line on stdin, "ok" on stdout after each:
  move X Y        the pointer to X, Y (screen pixels)
  click X Y       move there, press and release the left button
  press | release the left button
Speaks the Wayland wire protocol directly, as lang/tests/vkbd.py does.
"""
import os
import socket
import struct
import sys
import time

BTN_LEFT = 0x110


def wl_string(text):
    b = text.encode() + b"\0"
    return struct.pack("<I", len(b)) + b + b"\0" * (-len(b) % 4)


class Wayland:
    def __init__(self):
        path = os.path.join(os.environ["XDG_RUNTIME_DIR"], os.environ.get("WAYLAND_DISPLAY", "wayland-0"))
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect(path)
        self.next_id = 2
        self.buf = b""

    def new_id(self):
        self.next_id += 1
        return self.next_id - 1

    def send(self, obj, opcode, payload=b""):
        self.sock.sendall(struct.pack("<II", obj, ((8 + len(payload)) << 16) | opcode) + payload)

    def _read(self, n):
        while len(self.buf) < n:
            data = self.sock.recv(65536)
            if not data:
                sys.exit("vpointer: the compositor closed the connection")
            self.buf += data

    def roundtrip(self, on_event=lambda *a: None):
        done = self.new_id()
        self.send(1, 0, struct.pack("<I", done))  # wl_display.sync
        while True:
            self._read(8)
            obj, word = struct.unpack("<II", self.buf[:8])
            size, opcode = word >> 16, word & 0xFFFF
            self._read(size)
            payload, self.buf = self.buf[8:size], self.buf[size:]
            if obj == 1 and opcode == 0:  # wl_display.error
                oid, code, _ = struct.unpack("<III", payload[:12])
                sys.exit(f"vpointer: protocol error {code} on object {oid}: {payload[12:].rstrip(bytes(1)).decode()}")
            if obj == done:
                return
            on_event(obj, opcode, payload)


def main():
    width, height = int(sys.argv[1]), int(sys.argv[2])
    wl = Wayland()
    registry = wl.new_id()
    wl.send(1, 1, struct.pack("<I", registry))  # wl_display.get_registry
    globals_ = {}

    def on_global(obj, opcode, p):
        if obj == registry and opcode == 0:
            name, n = struct.unpack("<II", p[:8])
            iface = p[8:8 + n - 1].decode()
            off = 8 + n + (-n % 4)
            globals_.setdefault(iface, (name, struct.unpack("<I", p[off:off + 4])[0]))

    wl.roundtrip(on_global)

    def bind(iface, version):
        if iface not in globals_:
            sys.exit(f"vpointer: the compositor does not offer {iface}")
        name, have = globals_[iface]
        new = wl.new_id()
        wl.send(registry, 0, struct.pack("<I", name) + wl_string(iface) + struct.pack("<II", min(version, have), new))
        return new

    seat = bind("wl_seat", 1)
    manager = bind("zwlr_virtual_pointer_manager_v1", 1)
    ptr = wl.new_id()
    wl.send(manager, 0, struct.pack("<II", seat, ptr))  # create_virtual_pointer(seat, id)
    wl.roundtrip()
    start = time.monotonic()

    def ms():
        return int((time.monotonic() - start) * 1000) & 0xFFFFFFFF

    def move(x, y):
        x = max(0, min(width - 1, int(x)))
        y = max(0, min(height - 1, int(y)))
        wl.send(ptr, 1, struct.pack("<IIIII", ms(), x, y, width, height))  # motion_absolute
        wl.send(ptr, 4)  # frame

    def button(state):
        wl.send(ptr, 2, struct.pack("<III", ms(), BTN_LEFT, state))  # button
        wl.send(ptr, 4)

    print("ready", flush=True)
    for line in sys.stdin:
        parts = line.split()
        if not parts:
            continue
        if parts[0] == "move":
            move(float(parts[1]), float(parts[2]))
        elif parts[0] == "click":
            move(float(parts[1]), float(parts[2]))
            wl.roundtrip()
            time.sleep(0.03)
            button(1)
            wl.roundtrip()
            time.sleep(0.06)
            button(0)
        elif parts[0] == "press":
            button(1)
        elif parts[0] == "release":
            button(0)
        wl.roundtrip()
        print("ok", flush=True)
    wl.send(ptr, 8)  # destroy
    wl.roundtrip()


if __name__ == "__main__":
    main()
