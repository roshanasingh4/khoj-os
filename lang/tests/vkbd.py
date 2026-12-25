#!/usr/bin/python3
"""Press keys on a Wayland virtual keyboard that carries a standard keymap, by evdev key code.

wtype uploads a keymap of its own, with one keycode per character it types, so a layout the input method
applies itself (fcitx5's keyboard-in, InScript) would see the wrong keys. A real keyboard sends physical
keycodes; this does the same. Usage: vkbd.py [--layout us] CODE... (evdev codes, e.g. 37 for K).
Speaks the Wayland wire protocol directly (wl_registry, wl_seat, zwp_virtual_keyboard_manager_v1).
"""
import array
import ctypes
import os
import socket
import struct
import sys
import time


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

    def send(self, obj, opcode, payload=b"", fds=()):
        msg = struct.pack("<II", obj, ((8 + len(payload)) << 16) | opcode) + payload
        anc = [(socket.SOL_SOCKET, socket.SCM_RIGHTS, array.array("i", fds))] if fds else []
        self.sock.sendmsg([msg], anc)

    def _read(self, n):
        while len(self.buf) < n:
            data = self.sock.recv(65536)
            if not data:
                sys.exit("vkbd: the compositor closed the connection")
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
                sys.exit(f"vkbd: protocol error {code} on object {oid}: {payload[12:].rstrip(bytes(1)).decode()}")
            if obj == done:
                return
            on_event(obj, opcode, payload)


def keymap_text(layout):
    xkb = ctypes.CDLL("libxkbcommon.so.0")

    class Names(ctypes.Structure):
        _fields_ = [(f, ctypes.c_char_p) for f in ("rules", "model", "layout", "variant", "options")]

    xkb.xkb_context_new.restype = ctypes.c_void_p
    xkb.xkb_context_new.argtypes = [ctypes.c_int]
    xkb.xkb_keymap_new_from_names.restype = ctypes.c_void_p
    xkb.xkb_keymap_new_from_names.argtypes = [ctypes.c_void_p, ctypes.POINTER(Names), ctypes.c_int]
    xkb.xkb_keymap_get_as_string.restype = ctypes.c_void_p
    xkb.xkb_keymap_get_as_string.argtypes = [ctypes.c_void_p, ctypes.c_int]
    ctx = xkb.xkb_context_new(0)
    keymap = xkb.xkb_keymap_new_from_names(ctx, ctypes.byref(Names(b"evdev", b"pc105", layout.encode(), b"", b"")), 0)
    if not keymap:
        sys.exit(f"vkbd: no xkb keymap for layout {layout}")
    return ctypes.string_at(xkb.xkb_keymap_get_as_string(keymap, 1))


def main(argv):
    layout = "us"
    if argv[:1] == ["--layout"]:
        layout, argv = argv[1], argv[2:]
    codes = [int(a) for a in argv]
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
            sys.exit(f"vkbd: the compositor does not offer {iface}")
        name, have = globals_[iface]
        new = wl.new_id()
        wl.send(registry, 0, struct.pack("<I", name) + wl_string(iface) + struct.pack("<II", min(version, have), new))
        return new

    seat = bind("wl_seat", 1)
    manager = bind("zwp_virtual_keyboard_manager_v1", 1)
    vk = wl.new_id()
    wl.send(manager, 0, struct.pack("<II", seat, vk))  # create_virtual_keyboard
    text = keymap_text(layout) + b"\0"
    fd = os.memfd_create("vkbd-keymap")
    os.write(fd, text)
    wl.send(vk, 0, struct.pack("<II", 1, len(text)), fds=[fd])  # keymap(XKB_V1, fd, size)
    os.close(fd)
    wl.roundtrip()
    time.sleep(0.3)
    start = time.monotonic()
    for code in codes:
        for state in (1, 0):
            ms = int((time.monotonic() - start) * 1000) & 0xFFFFFFFF
            wl.send(vk, 1, struct.pack("<III", ms, code, state))  # key(time, key, state)
            wl.roundtrip()
            time.sleep(0.05)
    time.sleep(0.3)
    wl.send(vk, 3)  # destroy
    wl.roundtrip()


if __name__ == "__main__":
    main(sys.argv[1:])
