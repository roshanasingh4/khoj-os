/* Parental controls (home) or School (school). What the device mode says is what this page is:
 *   home:   behind the guardian PIN. Time each day, hours, extra time today, apps, safe search, installing, the PIN.
 *           Writes PUT /v1/policy with the whole policy (policyd keeps no partial updates). A computer linked to the
 *           family dashboard shows the rules read-only: the dashboard owns them ("linked").
 *   school: read-only. Who manages it, and whether exam mode or lab mode is on. The school's server owns the rules. */
#include "ks.h"
#include <string.h>

static KsPage *pg;
static GtkWidget *body;
static gboolean updating;
static char *shown_sig;

/* The apps a guardian can allow, by policy id (docs/contracts.md, allowed_apps). khoj-browser is the session. */
static const struct { const char *id, *key, *icon; } APPS[] = {
  { "khoj-books", "fam.app.books", "book" },   { "khoj-tutor", "fam.app.tutor", "chip" },
  { "khoj-wiki", "fam.app.wiki", "globe" },    { "khoj-coding", "fam.app.coding", "doc" },
  { "khoj-life-skills", "fam.app.life", "grid" },
};

static const char *HOURS[] = { "05:00", "06:00", "07:00", "08:00", "09:00", "10:00", "11:00", "12:00", "13:00",
                               "14:00", "15:00", "16:00", "17:00", "18:00", "19:00", "20:00", "21:00", "22:00",
                               "23:00", "24:00", NULL };

static void rebuild(void);

/* ---- writing the policy ---- */
static void put_done(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 200) ks_toast(T("common.saved"));
  else { g_autofree char *e = ks_error_text(status, o); ks_toast(e); }
  g_clear_pointer(&shown_sig, g_free);
  ks_state_refresh(rebuild);
}

typedef void (*Mutate)(JsonObject *policy, gpointer d);
static void put_policy(Mutate m, gpointer d) {
  JsonObject *pol = jobj(ks_state(), "policy");
  if (!pol || !ks_pin()) return;
  JsonNode *pn = json_node_init_object(json_node_alloc(), pol);
  JsonNode *copy = json_node_copy(pn);
  json_node_unref(pn);
  m(json_node_get_object(copy), d);
  JsonObject *wrap = json_object_new();
  json_object_set_member(wrap, "policy", copy);
  JsonNode *wn = json_node_init_object(json_node_alloc(), wrap);
  g_autofree char *extra = jdump(wn);
  json_node_unref(wn);
  json_object_unref(wrap);
  g_autofree char *b = ks_pin_body(extra);
  ks_http("PUT", PORT_POLICYD, "/v1/policy", b, put_done, NULL);
}

static void m_bool(JsonObject *p, gpointer d) {
  const char *k = d;
  gboolean v = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(body), k));
  json_object_set_boolean_member(p, k, v);
}
static void on_bool(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps;
  if (updating) return;
  gboolean v = adw_switch_row_get_active(ADW_SWITCH_ROW(o));
  if (g_object_get_data(o, "invert")) v = !v;
  g_object_set_data(G_OBJECT(body), d, GINT_TO_POINTER(v));
  put_policy(m_bool, d);
}

/* "06:00" as people say it: "6 am", "सुबह 6 बजे" (the clock words per language, time.morning … time.midnight). */
static char *hour_label(const char *hhmm) {
  int h = atoi(hhmm);
  if (h == 0 || h == 24) return g_strdup(T("time.midnight"));
  if (h == 12) return g_strdup(T("time.noon"));
  g_autofree char *n = g_strdup_printf("%d", h > 12 ? h - 12 : h);
  const char *k = h < 12 ? "time.morning" : h < 16 ? "time.afternoon" : h < 20 ? "time.evening" : "time.night";
  return TF(k, "h", n, NULL);
}
/* The daily limit in hours and minutes ("2 hr 30 min"), in 15-minute steps. */
static gboolean limit_output(AdwSpinRow *row, gpointer d) {
  (void)d;
  g_autofree char *t = ks_minutes((int)adw_spin_row_get_value(row));
  gtk_editable_set_text(GTK_EDITABLE(row), t);
  return TRUE;
}

/* Typed text back to minutes: "2 30" or "2 hr 30 min" is 2 h 30 min, a lone small number is hours, else minutes. */
static int limit_input(AdwSpinRow *row, double *out, gpointer d) {
  (void)d;
  const char *t = gtk_editable_get_text(GTK_EDITABLE(row));
  long v[2] = { 0, 0 };
  int n = 0;
  for (const char *p = t; *p && n < 2;) {
    if (g_ascii_isdigit(*p)) { char *e; v[n++] = strtol(p, &e, 10); p = e; } else p++;
  }
  if (!n) return GTK_INPUT_ERROR;
  *out = n == 2 ? v[0] * 60 + v[1] : v[0] <= 12 ? v[0] * 60 : v[0];
  return TRUE;
}

static GtkWidget *limit_switch, *limit_spin, *hours_switch, *from_row, *until_row;

static void m_limit(JsonObject *p, gpointer d) {
  (void)d;
  if (adw_switch_row_get_active(ADW_SWITCH_ROW(limit_switch)))
    json_object_set_int_member(p, "daily_limit_minutes", (gint64)adw_spin_row_get_value(ADW_SPIN_ROW(limit_spin)));
  else json_object_set_null_member(p, "daily_limit_minutes");
}
static guint limit_timer;
static gboolean limit_send(gpointer d) { (void)d; limit_timer = 0; put_policy(m_limit, NULL); return G_SOURCE_REMOVE; }
static void on_limit(GObject *o, GParamSpec *ps, gpointer d) {
  (void)o; (void)ps; (void)d;
  if (updating) return;
  gtk_widget_set_sensitive(limit_spin, adw_switch_row_get_active(ADW_SWITCH_ROW(limit_switch)));
  if (limit_timer) g_source_remove(limit_timer);
  limit_timer = g_timeout_add(900, limit_send, NULL);   /* a few clicks on + make one change */
}

static void m_hours(JsonObject *p, gpointer d) {
  (void)d;
  JsonArray *a = json_array_new();
  if (adw_switch_row_get_active(ADW_SWITCH_ROW(hours_switch))) {
    JsonObject *r = json_object_new();
    JsonArray *days = json_array_new();
    static const char *D[] = { "mon", "tue", "wed", "thu", "fri", "sat", "sun" };
    for (int i = 0; i < 7; i++) json_array_add_string_element(days, D[i]);
    json_object_set_array_member(r, "days", days);
    json_object_set_string_member(r, "start", HOURS[adw_combo_row_get_selected(ADW_COMBO_ROW(from_row))]);
    json_object_set_string_member(r, "end", HOURS[adw_combo_row_get_selected(ADW_COMBO_ROW(until_row))]);
    json_array_add_object_element(a, r);
  }
  json_object_set_array_member(p, "run_hours", a);
}
static void on_hours(GObject *o, GParamSpec *ps, gpointer d) {
  (void)o; (void)ps; (void)d;
  if (updating) return;
  gboolean on = adw_switch_row_get_active(ADW_SWITCH_ROW(hours_switch));
  gtk_widget_set_sensitive(from_row, on);
  gtk_widget_set_sensitive(until_row, on);
  put_policy(m_hours, NULL);
}

static void m_app(JsonObject *p, gpointer d) {
  const char *id = d;
  gboolean on = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(body), id));
  JsonArray *old = json_object_get_array_member(p, "allowed_apps");
  JsonArray *a = json_array_new();
  for (guint i = 0; old && i < json_array_get_length(old); i++) {
    const char *x = json_array_get_string_element(old, i);
    if (strcmp(x, id)) json_array_add_string_element(a, x);
  }
  if (on) json_array_add_string_element(a, id);
  json_object_set_array_member(p, "allowed_apps", a);
}
static void on_app(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps;
  if (updating) return;
  g_object_set_data(G_OBJECT(body), d, GINT_TO_POINTER(adw_switch_row_get_active(ADW_SWITCH_ROW(o))));
  put_policy(m_app, d);
}

/* ---- extra time and the PIN ---- */
static void extended(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 200) ks_toast(T("fam.extra_done"));
  else if (!g_strcmp0(jstr(o, "error", ""), "extend_limit")) ks_toast(T("fam.extra_limit"));
  else { g_autofree char *e = ks_error_text(status, o); ks_toast(e); }
  ks_state_refresh(rebuild);
}
static void on_extra(GtkButton *b, gpointer d) {
  (void)b;
  g_autofree char *x = g_strdup_printf("{\"minutes\":%d}", GPOINTER_TO_INT(d));
  g_autofree char *body_s = ks_pin_body(x);
  ks_http("POST", PORT_POLICYD, "/v1/extend", body_s, extended, NULL);
}

static void pin_changed(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 200) { ks_toast(T("fam.pin_changed")); ks_pin_forget(); return; }
  g_autofree char *e = ks_error_text(status, o);
  ks_toast(e);
}
static void pin_ok(GtkWidget *extra, gpointer d) {
  (void)d;
  GtkWidget *a = g_object_get_data(G_OBJECT(extra), "a"), *b = g_object_get_data(G_OBJECT(extra), "b");
  const char *p1 = gtk_editable_get_text(GTK_EDITABLE(a)), *p2 = gtk_editable_get_text(GTK_EDITABLE(b));
  if (strcmp(p1, p2)) { ks_toast(T("fam.pin_mismatch")); return; }
  JsonObject *o = json_object_new();
  json_object_set_string_member(o, "new_pin", p1);
  JsonNode *n = json_node_init_object(json_node_alloc(), o);
  g_autofree char *x = jdump(n);
  json_node_unref(n);
  json_object_unref(o);
  g_autofree char *bs = ks_pin_body(x);
  ks_http("POST", PORT_POLICYD, "/v1/pin", bs, pin_changed, NULL);
}
static void on_change_pin(GtkButton *btn, gpointer d) {
  (void)btn; (void)d;
  GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
  const char *keys[] = { "fam.pin_new", "fam.pin_again" };
  for (int i = 0; i < 2; i++) {
    GtkWidget *e = gtk_password_entry_new();
    gtk_password_entry_set_show_peek_icon(GTK_PASSWORD_ENTRY(e), TRUE);
    g_object_set(e, "placeholder-text", T(keys[i]), "activates-default", i == 1, NULL);
    gtk_accessible_update_property(GTK_ACCESSIBLE(e), GTK_ACCESSIBLE_PROPERTY_LABEL, T(keys[i]), -1);
    gtk_box_append(GTK_BOX(box), e);
    g_object_set_data(G_OBJECT(box), i ? "b" : "a", e);
  }
  ks_confirm(T("fam.pin_change"), T("fam.pin_rules"), T("fam.pin_save"), FALSE, box, pin_ok, NULL);
}

/* ---- the page ---- */
static GtkWidget *add_box(void) {
  if (body) gtk_box_remove(GTK_BOX(pg->box), body);
  body = gtk_box_new(GTK_ORIENTATION_VERTICAL, 24);
  gtk_box_append(GTK_BOX(pg->box), body);
  return body;
}

static void build_school(JsonObject *s) {
  JsonObject *pol = jobj(s, "policy");
  const char *server = jstr(s, "server_name", NULL);
  gboolean exam = jbool(pol, "exam_mode", FALSE), lab = jbool(pol, "lab_mode", FALSE);
  g_autofree char *sub = server && *server ? TF("school.managed_by", "school", server, NULL)
                                           : g_strdup(T("school.managed"));
  ks_hero_set(pg, "school", T(exam ? "school.exam_on" : "school.hero"), sub, NULL);
  GtkWidget *b = add_box();
  GtkWidget *g = ks_group(b, "school.now", NULL);
  ks_row(g, "lock", T("school.exam"), T(exam ? "school.exam_on_sub" : "school.off"));
  ks_row(g, "disk", T("school.lab"), T(lab ? "school.lab_on_sub" : "school.off"));
  JsonArray *apps = jarr(pol, "allowed_apps");
  g_autofree char *n = g_strdup_printf("%u", apps ? json_array_get_length(apps) : 0);
  g_autofree char *an = TF("school.apps_n", "n", n, NULL);
  ks_row(g, "grid", T("school.apps"), an);
  ks_note(b, T("school.note"));
}

static void unlocked(void) { g_clear_pointer(&shown_sig, g_free); rebuild(); }

static void build_home(JsonObject *s) {
  JsonObject *pol = jobj(s, "policy");
  gboolean linked = jbool(s, "linked", FALSE), open = ks_pin() != NULL;
  /* The hero says how today is going, in one sentence, PIN or not. */
  int used = (int)jint(s, "used_minutes_today", 0);
  g_autofree char *u = ks_minutes(used);
  g_autofree char *usub = NULL;
  if (!jnull(s, "time_left_minutes")) {
    g_autofree char *left = ks_minutes((int)jint(s, "time_left_minutes", 0));
    usub = TF("fam.left", "time", left, NULL);
  } else usub = g_strdup(T("fam.no_limit"));
  g_autofree char *ut = TF("fam.used", "time", u, NULL);
  ks_hero_set(pg, "shield", ut, usub, NULL);
  GtkWidget *b = add_box();
  if (!open) {
    gtk_box_append(GTK_BOX(b), ks_pin_gate(T("fam.why_pin"), unlocked));
    return;
  }
  gtk_box_append(GTK_BOX(b), ks_pin_bar(NULL));
  if (linked) ks_note(b, T("fam.linked"));
  updating = TRUE;

  GtkWidget *t = ks_group(b, "fam.time", "fam.time_desc");
  limit_switch = ks_switch_row(t, "hourglass", T("fam.limit"), T("fam.limit_sub"));
  limit_spin = adw_spin_row_new_with_range(15, 720, 15);
  adw_preferences_row_set_title(ADW_PREFERENCES_ROW(limit_spin), T("fam.minutes"));
  g_signal_connect(limit_spin, "output", G_CALLBACK(limit_output), NULL);   /* "2 hr 30 min" */
  g_signal_connect(limit_spin, "input", G_CALLBACK(limit_input), NULL);
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(t), limit_spin);
  gboolean has_limit = !jnull(pol, "daily_limit_minutes");
  adw_switch_row_set_active(ADW_SWITCH_ROW(limit_switch), has_limit);
  adw_spin_row_set_value(ADW_SPIN_ROW(limit_spin), has_limit ? jint(pol, "daily_limit_minutes", 120) : 120);
  gtk_widget_set_sensitive(limit_spin, has_limit);
  g_signal_connect(limit_switch, "notify::active", G_CALLBACK(on_limit), NULL);
  g_signal_connect(limit_spin, "notify::value", G_CALLBACK(on_limit), NULL);

  hours_switch = ks_switch_row(t, "clock", T("fam.hours"), T("fam.hours_sub"));
  GtkStringList *hl = gtk_string_list_new(NULL);
  for (guint i = 0; HOURS[i]; i++) {
    g_autofree char *l = hour_label(HOURS[i]);
    gtk_string_list_append(hl, l);
  }
  from_row = adw_combo_row_new();
  until_row = adw_combo_row_new();
  adw_preferences_row_set_title(ADW_PREFERENCES_ROW(from_row), T("fam.from"));
  adw_preferences_row_set_title(ADW_PREFERENCES_ROW(until_row), T("fam.until"));
  adw_combo_row_set_model(ADW_COMBO_ROW(from_row), G_LIST_MODEL(hl));
  adw_combo_row_set_model(ADW_COMBO_ROW(until_row), G_LIST_MODEL(hl));
  g_object_unref(hl);
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(t), from_row);
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(t), until_row);
  JsonArray *rh = jarr(pol, "run_hours");
  JsonObject *r0 = rh && json_array_get_length(rh) ? json_array_get_object_element(rh, 0) : NULL;
  guint fi = 1, ui = 16;   /* 06:00 to 21:00 */
  for (guint i = 0; HOURS[i]; i++) {
    if (!g_strcmp0(HOURS[i], jstr(r0, "start", ""))) fi = i;
    if (!g_strcmp0(HOURS[i], jstr(r0, "end", ""))) ui = i;
  }
  adw_combo_row_set_selected(ADW_COMBO_ROW(from_row), fi);
  adw_combo_row_set_selected(ADW_COMBO_ROW(until_row), ui);
  adw_switch_row_set_active(ADW_SWITCH_ROW(hours_switch), r0 != NULL);
  gtk_widget_set_sensitive(from_row, r0 != NULL);
  gtk_widget_set_sensitive(until_row, r0 != NULL);
  if (rh && json_array_get_length(rh) > 1) adw_action_row_set_subtitle(ADW_ACTION_ROW(hours_switch), T("fam.hours_many"));
  g_signal_connect(hours_switch, "notify::active", G_CALLBACK(on_hours), NULL);
  g_signal_connect(from_row, "notify::selected", G_CALLBACK(on_hours), NULL);
  g_signal_connect(until_row, "notify::selected", G_CALLBACK(on_hours), NULL);

  GtkWidget *x = ks_row(t, "plus", T("fam.extra"), T("fam.extra_sub"));
  GtkWidget *b30 = ks_button(T("fam.extra_30"), FALSE), *b60 = ks_button(T("fam.extra_60"), FALSE);
  g_signal_connect(b30, "clicked", G_CALLBACK(on_extra), GINT_TO_POINTER(30));
  g_signal_connect(b60, "clicked", G_CALLBACK(on_extra), GINT_TO_POINTER(60));
  adw_action_row_add_suffix(ADW_ACTION_ROW(x), b30);
  adw_action_row_add_suffix(ADW_ACTION_ROW(x), b60);

  GtkWidget *ag = ks_group(b, "fam.apps", "fam.apps_desc");
  JsonArray *allowed = jarr(pol, "allowed_apps");
  for (guint i = 0; i < G_N_ELEMENTS(APPS); i++) {
    gboolean on = FALSE;
    for (guint j = 0; allowed && j < json_array_get_length(allowed); j++)
      if (!g_strcmp0(json_array_get_string_element(allowed, j), APPS[i].id)) on = TRUE;
    GtkWidget *r = ks_switch_row(ag, APPS[i].icon, T(APPS[i].key), NULL);
    adw_switch_row_set_active(ADW_SWITCH_ROW(r), on);
    g_signal_connect(r, "notify::active", G_CALLBACK(on_app), (gpointer)APPS[i].id);
  }

  GtkWidget *sg = ks_group(b, "fam.safety", NULL);
  struct { const char *k, *icon, *t, *s; gboolean invert; } SW[] = {
    { "safe_search", "search", "fam.safe_search", "fam.safe_search_sub", FALSE },
    { "family_filter", "shield", "fam.filter", "fam.filter_sub", FALSE },
    { "install_allowed", "lock", "fam.install", "fam.install_sub", TRUE },
  };
  for (guint i = 0; i < G_N_ELEMENTS(SW); i++) {
    GtkWidget *r = ks_switch_row(sg, SW[i].icon, T(SW[i].t), T(SW[i].s));
    gboolean v = jbool(pol, SW[i].k, FALSE);
    if (SW[i].invert) { v = !v; g_object_set_data(G_OBJECT(r), "invert", GINT_TO_POINTER(1)); }
    adw_switch_row_set_active(ADW_SWITCH_ROW(r), v);
    g_signal_connect(r, "notify::active", G_CALLBACK(on_bool), (gpointer)SW[i].k);
  }
  GtkWidget *pr = ks_row(sg, "pin", T("fam.pin_change"), T("fam.pin_change_sub"));
  GtkWidget *pb = ks_button(T("fam.pin_change_btn"), FALSE);
  g_signal_connect(pb, "clicked", G_CALLBACK(on_change_pin), NULL);
  adw_action_row_add_suffix(ADW_ACTION_ROW(pr), pb);

  if (linked) {   /* the dashboard owns the rules: show them, change nothing here */
    gtk_widget_set_sensitive(t, FALSE);
    gtk_widget_set_sensitive(ag, FALSE);
    gtk_widget_set_sensitive(sg, FALSE);
  }
  updating = FALSE;
}

static void rebuild(void) {
  if (!pg) return;
  JsonObject *s = ks_state();
  if (!s) {
    ks_hero_set(pg, "shield", T("fam.unknown"), T("fam.unknown_sub"), NULL);
    if (body) { gtk_box_remove(GTK_BOX(pg->box), body); body = NULL; }
    g_clear_pointer(&shown_sig, g_free);
    return;
  }
  /* Rebuild only when something a guardian would see changed, so a spin button is not taken away mid-click. */
  g_autofree char *pj = NULL;
  if (jobj(s, "policy")) {
    JsonNode *pn = json_node_init_object(json_node_alloc(), jobj(s, "policy"));
    pj = jdump(pn);
    json_node_unref(pn);
  }
  g_autofree char *sig = g_strdup_printf("%s|%s|%d|%d|%d|%s|%" G_GINT64_FORMAT "|%s", ks_lang(), jstr(s, "mode", ""),
                                         jbool(s, "linked", FALSE), ks_pin() != NULL, jbool(s, "onboarded", FALSE),
                                         jstr(s, "server_name", ""), jint(s, "used_minutes_today", 0) / 5, pj ? pj : "");
  if (!g_strcmp0(sig, shown_sig)) return;
  g_free(shown_sig);
  shown_sig = g_strdup(sig);
  if (!strcmp(jstr(s, "mode", "home"), "school")) build_school(s);
  else build_home(s);
}

GtkWidget *family_build(void) {
  g_clear_pointer(&shown_sig, g_free);
  body = NULL;
  pg = ks_page_new(!g_strcmp0(jstr(ks_state(), "mode", "home"), "school") ? "nav.school" : "nav.family", "shield");
  return pg->root;
}

void family_refresh(void) { ks_state_refresh(rebuild); }
