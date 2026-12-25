/* Network, battery and power state from the system bus: NetworkManager, UPower and logind, the same services
 * khoj-web's /api/system/* reads (docs/contracts.md). The shell listens to their PropertiesChanged signals, so the
 * tray changes as soon as the system does, and reads the state on a worker thread so the UI never waits on D-Bus.
 *
 * Joining a Wi-Fi network and powering off go through khoj-web first (POST /api/system/wifi/connect and
 * /api/system/power): its polkit rule is what allows those actions on Khoj OS. If khoj-web cannot be reached, the
 * shell asks NetworkManager or logind itself. */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <stdlib.h>
#include <string.h>

#define NM "org.freedesktop.NetworkManager"
#define NM_PATH "/org/freedesktop/NetworkManager"
#define UP "org.freedesktop.UPower"
#define LD "org.freedesktop.login1"
#define BZ "org.bluez"

static GDBusConnection *bus;
static SysState cur = { .net_state = "unavailable", .strength = -1, .bat_minutes = -1, .backlight = -1 };
static guint refresh_id, poll_id;
static gboolean refreshing, again;

const SysState *sys(void) { return &cur; }

static void wifinet_free(gpointer p) {
  WifiNet *n = p;
  g_free(n->ssid);
  g_free(n);
}

static void state_clear(SysState *s) {
  g_clear_pointer(&s->ssid, g_free);
  g_clear_pointer(&s->bt_adapter, g_free);
  if (s->nets) g_ptr_array_unref(s->nets);
  s->nets = NULL;
}

/* ---- synchronous helpers, used on the worker thread only ---- */
static GVariant *get_prop(const char *dest, const char *path, const char *iface, const char *name) {
  GVariant *r = g_dbus_connection_call_sync(bus, dest, path, "org.freedesktop.DBus.Properties", "Get",
                                            g_variant_new("(ss)", iface, name), G_VARIANT_TYPE("(v)"),
                                            G_DBUS_CALL_FLAGS_NONE, 2000, NULL, NULL);
  if (!r) return NULL;
  GVariant *v = NULL;
  g_variant_get(r, "(v)", &v);
  g_variant_unref(r);
  return v;
}

static guint32 prop_u(const char *dest, const char *path, const char *iface, const char *name, guint32 def) {
  GVariant *v = get_prop(dest, path, iface, name);
  if (!v) return def;
  guint32 r = def;
  if (g_variant_is_of_type(v, G_VARIANT_TYPE_UINT32)) r = g_variant_get_uint32(v);
  else if (g_variant_is_of_type(v, G_VARIANT_TYPE_BYTE)) r = g_variant_get_byte(v);
  g_variant_unref(v);
  return r;
}

static char *prop_s(const char *dest, const char *path, const char *iface, const char *name) {
  GVariant *v = get_prop(dest, path, iface, name);
  if (!v) return NULL;
  char *r = NULL;
  if (g_variant_is_of_type(v, G_VARIANT_TYPE_STRING) || g_variant_is_of_type(v, G_VARIANT_TYPE_OBJECT_PATH))
    r = g_variant_dup_string(v, NULL);
  g_variant_unref(v);
  return r;
}

static char *prop_ssid(const char *ap) {
  GVariant *v = get_prop(NM, ap, NM ".AccessPoint", "Ssid");
  if (!v) return NULL;
  gsize n = 0;
  const char *b = g_variant_get_fixed_array(v, &n, 1);
  char *r = g_utf8_make_valid(b, (gssize)n);
  g_variant_unref(v);
  return r;
}

static char *call_s(const char *dest, const char *path, const char *iface, const char *method) {
  GVariant *r = g_dbus_connection_call_sync(bus, dest, path, iface, method, NULL, G_VARIANT_TYPE("(s)"),
                                            G_DBUS_CALL_FLAGS_NONE, 2000, NULL, NULL);
  if (!r) return NULL;
  char *s = NULL;
  g_variant_get(r, "(s)", &s);
  g_variant_unref(r);
  return s;
}

static char *wifi_device(void) {
  GVariant *r = g_dbus_connection_call_sync(bus, NM, NM_PATH, NM, "GetDevices", NULL, G_VARIANT_TYPE("(ao)"),
                                            G_DBUS_CALL_FLAGS_NONE, 2000, NULL, NULL);
  if (!r) return NULL;
  GVariantIter *it;
  const char *d;
  char *found = NULL;
  g_variant_get(r, "(ao)", &it);
  while (!found && g_variant_iter_next(it, "&o", &d))
    if (prop_u(NM, d, NM ".Device", "DeviceType", 0) == 2) found = g_strdup(d);
  g_variant_iter_free(it);
  g_variant_unref(r);
  return found;
}

static gint net_cmp(gconstpointer a, gconstpointer b) {
  const WifiNet *x = *(WifiNet *const *)a, *y = *(WifiNet *const *)b;
  if (x->active != y->active) return y->active - x->active;
  return y->strength - x->strength;
}

static void read_network(SysState *s) {
  guint32 state = prop_u(NM, NM_PATH, NM, "State", 0xffffffff);
  if (state == 0xffffffff) { s->nm = FALSE; s->net_state = "unavailable"; return; }
  s->nm = TRUE;
  s->net_state = state >= 70 ? "connected" : state >= 50 ? "limited" : state >= 40 ? "connecting" : "disconnected";
  GVariant *we = get_prop(NM, NM_PATH, NM, "WirelessEnabled");
  s->wifi_enabled = we ? g_variant_get_boolean(we) : FALSE;
  if (we) g_variant_unref(we);
  g_autofree char *primary = prop_s(NM, NM_PATH, NM, "PrimaryConnection");
  g_autofree char *ctype = prop_s(NM, NM_PATH, NM, "PrimaryConnectionType");
  if (strcmp(s->net_state, "disconnected") && primary && strcmp(primary, "/")) {
    s->net_kind = !g_strcmp0(ctype, "802-11-wireless") ? "wifi" : !g_strcmp0(ctype, "802-3-ethernet") ? "ethernet" : "other";
    if (!strcmp(s->net_kind, "wifi")) {
      g_autofree char *ap = prop_s(NM, primary, NM ".Connection.Active", "SpecificObject");
      if (ap && strcmp(ap, "/")) {
        s->ssid = prop_ssid(ap);
        s->strength = (int)prop_u(NM, ap, NM ".AccessPoint", "Strength", 0);
      }
    }
  }
  g_autofree char *dev = wifi_device();
  s->wifi_device = dev != NULL;
  if (!dev) return;
  g_autofree char *active = prop_s(NM, dev, NM ".Device.Wireless", "ActiveAccessPoint");
  g_autofree char *active_ssid = (active && strcmp(active, "/")) ? prop_ssid(active) : NULL;
  GVariant *r = g_dbus_connection_call_sync(bus, NM, dev, NM ".Device.Wireless", "GetAllAccessPoints", NULL,
                                            G_VARIANT_TYPE("(ao)"), G_DBUS_CALL_FLAGS_NONE, 2000, NULL, NULL);
  if (!r) return;
  GHashTable *seen = g_hash_table_new(g_str_hash, g_str_equal); /* ssid -> WifiNet* */
  GVariantIter *it;
  const char *ap;
  g_variant_get(r, "(ao)", &it);
  while (g_variant_iter_next(it, "&o", &ap)) {
    char *ssid = prop_ssid(ap);
    if (!ssid || !*ssid) { g_free(ssid); continue; }
    int strength = (int)prop_u(NM, ap, NM ".AccessPoint", "Strength", 0);
    gboolean secure = prop_u(NM, ap, NM ".AccessPoint", "Flags", 0) & 1 ||
                      prop_u(NM, ap, NM ".AccessPoint", "WpaFlags", 0) || prop_u(NM, ap, NM ".AccessPoint", "RsnFlags", 0);
    WifiNet *n = g_hash_table_lookup(seen, ssid);
    if (!n) {
      n = g_new0(WifiNet, 1);
      n->ssid = ssid;
      n->strength = -1;
      g_hash_table_insert(seen, n->ssid, n);
    } else {
      g_free(ssid);
    }
    if (strength > n->strength) { n->strength = strength; n->secure = secure; }
    if (active_ssid && !strcmp(active_ssid, n->ssid)) n->active = TRUE;
  }
  g_variant_iter_free(it);
  g_variant_unref(r);
  s->nets = g_ptr_array_new_with_free_func(wifinet_free);
  GHashTableIter hi;
  gpointer k, v;
  g_hash_table_iter_init(&hi, seen);
  while (g_hash_table_iter_next(&hi, &k, &v)) g_ptr_array_add(s->nets, v);
  g_hash_table_unref(seen);
  g_ptr_array_sort(s->nets, net_cmp);
}

static void read_battery(SysState *s) {
  const char *dd = "/org/freedesktop/UPower/devices/DisplayDevice", *ifc = UP ".Device";
  GVariant *present = get_prop(UP, dd, ifc, "IsPresent");
  if (!present) return;
  gboolean is = g_variant_get_boolean(present);
  g_variant_unref(present);
  if (!is || prop_u(UP, dd, ifc, "Type", 0) != 2) return;
  GVariant *pct = get_prop(UP, dd, ifc, "Percentage");
  GVariant *tte = get_prop(UP, dd, ifc, "TimeToEmpty");
  guint32 state = prop_u(UP, dd, ifc, "State", 0);
  s->battery = TRUE;
  s->bat_percent = pct ? (int)(g_variant_get_double(pct) + .5) : 0;
  s->charging = state == 1;
  s->plugged = state == 1 || state == 4 || state == 5;
  gint64 secs = tte ? g_variant_get_int64(tte) : 0;
  s->bat_minutes = (state == 2 && secs > 0) ? (int)(secs / 60) : -1;
  if (pct) g_variant_unref(pct);
  if (tte) g_variant_unref(tte);
}

/* Bluetooth: the first BlueZ adapter, whether it is on, and how many devices are connected. */
static void read_bluetooth(SysState *s) {
  GVariant *r = g_dbus_connection_call_sync(bus, BZ, "/", "org.freedesktop.DBus.ObjectManager", "GetManagedObjects",
                                            NULL, G_VARIANT_TYPE("(a{oa{sa{sv}}})"), G_DBUS_CALL_FLAGS_NONE, 2000,
                                            NULL, NULL);
  if (!r) return;
  GVariant *objs = g_variant_get_child_value(r, 0);
  GVariantIter it;
  const char *path;
  GVariant *ifaces;
  g_variant_iter_init(&it, objs);
  while (g_variant_iter_next(&it, "{&o@a{sa{sv}}}", &path, &ifaces)) {
    GVariant *ad = g_variant_lookup_value(ifaces, BZ ".Adapter1", G_VARIANT_TYPE("a{sv}"));
    GVariant *dev = g_variant_lookup_value(ifaces, BZ ".Device1", G_VARIANT_TYPE("a{sv}"));
    if (ad && !s->bt_adapter) {
      s->bt_adapter = g_strdup(path);
      gboolean on = FALSE;
      g_variant_lookup(ad, "Powered", "b", &on);
      s->bt_powered = on;
    }
    if (dev) {
      gboolean conn = FALSE;
      g_variant_lookup(dev, "Connected", "b", &conn);
      if (conn) s->bt_connected++;
    }
    if (ad) g_variant_unref(ad);
    if (dev) g_variant_unref(dev);
    g_variant_unref(ifaces);
  }
  g_variant_unref(objs);
  g_variant_unref(r);
  if (!s->bt_powered) s->bt_connected = 0;
}

void system_set_bluetooth(gboolean on) {
  if (!bus || !cur.bt_adapter) return;
  g_dbus_connection_call(bus, BZ, cur.bt_adapter, "org.freedesktop.DBus.Properties", "Set",
                         g_variant_new("(ssv)", BZ ".Adapter1", "Powered", g_variant_new_boolean(on)), NULL,
                         G_DBUS_CALL_FLAGS_NONE, 4000, NULL, NULL, NULL);
  cur.bt_powered = on;   /* shown at once; PropertiesChanged confirms it, or the next read puts it back */
  shell_changed();
}

static void read_power(SysState *s) {
  g_autofree char *off = call_s(LD, "/org/freedesktop/login1", LD ".Manager", "CanPowerOff");
  g_autofree char *reb = call_s(LD, "/org/freedesktop/login1", LD ".Manager", "CanReboot");
  /* Without logind's answer, still offer both: khoj-web may be able to do it. */
  s->can_poweroff = !off || !strcmp(off, "yes") || !strcmp(off, "challenge");
  s->can_reboot = !reb || !strcmp(reb, "yes") || !strcmp(reb, "challenge");
}

/* The first backlight in /sys/class/backlight, read directly; set through logind (Session.SetBrightness), which
 * lets the user of the active session change it without any extra rights. */
static const char *backlight_dir(void) {
  const char *d = g_getenv("KHOJ_BACKLIGHT_DIR");   /* for the CI test, which has no display hardware */
  return d && *d ? d : "/sys/class/backlight";
}

static char *backlight_name(int *max) {
  GDir *d = g_dir_open(backlight_dir(), 0, NULL);
  if (!d) return NULL;
  const char *n = g_dir_read_name(d);
  char *name = n ? g_strdup(n) : NULL;
  g_dir_close(d);
  if (!name) return NULL;
  g_autofree char *mp = g_build_filename(backlight_dir(), name, "max_brightness", NULL);
  g_autofree char *m = NULL;
  if (!g_file_get_contents(mp, &m, NULL, NULL) || atoi(m) <= 0) { g_free(name); return NULL; }
  *max = atoi(m);
  return name;
}

static int read_backlight(void) {
  int max = 0;
  g_autofree char *name = backlight_name(&max);
  if (!name) return -1;
  g_autofree char *bp = g_build_filename(backlight_dir(), name, "brightness", NULL);
  g_autofree char *b = NULL;
  if (!g_file_get_contents(bp, &b, NULL, NULL)) return -1;
  return (atoi(b) * 100 + max / 2) / max;
}

void system_set_backlight(int pct) {
  int max = 0;
  g_autofree char *name = backlight_name(&max);
  if (!name || !bus) return;
  guint32 v = (guint32)(MAX(1, CLAMP(pct, 0, 100) * max / 100));
  g_dbus_connection_call(bus, LD, "/org/freedesktop/login1/session/auto", LD ".Session", "SetBrightness",
                         g_variant_new("(ssu)", "backlight", name, v), NULL, G_DBUS_CALL_FLAGS_NONE, 2000, NULL,
                         NULL, NULL);
  cur.backlight = CLAMP(pct, 0, 100);
}

static void read_all(GTask *task, gpointer src, gpointer data, GCancellable *c) {
  (void)src; (void)data; (void)c;
  SysState *s = g_new0(SysState, 1);
  s->net_state = "unavailable";
  s->strength = -1;
  s->bat_minutes = -1;
  s->backlight = read_backlight();
  if (bus) {
    read_network(s);
    read_battery(s);
    read_power(s);
    read_bluetooth(s);
  }
  g_task_return_pointer(task, s, NULL);
}

static void read_done(GObject *src, GAsyncResult *res, gpointer d) {
  (void)src; (void)d;
  SysState *s = g_task_propagate_pointer(G_TASK(res), NULL);
  state_clear(&cur);
  cur = *s;
  g_free(s);
  refreshing = FALSE;
  shell_changed();
  if (again) { again = FALSE; system_refresh(); }
}

void system_refresh(void) {
  if (refreshing) { again = TRUE; return; }
  refreshing = TRUE;
  GTask *t = g_task_new(NULL, NULL, read_done, NULL);
  g_task_run_in_thread(t, read_all);
  g_object_unref(t);
}

static gboolean refresh_later_cb(gpointer d) {
  (void)d;
  refresh_id = 0;
  system_refresh();
  return G_SOURCE_REMOVE;
}

static void on_signal(GDBusConnection *c, const char *sender, const char *path, const char *iface, const char *sig,
                      GVariant *params, gpointer d) {
  (void)c; (void)sender; (void)path; (void)iface; (void)sig; (void)params; (void)d;
  /* Signals come in bursts (a scan changes every access point): read once, shortly after. */
  if (!refresh_id) refresh_id = g_timeout_add(400, refresh_later_cb, NULL);
}

static gboolean poll_cb(gpointer d) {
  (void)d;
  system_refresh();
  return G_SOURCE_CONTINUE;
}

void system_init(void) {
  GError *err = NULL;
  bus = g_bus_get_sync(G_BUS_TYPE_SYSTEM, NULL, &err);
  if (!bus) {
    g_warning("system bus: %s", err->message);
    g_error_free(err);
  } else {
    const char *names[] = { NM, UP, BZ, NULL };
    for (int i = 0; names[i]; i++)
      g_dbus_connection_signal_subscribe(bus, names[i], NULL, NULL, NULL, NULL, G_DBUS_SIGNAL_FLAGS_NONE, on_signal,
                                         NULL, NULL);
    g_dbus_connection_signal_subscribe(bus, "org.freedesktop.DBus", "org.freedesktop.DBus", "NameOwnerChanged", NULL,
                                       NULL, G_DBUS_SIGNAL_FLAGS_NONE, on_signal, NULL, NULL);
  }
  system_refresh();
  /* A slow safety net (and the battery's time left, which UPower updates without much fuss). */
  poll_id = g_timeout_add_seconds(60, poll_cb, NULL);
}

static void scan_thread(GTask *task, gpointer src, gpointer data, GCancellable *c) {
  (void)src; (void)data; (void)c;
  g_autofree char *dev = wifi_device();
  if (dev) {
    GVariant *r = g_dbus_connection_call_sync(bus, NM, dev, NM ".Device.Wireless", "RequestScan",
                                              g_variant_new("(a{sv})", NULL), NULL, G_DBUS_CALL_FLAGS_NONE, 3000,
                                              NULL, NULL);
    if (r) g_variant_unref(r);
  }
  g_task_return_boolean(task, TRUE);
}

void system_wifi_scan(void) {
  if (!bus) return;
  /* Ask NetworkManager for a fresh scan; new networks arrive as signals. Errors (scanning too often) are fine. */
  GTask *t = g_task_new(NULL, NULL, NULL, NULL);
  g_task_run_in_thread(t, scan_thread);
  g_object_unref(t);
}

/* ---- actions ---- */
typedef struct { char *ssid, *password; } Join;

static void join_free(Join *j) {
  g_free(j->ssid);
  if (j->password) memset(j->password, 0, strlen(j->password));
  g_free(j->password);
  g_free(j);
}

/* khoj-web could not be reached: ask NetworkManager directly (AddAndActivateConnection), as khoj-web does. */
static void nm_join(GTask *task, gpointer src, gpointer data, GCancellable *c) {
  (void)src; (void)c;
  Join *j = data;
  g_autofree char *dev = wifi_device();
  if (!dev) { g_task_return_boolean(task, FALSE); return; }
  GVariantBuilder conn;
  g_variant_builder_init(&conn, G_VARIANT_TYPE("a{sa{sv}}"));
  if (j->password && *j->password) {
    GVariantBuilder sec;
    g_variant_builder_init(&sec, G_VARIANT_TYPE("a{sv}"));
    g_variant_builder_add(&sec, "{sv}", "key-mgmt", g_variant_new_string("wpa-psk"));
    g_variant_builder_add(&sec, "{sv}", "psk", g_variant_new_string(j->password));
    g_variant_builder_add(&conn, "{sa{sv}}", "802-11-wireless-security", &sec);
  }
  GVariantBuilder wl;
  g_variant_builder_init(&wl, G_VARIANT_TYPE("a{sv}"));
  g_variant_builder_add(&wl, "{sv}", "ssid",
                        g_variant_new_fixed_array(G_VARIANT_TYPE_BYTE, j->ssid, strlen(j->ssid), 1));
  g_variant_builder_add(&conn, "{sa{sv}}", "802-11-wireless", &wl);
  GError *err = NULL;
  GVariant *r = g_dbus_connection_call_sync(bus, NM, NM_PATH, NM, "AddAndActivateConnection",
                                            g_variant_new("(a{sa{sv}}oo)", &conn, dev, "/"), NULL,
                                            G_DBUS_CALL_FLAGS_NONE, 10000, NULL, &err);
  if (r) g_variant_unref(r);
  else {
    g_warning("NetworkManager join: %s", err->message);
    g_error_free(err);
  }
  g_task_return_boolean(task, r != NULL);
}

static void nm_join_done(GObject *src, GAsyncResult *res, gpointer d) {
  (void)src; (void)d;
  Join *j = g_task_get_task_data(G_TASK(res));
  if (!g_task_propagate_boolean(G_TASK(res), NULL)) toast("alert", tr("connect_failed"), j->ssid);
  system_refresh();
}

static void join_done(int status, const char *body, gpointer d) {
  Join *j = d;
  g_message("khoj-web wifi/connect: HTTP %d %s", status, body);
  if (status == 0 && bus) {
    GTask *t = g_task_new(NULL, NULL, nm_join_done, NULL);
    g_task_set_task_data(t, j, (GDestroyNotify)join_free);
    g_task_run_in_thread(t, nm_join);
    g_object_unref(t);
    return;
  }
  if (status != 202 && status != 200) toast("alert", tr("connect_failed"), j->ssid);
  system_refresh();
  join_free(j);
}

void system_wifi_connect(const char *ssid, const char *password) {
  Join *j = g_new0(Join, 1);
  j->ssid = g_strdup(ssid);
  j->password = g_strdup(password ? password : "");
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "ssid");
  json_builder_add_string_value(b, ssid);
  json_builder_set_member_name(b, "password");
  json_builder_add_string_value(b, j->password);
  json_builder_end_object(b);
  JsonGenerator *g = json_generator_new();
  JsonNode *root = json_builder_get_root(b);
  json_generator_set_root(g, root);
  char *body = json_generator_to_data(g, NULL);
  http_request("POST", WEB_PORT, "/api/system/wifi/connect", body, join_done, j);
  memset(body, 0, strlen(body));
  g_free(body);
  json_node_unref(root);
  g_object_unref(g);
  g_object_unref(b);
}

static void power_done(int status, const char *body, gpointer d) {
  char *action = d;
  g_message("khoj-web power %s: HTTP %d %s", action, status, body);
  if (status == 202 || status == 200) { g_free(action); return; }
  if (bus) {
    GError *err = NULL;
    GVariant *r = g_dbus_connection_call_sync(bus, LD, "/org/freedesktop/login1", LD ".Manager",
                                              !strcmp(action, "reboot") ? "Reboot" : "PowerOff",
                                              g_variant_new("(b)", FALSE), NULL, G_DBUS_CALL_FLAGS_NONE, 5000, NULL,
                                              &err);
    if (r) { g_variant_unref(r); g_free(action); return; }
    g_warning("logind %s: %s", action, err->message);
    g_error_free(err);
  }
  toast("alert", tr("power_failed"), NULL);
  g_free(action);
}

void system_power(const char *action) {
  g_autofree char *body = g_strdup_printf("{\"action\":\"%s\"}", !strcmp(action, "reboot") ? "reboot" : "poweroff");
  http_request("POST", WEB_PORT, "/api/system/power", body, power_done, g_strdup(action));
}
