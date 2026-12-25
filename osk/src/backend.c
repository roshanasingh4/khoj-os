/* How keys reach the focused field.
 *
 * 1. With Fcitx5, the session's input method (lang/), everything goes through its khojosk module (osk/fcitx5/) over
 *    the session D-Bus. Commit(text) puts text into the focused field exactly as Fcitx5's own Hindi typing does, so
 *    GTK apps and the browser get it over text-input-v3, whatever input method is on. Key(name): BackSpace deletes one
 *    character before the cursor through the surrounding text; other keys (and BackSpace in fields without
 *    surrounding text) go out through Fcitx5's own virtual keyboard. One connection keeps them in order.
 * 2. Without Fcitx5, or when it has no focused field, a Wayland virtual keyboard (zwp_virtual_keyboard_v1) of our own
 *    types, as a physical keyboard would. Its keymap has the usual keycodes for Enter, Tab, the arrows and BackSpace,
 *    and 55 spare keycodes that are given whatever characters a piece of text needs (the keymap is uploaded again
 *    first, as wtype does).
 */
#define _GNU_SOURCE   /* memfd_create */
#include "osk.h"
#include <gdk/wayland/gdkwayland.h>
#include <string.h>
#include <sys/mman.h>
#include <unistd.h>
#include "virtual-keyboard-unstable-v1-client-protocol.h"

/* ---------------------------------------------------------------- D-Bus: khojosk in Fcitx5 */
#define OSK_NAME "in.khoj.Osk"
#define OSK_PATH "/in/khoj/Osk"
#define OSK_IFACE "in.khoj.Osk1"

static GDBusConnection *bus;
static char *owner;
static guint sub_id;
static char *im;
static char *grab;

static void vk_type(const char *text);
static void vk_key(const char *name);

gboolean backend_ime(void) { return owner != NULL; }
const char *backend_im(void) { return im ? im : ""; }

static void on_signal(GDBusConnection *c, const char *sender, const char *path, const char *iface, const char *sig,
                      GVariant *params, gpointer d) {
  (void)c; (void)sender; (void)path; (void)iface; (void)d;
  if (!strcmp(sig, "FocusChanged")) {
    guint32 f;
    g_variant_get(params, "(u)", &f);
    kbd_focus(f);
  } else if (!strcmp(sig, "InputMethodChanged")) {
    const char *n;
    g_variant_get(params, "(&s)", &n);
    g_free(im);
    im = g_strdup(n);
    kbd_input_method(n);
  } else if (!strcmp(sig, "SwitchPressed")) {
    const char *k;
    g_variant_get(params, "(&s)", &k);
    access_switch(k);
  }
}

static void call(const char *method, GVariant *args, GAsyncReadyCallback cb, gpointer data) {
  if (!owner) {
    if (args) g_variant_unref(g_variant_ref_sink(args));
    return;
  }
  g_dbus_connection_call(bus, owner, OSK_PATH, OSK_IFACE, method, args, NULL, G_DBUS_CALL_FLAGS_NO_AUTO_START, 3000,
                         NULL, cb, data);
}

static void got_im(GObject *src, GAsyncResult *res, gpointer d) {
  (void)d;
  GVariant *v = g_dbus_connection_call_finish(G_DBUS_CONNECTION(src), res, NULL);
  if (!v) return;
  const char *n;
  g_variant_get(v, "(&s)", &n);
  g_free(im);
  im = g_strdup(n);
  g_variant_unref(v);
}

static void got_focus(GObject *src, GAsyncResult *res, gpointer d) {
  (void)d;
  GVariant *v = g_dbus_connection_call_finish(G_DBUS_CONNECTION(src), res, NULL);
  if (!v) return;
  guint32 f;
  g_variant_get(v, "(u)", &f);
  g_variant_unref(v);
  if (f) kbd_focus(f);
}

static void appeared(GDBusConnection *c, const char *name, const char *own, gpointer d) {
  (void)name; (void)d;
  bus = c;
  g_free(owner);
  owner = g_strdup(own);
  if (sub_id) g_dbus_connection_signal_unsubscribe(bus, sub_id);
  sub_id = g_dbus_connection_signal_subscribe(bus, own, OSK_IFACE, NULL, OSK_PATH, NULL, G_DBUS_SIGNAL_FLAGS_NONE,
                                              on_signal, NULL, NULL);
  g_message("backend: Fcitx5 (khojosk) at %s", own);
  call("CurrentInputMethod", NULL, got_im, NULL);
  call("Focus", NULL, got_focus, NULL);
  backend_grab_switches(grab);
}

static void vanished(GDBusConnection *c, const char *name, gpointer d) {
  (void)c; (void)name; (void)d;
  if (owner) g_message("backend: Fcitx5 went away; typing through the virtual keyboard");
  g_clear_pointer(&owner, g_free);
}

typedef struct { char *text; gboolean key; } Pending;

static void committed(GObject *src, GAsyncResult *res, gpointer d) {
  Pending *p = d;
  GError *err = NULL;
  GVariant *v = g_dbus_connection_call_finish(G_DBUS_CONNECTION(src), res, &err);
  gboolean ok = FALSE;
  if (v) {
    g_variant_get(v, "(b)", &ok);
    g_variant_unref(v);
  } else {
    g_warning("backend: %s", err->message);
    g_error_free(err);
  }
  /* No focused field Fcitx5 knows (an app without text-input), or a key it leaves to us. */
  if (!ok) { if (p->key) vk_key(p->text); else vk_type(p->text); }
  g_free(p->text);
  g_free(p);
}

void backend_commit(const char *text) {
  if (!text || !*text) return;
  if (!owner) { vk_type(text); return; }
  Pending *p = g_new0(Pending, 1);
  p->text = g_strdup(text);
  call("Commit", g_variant_new("(s)", text), committed, p);
}

void backend_key(const char *name) {
  /* Through Fcitx5 too, so keys and text arrive in the order they were pressed (one connection). */
  if (owner) {
    Pending *p = g_new0(Pending, 1);
    p->text = g_strdup(name);
    p->key = TRUE;
    call("Key", g_variant_new("(s)", name), committed, p);
    return;
  }
  vk_key(name);
}

/* The student picked a layout on the keyboard. The shell owns which method is on (docs/contracts.md, "Typing follows
 * the language"), so ask it: `typing:<method>` also saves the style (by sound or InScript) for the next language
 * change. Without khoj-shell, tell Fcitx5 directly. */
void backend_set_im(const char *name) {
  if (!name) return;
  g_autofree char *shell = g_find_program_in_path("khoj-shell");
  if (shell) {
    g_autofree char *cmd = g_strdup_printf("typing:%s", strcmp(name, "keyboard-us") ? name : "english");
    const char *argv[] = { shell, "--cmd", cmd, NULL };
    GError *e = NULL;
    if (g_spawn_async(NULL, (char **)argv, NULL, G_SPAWN_STDOUT_TO_DEV_NULL | G_SPAWN_STDERR_TO_DEV_NULL, NULL, NULL,
                      NULL, &e))
      return;
    g_warning("backend: khoj-shell %s: %s", cmd, e->message);
    g_error_free(e);
  }
  if (owner) call("SetInputMethod", g_variant_new("(s)", name), NULL, NULL);
}

void backend_grab_switches(const char *csv) {
  if (csv != grab) {
    g_free(grab);
    grab = g_strdup(csv);
  }
  if (!owner) return;
  GVariantBuilder b;
  g_variant_builder_init(&b, G_VARIANT_TYPE("as"));
  g_auto(GStrv) keys = g_strsplit(grab ? grab : "", ",", -1);
  for (int i = 0; keys[i]; i++)
    if (*g_strstrip(keys[i])) g_variant_builder_add(&b, "s", keys[i]);
  call("GrabSwitchKeys", g_variant_new("(as)", &b), NULL, NULL);
}

/* ---------------------------------------------------------------- the virtual keyboard */
static struct wl_display *wd;
static struct wl_seat *seat;
static struct zwp_virtual_keyboard_manager_v1 *vkm;
static struct zwp_virtual_keyboard_v1 *vk;

typedef struct { const char *name, *xkb; guint code; } Special;
static const Special specials[] = {
  { "BackSpace", "BKSP", 22 }, { "Tab", "TAB", 23 }, { "Return", "RTRN", 36 }, { "space", "SPCE", 65 },
  { "Home", "HOME", 110 }, { "Up", "UP", 111 }, { "Left", "LEFT", 113 }, { "Right", "RGHT", 114 },
  { "End", "END", 115 }, { "Down", "DOWN", 116 }, { "Delete", "DELE", 119 }, { NULL, NULL, 0 },
};
#define SLOT0 200
#define NSLOTS 55
static gunichar slots[NSLOTS];
static int nslots = -1;   /* -1: no keymap sent yet */

static void upload_keymap(void) {
  GString *k = g_string_new("xkb_keymap {\nxkb_keycodes \"khoj-osk\" {\n minimum = 8;\n maximum = 255;\n");
  for (const Special *s = specials; s->name; s++) g_string_append_printf(k, " <%s> = %u;\n", s->xkb, s->code);
  for (int i = 0; i < nslots; i++) g_string_append_printf(k, " <T%d> = %d;\n", i, SLOT0 + i);
  g_string_append(k, "};\nxkb_types \"khoj-osk\" { include \"complete\" };\n"
                     "xkb_compatibility \"khoj-osk\" { include \"complete\" };\nxkb_symbols \"khoj-osk\" {\n");
  for (const Special *s = specials; s->name; s++) g_string_append_printf(k, " key <%s> { [ %s ] };\n", s->xkb, s->name);
  for (int i = 0; i < nslots; i++) g_string_append_printf(k, " key <T%d> { [ U%04X ] };\n", i, slots[i]);
  g_string_append(k, "};\n};\n");
  gsize size = k->len + 1;
  int fd = memfd_create("khoj-osk-keymap", MFD_CLOEXEC);
  if (fd >= 0 && write(fd, k->str, size) == (ssize_t)size) {
    zwp_virtual_keyboard_v1_keymap(vk, WL_KEYBOARD_KEYMAP_FORMAT_XKB_V1, fd, (uint32_t)size);
    zwp_virtual_keyboard_v1_modifiers(vk, 0, 0, 0, 0);
  }
  if (fd >= 0) close(fd);
  g_string_free(k, TRUE);
}

static void tap(guint code) {
  guint32 t = (guint32)(g_get_monotonic_time() / 1000);
  zwp_virtual_keyboard_v1_key(vk, t, code - 8, WL_KEYBOARD_KEY_STATE_PRESSED);
  zwp_virtual_keyboard_v1_key(vk, t + 1, code - 8, WL_KEYBOARD_KEY_STATE_RELEASED);
}

static gboolean vk_ready(void) {
  if (!vk) return FALSE;
  if (nslots < 0) { nslots = 0; upload_keymap(); }
  return TRUE;
}

static void vk_key(const char *name) {
  if (!vk_ready()) { g_warning("backend: no virtual keyboard for %s", name); return; }
  for (const Special *s = specials; s->name; s++)
    if (!strcmp(s->name, name)) { tap(s->code); wl_display_flush(wd); return; }
}

static int slot_of(gunichar c) {
  for (int i = 0; i < nslots; i++) if (slots[i] == c) return i;
  return -1;
}

static void vk_type(const char *text) {
  if (!vk_ready()) { g_warning("backend: nothing can type (no Fcitx5, no virtual keyboard)"); return; }
  for (const char *p = text; *p;) {
    /* Give the next characters keycodes, at most NSLOTS different ones per keymap. */
    gboolean missing = FALSE;
    for (const char *q = p; *q; q = g_utf8_next_char(q))
      if (g_utf8_get_char(q) != ' ' && slot_of(g_utf8_get_char(q)) < 0) { missing = TRUE; break; }
    if (missing) {
      nslots = 0;
      for (const char *q = p; *q && nslots < NSLOTS; q = g_utf8_next_char(q)) {
        gunichar c = g_utf8_get_char(q);
        if (c != ' ' && slot_of(c) < 0) slots[nslots++] = c;
      }
      upload_keymap();
    }
    while (*p) {
      gunichar c = g_utf8_get_char(p);
      if (c == ' ') tap(65);
      else if (slot_of(c) >= 0) tap(SLOT0 + slot_of(c));
      else break;   /* the next keymap */
      p = g_utf8_next_char(p);
    }
  }
  wl_display_flush(wd);
}

static void reg_global(void *d, struct wl_registry *r, uint32_t name, const char *iface, uint32_t version) {
  (void)d; (void)version;
  if (!strcmp(iface, zwp_virtual_keyboard_manager_v1_interface.name) && !vkm)
    vkm = wl_registry_bind(r, name, &zwp_virtual_keyboard_manager_v1_interface, 1);
}
static void reg_remove(void *d, struct wl_registry *r, uint32_t name) { (void)d; (void)r; (void)name; }
static const struct wl_registry_listener reg_listener = { .global = reg_global, .global_remove = reg_remove };

void backend_init(void) {
  GdkDisplay *gd = gdk_display_get_default();
  if (GDK_IS_WAYLAND_DISPLAY(gd)) {
    wd = gdk_wayland_display_get_wl_display(gd);
    seat = gdk_wayland_seat_get_wl_seat(gdk_display_get_default_seat(gd));
    struct wl_registry *reg = wl_display_get_registry(wd);
    wl_registry_add_listener(reg, &reg_listener, NULL);
    wl_display_roundtrip(wd);
    if (vkm && seat) {
      vk = zwp_virtual_keyboard_manager_v1_create_virtual_keyboard(vkm, seat);
      vk_ready();
      wl_display_flush(wd);
    } else {
      g_warning("backend: the compositor has no zwp_virtual_keyboard_manager_v1; Enter and the arrows need Fcitx5");
    }
  }
  g_bus_watch_name(G_BUS_TYPE_SESSION, OSK_NAME, G_BUS_NAME_WATCHER_FLAGS_NONE, appeared, vanished, NULL, NULL);
}
