#!/usr/bin/env python3
"""A stand-in for BlueZ (org.bluez) on the test's private system bus, for Settings and quick settings in CI.
One adapter (hci0, powered) and three devices: paired and connected headphones, a paired mouse, and a speaker that
is ready to pair. Powered, Pair, Connect, Disconnect, RemoveDevice and discovery change the objects and send
PropertiesChanged / InterfacesAdded / InterfacesRemoved like the real daemon."""
import dbus
import dbus.mainloop.glib
import dbus.service
from gi.repository import GLib

OM = "org.freedesktop.DBus.ObjectManager"
PROPS = "org.freedesktop.DBus.Properties"
AD = "org.bluez.Adapter1"
DEV = "org.bluez.Device1"


class Obj(dbus.service.Object):
    def __init__(self, bus, path, iface, props):
        super().__init__(bus, path)
        self.path, self.iface, self.props = path, iface, props

    @dbus.service.method(PROPS, in_signature="ss", out_signature="v")
    def Get(self, iface, name):
        return self.props[name]

    @dbus.service.method(PROPS, in_signature="s", out_signature="a{sv}")
    def GetAll(self, iface):
        return dbus.Dictionary(self.props, signature="sv") if iface == self.iface else {}

    @dbus.service.method(PROPS, in_signature="ssv")
    def Set(self, iface, name, value):
        self.change(name, value)

    @dbus.service.signal(PROPS, signature="sa{sv}as")
    def PropertiesChanged(self, iface, changed, invalidated):
        pass

    def change(self, name, value):
        self.props[name] = value
        self.PropertiesChanged(self.iface, dbus.Dictionary({name: value}, signature="sv"), dbus.Array([], "s"))


class Device(Obj):
    @dbus.service.method(DEV)
    def Connect(self):
        self.change("Connected", dbus.Boolean(True))

    @dbus.service.method(DEV)
    def Disconnect(self):
        self.change("Connected", dbus.Boolean(False))

    @dbus.service.method(DEV)
    def Pair(self):
        self.change("Paired", dbus.Boolean(True))
        self.change("Connected", dbus.Boolean(True))


class Adapter(Obj):
    def __init__(self, bus, root):
        super().__init__(bus, "/org/bluez/hci0", AD, {
            "Address": "00:1A:7D:DA:71:13", "Name": "khoj-pc", "Alias": "khoj-pc", "Powered": dbus.Boolean(True),
            "Discoverable": dbus.Boolean(False), "Pairable": dbus.Boolean(True), "Discovering": dbus.Boolean(False)})
        self.root = root

    @dbus.service.method(AD)
    def StartDiscovery(self):
        self.change("Discovering", dbus.Boolean(True))

    @dbus.service.method(AD)
    def StopDiscovery(self):
        self.change("Discovering", dbus.Boolean(False))

    @dbus.service.method(AD, in_signature="o")
    def RemoveDevice(self, path):
        self.root.remove(str(path))


class Root(dbus.service.Object):
    def __init__(self, bus):
        super().__init__(bus, "/")
        self.bus, self.objs = bus, {}

    def add(self, o):
        self.objs[o.path] = o
        self.InterfacesAdded(o.path, {o.iface: dbus.Dictionary(o.props, signature="sv")})

    def remove(self, path):
        o = self.objs.pop(path, None)
        if o:
            o.remove_from_connection()
            self.InterfacesRemoved(path, [o.iface])

    @dbus.service.method(OM, out_signature="a{oa{sa{sv}}}")
    def GetManagedObjects(self):
        return {p: {o.iface: dbus.Dictionary(o.props, signature="sv")} for p, o in self.objs.items()}

    @dbus.service.signal(OM, signature="oa{sa{sv}}")
    def InterfacesAdded(self, path, ifaces):
        pass

    @dbus.service.signal(OM, signature="oas")
    def InterfacesRemoved(self, path, ifaces):
        pass


def dev(bus, mac, name, icon, paired, connected):
    path = "/org/bluez/hci0/dev_" + mac.replace(":", "_")
    return Device(bus, path, DEV, {"Address": mac, "Name": name, "Alias": name, "Icon": icon,
                                   "Paired": dbus.Boolean(paired), "Trusted": dbus.Boolean(paired),
                                   "Connected": dbus.Boolean(connected), "Adapter": dbus.ObjectPath("/org/bluez/hci0")})


def main():
    dbus.mainloop.glib.DBusGMainLoop(set_as_default=True)
    bus = dbus.SystemBus()
    name = dbus.service.BusName("org.bluez", bus)
    root = Root(bus)
    root.add(Adapter(bus, root))
    root.add(dev(bus, "41:42:5A:11:22:01", "boAt Rockerz 450", "audio-headset", True, True))
    root.add(dev(bus, "41:42:5A:11:22:02", "Logitech M240", "input-mouse", True, False))
    root.add(dev(bus, "41:42:5A:11:22:03", "JBL Go 3", "audio-card", False, False))
    print("mock-bluez: ready", name.get_name(), flush=True)
    GLib.MainLoop().run()


if __name__ == "__main__":
    main()
