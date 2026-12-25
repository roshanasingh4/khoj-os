/* The screen reader switch for quick settings: a11y/'s khoj-a11y-ctl on 127.0.0.1:8751 (docs/contracts.md, "Screen
 * reader"). GET /v1/screen-reader gives { enabled, running, available, keyboard_monitor }; POST { "enabled": bool }
 * turns Orca on or off. Read when the shell starts, when quick settings opens, and after every switch. */
#include "shell.h"
#include <json-glib/json-glib.h>

#define A11Y_PORT 8751

static gboolean reached, available, enabled, busy;

gboolean screenreader_known(void) { return reached; }
gboolean screenreader_available(void) { return reached && available; }
gboolean screenreader_on(void) { return reached && enabled; }

static void got(int status, const char *body, gpointer d) {
  (void)d;
  busy = FALSE;
  if (status == 200 || status == 503) {
    JsonParser *p = json_parser_new();
    if (json_parser_load_from_data(p, body, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
      JsonObject *o = json_node_get_object(json_parser_get_root(p));
      if (json_object_has_member(o, "available")) {
        reached = TRUE;
        available = json_object_get_boolean_member(o, "available");
        enabled = json_object_get_boolean_member_with_default(o, "enabled", FALSE);
      }
    }
    g_object_unref(p);
    if (status == 503) available = FALSE;
  } else if (status == 0) {
    reached = FALSE;
  }
  shell_changed();
}

void screenreader_refresh(void) {
  if (!busy) http_request("GET", A11Y_PORT, "/v1/screen-reader", NULL, got, NULL);
}

void screenreader_set(gboolean on) {
  busy = TRUE;
  enabled = on;   /* shown at once; the answer confirms it */
  shell_changed();
  http_request("POST", A11Y_PORT, "/v1/screen-reader", on ? "{\"enabled\":true}" : "{\"enabled\":false}", got, NULL);
}

void screenreader_init(void) { screenreader_refresh(); }
