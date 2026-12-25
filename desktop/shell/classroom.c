/* The class teacher's lock for the whole desktop. The classroom agent (127.0.0.1:8742, docs/contracts.md "Classroom
 * tools") says in GET /api/classroom/state whether the teacher has locked the class's screens ("lock": {"message"}).
 * The shell asks every 3 seconds while the agent answers (every 30 without one), and puts its lock screen up over
 * every window with the teacher's message; it lifts when the teacher unlocks. */
#include "shell.h"
#include <json-glib/json-glib.h>

#define AGENT_PORT 8742

static guint timer;
static char *class_name;   /* the teacher's class this computer is paired with ("class_name"), NULL when not */

const char *classroom_class_name(void) { return class_name; }
static void poll_state(void);

static gboolean tick(gpointer d) {
  (void)d;
  timer = 0;
  poll_state();
  return G_SOURCE_REMOVE;
}

static void got_state(int status, const char *body, gpointer d) {
  (void)d;
  gboolean reached = status == 200;
  if (reached) {
    JsonParser *p = json_parser_new();
    if (json_parser_load_from_data(p, body, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
      JsonObject *o = json_node_get_object(json_parser_get_root(p));
      g_clear_pointer(&class_name, g_free);
      const char *cn = json_object_get_boolean_member_with_default(o, "paired", FALSE)
                         ? json_object_get_string_member_with_default(o, "class_name", NULL) : NULL;
      if (cn && *cn) class_name = g_strdup(cn);
      JsonNode *lock = json_object_get_member(o, "lock");
      if (lock && JSON_NODE_HOLDS_OBJECT(lock)) {
        JsonObject *l = json_node_get_object(lock);
        const char *m = json_object_has_member(l, "message") ? json_object_get_string_member(l, "message") : NULL;
        lock_teacher(m ? m : "");
      } else {
        lock_teacher(NULL);
      }
    }
    g_object_unref(p);
  }
  /* No agent (not a school PC, or it is restarting): a teacher's lock lifts only when the agent says so. */
  timer = g_timeout_add_seconds(reached ? 3 : 30, tick, NULL);
}

static void poll_state(void) { http_request("GET", AGENT_PORT, "/api/classroom/state", NULL, got_state, NULL); }

void classroom_init(void) { poll_state(); }
