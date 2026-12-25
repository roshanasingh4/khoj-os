/* The apps the launcher and taskbar offer (apps.json), and starting them. Every start asks khoj-policyd first:
 * GET http://127.0.0.1:8731/v1/apps/allowed?app=<policy id>. If policyd says no, or cannot be reached, the app
 * does not start and a toast says why. */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <string.h>

static GPtrArray *apps;
static char **browser_flags;

GPtrArray *apps_all(void) { return apps; }

const char *app_name(const KApp *a) {
  /* apps.json has English and Hindi names; Marathi and Gujarati fall back to Hindi, as the catalogs do. */
  const char *l = shell_lang();
  gboolean deva = !strcmp(l, "hi") || !strcmp(l, "mr") || !strcmp(l, "gu");
  return (deva && a->name_hi) ? a->name_hi : a->name_en;
}

KApp *apps_find(const char *id) {
  for (guint i = 0; apps && i < apps->len; i++) {
    KApp *a = apps->pdata[i];
    if (!strcmp(a->id, id)) return a;
  }
  return NULL;
}

KApp *apps_for_window(const char *app_id) {
  if (!app_id) return NULL;
  /* The longest matching pattern wins, so "127.0.0.1__books" beats the home window's "127.0.0.1__". */
  KApp *best = NULL;
  size_t best_len = 0;
  for (guint i = 0; apps && i < apps->len; i++) {
    KApp *a = apps->pdata[i];
    for (char **m = a->match; m && *m; m++)
      if (strstr(app_id, *m) && strlen(*m) > best_len) { best = a; best_len = strlen(*m); }
  }
  return best;
}

static char **strv_member(JsonObject *o, const char *name) {
  if (!json_object_has_member(o, name)) return NULL;
  JsonArray *arr = json_object_get_array_member(o, name);
  if (!arr) return NULL;
  guint n = json_array_get_length(arr);
  char **v = g_new0(char *, n + 1);
  for (guint i = 0; i < n; i++) v[i] = g_strdup(json_array_get_string_element(arr, i));
  return v;
}

void apps_load(const char *path) {
  apps = g_ptr_array_new();
  JsonParser *p = json_parser_new();
  GError *err = NULL;
  if (!json_parser_load_from_file(p, path, &err)) {
    g_warning("apps %s: %s", path, err->message);
    g_error_free(err);
    g_object_unref(p);
    return;
  }
  JsonObject *root = json_node_get_object(json_parser_get_root(p));
  browser_flags = strv_member(root, "browser_flags");
  /* a11y/'s flags for every Chromium window (--force-renderer-accessibility), one per line, when installed. */
  g_autofree char *extra = NULL;
  if (g_file_get_contents("/usr/share/khoj-os/a11y/browser-flags", &extra, NULL, NULL)) {
    GPtrArray *all = g_ptr_array_new();
    for (char **f = browser_flags; f && *f; f++) g_ptr_array_add(all, g_strdup(*f));
    g_auto(GStrv) lines = g_strsplit(extra, "\n", -1);
    for (char **l = lines; *l; l++) {
      g_strstrip(*l);
      if (**l == '-') g_ptr_array_add(all, g_strdup(*l));
    }
    g_ptr_array_add(all, NULL);
    g_strfreev(browser_flags);
    browser_flags = (char **)g_ptr_array_free(all, FALSE);
  }
  JsonArray *arr = json_object_get_array_member(root, "apps");
  for (guint i = 0; arr && i < json_array_get_length(arr); i++) {
    JsonObject *o = json_array_get_object_element(arr, i);
    /* "when": the app is offered only if one of these paths exists (an enabled unit, an installed service). */
    g_auto(GStrv) when = strv_member(o, "when");
    gboolean present = !when;
    for (char **w = when; w && *w && !present; w++) present = g_file_test(*w, G_FILE_TEST_EXISTS);
    if (!present) continue;
    KApp *a = g_new0(KApp, 1);
    a->id = g_strdup(json_object_get_string_member(o, "id"));
    a->policy_id = g_strdup(json_object_get_string_member_with_default(o, "policy_id", a->id));
    a->icon = g_strdup(json_object_get_string_member_with_default(o, "icon", "khoj"));
    JsonObject *name = json_object_get_object_member(o, "name");
    a->name_en = g_strdup(json_object_get_string_member_with_default(name, "en", a->id));
    a->name_hi = g_strdup(json_object_get_string_member_with_default(name, "hi", a->name_en));
    a->exec = strv_member(o, "exec");
    a->match = strv_member(o, "match");
    a->pinned = json_object_get_boolean_member_with_default(o, "pinned", FALSE);
    g_ptr_array_add(apps, a);
  }
  g_object_unref(p);
  g_message("%u apps from %s", apps->len, path);
}

static const char *browser_path(void) {
  const char *env = g_getenv("KHOJ_BROWSER");
  if (env && g_file_test(env, G_FILE_TEST_IS_EXECUTABLE)) return env;
  static const char *cands[] = { "/opt/khoj/khoj-browser", "/usr/bin/khoj-browser-stable", "/opt/khoj/chrome", NULL };
  for (const char **c = cands; *c; c++)
    if (g_file_test(*c, G_FILE_TEST_IS_EXECUTABLE)) return *c;
  return NULL;
}

static gboolean spawn(char **exec) {
  GPtrArray *argv = g_ptr_array_new();
  for (char **e = exec; e && *e; e++) {
    if (!strcmp(*e, "@browser")) {
      const char *b = browser_path();
      if (!b) { g_warning("the Khoj browser is not installed"); g_ptr_array_free(argv, TRUE); return FALSE; }
      g_ptr_array_add(argv, (gpointer)b);
      for (char **f = browser_flags; f && *f; f++) g_ptr_array_add(argv, *f);
    } else {
      g_ptr_array_add(argv, *e);
    }
  }
  g_ptr_array_add(argv, NULL);
  if (!argv->pdata[0]) { g_ptr_array_free(argv, TRUE); return FALSE; }
  GError *err = NULL;
  g_autofree char *line = g_strjoinv(" ", (char **)argv->pdata);
  g_message("start: %s", line);
  gboolean ok = g_spawn_async(NULL, (char **)argv->pdata, NULL, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, &err);
  if (!ok) { g_warning("start failed: %s", err->message); g_error_free(err); }
  g_ptr_array_free(argv, TRUE);
  return ok;
}

/* The browser and its flags, then `extra` (NULL-terminated); NULL without a browser. Free with g_strfreev. */
char **apps_browser_argv(const char *const *extra) {
  const char *b = browser_path();
  if (!b) return NULL;
  GPtrArray *a = g_ptr_array_new();
  g_ptr_array_add(a, g_strdup(b));
  for (char **f = browser_flags; f && *f; f++) g_ptr_array_add(a, g_strdup(*f));
  for (const char *const *e = extra; e && *e; e++) g_ptr_array_add(a, g_strdup(*e));
  g_ptr_array_add(a, NULL);
  return (char **)g_ptr_array_free(a, FALSE);
}

static void allowed_answer(int status, const char *body, gpointer d) {
  KApp *a = d;
  const char *reason = NULL;
  gboolean allowed = FALSE;
  JsonParser *p = json_parser_new();
  if (status == 200 && json_parser_load_from_data(p, body, -1, NULL) &&
      JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    JsonObject *o = json_node_get_object(json_parser_get_root(p));
    allowed = json_object_get_boolean_member_with_default(o, "allowed", FALSE);
    if (json_object_has_member(o, "reason") && !json_object_get_null_member(o, "reason"))
      reason = json_object_get_string_member(o, "reason");
  }
  g_message("policyd: %s (%s) -> HTTP %d allowed=%d reason=%s", a->id, a->policy_id, status, allowed,
            reason ? reason : "-");
  if (allowed) {
    /* If the app already has a window, bring it forward instead of opening another one. */
    GPtrArray *tops = toplevels();
    for (guint i = 0; tops && i < tops->len; i++) {
      KTop *t = tops->pdata[i];
      if (t->ready && apps_for_window(t->app_id) == a) {
        toplevel_activate(t);
        g_object_unref(p);
        return;
      }
    }
    if (!spawn(a->exec)) toast("alert", tr("launch_failed"), app_name(a));
  } else if (status != 200) {
    toast("alert", app_name(a), tr("policy_down"));
  } else {
    const char *why = "not_listed";
    if (reason && (!strcmp(reason, "exam_mode") || !strcmp(reason, "time_over"))) why = reason;
    toast("lock", tr("not_allowed"), tr(why));
  }
  g_object_unref(p);
}

void apps_launch(KApp *a) {
  shell_close_panels();
  g_autofree char *esc = g_uri_escape_string(a->policy_id, NULL, FALSE);
  g_autofree char *path = g_strdup_printf("/v1/apps/allowed?app=%s", esc);
  http_request("GET", 8731, path, NULL, allowed_answer, a);
}
