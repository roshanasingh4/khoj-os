/* khoj-policyd state for the shell: language, computer time left, exam mode and whether the computer may be used
 * now. Read from GET http://127.0.0.1:8731/v1/state every 30 s (every 10 s near the end of the allowed time). */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <string.h>


static PolicyState st = { .time_left = -1, .now_allowed = TRUE, .lang = "" };
static char last_lang[3];
static int last_warn = 100000;
static guint timer;

const PolicyState *policy(void) { return &st; }

static void schedule(void);

static void got_state(int status, const char *body, gpointer d) {
  (void)d;
  if (status != 200) {
    if (st.known) g_message("policyd: no answer (%d)", status);
    schedule();
    return;
  }
  JsonParser *p = json_parser_new();
  if (!json_parser_load_from_data(p, body, -1, NULL) || !JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    g_object_unref(p);
    schedule();
    return;
  }
  JsonObject *o = json_node_get_object(json_parser_get_root(p));
  gboolean was_allowed = st.known ? st.now_allowed : TRUE;
  st.known = TRUE;
  st.now_allowed = json_object_get_boolean_member_with_default(o, "now_allowed", TRUE);
  st.time_left = -1;
  if (json_object_has_member(o, "time_left_minutes") && !json_object_get_null_member(o, "time_left_minutes"))
    st.time_left = (int)json_object_get_int_member(o, "time_left_minutes");
  st.used_today = (int)json_object_get_int_member_with_default(o, "used_minutes_today", 0);
  g_free(st.device_name);
  st.device_name = g_strdup(json_object_get_string_member_with_default(o, "device_name", ""));
  g_clear_pointer(&st.next_change, g_date_time_unref);
  if (json_object_has_member(o, "next_change") && !json_object_get_null_member(o, "next_change"))
    st.next_change = g_date_time_new_from_iso8601(json_object_get_string_member(o, "next_change"), NULL);
  g_clear_pointer(&st.shutdown_at, g_date_time_unref);
  if (json_object_has_member(o, "shutdown_at") && !json_object_get_null_member(o, "shutdown_at"))
    st.shutdown_at = g_date_time_new_from_iso8601(json_object_get_string_member(o, "shutdown_at"), NULL);
  st.exam_mode = FALSE;
  JsonObject *pol = json_object_has_member(o, "policy") ? json_object_get_object_member(o, "policy") : NULL;
  if (pol) st.exam_mode = json_object_get_boolean_member_with_default(pol, "exam_mode", FALSE);
  static gboolean was_exam;
  if (st.exam_mode != was_exam) { was_exam = st.exam_mode; apps_exam_changed(st.exam_mode); }
  const char *lang = json_object_get_string_member_with_default(o, "language", "en");
  g_strlcpy(st.lang, lang, sizeof st.lang);
  if (strcmp(last_lang, st.lang)) {
    g_strlcpy(last_lang, st.lang, sizeof last_lang);
    if (!shell_lang_saved()) shell_set_lang(st.lang);   /* the student's own choice (Settings) wins */
  }
  g_object_unref(p);

  /* The 10, 5 and 1 minute warnings, once each. */
  if (st.time_left > 0 && st.now_allowed) {
    int marks[] = { 10, 5, 1 };
    for (int i = 0; i < 3; i++)
      if (st.time_left <= marks[i] && last_warn > marks[i]) {
        g_autofree char *t = fmt_minutes(st.time_left);
        g_autofree char *b = trf("time_left", t, NULL);
        toast("clock", tr("minutes_warn"), b);
        break;
      }
    last_warn = st.time_left;
  } else {
    last_warn = 100000;
  }
  /* Time is over: the lock screen covers everything until a guardian adds time (khoj-policyd also blocks every
   * page in the browser and powers the computer off after the grace period). */
  if (!st.now_allowed) {
    if (was_allowed) shell_close_panels();
    lock_show(TRUE);          /* does nothing if the time-over lock is already up */
  } else {
    lock_hide();              /* only takes down the time-over lock */
  }
  shell_changed();
  schedule();
}

static gboolean tick(gpointer d) {
  (void)d;
  timer = 0;
  policy_refresh();
  return G_SOURCE_REMOVE;
}

static void schedule(void) {
  if (timer) g_source_remove(timer);
  int secs = (st.time_left >= 0 && st.time_left <= 11) ? 10 : 30;
  timer = g_timeout_add_seconds(secs, tick, NULL);
}

void policy_refresh(void) {
  http_request("GET", POLICYD_PORT, "/v1/state", NULL, got_state, NULL);
}

void policy_init(void) { policy_refresh(); }

double policy_time_fraction(void) {
  if (st.time_left < 0) return 1;
  int total = st.time_left + st.used_today;
  return total > 0 ? (double)st.time_left / total : 0;
}
