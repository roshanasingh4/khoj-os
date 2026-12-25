#!/usr/bin/env python3
"""Stand-ins for NetworkManager, UPower, logind and BlueZ on a private system bus, for the headless screenshots in CI
(desktop/ci/headless-test.sh). Only what khoj-shell reads: a Wi-Fi device connected to "School-WiFi" with a few
other networks in range, a battery at 78 %, logind's CanPowerOff/CanReboot, and one Bluetooth adapter (on). Nothing here is real."""
import dbus
import dbus.service
from dbus.mainloop.glib import DBusGMainLoop
from gi.repository import GLib

NM = "org.freedesktop.NetworkManager"
UP = "org.freedesktop.UPower"
LD = "org.freedesktop.login1"
BZ = "org.bluez"
PROPS = "org.freedesktop.DBus.Properties"


class Obj(dbus.service.Object):
    def __init__(self, bus, path, props):
        super().__init__(bus, path)
        self.props = props  # {iface: {name: value}}

    @dbus.service.method(PROPS, in_signature="ss", out_signature="v")
    def Get(self, iface, name):
        try:
            return self.props[iface][name]
        except KeyError:
            raise dbus.exceptions.DBusException(f"no property {iface}.{name}",
                                                name="org.freedesktop.DBus.Error.UnknownProperty")

    @dbus.service.method(PROPS, in_signature="s", out_signature="a{sv}")
    def GetAll(self, iface):
        return dbus.Dictionary(self.props.get(iface, {}), signature="sv")

    @dbus.service.method(PROPS, in_signature="ssv")
    def Set(self, iface, name, value):
        self.props.setdefault(iface, {})[name] = value
        self.PropertiesChanged(iface, {name: value}, [])

    @dbus.service.signal(PROPS, signature="sa{sv}as")
    def PropertiesChanged(self, iface, changed, invalidated):
        pass


def ssid(s):
    return dbus.Array([dbus.Byte(b) for b in s.encode()], signature="y")


class NetworkManager(Obj):
    def __init__(self, bus, devices):
        self.devices = devices
        super().__init__(bus, "/org/freedesktop/NetworkManager", {NM: {
            "State": dbus.UInt32(70), "WirelessEnabled": dbus.Boolean(True), "NetworkingEnabled": dbus.Boolean(True),
            "Connectivity": dbus.UInt32(4),
            "PrimaryConnection": dbus.ObjectPath("/org/freedesktop/NetworkManager/ActiveConnection/1"),
            "PrimaryConnectionType": dbus.String("802-11-wireless"),
            "Devices": dbus.Array(devices, signature="o")}})

    @dbus.service.method(NM, out_signature="ao")
    def GetDevices(self):
        return dbus.Array(self.devices, signature="o")

    @dbus.service.method(NM, out_signature="ao")
    def GetAllDevices(self):
        return dbus.Array(self.devices, signature="o")


class Wireless(Obj):
    def __init__(self, bus, path, aps, active):
        self.aps = aps
        super().__init__(bus, path, {
            NM + ".Device": {"DeviceType": dbus.UInt32(2), "Interface": "wlan0", "State": dbus.UInt32(100)},
            NM + ".Device.Wireless": {"ActiveAccessPoint": dbus.ObjectPath(active),
                                      "AccessPoints": dbus.Array(aps, signature="o")}})

    @dbus.service.method(NM + ".Device.Wireless", out_signature="ao")
    def GetAllAccessPoints(self):
        return dbus.Array(self.aps, signature="o")

    @dbus.service.method(NM + ".Device.Wireless", in_signature="a{sv}")
    def RequestScan(self, options):
        pass


class Manager(Obj):
    @dbus.service.method(LD + ".Manager", out_signature="s")
    def CanPowerOff(self):
        return "yes"

    @dbus.service.method(LD + ".Manager", out_signature="s")
    def CanReboot(self):
        return "yes"


class Session(Obj):
    @dbus.service.method(LD + ".Session", in_signature="ssu")
    def SetBrightness(self, subsystem, name, value):
        with open(f"/tmp/khoj-backlight/{name}/brightness", "w") as f:
            f.write(str(value))


class BluezRoot(dbus.service.Object):
    def __init__(self, bus, objs):
        super().__init__(bus, "/")
        self.objs = objs

    @dbus.service.method("org.freedesktop.DBus.ObjectManager", out_signature="a{oa{sa{sv}}}")
    def GetManagedObjects(self):
        return {dbus.ObjectPath(o.__dbus_object_path__): o.props for o in self.objs}


def main():
    DBusGMainLoop(set_as_default=True)
    bus = dbus.SystemBus()
    names = [dbus.service.BusName(n, bus) for n in (NM, UP, LD, BZ)]
    base = "/org/freedesktop/NetworkManager"
    nets = [("School-WiFi", 82, 0x10), ("Library", 64, 0x10), ("Home-5G", 40, 0x10), ("Guest", 28, 0)]
    aps = []
    for i, (name, strength, rsn) in enumerate(nets, 1):
        p = f"{base}/AccessPoint/{i}"
        aps.append(dbus.ObjectPath(p))
        Obj(bus, p, {NM + ".AccessPoint": {"Ssid": ssid(name), "Strength": dbus.Byte(strength),
                                           "Flags": dbus.UInt32(1 if rsn else 0), "WpaFlags": dbus.UInt32(0),
                                           "RsnFlags": dbus.UInt32(rsn), "Frequency": dbus.UInt32(2437)}})
    dev = f"{base}/Devices/1"
    Wireless(bus, dev, aps, aps[0])
    Obj(bus, f"{base}/ActiveConnection/1", {NM + ".Connection.Active": {
        "SpecificObject": aps[0], "Type": "802-11-wireless", "Id": "School-WiFi", "State": dbus.UInt32(2)}})
    NetworkManager(bus, [dbus.ObjectPath(dev)])
    Obj(bus, "/org/freedesktop/UPower", {UP: {"OnBattery": dbus.Boolean(True)}})
    Obj(bus, "/org/freedesktop/UPower/devices/DisplayDevice", {UP + ".Device": {
        "IsPresent": dbus.Boolean(True), "Type": dbus.UInt32(2), "Percentage": dbus.Double(78.0),
        "State": dbus.UInt32(2), "TimeToEmpty": dbus.Int64(4 * 3600 + 10 * 60)}})
    Manager(bus, "/org/freedesktop/login1", {})
    Session(bus, "/org/freedesktop/login1/session/auto", {})
    hci = Obj(bus, "/org/bluez/hci0", {BZ + ".Adapter1": {"Powered": dbus.Boolean(True), "Name": "khoj-pc"}})
    BluezRoot(bus, [hci])
    print("mock-system-bus: ready", flush=True)
    del names[:0]
    GLib.MainLoop().run()


if __name__ == "__main__":
    main()
