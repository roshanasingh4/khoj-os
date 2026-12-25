/* The session's light or dark choice for the apps' windows: a minimal org.freedesktop.portal.Settings on the session
 * bus with one key, org.freedesktop.appearance color-scheme (1 dark, 2 light). Chromium reads it at start and
 * follows its SettingChanged signal, so every open page's prefers-color-scheme (and with it the Khoj pages'
 * tokens) changes with the shell's theme, live. Khoj OS ships no xdg-desktop-portal; if one owns the name, the shell
 * steps aside. */
#include "shell.h"
#include <string.h>

#define IFACE "org.freedesktop.portal.Settings"
#define PATH "/org/freedesktop/portal/desktop"
#define NS "org.freedesktop.appearance"

static GDBusConnection *conn;
static guint owner;
static gboolean last_dark;

static const char xml[] =
  "<node><interface name='" IFACE "'>"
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

static gboolean wanted(const char *ns, const char *key) { return !strcmp(ns, NS) && !strcmp(key, "color-scheme"); }

static void on_call(GDBusConnection *c, const char *sender, const char *path, const char *iface, const char *method,
                    GVariant *params, GDBusMethodInvocation *inv, gpointer d) {
  (void)c; (void)sender; (void)path; (void)iface; (void)d;
  if (!strcmp(method, "ReadAll")) {
    GVariantBuilder all, one;
    g_variant_builder_init(&all, G_VARIANT_TYPE("a{sa{sv}}"));
    g_variant_builder_init(&one, G_VARIANT_TYPE("a{sv}"));
    g_variant_builder_add(&one, "{sv}", "color-scheme", scheme());
    g_variant_builder_add(&all, "{sa{sv}}", NS, &one);
    g_dbus_method_invocation_return_value(inv, g_variant_new("(a{sa{sv}})", &all));
    return;
  }
  const char *ns, *key;
  g_variant_get(params, "(&s&s)", &ns, &key);
  if (!wanted(ns, key)) {
    g_dbus_method_invocation_return_dbus_error(inv, "org.freedesktop.portal.Error.NotFound", "Requested setting not found");
    return;
  }
  /* Read (version 1) wraps the value in one more variant; ReadOne does not. */
  GVariant *v = !strcmp(method, "Read") ? g_variant_new_variant(scheme()) : scheme();
  g_dbus_method_invocation_return_value(inv, g_variant_new("(v)", v));
}

static GVariant *on_get(GDBusConnection *c, const char *sender, const char *path, const char *iface,
                        const char *prop, GError **err, gpointer d) {
  (void)c; (void)sender; (void)path; (void)iface; (void)err; (void)d;
  return !strcmp(prop, "version") ? g_variant_new_uint32(2) : NULL;
}

static const GDBusInterfaceVTable vtable = { .method_call = on_call, .get_property = on_get };

static void on_bus(GDBusConnection *c, const char *name, gpointer d) {
  (void)name; (void)d;
  GDBusNodeInfo *info = g_dbus_node_info_new_for_xml(xml, NULL);
  if (g_dbus_connection_register_object(c, PATH, info->interfaces[0], &vtable, NULL, NULL, NULL)) conn = c;
  g_dbus_node_info_unref(info);
  last_dark = shell_dark();
}
static void on_lost(GDBusConnection *c, const char *name, gpointer d) {
  (void)c; (void)d;
  g_message("portal: %s is someone else's; app windows follow it, not the shell", name);
}

void portal_init(void) {
  owner = g_bus_own_name(G_BUS_TYPE_SESSION, "org.freedesktop.portal.Desktop", G_BUS_NAME_OWNER_FLAGS_DO_NOT_QUEUE,
                         on_bus, NULL, on_lost, NULL, NULL);
}

void portal_theme_changed(void) {
  if (!conn || last_dark == shell_dark()) return;
  last_dark = shell_dark();
  g_dbus_connection_emit_signal(conn, NULL, PATH, IFACE, "SettingChanged",
                                g_variant_new("(ssv)", NS, "color-scheme", scheme()), NULL);
}
