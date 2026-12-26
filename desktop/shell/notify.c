/* Notifications (Abhrak): a popup above the tray for each new one, and the notification centre (from the clock or
 * the bell): one Today panel with the date, this week, school events (khoj-web's Start feed) and the list. Notifications come from the shell itself: app blocks, computer
 * time warnings, network and power errors. They live only in memory and are never sent anywhere. */
#include "panel.h"
#include <gtk4-layer-shell.h>
#include <stdio.h>
#include <string.h>

typedef struct {
  char *icon, *from, *title, *body;
  gboolean urgent;
  GDateTime *at;
} Note;

static GPtrArray *notes;      /* Note*, newest first */
static Panel *panel;
static GtkWidget *list, *empty, *head_l, *clear_btn, *cal_title, *cal_grid, *day_note, *agenda;
static GtkWindow *pop;
static GtkWidget *pop_box;
static int next_secs;   /* toast_for: how long the next popup stays */
static guint pop_timer;

static void note_free(gpointer p) {
  Note *n = p;
  g_free(n->icon); g_free(n->from); g_free(n->title); g_free(n->body);
  g_date_time_unref(n->at);
  g_free(n);
}

int notify_count(void) { return notes ? (int)notes->len : 0; }

static char *when(GDateTime *at) {
  GDateTime *now = g_date_time_new_now_local();
  GTimeSpan d = g_date_time_difference(now, at);
  g_date_time_unref(now);
  int min = (int)(d / G_TIME_SPAN_MINUTE);
  if (min < 1) return g_strdup(tr("now"));
  if (min < 60) {
    g_autofree char *m = g_strdup_printf("%d", min);
    return trf("min_ago", m, NULL);
  }
  return fmt_clock(at);
}

static GtkWidget *note_card(Note *n) {
  GtkWidget *c = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(c, "toast");
  if (n->urgent) gtk_widget_add_css_class(c, "now");
  GtkWidget *from = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_widget_add_css_class(from, "from");
  /* The app's tile when there is one ("guard", "books"), else the plain icon ("clock", "lock"). */
  g_autofree char *tile = g_strdup_printf("tile-%s", n->icon);
  g_autofree char *tf = g_strdup_printf("icons/%s.svg", tile);
  g_autofree char *tp = g_build_filename(shell_data_dir(), tf, NULL);
  gtk_box_append(GTK_BOX(from), k_icon_new(g_file_test(tp, G_FILE_TEST_EXISTS) ? tile : n->icon, 16));
  GtkWidget *fl = gtk_label_new(n->from);
  gtk_widget_set_hexpand(fl, TRUE);
  gtk_label_set_xalign(GTK_LABEL(fl), 0);
  gtk_box_append(GTK_BOX(from), fl);
  g_autofree char *w = when(n->at);
  gtk_box_append(GTK_BOX(from), gtk_label_new(w));
  gtk_box_append(GTK_BOX(c), from);
  GtkWidget *t = gtk_label_new(n->title);
  gtk_widget_add_css_class(t, "tt");
  gtk_label_set_xalign(GTK_LABEL(t), 0);
  gtk_label_set_wrap(GTK_LABEL(t), TRUE);
  gtk_box_append(GTK_BOX(c), t);
  if (n->body && *n->body) {
    GtkWidget *b = gtk_label_new(n->body);
    gtk_widget_add_css_class(b, "tb");
    gtk_label_set_xalign(GTK_LABEL(b), 0);
    gtk_label_set_wrap(GTK_LABEL(b), TRUE);
    gtk_label_set_max_width_chars(GTK_LABEL(b), 40);
    gtk_box_append(GTK_BOX(c), b);
  }
  return c;
}

/* ---- the Today panel: the date, this week, school events from the Start feed (feed.c) ---- */
static char *ymd(GDateTime *d) { return g_date_time_format(d, "%Y-%m-%d"); }

static gboolean has_event(const char *day) {
  JsonArray *ev = feed_array("events");
  for (guint i = 0; ev && i < json_array_get_length(ev); i++)
    if (!g_strcmp0(feed_string(json_array_get_object_element(ev, i), "date"), day)) return TRUE;
  return FALSE;
}

static void build_today(void) {
  GDateTime *now = g_date_time_new_now_local();
  g_autofree char *long_d = fmt_date_long(now);
  g_autofree char *h = trf("today_title", long_d, NULL);
  gtk_label_set_text(GTK_LABEL(cal_title), h);
  const char *note = feed_string(feed_object(), "day_note");
  gtk_label_set_text(GTK_LABEL(day_note), note ? note : "");
  gtk_widget_set_visible(day_note, note != NULL);
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(cal_grid))) gtk_grid_remove(GTK_GRID(cal_grid), c);
  int dow = g_date_time_get_day_of_week(now) % 7;   /* Sunday = 0 */
  for (int i = 0; i < 7; i++) {
    GDateTime *d = g_date_time_add_days(now, i - dow);
    GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
    gtk_widget_add_css_class(col, "wd");
    if (i == dow) gtk_widget_add_css_class(col, "today");
    if (i == 0) gtk_widget_add_css_class(col, "hol");
    GtkWidget *dl = gtk_label_new(weekday_short2(i));
    g_autofree char *n = g_strdup_printf("%d", g_date_time_get_day_of_month(d));
    GtkWidget *nl = gtk_label_new(n);
    gtk_widget_add_css_class(nl, "b");
    gtk_widget_add_css_class(nl, "num");
    GtkWidget *dot = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_set_halign(dot, GTK_ALIGN_CENTER);
    g_autofree char *key = ymd(d);
    gtk_widget_add_css_class(dot, has_event(key) ? "ev" : "noev");
    gtk_box_append(GTK_BOX(col), dl);
    gtk_box_append(GTK_BOX(col), nl);
    gtk_box_append(GTK_BOX(col), dot);
    gtk_grid_attach(GTK_GRID(cal_grid), col, i, 0, 1, 1);
    g_date_time_unref(d);
  }
  /* coming school events: today and later, the first three */
  while ((c = gtk_widget_get_first_child(agenda))) gtk_box_remove(GTK_BOX(agenda), c);
  g_autofree char *today = ymd(now);
  JsonArray *ev = feed_array("events");
  int shown = 0;
  for (guint i = 0; ev && i < json_array_get_length(ev) && shown < 3; i++) {
    JsonObject *e = json_array_get_object_element(ev, i);
    const char *date = feed_string(e, "date"), *title = feed_string(e, "title");
    if (!date || !title || strcmp(date, today) < 0) continue;
    int y, m, dd;
    if (sscanf(date, "%d-%d-%d", &y, &m, &dd) != 3) continue;
    GDateTime *d = g_date_time_new_local(y, m, dd, 12, 0, 0);
    if (!d) continue;
    GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
    gtk_widget_add_css_class(row, "ag");
    const char *kind = feed_string(e, "kind");
    if (kind && (!strcmp(kind, "festival") || !strcmp(kind, "holiday"))) gtk_widget_add_css_class(row, "fest");
    GtkWidget *when = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_add_css_class(when, "when");
    gtk_widget_set_size_request(when, 40, -1);
    gtk_widget_set_valign(when, GTK_ALIGN_CENTER);
    GtkWidget *wl = gtk_label_new(weekday_short(g_date_time_get_day_of_week(d) % 7));
    g_autofree char *dn = g_strdup_printf("%d", dd);
    GtkWidget *wn = gtk_label_new(dn);
    gtk_widget_add_css_class(wn, "b");
    gtk_widget_add_css_class(wn, "num");
    gtk_box_append(GTK_BOX(when), wl);
    gtk_box_append(GTK_BOX(when), wn);
    gtk_box_append(GTK_BOX(row), when);
    GtkWidget *what = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_valign(what, GTK_ALIGN_CENTER);
    gtk_widget_set_hexpand(what, TRUE);
    GtkWidget *tl = gtk_label_new(title);
    gtk_widget_add_css_class(tl, "b");
    gtk_label_set_xalign(GTK_LABEL(tl), 0);
    gtk_label_set_wrap(GTK_LABEL(tl), TRUE);
    gtk_box_append(GTK_BOX(what), tl);
    const char *detail = feed_string(e, "detail");
    if (detail) {
      GtkWidget *dl = gtk_label_new(detail);
      gtk_widget_add_css_class(dl, "s");
      gtk_label_set_xalign(GTK_LABEL(dl), 0);
      gtk_label_set_wrap(GTK_LABEL(dl), TRUE);
      gtk_box_append(GTK_BOX(what), dl);
    }
    gtk_box_append(GTK_BOX(row), what);
    gtk_box_append(GTK_BOX(agenda), row);
    g_date_time_unref(d);
    shown++;
  }
  gtk_widget_set_visible(agenda, shown > 0);
  g_date_time_unref(now);
}

void notify_feed_changed(void) {
  if (notify_visible()) build_today();
}

static void build_list(void) {
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(list))) gtk_box_remove(GTK_BOX(list), c);
  for (guint i = 0; notes && i < notes->len && i < 5; i++) gtk_box_append(GTK_BOX(list), note_card(notes->pdata[i]));
  gtk_widget_set_visible(empty, !notify_count());
  gtk_label_set_text(GTK_LABEL(empty), tr("no_notifications"));
  gtk_label_set_text(GTK_LABEL(head_l), tr("notifications"));
  gtk_button_set_label(GTK_BUTTON(clear_btn), tr("clear_all"));
  gtk_widget_set_visible(clear_btn, notify_count() > 0);
}

static void on_clear(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  g_ptr_array_set_size(notes, 0);
  build_list();
  bar_update();
}

/* ---- popup ---- */
static gboolean pop_hide(gpointer from_timer) {
  if (!from_timer && pop_timer) g_source_remove(pop_timer);
  pop_timer = 0;
  gtk_widget_set_visible(GTK_WIDGET(pop), FALSE);
  return G_SOURCE_REMOVE;
}

static void pop_click(GtkGestureClick *g, int n, double x, double y, gpointer d) {
  (void)g; (void)n; (void)x; (void)y; (void)d;
  pop_hide(NULL);
}

void notify_full(const char *icon, const char *from, const char *title, const char *body, gboolean urgent) {
  g_message("notification: %s: %s%s%s", from, title, body ? " | " : "", body ? body : "");
  /* The same message again (the same app blocked twice) replaces the earlier one instead of stacking. */
  for (guint i = 0; i < notes->len; i++) {
    Note *o = notes->pdata[i];
    if (!g_strcmp0(o->title, title ? title : "") && !g_strcmp0(o->body, body) && !g_strcmp0(o->from, from)) {
      g_ptr_array_remove_index(notes, i);
      break;
    }
  }
  Note *n = g_new0(Note, 1);
  n->icon = g_strdup(icon ? icon : "guard");
  n->from = g_strdup(from ? from : tr("khoj_os"));
  n->title = g_strdup(title ? title : "");
  n->body = g_strdup(body);
  n->urgent = urgent;
  n->at = g_date_time_new_now_local();
  g_ptr_array_insert(notes, 0, n);
  if (notes->len > 20) g_ptr_array_set_size(notes, 20);
  if (notify_visible()) build_list();
  else if (!lock_active()) {
    GtkWidget *c;
    while ((c = gtk_widget_get_first_child(pop_box))) gtk_box_remove(GTK_BOX(pop_box), c);
    gtk_box_append(GTK_BOX(pop_box), note_card(n));
    gtk_window_present(pop);
    if (pop_timer) g_source_remove(pop_timer);
    pop_timer = g_timeout_add_seconds(next_secs > 0 ? next_secs : 6, pop_hide, GINT_TO_POINTER(1));
  }
  next_secs = 0;
  bar_update();
}

/* A notification that stays up for `seconds` (-1: until notify_remove), for the system notices (sysnotice.c). */
void notify_show(const char *icon, const char *from, const char *title, const char *body, gboolean urgent, int seconds) {
  next_secs = seconds < 0 ? 24 * 3600 : seconds;
  notify_full(icon, from, title, body, urgent);
}

/* Takes a notification away (its notice is over): from the list, and the popup if it is the one up. */
void notify_remove(const char *title, const char *body) {
  for (guint i = 0; notes && i < notes->len; i++) {
    Note *o = notes->pdata[i];
    if (!g_strcmp0(o->title, title) && !g_strcmp0(o->body, body)) {
      gboolean top = i == 0;
      g_ptr_array_remove_index(notes, i);
      if (top && gtk_widget_get_visible(GTK_WIDGET(pop))) pop_hide(NULL);
      if (notify_visible()) build_list();
      bar_update();
      return;
    }
  }
}

void toast_for(const char *icon, const char *title, const char *body, int seconds) {
  next_secs = seconds;
  toast(icon, title, body);
  next_secs = 0;
}

/* The shell's own messages, by icon: "lock" (an app is not allowed) and "clock" come from the guardian's rules. */
void toast(const char *icon, const char *title, const char *body) {
  gboolean guardian = icon && (!strcmp(icon, "lock") || !strcmp(icon, "clock"));
  notify_full(guardian ? "guard" : "update", guardian ? tr("guardian") : tr("khoj_os"), title, body, guardian);
}

void notify_init(void) {
  notes = g_ptr_array_new_with_free_func(note_free);
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(card, "sheet");
  gtk_widget_add_css_class(card, "nc");
  gtk_widget_set_overflow(card, GTK_OVERFLOW_HIDDEN);
  GtkWidget *top = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(top, "nc-top");
  cal_title = gtk_label_new(NULL);
  gtk_widget_add_css_class(cal_title, "h2");
  gtk_label_set_xalign(GTK_LABEL(cal_title), 0);
  gtk_box_append(GTK_BOX(top), cal_title);
  day_note = gtk_label_new(NULL);
  gtk_widget_add_css_class(day_note, "sub");
  gtk_label_set_xalign(GTK_LABEL(day_note), 0);
  gtk_box_append(GTK_BOX(top), day_note);
  cal_grid = gtk_grid_new();
  gtk_widget_add_css_class(cal_grid, "week");
  gtk_grid_set_column_homogeneous(GTK_GRID(cal_grid), TRUE);
  gtk_grid_set_column_spacing(GTK_GRID(cal_grid), 4);
  gtk_box_append(GTK_BOX(top), cal_grid);
  gtk_box_append(GTK_BOX(card), top);
  agenda = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
  gtk_widget_add_css_class(agenda, "agenda");
  gtk_widget_set_visible(agenda, FALSE);
  gtk_box_append(GTK_BOX(card), agenda);

  GtkWidget *head = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(head, "nc-sec");
  head_l = gtk_label_new(NULL);
  gtk_widget_add_css_class(head_l, "h3");
  gtk_widget_set_hexpand(head_l, TRUE);
  gtk_label_set_xalign(GTK_LABEL(head_l), 0);
  gtk_box_append(GTK_BOX(head), head_l);
  clear_btn = gtk_button_new_with_label("");
  gtk_widget_add_css_class(clear_btn, "link-btn");
  g_signal_connect(clear_btn, "clicked", G_CALLBACK(on_clear), NULL);
  gtk_box_append(GTK_BOX(head), clear_btn);
  gtk_box_append(GTK_BOX(card), head);
  GtkWidget *scroll = gtk_scrolled_window_new();
  gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(scroll), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
  gtk_scrolled_window_set_propagate_natural_height(GTK_SCROLLED_WINDOW(scroll), TRUE);
  gtk_widget_set_vexpand(scroll, TRUE);
  GtkWidget *np = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
  gtk_widget_add_css_class(np, "nc-list");
  list = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
  gtk_box_append(GTK_BOX(np), list);
  empty = gtk_label_new(NULL);
  gtk_widget_add_css_class(empty, "nc-empty");
  gtk_box_append(GTK_BOX(np), empty);
  gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), np);
  gtk_box_append(GTK_BOX(card), scroll);

  gtk_widget_set_size_request(card, 384, -1);
  gtk_widget_set_margin_end(card, shell_token("fly_margin", 12));
  gtk_widget_set_margin_top(card, shell_token("fly_margin", 12));
  gtk_widget_set_margin_bottom(card, shell_token("start_bottom", 10));
  panel = panel_new("khoj-notifications", card, GTK_ALIGN_END, GTK_ALIGN_FILL, FALSE);
  panel_on_hide(panel, bar_update);

  /* popup */
  pop = layer_window("khoj-toast", GTK_LAYER_SHELL_LAYER_OVERLAY, FALSE);
  gtk_layer_set_anchor(pop, GTK_LAYER_SHELL_EDGE_BOTTOM, TRUE);
  gtk_layer_set_anchor(pop, GTK_LAYER_SHELL_EDGE_RIGHT, TRUE);
  pop_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(pop_box, "sheet");
  gtk_widget_add_css_class(pop_box, "toast-pop");
  /* The surface is the sheet plus room for its whole shadow (14 px blur, 4 px down), so the shadow fades out
   * inside it instead of stopping at a hard edge. */
  GtkWidget *pad = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_margin_start(pop_box, 18);
  gtk_widget_set_margin_top(pop_box, 14);
  gtk_widget_set_margin_end(pop_box, 16);
  gtk_widget_set_margin_bottom(pop_box, 18);
  gtk_box_append(GTK_BOX(pad), pop_box);
  gtk_window_set_child(pop, pad);
  GtkGesture *g = gtk_gesture_click_new();
  g_signal_connect(g, "pressed", G_CALLBACK(pop_click), NULL);
  gtk_widget_add_controller(pop_box, GTK_EVENT_CONTROLLER(g));
}

gboolean notify_visible(void) { return panel && panel_visible(panel); }

void notify_show(gboolean show) {
  if (!panel) return;
  if (show) {
    launcher_show(FALSE);
    quick_show(FALSE);
    power_show(FALSE);
    pop_hide(NULL);
    build_list();
    build_today();
    feed_refresh(FALSE);
    panel_show(panel, TRUE);
  } else {
    panel_show(panel, FALSE);
  }
  bar_update();
}

void notify_toggle(void) { notify_show(!notify_visible()); }

/* The volume keys: a small sheet above the tray with the new level. */
void osd_volume(void) {
  if (!pop || !audio_available() || lock_active()) return;
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(pop_box))) gtk_box_remove(GTK_BOX(pop_box), c);
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(row, "osd");
  GtkWidget *ic = k_icon_new("volume", 18);
  gtk_widget_set_opacity(ic, audio_muted() ? 0.45 : 1);
  gtk_box_append(GTK_BOX(row), ic);
  GtkWidget *bar = gtk_progress_bar_new();
  gtk_widget_add_css_class(bar, "k-meter");
  gtk_widget_set_hexpand(bar, TRUE);
  gtk_widget_set_valign(bar, GTK_ALIGN_CENTER);
  gtk_progress_bar_set_fraction(GTK_PROGRESS_BAR(bar), audio_muted() ? 0 : audio_percent() / 100.0);
  gtk_box_append(GTK_BOX(row), bar);
  g_autofree char *v = g_strdup_printf("%d", audio_muted() ? 0 : audio_percent());
  GtkWidget *vl = gtk_label_new(v);
  gtk_widget_add_css_class(vl, "num");
  gtk_box_append(GTK_BOX(row), vl);
  gtk_box_append(GTK_BOX(pop_box), row);
  gtk_window_present(pop);
  if (pop_timer) g_source_remove(pop_timer);
  pop_timer = g_timeout_add(1500, pop_hide, GINT_TO_POINTER(1));
}
