/* Family profiles (docs/contracts.md, "Family profiles", desktop/): the active profile from /run/khoj/profile.json
 * (its name and time left go in the tray's time item, its name in Start), and "Switch profile" in the power menu,
 * which posts {} to khoj-profiles' POST /v1/session/end and so opens the profile picker.
 * KHOJ_PROFILE_FILE and KHOJ_PROFILES_PORT point both elsewhere (the CI stand-ins). */
#include "shell.h"
#include <stdlib.h>
#include <string.h>

static char *path, *id, *name, *kind;
static int left = -1;
static GFileMonitor *mon;

static void load(void) {
  g_clear_pointer(&id, g_free);
  g_clear_pointer(&name, g_free);
  g_clear_pointer(&kind, g_free);
  left = -1;
  JsonParser *p = json_parser_new();
  if (json_parser_load_from_file(p, path, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    JsonObject *o = json_node_get_object(json_parser_get_root(p));
    JsonNode *n = json_object_get_member(o, "profile");
    if (n && JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING) {
      id = g_strdup(json_node_get_string(n));
      const char *nm = json_object_get_string_member_with_default(o, "name", "");
      name = nm && *nm ? g_strdup(nm) : NULL;
      kind = g_strdup(json_object_get_string_member_with_default(o, "kind", "student"));
      JsonNode *t = json_object_get_member(o, "time_left_minutes");
      if (t && JSON_NODE_HOLDS_VALUE(t)) left = (int)json_node_get_int(t);
    }
  }
  g_object_unref(p);
}

static void changed(GFileMonitor *m, GFile *f, GFile *o, GFileMonitorEvent e, gpointer d) {
  (void)m; (void)f; (void)o; (void)d;
  if (e != G_FILE_MONITOR_EVENT_CHANGES_DONE_HINT && e != G_FILE_MONITOR_EVENT_CREATED &&
      e != G_FILE_MONITOR_EVENT_DELETED && e != G_FILE_MONITOR_EVENT_MOVED_IN && e != G_FILE_MONITOR_EVENT_RENAMED) return;
  g_autofree char *before = g_strdup_printf("%s|%s|%d", id ? id : "", name ? name : "", left);
  load();
  g_autofree char *after = g_strdup_printf("%s|%s|%d", id ? id : "", name ? name : "", left);
  if (strcmp(before, after)) {
    g_message("profile: %s", id ? after : "none");
    shell_changed();
  }
}

static gboolean poll(gpointer d) {   /* the time left changes without the file being replaced in place, on some writers */
  (void)d;
  changed(NULL, NULL, NULL, G_FILE_MONITOR_EVENT_CHANGES_DONE_HINT, NULL);
  return G_SOURCE_CONTINUE;
}

void profile_init(void) {
  const char *e = g_getenv("KHOJ_PROFILE_FILE");
  path = g_strdup(e && *e ? e : "/run/khoj/profile.json");
  load();
  if (id) g_message("profile: %s", id);
  GFile *f = g_file_new_for_path(path);
  mon = g_file_monitor_file(f, G_FILE_MONITOR_WATCH_MOVES, NULL, NULL);
  g_object_unref(f);
  if (mon) g_signal_connect(mon, "changed", G_CALLBACK(changed), NULL);
  g_timeout_add_seconds(30, poll, NULL);
}

gboolean profile_active(void) { return id != NULL; }

/* The name to show: the profile's own, else "Student" / "Parent corner" for the two first profiles. */
const char *profile_name(void) {
  if (!id) return NULL;
  if (name) return name;
  return !g_strcmp0(kind, "parent") ? tr("parent_corner") : tr("student");
}

int profile_time_left(void) { return id ? left : -1; }

static void ended(int status, const char *body, gpointer d) {
  (void)body; (void)d;
  g_message("profile: switch asked, HTTP %d", status);
  if (status != 202 && status != 200) toast("alert", tr("switch_failed"), "");
}

void profile_switch(void) {
  const char *e = g_getenv("KHOJ_PROFILES_PORT");
  int port = e && *e ? atoi(e) : 8740;
  const char *pp = g_getenv("KHOJ_PROFILES_PATH");
  http_request("POST", port, pp && *pp ? pp : "/v1/session/end", "{}", ended, NULL);
}
