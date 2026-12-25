/* The session's light or dark choice for the apps' windows: a minimal org.freedesktop.portal.Settings on the session
 * bus with one key, org.freedesktop.appearance color-scheme (1 dark, 2 light). Chromium reads it at start and
 * follows its SettingChanged signal, so every open page's prefers-color-scheme (and with it the Khoj pages'
 * tokens) changes with the shell's theme, live. When xdg-desktop-portal is installed (the desktop's packages.txt, for
 * the browser's screen sharing through xdg-desktop-portal-wlr), the shell is its Settings backend instead
 * (org.freedesktop.impl.portal.Settings on org.freedesktop.impl.portal.desktop.khoj; session/khoj-portals.conf).
 *
 * GTK 4 apps (core-apps/: Files, Notes, Khoj Settings, ...) read *all* their desktop settings from this portal once it
 * answers, and none from GSettings. So it also hands out GNOME's desktop schemas as they are in GSettings (icon theme
 * Khoj, Noto fonts, text size, animations, ...), with SettingChanged when one changes, and appearance "contrast". */
#include "shell.h"
#include <string.h>

#define IFACE "org.freedesktop.portal.Settings"
#define IMPL_IFACE "org.freedesktop.impl.portal.Settings"
#define IMPL_NAME "org.freedesktop.impl.portal.desktop.khoj"
#define PORTAL_BIN "/usr/libexec/xdg-desktop-portal"
#define PATH "/org/freedesktop/portal/desktop"
#define NS "org.freedesktop.appearance"

static GDBusConnection *conn;
static guint owner;
static gboolean last_dark, last_contrast;
/* With xdg-desktop-portal installed (screen sharing for the browser: xdg-desktop-portal-wlr), the shell is its
 * Settings backend (IMPL_IFACE on IMPL_NAME, chosen by khoj-portals.conf); without it, the Settings portal itself. */
static const char *iface = IFACE;

/* The schemas GTK 4 reads through the portal (gdk/wayland: org.gnome.desktop.*), when they are installed. */
static const char *const SCHEMAS[] = { "org.gnome.desktop.interface", "org.gnome.desktop.a11y.interface",
                                       "org.gnome.desktop.wm.preferences", "org.gnome.desktop.privacy",
                                       "org.gnome.desktop.sound", "org.gnome.desktop.peripherals.mouse",
                                       "org.gnome.desktop.a11y" };
static GSettings *gs[G_N_ELEMENTS(SCHEMAS)];

static GSettings *schema_settings(const char *ns) {
  for (guint i = 0; i < G_N_ELEMENTS(SCHEMAS); i++)
    if (!strcmp(SCHEMAS[i], ns)) return gs[i];
  return NULL;
}
/* "org.gnome.*" style globs, as xdg-desktop-portal reads them; an empty list is everything. */
static gboolean ns_matches(const char *const *pats, const char *ns) {
  if (!pats || !*pats) return TRUE;
  for (; *pats; pats++) {
    size_t n = strlen(*pats);
    if (!strcmp(*pats, ns) || (n && (*pats)[n - 1] == '*' && !strncmp(*pats, ns, n - 1))) return TRUE;
  }
  return FALSE;
}
static void add_schema(GVariantBuilder *all, guint i) {
  if (!gs[i]) return;
  g_autoptr(GSettingsSchema) sc = NULL;
  g_object_get(gs[i], "settings-schema", &sc, NULL);
  g_auto(GStrv) keys = sc ? g_settings_schema_list_keys(sc) : NULL;
  GVariantBuilder one;
  g_variant_builder_init(&one, G_VARIANT_TYPE("a{sv}"));
  for (char **k = keys; k && *k; k++) {
    g_autoptr(GVariant) v = g_settings_get_value(gs[i], *k);
    g_variant_builder_add(&one, "{sv}", *k, v);
  }
  g_variant_builder_add(all, "{sa{sv}}", SCHEMAS[i], &one);
}
static void on_gs_changed(GSettings *g, const char *key, gpointer d) {
  if (!conn) return;
  g_autoptr(GVariant) v = g_settings_get_value(g, key);
  g_dbus_connection_emit_signal(conn, NULL, PATH, iface,
                                "SettingChanged", g_variant_new("(ssv)", (const char *)d, key, v), NULL);
}

static const char xml_head[] = "<node><interface name='%s'>";
static const char xml[] =
  "<method name='ReadAll'><arg type='as' name='namespaces' direction='in'/>"
  "<arg type='a{sa{sv}}' name='value' direction='out'/></method>"
  "<method name='Read'><arg type='s' name='namespace' direction='in'/><arg type='s' name='key' direction='in'/>"
  "<arg type='v' name='value' direction='out'/></method>"
  "<method name='ReadOne'><arg type='s' name='namespace' direction='in'/><arg type='s' name='key' direction='in'/>"
  "<arg type='v' name='value' direction='out'/></method>"
  "<signal name='SettingChanged'><arg type='s' name='namespace'/><arg type='s' name='key'/><arg type='v' name='value'/></signal>"
  "<property name='version' type='u' access='read'/>"
  "</interface></node>";

static GVariant *scheme(void) { return g_variant_new_uint32(shell_dark() ? 1 : 2); }
static GVariant *contrast(void) { return g_variant_new_uint32(a11y_contrast() ? 1 : 0); }

static gboolean wanted(const char *ns, const char *key) {
  return !strcmp(ns, NS) && (!strcmp(key, "color-scheme") || !strcmp(key, "contrast"));
}

static void on_call(GDBusConnection *c, const char *sender, const char *path, const char *iface, const char *method,
                    GVariant *params, GDBusMethodInvocation *inv, gpointer d) {
  (void)c; (void)sender; (void)path; (void)iface; (void)d;
  if (!strcmp(method, "ReadAll")) {
    g_autofree const char **pats = NULL;
    g_variant_get(params, "(^a&s)", &pats);
    GVariantBuilder all, one;
    g_variant_builder_init(&all, G_VARIANT_TYPE("a{sa{sv}}"));
    if (ns_matches(pats, NS)) {
      g_variant_builder_init(&one, G_VARIANT_TYPE("a{sv}"));
      g_variant_builder_add(&one, "{sv}", "color-scheme", scheme());
      g_variant_builder_add(&one, "{sv}", "contrast", contrast());
      g_variant_builder_add(&all, "{sa{sv}}", NS, &one);
    }
    for (guint i = 0; i < G_N_ELEMENTS(SCHEMAS); i++)
      if (ns_matches(pats, SCHEMAS[i])) add_schema(&all, i);
    g_dbus_method_invocation_return_value(inv, g_variant_new("(a{sa{sv}})", &all));
    return;
  }
  const char *ns, *key;
  g_variant_get(params, "(&s&s)", &ns, &key);
  GSettings *g = schema_settings(ns);
  if (g) {
    g_autoptr(GSettingsSchema) sc = NULL;
    g_object_get(g, "settings-schema", &sc, NULL);
    if (sc && g_settings_schema_has_key(sc, key)) {
      g_autoptr(GVariant) val = g_settings_get_value(g, key);
      GVariant *v = !strcmp(method, "Read") && !g_strcmp0(iface, IFACE) ? g_variant_new_variant(val) : val;
      g_dbus_method_invocation_return_value(inv, g_variant_new("(v)", v));
      return;
    }
  }
  if (!wanted(ns, key)) {
    g_dbus_method_invocation_return_dbus_error(inv, "org.freedesktop.portal.Error.NotFound", "Requested setting not found");
    return;
  }
  /* The portal's Read (version 1) wraps the value in one more variant; ReadOne, and the backend's Read, do not. */
  GVariant *val = !strcmp(key, "contrast") ? contrast() : scheme();
  GVariant *v = !strcmp(method, "Read") && !g_strcmp0(iface, IFACE) ? g_variant_new_variant(val) : val;
  g_dbus_method_invocation_return_value(inv, g_variant_new("(v)", v));
}

static GVariant *on_get(GDBusConnection *c, const char *sender, const char *path, const char *iface,
                        const char *prop, GError **err, gpointer d) {
  (void)c; (void)sender; (void)path; (void)iface; (void)err; (void)d;
  return !strcmp(prop, "version") ? g_variant_new_uint32(2) : NULL;
}

static const GDBusInterfaceVTable vtable = { .method_call = on_call, .get_property = on_get };

static void on_bus(GDBusConnection *c, const char *name, gpointer d) {
  (void)d;
  g_autofree char *head = g_strdup_printf(xml_head, iface);
  g_autofree char *full = g_strconcat(head, xml, NULL);
  GDBusNodeInfo *info = g_dbus_node_info_new_for_xml(full, NULL);
  g_message("portal: %s on %s", iface, name);
  if (g_dbus_connection_register_object(c, PATH, info->interfaces[0], &vtable, NULL, NULL, NULL)) conn = c;
  g_dbus_node_info_unref(info);
  last_dark = shell_dark();
  last_contrast = a11y_contrast();
}
static void on_lost(GDBusConnection *c, const char *name, gpointer d) {
  (void)c; (void)d;
  g_message("portal: %s is someone else's; app windows follow it, not the shell", name);
}

void portal_init(void) {
  GSettingsSchemaSource *src = g_settings_schema_source_get_default();
  for (guint i = 0; src && i < G_N_ELEMENTS(SCHEMAS); i++) {
    g_autoptr(GSettingsSchema) sc = g_settings_schema_source_lookup(src, SCHEMAS[i], TRUE);
    if (!sc) continue;
    gs[i] = g_settings_new(SCHEMAS[i]);
    g_signal_connect(gs[i], "changed", G_CALLBACK(on_gs_changed), (gpointer)SCHEMAS[i]);
  }
  gboolean backend = g_file_test(PORTAL_BIN, G_FILE_TEST_IS_EXECUTABLE) && !g_getenv("KHOJ_PORTAL_FRONTEND");
  if (backend) iface = IMPL_IFACE;
  owner = g_bus_own_name(G_BUS_TYPE_SESSION, backend ? IMPL_NAME : "org.freedesktop.portal.Desktop",
                         G_BUS_NAME_OWNER_FLAGS_DO_NOT_QUEUE,
                         on_bus, NULL, on_lost, NULL, NULL);
  portal_theme_changed();   /* the interface settings for the theme the session starts in */
}

/* GTK 3 apps and Chromium's GTK frame follow GNOME's interface settings live (gtk-theme, color-scheme), so the pages'
 * prefers-color-scheme changes in windows that are already open. Set only when the schema is installed. */
static void interface_settings(gboolean dark) {
  GSettingsSchemaSource *src = g_settings_schema_source_get_default();
  GSettingsSchema *sc = src ? g_settings_schema_source_lookup(src, "org.gnome.desktop.interface", TRUE) : NULL;
  if (!sc) return;
  GSettings *s = g_settings_new("org.gnome.desktop.interface");
  if (g_settings_schema_has_key(sc, "color-scheme")) g_settings_set_string(s, "color-scheme", dark ? "prefer-dark" : "default");
  if (g_settings_schema_has_key(sc, "gtk-theme")) g_settings_set_string(s, "gtk-theme", dark ? "Adwaita-dark" : "Adwaita");
  g_settings_sync();
  g_object_unref(s);
  g_settings_schema_unref(sc);
  g_message("portal: interface settings %s", dark ? "dark" : "light");
}

void portal_theme_changed(void) {
  static int last_iface = -1;
  if (last_iface != shell_dark()) { last_iface = shell_dark(); interface_settings(shell_dark()); }
  if (!conn) return;
  if (last_contrast != a11y_contrast()) {
    last_contrast = a11y_contrast();
    g_dbus_connection_emit_signal(conn, NULL, PATH, iface, "SettingChanged",
                                  g_variant_new("(ssv)", NS, "contrast", contrast()), NULL);
  }
  if (last_dark == shell_dark()) return;
  last_dark = shell_dark();
  g_dbus_connection_emit_signal(conn, NULL, PATH, iface, "SettingChanged",
                                g_variant_new("(ssv)", NS, "color-scheme", scheme()), NULL);
}
