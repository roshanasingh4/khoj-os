#!/usr/bin/python3 -I
"""A test client for org.freedesktop.a11y.KeyboardMonitor (CI only, in a11y.yml).

  kbmon_client.py denied             call WatchKeyboard without owning the Orca name: must get AccessDenied
  kbmon_client.py watch <seconds>    own org.gnome.Orca.KeyboardMonitor (as at-spi2-core does for Orca), watch the
                                     keyboard, grab Insert as a modifier and "x" as a keystroke, then print every
                                     KeyEvent as one JSON line until <seconds> have passed. Prints "ready" first.
"""
import json
import sys

from gi.repository import Gio, GLib

NAME = "org.freedesktop.a11y.Manager"
PATH = "/org/freedesktop/a11y/Manager"
IFACE = "org.freedesktop.a11y.KeyboardMonitor"
XK_INSERT = 0xFF63
XK_X = 0x78


def call(bus, method, params=None):
    return bus.call_sync(NAME, PATH, IFACE, method, params, None, Gio.DBusCallFlags.NONE, 5000, None)


def denied(bus):
    try:
        call(bus, "WatchKeyboard")
    except GLib.Error as e:
        remote = Gio.DBusError.get_remote_error(e)
        print(remote)
        return 0 if remote == "org.freedesktop.DBus.Error.AccessDenied" else 1
    print("WatchKeyboard was allowed")
    return 1


def watch(bus, seconds):
    bus.call_sync("org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "RequestName",
                  GLib.Variant("(su)", ("org.gnome.Orca.KeyboardMonitor", 0)), None, Gio.DBusCallFlags.NONE,
                  5000, None)

    def on_signal(_conn, _sender, _path, _iface, _signal, params):
        released, state, keysym, unichar, keycode = params.unpack()
        print(json.dumps({"released": released, "state": state, "keysym": keysym, "unichar": unichar,
                          "keycode": keycode}), flush=True)

    bus.signal_subscribe(None, IFACE, "KeyEvent", PATH, None, Gio.DBusSignalFlags.NONE, on_signal)
    call(bus, "WatchKeyboard")
    call(bus, "SetKeyGrabs", GLib.Variant("(aua(uu))", ([XK_INSERT], [(XK_X, 0)])))
    print("ready", flush=True)
    loop = GLib.MainLoop()
    GLib.timeout_add_seconds(seconds, loop.quit)
    loop.run()
    return 0


def main(argv):
    bus = Gio.bus_get_sync(Gio.BusType.SESSION, None)
    if argv[1:2] == ["denied"]:
        return denied(bus)
    if argv[1:2] == ["watch"]:
        return watch(bus, int(argv[2]))
    print(__doc__, file=sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv))
