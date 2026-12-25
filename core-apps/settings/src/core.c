/* Settings: translations, JSON, HTTP to the local services, icons, and the shell and settings it shares. */
#include "ks.h"
#include <librsvg/rsvg.h>
#include <stdarg.h>
#include <stdlib.h>
#include <string.h>

/* ================================================================ i18n */
static JsonObject *cats[3];   /* the fallback chain: lang, (hi), en */
static char lang[8] = "en";

static const char *data_dir(void) {
  const char *d = g_getenv("KHOJ_SETTINGS_DATA");
  return d && *d ? d : "/usr/share/khoj-os/core-apps/settings";
}

static JsonObject *load_cat(const char *code) {
  g_autofree char *file = g_strdup_printf("%s.json", code);
  g_autofree char *path = g_build_filename(data_dir(), "i18n", file, NULL);
  JsonParser *p = json_parser_new();
  JsonObject *o = NULL;
  if (json_parser_load_from_file(p, path, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p)))
    o = json_object_ref(json_node_get_object(json_parser_get_root(p)));
  else g_message("i18n: no %s", path);
  g_object_unref(p);
  return o;
}

void ks_i18n_load(const char *l) {
  static const char *codes[] = { "en", "hi", "mr", "bn", "ta", "te", "gu", "kn", NULL };
  const char *want = "en";
  for (const char **c = codes; *c; c++)
    if (l && !strncmp(l, *c, 2)) want = *c;
  g_strlcpy(lang, want, sizeof lang);
  for (int i = 0; i < 3; i++) g_clear_pointer(&cats[i], json_object_unref);
  int n = 0;
  cats[n++] = load_cat(lang);
  if (!strcmp(lang, "mr") || !strcmp(lang, "gu")) cats[n++] = load_cat("hi");   /* docs/i18n.md fallback */
  if (strcmp(lang, "en")) cats[n++] = load_cat("en");
}

const char *ks_lang(void) { return lang; }

const char *T(const char *key) {
  for (int i = 0; i < 3; i++)
    if (cats[i] && json_object_has_member(cats[i], key)) return json_object_get_string_member(cats[i], key);
  return key;   /* a missing key shows as itself (docs/i18n.md) */
}

static gboolean plural_one(long n) {
  if (!strcmp(lang, "hi") || !strcmp(lang, "bn") || !strcmp(lang, "gu") || !strcmp(lang, "kn")) return n == 0 || n == 1;
  return n == 1;
}

/* the end of a {...} that starts at s (s points at '{') */
static const char *match_brace(const char *s) {
  int depth = 0;
  for (; *s; s++) {
    if (*s == '{') depth++;
    else if (*s == '}' && --depth == 0) return s;
  }
  return NULL;
}

static const char *arg(GHashTable *a, const char *name) { return a ? g_hash_table_lookup(a, name) : NULL; }

static void format_into(GString *out, const char *msg, GHashTable *args, const char *hash);

/* "{n, plural, =0 {..} one {..} other {..}}" or "{g, select, a {..} other {..}}": body is between the braces. */
static void format_choice(GString *out, const char *body, gsize len, GHashTable *args) {
  g_autofree char *b = g_strndup(body, len);
  char *c1 = strchr(b, ',');
  if (!c1) { g_string_append_printf(out, "{%s}", b); return; }
  *c1 = 0;
  char *name = g_strstrip(b);
  char *rest = c1 + 1;
  char *c2 = strchr(rest, ',');
  char *type = c2 ? (*c2 = 0, g_strstrip(rest)) : g_strstrip(rest);
  const char *val = arg(args, name);
  if (!c2) {   /* {n, number}: just the value */
    g_string_append(out, val ? val : name);
    return;
  }
  gboolean plural = !strcmp(type, "plural");
  long n = val ? strtol(val, NULL, 10) : 0;
  const char *p = c2 + 1, *chosen = NULL, *other = NULL;
  gsize chosen_len = 0, other_len = 0;
  while (*p) {
    while (*p == ' ' || *p == '\n') p++;
    const char *sel = p;
    while (*p && *p != '{' && *p != ' ') p++;
    g_autofree char *s = g_strndup(sel, (gsize)(p - sel));
    while (*p == ' ') p++;
    if (*p != '{') break;
    const char *end = match_brace(p);
    if (!end) break;
    const char *txt = p + 1;
    gsize tlen = (gsize)(end - p - 1);
    gboolean hit = FALSE;
    if (plural) {
      if (s[0] == '=' && strtol(s + 1, NULL, 10) == n) hit = TRUE;
      else if (!strcmp(s, "one") && plural_one(n) && !chosen) hit = TRUE;
    } else if (val && !strcmp(s, val)) hit = TRUE;
    if (hit && (!chosen || s[0] == '=')) { chosen = txt; chosen_len = tlen; }
    if (!strcmp(s, "other")) { other = txt; other_len = tlen; }
    p = end + 1;
  }
  if (!chosen) { chosen = other; chosen_len = other_len; }
  if (!chosen) return;
  g_autofree char *sub = g_strndup(chosen, chosen_len);
  g_autofree char *num = g_strdup_printf("%ld", n);
  format_into(out, sub, args, plural ? num : NULL);
}

static void format_into(GString *out, const char *msg, GHashTable *args, const char *hash) {
  for (const char *p = msg; *p; p++) {
    if (*p == '#' && hash) { g_string_append(out, hash); continue; }
    if (*p != '{') { g_string_append_c(out, *p); continue; }
    const char *end = match_brace(p);
    if (!end) { g_string_append(out, p); return; }
    gsize len = (gsize)(end - p - 1);
    if (memchr(p + 1, ',', len)) format_choice(out, p + 1, len, args);
    else {
      g_autofree char *name = g_strstrip(g_strndup(p + 1, len));
      const char *v = arg(args, name);
      g_string_append(out, v ? v : name);
    }
    p = end;
  }
}

char *TF(const char *key, ...) {
  GHashTable *args = g_hash_table_new(g_str_hash, g_str_equal);
  va_list ap;
  va_start(ap, key);
  const char *k;
  while ((k = va_arg(ap, const char *))) {
    const char *v = va_arg(ap, const char *);
    g_hash_table_insert(args, (gpointer)k, (gpointer)(v ? v : ""));
  }
  va_end(ap);
  GString *out = g_string_new(NULL);
  format_into(out, T(key), args, NULL);
  g_hash_table_unref(args);
  return g_string_free(out, FALSE);
}

char *ks_minutes(int m) {
  g_autofree char *h = g_strdup_printf("%d", m / 60), *mm = g_strdup_printf("%d", m % 60);
  if (m < 60) return TF("time.min", "m", mm, NULL);
  if (m % 60 == 0) return TF("time.h", "h", h, NULL);
  return TF("time.h_min", "h", h, "m", mm, NULL);
}

/* ================================================================ JSON */
const char *jstr(JsonObject *o, const char *k, const char *def) {
  if (!o || !json_object_has_member(o, k)) return def;
  JsonNode *n = json_object_get_member(o, k);
  return JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING ? json_node_get_string(n) : def;
}
gboolean jbool(JsonObject *o, const char *k, gboolean def) {
  if (!o || !json_object_has_member(o, k)) return def;
  JsonNode *n = json_object_get_member(o, k);
  return JSON_NODE_HOLDS_VALUE(n) ? json_node_get_boolean(n) : def;
}
gint64 jint(JsonObject *o, const char *k, gint64 def) {
  if (!o || !json_object_has_member(o, k)) return def;
  JsonNode *n = json_object_get_member(o, k);
  return JSON_NODE_HOLDS_VALUE(n) ? json_node_get_int(n) : def;
}
JsonObject *jobj(JsonObject *o, const char *k) {
  if (!o || !json_object_has_member(o, k)) return NULL;
  JsonNode *n = json_object_get_member(o, k);
  return JSON_NODE_HOLDS_OBJECT(n) ? json_node_get_object(n) : NULL;
}
JsonArray *jarr(JsonObject *o, const char *k) {
  if (!o || !json_object_has_member(o, k)) return NULL;
  JsonNode *n = json_object_get_member(o, k);
  return JSON_NODE_HOLDS_ARRAY(n) ? json_node_get_array(n) : NULL;
}
gboolean jnull(JsonObject *o, const char *k) {
  return !o || !json_object_has_member(o, k) || JSON_NODE_HOLDS_NULL(json_object_get_member(o, k));
}
char *jdump(JsonNode *n) {
  JsonGenerator *g = json_generator_new();
  json_generator_set_root(g, n);
  char *s = json_generator_to_data(g, NULL);
  g_object_unref(g);
  return s;
}

/* ================================================================ HTTP (as khoj-shell's http.c) */
typedef struct {
  char *method, *path, *body, *resp;
  int port, status;
  KsDone done;
  gpointer data;
} Req;

static void req_free(Req *r) {
  g_free(r->method); g_free(r->path); g_free(r->body); g_free(r->resp);
  g_free(r);
}

static void http_run(GTask *task, gpointer src, gpointer data, GCancellable *c) {
  (void)src; (void)c;
  Req *r = data;
  GSocketClient *cl = g_socket_client_new();
  g_socket_client_set_timeout(cl, 8);
  GSocketConnection *conn = g_socket_client_connect_to_host(cl, "127.0.0.1", (guint16)r->port, NULL, NULL);
  g_object_unref(cl);
  if (!conn) { g_task_return_boolean(task, TRUE); return; }
  GString *q = g_string_new(NULL);
  g_string_append_printf(q, "%s %s HTTP/1.1\r\nHost: 127.0.0.1:%d\r\nConnection: close\r\nAccept: application/json\r\n",
                         r->method, r->path, r->port);
  if (r->body) g_string_append_printf(q, "Content-Type: application/json\r\nContent-Length: %zu\r\n", strlen(r->body));
  g_string_append(q, "\r\n");
  if (r->body) g_string_append(q, r->body);
  GOutputStream *out = g_io_stream_get_output_stream(G_IO_STREAM(conn));
  GInputStream *in = g_io_stream_get_input_stream(G_IO_STREAM(conn));
  gboolean ok = g_output_stream_write_all(out, q->str, q->len, NULL, NULL, NULL);
  g_string_free(q, TRUE);
  GString *resp = g_string_new(NULL);
  if (ok) {
    char buf[8192];
    gssize n;
    while ((n = g_input_stream_read(in, buf, sizeof buf, NULL, NULL)) > 0 && resp->len < (4 << 20))
      g_string_append_len(resp, buf, n);
  }
  g_io_stream_close(G_IO_STREAM(conn), NULL, NULL);
  g_object_unref(conn);
  if (g_str_has_prefix(resp->str, "HTTP/1.")) r->status = atoi(resp->str + 9);
  const char *b = strstr(resp->str, "\r\n\r\n");
  r->resp = g_strdup(b ? b + 4 : "");
  if (strstr(resp->str, "Transfer-Encoding: chunked") || strstr(resp->str, "transfer-encoding: chunked")) {
    GString *j = g_string_new(NULL);
    const char *p = r->resp;
    while (*p) {
      long len = strtol(p, NULL, 16);
      const char *nl = strstr(p, "\r\n");
      if (len <= 0 || !nl) break;
      g_string_append_len(j, nl + 2, len);
      p = nl + 2 + len;
      if (g_str_has_prefix(p, "\r\n")) p += 2;
    }
    g_free(r->resp);
    r->resp = g_string_free(j, FALSE);
  }
  g_string_free(resp, TRUE);
  g_task_return_boolean(task, TRUE);
}

static void http_done(GObject *src, GAsyncResult *res, gpointer d) {
  (void)src; (void)d;
  Req *r = g_task_get_task_data(G_TASK(res));
  if (!r->done) return;
  JsonParser *p = json_parser_new();
  JsonObject *o = NULL;
  if (r->resp && *r->resp && json_parser_load_from_data(p, r->resp, -1, NULL) &&
      JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p)))
    o = json_node_get_object(json_parser_get_root(p));
  r->done(r->status, o, r->data);
  g_object_unref(p);
}

void ks_http(const char *method, int port, const char *path, const char *json_body, KsDone done, gpointer data) {
  Req *r = g_new0(Req, 1);
  r->method = g_strdup(method);
  r->path = g_strdup(path);
  r->body = g_strdup(json_body);
  r->port = port;
  r->done = done;
  r->data = data;
  GTask *t = g_task_new(NULL, NULL, http_done, NULL);
  g_task_set_task_data(t, r, (GDestroyNotify)req_free);
  g_task_run_in_thread(t, http_run);
  g_object_unref(t);
}

/* ================================================================ icons */
/* Abhrak's UI icons (design/desktop/2-abhrak/os.js, "UI icons"), 24 grid, 1.6 px strokes in currentColor. */
static const struct { const char *name, *body; } ICONS[] = {
  { "wifi", "<path d='M2.8 9.2a13.6 13.6 0 0 1 18.4 0'/><path d='M5.8 12.5a9.2 9.2 0 0 1 12.4 0'/><path d='M8.8 15.8a4.8 4.8 0 0 1 6.4 0'/><circle cx='12' cy='19' r='1.2' class='fill'/>" },
  { "bluetooth", "<path d='M7 7.5l10 9-5 4.5V3l5 4.5-10 9'/>" },
  { "monitor", "<rect x='3' y='4.5' width='18' height='12' rx='2'/><path d='M9 20h6M12 16.5V20'/>" },
  { "volume", "<path d='M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z'/><path d='M15 9.2a4 4 0 0 1 0 5.6'/><path d='M17.6 6.6a7.7 7.7 0 0 1 0 10.8'/>" },
  { "mute", "<path d='M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z'/><path d='M15.5 9.5l5 5M20.5 9.5l-5 5'/>" },
  { "globe", "<circle cx='12' cy='12' r='8.5'/><path d='M3.5 12h17'/><path d='M12 3.5c2.4 2.5 3.5 5.3 3.5 8.5s-1.1 6-3.5 8.5c-2.4-2.5-3.5-5.3-3.5-8.5s1.1-6 3.5-8.5z'/>" },
  { "keyboard", "<rect x='2.5' y='6' width='19' height='12' rx='2.5'/><path d='M6 9.5h1M9.5 9.5h1M13 9.5h1M16.5 9.5h1M6 12.5h1M17 12.5h1M8.5 15h7'/><path d='M10 12.5h4'/>" },
  { "access", "<circle cx='12' cy='5' r='1.8'/><path d='M5 8.5c2.3.7 4.6 1 7 1s4.7-.3 7-1'/><path d='M12 9.5v5l-3 6M12 14.5l3 6'/>" },
  { "update", "<path d='M19.5 12a7.5 7.5 0 0 1-13.4 4.6'/><path d='M4.5 12a7.5 7.5 0 0 1 13.4-4.6'/><path d='M18.5 3.5v4.2h-4.2M5.5 20.5v-4.2h4.2'/>" },
  { "shield", "<path d='M12 3l7.5 3v5.5c0 4.6-3.1 8.2-7.5 9.5-4.4-1.3-7.5-4.9-7.5-9.5V6z'/><path d='M8.8 12.2l2.2 2.2 4.4-4.6'/>" },
  { "school", "<path d='M3 9.5L12 5l9 4.5-9 4.5z'/><path d='M7 11.5v4.2c1.4 1.3 3 2 5 2s3.6-.7 5-2v-4.2'/><path d='M21 9.5v5'/>" },
  { "user", "<circle cx='12' cy='8.5' r='4'/><path d='M4.5 20.5c.8-3.8 3.8-6 7.5-6s6.7 2.2 7.5 6'/>" },
  { "users", "<circle cx='9' cy='9' r='3.4'/><path d='M3 19.5c.6-3.2 3-5 6-5s5.4 1.8 6 5'/><circle cx='16.5' cy='8' r='2.6'/><path d='M16 13.6c2.6.1 4.5 1.7 5 4.4'/>" },
  { "info", "<circle cx='12' cy='12' r='8.5'/><path d='M12 11v5.5'/><circle cx='12' cy='7.8' r='1.1' class='fill'/>" },
  { "sun", "<circle cx='12' cy='12' r='4'/><path d='M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4'/>" },
  { "moon", "<path d='M19.5 14.5A8 8 0 0 1 9.5 4.5a8 8 0 1 0 10 10z'/>" },
  { "night", "<path d='M12 3.5v1.5M4.5 12H3M21 12h-1.5M6.6 6.6l-1-1M18.4 5.6l-1 1'/><path d='M7.5 15a4.5 4.5 0 1 1 9 0'/><path d='M4 18.5h16'/>" },
  { "textsize", "<path d='M3.5 18L8 6.5 12.5 18M5 14.5h6'/><path d='M14 18l3.3-8 3.2 8M15 15.5h4.6'/>" },
  { "contrast", "<circle cx='12' cy='12' r='8.5'/><path d='M12 3.5a8.5 8.5 0 0 1 0 17z' class='fill'/>" },
  { "eye", "<path d='M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z'/><circle cx='12' cy='12' r='3'/>" },
  { "zoomin", "<circle cx='10.5' cy='10.5' r='6'/><path d='M15 15l5 5M8 10.5h5M10.5 8v5'/>" },
  { "zoomout", "<circle cx='10.5' cy='10.5' r='6'/><path d='M15 15l5 5M8 10.5h5'/>" },
  { "speaker", "<path d='M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z'/><path d='M15 9.2a4 4 0 0 1 0 5.6'/><path d='M17.6 6.6a7.7 7.7 0 0 1 0 10.8'/>" },
  { "motion", "<path d='M4 12h3M4 8h6M4 16h6'/><circle cx='16' cy='12' r='4'/>" },
  { "lock", "<rect x='5' y='10.5' width='14' height='10' rx='2.2'/><path d='M8 10.5V7.8a4 4 0 0 1 8 0v2.7'/><circle cx='12' cy='15.5' r='1.3' class='fill'/>" },
  { "unlock", "<rect x='5' y='10.5' width='14' height='10' rx='2.2'/><path d='M8 10.5V7.8a4 4 0 0 1 7.6-1.7'/><circle cx='12' cy='15.5' r='1.3' class='fill'/>" },
  { "clock", "<circle cx='12' cy='12' r='8.5'/><path d='M12 7.5V12l3 2'/>" },
  { "hourglass", "<path d='M7 3.5h10M7 20.5h10'/><path d='M8 3.5c0 4.5 8 4.5 8 8.5s-8 4-8 8.5M16 3.5c0 4.5-8 4.5-8 8.5s8 4 8 8.5'/>" },
  { "grid", "<rect x='4' y='4' width='6.5' height='6.5' rx='1.6'/><rect x='13.5' y='4' width='6.5' height='6.5' rx='1.6'/><rect x='4' y='13.5' width='6.5' height='6.5' rx='1.6'/><rect x='13.5' y='13.5' width='6.5' height='6.5' rx='1.6'/>" },
  { "search", "<circle cx='10.5' cy='10.5' r='6'/><path d='M15 15l5 5'/>" },
  { "check", "<path d='M5 12.5l4.5 4.5L19 7.5'/>" },
  { "plus", "<path d='M12 5.5v13M5.5 12h13'/>" },
  { "minus", "<path d='M5.5 12h13'/>" },
  { "right", "<path d='M9.5 6l6 6-6 6'/>" },
  { "x", "<path d='M6.5 6.5l11 11M17.5 6.5l-11 11'/>" },
  { "power", "<path d='M12 3.5v8'/><path d='M7 6.5a7.5 7.5 0 1 0 10 0'/>" },
  { "book", "<path d='M12 6.5C10 5 7 4.5 3.5 5v13c3.5-.5 6.5 0 8.5 1.5 2-1.5 5-2 8.5-1.5V5C17 4.5 14 5 12 6.5z'/><path d='M12 6.5v13'/>" },
  { "headphones", "<path d='M4.5 15v-3a7.5 7.5 0 0 1 15 0v3'/><rect x='3.5' y='14' width='4' height='6' rx='1.5'/><rect x='16.5' y='14' width='4' height='6' rx='1.5'/>" },
  { "mouse", "<rect x='7' y='3.5' width='10' height='17' rx='5'/><path d='M12 7v3'/>" },
  { "device", "<rect x='6.5' y='3.5' width='11' height='17' rx='2.5'/><path d='M10.5 17.5h3'/>" },
  { "chip", "<rect x='6.5' y='6.5' width='11' height='11' rx='2'/><path d='M9.5 3.5v3M14.5 3.5v3M9.5 17.5v3M14.5 17.5v3M3.5 9.5h3M3.5 14.5h3M17.5 9.5h3M17.5 14.5h3'/>" },
  { "disk", "<rect x='3.5' y='6' width='17' height='12' rx='2.5'/><circle cx='16.5' cy='12' r='1.2' class='fill'/><path d='M7 12h5'/>" },
  { "doc", "<path d='M6 3.5h8.5L18 7v13.5H6z'/><path d='M14 3.5V7.5h4'/><path d='M9 12h6M9 15.5h6'/>" },
  { "pin", "<rect x='3.5' y='7' width='17' height='10' rx='2.5'/><circle cx='8' cy='12' r='1.1' class='fill'/><circle cx='12' cy='12' r='1.1' class='fill'/><circle cx='16' cy='12' r='1.1' class='fill'/>" },
  { "switch", "<path d='M4 8.5h13'/><path d='M14 5l3.5 3.5L14 12'/><path d='M20 15.5H7'/><path d='M10 12l-3.5 3.5L10 19'/>" },
  { "palette", "<path d='M12 3.5a8.5 8.5 0 1 0 0 17c1.4 0 1.8-1 1.3-2-.6-1.2.1-2.5 1.5-2.5H17a3.5 3.5 0 0 0 3.5-3.5c0-5-3.8-9-8.5-9z'/><circle cx='7.8' cy='11' r='1.2' class='fill'/><circle cx='10.5' cy='7.2' r='1.2' class='fill'/><circle cx='15' cy='7.6' r='1.2' class='fill'/>" },
  { "chat", "<path d='M4.5 6.5a2.5 2.5 0 0 1 2.5-2.5h10a2.5 2.5 0 0 1 2.5 2.5v7a2.5 2.5 0 0 1-2.5 2.5H11l-4.5 4v-4h0a2 2 0 0 1-2-2z'/><path d='M8.5 9h7M8.5 12h4.5'/>" },
  { NULL, NULL }
};

static const char *icon_body(const char *name) {
  for (int i = 0; ICONS[i].name; i++)
    if (!strcmp(ICONS[i].name, name)) return ICONS[i].body;
  return ICONS[0].body;
}

#define KS_TYPE_ICON (ks_icon_widget_get_type())
G_DECLARE_FINAL_TYPE(KsIconWidget, ks_icon_widget, KS, ICON_WIDGET, GtkWidget)
struct _KsIconWidget { GtkWidget parent; char *name; int size; GdkTexture *tex; char *key; };
G_DEFINE_FINAL_TYPE(KsIconWidget, ks_icon_widget, GTK_TYPE_WIDGET)

static GdkTexture *render_icon(const char *name, int px, const GdkRGBA *c) {
  g_autofree char *hex = g_strdup_printf("#%02x%02x%02x", (int)(c->red * 255 + .5), (int)(c->green * 255 + .5),
                                         (int)(c->blue * 255 + .5));
  GString *body = g_string_new(icon_body(name));
  g_string_replace(body, "class='fill'", "fill='currentColor' stroke='none'", 0);
  g_autofree char *svg = g_strdup_printf("<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' "
                                         "stroke='currentColor' stroke-width='1.6' stroke-linecap='round' "
                                         "stroke-linejoin='round' color='%s'>%s</svg>", hex, body->str);
  g_string_free(body, TRUE);
  GString *s = g_string_new(svg);
  g_string_replace(s, "currentColor", hex, 0);
  RsvgHandle *h = rsvg_handle_new_from_data((const guint8 *)s->str, s->len, NULL);
  g_string_free(s, TRUE);
  if (!h) return NULL;
  cairo_surface_t *surf = cairo_image_surface_create(CAIRO_FORMAT_ARGB32, px, px);
  cairo_t *cr = cairo_create(surf);
  RsvgRectangle vp = { 0, 0, px, px };
  if (c->alpha < 1) cairo_push_group(cr);
  rsvg_handle_render_document(h, cr, &vp, NULL);
  if (c->alpha < 1) { cairo_pop_group_to_source(cr); cairo_paint_with_alpha(cr, c->alpha); }
  cairo_destroy(cr);
  g_object_unref(h);
  cairo_surface_flush(surf);
  GBytes *bytes = g_bytes_new(cairo_image_surface_get_data(surf),
                              (gsize)cairo_image_surface_get_stride(surf) * (gsize)px);
  GdkTexture *t = gdk_memory_texture_new(px, px, GDK_MEMORY_DEFAULT, bytes, (gsize)cairo_image_surface_get_stride(surf));
  g_bytes_unref(bytes);
  cairo_surface_destroy(surf);
  return t;
}

static void icon_snapshot(GtkWidget *w, GtkSnapshot *snap) {
  KsIconWidget *self = KS_ICON_WIDGET(w);
  GdkRGBA c;
  gtk_widget_get_color(w, &c);
  int scale = gtk_widget_get_scale_factor(w);
  int px = self->size * scale;
  g_autofree char *key = g_strdup_printf("%s/%d/%.3f/%.3f/%.3f/%.3f", self->name, px, c.red, c.green, c.blue, c.alpha);
  if (g_strcmp0(key, self->key)) {
    g_clear_object(&self->tex);
    self->tex = render_icon(self->name, px, &c);
    g_free(self->key);
    self->key = g_steal_pointer(&key);
  }
  if (!self->tex) return;
  int x = (gtk_widget_get_width(w) - self->size) / 2, y = (gtk_widget_get_height(w) - self->size) / 2;
  gtk_snapshot_append_texture(snap, self->tex, &GRAPHENE_RECT_INIT(x, y, self->size, self->size));
}

static void icon_measure(GtkWidget *w, GtkOrientation o, int for_size, int *min, int *nat, int *mb, int *nb) {
  (void)o; (void)for_size; (void)mb; (void)nb;
  *min = *nat = KS_ICON_WIDGET(w)->size;
}

static void icon_finalize(GObject *o) {
  KsIconWidget *self = KS_ICON_WIDGET(o);
  g_free(self->name); g_free(self->key); g_clear_object(&self->tex);
  G_OBJECT_CLASS(ks_icon_widget_parent_class)->finalize(o);
}

static void ks_icon_widget_class_init(KsIconWidgetClass *k) {
  GTK_WIDGET_CLASS(k)->snapshot = icon_snapshot;
  GTK_WIDGET_CLASS(k)->measure = icon_measure;
  G_OBJECT_CLASS(k)->finalize = icon_finalize;
  gtk_widget_class_set_css_name(GTK_WIDGET_CLASS(k), "ks-icon");
  gtk_widget_class_set_accessible_role(GTK_WIDGET_CLASS(k), GTK_ACCESSIBLE_ROLE_PRESENTATION);
}
static void ks_icon_widget_init(KsIconWidget *self) { (void)self; }

GtkWidget *ks_icon(const char *name, int size) {
  KsIconWidget *w = g_object_new(KS_TYPE_ICON, NULL);
  w->name = g_strdup(name);
  w->size = size;
  gtk_widget_set_valign(GTK_WIDGET(w), GTK_ALIGN_CENTER);
  return GTK_WIDGET(w);
}

void ks_icon_set(GtkWidget *icon, const char *name) {
  KsIconWidget *w = KS_ICON_WIDGET(icon);
  if (!g_strcmp0(w->name, name)) return;
  g_free(w->name);
  w->name = g_strdup(name);
  g_clear_pointer(&w->key, g_free);
  gtk_widget_queue_draw(icon);
}

/* ================================================================ shell, settings.ini, GSettings, commands */
/* fcitx5-remote would D-Bus-start a plain Fcitx5 without Khoj's defaults, which then saves an English-only profile. */
gboolean ks_fcitx_running(void) {
  GDBusConnection *bus = g_bus_get_sync(G_BUS_TYPE_SESSION, NULL, NULL);
  if (!bus) return FALSE;
  GVariant *r = g_dbus_connection_call_sync(bus, "org.freedesktop.DBus", "/org/freedesktop/DBus",
                                            "org.freedesktop.DBus", "NameHasOwner", g_variant_new("(s)", "org.fcitx.Fcitx5"),
                                            G_VARIANT_TYPE("(b)"), G_DBUS_CALL_FLAGS_NONE, 500, NULL, NULL);
  gboolean has = FALSE;
  if (r) { g_variant_get(r, "(b)", &has); g_variant_unref(r); }
  g_object_unref(bus);
  return has;
}

char *ks_run(const char *const *argv) {
  g_autofree char *out = NULL;
  int status = 0;
  if (!g_spawn_sync(NULL, (char **)argv, NULL, G_SPAWN_SEARCH_PATH | G_SPAWN_STDERR_TO_DEV_NULL, NULL, NULL, &out,
                    NULL, &status, NULL) || !g_spawn_check_wait_status(status, NULL))
    return NULL;
  return out ? g_strdup(g_strstrip(out)) : NULL;
}

void ks_spawn(const char *const *argv) {
  GError *err = NULL;
  if (!g_spawn_async(NULL, (char **)argv, NULL, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, &err)) {
    g_message("spawn %s: %s", argv[0], err->message);
    g_error_free(err);
  }
}

gboolean ks_shell(const char *cmd) {
  g_autofree char *sock = g_build_filename(g_get_user_runtime_dir(), "khoj-shell.sock", NULL);
  if (!g_file_test(sock, G_FILE_TEST_EXISTS)) return FALSE;
  GSocketClient *c = g_socket_client_new();
  GSocketAddress *a = g_unix_socket_address_new(sock);
  GSocketConnection *conn = g_socket_client_connect(c, G_SOCKET_CONNECTABLE(a), NULL, NULL);
  g_object_unref(a);
  g_object_unref(c);
  if (!conn) return FALSE;
  GOutputStream *out = g_io_stream_get_output_stream(G_IO_STREAM(conn));
  gboolean ok = g_output_stream_write_all(out, cmd, strlen(cmd), NULL, NULL, NULL);
  g_io_stream_close(G_IO_STREAM(conn), NULL, NULL);
  g_object_unref(conn);
  return ok;
}

static char *ini_path(void) {
  return g_build_filename(g_get_user_config_dir(), "khoj-desktop", "settings.ini", NULL);
}
char *ks_ini_get(const char *key) {
  GKeyFile *k = g_key_file_new();
  g_autofree char *p = ini_path();
  char *v = g_key_file_load_from_file(k, p, G_KEY_FILE_NONE, NULL) ? g_key_file_get_string(k, "desktop", key, NULL)
                                                                    : NULL;
  g_key_file_unref(k);
  return v;
}
void ks_ini_set(const char *key, const char *value) {
  GKeyFile *k = g_key_file_new();
  g_autofree char *p = ini_path();
  g_key_file_load_from_file(k, p, G_KEY_FILE_KEEP_COMMENTS, NULL);
  g_key_file_set_string(k, "desktop", key, value);
  g_autofree char *dir = g_path_get_dirname(p);
  g_mkdir_with_parents(dir, 0700);
  g_key_file_save_to_file(k, p, NULL);
  g_key_file_unref(k);
}

GSettings *ks_gs(const char *schema) {
  static GHashTable *cache;
  if (!cache) cache = g_hash_table_new(g_str_hash, g_str_equal);
  if (g_hash_table_contains(cache, schema)) return g_hash_table_lookup(cache, schema);
  GSettingsSchemaSource *src = g_settings_schema_source_get_default();
  GSettingsSchema *s = src ? g_settings_schema_source_lookup(src, schema, TRUE) : NULL;
  GSettings *g = NULL;
  if (s) { g = g_settings_new(schema); g_settings_schema_unref(s); }
  g_hash_table_insert(cache, g_strdup(schema), g);
  return g;
}
gboolean ks_gs_has(GSettings *g, const char *key) {
  if (!g) return FALSE;
  GSettingsSchema *s = NULL;
  g_object_get(g, "settings-schema", &s, NULL);
  gboolean ok = s && g_settings_schema_has_key(s, key);
  if (s) g_settings_schema_unref(s);
  return ok;
}

/* ================================================================ policyd state */
static JsonObject *state;
static GPtrArray *waiting;

JsonObject *ks_state(void) { return state; }

static void got_state(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 200 && o) {
    g_clear_pointer(&state, json_object_unref);
    state = json_object_ref(o);
  }
  GPtrArray *w = waiting;
  waiting = NULL;
  for (guint i = 0; w && i < w->len; i++) ((void (*)(void))w->pdata[i])();
  if (w) g_ptr_array_free(w, TRUE);
}

void ks_state_refresh(void (*then)(void)) {
  gboolean busy = waiting != NULL;
  if (!waiting) waiting = g_ptr_array_new();
  if (then) {
    gboolean dup = FALSE;
    for (guint i = 0; i < waiting->len; i++) if (waiting->pdata[i] == (gpointer)then) dup = TRUE;
    if (!dup) g_ptr_array_add(waiting, (gpointer)then);
  }
  if (!busy) ks_http("GET", PORT_POLICYD, "/v1/state", NULL, got_state, NULL);
}
