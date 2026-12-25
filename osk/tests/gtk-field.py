#!/usr/bin/python3
"""A GTK 4 window with one text field, for the keyboard's test (osk/tests/run-tests.py).

The window is maximized, so the compositor sizes it to the free area: the keyboard's exclusive zone must shrink it.
Controlled through files in $OSK_GTK_DIR (default /tmp/osk-gtk):
  cmd          one command per write, read and removed every 50 ms:
               clear | focus | unfocus | purpose:<free|email|url|number|password> | quit
  value.json   written on every change: {"text", "focus", "purpose", "width", "height", "seq"}
"""
import json
import os
import sys

import gi

gi.require_version("Gdk", "4.0")
gi.require_version("Gtk", "4.0")
from gi.repository import Gdk, GLib, Gtk  # noqa: E402

DIR = os.environ.get("OSK_GTK_DIR", "/tmp/osk-gtk")
os.makedirs(DIR, exist_ok=True)
CSS = b"""
window { background: #f6f3ee; }
.title { font: 600 20px "Noto Sans"; color: #1d2230; }
entry { font: 30px "Noto Sans", "Noto Sans Devanagari", "Noto Sans Bengali", "Noto Sans Tamil", "Noto Sans Telugu",
        "Noto Sans Gujarati", "Noto Sans Kannada"; min-height: 64px; padding: 0 16px; }
"""


class App(Gtk.Application):
    def __init__(self):
        super().__init__(application_id="in.khoj.OskTestField")
        self.seq = 0

    def do_activate(self):
        prov = Gtk.CssProvider()
        prov.load_from_data(CSS)
        Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), prov, 800)
        self.win = Gtk.ApplicationWindow(application=self, title="Text field (GTK)")
        box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=14)
        for m in ("set_margin_top", "set_margin_bottom", "set_margin_start", "set_margin_end"):
            getattr(box, m)(28)
        title = Gtk.Label(label="Type here", xalign=0)
        title.add_css_class("title")
        box.append(title)
        # The field sits at the bottom of a page taller than the window is with the keyboard open, as in a long
        # form: the window shrinks above the keyboard, and the field is in view only if it scrolls there.
        spacer = Gtk.Box(vexpand=True)
        spacer.set_size_request(-1, 420)
        box.append(spacer)
        self.entry = Gtk.Entry()
        self.entry.set_hexpand(True)
        self.entry.connect("changed", lambda *_: self.report())
        box.append(self.entry)
        self.button = Gtk.Button(label="Done")
        self.button.set_halign(Gtk.Align.END)
        box.append(self.button)
        self.scroll = Gtk.ScrolledWindow(hscrollbar_policy=Gtk.PolicyType.NEVER)
        self.content = box
        self.scroll.set_child(box)  # a GtkViewport, which scrolls to the focused widget when focus moves
        self.win.set_child(self.scroll)
        # The keyboard opened and the window got shorter: once the size has settled, the field is brought back.
        self.stable = 0       # the page size the field was last placed for
        self.seen = 0         # the page size now
        self.settle = 0       # polls since it last changed
        GLib.timeout_add(50, self.follow)
        self.win.maximize()
        self.win.present()
        self.entry.grab_focus()
        GLib.timeout_add(50, self.poll)
        GLib.timeout_add(250, self.report)

    def focused(self):
        return self.entry.has_focus() or (self.entry.get_first_child() is not None and
                                          self.entry.get_first_child().has_focus())

    def follow(self):
        """The window got shorter (the keyboard opened): keep the focused field in view, as GtkViewport does
        when focus moves. GTK does not do this on a resize by itself; apps with long pages should."""
        page = self.scroll.get_vadjustment().get_page_size()
        if page != self.seen:
            self.seen, self.settle = page, 0
            return True
        self.settle += 1
        if self.settle == 3 and page != self.stable:  # 150 ms without a change
            if page < self.stable and self.focused():
                self.bring()
            self.stable = page
            self.report()
        return True

    def bring(self):
        """Scroll the least distance that shows the field whole in what is on screen (the window's own area)."""
        adj = self.scroll.get_vadjustment()
        ok, r = self.entry.compute_bounds(self.win)
        if ok:
            top, bottom, view = r.origin.y, r.origin.y + r.size.height, self.win.get_height()
            if bottom + 12 > view:
                adj.set_value(adj.get_value() + bottom + 12 - view)
            elif top < 12:
                adj.set_value(max(0, adj.get_value() - (12 - top)))
        self.report()
        return False

    def report(self):
        self.seq += 1
        foc = self.focused()
        # Where the field is in the window as it is on screen (after scrolling).
        b = self.entry.compute_bounds(self.win)
        data = {"text": self.entry.get_text(), "focus": bool(self.win.is_active() and foc),
                "purpose": self.entry.get_input_purpose().value_nick,
                "width": self.win.get_width(), "height": self.win.get_height(),
                "field_top": b[1].origin.y if b[0] else -1,
                "field_bottom": (b[1].origin.y + b[1].size.height) if b[0] else -1, "seq": self.seq}
        tmp = os.path.join(DIR, "value.json.tmp")
        with open(tmp, "w", encoding="utf-8") as f:
            json.dump(data, f, ensure_ascii=False)
        os.replace(tmp, os.path.join(DIR, "value.json"))
        return True

    def poll(self):
        p = os.path.join(DIR, "cmd")
        if os.path.exists(p):
            with open(p, encoding="utf-8") as f:
                cmd = f.read().strip()
            os.unlink(p)
            self.do_cmd(cmd)
        return True

    def do_cmd(self, cmd):
        if cmd == "clear":
            self.entry.set_text("")
            self.entry.grab_focus()
        elif cmd == "focus":
            self.entry.grab_focus()
        elif cmd == "unfocus":
            self.button.grab_focus()
        elif cmd.startswith("purpose:"):
            p = cmd.split(":", 1)[1]
            self.button.grab_focus()
            self.entry.set_visibility(p != "password")
            self.entry.set_input_purpose({"free": Gtk.InputPurpose.FREE_FORM, "email": Gtk.InputPurpose.EMAIL,
                                          "url": Gtk.InputPurpose.URL, "number": Gtk.InputPurpose.NUMBER,
                                          "password": Gtk.InputPurpose.PASSWORD}[p])
            GLib.timeout_add(150, lambda: (self.entry.grab_focus(), False)[1])
        elif cmd == "quit":
            self.quit()
        self.report()


if __name__ == "__main__":
    sys.exit(App().run([]))
