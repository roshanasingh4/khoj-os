/* Profiles: who uses this computer (khoj-profiles, 127.0.0.1:8740). Shows each person with their time today, lets the
 * student hand the computer to someone else (POST /v1/session/end opens the picker), and opens the guardian's page
 * for adding and changing people (the "profiles-manage" entry from core-apps.json). */
#include "ks.h"
#include <string.h>

static KsPage *pg;
static GtkWidget *g_people, *g_manage;
static char *sig;

static void ended(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (status == 202 || status == 200 || status == 204) return;   /* the session ends: this window goes with it */
  g_autofree char *e = ks_error_text(status, o);
  ks_toast(e);
}
static void switch_ok(GtkWidget *extra, gpointer d) {
  (void)extra; (void)d;
  ks_http("POST", PORT_PROFILES, "/v1/session/end", "{}", ended, NULL);
}
static void on_switch(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  ks_confirm(T("prof.switch_title"), T("prof.switch_body"), T("prof.switch"), FALSE, NULL, switch_ok, NULL);
}
static void on_manage(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (!ks_shell("launch:profiles-manage")) {
    const char *argv[] = { "xdg-open", "http://127.0.0.1:8740/manage/", NULL };
    ks_spawn(argv);
  }
}

static const char *person_name(JsonObject *p) {
  const char *n = jstr(p, "name", "");
  if (*n) return n;
  return T(!g_strcmp0(jstr(p, "kind", ""), "parent") ? "prof.parent" : "who.student");
}

static void got(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (!pg) return;
  JsonArray *ps = status == 200 ? jarr(o, "profiles") : NULL;
  GString *s = g_string_new(ks_lang());
  g_string_append_printf(s, "|%d", status);
  for (guint i = 0; ps && i < json_array_get_length(ps); i++) {
    JsonObject *p = json_array_get_object_element(ps, i);
    g_string_append_printf(s, "|%s/%s/%d/%" G_GINT64_FORMAT "/%" G_GINT64_FORMAT, jstr(p, "id", ""),
                           jstr(p, "name", ""), jbool(p, "active", FALSE), jint(p, "used_minutes_today", 0),
                           jint(p, "time_left_minutes", -1));
  }
  if (!g_strcmp0(s->str, sig)) { g_string_free(s, TRUE); return; }
  g_free(sig);
  sig = g_string_free(s, FALSE);
  ks_clear_group(g_people);
  if (!ps || json_array_get_length(ps) == 0) {
    ks_hero_set(pg, "users", T("prof.none"), T("prof.none_sub"), NULL);
    gtk_widget_set_visible(g_people, FALSE);
    return;
  }
  gtk_widget_set_visible(g_people, TRUE);
  JsonObject *me = NULL;
  for (guint i = 0; i < json_array_get_length(ps); i++) {
    JsonObject *p = json_array_get_object_element(ps, i);
    if (jbool(p, "active", FALSE)) me = p;
    g_autofree char *used = ks_minutes((int)jint(p, "used_minutes_today", 0));
    g_autofree char *sub = NULL;
    if (!g_strcmp0(jstr(p, "kind", ""), "parent")) sub = g_strdup(T("prof.parent_sub"));
    else if (!jnull(p, "time_left_minutes")) {
      g_autofree char *left = ks_minutes((int)jint(p, "time_left_minutes", 0));
      sub = TF("prof.used_left", "used", used, "left", left, NULL);
    } else sub = TF("fam.used", "time", used, NULL);
    GtkWidget *r = ks_row(g_people, NULL, person_name(p), sub);
    GtkWidget *av = adw_avatar_new(36, person_name(p), TRUE);
    adw_action_row_add_prefix(ADW_ACTION_ROW(r), av);
    if (jbool(p, "active", FALSE)) {
      GtkWidget *l = gtk_label_new(T("prof.you"));
      gtk_widget_add_css_class(l, "ks-chip");
      gtk_widget_set_valign(l, GTK_ALIGN_CENTER);
      adw_action_row_add_suffix(ADW_ACTION_ROW(r), l);
    }
  }
  g_autofree char *n = g_strdup_printf("%u", json_array_get_length(ps));
  g_autofree char *count = TF("prof.count", "n", n, NULL);
  g_autofree char *hi = me ? TF("prof.hello", "name", person_name(me), NULL) : g_strdup(T("prof.title"));
  ks_hero_set(pg, "users", hi, count, me ? T("prof.switch") : NULL);
}

GtkWidget *profiles_build(void) {
  g_clear_pointer(&sig, g_free);
  pg = ks_page_new("nav.profiles", "users");
  g_signal_connect(pg->hero_btn, "clicked", G_CALLBACK(on_switch), NULL);
  g_people = ks_group(pg->box, "prof.people", "prof.people_desc");
  g_manage = ks_group(pg->box, NULL, NULL);
  GtkWidget *r = ks_row(g_manage, "user", T("prof.manage"), T("prof.manage_sub"));
  GtkWidget *b = ks_button(T("prof.manage_btn"), FALSE);
  g_signal_connect(b, "clicked", G_CALLBACK(on_manage), NULL);
  adw_action_row_add_suffix(ADW_ACTION_ROW(r), b);
  return pg->root;
}

void profiles_refresh(void) { ks_http("GET", PORT_PROFILES, "/v1/profiles", NULL, got, NULL); }
