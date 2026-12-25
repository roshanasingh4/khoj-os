/* khoj:// links (docs/contracts.md, "Desktop session", khoj:// links): a page in an app window can open a Khoj app,
 * optionally at a file or folder in the student's home:
 *
 *   khoj://app/<id>[?path=<path>]
 *
 * <id> is the app's id in Start (apps.json, desktop.d/apps) or its policy id (khoj-files, khoj-skills). <path> is
 * "~", "~/Downloads", "Downloads" (relative to home) or an absolute path; it is passed to the app only when it exists
 * and, with symbolic links resolved, is inside the home folder, and only to apps that are programs (not web apps).
 * Otherwise the app opens without it. The app starts as from Start: khoj-policyd is asked first.
 * The browser hands khoj: links to xdg-open, which runs khoj-url-handler.desktop: khoj-shell --open-url <url>. */
#include "shell.h"
#include <stdlib.h>
#include <string.h>

static KApp *find_app(const char *id) {
  KApp *a = apps_find(id);
  if (a) return a;
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *x = all->pdata[i];
    if (!strcmp(x->policy_id, id) && strcmp(id, "khoj-browser")) return x;
  }
  return NULL;
}

/* The path inside the home folder (newly allocated), or NULL with why. */
static char *home_path(const char *p, const char **why) {
  const char *home = g_get_home_dir();
  g_autofree char *joined = NULL;
  if (!strcmp(p, "~")) joined = g_strdup(home);
  else if (g_str_has_prefix(p, "~/")) joined = g_build_filename(home, p + 2, NULL);
  else if (g_path_is_absolute(p)) joined = g_strdup(p);
  else joined = g_build_filename(home, p, NULL);
  char *real = realpath(joined, NULL);
  g_autofree char *real_home = realpath(home, NULL);
  if (!real || !real_home) { *why = "missing"; free(real); return NULL; }
  size_t n = strlen(real_home);
  if (strncmp(real, real_home, n) || (real[n] != '/' && real[n] != '\0')) { *why = "outside home"; free(real); return NULL; }
  char *out = g_strdup(real);
  free(real);
  return out;
}

static gboolean is_web_app(const KApp *a) {
  return a->exec && a->exec[0] && !strcmp(a->exec[0], "@browser");
}

void shell_open_url(const char *url) {
  GError *err = NULL;
  g_autoptr(GUri) u = g_uri_parse(url, G_URI_FLAGS_ENCODED_QUERY, &err);
  if (!u) { g_warning("khoj-url: %s: %s", url, err->message); g_error_free(err); return; }
  const char *path = g_uri_get_path(u);
  if (g_strcmp0(g_uri_get_scheme(u), "khoj") || g_strcmp0(g_uri_get_host(u), "app") || !path || path[0] != '/' ||
      !path[1] || strchr(path + 1, '/')) {
    g_warning("khoj-url: not a khoj://app/<id> link: %s", url);
    return;
  }
  g_autofree char *id = g_uri_unescape_string(path + 1, NULL);
  KApp *a = id ? find_app(id) : NULL;
  if (!a) { g_warning("khoj-url: no app %s", id ? id : "?"); toast("alert", tr("launch_failed"), id ? id : url); return; }
  g_autofree char *want = NULL;
  const char *q = g_uri_get_query(u);
  if (q) {
    GHashTable *params = g_uri_parse_params(q, -1, "&", G_URI_PARAMS_NONE, NULL);
    if (params) {
      const char *p = g_hash_table_lookup(params, "path");
      if (p && *p) want = g_strdup(p);
      g_hash_table_unref(params);
    }
  }
  const char *why = NULL;
  g_autofree char *dir = NULL;
  if (want && is_web_app(a)) why = "web app";
  else if (want) dir = home_path(want, &why);
  g_message("khoj-url: %s -> %s path=%s%s%s", url, a->id, dir ? dir : "-", why ? " ignored: " : "", why ? why : "");
  if (dir) apps_launch_arg(a, dir); else apps_launch(a);
}
