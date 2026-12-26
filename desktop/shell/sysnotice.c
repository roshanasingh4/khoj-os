/* System notices from root services (docs/contracts.md, "Lab mode, notices and recovery"): lab/ writes one JSON file
 * per notice in /run/khoj-notify/ (a rollback, a lab reset, the UPS, USB copies) and removes it when the notice is
 * over: { id, kind info|warn|error, title {en, hi, ...}, body {...}, created, timeout_ms }. Each is shown once per
 * id and created, as a normal notification in the student's language (the file's own text in that language, else
 * Hindi for Marathi and Gujarati, else English), and taken away when its file goes. timeout_ms 0: it stays up until
 * then. The folder is read every 2 seconds (it may not exist yet) and watched. KHOJ_NOTIFY_DIR points elsewhere (CI). */
#include "shell.h"
#include <string.h>

typedef struct { char *key, *title, *body; } Shown;
static char *dir;
static GHashTable *shown;   /* file name -> Shown */

static void shown_free(gpointer p) {
  Shown *s = p;
  g_free(s->key); g_free(s->title); g_free(s->body); g_free(s);
}

static char *pick(JsonObject *o, const char *member) {
  JsonNode *n = json_object_get_member(o, member);
  if (!n) return NULL;
  if (JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING) return g_strdup(json_node_get_string(n));
  if (!JSON_NODE_HOLDS_OBJECT(n)) return NULL;
  JsonObject *t = json_node_get_object(n);
  const char *l = shell_lang();
  const char *order[] = { l, (!strcmp(l, "mr") || !strcmp(l, "gu")) ? "hi" : "en", "en", "hi" };
  for (guint i = 0; i < G_N_ELEMENTS(order); i++) {
    const char *v = json_object_get_string_member_with_default(t, order[i], NULL);
    if (v && *v) return g_strdup(v);
  }
  return NULL;
}

static void show(const char *name, const char *path) {
  JsonParser *p = json_parser_new();
  if (!json_parser_load_from_file(p, path, NULL) || !JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    g_object_unref(p);
    return;   /* malformed or half written: skipped, as khoj-web does */
  }
  JsonObject *o = json_node_get_object(json_parser_get_root(p));
  const char *id = json_object_get_string_member_with_default(o, "id", NULL);
  const char *created = json_object_get_string_member_with_default(o, "created", "");
  g_autofree char *key = g_strdup_printf("%s|%s", id ? id : name, created);
  Shown *old = g_hash_table_lookup(shown, name);
  if (old && !strcmp(old->key, key)) { g_object_unref(p); return; }
  g_autofree char *title = pick(o, "title");
  if (!title || !*title) { g_object_unref(p); return; }
  char *body = pick(o, "body");
  const char *kind = json_object_get_string_member_with_default(o, "kind", "info");
  gint64 ms = json_object_get_int_member_with_default(o, "timeout_ms", 0);
  if (old) notify_remove(old->title, old->body);
  gboolean alert = !g_strcmp0(kind, "warn") || !g_strcmp0(kind, "error");
  g_message("sysnotice: %s (%s)", id ? id : name, kind);
  notify_hold(alert ? "alert" : "bell", tr("khoj_os"), title, body, alert, ms > 0 ? (int)((ms + 999) / 1000) : -1);
  Shown *s = g_new0(Shown, 1);
  s->key = g_strdup(key);
  s->title = g_strdup(title);
  s->body = body;
  g_hash_table_replace(shown, g_strdup(name), s);
  g_object_unref(p);
}

static gboolean scan(gpointer d) {
  (void)d;
  GHashTable *seen = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, NULL);
  GDir *dd = g_dir_open(dir, 0, NULL);
  for (const char *n; dd && (n = g_dir_read_name(dd));) {
    if (!g_str_has_suffix(n, ".json")) continue;
    g_autofree char *path = g_build_filename(dir, n, NULL);
    show(n, path);
    g_hash_table_add(seen, g_strdup(n));
  }
  if (dd) g_dir_close(dd);
  GHashTableIter it;
  gpointer k, v;
  g_hash_table_iter_init(&it, shown);
  while (g_hash_table_iter_next(&it, &k, &v)) {
    if (g_hash_table_contains(seen, k)) continue;
    Shown *s = v;
    g_message("sysnotice: %s over", (char *)k);
    notify_remove(s->title, s->body);
    g_hash_table_iter_remove(&it);
  }
  g_hash_table_unref(seen);
  return G_SOURCE_CONTINUE;
}

void sysnotice_init(void) {
  const char *e = g_getenv("KHOJ_NOTIFY_DIR");
  dir = g_strdup(e && *e ? e : "/run/khoj-notify");
  shown = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, shown_free);
  scan(NULL);
  g_timeout_add_seconds(2, scan, NULL);
}
