/* Notifications (Abhrak): a popup above the tray for each new one, and the notification centre (from the clock or
 * the bell) with the list and a month calendar. Notifications come from the shell itself: app blocks, computer
 * time warnings, network and power errors. They live only in memory and are never sent anywhere. */
#include "panel.h"
#include <gtk4-layer-shell.h>
#include <string.h>

typedef struct {
  char *icon, *from, *title, *body;
  gboolean urgent;
  GDateTime *at;
} Note;

static GPtrArray *notes;      /* Note*, newest first */
static Panel *panel;
static GtkWidget *list, *empty, *head_l, *clear_btn, *cal_title, *cal_grid;
static int cal_y, cal_m;      /* month shown */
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

/* ---- calendar ---- */
static void build_calendar(void) {
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(cal_grid))) gtk_grid_remove(GTK_GRID(cal_grid), c);
  GDateTime *now = g_date_time_new_now_local();
  if (cal_m == g_date_time_get_month(now) && cal_y == g_date_time_get_year(now)) {
    g_autofree char *t = fmt_date_long(now);
    gtk_label_set_text(GTK_LABEL(cal_title), t);
  } else {
    g_autofree char *t = g_strdup_printf("%s %d", month_name(cal_m), cal_y);
    gtk_label_set_text(GTK_LABEL(cal_title), t);
  }
  for (int d = 0; d < 7; d++) {
    GtkWidget *l = gtk_label_new(weekday_short2(d));
    gtk_widget_add_css_class(l, "dow");
    gtk_grid_attach(GTK_GRID(cal_grid), l, d, 0, 1, 1);
  }
  GDateTime *first = g_date_time_new_local(cal_y, cal_m, 1, 0, 0, 0);
  int lead = g_date_time_get_day_of_week(first) % 7;      /* Sunday = 0 */
  GDateTime *start = g_date_time_add_days(first, -lead);
  for (int i = 0; i < 42; i++) {
    GDateTime *d = g_date_time_add_days(start, i);
    if (i >= 35 && g_date_time_get_month(d) != cal_m) { g_date_time_unref(d); break; }
    g_autofree char *s = g_strdup_printf("%d", g_date_time_get_day_of_month(d));
    GtkWidget *l = gtk_label_new(s);
    gtk_widget_add_css_class(l, "day");
    gtk_widget_add_css_class(l, "num");
    gtk_widget_set_halign(l, GTK_ALIGN_CENTER);
    if (g_date_time_get_month(d) != cal_m) gtk_widget_add_css_class(l, "mute");
    else if (i % 7 == 0) gtk_widget_add_css_class(l, "sun");
    if (g_date_time_get_year(d) == g_date_time_get_year(now) && g_date_time_get_day_of_year(d) == g_date_time_get_day_of_year(now))
      gtk_widget_add_css_class(l, "today");
    gtk_grid_attach(GTK_GRID(cal_grid), l, i % 7, 1 + i / 7, 1, 1);
    g_date_time_unref(d);
  }
  g_date_time_unref(start);
  g_date_time_unref(first);
  g_date_time_unref(now);
}

static void cal_move(GtkButton *b, gpointer d) {
  (void)b;
  cal_m += GPOINTER_TO_INT(d);
  if (cal_m < 1) { cal_m = 12; cal_y--; }
  if (cal_m > 12) { cal_m = 1; cal_y++; }
  build_calendar();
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
  GDateTime *now = g_date_time_new_now_local();
  cal_y = g_date_time_get_year(now);
  cal_m = g_date_time_get_month(now);
  g_date_time_unref(now);

  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
  gtk_widget_add_css_class(card, "nc");

  GtkWidget *np = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
  gtk_widget_add_css_class(np, "sheet");
  gtk_widget_add_css_class(np, "notes");
  GtkWidget *head = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(head, "nc-head");
  head_l = gtk_label_new(NULL);
  gtk_widget_add_css_class(head_l, "k-section");
  gtk_widget_set_hexpand(head_l, TRUE);
  gtk_label_set_xalign(GTK_LABEL(head_l), 0);
  gtk_box_append(GTK_BOX(head), head_l);
  clear_btn = gtk_button_new_with_label("");
  gtk_widget_add_css_class(clear_btn, "btn");
  gtk_widget_add_css_class(clear_btn, "compact");
  g_signal_connect(clear_btn, "clicked", G_CALLBACK(on_clear), NULL);
  gtk_box_append(GTK_BOX(head), clear_btn);
  gtk_box_append(GTK_BOX(np), head);
  list = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
  gtk_box_append(GTK_BOX(np), list);
  empty = gtk_label_new(NULL);
  gtk_widget_add_css_class(empty, "nc-empty");
  gtk_box_append(GTK_BOX(np), empty);
  gtk_box_append(GTK_BOX(card), np);

  GtkWidget *cal = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
  gtk_widget_add_css_class(cal, "sheet");
  gtk_widget_add_css_class(cal, "cal");
  GtkWidget *ch = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
  gtk_widget_add_css_class(ch, "cal-head");
  cal_title = gtk_label_new(NULL);
  gtk_widget_add_css_class(cal_title, "b");
  gtk_widget_set_hexpand(cal_title, TRUE);
  gtk_label_set_xalign(GTK_LABEL(cal_title), 0);
  gtk_box_append(GTK_BOX(ch), cal_title);
  const char *ic[] = { "up", "down" };
  for (int i = 0; i < 2; i++) {
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "icon-btn");
    gtk_button_set_child(GTK_BUTTON(b), k_icon_new(ic[i], 12));
    g_signal_connect(b, "clicked", G_CALLBACK(cal_move), GINT_TO_POINTER(i ? 1 : -1));
    gtk_box_append(GTK_BOX(ch), b);
  }
  gtk_box_append(GTK_BOX(cal), ch);
  cal_grid = gtk_grid_new();
  gtk_grid_set_column_homogeneous(GTK_GRID(cal_grid), TRUE);
  gtk_grid_set_row_spacing(GTK_GRID(cal_grid), 2);
  gtk_box_append(GTK_BOX(cal), cal_grid);
  gtk_box_append(GTK_BOX(card), cal);

  gtk_widget_set_size_request(card, 380, -1);
  gtk_widget_set_margin_end(card, shell_token("fly_margin", 12));
  gtk_widget_set_margin_top(card, shell_token("fly_margin", 12));
  gtk_widget_set_margin_bottom(card, shell_token("start_bottom", 10));
  panel = panel_new("khoj-notifications", card, GTK_ALIGN_END, GTK_ALIGN_END, FALSE);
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
    GDateTime *now = g_date_time_new_now_local();
    cal_y = g_date_time_get_year(now);
    cal_m = g_date_time_get_month(now);
    g_date_time_unref(now);
    build_list();
    build_calendar();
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
