"""CI diagnostic: how GTK 4.18 + libadwaita 1.7 resolve the colours gtk.css uses (light and dark), and which icon
theme and settings GTK got (portal or GSettings). Prints one line per probe; never fails the run."""
import sys

import gi

gi.require_version("Gtk", "4.0")
gi.require_version("Adw", "1")
from gi.repository import Adw, Gdk, GLib, Gtk  # noqa: E402

CSS = """
:root { --probe-fg: rgb(from var(--window-fg-color) r g b);
        --probe-min: rgb(from var(--window-fg-color) calc(255 * min(r, 1)) 0 0);
        --probe-raw: rgb(from var(--window-fg-color) r 0 0);
        --probe-div: rgb(from var(--window-fg-color) calc(10 + 200 * r / 255) 0 0); }
label.fg { color: var(--probe-fg); }
label.min { color: var(--probe-min); }
label.raw { color: var(--probe-raw); }
label.div { color: var(--probe-div); }
label.bg { color: var(--window-bg-color); }
"""


def show(tag, labels):
    for name, lab in labels.items():
        c = lab.get_color()
        print(f"css-probe {tag} {name}: {c.red:.3f} {c.green:.3f} {c.blue:.3f} {c.alpha:.3f}", flush=True)


def main():
    app = Adw.Application(application_id="in.khoj.CssProbe")

    def activate(a):
        prov = Gtk.CssProvider()
        prov.load_from_string(CSS)
        Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), prov,
                                                  Gtk.STYLE_PROVIDER_PRIORITY_USER + 1)
        win = Adw.ApplicationWindow(application=a)
        box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
        labels = {}
        for n in ("fg", "min", "raw", "div", "bg"):
            lab = Gtk.Label(label=n)
            lab.add_css_class(n)
            box.append(lab)
            labels[n] = lab
        win.set_content(box)
        win.present()
        s = Gtk.Settings.get_default()
        print("css-probe icon theme:", s.get_property("gtk-icon-theme-name"), "font:",
              s.get_property("gtk-font-name"), flush=True)
        sm = Adw.StyleManager.get_default()

        def step(n=[0]):
            n[0] += 1
            if n[0] == 1:
                show("system dark=%s" % sm.get_dark(), labels)
                sm.set_color_scheme(Adw.ColorScheme.FORCE_LIGHT)
            elif n[0] == 2:
                show("light", labels)
                sm.set_color_scheme(Adw.ColorScheme.FORCE_DARK)
            else:
                show("dark", labels)
                a.quit()
                return False
            return True
        GLib.timeout_add(700, step)

    app.connect("activate", activate)
    GLib.timeout_add_seconds(15, lambda: (app.quit(), False)[1])
    app.run([])


try:
    main()
except Exception as e:  # a diagnostic only
    print("css-probe failed:", e, file=sys.stderr)
