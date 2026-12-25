/* Layouts: <data>/layouts/index.json (the languages in the order of docs/i18n.md, layouts to Fcitx5 input methods)
 * and one <id>.json per layout, written by osk/layouts/gen-layouts.py. */
#include "osk.h"
#include <json-glib/json-glib.h>
#include <string.h>

static GHashTable *by_id;      /* id -> Layout* */
static GPtrArray *lang_list;   /* Lang* */
static GHashTable *im_map;     /* layout id -> input method */

static char *str(JsonObject *o, const char *m) {
  if (!json_object_has_member(o, m)) return NULL;
  JsonNode *n = json_object_get_member(o, m);
  if (JSON_NODE_HOLDS_NULL(n) || json_node_get_value_type(n) != G_TYPE_STRING) return NULL;
  return g_strdup(json_node_get_string(n));
}

static GHashTable *charset(const char *s) {
  GHashTable *h = g_hash_table_new(g_direct_hash, g_direct_equal);
  for (const char *p = s; p && *p; p = g_utf8_next_char(p))
    g_hash_table_add(h, GINT_TO_POINTER(g_utf8_get_char(p)));
  return h;
}

static Key *parse_key(JsonObject *o) {
  Key *k = g_new0(Key, 1);
  if (json_object_has_member(o, "gap")) {
    k->gap = TRUE;
    k->w = json_object_get_double_member(o, "gap");
    return k;
  }
  k->id = str(o, "id");
  k->text = str(o, "t");
  k->label = str(o, "l");
  k->sign = str(o, "m");
  k->sign_label = str(o, "ml");
  k->shift = str(o, "s");
  k->shift_desc = str(o, "sn");
  k->legend = str(o, "g");
  k->action = str(o, "a");
  k->cls = str(o, "c");
  k->desc = str(o, "n");
  k->native = str(o, "nt");
  k->native_label = str(o, "nl");
  k->w = json_object_has_member(o, "w") ? json_object_get_double_member(o, "w") : 1.0;
  k->end = json_object_has_member(o, "end") && json_object_get_boolean_member(o, "end");
  k->blank = json_object_has_member(o, "blank") && json_object_get_boolean_member(o, "blank");
  if (!k->id) k->id = g_strdup(k->text ? k->text : "?");
  return k;
}

static Layout *parse_layout(const char *path) {
  g_autoptr(JsonParser) p = json_parser_new();
  GError *err = NULL;
  if (!json_parser_load_from_file(p, path, &err)) {
    g_warning("layout %s: %s", path, err->message);
    g_error_free(err);
    return NULL;
  }
  JsonObject *o = json_node_get_object(json_parser_get_root(p));
  Layout *l = g_new0(Layout, 1);
  l->id = str(o, "id");
  l->lang = str(o, "lang");
  l->style = str(o, "style");
  l->name = str(o, "name");
  l->short_name = str(o, "short");
  l->script = str(o, "script");
  l->font = str(o, "font");
  l->letters = str(o, "letters");
  l->halant = str(o, "halant");
  l->digits = str(o, "digits");
  JsonNode *cn = json_object_get_member(o, "classes");
  if (cn && JSON_NODE_HOLDS_OBJECT(cn)) {
    JsonObject *c = json_node_get_object(cn);
    g_autofree char *cons = str(c, "consonant"), *sign = str(c, "sign"), *nukta = str(c, "nukta");
    l->consonants = charset(cons);
    l->signs = charset(sign);
    l->nuktas = charset(nukta);
  }
  l->pages = g_ptr_array_new();
  JsonArray *pages = json_object_get_array_member(o, "pages");
  for (guint i = 0; i < json_array_get_length(pages); i++) {
    JsonObject *po = json_array_get_object_element(pages, i);
    Page *pg = g_new0(Page, 1);
    pg->id = str(po, "id");
    pg->rows = g_ptr_array_new();
    JsonArray *rows = json_object_get_array_member(po, "rows");
    for (guint r = 0; r < json_array_get_length(rows); r++) {
      JsonObject *ro = json_array_get_object_element(rows, r);
      Row *row = g_new0(Row, 1);
      row->numrow = json_object_has_member(ro, "numrow") && json_object_get_boolean_member(ro, "numrow");
      row->keys = g_ptr_array_new();
      JsonArray *keys = json_object_get_array_member(ro, "keys");
      for (guint k = 0; k < json_array_get_length(keys); k++)
        g_ptr_array_add(row->keys, parse_key(json_array_get_object_element(keys, k)));
      g_ptr_array_add(pg->rows, row);
    }
    g_ptr_array_add(l->pages, pg);
  }
  return l;
}

gboolean layouts_load(void) {
  by_id = g_hash_table_new(g_str_hash, g_str_equal);
  lang_list = g_ptr_array_new();
  im_map = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
  g_autofree char *dir = g_build_filename(osk_data_dir(), "layouts", NULL);
  g_autofree char *index = g_build_filename(dir, "index.json", NULL);
  g_autoptr(JsonParser) p = json_parser_new();
  GError *err = NULL;
  if (!json_parser_load_from_file(p, index, &err)) {
    g_warning("layouts: %s", err->message);
    g_error_free(err);
    return FALSE;
  }
  JsonObject *o = json_node_get_object(json_parser_get_root(p));
  JsonObject *im = json_object_get_object_member(o, "im");
  GList *members = json_object_get_members(im);
  for (GList *m = members; m; m = m->next)
    g_hash_table_insert(im_map, g_strdup(m->data), g_strdup(json_object_get_string_member(im, m->data)));
  g_list_free(members);
  JsonArray *langs_a = json_object_get_array_member(o, "languages");
  for (guint i = 0; i < json_array_get_length(langs_a); i++) {
    JsonObject *lo = json_array_get_object_element(langs_a, i);
    Lang *lg = g_new0(Lang, 1);
    lg->code = str(lo, "code");
    lg->name = str(lo, "name");
    lg->short_name = str(lo, "short");
    lg->script = str(lo, "script");
    lg->font = str(lo, "font");
    lg->layouts = g_ptr_array_new_with_free_func(g_free);
    JsonArray *ids = json_object_get_array_member(lo, "layouts");
    for (guint j = 0; j < json_array_get_length(ids); j++) {
      const char *id = json_array_get_string_element(ids, j);
      g_autofree char *file = g_strdup_printf("%s.json", id);
      g_autofree char *path = g_build_filename(dir, file, NULL);
      Layout *l = parse_layout(path);
      if (!l) continue;
      l->im = g_strdup(g_hash_table_lookup(im_map, id));
      g_hash_table_insert(by_id, l->id, l);
      g_ptr_array_add(lg->layouts, g_strdup(id));
    }
    g_ptr_array_add(lang_list, lg);
  }
  g_message("layouts: %u for %u languages", g_hash_table_size(by_id), lang_list->len);
  return g_hash_table_size(by_id) > 0;
}

Layout *layout_get(const char *id) { return id && by_id ? g_hash_table_lookup(by_id, id) : NULL; }
GPtrArray *langs(void) { return lang_list; }

Lang *lang_get(const char *code) {
  for (guint i = 0; lang_list && code && i < lang_list->len; i++)
    if (!strcmp(((Lang *)lang_list->pdata[i])->code, code)) return lang_list->pdata[i];
  return NULL;
}

/* The first layout (in the order of index.json) that uses this input method. */
const char *layout_for_im(const char *im) {
  for (guint i = 0; im && lang_list && i < lang_list->len; i++) {
    Lang *lg = lang_list->pdata[i];
    for (guint j = 0; j < lg->layouts->len; j++) {
      Layout *l = layout_get(lg->layouts->pdata[j]);
      if (l && l->im && !strcmp(l->im, im)) return l->id;
    }
  }
  return NULL;
}

char *layout_preferred(const char *code) {
  Lang *lg = lang_get(code);
  if (!lg || !lg->layouts->len) return NULL;
  const char *styles = settings()->styles ? settings()->styles : "";
  g_auto(GStrv) parts = g_strsplit(styles, ",", -1);
  for (int i = 0; parts[i]; i++) {
    g_auto(GStrv) kv = g_strsplit(parts[i], "=", 2);
    if (kv[0] && kv[1] && !strcmp(kv[0], code)) {
      g_autofree char *id = g_strdup_printf("%s-%s", code, kv[1]);
      if (layout_get(id)) return g_strdup(id);
    }
  }
  return g_strdup(lg->layouts->pdata[0]);
}

Page *layout_page(Layout *l, const char *id) {
  for (guint i = 0; l && i < l->pages->len; i++)
    if (!g_strcmp0(((Page *)l->pages->pdata[i])->id, id)) return l->pages->pdata[i];
  return l && l->pages->len ? l->pages->pdata[0] : NULL;
}
