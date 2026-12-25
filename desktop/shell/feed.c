/* What Start and the Today panel show besides apps and time (docs/contracts.md, "Desktop session", Start feed):
 * GET http://127.0.0.1:8730/api/start (khoj-web), read when Start or the Today panel opens and every 5 minutes:
 *
 *   { "continue": null | { "title", "detail", "progress": 0..1, "link": "khoj://app/..." },
 *     "homework": [ { "text", "done": bool } ], "homework_from": string|null,
 *     "recent":   [ { "app": "<Start id>", "title", "when": RFC3339, "link": "khoj://app/..." } ],
 *     "events":   [ { "date": "YYYY-MM-DD", "title", "detail", "kind": "test"|"festival"|"holiday"|"event" } ],
 *     "day_note": string|null }
 *
 * Every part is optional; a section with nothing to show is not shown. KHOJ_START_FEED=<port>/<path> points it
 * elsewhere (the CI stand-in). */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <stdlib.h>
#include <string.h>

static JsonNode *feed;
static gint64 fetched;
static gboolean asking;

static void got(int status, const char *body, gpointer d) {
  (void)d;
  asking = FALSE;
  if (status != 200) {
    if (status) g_message("feed: HTTP %d", status);
    return;
  }
  JsonParser *p = json_parser_new();
  if (json_parser_load_from_data(p, body, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    if (feed) json_node_unref(feed);
    feed = json_node_copy(json_parser_get_root(p));
    fetched = g_get_monotonic_time();
    shell_changed();
    launcher_feed_changed();
    notify_feed_changed();
  }
  g_object_unref(p);
}

void feed_refresh(gboolean force) {
  if (asking) return;
  if (!force && feed && g_get_monotonic_time() - fetched < 5 * G_TIME_SPAN_MINUTE) return;
  int port = 8730;
  const char *path = "/api/start";
  g_autofree char *own = NULL;
  const char *e = g_getenv("KHOJ_START_FEED");
  if (e && *e) {
    port = atoi(e);
    const char *slash = strchr(e, '/');
    if (slash) path = own = g_strdup(slash);
  }
  asking = TRUE;
  http_request("GET", port, path, NULL, got, NULL);
}

JsonObject *feed_object(void) { return feed ? json_node_get_object(feed) : NULL; }

JsonArray *feed_array(const char *name) {
  JsonObject *o = feed_object();
  if (!o || !json_object_has_member(o, name)) return NULL;
  JsonNode *n = json_object_get_member(o, name);
  return JSON_NODE_HOLDS_ARRAY(n) ? json_node_get_array(n) : NULL;
}

JsonObject *feed_member(const char *name) {
  JsonObject *o = feed_object();
  if (!o || !json_object_has_member(o, name)) return NULL;
  JsonNode *n = json_object_get_member(o, name);
  return JSON_NODE_HOLDS_OBJECT(n) ? json_node_get_object(n) : NULL;
}

const char *feed_string(JsonObject *o, const char *name) {
  if (!o || !json_object_has_member(o, name)) return NULL;
  JsonNode *n = json_object_get_member(o, name);
  return JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING ? json_node_get_string(n) : NULL;
}
