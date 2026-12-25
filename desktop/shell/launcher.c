/* Start (Abhrak): search, the pinned apps in a 6-column grid, and the student with today's time left and the power
 * button. Opens from the needle on the taskbar or the Super key. */
#include "panel.h"
#include <string.h>

static Panel *panel;
static GtkWidget *search, *grid, *empty, *title, *all_btn, *all_lbl, *who_n, *who_s, *avatar_l, *meter, *meter_l, *meter_bar;
static GtkWidget *power_btn;
static char *built;
static gboolean show_all;

static void on_tile(GtkButton *b, gpointer d) {
  (void)b;
  apps_launch(d);
}

static gboolean filter(GtkFlowBoxChild *child, gpointer d) {
  (void)d;
  KApp *a = g_object_get_data(G_OBJECT(child), "app");
  if (!a) return TRUE;   /* GtkFlowBox filters a child as it is added, before its app is set */
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  if (!q || !*q) return show_all || a->pinned;
  g_autofree char *ql = g_utf8_casefold(q, -1);
  const char *names[] = { a->name_en, a->name_hi, a->id };
  for (int i = 0; i < 3; i++) {
    if (!names[i]) continue;
    g_autofree char *n = g_utf8_casefold(names[i], -1);
    if (strstr(n, ql)) return TRUE;
  }
  return FALSE;
}

static void refilter(void) {
  gtk_flow_box_invalidate_filter(GTK_FLOW_BOX(grid));
  gboolean any = FALSE;
  for (GtkWidget *c = gtk_widget_get_first_child(grid); c; c = gtk_widget_get_next_sibling(c))
    if (filter(GTK_FLOW_BOX_CHILD(c), NULL)) { any = TRUE; break; }
  gtk_widget_set_visible(empty, !any);
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  gtk_widget_set_visible(all_btn, !q || !*q);
  gtk_label_set_text(GTK_LABEL(title), (q && *q) ? tr("apps") : show_all ? tr("all_apps") : tr("pinned"));
  gtk_label_set_text(GTK_LABEL(all_lbl), show_all ? tr("pinned") : tr("all_apps"));
}

static void on_search(GtkSearchEntry *e, gpointer d) { (void)e; (void)d; refilter(); }

static void on_activate(GtkSearchEntry *e, gpointer d) {
  (void)e; (void)d;
  for (GtkWidget *c = gtk_widget_get_first_child(grid); c; c = gtk_widget_get_next_sibling(c))
    if (filter(GTK_FLOW_BOX_CHILD(c), NULL)) { apps_launch(g_object_get_data(G_OBJECT(c), "app")); return; }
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
  gtk_flow_box_remove_all(GTK_FLOW_BOX(grid));
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *a = all->pdata[i];
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "app");
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    g_autofree char *icon = g_strdup_printf("tile-%s", a->icon);
    GtkWidget *ic = k_icon_new(icon, shell_token("start_tile", 36));
    gtk_widget_set_halign(ic, GTK_ALIGN_CENTER);
    gtk_box_append(GTK_BOX(box), ic);
    GtkWidget *l = gtk_label_new(app_name(a));
    gtk_label_set_ellipsize(GTK_LABEL(l), PANGO_ELLIPSIZE_END);
    gtk_label_set_max_width_chars(GTK_LABEL(l), 11);
    gtk_box_append(GTK_BOX(box), l);
    gtk_button_set_child(GTK_BUTTON(b), box);
    g_signal_connect(b, "clicked", G_CALLBACK(on_tile), a);
    gtk_flow_box_append(GTK_FLOW_BOX(grid), b);
    GtkWidget *child = gtk_widget_get_parent(b);
    g_object_set_data(G_OBJECT(child), "app", a);
    gtk_widget_set_focusable(child, FALSE);
  }
  gtk_label_set_text(GTK_LABEL(empty), tr("no_results"));
  gtk_search_entry_set_placeholder_text(GTK_SEARCH_ENTRY(search), tr("search"));
  gtk_widget_set_tooltip_text(power_btn, tr("power"));
}

static void update_foot(void) {
  const PolicyState *p = policy();
  gtk_label_set_text(GTK_LABEL(who_n), tr("student"));
  gtk_label_set_text(GTK_LABEL(who_s), p->device_name && *p->device_name ? p->device_name : tr("khoj_os"));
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
  grid = gtk_flow_box_new();
  gtk_flow_box_set_selection_mode(GTK_FLOW_BOX(grid), GTK_SELECTION_NONE);
  gtk_flow_box_set_homogeneous(GTK_FLOW_BOX(grid), TRUE);
  gtk_flow_box_set_row_spacing(GTK_FLOW_BOX(grid), 4);
  guint cols = (guint)shell_token("start_columns", 6);
  gtk_flow_box_set_min_children_per_line(GTK_FLOW_BOX(grid), cols);
  gtk_flow_box_set_max_children_per_line(GTK_FLOW_BOX(grid), cols);
  gtk_flow_box_set_filter_func(GTK_FLOW_BOX(grid), filter, NULL, NULL);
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
