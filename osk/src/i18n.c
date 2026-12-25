/* The keyboard's own words (settings, spoken key names), from <data>/i18n/<locale>.json in the shared catalog
 * format (docs/i18n.md). A key is looked up along the locale, its fallback (mr and gu fall back to Hindi) and English.
 * The keys themselves need no translation: they show the letters. */
#include "osk.h"
#include <json-glib/json-glib.h>
#include <string.h>

static GPtrArray *chain;   /* GHashTable* (key -> string), most specific first */
static char lang[8] = "en";

static GHashTable *load(const char *code) {
  g_autofree char *file = g_strdup_printf("%s.json", code);
  g_autofree char *path = g_build_filename(osk_data_dir(), "i18n", file, NULL);
  g_autoptr(JsonParser) p = json_parser_new();
  if (!json_parser_load_from_file(p, path, NULL)) return NULL;
  JsonNode *root = json_parser_get_root(p);
  if (!JSON_NODE_HOLDS_OBJECT(root)) return NULL;
  JsonObject *o = json_node_get_object(root);
  GHashTable *h = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
  GList *members = json_object_get_members(o);
  for (GList *m = members; m; m = m->next) {
    const char *k = m->data;
    if (k[0] == '@') continue;
    JsonNode *n = json_object_get_member(o, k);
    if (JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING)
      g_hash_table_insert(h, g_strdup(k), g_strdup(json_node_get_string(n)));
  }
  g_list_free(members);
  return h;
}

void i18n_load(const char *code) {
  static const char *known[] = { "en", "hi", "mr", "bn", "ta", "te", "gu", "kn", NULL };
  const char *c = "en";
  for (int i = 0; known[i]; i++)
    if (code && !strncmp(code, known[i], 2)) c = known[i];
  g_strlcpy(lang, c, sizeof lang);
  if (chain) g_ptr_array_unref(chain);
  chain = g_ptr_array_new_with_free_func((GDestroyNotify)g_hash_table_unref);
  const char *order[3] = { c, NULL, NULL };
  if (!strcmp(c, "mr") || !strcmp(c, "gu")) order[1] = "hi";
  for (int i = 0; i < 3 && order[i]; i++) {
    GHashTable *h = load(order[i]);
    if (h) g_ptr_array_add(chain, h);
  }
  if (strcmp(c, "en")) {
    GHashTable *h = load("en");
    if (h) g_ptr_array_add(chain, h);
  }
}

const char *tr(const char *key) {
  for (guint i = 0; chain && i < chain->len; i++) {
    const char *v = g_hash_table_lookup(chain->pdata[i], key);
    if (v) return v;
  }
  return key;
}

const char *ui_lang(void) { return lang; }
