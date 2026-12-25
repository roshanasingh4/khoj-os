/* The apps the launcher and taskbar offer (apps.json), and starting them. Every start asks khoj-policyd first:
 * GET http://127.0.0.1:8731/v1/apps/allowed?app=<policy id>. If policyd says no, or cannot be reached, the app
 * does not start and a toast says why. */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <string.h>

static GPtrArray *apps;
static char **browser_flags;

GPtrArray *apps_all(void) { return apps; }

const char *shell_extra_dir(void) {
  const char *e = g_getenv("KHOJ_DESKTOP_EXTRA");
  return e && *e ? e : KHOJ_DESKTOP_EXTRA_DEFAULT;
}

const char *app_name(const KApp *a) {
  const char *own = a->names ? g_hash_table_lookup(a->names, shell_lang()) : NULL;
  if (own && *own) return own;
  /* Otherwise English and Hindi; Marathi and Gujarati fall back to Hindi, as the catalogs do. */
  const char *l = shell_lang();
  gboolean deva = !strcmp(l, "hi") || !strcmp(l, "mr") || !strcmp(l, "gu");
  return (deva && a->name_hi) ? a->name_hi : a->name_en;
}

void apps_add(KApp *a) { if (apps) g_ptr_array_add(apps, a); }

char *app_tile_icon(const KApp *a) {
  if (!a) return g_strdup("tile-browser");
  if (a->icon && a->icon[0] == '/') return g_strdup(a->icon);
  return g_strdup_printf("tile-%s", a->icon);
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

static int cmp_paths(const char **a, const char **b) { return strcmp(*a, *b); }

static void load_entries(JsonArray *arr) {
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
    a->names = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
    GList *langs = name ? json_object_get_members(name) : NULL;
    for (GList *l = langs; l; l = l->next)
      g_hash_table_insert(a->names, g_strdup(l->data), g_strdup(json_object_get_string_member(name, l->data)));
    g_list_free(langs);
    a->hidden = json_object_get_boolean_member_with_default(o, "hidden", FALSE);
    a->exam_off = json_object_get_boolean_member_with_default(o, "exam_off", FALSE);
    a->exec = strv_member(o, "exec");
    a->match = strv_member(o, "match");
    a->pinned = json_object_get_boolean_member_with_default(o, "pinned", FALSE) && !a->hidden;
    a->no_taskbar = !json_object_get_boolean_member_with_default(o, "taskbar", TRUE);
    gboolean replaced = FALSE;
    for (guint j = 0; j < apps->len && !replaced; j++)
      if (!strcmp(((KApp *)apps->pdata[j])->id, a->id)) { apps->pdata[j] = a; replaced = TRUE; }
    if (!replaced) g_ptr_array_add(apps, a);
  }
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
  load_entries(json_object_get_array_member(root, "apps"));
  g_object_unref(p);
  /* Then the other components' apps (desktop.d/apps/*.json, in name order): a known id replaces that entry. */
  g_autofree char *dir = g_build_filename(shell_extra_dir(), "apps", NULL);
  GDir *d = g_dir_open(dir, 0, NULL);
  GPtrArray *files = g_ptr_array_new_with_free_func(g_free);
  for (const char *n; d && (n = g_dir_read_name(d));)
    if (g_str_has_suffix(n, ".json")) g_ptr_array_add(files, g_build_filename(dir, n, NULL));
  if (d) g_dir_close(d);
  g_ptr_array_sort(files, (GCompareFunc)cmp_paths);
  for (guint i = 0; i < files->len; i++) {
    JsonParser *xp = json_parser_new();
    GError *xe = NULL;
    if (json_parser_load_from_file(xp, files->pdata[i], &xe) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(xp))) {
      JsonObject *xr = json_node_get_object(json_parser_get_root(xp));
      if (json_object_has_member(xr, "apps")) load_entries(json_object_get_array_member(xr, "apps"));
      g_message("apps from %s", (char *)files->pdata[i]);
    } else {
      g_warning("apps %s: %s", (char *)files->pdata[i], xe ? xe->message : "not an object");
      g_clear_error(&xe);
    }
    g_object_unref(xp);
  }
  g_ptr_array_free(files, TRUE);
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

/* The student's language for the app: LANG and LANGUAGE (Marathi and Gujarati fall back to Hindi, as the
 * catalogs do), and KHOJ_LANG. */
static char **app_env(void) {
  static const struct { const char *code, *locale, *language; } L[] = {
    { "en", "en_IN.UTF-8", "en_IN:en" }, { "hi", "hi_IN.UTF-8", "hi" }, { "mr", "mr_IN.UTF-8", "mr:hi" },
    { "bn", "bn_IN.UTF-8", "bn" }, { "ta", "ta_IN.UTF-8", "ta" }, { "te", "te_IN.UTF-8", "te" },
    { "gu", "gu_IN.UTF-8", "gu:hi" }, { "kn", "kn_IN.UTF-8", "kn" },
  };
  char **env = g_get_environ();
  for (guint i = 0; i < G_N_ELEMENTS(L); i++)
    if (!strcmp(L[i].code, shell_lang())) {
      env = g_environ_setenv(env, "LANG", L[i].locale, TRUE);
      env = g_environ_setenv(env, "LANGUAGE", L[i].language, TRUE);
      env = g_environ_setenv(env, "KHOJ_LANG", L[i].code, TRUE);
    }
  return env;
}

static gboolean spawn(char **exec, const char *extra) {
  GPtrArray *argv = g_ptr_array_new();
  for (char **e = exec; e && *e; e++) {
    if (!strcmp(*e, "@browser")) {
      const char *b = browser_path();
      if (!b) { g_warning("the Khoj browser is not installed"); g_ptr_array_free(argv, TRUE); return FALSE; }
      g_ptr_array_add(argv, (gpointer)b);
      for (char **f = browser_flags; f && *f; f++) g_ptr_array_add(argv, *f);
      /* The session's theme for the pages (prefers-color-scheme) and the browser's own frame: a window opened in the
       * dark theme is dark. Chromium reads it when it starts, so windows already open keep theirs until reopened. */
      if (shell_dark()) g_ptr_array_add(argv, "--force-dark-mode");
    } else {
      g_ptr_array_add(argv, *e);
    }
  }
  if (extra && argv->len) g_ptr_array_add(argv, (gpointer)extra);
  g_ptr_array_add(argv, NULL);
  if (!argv->pdata[0]) { g_ptr_array_free(argv, TRUE); return FALSE; }
  GError *err = NULL;
  g_autofree char *line = g_strjoinv(" ", (char **)argv->pdata);
  g_message("start: %s", line);
  g_auto(GStrv) env = app_env();
  gboolean ok = g_spawn_async(NULL, (char **)argv->pdata, env, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, &err);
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
  if (shell_dark()) g_ptr_array_add(a, g_strdup("--force-dark-mode"));
  for (const char *const *e = extra; e && *e; e++) g_ptr_array_add(a, g_strdup(*e));
  g_ptr_array_add(a, NULL);
  return (char **)g_ptr_array_free(a, FALSE);
}

/* The toast's body for an app that may not open now, with the specifics the shell knows: when the exam ends
 * (policyd "exam_until", once it gives it), when the computer opens again, which rule. */
char *app_off_body(const char *name, const char *reason) {
  const PolicyState *ps = policy();
  if (reason && !strcmp(reason, "exam_mode")) {
    if (ps->exam_until) {
      GDateTime *l = g_date_time_to_local(ps->exam_until);
      g_autofree char *at = fmt_clock(l);
      g_date_time_unref(l);
      return trf("app_off_exam_at", name, at, NULL);
    }
    return trf("app_off_exam", name, NULL);
  }
  if (reason && !strcmp(reason, "time_over") && ps->next_change) {
    GDateTime *l = g_date_time_to_local(ps->next_change);
    g_autofree char *at = fmt_clock(l);
    g_date_time_unref(l);
    return trf("app_off_until", name, at, NULL);
  }
  if (reason && !strcmp(reason, "app_limit")) return trf("app_off_limit", name, NULL);
  if (reason && !strcmp(reason, "app_hours")) return g_strdup(tr("app_hours"));
  if (reason && !strcmp(reason, "time_over")) return g_strdup(tr("time_over"));
  return g_strdup(tr("not_listed"));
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
  if (allowed && a->exam_off && policy()->exam_mode) { allowed = FALSE; reason = "exam_mode"; status = 200; }
  g_autofree char *arg = g_steal_pointer(&a->pending_arg);
  if (allowed) {
    /* If the app already has a window, bring it forward instead of opening another one (not when it is asked
     * to open something). */
    GPtrArray *tops = arg ? NULL : toplevels();
    for (guint i = 0; tops && i < tops->len; i++) {
      KTop *t = tops->pdata[i];
      if (t->ready && apps_for_window(t->app_id) == a) {
        toplevel_activate(t);
        g_object_unref(p);
        return;
      }
    }
    if (!spawn(a->exec, arg)) toast("alert", tr("launch_failed"), app_name(a));
  } else if (status != 200) {
    toast("alert", app_name(a), tr("policy_down"));
  } else {
    g_autofree char *t = trf("app_not_allowed", app_name(a), NULL);
    g_autofree char *why = app_off_body(app_name(a), reason);
    toast("lock", t, why);
  }
  g_object_unref(p);
}

void apps_launch(KApp *a) {
  shell_close_panels();
  g_autofree char *esc = g_uri_escape_string(a->policy_id, NULL, FALSE);
  g_autofree char *path = g_strdup_printf("/v1/apps/allowed?app=%s", esc);
  http_request("GET", 8731, path, NULL, allowed_answer, a);
}

void apps_launch_arg(KApp *a, const char *arg) {
  g_free(a->pending_arg);
  a->pending_arg = g_strdup(arg);
  apps_launch(a);
}

void apps_exam_changed(gboolean exam) {
  if (!exam) return;
  GPtrArray *tops = toplevels();
  for (guint i = 0; tops && i < tops->len; i++) {
    KTop *t = tops->pdata[i];
    KApp *a = t->ready ? apps_for_window(t->app_id) : NULL;
    if (a && a->exam_off) {
      g_message("exam mode: closing %s", a->id);
      toplevel_close(t);
      toast("lock", app_name(a), tr("exam_mode"));
    }
  }
}
