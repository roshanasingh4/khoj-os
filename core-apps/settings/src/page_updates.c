/* Software updates: what khoj-update is doing, the version, when it last checked, and (behind the guardian PIN) the
 * channel, pausing and night-only downloads. Reads GET /v1/update from khoj-policyd (with checked_at, the last
 * finished check, in UTC); until policyd has it, /run/khoj-update/status.json and the policy in /v1/state.
 * "Check for updates" is POST /v1/update/check on policyd (no PIN): 202 started, 409 updates_paused, 429
 * rate_limited (within a minute of the last check), 503 update_unavailable (docs/contracts.md, "Core apps"). */
#include "ks.h"
#include <string.h>

static KsPage *pg;
static GtkWidget *r_version, *r_checked, *r_channel, *r_pause, *r_night, *g_rules, *change_btn;
static gboolean updating, have_api = TRUE;
static char *state_now, *checked_now, *hero_now;
static gint64 asked_at;       /* when a check started here was accepted (monotonic), 0 when none is waiting */
static char *asked_checked;   /* checked_at then: the check is done when it changes */

static const char *CHANNELS[] = { "stable", "beta", "canary", NULL };

static JsonObject *read_status_file(void) {
  const char *p = g_getenv("KHOJ_UPDATE_STATUS");
  g_autofree char *raw = NULL;
  if (!g_file_get_contents(p && *p ? p : "/run/khoj-update/status.json", &raw, NULL, NULL)) return NULL;
  JsonParser *jp = json_parser_new();
  JsonObject *o = NULL;
  if (json_parser_load_from_data(jp, raw, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(jp)))
    o = json_object_ref(json_node_get_object(json_parser_get_root(jp)));
  g_object_unref(jp);
  return o;
}

/* How long ago an RFC 3339 time was; -1 when it is not one. A time a little ahead (clocks) counts as just now. */
static GTimeSpan ago(const char *rfc3339, GDateTime **local) {
  GDateTime *t = rfc3339 ? g_date_time_new_from_iso8601(rfc3339, NULL) : NULL;
  if (!t) return -1;
  GDateTime *now = g_date_time_new_now_utc();
  GTimeSpan a = MAX(0, g_date_time_difference(now, t));
  if (local) *local = g_date_time_to_local(t);
  g_date_time_unref(t);
  g_date_time_unref(now);
  return a;
}

/* The row's short form: "20 minutes ago", or the date. */
static char *when(const char *rfc3339) {
  GDateTime *l = NULL;
  GTimeSpan a = ago(rfc3339, &l);
  if (a < 0) return NULL;
  g_autofree char *n = NULL;
  char *out;
  if (a < 2 * G_TIME_SPAN_MINUTE) out = g_strdup(T("time.just_now"));
  else if (a < G_TIME_SPAN_HOUR) { n = g_strdup_printf("%d", (int)(a / G_TIME_SPAN_MINUTE)); out = TF("time.min_ago", "n", n, NULL); }
  else if (a < G_TIME_SPAN_DAY) { n = g_strdup_printf("%d", (int)(a / G_TIME_SPAN_HOUR)); out = TF("time.h_ago", "n", n, NULL); }
  else out = g_date_time_format(l, "%d-%m-%Y");
  g_date_time_unref(l);
  return out;
}

/* The hero's sentence: "Last checked 20 minutes ago", whole in each language (docs/i18n.md). */
static char *checked_line(const char *rfc3339) {
  GDateTime *l = NULL;
  GTimeSpan a = ago(rfc3339, &l);
  if (a < 0) return g_strdup(T("upd.checked_never"));
  g_autofree char *n = NULL;
  char *out;
  if (a < 2 * G_TIME_SPAN_MINUTE) out = g_strdup(T("upd.checked_now"));
  else if (a < G_TIME_SPAN_HOUR) { n = g_strdup_printf("%d", (int)(a / G_TIME_SPAN_MINUTE)); out = TF("upd.checked_min", "n", n, NULL); }
  else if (a < G_TIME_SPAN_DAY) { n = g_strdup_printf("%d", (int)(a / G_TIME_SPAN_HOUR)); out = TF("upd.checked_h", "n", n, NULL); }
  else if (a < 7 * G_TIME_SPAN_DAY) { n = g_strdup_printf("%d", (int)(a / G_TIME_SPAN_DAY)); out = TF("upd.checked_d", "n", n, NULL); }
  else {
    g_autofree char *d = g_date_time_format(l, "%d-%m-%Y");
    out = TF("upd.checked_on", "date", d, NULL);
  }
  g_date_time_unref(l);
  return out;
}

static void hero(const char *title, const char *sub, const char *button) {
  ks_hero_set(pg, "update", title, sub, button);
  g_autofree char *now = g_strdup_printf("%s | %s | %s", title, sub ? sub : "", button ? button : "");
  if (g_strcmp0(now, hero_now)) {   /* logged when it changes: core-apps.yml reads it */
    g_message("updates: %s", now);
    g_free(hero_now);
    hero_now = g_strdup(now);
  }
}

static void show(JsonObject *u, JsonObject *st) {
  if (!pg) return;
  const char *state = jstr(st, "state", "idle");
  const char *ver = jstr(st, "booted_version", NULL);
  const char *staged = jstr(st, "staged_version", NULL);
  const char *checked = jstr(u, "checked_at", jstr(st, "checked_at", NULL));
  gboolean paused = jbool(u, "paused", jbool(st, "paused", FALSE));
  g_free(state_now);
  state_now = g_strdup(state);
  g_free(checked_now);
  checked_now = g_strdup(checked);
  /* A check asked for here shows as checking from the 202 until it finished (checked_at changed), khoj-update moved
   * on (downloading...), or two minutes passed. */
  if (asked_at && (g_strcmp0(checked, asked_checked) || g_get_monotonic_time() - asked_at > 2 * G_TIME_SPAN_MINUTE ||
                   (strcmp(state, "idle") && strcmp(state, "checking"))))
    asked_at = 0;
  g_autofree char *ago_short = when(checked);
  g_autofree char *line = checked_line(checked);
  g_autofree char *ver_line = ver ? TF("upd.version_line", "v", ver, NULL) : NULL;
  if (!st && !asked_at) hero(T("upd.unknown"), T("upd.unknown_sub"), T("upd.check"));
  else if (paused || !strcmp(state, "paused")) hero(T("upd.paused"), T("upd.paused_sub"), NULL);
  else if (asked_at || !strcmp(state, "checking")) hero(T("upd.checking"), ver_line, NULL);
  else if (!strcmp(state, "downloading")) hero(T("upd.downloading"), T("upd.keep_working"), NULL);
  else if (!strcmp(state, "staging")) hero(T("upd.staging"), T("upd.keep_working"), NULL);
  else if (!strcmp(state, "staged")) {
    g_autofree char *s = TF("upd.staged_sub", "v", staged ? staged : "", NULL);
    hero(T("upd.staged"), s, T("upd.restart"));
  } else if (!strcmp(state, "rebooting")) hero(T("upd.rebooting"), NULL, NULL);
  else if (!strcmp(state, "rolled_back")) hero(T("upd.rolled_back"), T("upd.rolled_back_sub"), T("upd.check"));
  else if (!strcmp(state, "error")) hero(T("upd.error"), T("upd.error_sub"), T("upd.check"));
  else hero(T("upd.uptodate"), line, T("upd.check"));
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_version), ver ? ver : T("upd.version_unknown"));
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_checked), ago_short ? ago_short : T("upd.never"));

  const char *ch = jstr(u, "channel", jstr(st, "channel", "stable"));
  updating = TRUE;
  for (int i = 0; CHANNELS[i]; i++)
    if (!strcmp(CHANNELS[i], ch)) adw_combo_row_set_selected(ADW_COMBO_ROW(r_channel), (guint)i);
  adw_switch_row_set_active(ADW_SWITCH_ROW(r_pause), paused);
  adw_switch_row_set_active(ADW_SWITCH_ROW(r_night), jbool(u, "night_only", FALSE));
  updating = FALSE;
  gboolean open = ks_pin() != NULL;
  gtk_widget_set_sensitive(r_channel, open);
  gtk_widget_set_sensitive(r_pause, open);
  gtk_widget_set_sensitive(r_night, open);
  gtk_button_set_label(GTK_BUTTON(change_btn), T(open ? "pin.lock_now" : "upd.change"));
}

static void got_update(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 200 && o) {
    have_api = TRUE;
    show(o, jobj(o, "status"));
    return;
  }
  /* Older policyd: the status file and the policy fields. */
  have_api = FALSE;
  JsonObject *st = read_status_file();
  JsonObject *pol = jobj(ks_state(), "policy");
  JsonObject *u = json_object_new();
  json_object_set_string_member(u, "channel", jstr(pol, "update_channel", jstr(st, "channel", "stable")));
  json_object_set_boolean_member(u, "paused", jbool(pol, "updates_paused", FALSE));
  json_object_set_boolean_member(u, "night_only", jbool(pol, "update_night_only", FALSE));
  show(u, st);
  json_object_unref(u);
  if (st) json_object_unref(st);
}

static void reload(void) { ks_http("GET", PORT_POLICYD, "/v1/update", NULL, got_update, NULL); }

static void saved(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 200 || status == 204) ks_toast(T("common.saved"));
  else { g_autofree char *e = ks_error_text(status, o); ks_toast(e); }
  ks_state_refresh(reload);
}

/* PUT /v1/update; with an older policyd, the same fields through PUT /v1/policy (only on a computer that is not
 * linked to a dashboard). */
static void put_update(const char *field, JsonNode *value) {
  if (!ks_pin()) return;
  if (have_api) {
    JsonObject *o = json_object_new();
    json_object_set_member(o, field, value);
    JsonNode *n = json_node_init_object(json_node_alloc(), o);
    g_autofree char *extra = jdump(n);
    json_node_unref(n);
    json_object_unref(o);
    g_autofree char *body = ks_pin_body(extra);
    ks_http("PUT", PORT_POLICYD, "/v1/update", body, saved, NULL);
    return;
  }
  JsonObject *pol = jobj(ks_state(), "policy");
  if (!pol) { json_node_unref(value); return; }
  const char *pf = !strcmp(field, "channel") ? "update_channel" : !strcmp(field, "paused") ? "updates_paused"
                                                                                           : "update_night_only";
  JsonNode *pn = json_node_init_object(json_node_alloc(), pol);
  JsonNode *copy = json_node_copy(pn);
  json_node_unref(pn);
  json_object_set_member(json_node_get_object(copy), pf, value);
  JsonObject *wrap = json_object_new();
  json_object_set_member(wrap, "policy", copy);
  JsonNode *wn = json_node_init_object(json_node_alloc(), wrap);
  g_autofree char *extra = jdump(wn);
  json_node_unref(wn);
  json_object_unref(wrap);
  g_autofree char *body = ks_pin_body(extra);
  ks_http("PUT", PORT_POLICYD, "/v1/policy", body, saved, NULL);
}

static void on_channel(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps; (void)d;
  if (updating) return;
  guint i = adw_combo_row_get_selected(ADW_COMBO_ROW(o));
  if (i > 2) return;
  JsonNode *v = json_node_alloc();
  json_node_init_string(v, CHANNELS[i]);
  put_update("channel", v);
}
static void on_bool(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps;
  if (updating) return;
  JsonNode *v = json_node_alloc();
  json_node_init_boolean(v, adw_switch_row_get_active(ADW_SWITCH_ROW(o)));
  put_update(d, v);
}

static void unlocked(void) { reload(); }
static void on_change(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (ks_pin()) { ks_pin_forget(); return; }
  ks_pin_ask(unlocked);
}

/* The answer to "Check for updates", in plain words. */
static void asked(int status, JsonObject *o, gpointer d) {
  (void)d;
  const char *code = jstr(o, "error", "");
  g_message("updates: check answered %d %s", status, code);
  if (status == 202) {
    asked_at = g_get_monotonic_time();
    g_free(asked_checked);
    asked_checked = g_strdup(checked_now);
  } else {
    const char *say = status == 409 && !strcmp(code, "updates_paused") ? T("upd.paused")
                    : status == 429 ? T("upd.check_wait")
                    : T("upd.check_unavailable");   /* 503 update_unavailable, policyd not answering, anything else */
    g_message("updates: said %s", say);
    ks_toast(say);
  }
  reload();
}

void updates_check(void) { ks_http("POST", PORT_POLICYD, "/v1/update/check", "{}", asked, NULL); }

static void restart_ok(GtkWidget *extra, gpointer d) {
  (void)extra; (void)d;
  ks_http("POST", PORT_WEB, "/api/system/power", "{\"action\":\"reboot\"}", NULL, NULL);
}

static void on_hero(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (!g_strcmp0(state_now, "staged")) {
    ks_confirm(T("upd.restart_title"), T("upd.restart_body"), T("upd.restart"), FALSE, NULL, restart_ok, NULL);
    return;
  }
  updates_check();
}

/* beta/'s pages on 127.0.0.1:8756 (docs/contracts.md, "Beta programme"): the full update page (channel, health
 * counts) and Send feedback. They open as app windows through the shell (core-apps.json: beta-updates, feedback). */
#define BETA_OPEN "/usr/lib/khoj-os/beta/khoj-beta-open"
static void open_beta(GtkButton *b, gpointer d) {
  (void)b;
  const char *what = d;   /* "updates" or "feedback" */
  g_autofree char *cmd = g_strdup_printf("launch:%s", !strcmp(what, "updates") ? "beta-updates" : "feedback");
  if (ks_shell(cmd)) return;
  const char *argv[] = { BETA_OPEN, what, NULL };
  ks_spawn(argv);
}
static void beta_row(GtkWidget *g, const char *icon, const char *title, const char *sub, const char *what) {
  GtkWidget *r = ks_row(g, icon, T(title), T(sub));
  GtkWidget *b = ks_button(T("upd.open"), FALSE);
  gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
  g_signal_connect(b, "clicked", G_CALLBACK(open_beta), (gpointer)what);
  adw_action_row_add_suffix(ADW_ACTION_ROW(r), b);
  adw_action_row_set_activatable_widget(ADW_ACTION_ROW(r), b);
}

GtkWidget *updates_build(void) {
  pg = ks_page_new("nav.updates", "update");
  g_signal_connect(pg->hero_btn, "clicked", G_CALLBACK(on_hero), NULL);
  GtkWidget *g = ks_group(pg->box, "upd.this", NULL);
  r_version = ks_row(g, "info", T("upd.version"), NULL);
  r_checked = ks_row(g, "clock", T("upd.last_checked"), NULL);
  g_rules = ks_group(pg->box, "upd.rules", "upd.rules_desc");
  change_btn = ks_button(T("upd.change"), FALSE);
  g_signal_connect(change_btn, "clicked", G_CALLBACK(on_change), NULL);
  adw_preferences_group_set_header_suffix(ADW_PREFERENCES_GROUP(g_rules), change_btn);
  r_channel = adw_combo_row_new();
  adw_preferences_row_set_title(ADW_PREFERENCES_ROW(r_channel), T("upd.channel"));
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_channel), T("upd.channel_sub"));
  const char *names[] = { T("upd.stable"), T("upd.beta"), T("upd.canary"), NULL };
  adw_combo_row_set_model(ADW_COMBO_ROW(r_channel), G_LIST_MODEL(gtk_string_list_new(names)));
  adw_action_row_add_prefix(ADW_ACTION_ROW(r_channel), ks_icon("update", 20));
  g_signal_connect(r_channel, "notify::selected", G_CALLBACK(on_channel), NULL);
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(g_rules), r_channel);
  r_pause = ks_switch_row(g_rules, "hourglass", T("upd.pause"), T("upd.pause_sub"));
  g_signal_connect(r_pause, "notify::active", G_CALLBACK(on_bool), (gpointer)"paused");
  r_night = ks_switch_row(g_rules, "night", T("upd.night"), T("upd.night_sub"));
  g_signal_connect(r_night, "notify::active", G_CALLBACK(on_bool), (gpointer)"night_only");
  if (g_file_test(BETA_OPEN, G_FILE_TEST_IS_EXECUTABLE) || g_getenv("KHOJ_SETTINGS_BETA")) {
    GtkWidget *gb = ks_group(pg->box, "upd.more", NULL);
    beta_row(gb, "update", "upd.details", "upd.details_sub", "updates");
    beta_row(gb, "chat", "upd.feedback", "upd.feedback_sub", "feedback");
  }
  return pg->root;
}

void updates_refresh(void) { ks_state_refresh(reload); }
