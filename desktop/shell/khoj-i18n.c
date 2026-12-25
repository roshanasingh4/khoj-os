/* A copy of i18n/c/khoj-i18n.c (the shell is built from desktop/ alone); i18n.yml tests the original. */
#include "khoj-i18n.h"
#include <json-glib/json-glib.h>
#include <string.h>

static const char *const codes[] = { "en", "hi", "mr", "bn", "ta", "te", "gu", "kn", NULL };
static const char *const mid_default[] = { "en", "en", "hi", "en", "en", "en", "hi", "en" };

struct KhojCatalog {
  char locale[3];
  GHashTable *msgs; /* key -> message, first locale in the chain wins */
};

const char *khoj_i18n_normalize(const char *tag) {
  if (!tag) return NULL;
  char c[3] = { 0 };
  for (int i = 0; i < 2 && tag[i]; i++) c[i] = g_ascii_tolower(tag[i]);
  if (tag[0] && tag[1] && tag[2] && !strchr("-_.@", tag[2])) return NULL;
  for (int i = 0; codes[i]; i++)
    if (!strcmp(codes[i], c)) return codes[i];
  return NULL;
}

static int code_index(const char *c) {
  for (int i = 0; codes[i]; i++)
    if (!strcmp(codes[i], c)) return i;
  return 0;
}

static gboolean load_one(GHashTable *msgs, const char *dir, const char *code, GError **error) {
  g_autofree char *path = g_strdup_printf("%s/%s.json", dir, code);
  g_autoptr(JsonParser) p = json_parser_new();
  if (!json_parser_load_from_file(p, path, error)) return FALSE;
  JsonNode *root = json_parser_get_root(p);
  if (!JSON_NODE_HOLDS_OBJECT(root)) {
    g_set_error(error, G_FILE_ERROR, G_FILE_ERROR_INVAL, "%s: not a JSON object", path);
    return FALSE;
  }
  JsonObject *o = json_node_get_object(root);
  g_autoptr(GList) members = json_object_get_members(o);
  for (GList *l = members; l; l = l->next) {
    const char *k = l->data;
    if (k[0] == '@' || g_hash_table_contains(msgs, k)) continue;
    JsonNode *v = json_object_get_member(o, k);
    if (JSON_NODE_HOLDS_VALUE(v) && json_node_get_value_type(v) == G_TYPE_STRING)
      g_hash_table_insert(msgs, g_strdup(k), g_strdup(json_node_get_string(v)));
  }
  return TRUE;
}

KhojCatalog *khoj_i18n_load(const char *dir, const char *locale, const char *fallback, GError **error) {
  const char *l = khoj_i18n_normalize(locale);
  if (!l) l = "en";
  const char *mid = khoj_i18n_normalize(fallback);
  if (!mid) mid = mid_default[code_index(l)];
  const char *chain[3] = { l, mid, "en" };
  KhojCatalog *cat = g_new0(KhojCatalog, 1);
  g_strlcpy(cat->locale, l, sizeof cat->locale);
  cat->msgs = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
  for (int i = 0; i < 3; i++) {
    if (i > 0 && !strcmp(chain[i], chain[i - 1])) continue;
    GError *e = NULL;
    if (!load_one(cat->msgs, dir, chain[i], &e)) {
      if (!strcmp(chain[i], "en")) {
        g_propagate_error(error, e);
        khoj_i18n_free(cat);
        return NULL;
      }
      g_clear_error(&e); /* a missing translation falls back */
    }
  }
  return cat;
}

void khoj_i18n_free(KhojCatalog *cat) {
  if (!cat) return;
  g_hash_table_destroy(cat->msgs);
  g_free(cat);
}

const char *khoj_i18n_locale(const KhojCatalog *cat) { return cat->locale; }

const char *khoj_i18n_get(const KhojCatalog *cat, const char *key) {
  const char *s = cat ? g_hash_table_lookup(cat->msgs, key) : NULL;
  return s ? s : key;
}

char *khoj_i18n_format(const char *msg, const char *const *args) {
  GString *out = g_string_new(NULL);
  int nargs = 0;
  while (args && args[nargs]) nargs++;
  for (const char *p = msg; *p;) {
    if (p[0] == '\'' && p[1] == '\'') {
      g_string_append_c(out, '\'');
      p += 2;
    } else if (p[0] == '\'' && (p[1] == '{' || p[1] == '}')) {
      for (p++; *p; p++) {
        if (p[0] == '\'' && p[1] == '\'') { g_string_append_c(out, '\''); p++; continue; }
        if (*p == '\'') { p++; break; }
        g_string_append_c(out, *p);
      }
    } else if (p[0] == '{' && g_ascii_isdigit(p[1]) && p[2] == '}') {
      int i = p[1] - '0';
      if (i < nargs) g_string_append(out, args[i]);
      p += 3;
    } else {
      g_string_append_c(out, *p++);
    }
  }
  return g_string_free(out, FALSE);
}

char *khoj_i18n_t(const KhojCatalog *cat, const char *key, const char *const *args) {
  return khoj_i18n_format(khoj_i18n_get(cat, key), args);
}
