/* Foreground app reports (docs/contracts.md, "Foreground app reports"): the app whose window is in front, posted as
 * { "source": "session", "app": id|null } to khoj-policyd's POST /v1/focus on every change and every 15 seconds,
 * so per-app minutes and limits count the app the student is using. khoj-policyd is told only an app id, never a
 * window title or an address.
 *
 * The id: the policy_id of the Khoj app the window belongs to (apps.json, "wmclass"/"match"); otherwise the window's
 * own Wayland app_id when it is a Flatpak or desktop-file id (reverse-DNS, ".desktop" dropped); otherwise null.
 * null also while the lock screen is up or no window is active.
 *
 * The answer: warning: true shows "<app>: N min left today" once per app until the warning ends; allowed: false
 * closes that app's windows and says why (khoj-policyd also runs flatpak kill for Flatpak apps). */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <stdlib.h>
#include <string.h>

static char *current;        /* the id last reported (NULL = nothing in front) */
static gboolean reported;    /* at least one report was sent */
static guint heartbeat;
static GHashTable *warned;   /* app id -> TRUE while its warning has been shown */

static gboolean reverse_dns(const char *s) {
  int dots = 0;
  if (!s || !g_ascii_isalpha(*s)) return FALSE;
  for (const char *c = s; *c; c++) {
    if (*c == '.') { if (c[1] == '.' || !c[1]) return FALSE; dots++; }
    else if (!g_ascii_isalnum(*c) && *c != '_' && *c != '-') return FALSE;
  }
  return dots >= 2;
}

/* The app id for a window's Wayland app_id (newly allocated, or NULL). */
static char *app_for(const char *app_id) {
  if (!app_id || !*app_id) return NULL;
  KApp *a = apps_for_window(app_id);
  if (a) return g_strdup(a->policy_id);
  g_autofree char *id = g_str_has_suffix(app_id, ".desktop") ? g_strndup(app_id, strlen(app_id) - 8) : g_strdup(app_id);
  return reverse_dns(id) ? g_steal_pointer(&id) : NULL;
}

static char *front_app(void) {
  if (lock_active()) return NULL;
  GPtrArray *tops = toplevels();
  for (guint i = 0; tops && i < tops->len; i++) {
    KTop *t = tops->pdata[i];
    if (t->ready && t->activated && !t->minimized) return app_for(t->app_id);
  }
  return NULL;
}

static const char *app_label(const char *id) {
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *a = all->pdata[i];
    if (!strcmp(a->policy_id, id)) return app_name(a);
  }
  return id;
}

static void close_windows_of(const char *id) {
  GPtrArray *tops = toplevels();
  for (guint i = 0; tops && i < tops->len; i++) {
    KTop *t = tops->pdata[i];
    g_autofree char *a = t->ready ? app_for(t->app_id) : NULL;
    if (a && !strcmp(a, id)) toplevel_close(t);
  }
}

static void answered(int status, const char *body, gpointer d) {
  g_autofree char *sent = d;
  if (status != 200) {
    if (status) g_message("focus: %s -> HTTP %d", sent ? sent : "null", status);
    return;
  }
  JsonParser *p = json_parser_new();
  if (!json_parser_load_from_data(p, body, -1, NULL) || !JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    g_object_unref(p);
    return;
  }
  JsonObject *o = json_node_get_object(json_parser_get_root(p));
  gboolean allowed = json_object_get_boolean_member_with_default(o, "allowed", TRUE);
  gboolean warning = json_object_get_boolean_member_with_default(o, "warning", FALSE);
  const char *reason = NULL;
  if (json_object_has_member(o, "reason") && !json_object_get_null_member(o, "reason"))
    reason = json_object_get_string_member(o, "reason");
  int left = -1;
  if (json_object_has_member(o, "minutes_left") && !json_object_get_null_member(o, "minutes_left"))
    left = (int)json_object_get_int_member(o, "minutes_left");
  g_message("focus: %s allowed=%d warning=%d reason=%s minutes_left=%d", sent ? sent : "null", allowed, warning,
            reason ? reason : "-", left);
  /* Only act on the answer for the app that is still in front. */
  if (sent && !g_strcmp0(sent, current)) {
    if (!allowed && strcmp(sent, "khoj-browser")) {   /* the browser itself: the time-over lock covers it */
      const char *why = "not_listed";
      if (reason && (!strcmp(reason, "exam_mode") || !strcmp(reason, "time_over") || !strcmp(reason, "app_limit") ||
                     !strcmp(reason, "app_hours")))
        why = reason;
      g_autofree char *t = trf("app_not_allowed", app_label(sent), NULL);
      toast("lock", t, tr(why));
      close_windows_of(sent);
      g_hash_table_remove(warned, sent);
    } else if (warning && left >= 0 && !g_hash_table_contains(warned, sent)) {
      g_hash_table_add(warned, g_strdup(sent));
      g_autofree char *m = fmt_minutes(left);
      g_autofree char *b = trf("app_minutes_left", app_label(sent), m, NULL);
      toast("clock", tr("minutes_warn"), b);
    } else if (!warning) {
      g_hash_table_remove(warned, sent);
    }
  }
  g_object_unref(p);
}

static void report(void) {
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "source");
  json_builder_add_string_value(b, "session");
  json_builder_set_member_name(b, "app");
  if (current) json_builder_add_string_value(b, current); else json_builder_add_null_value(b);
  json_builder_end_object(b);
  JsonGenerator *g = json_generator_new();
  JsonNode *root = json_builder_get_root(b);
  json_generator_set_root(g, root);
  g_autofree char *body = json_generator_to_data(g, NULL);
  json_node_unref(root);
  g_object_unref(g);
  g_object_unref(b);
  reported = TRUE;
  http_request("POST", POLICYD_PORT, "/v1/focus", body, answered, g_strdup(current));
}

static gboolean update(void) {   /* TRUE if the app in front changed (and was reported) */
  g_autofree char *now = front_app();
  if (reported && !g_strcmp0(now, current)) return FALSE;
  g_free(current);
  current = g_steal_pointer(&now);
  g_message("focus: in front %s", current ? current : "null");
  report();
  return TRUE;
}

static gboolean beat(gpointer d) {
  (void)d;
  if (!update()) report();
  return G_SOURCE_CONTINUE;
}

void focus_changed(void) {
  if (warned) update();
}

void focus_init(void) {
  warned = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, NULL);
  /* every 15 s (the contract); KHOJ_FOCUS_HEARTBEAT shortens it for the CI test */
  const char *e = g_getenv("KHOJ_FOCUS_HEARTBEAT");
  int secs = e ? atoi(e) : 0;
  if (secs < 1 || secs > 15) secs = 15;
  heartbeat = g_timeout_add_seconds(secs, beat, NULL);
  update();
}
