/* Flatpak apps from Khoj Apps (docs/contracts.md, "Khoj Apps"): the store installs system-wide, and Flatpak exports
 * each app's desktop file and icons under /var/lib/flatpak/exports/share. Every exported app that is in the store's
 * catalog (/usr/share/khoj-os/store/catalog.json) is added to Start's own apps (not the taskbar), with the desktop file's names (Name,
 * Name[hi], ...) and its own icon, and runs as `flatpak run <id>` after policyd's check (policy id = the Flatpak id,
 * which is also its windows' Wayland app_id). The exports folder is watched, so an install shows at once; a removed
 * app is hidden. KHOJ_FLATPAK_EXPORTS and KHOJ_STORE_CATALOG point elsewhere (the CI stand-ins). */
#include "shell.h"
#include <string.h>

static char *exports;
static GHashTable *catalog;   /* Flatpak ids the store offers */
static GFileMonitor *mon;
static guint again;

static const char *const LANGS[] = { "en", "hi", "mr", "bn", "ta", "te", "gu", "kn" };

static void load_catalog(void) {
  if (catalog) return;
  catalog = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, NULL);
  const char *e = g_getenv("KHOJ_STORE_CATALOG");
  JsonParser *p = json_parser_new();
  if (json_parser_load_from_file(p, e && *e ? e : "/usr/share/khoj-os/store/catalog.json", NULL) &&
      JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    JsonObject *o = json_node_get_object(json_parser_get_root(p));
    JsonArray *a = json_object_has_member(o, "apps") ? json_object_get_array_member(o, "apps") : NULL;
    for (guint i = 0; a && i < json_array_get_length(a); i++) {
      JsonObject *x = json_array_get_object_element(a, i);
      const char *id = x ? json_object_get_string_member_with_default(x, "id", NULL) : NULL;
      if (id) g_hash_table_add(catalog, g_strdup(id));
    }
  }
  g_object_unref(p);
}

/* The app's own icon: scalable SVG first, then the largest PNG Flatpak exported. */
static char *icon_path(const char *icon) {
  if (!icon || !*icon) return NULL;
  if (icon[0] == '/') return g_file_test(icon, G_FILE_TEST_EXISTS) ? g_strdup(icon) : NULL;
  const char *sizes[] = { "scalable", "512x512", "256x256", "128x128", "96x96", "64x64", "48x48" };
  for (guint i = 0; i < G_N_ELEMENTS(sizes); i++) {
    g_autofree char *f = g_strdup_printf("%s%s", icon, i ? ".png" : ".svg");
    char *p = g_build_filename(exports, "icons", "hicolor", sizes[i], "apps", f, NULL);
    if (g_file_test(p, G_FILE_TEST_EXISTS)) return p;
    g_free(p);
  }
  return NULL;
}

static void add_app(const char *id, GKeyFile *kf) {
  KApp *a = apps_find(id);
  if (a && !a->flatpak) return;   /* an apps.json entry with this id wins */
  if (!a) {
    a = g_new0(KApp, 1);
    a->id = g_strdup(id);
    a->policy_id = g_strdup(id);
    a->flatpak = TRUE;
    a->names = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
    char *exec[] = { "flatpak", "run", (char *)id, NULL };
    a->exec = g_strdupv(exec);
    char *match[] = { (char *)id, NULL };
    a->match = g_strdupv(match);
    apps_add(a);
    g_message("flatpak: %s added to Start", id);
  }
  g_free(a->name_en);
  a->name_en = g_key_file_get_string(kf, "Desktop Entry", "Name", NULL);
  if (!a->name_en) a->name_en = g_strdup(id);
  g_free(a->name_hi);
  a->name_hi = g_key_file_get_locale_string(kf, "Desktop Entry", "Name", "hi", NULL);
  g_hash_table_remove_all(a->names);
  for (guint i = 1; i < G_N_ELEMENTS(LANGS); i++) {
    g_autofree char *key = g_strdup_printf("Name[%s]", LANGS[i]);
    char *v = g_key_file_get_string(kf, "Desktop Entry", key, NULL);   /* only its own translation, no fallback */
    if (v) g_hash_table_insert(a->names, g_strdup(LANGS[i]), v);
  }
  g_autofree char *icon = g_key_file_get_string(kf, "Desktop Entry", "Icon", NULL);
  char *path = icon_path(icon);
  if (!path) {   /* the store's copy of the catalog icon */
    g_autofree char *meta = g_strdup_printf("/usr/share/khoj-os/store/meta/icons/%s.png", id);
    if (g_file_test(meta, G_FILE_TEST_EXISTS)) path = g_strdup(meta);
  }
  g_free(a->icon);
  a->icon = path ? path : g_strdup("khoj");
  a->hidden = FALSE;   /* in Start's own apps (launcher.c), not pinned to the taskbar */
}

static void scan(void) {
  load_catalog();
  g_autofree char *dir = g_build_filename(exports, "applications", NULL);
  GHashTable *seen = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, NULL);
  GDir *d = g_dir_open(dir, 0, NULL);
  for (const char *n; d && (n = g_dir_read_name(d));) {
    if (!g_str_has_suffix(n, ".desktop")) continue;
    g_autofree char *id = g_strndup(n, strlen(n) - strlen(".desktop"));
    if (!g_hash_table_contains(catalog, id)) continue;   /* only what Khoj Apps offers */
    g_autofree char *path = g_build_filename(dir, n, NULL);
    GKeyFile *kf = g_key_file_new();
    if (g_key_file_load_from_file(kf, path, G_KEY_FILE_NONE, NULL) &&
        !g_key_file_get_boolean(kf, "Desktop Entry", "NoDisplay", NULL)) {
      add_app(id, kf);
      g_hash_table_add(seen, g_strdup(id));
    }
    g_key_file_free(kf);
  }
  if (d) g_dir_close(d);
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *a = all->pdata[i];
    if (a->flatpak && !a->hidden && !g_hash_table_contains(seen, a->id)) {
      a->hidden = TRUE;
      g_message("flatpak: %s removed from Start", a->id);
    }
  }
  g_hash_table_unref(seen);
  launcher_apps_changed();
  shell_changed();
}

static gboolean rescan(gpointer d) {
  (void)d;
  again = 0;
  scan();
  return G_SOURCE_REMOVE;
}

static void changed(GFileMonitor *m, GFile *f, GFile *o, GFileMonitorEvent e, gpointer d) {
  (void)m; (void)f; (void)o; (void)e; (void)d;
  if (again) g_source_remove(again);
  again = g_timeout_add(800, rescan, NULL);   /* an install writes many files: look once it is done */
}

void flatpak_init(void) {
  const char *e = g_getenv("KHOJ_FLATPAK_EXPORTS");
  exports = g_strdup(e && *e ? e : "/var/lib/flatpak/exports/share");
  scan();
  g_autofree char *dir = g_build_filename(exports, "applications", NULL);
  GFile *f = g_file_new_for_path(dir);
  mon = g_file_monitor_directory(f, G_FILE_MONITOR_WATCH_MOVES, NULL, NULL);
  g_object_unref(f);
  if (mon) g_signal_connect(mon, "changed", G_CALLBACK(changed), NULL);
}
