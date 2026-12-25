#!/usr/bin/python3
"""The on-screen keyboard's end-to-end test, inside the desktop session on labwc's headless backend (osk.yml).

Started by osk/ci/session-test.sh once the session, Fcitx5, the GTK test field and the browser are up. Types a test
string in every layout into a GTK text field and into a browser field, and checks the exact Unicode that each field
received. Keys are pressed three ways: as the taskbar and tests do ("khoj-osk --cmd press:<key>"), with a pointer
(a virtual pointer clicking the keys' centres), and without clicks (dwell, and switch scanning through Fcitx5).
Also checks showing and hiding on focus, the exclusive zone (a maximized window shrinks, so the field is never
covered), the input method and language sync, the screen reader's view (AT-SPI) and takes the screenshots.

usage: run-tests.py <out dir> <layouts dir> <browser DevTools port>
Writes <out>/results.json, <out>/*.png, and prints PASS/FAIL lines. Exit 1 on any failure.
"""
import json
import os
import socket
import subprocess
import sys
import time
import unicodedata
import urllib.request

OUT, LAYOUTS, PORT = sys.argv[1], sys.argv[2], int(sys.argv[3])
SRC = os.environ.get("SRC", "/src")
RUNTIME = os.environ["XDG_RUNTIME_DIR"]
GTK_DIR = os.environ.get("OSK_GTK_DIR", "/tmp/osk-gtk")
SCREEN = (1366, 768)
results = []
failures = 0


def log(msg):
    print(msg, flush=True)


def record(name, ok, detail=""):
    global failures
    results.append({"name": name, "ok": ok, "detail": detail})
    if not ok:
        failures += 1
    log(f"{'PASS' if ok else 'FAIL'} {name}{': ' + detail if detail else ''}")


def cps(s):
    return " ".join(f"U+{ord(c):04X}" for c in s)


# ---------------------------------------------------------------- the keyboard's control socket
def osk(cmd, check=True):
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(10)
    s.connect(os.path.join(RUNTIME, "khoj-osk.sock"))
    s.sendall(cmd.encode() + b"\n")
    out = b""
    while True:
        b = s.recv(65536)
        if not b:
            break
        out += b
    s.close()
    reply = out.decode().strip()
    if check and reply.startswith("error"):
        log(f"  khoj-osk --cmd {cmd}: {reply}")
    return reply


def state():
    return json.loads(osk("state"))


def geometry():
    return json.loads(osk("geometry"))


def wait_for(what, pred, timeout=5.0, step=0.1):
    end = time.monotonic() + timeout
    while True:
        try:
            v = pred()
        except Exception as e:  # noqa: BLE001 (a field or the keyboard may be restarting)
            v = None
            last = e
        if v:
            return v
        if time.monotonic() > end:
            log(f"  timed out waiting for {what}")
            return v
        time.sleep(step)


def shot(name, delay=0.6):
    time.sleep(delay)
    path = os.path.join(OUT, f"{name}.png")
    r = subprocess.run(["grim", path], capture_output=True)
    log(f"shot {name}" if r.returncode == 0 else f"grim {name} failed: {r.stderr.decode().strip()}")


def shell(cmd):
    subprocess.run(["khoj-shell", "--cmd", cmd], capture_output=True, timeout=10)


def fcitx(*args):
    r = subprocess.run(["fcitx5-remote", *args], capture_output=True, text=True, timeout=10)
    return r.stdout.strip()


# ---------------------------------------------------------------- the fields
class GtkField:
    name = "gtk"

    def cmd(self, c):
        tmp = os.path.join(GTK_DIR, "cmd.tmp")
        with open(tmp, "w", encoding="utf-8") as f:
            f.write(c)
        os.replace(tmp, os.path.join(GTK_DIR, "cmd"))
        time.sleep(0.15)

    def info(self):
        with open(os.path.join(GTK_DIR, "value.json"), encoding="utf-8") as f:
            return json.load(f)

    def text(self):
        return self.info()["text"]

    def height(self):
        return self.info()["height"]

    def clear(self, purpose="free"):
        # Out of the field and back in: the keyboard starts a new word, as when a student taps another field.
        self.cmd(f"purpose:{purpose}")
        time.sleep(0.3)
        self.cmd("clear")
        wait_for("the GTK field to be empty and focused", lambda: self.info()["text"] == "" and self.info()["focus"])
        time.sleep(0.3)

    def unfocus(self):
        self.cmd("unfocus")

    def focus(self):
        self.cmd("focus")


class WebField:
    name = "browser"

    def __init__(self):
        import websocket  # python3-websocket
        self.ws = None
        for _ in range(100):
            try:
                with urllib.request.urlopen(f"http://127.0.0.1:{PORT}/json/list", timeout=2) as r:
                    pages = [p for p in json.load(r) if p.get("type") == "page"]
                if pages:
                    self.ws = websocket.create_connection(pages[0]["webSocketDebuggerUrl"], timeout=10,
                                                          suppress_origin=True)
                    break
            except OSError:
                pass
            time.sleep(0.3)
        if not self.ws:
            raise RuntimeError("no browser page")
        self.n = 0

    def eval(self, expr):
        self.n += 1
        self.ws.send(json.dumps({"id": self.n, "method": "Runtime.evaluate",
                                 "params": {"expression": expr, "returnByValue": True}}))
        while True:
            msg = json.loads(self.ws.recv())
            if msg.get("id") == self.n:
                return msg.get("result", {}).get("result", {}).get("value")

    def info(self):
        return self.eval("window.oskState()")

    def text(self):
        return self.info()["text"]

    def height(self):
        return self.info()["inner"]

    def clear(self, purpose="free"):
        t = {"free": "text", "email": "email", "url": "url", "number": "number", "password": "password"}[purpose]
        self.eval(f"window.oskClear('{t}')")
        wait_for("the browser field to be empty and focused", lambda: self.info()["text"] == "" and self.info()["focus"])
        time.sleep(0.4)

    def unfocus(self):
        self.eval("document.getElementById('t').blur(), true")

    def focus(self):
        self.eval("document.getElementById('t').focus(), true")


# ---------------------------------------------------------------- what to press (mirrors osk/src/kbd.c)
class Planner:
    def __init__(self, lid):
        with open(os.path.join(LAYOUTS, f"{lid}.json"), encoding="utf-8") as f:
            self.lay = json.load(f)
        c = self.lay.get("classes") or {}
        self.easy = bool(c)
        self.cons = set(c.get("consonant", ""))
        self.signs = set(c.get("sign", ""))
        self.nuktas = set(c.get("nukta", ""))
        self.halant = self.lay.get("halant")

    def keys(self, page, number_row):
        for p in self.lay["pages"]:
            if p["id"] == page:
                for row in p["rows"]:
                    if row.get("numrow") and not number_row:
                        continue
                    for k in row["keys"]:
                        if not k.get("gap") and not k.get("blank"):
                            yield k
                return

    def produced(self, k, st):
        a = k.get("a")
        if a == "join":
            return k.get("t")
        if a == "space":
            return " "
        if a:
            return None
        if k.get("nt") and st["native"] and self.lay.get("digits"):
            return k["nt"]
        if st["shift"] and k.get("s"):
            return k["s"]
        if self.easy and st["state"] == "cons" and k.get("m"):
            return k["m"]
        return k.get("t")

    def after(self, text, st):
        if not self.easy:
            st["state"] = "none"
            return
        last = text[-1]
        if last in self.cons:
            st["state"] = "cons"
        elif last in self.nuktas and st["state"] == "cons":
            pass
        elif text == self.halant and st["state"] == "cons":
            st["state"] = "join"
        else:
            st["state"] = "none"

    def plan(self, target, st):
        """Key ids to press for target, from the keyboard's state st {page, shift, state, native, number_row}."""
        presses = []
        rest = target
        while rest:
            best = None
            options = [(st["page"], False)]
            options.append((st["page"], True))
            other = "sym" if st["page"] == "main" else "main"
            options += [(other, False), (other, True)]
            for page, shifted in options:
                if shifted and st["shift"]:
                    continue
                trial = dict(st, shift=st["shift"] or (1 if shifted else 0))
                for k in self.keys(page, st["number_row"]):
                    t = self.produced(k, trial)
                    if t and rest.startswith(t) and (not best or len(t) > len(best[1])):
                        best = (k["id"], t, page, shifted)
                if best:
                    break
            if not best:
                raise ValueError(f"{self.lay['id']}: no key types {rest[0]!r} ({cps(rest[0])})")
            kid, t, page, shifted = best
            if page != st["page"]:
                presses.append("page:sym" if page == "sym" else "page:main")
                st["page"] = page
            if shifted:
                presses.append("shift")
                st["shift"] = 1
            presses.append(kid)
            if st["shift"] == 1:
                st["shift"] = 0
            self.after(t, st)
            rest = rest[len(t):]
        return presses


def kstate(s):
    return {"page": s["page"], "shift": s.get("shift", 0), "native": s.get("native_digits", False),
            "number_row": s.get("number_row", False),
            "state": {"sign": "cons", "join": "join"}.get(s.get("next", ""), "none")}


def show_layout(lid):
    osk(f"layout:{lid}")
    wait_for(f"layout {lid}", lambda: state()["layout"] == lid)
    if state()["page"] != "main":
        osk("press:page:main")


def type_via_socket(field, lid, text, label=None):
    label = label or f"{field.name}:{lid}"
    show_layout(lid)
    field.clear()
    if not state()["visible"]:
        osk("show")
    st = kstate(state())
    try:
        presses = Planner(lid).plan(text, st)
    except ValueError as e:
        record(label, False, str(e))
        return
    for p in presses:
        r = osk(f"press:{p}")
        if r.startswith("error"):
            record(label, False, f"press {p}: {r}")
            return
        time.sleep(0.03)
    got = wait_for(f"{text!r} in the {field.name} field", lambda: field.text() == text and field.text(), 4)
    got = field.text()
    ok = got == text
    record(label, ok, f"{text!r} in {len(presses)} presses" if ok else
           f"wanted {text!r} [{cps(text)}], got {got!r} [{cps(got)}]")


# ---------------------------------------------------------------- the pointer
class Pointer:
    def __init__(self):
        self.p = subprocess.Popen([sys.executable, "-I", os.path.join(SRC, "osk/tests/vpointer.py"), str(SCREEN[0]),
                                   str(SCREEN[1])], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
        assert self.p.stdout.readline().strip() == "ready"
        self.origin = None

    def send(self, line):
        self.p.stdin.write(line + "\n")
        self.p.stdin.flush()
        return self.p.stdout.readline().strip()

    def move(self, x, y):
        self.send(f"move {x} {y}")

    def click(self, x, y):
        self.send(f"click {x} {y}")

    def calibrate(self):
        """Where the keyboard's surface is on the screen: it is anchored left and right, so x is 0; walk up from the
        bottom edge until the keyboard reports the pointer, and subtract its own y."""
        geo = geometry()
        for y in range(SCREEN[1] - 2, SCREEN[1] - 2 - 160 - geo["height"], -6):
            self.move(SCREEN[0] // 2, y)
            time.sleep(0.05)
            p = state().get("pointer") or []
            if p:
                self.origin = (SCREEN[0] // 2 - p[0], y - p[1])
                return self.origin
        if state()["position"] == "top":
            pass
        for y in range(2, 160 + geo["height"], 6):
            self.move(SCREEN[0] // 2, y)
            time.sleep(0.05)
            p = state().get("pointer") or []
            if p:
                self.origin = (SCREEN[0] // 2 - p[0], y - p[1])
                return self.origin
        return None

    def centre(self, kid):
        for k in geometry()["keys"]:
            if k["id"] == kid:
                return self.origin[0] + k["x"] + k["w"] / 2, self.origin[1] + k["y"] + k["h"] / 2
        return None

    def away(self):
        self.move(SCREEN[0] // 2, 80)


def type_via_pointer(ptr, field, lid, text):
    label = f"pointer:{field.name}:{lid}"
    show_layout(lid)
    field.clear()
    if not ptr.calibrate():
        record(label, False, "the keyboard never saw the pointer (no virtual pointer in the compositor?)")
        return
    st = kstate(state())
    presses = Planner(lid).plan(text, st)
    for p in presses:
        c = ptr.centre(p)
        if not c:
            record(label, False, f"no key {p} on screen")
            return
        ptr.click(*c)
        time.sleep(0.12)
    ptr.away()
    wait_for("the text", lambda: field.text() == text, 4)
    got = field.text()
    record(label, got == text, f"{text!r} with {len(presses)} taps at {ptr.origin}" if got == text else
           f"wanted {text!r} [{cps(text)}], got {got!r} [{cps(got)}]")


# ---------------------------------------------------------------- the screen reader's view
def atspi_check(lid, expect):
    """The keyboard's keys as a screen reader sees them: buttons with the letter as name and a description."""
    try:
        import gi
        gi.require_version("Atspi", "2.0")
        from gi.repository import Atspi
    except (ImportError, ValueError) as e:
        record(f"atspi:{lid}", False, f"no AT-SPI bindings: {e}")
        return
    show_layout(lid)
    time.sleep(0.8)
    desk = Atspi.get_desktop(0)
    app = None
    names = []
    for i in range(desk.get_child_count()):
        a = desk.get_child_at_index(i)
        if a is None:
            continue
        names.append(a.get_name())
        if "osk" in (a.get_name() or "").lower():
            app = a
    if not app:
        record(f"atspi:{lid}", False, f"khoj-osk is not on the accessibility bus (apps: {names})")
        return
    found = {}

    def walk(o, depth=0):
        if depth > 40 or o is None:
            return
        try:
            role = o.get_role_name()
            if role in ("push button", "button", "toggle button"):
                found.setdefault(o.get_name(), o.get_description())
            for i in range(o.get_child_count()):
                walk(o.get_child_at_index(i), depth + 1)
        except Exception:  # noqa: BLE001 (objects come and go while the keyboard redraws)
            pass

    walk(app)
    missing = [n for n in expect if n not in found]
    ok = not missing
    sample = {k: found[k] for k in list(expect)[:4] if k in found}
    record(f"atspi:{lid}", ok, f"{len(found)} buttons; {json.dumps(sample, ensure_ascii=False)}" if ok else
           f"missing {missing}; have {list(found)[:30]}")


# ---------------------------------------------------------------- the cases
EASY = {
    "en": "Hello Khoj 2026",
    "hi-easy": "नमस्ते भारत",
    "mr-easy": "मराठी शाळा",
    "bn-easy": "আমার সোনার বাংলা",
    "ta-easy": "வணக்கம் தமிழ்",
    "te-easy": "తెలుగు భాష",
    "gu-easy": "ગુજરાતી ભાષા",
    "kn-easy": "ಕನ್ನಡ ನಾಡು",
}
INSCRIPT = {
    "hi-inscript": "भारत",
    "mr-inscript": "मराठी शाळा",
    "bn-inscript": "ভারত",
    "ta-inscript": "தமிழ்",
    "te-inscript": "భారత",
    "gu-inscript": "ભારત",
    "kn-inscript": "ಭಾರತ",
}


def nfc_check():
    for t in list(EASY.values()) + list(INSCRIPT.values()):
        assert unicodedata.normalize("NFC", t) == t, t


def field_suite(field):
    for lid, text in list(EASY.items()) + list(INSCRIPT.items()):
        type_via_socket(field, lid, text)
    # Deleting: one press removes one character (the vowel sign, then the letter).
    show_layout("hi-easy")
    field.clear()
    for p in Planner("hi-easy").plan("किताब", kstate(state())):
        osk(f"press:{p}")
        time.sleep(0.03)
    wait_for("किताब", lambda: field.text() == "किताब", 3)
    osk("press:backspace")
    wait_for("किता", lambda: field.text() == "किता", 3)
    osk("press:backspace")
    got = wait_for("कित", lambda: field.text() == "कित" and field.text(), 3) or field.text()
    record(f"{field.name}:backspace", got == "कित", f"किताब, two deletes: {got!r} [{cps(got)}]")
    # Indian digits from the numbers page.
    osk("set:native_digits=true")
    type_via_socket(field, "hi-easy", "कक्षा १२", f"{field.name}:hi-easy:digits")
    osk("set:native_digits=false")
    # Enter reaches the field as a key (a GTK entry keeps its text; the page sees no new character).
    type_via_socket(field, "en", "ok", f"{field.name}:en:before-enter")
    osk("press:enter")
    time.sleep(0.5)
    record(f"{field.name}:enter", field.text() == "ok", f"text after Enter {field.text()!r}")


def field_in_view(field):
    """Is the whole field inside the visible part of its window (after any scrolling)?"""
    i = field.info()
    if field.name == "gtk":
        top, bottom, view = i["field_top"], i["field_bottom"], i["height"]
    else:
        top, bottom, view = i["top"], i["bottom"], i["inner"]
    return 0 <= top and 0 < bottom <= view, f"field {top:.0f} to {bottom:.0f} in a {view} px view"


def set_screen(w, h):
    out = subprocess.run(["wlr-randr"], capture_output=True, text=True).stdout.split()
    if out:
        subprocess.run(["wlr-randr", "--output", out[0], "--custom-mode", f"{w}x{h}"], capture_output=True)
        time.sleep(1.5)


def small_screen_suite(field):
    """1024x600 keeps 48 px keys, so the keyboard takes more than half the screen: the window shrinks above it,
    and the focused field must still be in view (the app scrolls to it), for the tallest layout too."""
    set_screen(1024, 600)
    osk("set:auto_show=touch")
    for lid in ("hi-easy", "kn-easy"):
        osk("hide")
        field.unfocus()
        time.sleep(0.6)
        show_layout(lid)
        osk("hide")
        time.sleep(0.4)
        field.focus()
        wait_for("the keyboard to open on focus", lambda: state()["visible"], 4)
        time.sleep(1.2)
        ok, desc = field_in_view(field)
        st = state()
        record(f"{field.name}:small-field-visible:{lid}", ok and st["visible"],
               f"1024x600, keyboard {st['height']} px; {desc}")
        shot(f"osk-{field.name}-small-{lid}", 0.2)
    osk("hide")
    set_screen(1366, 768)


def show_hide_suite(field):
    osk("set:auto_show=touch")
    osk("hide")
    field.unfocus()
    time.sleep(0.8)
    h_hidden = field.height()
    field.focus()
    s = wait_for("the keyboard to open on focus", lambda: state()["visible"] and state(), 4)
    record(f"{field.name}:auto-show", bool(s) and s["shown_by"] == "focus",
           f"visible={state()['visible']} shown_by={state()['shown_by']} focused={state()['focused']}")
    time.sleep(1.0)
    h_shown = field.height()
    kb = state()["height"]
    # labwc gives maximized windows only the space outside exclusive zones: the window shrinks by the keyboard.
    record(f"{field.name}:exclusive-zone", h_hidden - h_shown >= kb - 4,
           f"window {h_hidden} px high without the keyboard, {h_shown} px with it (keyboard {kb} px)")
    ok, desc = field_in_view(field)
    record(f"{field.name}:field-visible", ok, desc)
    field.unfocus()
    hidden = wait_for("the keyboard to close after focus leaves", lambda: not state()["visible"], 3)
    record(f"{field.name}:auto-hide", bool(hidden), f"visible={state()['visible']}")
    # Opened by the student, it stays when focus leaves.
    field.focus()
    wait_for("open on focus", lambda: state()["visible"], 3)
    osk("show")
    field.unfocus()
    time.sleep(1.2)
    record(f"{field.name}:manual-stays", state()["visible"], f"visible={state()['visible']} after focus left")
    osk("set:auto_show=never")
    osk("hide")
    field.focus()
    time.sleep(1.2)
    record(f"{field.name}:never", not state()["visible"], f"auto_show=never: visible={state()['visible']}")
    osk("toggle")
    record(f"{field.name}:toggle", wait_for("toggle", lambda: state()["visible"], 2), "the taskbar button opens it")
    osk("set:auto_show=touch")


def purpose_suite(field):
    show_layout("hi-easy")
    field.clear("password")
    s = wait_for("password flag", lambda: state()["flags"] & 2 and state(), 3)
    record(f"{field.name}:password", bool(s), f"flags={state()['flags']}")
    field.clear("email")
    s = wait_for("English for an email address", lambda: state()["layout"] == "en" and state(), 3)
    record(f"{field.name}:email-english", bool(s), f"layout {state()['layout']} in an email field, flags={state()['flags']}")
    field.clear("free")
    s = wait_for("back to Hindi", lambda: state()["layout"] == "hi-easy" and state(), 3)
    record(f"{field.name}:email-restore", bool(s), f"layout {state()['layout']} after leaving it")


def im_suite(field):
    field.clear()
    show_layout("hi-inscript")
    time.sleep(0.5)
    im = fcitx("-n")
    record("im:layout-to-fcitx", im == "keyboard-in", f"hi-inscript chose {im!r}")
    show_layout("en")
    time.sleep(0.5)
    record("im:english", fcitx("-n") == "keyboard-us", f"en chose {fcitx('-n')!r}")
    fcitx("-s", "keyboard-in-tam")
    s = wait_for("ta-inscript after Fcitx5 switched", lambda: state()["layout"] == "ta-inscript" and state(), 3)
    record("im:fcitx-to-layout", bool(s), f"Fcitx5 keyboard-in-tam -> layout {state()['layout']}")
    fcitx("-s", "keyboard-us")
    wait_for("en", lambda: state()["layout"] == "en", 3)
    # The shell's language: the strings and the keyboard follow.
    # The shell's language: the strings follow, and a student typing English keeps English (the shell only makes
    # Hindi the Ctrl+Space language; khoj-osk never switches the method itself).
    shell("lang:hi")
    s = wait_for("Hindi from the shell", lambda: state()["ui_lang"] == "hi" and state(), 4)
    time.sleep(1)
    record("lang:shell-hi", bool(s) and fcitx("-n") == "keyboard-us",
           f"ui_lang {state()['ui_lang']}, method {fcitx('-n')!r}, layout {state()['layout']}")
    shell("typing:native")
    s = wait_for("hi layout after typing:native", lambda: state()["layout"].startswith("hi-") and state(), 4)
    record("lang:typing-native", bool(s), f"method {fcitx('-n')!r}, layout {state()['layout']}")
    shot("osk-ui-hi-light", 0.8)
    shell("lang:en")
    wait_for("English from the shell", lambda: state()["ui_lang"] == "en", 4)


def dwell_suite(ptr, field):
    show_layout("hi-easy")
    field.clear()
    if not ptr.calibrate():
        record("dwell", False, "no pointer")
        return
    ptr.away()
    osk("set:mode=dwell")
    osk("set:dwell_ms=700")
    time.sleep(0.4)
    c = ptr.centre("क")
    ptr.move(*c)
    shot("osk-dwell-light", 0.35)
    time.sleep(1.8)  # well past the resting time: one press, not two
    got = field.text()
    record("dwell:one-press", got == "क", f"rested 2 s on क: {got!r}")
    ptr.move(c[0] + 4, c[1] + 2)  # a small tremor inside the key does not press again
    time.sleep(1.2)
    ptr.away()
    time.sleep(0.3)
    ptr.move(*(ptr.centre("आ") or c))  # the vowel shelf now shows signs: का on the आ key
    time.sleep(1.4)
    ptr.away()
    got = field.text()
    record("dwell:sign", got == "का", f"then rested on आ (shows का): {got!r} [{cps(got)}]")
    osk("set:mode=touch")


def scan_suite(field):
    show_layout("hi-easy")
    field.clear()
    osk("set:scan=two")
    osk("set:mode=scan")
    time.sleep(0.6)
    target = next(k for k in geometry()["keys"] if k["id"] == "न")
    for _ in range(target["g"]):
        osk("next")
    shot("osk-scan-rows-light", 0.3)
    osk("select")
    for _ in range(target["i"]):
        osk("next")
    shot("osk-scan-key-light", 0.3)
    osk("select")
    got = wait_for("न from two switches", lambda: field.text() == "न" and field.text(), 3) or field.text()
    record("scan:commands", got == "न", f"next x{target['g']}, select, next x{target['i']}, select: {got!r}")
    # The switches are real keys (space moves, Enter chooses), taken by Fcitx5 from the field while scanning.
    field.clear()
    osk("set:mode=touch")
    osk("set:mode=scan")
    time.sleep(0.6)
    vk = os.path.join(SRC, "lang/tests/vkbd.py")
    target = next(k for k in geometry()["keys"] if k["id"] == "म")
    codes = ["57"] * target["g"] + ["28"] + ["57"] * target["i"] + ["28"]
    subprocess.run([sys.executable, "-I", vk, *codes], timeout=60)
    got = wait_for("म from switch keys", lambda: field.text() == "म" and field.text(), 4) or field.text()
    record("scan:switch-keys", got == "म", f"space x{target['g']}, Enter, space x{target['i']}, Enter: {got!r} "
           "(no space or newline reached the field)")
    osk("set:mode=touch")


def screenshots(field, theme):
    shell(f"theme:{theme}")
    osk("set:theme=auto")
    s = wait_for(f"the keyboard to follow the desktop to {theme}", lambda: state()["theme"] == theme and state(), 4)
    record(f"theme:auto-{theme}", bool(s), f"desktop {theme}, keyboard {state()['theme']}")
    field.clear()
    osk("show")
    for lid in list(EASY) + list(INSCRIPT):
        show_layout(lid)
        shot(f"osk-{lid}-{theme}")
    # The easy layout's states: after a consonant (signs on the vowel shelf), after the join key (conjuncts).
    show_layout("hi-easy")
    field.clear()
    osk("press:क")
    shot(f"osk-hi-easy-sign-{theme}")
    osk("press:join")
    shot(f"osk-hi-easy-join-{theme}")
    osk("press:page:sym")
    shot(f"osk-hi-easy-symbols-{theme}")
    osk("press:page:main")
    show_layout("en")
    osk("press:shift")
    shot(f"osk-en-shift-{theme}")
    osk("press:shift")
    shot(f"osk-en-capslock-{theme}")
    osk("press:shift")
    osk("press:page:sym")
    shot(f"osk-en-symbols-{theme}")
    osk("press:page:main")
    show_layout("hi-easy")
    osk("picker")
    shot(f"osk-picker-{theme}")
    osk("settings")
    shot(f"osk-settings-{theme}")
    osk("press:@done")
    osk("set:number_row=true")
    shot(f"osk-hi-easy-numrow-{theme}")
    osk("set:number_row=false")
    osk("set:key_size=80")
    shot(f"osk-hi-easy-large-{theme}")
    if theme == "light":
        # The biggest keys still leave the field in view: the keyboard stays within 55% of the screen.
        time.sleep(0.4)
        st = state()
        ok, desc = field_in_view(field)
        record("gtk:large-field-visible", ok and st["height"] <= 768 * 0.56, f"keyboard {st['height']} px; {desc}")
    osk("set:key_size=56")
    osk("set:position=top")
    shot(f"osk-hi-easy-top-{theme}")
    osk("set:position=bottom")


UI_LANGS = ["en", "hi", "mr", "bn", "ta", "te", "gu", "kn"]


def hint_suite(field, size):
    """The hint after a consonant ("Add a vowel sign, or press Join ...") in every UI language: shown whole."""
    w, h = size
    out = subprocess.run(["wlr-randr"], capture_output=True, text=True).stdout.split()
    if out:
        subprocess.run(["wlr-randr", "--output", out[0], "--custom-mode", f"{w}x{h}"], capture_output=True)
        time.sleep(1.5)
    show_layout("hi-easy")
    osk("show")
    time.sleep(0.8)
    keys = geometry()["keys"]
    right = max(k["x"] + k["w"] for k in keys)
    record(f"fit:{w}", right <= w and state()["width"] <= w,
           f"keyboard {state()['width']} px wide, rightmost key ends at {right} on a {w} px screen")
    # Settings and the language picker fit too.
    for page in ("settings", "picker"):
        osk(page)
        time.sleep(0.8)
        right = max(k["x"] + k["w"] for k in geometry()["keys"])
        g = geometry()
        record(f"fit:{page}:{w}", right <= w and g["width"] <= w and 200 <= g["height"] <= 0.56 * h,
               f"{page}: {g['width']}x{g['height']} px, rightmost control ends at {right} on a {w}x{h} screen")
        shot(f"osk-{page}-{w}", 0.2)
        osk("press:@done")
        time.sleep(0.3)
    for code in UI_LANGS:
        osk(f"lang:{code}")
        lid = "hi-easy" if code == "en" else f"{code}-easy"
        show_layout(lid)
        field.clear()
        osk("show")
        first = next(k["id"] for k in geometry()["keys"]
                     if k["id"] not in ("@lang", "@move", "@settings", "@hide") and
                     k["id"] in Planner(lid).cons)
        osk(f"press:{first}")
        time.sleep(0.5)
        st = state()
        record(f"hint:{code}:{w}", bool(st["hint"]) and not st["hint_cut"],
               f"{st['hint']!r} ({len(st['hint'])} chars){' CUT' if st['hint_cut'] else ''}")
        shot(f"osk-hint-{code}-{w}", 0.2)
    osk("lang:en")
    if out:
        subprocess.run(["wlr-randr", "--output", out[0], "--custom-mode", "1366x768"], capture_output=True)
        time.sleep(1.5)


def main():
    os.makedirs(OUT, exist_ok=True)
    nfc_check()
    s = wait_for("khoj-osk to see Fcitx5", lambda: state()["backend"] == "fcitx5" and state(), 15)
    record("backend:fcitx5", bool(s), f"backend {state()['backend']}, im {state()['im']!r}")
    gtk = GtkField()
    wait_for("the GTK field", lambda: gtk.info()["focus"], 15)
    shell("theme:light")
    osk("set:theme=auto")

    show_hide_suite(gtk)
    small_screen_suite(gtk)
    osk("show")
    field_suite(gtk)
    purpose_suite(gtk)
    im_suite(gtk)
    atspi_check("hi-easy", ["क", "न", "अ", "Delete"])
    atspi_check("en", ["q", "a", "Delete", "Shift"])
    ptr = None
    try:
        ptr = Pointer()
    except Exception as e:  # noqa: BLE001
        record("pointer", False, f"no virtual pointer: {e}")
    if ptr:
        osk("show")
        type_via_pointer(ptr, gtk, "hi-easy", "नमस्ते")
        type_via_pointer(ptr, gtk, "ta-easy", "தமிழ்")
        type_via_pointer(ptr, gtk, "en", "Khoj")
        dwell_suite(ptr, gtk)
    scan_suite(gtk)
    osk("set:mode=touch")
    shell("theme:light")
    for theme in ("light", "dark"):
        screenshots(gtk, theme)
    osk("set:theme=contrast")
    for lid in ("hi-easy", "en", "ta-inscript"):
        show_layout(lid)
        shot(f"osk-{lid}-contrast")
    osk("set:theme=auto")
    shell("theme:light")
    hint_suite(gtk, (1366, 768))
    hint_suite(gtk, (1024, 600))
    gtk.cmd("quit")
    time.sleep(1)

    # The browser: the same strings into a web page's field (text-input-v3 in Chromium).
    subprocess.Popen(["/usr/local/bin/khoj-test-browser", f"--remote-debugging-port={PORT}", "--remote-allow-origins=*",
                      "--start-maximized", "--app=http://127.0.0.1:8740/field.html"],
                     stdout=open(os.path.join(OUT, "browser.log"), "w"), stderr=subprocess.STDOUT)
    try:
        web = WebField()
    except Exception as e:  # noqa: BLE001
        record("browser", False, str(e))
        web = None
    if web:
        wait_for("the browser field", lambda: web.info()["focus"], 20)
        record("browser:keep-in-view-loaded", web.eval("document.documentElement.dataset.khojKeepInView === '1'"),
               "apps/reader-mode/extension/keep-in-view.js runs on the page")
        show_hide_suite(web)
        small_screen_suite(web)
        osk("show")
        field_suite(web)
        purpose_suite(web)
        if ptr:
            type_via_pointer(ptr, web, "bn-easy", "বাংলা")
        type_via_socket(web, "hi-easy", "नमस्ते", label="browser:shot-text")
        shot("osk-browser-light", 1.0)
        shell("theme:dark")
        osk("set:theme=auto")
        time.sleep(1)
        shot("osk-browser-dark", 1.0)
        shell("theme:light")

    with open(os.path.join(OUT, "results.json"), "w", encoding="utf-8") as f:
        json.dump(results, f, ensure_ascii=False, indent=1)
    log(f"osk: {len(results) - failures} passed, {failures} failed")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
