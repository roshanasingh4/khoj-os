/* Wi-Fi and Bluetooth. Wi-Fi goes through khoj-web (/api/system/status, /api/system/wifi, /api/system/wifi/connect:
 * only khoj-web may join networks, by polkit). Bluetooth talks to BlueZ on the system bus: the adapter's power (through
 * khoj-shell, so quick settings agrees), searching, pairing, connecting and forgetting devices. Pairing uses BlueZ's
 * "just works" mode (no agent): headphones, speakers and mice pair; a keyboard that shows a code needs the dashboard
 * or a later version. */
#include "ks.h"
#include <string.h>

static KsPage *pg;
static GtkWidget *g_wifi, *g_bt, *bt_switch, *bt_find, *g_devices;
static char *wifi_sig, *bt_sig, *join_ssid;
static int wifi_tick, join_polls;
static GDBusConnection *sysbus;
static char *adapter;
static gboolean powered, discovering, updating;
static guint bt_timer, sub_id, stop_timer;

/* ================================================================ Wi-Fi */
static void got_status(int status, JsonObject *o, gpointer d);

static gboolean poll_join(gpointer d) {
  (void)d;
  ks_http("GET", PORT_WEB, "/api/system/status", NULL, got_status, GINT_TO_POINTER(1));
  return G_SOURCE_REMOVE;
}

static void got_status(int status, JsonObject *o, gpointer d) {
  gboolean polling = GPOINTER_TO_INT(d);
  if (!pg) return;
  JsonObject *net = jobj(o, "network");
  const char *st = jstr(net, "state", "unavailable");
  const char *kind = jstr(net, "kind", NULL);
  const char *ssid = jstr(net, "ssid", NULL);
  if (status != 200) {
    ks_hero_set(pg, "wifi", T("net.hero.unknown"), T("net.hero.unknown_sub"), NULL);
  } else if (!strcmp(st, "connected") && !g_strcmp0(kind, "ethernet")) {
    ks_hero_set(pg, "wifi", T("net.hero.wired"), T("net.hero.internet_ok"), NULL);
  } else if (!strcmp(st, "connected") || !strcmp(st, "limited")) {
    g_autofree char *t = TF("net.hero.connected", "ssid", ssid ? ssid : "", NULL);
    ks_hero_set(pg, "wifi", t, T(!strcmp(st, "limited") ? "net.hero.no_internet" : "net.hero.internet_ok"), NULL);
  } else if (!strcmp(st, "connecting")) {
    ks_hero_set(pg, "wifi", T("net.hero.connecting"), NULL, NULL);
  } else if (!strcmp(st, "unavailable")) {
    ks_hero_set(pg, "wifi", T("net.hero.unavailable"), T("net.hero.unavailable_sub"), NULL);
  } else {
    ks_hero_set(pg, "wifi", T("net.hero.disconnected"), T("net.hero.pick"), NULL);
  }
  if (polling && join_ssid) {
    if ((!strcmp(st, "connected") || !strcmp(st, "limited")) && !g_strcmp0(ssid, join_ssid)) {
      g_autofree char *t = TF("net.joined", "ssid", join_ssid, NULL);
      ks_toast(t);
      g_clear_pointer(&join_ssid, g_free);
      g_clear_pointer(&wifi_sig, g_free);
    } else if (++join_polls > 12) {
      g_autofree char *t = TF("net.join_failed", "ssid", join_ssid, NULL);
      ks_toast(t);
      g_clear_pointer(&join_ssid, g_free);
    } else {
      g_timeout_add_seconds(2, poll_join, NULL);
    }
  }
}

static void joined(int status, JsonObject *o, gpointer d) {
  (void)o; (void)d;
  if (status != 202 && status != 200) {
    g_autofree char *t = TF("net.join_failed", "ssid", join_ssid ? join_ssid : "", NULL);
    ks_toast(t);
    g_clear_pointer(&join_ssid, g_free);
    return;
  }
  join_polls = 0;
  g_timeout_add_seconds(2, poll_join, NULL);
}

static void join(const char *ssid, const char *password) {
  g_free(join_ssid);
  join_ssid = g_strdup(ssid);
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "ssid");
  json_builder_add_string_value(b, ssid);
  json_builder_set_member_name(b, "password");
  json_builder_add_string_value(b, password ? password : "");
  json_builder_end_object(b);
  JsonNode *n = json_builder_get_root(b);
  g_autofree char *body = jdump(n);
  json_node_unref(n);
  g_object_unref(b);
  g_autofree char *t = TF("net.joining", "ssid", ssid, NULL);
  ks_toast(t);
  ks_http("POST", PORT_WEB, "/api/system/wifi/connect", body, joined, NULL);
}

static void pw_ok(GtkWidget *extra, gpointer d) {
  char *ssid = d;
  const char *pw = gtk_editable_get_text(GTK_EDITABLE(extra));
  if (strlen(pw) < 8) { ks_toast(T("net.password_short")); g_free(ssid); return; }
  join(ssid, pw);
  g_free(ssid);
}

void network_ask_password(const char *ssid) {
  GtkWidget *e = gtk_password_entry_new();
  gtk_password_entry_set_show_peek_icon(GTK_PASSWORD_ENTRY(e), TRUE);
  g_object_set(e, "placeholder-text", T("net.password"), "activates-default", TRUE, NULL);
  gtk_accessible_update_property(GTK_ACCESSIBLE(e), GTK_ACCESSIBLE_PROPERTY_LABEL, T("net.password"), -1);
  g_autofree char *h = TF("net.join_title", "ssid", ssid, NULL);
  ks_confirm(h, T("net.join_body"), T("net.connect"), FALSE, e, pw_ok, g_strdup(ssid));
}

static void on_net(AdwActionRow *row, gpointer d) {
  (void)d;
  const char *ssid = g_object_get_data(G_OBJECT(row), "ssid");
  gboolean secure = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(row), "secure"));
  if (GPOINTER_TO_INT(g_object_get_data(G_OBJECT(row), "active"))) return;
  if (!secure) { join(ssid, ""); return; }
  network_ask_password(ssid);
}

/* Forget a saved network: khoj-web deletes its saved connection (docs/contracts.md, POST /api/system/wifi/forget). */
static void got_wifi(int status, JsonObject *o, gpointer d);
static void wifi_refresh(void) { ks_http("GET", PORT_WEB, "/api/system/wifi", NULL, got_wifi, NULL); }
static void forgot(int status, JsonObject *o, gpointer d) {
  (void)o;
  char *ssid = d;
  g_autofree char *t = TF(status == 200 ? "net.forgot" : "net.forget_failed", "ssid", ssid, NULL);
  ks_toast(t);
  g_free(ssid);
  g_clear_pointer(&wifi_sig, g_free);
  wifi_refresh();
}
static void wifi_forget_ok(GtkWidget *extra, gpointer d) {
  (void)extra;
  char *ssid = d;
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "ssid");
  json_builder_add_string_value(b, ssid);
  json_builder_end_object(b);
  JsonNode *n = json_builder_get_root(b);
  g_autofree char *body = jdump(n);
  json_node_unref(n);
  g_object_unref(b);
  ks_http("POST", PORT_WEB, "/api/system/wifi/forget", body, forgot, ssid);
}
static void on_wifi_forget(GtkButton *btn, gpointer d) {
  (void)d;
  const char *ssid = g_object_get_data(G_OBJECT(btn), "ssid");
  g_autofree char *h = TF("net.forget_title", "ssid", ssid, NULL);
  ks_confirm(h, T("net.forget_body"), T("net.forget"), TRUE, NULL, wifi_forget_ok, g_strdup(ssid));
}

static void got_wifi(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (!pg) return;
  JsonArray *nets = jarr(o, "networks");
  GString *sig = g_string_new(ks_lang());
  g_string_append_printf(sig, "|%d|%d", status, jbool(o, "available", FALSE));
  for (guint i = 0; nets && i < json_array_get_length(nets) && i < 12; i++) {
    JsonObject *n = json_array_get_object_element(nets, i);
    g_string_append_printf(sig, "|%s/%d/%d/%d/%d", jstr(n, "ssid", ""), (int)jint(n, "strength", 0) / 25,
                           jbool(n, "secure", FALSE), jbool(n, "active", FALSE), jbool(n, "saved", FALSE));
  }
  if (!g_strcmp0(sig->str, wifi_sig)) { g_string_free(sig, TRUE); return; }
  g_free(wifi_sig);
  wifi_sig = g_string_free(sig, FALSE);
  ks_clear_group(g_wifi);
  if (status != 200 || !jbool(o, "available", FALSE)) {
    ks_row(g_wifi, "wifi", T(status != 200 ? "net.wifi_unknown" : "net.no_wifi"), NULL);
    return;
  }
  if (!nets || !json_array_get_length(nets)) {
    ks_row(g_wifi, "wifi", T("net.none_found"), T("net.none_found_sub"));
    return;
  }
  for (guint i = 0; i < json_array_get_length(nets) && i < 12; i++) {
    JsonObject *n = json_array_get_object_element(nets, i);
    gboolean active = jbool(n, "active", FALSE), secure = jbool(n, "secure", FALSE), saved = jbool(n, "saved", FALSE);
    int s = (int)jint(n, "strength", 0);
    const char *sub = active ? T("net.connected") : saved ? T("net.saved") : secure ? T("net.needs_password")
                                                                                     : T("net.open");
    GtkWidget *r = ks_row(g_wifi, "wifi", jstr(n, "ssid", "?"), sub);
    GtkWidget *ic = g_object_get_data(G_OBJECT(r), "ks-icon");
    gtk_widget_set_opacity(ic, s > 66 ? 1 : s > 33 ? 0.72 : 0.45);
    if (secure) adw_action_row_add_suffix(ADW_ACTION_ROW(r), ks_icon("lock", 16));
    if (active) {
      GtkWidget *c = ks_icon("check", 18);
      gtk_widget_add_css_class(c, "ks-accent");
      adw_action_row_add_suffix(ADW_ACTION_ROW(r), c);
    } else {
      gtk_list_box_row_set_activatable(GTK_LIST_BOX_ROW(r), TRUE);
      g_signal_connect(r, "activated", G_CALLBACK(on_net), NULL);
    }
    if (saved) {   /* a saved network can be forgotten, so the computer stops joining it */
      GtkWidget *f = ks_button(T("net.forget"), FALSE);
      gtk_widget_add_css_class(f, "flat");
      gtk_widget_set_valign(f, GTK_ALIGN_CENTER);
      g_autofree char *tip = TF("net.forget_title", "ssid", jstr(n, "ssid", ""), NULL);
      gtk_accessible_update_property(GTK_ACCESSIBLE(f), GTK_ACCESSIBLE_PROPERTY_LABEL, tip, -1);
      g_object_set_data_full(G_OBJECT(f), "ssid", g_strdup(jstr(n, "ssid", "")), g_free);
      g_signal_connect(f, "clicked", G_CALLBACK(on_wifi_forget), NULL);
      adw_action_row_add_suffix(ADW_ACTION_ROW(r), f);
    }
    g_object_set_data_full(G_OBJECT(r), "ssid", g_strdup(jstr(n, "ssid", "")), g_free);
    g_object_set_data(G_OBJECT(r), "secure", GINT_TO_POINTER(secure));
    g_object_set_data(G_OBJECT(r), "active", GINT_TO_POINTER(active));
    g_autofree char *strength = g_strdup_printf("%d", s);
    g_autofree char *desc = TF("net.signal", "n", strength, NULL);
    gtk_accessible_update_property(GTK_ACCESSIBLE(r), GTK_ACCESSIBLE_PROPERTY_DESCRIPTION, desc, -1);
  }
}

/* ================================================================ Bluetooth */
typedef struct { char *path, *name, *icon; gboolean paired, connected; } Dev;
static void dev_free(Dev *d) { g_free(d->path); g_free(d->name); g_free(d->icon); g_free(d); }

static void bt_refresh(void);

static void bt_call_done(GObject *src, GAsyncResult *res, gpointer d) {
  GError *err = NULL;
  GVariant *r = g_dbus_connection_call_finish(G_DBUS_CONNECTION(src), res, &err);
  if (r) g_variant_unref(r);
  if (err) {
    g_message("bluez: %s", err->message);
    if (d) ks_toast(d);
    g_error_free(err);
  }
  bt_refresh();
}

static void bt_call(const char *path, const char *iface, const char *method, GVariant *args, const char *fail) {
  if (!sysbus) return;
  g_dbus_connection_call(sysbus, "org.bluez", path, iface, method, args, NULL, G_DBUS_CALL_FLAGS_NONE, 30000, NULL,
                         bt_call_done, (gpointer)fail);
}

static gboolean stop_search(gpointer d) {
  (void)d;
  stop_timer = 0;
  if (adapter && discovering) bt_call(adapter, "org.bluez.Adapter1", "StopDiscovery", NULL, NULL);
  return G_SOURCE_REMOVE;
}

static void on_find(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (!adapter) return;
  bt_call(adapter, "org.bluez.Adapter1", "StartDiscovery", NULL, T("bt.search_failed"));
  if (stop_timer) g_source_remove(stop_timer);
  stop_timer = g_timeout_add_seconds(30, stop_search, NULL);
}

static void on_power(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps; (void)d;
  if (updating) return;
  gboolean on = adw_switch_row_get_active(ADW_SWITCH_ROW(o));
  if (!ks_shell(on ? "bt:on" : "bt:off") && adapter)
    bt_call(adapter, "org.freedesktop.DBus.Properties", "Set",
            g_variant_new("(ssv)", "org.bluez.Adapter1", "Powered", g_variant_new_boolean(on)), T("bt.power_failed"));
  bt_refresh();
}

static void on_dev_action(GtkButton *b, gpointer d) {
  (void)d;
  const char *path = g_object_get_data(G_OBJECT(b), "path");
  const char *act = g_object_get_data(G_OBJECT(b), "act");
  gtk_widget_set_sensitive(GTK_WIDGET(b), FALSE);
  if (!strcmp(act, "connect")) bt_call(path, "org.bluez.Device1", "Connect", NULL, T("bt.connect_failed"));
  else if (!strcmp(act, "disconnect")) bt_call(path, "org.bluez.Device1", "Disconnect", NULL, NULL);
  else if (!strcmp(act, "pair")) {
    /* Trusted first, so it reconnects by itself next time; then pair, then connect (BlueZ connects after pairing
     * for audio devices; Connect covers the rest). */
    g_dbus_connection_call(sysbus, "org.bluez", path, "org.freedesktop.DBus.Properties", "Set",
                           g_variant_new("(ssv)", "org.bluez.Device1", "Trusted", g_variant_new_boolean(TRUE)), NULL,
                           G_DBUS_CALL_FLAGS_NONE, 5000, NULL, NULL, NULL);
    bt_call(path, "org.bluez.Device1", "Pair", NULL, T("bt.pair_failed"));
  }
}

static void forget_ok(GtkWidget *extra, gpointer d) {
  (void)extra;
  char *path = d;
  if (adapter) bt_call(adapter, "org.bluez.Adapter1", "RemoveDevice", g_variant_new("(o)", path), NULL);
  g_free(path);
}

static void on_forget(GtkButton *b, gpointer d) {
  (void)d;
  const char *path = g_object_get_data(G_OBJECT(b), "path");
  const char *name = g_object_get_data(G_OBJECT(b), "name");
  g_autofree char *h = TF("bt.forget_title", "name", name, NULL);
  ks_confirm(h, T("bt.forget_body"), T("bt.forget"), TRUE, NULL, forget_ok, g_strdup(path));
}

static const char *dev_icon(const char *bz) {
  if (!bz) return "bluetooth";
  if (g_str_has_prefix(bz, "audio")) return "headphones";
  if (g_str_has_prefix(bz, "input-mouse") || g_str_has_prefix(bz, "input-tablet")) return "mouse";
  if (g_str_has_prefix(bz, "input-keyboard")) return "keyboard";
  if (g_str_has_prefix(bz, "phone")) return "device";
  if (g_str_has_prefix(bz, "computer")) return "monitor";
  return "bluetooth";
}

static void got_objects(GObject *src, GAsyncResult *res, gpointer d) {
  (void)d;
  GVariant *r = g_dbus_connection_call_finish(G_DBUS_CONNECTION(src), res, NULL);
  if (!pg) { if (r) g_variant_unref(r); return; }
  g_clear_pointer(&adapter, g_free);
  powered = discovering = FALSE;
  GPtrArray *devs = g_ptr_array_new_with_free_func((GDestroyNotify)dev_free);
  if (r) {
    GVariantIter *objs;
    const char *path;
    GVariant *ifaces;
    g_variant_get(r, "(a{oa{sa{sv}}})", &objs);
    while (g_variant_iter_next(objs, "{&o@a{sa{sv}}}", &path, &ifaces)) {
      GVariant *ad = g_variant_lookup_value(ifaces, "org.bluez.Adapter1", G_VARIANT_TYPE("a{sv}"));
      if (ad && !adapter) {
        adapter = g_strdup(path);
        g_variant_lookup(ad, "Powered", "b", &powered);
        g_variant_lookup(ad, "Discovering", "b", &discovering);
      }
      if (ad) g_variant_unref(ad);
      GVariant *dv = g_variant_lookup_value(ifaces, "org.bluez.Device1", G_VARIANT_TYPE("a{sv}"));
      if (dv) {
        const char *name = NULL, *icon = NULL;
        g_variant_lookup(dv, "Name", "&s", &name);
        g_variant_lookup(dv, "Icon", "&s", &icon);
        if (name && *name) {
          Dev *x = g_new0(Dev, 1);
          x->path = g_strdup(path);
          const char *alias = NULL;
          g_variant_lookup(dv, "Alias", "&s", &alias);
          x->name = g_strdup(alias && *alias ? alias : name);
          x->icon = g_strdup(icon);
          g_variant_lookup(dv, "Paired", "b", &x->paired);
          g_variant_lookup(dv, "Connected", "b", &x->connected);
          g_ptr_array_add(devs, x);
        }
        g_variant_unref(dv);
      }
      g_variant_unref(ifaces);
    }
    g_variant_iter_free(objs);
    g_variant_unref(r);
  }
  updating = TRUE;
  gtk_widget_set_visible(bt_switch, adapter != NULL);
  adw_switch_row_set_active(ADW_SWITCH_ROW(bt_switch), powered);
  updating = FALSE;
  gtk_widget_set_visible(g_devices, adapter && powered);
  gtk_widget_set_sensitive(bt_find, !discovering);
  gtk_button_set_label(GTK_BUTTON(bt_find), T(discovering ? "bt.searching" : "bt.find"));

  GString *sig = g_string_new(ks_lang());
  g_string_append_printf(sig, "|%s|%d", adapter ? adapter : "-", powered);
  for (guint i = 0; i < devs->len; i++) {
    Dev *x = devs->pdata[i];
    g_string_append_printf(sig, "|%s/%s/%d/%d", x->path, x->name, x->paired, x->connected);
  }
  if (!g_strcmp0(sig->str, bt_sig)) { g_string_free(sig, TRUE); g_ptr_array_free(devs, TRUE); return; }
  g_free(bt_sig);
  bt_sig = g_string_free(sig, FALSE);
  ks_clear_group(g_bt);
  ks_clear_group(g_devices);
  if (!adapter) {
    ks_row(g_bt, "bluetooth", T("bt.none"), T("bt.none_sub"));
    g_ptr_array_free(devs, TRUE);
    return;
  }
  /* paired first, then the rest, as BlueZ lists them */
  for (int pass = 0; pass < 2; pass++)
    for (guint i = 0; i < devs->len; i++) {
      Dev *x = devs->pdata[i];
      if ((pass == 0) != (x->paired != 0)) continue;
      const char *sub = x->connected ? T("bt.connected") : x->paired ? T("bt.paired") : T("bt.ready");
      GtkWidget *row = ks_row(g_devices, dev_icon(x->icon), x->name, sub);
      const char *act = x->connected ? "disconnect" : x->paired ? "connect" : "pair";
      GtkWidget *b = ks_button(T(!strcmp(act, "disconnect") ? "bt.disconnect" : !strcmp(act, "connect")
                                 ? "bt.connect" : "bt.pair"), !strcmp(act, "pair") || !strcmp(act, "connect"));
      g_object_set_data_full(G_OBJECT(b), "path", g_strdup(x->path), g_free);
      g_object_set_data(G_OBJECT(b), "act", (gpointer)act);
      g_signal_connect(b, "clicked", G_CALLBACK(on_dev_action), NULL);
      adw_action_row_add_suffix(ADW_ACTION_ROW(row), b);
      if (x->paired) {
        GtkWidget *f = gtk_button_new();
        gtk_button_set_child(GTK_BUTTON(f), ks_icon("x", 16));
        gtk_widget_add_css_class(f, "flat");
        gtk_widget_add_css_class(f, "ks-icon-btn");
        gtk_widget_set_valign(f, GTK_ALIGN_CENTER);
        g_autofree char *tip = TF("bt.forget_title", "name", x->name, NULL);
        gtk_widget_set_tooltip_text(f, tip);
        gtk_accessible_update_property(GTK_ACCESSIBLE(f), GTK_ACCESSIBLE_PROPERTY_LABEL, tip, -1);
        g_object_set_data_full(G_OBJECT(f), "path", g_strdup(x->path), g_free);
        g_object_set_data_full(G_OBJECT(f), "name", g_strdup(x->name), g_free);
        g_signal_connect(f, "clicked", G_CALLBACK(on_forget), NULL);
        adw_action_row_add_suffix(ADW_ACTION_ROW(row), f);
      }
    }
  if (!devs->len) ks_row(g_devices, "bluetooth", T("bt.no_devices"), T("bt.no_devices_sub"));
  g_ptr_array_free(devs, TRUE);
}

static gboolean bt_refresh_cb(gpointer d) {
  (void)d;
  bt_timer = 0;
  if (sysbus)
    g_dbus_connection_call(sysbus, "org.bluez", "/", "org.freedesktop.DBus.ObjectManager", "GetManagedObjects", NULL,
                           G_VARIANT_TYPE("(a{oa{sa{sv}}})"), G_DBUS_CALL_FLAGS_NONE, 3000, NULL, got_objects, NULL);
  return G_SOURCE_REMOVE;
}
static void bt_refresh(void) {
  if (!bt_timer) bt_timer = g_timeout_add(250, bt_refresh_cb, NULL);
}

static void bt_signal(GDBusConnection *c, const char *s, const char *p, const char *i, const char *n, GVariant *v,
                      gpointer d) {
  (void)c; (void)s; (void)p; (void)i; (void)n; (void)v; (void)d;
  bt_refresh();
}

/* ================================================================ page */
GtkWidget *network_build(void) {
  g_clear_pointer(&wifi_sig, g_free);
  g_clear_pointer(&bt_sig, g_free);
  pg = ks_page_new("nav.network", "wifi");
  g_wifi = ks_group(pg->box, "net.wifi_title", "net.wifi_desc");
  g_bt = ks_group(pg->box, "bt.title", "bt.desc");
  bt_switch = ks_switch_row(g_bt, "bluetooth", T("bt.switch"), T("bt.switch_sub"));
  g_signal_connect(bt_switch, "notify::active", G_CALLBACK(on_power), NULL);
  g_devices = ks_group(pg->box, "bt.devices", NULL);
  bt_find = ks_button(T("bt.find"), FALSE);
  g_signal_connect(bt_find, "clicked", G_CALLBACK(on_find), NULL);
  adw_preferences_group_set_header_suffix(ADW_PREFERENCES_GROUP(g_devices), bt_find);
  gtk_widget_set_visible(g_devices, FALSE);
  if (!sysbus) sysbus = g_bus_get_sync(G_BUS_TYPE_SYSTEM, NULL, NULL);
  if (sysbus && !sub_id)
    sub_id = g_dbus_connection_signal_subscribe(sysbus, "org.bluez", NULL, NULL, NULL, NULL, G_DBUS_SIGNAL_FLAGS_NONE,
                                                bt_signal, NULL, NULL);
  wifi_tick = 0;
  return pg->root;
}

void network_refresh(void) {
  ks_http("GET", PORT_WEB, "/api/system/status", NULL, got_status, NULL);
  /* GET /api/system/wifi also asks for a fresh scan, so not every few seconds */
  if (wifi_tick++ % 4 == 0) ks_http("GET", PORT_WEB, "/api/system/wifi", NULL, got_wifi, NULL);
  bt_refresh();
}
