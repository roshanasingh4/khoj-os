/* Settings: the page kit (title, hero, groups, rows), dialogs, toasts and the guardian PIN. */
#include "ks.h"
#include <string.h>

extern GtkWindow *ks_main_window;
extern AdwToastOverlay *ks_toasts;

GtkWindow *ks_window(void) { return ks_main_window; }

void ks_toast(const char *text) {
  if (!ks_toasts) return;
  AdwToast *t = adw_toast_new(text);
  adw_toast_set_timeout(t, 4);
  adw_toast_overlay_add_toast(ks_toasts, t);
}

/* ---- page ---- */
KsPage *ks_page_new(const char *title_key, const char *hero_icon) {
  KsPage *p = g_new0(KsPage, 1);
  p->root = gtk_scrolled_window_new();
  gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(p->root), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
  /* A scroll bar that stays, and a soft edge (settings.css), so a page that goes on below says so. */
  gtk_scrolled_window_set_overlay_scrolling(GTK_SCROLLED_WINDOW(p->root), FALSE);
  gtk_widget_add_css_class(p->root, "ks-scroll");
  GtkWidget *clamp = adw_clamp_new();
  adw_clamp_set_maximum_size(ADW_CLAMP(clamp), 760);
  adw_clamp_set_tightening_threshold(ADW_CLAMP(clamp), 560);
  p->box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 24);
  gtk_widget_add_css_class(p->box, "ks-page");
  GtkWidget *h1 = gtk_label_new(T(title_key));
  gtk_widget_add_css_class(h1, "ks-h1");
  gtk_label_set_xalign(GTK_LABEL(h1), 0);
  gtk_label_set_wrap(GTK_LABEL(h1), TRUE);
  gtk_box_append(GTK_BOX(p->box), h1);
  if (hero_icon) {
    p->hero = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 16);
    gtk_widget_add_css_class(p->hero, "ks-hero");
    GtkWidget *disc = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_add_css_class(disc, "ks-disc");
    gtk_widget_set_valign(disc, GTK_ALIGN_CENTER);
    p->hero_icon = ks_icon(hero_icon, 26);
    gtk_widget_set_halign(p->hero_icon, GTK_ALIGN_CENTER);
    gtk_box_set_homogeneous(GTK_BOX(disc), TRUE);   /* centres the icon in the 52 px disc without expanding it */
    gtk_box_append(GTK_BOX(disc), p->hero_icon);
    gtk_box_append(GTK_BOX(p->hero), disc);
    GtkWidget *txt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
    gtk_widget_set_valign(txt, GTK_ALIGN_CENTER);
    gtk_widget_set_hexpand(txt, TRUE);
    p->hero_title = gtk_label_new(NULL);
    gtk_widget_add_css_class(p->hero_title, "ks-hero-title");
    p->hero_sub = gtk_label_new(NULL);
    gtk_widget_add_css_class(p->hero_sub, "ks-hero-sub");
    for (GtkWidget *l = p->hero_title; l; l = l == p->hero_title ? p->hero_sub : NULL) {
      gtk_label_set_xalign(GTK_LABEL(l), 0);
      gtk_label_set_wrap(GTK_LABEL(l), TRUE);
      gtk_label_set_wrap_mode(GTK_LABEL(l), PANGO_WRAP_WORD_CHAR);
      gtk_box_append(GTK_BOX(txt), l);
    }
    gtk_box_append(GTK_BOX(p->hero), txt);
    p->hero_btn = ks_button("", TRUE);
    gtk_widget_set_valign(p->hero_btn, GTK_ALIGN_CENTER);
    gtk_widget_set_visible(p->hero_btn, FALSE);
    gtk_box_append(GTK_BOX(p->hero), p->hero_btn);
    gtk_box_append(GTK_BOX(p->box), p->hero);
  }
  adw_clamp_set_child(ADW_CLAMP(clamp), p->box);
  gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(p->root), clamp);
  return p;
}

void ks_hero_set(KsPage *p, const char *icon, const char *title, const char *sub, const char *button) {
  if (!p->hero) return;
  if (icon) ks_icon_set(p->hero_icon, icon);
  gtk_label_set_text(GTK_LABEL(p->hero_title), title ? title : "");
  gtk_label_set_text(GTK_LABEL(p->hero_sub), sub ? sub : "");
  gtk_widget_set_visible(p->hero_sub, sub && *sub);
  gtk_widget_set_visible(p->hero_btn, button != NULL);
  if (button) gtk_button_set_label(GTK_BUTTON(p->hero_btn), button);
}

GtkWidget *ks_group(GtkWidget *box, const char *title_key, const char *desc_key) {
  GtkWidget *g = adw_preferences_group_new();
  if (title_key) adw_preferences_group_set_title(ADW_PREFERENCES_GROUP(g), T(title_key));
  if (desc_key) adw_preferences_group_set_description(ADW_PREFERENCES_GROUP(g), T(desc_key));
  if (box) gtk_box_append(GTK_BOX(box), g);
  return g;
}

static void add_prefix_icon(GtkWidget *row, const char *icon) {
  if (!icon) return;
  GtkWidget *i = ks_icon(icon, 20);
  gtk_widget_add_css_class(i, "ks-row-icon");
  adw_action_row_add_prefix(ADW_ACTION_ROW(row), i);
  g_object_set_data(G_OBJECT(row), "ks-icon", i);
}

GtkWidget *ks_row(GtkWidget *group, const char *icon, const char *title, const char *subtitle) {
  GtkWidget *r = adw_action_row_new();
  adw_preferences_row_set_title(ADW_PREFERENCES_ROW(r), title);
  adw_preferences_row_set_use_markup(ADW_PREFERENCES_ROW(r), FALSE);
  if (subtitle && *subtitle) adw_action_row_set_subtitle(ADW_ACTION_ROW(r), subtitle);
  add_prefix_icon(r, icon);
  if (group) {
    adw_preferences_group_add(ADW_PREFERENCES_GROUP(group), r);
    g_object_set_data(G_OBJECT(r), "ks-added", GINT_TO_POINTER(1));
    GPtrArray *rows = g_object_get_data(G_OBJECT(group), "ks-rows");
    if (!rows) {
      rows = g_ptr_array_new();
      g_object_set_data_full(G_OBJECT(group), "ks-rows", rows, (GDestroyNotify)g_ptr_array_unref);
    }
    g_ptr_array_add(rows, r);
  }
  return r;
}

GtkWidget *ks_switch_row(GtkWidget *group, const char *icon, const char *title, const char *subtitle) {
  GtkWidget *r = adw_switch_row_new();
  adw_preferences_row_set_title(ADW_PREFERENCES_ROW(r), title);
  adw_preferences_row_set_use_markup(ADW_PREFERENCES_ROW(r), FALSE);
  if (subtitle && *subtitle) adw_action_row_set_subtitle(ADW_ACTION_ROW(r), subtitle);
  add_prefix_icon(r, icon);
  if (group) adw_preferences_group_add(ADW_PREFERENCES_GROUP(group), r);
  return r;
}

void ks_clear_group(GtkWidget *group) {
  GPtrArray *rows = g_object_get_data(G_OBJECT(group), "ks-rows");
  if (!rows) return;
  for (guint i = 0; i < rows->len; i++) adw_preferences_group_remove(ADW_PREFERENCES_GROUP(group), rows->pdata[i]);
  g_ptr_array_set_size(rows, 0);
}

GtkWidget *ks_button(const char *label, gboolean primary) {
  GtkWidget *b = gtk_button_new_with_label(label);
  gtk_widget_add_css_class(b, "ks-btn");
  if (primary) gtk_widget_add_css_class(b, "suggested-action");
  gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
  return b;
}

void ks_note(GtkWidget *box, const char *text) {
  GtkWidget *l = gtk_label_new(text);
  gtk_widget_add_css_class(l, "ks-note");
  gtk_label_set_xalign(GTK_LABEL(l), 0);
  gtk_label_set_wrap(GTK_LABEL(l), TRUE);
  gtk_box_append(GTK_BOX(box), l);
}

void ks_set_visible_rows(GtkWidget *group, gboolean visible) { gtk_widget_set_visible(group, visible); }

/* ---- dialogs ---- */
typedef struct { void (*on_ok)(GtkWidget *, gpointer); gpointer d; GtkWidget *extra; } Confirm;

static void confirm_response(AdwAlertDialog *dlg, const char *resp, gpointer data) {
  (void)dlg;
  Confirm *c = data;
  if (!strcmp(resp, "ok") && c->on_ok) c->on_ok(c->extra, c->d);
  g_free(c);
}

void ks_confirm(const char *heading, const char *body, const char *ok_label, gboolean destructive, GtkWidget *extra,
                void (*on_ok)(GtkWidget *extra, gpointer d), gpointer d) {
  AdwDialog *dlg = adw_alert_dialog_new(heading, body);
  adw_alert_dialog_add_responses(ADW_ALERT_DIALOG(dlg), "cancel", T("common.cancel"), "ok", ok_label, NULL);
  adw_alert_dialog_set_response_appearance(ADW_ALERT_DIALOG(dlg), "ok",
                                           destructive ? ADW_RESPONSE_DESTRUCTIVE : ADW_RESPONSE_SUGGESTED);
  adw_alert_dialog_set_default_response(ADW_ALERT_DIALOG(dlg), "ok");
  adw_alert_dialog_set_close_response(ADW_ALERT_DIALOG(dlg), "cancel");
  if (extra) adw_alert_dialog_set_extra_child(ADW_ALERT_DIALOG(dlg), extra);
  Confirm *c = g_new0(Confirm, 1);
  c->on_ok = on_ok;
  c->d = d;
  c->extra = extra;
  g_signal_connect(dlg, "response", G_CALLBACK(confirm_response), c);
  adw_dialog_present(dlg, GTK_WIDGET(ks_window()));
  GtkWidget *f = ks_first_field(extra);   /* a dialog that asks for a password or PIN starts in that field */
  if (f) adw_dialog_set_focus(dlg, f);
}

/* ---- errors ---- */
char *ks_error_text(int status, JsonObject *err) {
  const char *code = jstr(err, "error", "");
  if (status == 0) return g_strdup(T("error.unreachable"));
  if (!strcmp(code, "pin_wrong")) {
    if (!jnull(err, "attempts_left")) {
      g_autofree char *n = g_strdup_printf("%d", (int)jint(err, "attempts_left", 0));
      return TF("pin.wrong_left", "n", n, NULL);
    }
    return g_strdup(T("pin.wrong"));
  }
  if (!strcmp(code, "rate_limited")) {
    g_autofree char *n = g_strdup_printf("%d", (int)jint(err, "retry_after", 60));
    return TF("pin.wait", "n", n, NULL);
  }
  if (!strcmp(code, "pin_required")) return g_strdup(T("pin.required"));
  if (!strcmp(code, "linked")) return g_strdup(T("error.linked"));
  if (!strcmp(code, "weak_pin")) return g_strdup(T("pin.weak"));
  if (!strcmp(code, "bad_pin")) return g_strdup(T("pin.bad"));
  if (!strcmp(code, "state_error")) return g_strdup(T("error.state"));
  g_autofree char *s = g_strdup_printf("%d", status);
  return TF("error.other", "code", *code ? code : s, NULL);
}

/* ---- guardian PIN ---- */
static char *pin;
static gint64 pin_until;
static guint pin_timer;
static GPtrArray *pin_bars;   /* labels showing the minutes left */

const char *ks_pin(void) {
  return pin && g_get_monotonic_time() <= pin_until ? pin : NULL;   /* pin_tick locks the page when it runs out */
}

void ks_pin_forget(void) {
  if (pin) { memset(pin, 0, strlen(pin)); g_clear_pointer(&pin, g_free); }
  if (pin_timer) { g_source_remove(pin_timer); pin_timer = 0; }
  if (pin_bars) g_ptr_array_set_size(pin_bars, 0);
  ks_show_page(NULL);   /* the current page redraws itself locked */
}

static gboolean pin_tick(gpointer d) {
  (void)d;
  if (!ks_pin()) {
    if (pin) { pin_timer = 0; ks_pin_forget(); }
    return G_SOURCE_REMOVE;
  }
  int mins = (int)((pin_until - g_get_monotonic_time()) / G_USEC_PER_SEC / 60) + 1;
  g_autofree char *n = g_strdup_printf("%d", mins);
  g_autofree char *t = TF("pin.bar_left", "n", n, NULL);
  for (guint i = 0; pin_bars && i < pin_bars->len; i++) gtk_label_set_text(GTK_LABEL(pin_bars->pdata[i]), t);
  return G_SOURCE_CONTINUE;
}

typedef struct { GtkWidget *card, *entry, *err, *btn; void (*done)(void); } Gate;

static void gate_answer(int status, JsonObject *o, gpointer d) {
  Gate *g = d;
  GtkWidget *card = g->card;   /* held by gate_go until here, so g stays valid */
  gtk_widget_set_sensitive(g->btn, TRUE);
  if (status == 204 || status == 200) {
    g_free(pin);
    pin = g_strdup(gtk_editable_get_text(GTK_EDITABLE(g->entry)));
    pin_until = g_get_monotonic_time() + 5 * 60 * G_USEC_PER_SEC;
    if (!pin_timer) pin_timer = g_timeout_add_seconds(20, pin_tick, NULL);
    gtk_editable_set_text(GTK_EDITABLE(g->entry), "");
    void (*done)(void) = g->done;
    g_object_unref(card);
    if (done) done();
    return;
  }
  g_autofree char *e = ks_error_text(status, o);
  gtk_label_set_text(GTK_LABEL(g->err), e);
  gtk_widget_set_visible(g->err, TRUE);
  gtk_editable_select_region(GTK_EDITABLE(g->entry), 0, -1);
  gtk_widget_grab_focus(g->entry);
  g_object_unref(card);
}

static void gate_go(GtkWidget *w, gpointer d) {
  (void)w;
  Gate *g = d;
  const char *p = gtk_editable_get_text(GTK_EDITABLE(g->entry));
  if (!*p) { gtk_widget_grab_focus(g->entry); return; }
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "guardian_pin");
  json_builder_add_string_value(b, p);
  json_builder_end_object(b);
  JsonNode *n = json_builder_get_root(b);
  g_autofree char *body = jdump(n);
  json_node_unref(n);
  g_object_unref(b);
  gtk_widget_set_sensitive(g->btn, FALSE);
  gtk_widget_set_visible(g->err, FALSE);
  g_object_ref(g->card);
  ks_http("POST", PORT_POLICYD, "/v1/pin/check", body, gate_answer, g);
}

GtkWidget *ks_pin_gate(const char *why, void (*done)(void)) {
  Gate *g = g_new0(Gate, 1);
  g->done = done;
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 14);
  gtk_widget_add_css_class(card, "ks-gate");
  g_object_set_data_full(G_OBJECT(card), "gate", g, g_free);
  g->card = card;
  GtkWidget *top = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 14);
  GtkWidget *disc = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(disc, "ks-disc");
  GtkWidget *ic = ks_icon("lock", 26);
  gtk_box_set_homogeneous(GTK_BOX(disc), TRUE);
  gtk_box_append(GTK_BOX(disc), ic);
  gtk_widget_set_valign(disc, GTK_ALIGN_START);
  gtk_box_append(GTK_BOX(top), disc);
  GtkWidget *txt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  GtkWidget *h = gtk_label_new(T("pin.title"));
  gtk_widget_add_css_class(h, "ks-hero-title");
  GtkWidget *s = gtk_label_new(why);
  gtk_widget_add_css_class(s, "ks-hero-sub");
  for (GtkWidget *l = h; l; l = l == h ? s : NULL) {
    gtk_label_set_xalign(GTK_LABEL(l), 0);
    gtk_label_set_wrap(GTK_LABEL(l), TRUE);
    gtk_box_append(GTK_BOX(txt), l);
  }
  gtk_widget_set_hexpand(txt, TRUE);
  gtk_box_append(GTK_BOX(top), txt);
  gtk_box_append(GTK_BOX(card), top);
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
  gtk_widget_add_css_class(row, "ks-gate-row");
  g->entry = gtk_password_entry_new();
  gtk_password_entry_set_show_peek_icon(GTK_PASSWORD_ENTRY(g->entry), TRUE);
  g_object_set(g->entry, "placeholder-text", T("pin.placeholder"), NULL);
  gtk_widget_add_css_class(g->entry, "ks-pin");
  gtk_widget_set_name(g->entry, "pin");   /* the app action focus:pin */
  gtk_widget_set_hexpand(g->entry, TRUE);
  gtk_accessible_update_property(GTK_ACCESSIBLE(g->entry), GTK_ACCESSIBLE_PROPERTY_LABEL, T("pin.title"), -1);
  g_signal_connect(g->entry, "activate", G_CALLBACK(gate_go), g);
  gtk_box_append(GTK_BOX(row), g->entry);
  g->btn = ks_button(T("pin.unlock"), TRUE);
  g_signal_connect(g->btn, "clicked", G_CALLBACK(gate_go), g);
  gtk_box_append(GTK_BOX(row), g->btn);
  gtk_box_append(GTK_BOX(card), row);
  g->err = gtk_label_new(NULL);
  gtk_widget_add_css_class(g->err, "ks-error");
  gtk_label_set_xalign(GTK_LABEL(g->err), 0);
  gtk_label_set_wrap(GTK_LABEL(g->err), TRUE);
  gtk_widget_set_visible(g->err, FALSE);
  gtk_box_append(GTK_BOX(card), g->err);
  GtkWidget *hint = gtk_label_new(T("pin.forgot"));
  gtk_widget_add_css_class(hint, "ks-note");
  gtk_label_set_xalign(GTK_LABEL(hint), 0);
  gtk_label_set_wrap(GTK_LABEL(hint), TRUE);
  gtk_box_append(GTK_BOX(card), hint);
  return card;
}

static void bar_lock(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  ks_pin_forget();
}

static void bar_gone(gpointer data, GObject *where) {
  (void)data;
  if (pin_bars) g_ptr_array_remove(pin_bars, where);
}

GtkWidget *ks_pin_bar(void (*locked)(void)) {
  (void)locked;
  GtkWidget *bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(bar, "ks-pinbar");
  gtk_box_append(GTK_BOX(bar), ks_icon("unlock", 20));
  GtkWidget *txt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_hexpand(txt, TRUE);
  GtkWidget *a = gtk_label_new(T("pin.bar"));
  gtk_label_set_xalign(GTK_LABEL(a), 0);
  gtk_label_set_wrap(GTK_LABEL(a), TRUE);
  GtkWidget *left = gtk_label_new(NULL);
  gtk_widget_add_css_class(left, "ks-sub");
  gtk_label_set_xalign(GTK_LABEL(left), 0);
  gtk_box_append(GTK_BOX(txt), a);
  gtk_box_append(GTK_BOX(txt), left);
  gtk_box_append(GTK_BOX(bar), txt);
  GtkWidget *lock = ks_button(T("pin.lock_now"), FALSE);
  g_signal_connect(lock, "clicked", G_CALLBACK(bar_lock), NULL);
  gtk_box_append(GTK_BOX(bar), lock);
  if (!pin_bars) pin_bars = g_ptr_array_new();
  g_ptr_array_add(pin_bars, left);
  g_object_weak_ref(G_OBJECT(left), bar_gone, NULL);
  if (ks_pin()) pin_tick(NULL);
  return bar;
}

/* ---- the PIN in a dialog ---- */
typedef struct { void (*done)(void); char *tried; } Ask;

static void ask_answer(int status, JsonObject *o, gpointer d) {
  Ask *a = d;
  if (status == 204 || status == 200) {
    g_free(pin);
    pin = g_strdup(a->tried);
    pin_until = g_get_monotonic_time() + 5 * 60 * G_USEC_PER_SEC;
    if (!pin_timer) pin_timer = g_timeout_add_seconds(20, pin_tick, NULL);
    if (a->done) a->done();
  } else {
    g_autofree char *e = ks_error_text(status, o);
    ks_toast(e);
  }
  if (a->tried) memset(a->tried, 0, strlen(a->tried));
  g_free(a->tried);
  g_free(a);
}

static void ask_ok(GtkWidget *extra, gpointer d) {
  Ask *a = d;
  const char *p = gtk_editable_get_text(GTK_EDITABLE(extra));
  if (!*p) { g_free(a); return; }
  a->tried = g_strdup(p);
  g_autofree char *body = NULL;
  {
    JsonBuilder *b = json_builder_new();
    json_builder_begin_object(b);
    json_builder_set_member_name(b, "guardian_pin");
    json_builder_add_string_value(b, p);
    json_builder_end_object(b);
    JsonNode *n = json_builder_get_root(b);
    body = jdump(n);
    json_node_unref(n);
    g_object_unref(b);
  }
  ks_http("POST", PORT_POLICYD, "/v1/pin/check", body, ask_answer, a);
}

void ks_pin_ask(void (*done)(void)) {
  if (ks_pin()) { if (done) done(); return; }
  GtkWidget *e = gtk_password_entry_new();
  gtk_password_entry_set_show_peek_icon(GTK_PASSWORD_ENTRY(e), TRUE);
  g_object_set(e, "placeholder-text", T("pin.placeholder"), "activates-default", TRUE, NULL);
  gtk_accessible_update_property(GTK_ACCESSIBLE(e), GTK_ACCESSIBLE_PROPERTY_LABEL, T("pin.title"), -1);
  Ask *a = g_new0(Ask, 1);
  a->done = done;
  ks_confirm(T("pin.title"), T("pin.why_change"), T("pin.unlock"), FALSE, e, ask_ok, a);
}

char *ks_pin_body(const char *extra_json) {
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "guardian_pin");
  json_builder_add_string_value(b, ks_pin() ? ks_pin() : "");
  json_builder_end_object(b);
  JsonNode *n = json_builder_get_root(b);
  if (extra_json && *extra_json) {
    JsonParser *p = json_parser_new();
    if (json_parser_load_from_data(p, extra_json, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
      JsonObject *src = json_node_get_object(json_parser_get_root(p));
      GList *keys = json_object_get_members(src);
      for (GList *k = keys; k; k = k->next)
        json_object_set_member(json_node_get_object(n), k->data, json_node_copy(json_object_get_member(src, k->data)));
      g_list_free(keys);
    }
    g_object_unref(p);
  }
  char *s = jdump(n);
  json_node_unref(n);
  g_object_unref(b);
  return s;
}

/* KHOJ_SETTINGS_PIN (CI screenshots of the unlocked pages): checked with policyd like a typed PIN, never trusted. */
static void env_answer(int status, JsonObject *o, gpointer d) {
  (void)o;
  char *p = d;
  if (status == 204 || status == 200) {
    g_free(pin);
    pin = p;
    pin_until = g_get_monotonic_time() + 5 * 60 * G_USEC_PER_SEC;
    if (!pin_timer) pin_timer = g_timeout_add_seconds(20, pin_tick, NULL);
    ks_show_page(NULL);
  } else g_free(p);
}
void ks_pin_from_env(void) {
  const char *e = g_getenv("KHOJ_SETTINGS_PIN");
  if (!e || !*e) return;
  JsonObject *o = json_object_new();
  json_object_set_string_member(o, "guardian_pin", e);
  JsonNode *n = json_node_init_object(json_node_alloc(), o);
  g_autofree char *body = jdump(n);
  json_node_unref(n);
  json_object_unref(o);
  ks_http("POST", PORT_POLICYD, "/v1/pin/check", body, env_answer, g_strdup(e));
}
