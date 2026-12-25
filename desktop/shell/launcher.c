/* Start (Abhrak): search, the apps in a 6-column grid (a short last row is centred), and the student with today's time left and the power
 * button. Opens from the needle on the taskbar or the Super key. */
#include "panel.h"
#include <string.h>

static Panel *panel;
static GtkWidget *search, *grid, *empty, *title, *all_btn, *all_lbl, *who_n, *who_s, *avatar_l, *meter, *meter_l, *meter_bar;
static GtkWidget *power_btn;
static GPtrArray *tiles;   /* the app buttons (we hold a reference), laid out into rows by relayout() */
static guint cols = 6;
static char *built;
static gboolean show_all;

static void on_tile(GtkButton *b, gpointer d) {
  (void)b;
  apps_launch(d);
}

static gboolean matches(KApp *a) {
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  if (a->hidden) return FALSE;
  if (!q || !*q) return show_all || a->pinned;
  g_autofree char *ql = g_utf8_casefold(q, -1);
  const char *names[] = { a->name_en, a->name_hi, a->id, app_name(a) };
  for (int i = 0; i < 4; i++) {
    if (!names[i]) continue;
    g_autofree char *n = g_utf8_casefold(names[i], -1);
    if (strstr(n, ql)) return TRUE;
  }
  return FALSE;
}

/* Rows of `cols` tiles of one width; a short last row sits in the middle, as on a phone's home screen. */
static gboolean relayout(void) {
  for (guint i = 0; tiles && i < tiles->len; i++) {
    GtkWidget *t = tiles->pdata[i], *row = gtk_widget_get_parent(t);
    if (row) gtk_box_remove(GTK_BOX(row), t);
  }
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(grid))) gtk_box_remove(GTK_BOX(grid), c);
  /* Search results read from the left, under the search field; the app grid is centred. */
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  GtkAlign align = q && *q ? GTK_ALIGN_START : GTK_ALIGN_CENTER;
  GtkWidget *row = NULL;
  guint n = 0;
  for (guint i = 0; tiles && i < tiles->len; i++) {
    GtkWidget *t = tiles->pdata[i];
    if (!matches(g_object_get_data(G_OBJECT(t), "app"))) continue;
    if (n % cols == 0) {
      row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
      gtk_widget_set_halign(row, align);
      gtk_box_append(GTK_BOX(grid), row);
    }
    gtk_box_append(GTK_BOX(row), t);
    n++;
  }
  return n > 0;
}

static void refilter(void) {
  gboolean any = relayout();
  gtk_widget_set_visible(empty, !any);
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  gtk_widget_set_visible(all_btn, !q || !*q);
  gtk_label_set_text(GTK_LABEL(title), (q && *q) ? tr("apps") : show_all ? tr("all_apps") : tr("pinned"));
  gtk_label_set_text(GTK_LABEL(all_lbl), show_all ? tr("pinned") : tr("all_apps"));
}

static void on_search(GtkSearchEntry *e, gpointer d) { (void)e; (void)d; refilter(); }

static void on_activate(GtkSearchEntry *e, gpointer d) {
  (void)e; (void)d;
  for (guint i = 0; tiles && i < tiles->len; i++) {
    KApp *a = g_object_get_data(G_OBJECT(tiles->pdata[i]), "app");
    if (matches(a)) { apps_launch(a); return; }
  }
}

static void on_all(GtkButton *b, gpointer d) { (void)b; (void)d; show_all = !show_all; refilter(); }

static void on_power(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  launcher_show(FALSE);
  power_show(TRUE);
}

static void build(void) {
  if (!g_strcmp0(built, shell_lang())) return;
  g_free(built);
  built = g_strdup(shell_lang());
  if (tiles) {
    for (guint i = 0; i < tiles->len; i++) {
      GtkWidget *t = tiles->pdata[i], *row = gtk_widget_get_parent(t);
      if (row) gtk_box_remove(GTK_BOX(row), t);
    }
    g_ptr_array_unref(tiles);
  }
  tiles = g_ptr_array_new_with_free_func(g_object_unref);
  int tw = shell_token("start_tile_width", 97);
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *a = all->pdata[i];
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "app");
    gtk_widget_set_size_request(b, tw, -1);
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    g_autofree char *icon = g_strdup_printf("tile-%s", a->icon);
    GtkWidget *ic = k_icon_new(icon, shell_token("start_tile", 36));
    gtk_widget_set_halign(ic, GTK_ALIGN_CENTER);
    gtk_box_append(GTK_BOX(box), ic);
    GtkWidget *l = gtk_label_new(app_name(a));
    gtk_label_set_ellipsize(GTK_LABEL(l), PANGO_ELLIPSIZE_END);
    gtk_label_set_max_width_chars(GTK_LABEL(l), 11);
    gtk_label_set_wrap(GTK_LABEL(l), TRUE);
    gtk_label_set_lines(GTK_LABEL(l), 2);
    gtk_label_set_justify(GTK_LABEL(l), GTK_JUSTIFY_CENTER);
    gtk_box_append(GTK_BOX(box), l);
    gtk_button_set_child(GTK_BUTTON(b), box);
    g_signal_connect(b, "clicked", G_CALLBACK(on_tile), a);
    g_object_set_data(G_OBJECT(b), "app", a);
    g_ptr_array_add(tiles, g_object_ref_sink(b));
  }
  relayout();
  gtk_label_set_text(GTK_LABEL(empty), tr("no_results"));
  gtk_search_entry_set_placeholder_text(GTK_SEARCH_ENTRY(search), tr("search"));
  gtk_widget_set_tooltip_text(power_btn, tr("power"));
}

static void update_foot(void) {
  const PolicyState *p = policy();
  gtk_label_set_text(GTK_LABEL(who_n), tr("student"));
  /* A school may name the computer "Class 7 · Lab PC": a list reads with a comma, in English and Hindi alike. */
  g_autofree char *dev = NULL;
  if (p->device_name && *p->device_name) {
    g_auto(GStrv) parts = g_strsplit(p->device_name, " · ", -1);
    dev = g_strjoinv(", ", parts);
  }
  gtk_label_set_text(GTK_LABEL(who_s), dev ? dev : tr("khoj_os"));
  gtk_widget_set_visible(who_s, TRUE);
  g_autofree char *initial = g_utf8_substring(tr("student"), 0, 1);
  gtk_label_set_text(GTK_LABEL(avatar_l), initial);
  gboolean limit = p->known && p->time_left >= 0;
  gtk_widget_set_visible(meter, limit);
  if (limit) {
    g_autofree char *m = fmt_minutes(p->time_left);
    GdkRGBA ink = { 0, 0, 0, 1 };
    shell_color("ink", &ink);
    g_autofree char *col = g_strdup_printf("#%02x%02x%02x", (int)(ink.red * 255), (int)(ink.green * 255),
                                           (int)(ink.blue * 255));
    g_autofree char *mk = g_markup_printf_escaped("<span weight=\"600\" foreground=\"%s\">%s</span> %s", col, m,
                                                  tr("left_today"));
    gtk_label_set_markup(GTK_LABEL(meter_l), mk);
    gtk_progress_bar_set_fraction(GTK_PROGRESS_BAR(meter_bar), policy_time_fraction());
  }
}

static GtkWidget *sec_head(GtkWidget **label, GtkWidget *btn) {
  GtkWidget *h = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(h, "sec-head");
  *label = gtk_label_new(NULL);
  gtk_widget_add_css_class(*label, "k-section");
  gtk_widget_set_hexpand(*label, TRUE);
  gtk_label_set_xalign(GTK_LABEL(*label), 0);
  gtk_box_append(GTK_BOX(h), *label);
  if (btn) gtk_box_append(GTK_BOX(h), btn);
  return h;
}

void launcher_init(void) {
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(card, "sheet");
  gtk_widget_add_css_class(card, "start");
  gtk_widget_set_overflow(card, GTK_OVERFLOW_HIDDEN);

  GtkWidget *ss = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(ss, "start-search");
  search = gtk_search_entry_new();
  gtk_widget_add_css_class(search, "k-search");
  g_signal_connect(search, "search-changed", G_CALLBACK(on_search), NULL);
  g_signal_connect(search, "activate", G_CALLBACK(on_activate), NULL);
  gtk_box_append(GTK_BOX(ss), search);
  gtk_box_append(GTK_BOX(card), ss);

  GtkWidget *sec = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(sec, "start-sec");
  GtkWidget *ab = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 4);
  all_lbl = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(ab), all_lbl);
  gtk_box_append(GTK_BOX(ab), k_icon_new("right", 11));
  all_btn = gtk_button_new();
  gtk_widget_add_css_class(all_btn, "btn");
  gtk_widget_set_valign(all_btn, GTK_ALIGN_CENTER);
  gtk_button_set_child(GTK_BUTTON(all_btn), ab);
  g_signal_connect(all_btn, "clicked", G_CALLBACK(on_all), NULL);
  gtk_box_append(GTK_BOX(sec), sec_head(&title, all_btn));
  grid = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  cols = (guint)MAX(1, shell_token("start_columns", 6));
  gtk_box_append(GTK_BOX(sec), grid);
  empty = gtk_label_new(NULL);
  gtk_widget_add_css_class(empty, "start-empty");
  gtk_label_set_xalign(GTK_LABEL(empty), 0);
  gtk_widget_set_visible(empty, FALSE);
  gtk_box_append(GTK_BOX(sec), empty);
  gtk_box_append(GTK_BOX(card), sec);

  GtkWidget *spacer = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_vexpand(spacer, TRUE);
  gtk_box_append(GTK_BOX(card), spacer);

  GtkWidget *foot = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(foot, "start-foot");
  GtkWidget *av = gtk_center_box_new();
  gtk_widget_add_css_class(av, "avatar");
  gtk_widget_set_valign(av, GTK_ALIGN_CENTER);
  avatar_l = gtk_label_new("S");
  gtk_center_box_set_center_widget(GTK_CENTER_BOX(av), avatar_l);
  gtk_box_append(GTK_BOX(foot), av);
  GtkWidget *who = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(who, "who");
  gtk_widget_set_valign(who, GTK_ALIGN_CENTER);
  gtk_widget_set_hexpand(who, TRUE);
  who_n = gtk_label_new(NULL);
  who_s = gtk_label_new(NULL);
  gtk_widget_add_css_class(who_n, "n");
  gtk_widget_add_css_class(who_s, "s");
  gtk_label_set_xalign(GTK_LABEL(who_n), 0);
  gtk_label_set_xalign(GTK_LABEL(who_s), 0);
  gtk_box_append(GTK_BOX(who), who_n);
  gtk_box_append(GTK_BOX(who), who_s);
  gtk_box_append(GTK_BOX(foot), who);
  meter = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
  gtk_widget_add_css_class(meter, "meter");
  meter_l = gtk_label_new(NULL);
  meter_bar = gtk_progress_bar_new();
  gtk_widget_add_css_class(meter_bar, "k-meter");
  gtk_widget_set_valign(meter_bar, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(meter), meter_l);
  gtk_box_append(GTK_BOX(meter), meter_bar);
  gtk_widget_set_valign(meter, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(foot), meter);
  power_btn = gtk_button_new();
  gtk_widget_add_css_class(power_btn, "icon-btn");
  gtk_widget_set_valign(power_btn, GTK_ALIGN_CENTER);
  gtk_widget_set_margin_start(power_btn, 14);
  gtk_button_set_child(GTK_BUTTON(power_btn), k_icon_new("power", 16));
  g_signal_connect(power_btn, "clicked", G_CALLBACK(on_power), NULL);
  gtk_box_append(GTK_BOX(foot), power_btn);
  gtk_box_append(GTK_BOX(card), foot);

  gtk_widget_set_size_request(card, shell_token("start_width", 640), -1);
  gtk_widget_set_margin_bottom(card, shell_token("start_bottom", 10));
  panel = panel_new("khoj-start", card, GTK_ALIGN_CENTER, GTK_ALIGN_END, FALSE);
  panel_set_keyboard(panel, TRUE);
  panel_on_hide(panel, bar_update);
}

gboolean launcher_visible(void) { return panel && panel_visible(panel); }

void launcher_show(gboolean show) {
  if (!panel) return;
  if (show) {
    quick_show(FALSE);
    notify_show(FALSE);
    power_show(FALSE);
    build();
    show_all = FALSE;
    gtk_editable_set_text(GTK_EDITABLE(search), "");
    refilter();
    update_foot();
    panel_show(panel, TRUE);
    gtk_widget_grab_focus(search);
  } else {
    panel_show(panel, FALSE);
  }
  bar_update();
}

void launcher_toggle(void) { launcher_show(!launcher_visible()); }
