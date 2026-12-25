/* khoj-policyd state for the shell: language, computer time left, exam mode and whether the computer may be used
 * now. Read from GET http://127.0.0.1:8731/v1/state every 30 s (every 10 s near the end of the allowed time). */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <string.h>


static PolicyState st = { .time_left = -1, .now_allowed = TRUE, .lang = "" };
static char last_lang[3];
static int last_warn = 100000;
static guint timer;
static GHashTable *seen_events;   /* "kind at" of the events already shown */
static gboolean events_primed;    /* the first answer's old events are not shown again */

static GDateTime *time_member(JsonObject *o, const char *name) {
  if (!json_object_has_member(o, name) || json_object_get_null_member(o, name)) return NULL;
  return g_date_time_new_from_iso8601(json_object_get_string_member(o, name), NULL);
}

/* What the guardian or the school did from the dashboard, said to the student (docs/contracts.md, "Desktop session",
 * remote commands): a lock coming in a minute, the internet paused, time added. */
static void remote_notices(JsonObject *o, gboolean was_paused, GDateTime *old_lock_at) {
  (void)old_lock_at;
  /* the countdown (lockwarn.c): lock_in_seconds from khoj-policyd, else worked out from lock_at */
  int in = -1;
  if (st.lock_at && !st.locked) {
    if (st.lock_in >= 0) in = st.lock_in;
    else {
      GDateTime *now = g_date_time_new_now_utc();
      GTimeSpan left = g_date_time_difference(st.lock_at, now) / G_TIME_SPAN_SECOND;
      g_date_time_unref(now);
      in = left > 0 ? (int)left : 0;
    }
  }
  lockwarn_update(in);
  if (st.internet_paused && !was_paused && st.known) toast("lock", tr("internet_paused_title"), tr("internet_paused_body"));
  /* events: { "kind": "time_added", "at", "minutes" } */
  JsonArray *ev = json_object_has_member(o, "events") ? json_object_get_array_member(o, "events") : NULL;
  if (!seen_events) seen_events = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, NULL);
  GDateTime *now = g_date_time_new_now_utc();
  for (guint i = 0; ev && i < json_array_get_length(ev); i++) {
    JsonObject *e = json_array_get_object_element(ev, i);
    const char *kind = e ? json_object_get_string_member_with_default(e, "kind", "") : "";
    const char *at = e ? json_object_get_string_member_with_default(e, "at", "") : "";
    if (strcmp(kind, "time_added")) continue;
    g_autofree char *key = g_strdup_printf("%s %s", kind, at);
    if (g_hash_table_contains(seen_events, key)) continue;
    g_hash_table_add(seen_events, g_strdup(key));
    /* At start, only what happened in the last two minutes. */
    GDateTime *t = g_date_time_new_from_iso8601(at, NULL);
    gboolean fresh = t && g_date_time_difference(now, t) < 2 * G_TIME_SPAN_MINUTE;
    if (t) g_date_time_unref(t);
    if (events_primed || fresh) {
      int n = (int)json_object_get_int_member_with_default(e, "minutes", 0);
      if (n > 0) {
        g_autofree char *m = g_strdup_printf("%d", n);
        g_autofree char *b = trf("time_added_body", m, NULL);
        toast("clock", tr("time_added_title"), b);
      }
    }
  }
  g_date_time_unref(now);
  events_primed = TRUE;
}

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
  gboolean was_paused = st.internet_paused;
  GDateTime *old_lock_at = g_steal_pointer(&st.lock_at);
  st.locked = json_object_get_boolean_member_with_default(o, "locked", FALSE);
  if (!st.locked && json_object_has_member(o, "blocked_reason") && !json_object_get_null_member(o, "blocked_reason"))
    st.locked = !g_strcmp0(json_object_get_string_member(o, "blocked_reason"), "locked");
  st.internet_paused = json_object_get_boolean_member_with_default(o, "internet_paused", FALSE);
  st.lock_at = time_member(o, "lock_at");
  st.lock_in = json_object_has_member(o, "lock_in_seconds") && !json_object_get_null_member(o, "lock_in_seconds")
                 ? (int)json_object_get_int_member(o, "lock_in_seconds") : -1;
  g_clear_pointer(&st.student_name, g_free);
  g_clear_pointer(&st.student_class, g_free);
  g_clear_pointer(&st.student_section, g_free);
  JsonNode *sn = json_object_get_member(o, "student");
  if (sn && JSON_NODE_HOLDS_OBJECT(sn)) {
    JsonObject *so = json_node_get_object(sn);
    const char *k[] = { "name", "class", "section" };
    char **dst[] = { &st.student_name, &st.student_class, &st.student_section };
    for (int i = 0; i < 3; i++) {
      JsonNode *v = json_object_get_member(so, k[i]);
      if (!v || !JSON_NODE_HOLDS_VALUE(v)) continue;
      if (json_node_get_value_type(v) == G_TYPE_STRING && *json_node_get_string(v))
        *dst[i] = g_strdup(json_node_get_string(v));
      else if (json_node_get_value_type(v) == G_TYPE_INT64)   /* "class": 7 */
        *dst[i] = g_strdup_printf("%" G_GINT64_FORMAT, json_node_get_int(v));
    }
  }
  remote_notices(o, was_paused, old_lock_at);
  if (old_lock_at) g_date_time_unref(old_lock_at);
  st.exam_mode = FALSE;
  JsonObject *pol = json_object_has_member(o, "policy") ? json_object_get_object_member(o, "policy") : NULL;
  if (pol) st.exam_mode = json_object_get_boolean_member_with_default(pol, "exam_mode", FALSE);
  g_clear_pointer(&st.exam_until, g_date_time_unref);
  if (pol) st.exam_until = time_member(pol, "exam_until");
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
  if (st.locked) {
    lock_remote(TRUE);        /* locked from the dashboard: the guardian's PIN unlocks */
  } else if (!st.now_allowed) {
    lock_remote(FALSE);
    if (was_allowed) shell_close_panels();
    lock_show(TRUE);          /* does nothing if the time-over lock is already up */
  } else {
    lock_remote(FALSE);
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
  if (st.lock_at) secs = MIN(secs, 5);   /* a lock is coming: every 5 s (the contract), so the lock and a call-off show at once */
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
