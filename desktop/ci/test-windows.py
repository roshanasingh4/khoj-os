#!/usr/bin/python3
"""Two windows as a Debian app opens them (desktop.yml, run with python3 -I): "Khoj test: app", a normal 640x400
window, and "Khoj test: dialog", a 360x200 dialog on it. On screens up to 1366x768 the app window opens maximized
(khoj-shell's window rule in labwc), so the on-screen keyboard shrinks it; the dialog keeps its size."""
import gi

gi.require_version("Gtk", "4.0")
from gi.repository import GLib, Gtk  # noqa: E402


def activate(app):
    win = Gtk.ApplicationWindow(application=app, title="Khoj test: app")
    win.set_default_size(640, 400)
    win.set_child(Gtk.Entry(margin_top=24, margin_start=24, margin_end=24, valign=Gtk.Align.END, margin_bottom=24))
    win.present()

    def dialog():   # once the app window is on screen, as a real dialog opens (labwc sees its parent then)
        dlg = Gtk.Window(title="Khoj test: dialog", transient_for=win, modal=True)
        dlg.set_default_size(360, 200)
        dlg.set_child(Gtk.Label(label="A dialog keeps its size"))
        dlg.present()
        return False

    GLib.timeout_add(1000, dialog)


app = Gtk.Application(application_id="in.khoj.TestWindows")
app.connect("activate", activate)
app.run([])
