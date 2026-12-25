/* Start (Abhrak, round 2): search on top, then two panes. Left, "Today": the date, the computer time (a ring with
 * "1:20 hours left" and when it ends), continue reading and homework. Right: the apps in a 4-column grid (a short
 * last row is centred) and recent files. At the foot: the student, Lock and power. Continue reading, homework and
 * recent files come from khoj-web's Start feed (feed.c); a section with nothing in it is not shown.
 * Opens from the Start button on the taskbar or the Super key. */
#include "panel.h"
#include <string.h>

static Panel *panel;
static GtkWidget *search, *grid, *empty, *title, *all_btn, *all_lbl, *who_n, *who_s, *avatar_l;
static GtkWidget *power_btn, *lock_btn;
static GtkWidget *today_pane, *today_h, *today_d, *hero_ring, *hero_hm, *hero_hl, *hero_t, *hero_s;
static GtkWidget *cont, *cont_k, *cont_t, *cont_bar, *cont_d;
static GtkWidget *hw_head, *hw_h, *hw_from, *hw_list;
static GtkWidget *recent_head, *recent_h, *recent_grid;
static GPtrArray *tiles;   /* the app buttons (we hold a reference), laid out into rows by relayout() */
static guint cols = 4;
static char *built;
static gboolean show_all;

static void on_tile(GtkButton *b, gpointer d) {
  (void)b;
  apps_launch(d);
}

static gboolean matches(KApp *a) {
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  if (a->hidden) return FALSE;
  if (!q || !*q) return show_all || a->pinned || a->flatpak;   /* what Khoj Apps installed shows with the rest */
  g_autofree char *ql = g_utf8_casefold(q, -1);
  const char *names[] = { a->name_en, a->name_hi, a->id, app_name(a) };
  for (int i = 0; i < 4; i++) {
    if (!names[i]) continue;
    g_autofree char *n = g_utf8_casefold(names[i], -1);
    if (strstr(n, ql)) return TRUE;
  }
  return FALSE;
}

static void clear_box(GtkWidget *box) {
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(box))) gtk_box_remove(GTK_BOX(box), c);
}

/* Rows of `cols` tiles of one width; a short last row sits in the middle. Search results read from the left. */
static gboolean relayout(void) {
  for (guint i = 0; tiles && i < tiles->len; i++) {
    GtkWidget *t = tiles->pdata[i], *row = gtk_widget_get_parent(t);
    if (row) gtk_box_remove(GTK_BOX(row), t);
  }
  clear_box(grid);
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  GtkAlign align = q && *q ? GTK_ALIGN_START : GTK_ALIGN_CENTER;
  GtkWidget *row = NULL;
  guint n = 0;
  for (guint i = 0; tiles && i < tiles->len; i++) {
    GtkWidget *t = tiles->pdata[i];
    if (!matches(g_object_get_data(G_OBJECT(t), "app"))) continue;
    if (n % cols == 0) {
      row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 4);
      gtk_box_set_homogeneous(GTK_BOX(row), FALSE);
      gtk_widget_set_halign(row, align);
      gtk_box_append(GTK_BOX(grid), row);
    }
    gtk_box_append(GTK_BOX(row), t);
    n++;
  }
  return n > 0;
}

static void update_recent(void);

static void refilter(void) {
  gboolean any = relayout();
  gtk_widget_set_visible(empty, !any);
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  gboolean searching = q && *q;
  gtk_widget_set_visible(all_btn, !searching);
  gtk_label_set_text(GTK_LABEL(title), searching ? tr("apps") : show_all ? tr("all_apps") : tr("pinned"));
  gtk_label_set_text(GTK_LABEL(all_lbl), show_all ? tr("pinned") : tr("all_apps"));
  update_recent();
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

static void on_lock(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  launcher_show(FALSE);
  lock_show(FALSE);
}

static void on_link(GtkButton *b, gpointer d) {
  (void)d;
  const char *link = g_object_get_data(G_OBJECT(b), "link");
  launcher_show(FALSE);
  if (link) shell_open_url(link);
}

static GtkWidget *label_cls(const char *cls, float xalign) {
  GtkWidget *l = gtk_label_new(NULL);
  gtk_widget_add_css_class(l, cls);
  gtk_label_set_xalign(GTK_LABEL(l), xalign);
  return l;
}

/* "Today" and its date, "Apps" and All apps: a section title with something at the right. */
static GtkWidget *pane_head(GtkWidget **h, GtkWidget **right_label, GtkWidget *right_widget) {
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_widget_add_css_class(row, "pane-h");
  *h = label_cls("h3", 0);
  gtk_widget_set_hexpand(*h, TRUE);
  gtk_widget_set_valign(*h, GTK_ALIGN_BASELINE_CENTER);
  gtk_box_append(GTK_BOX(row), *h);
  if (right_label) {
    *right_label = label_cls("aside", 1);
    gtk_widget_set_valign(*right_label, GTK_ALIGN_BASELINE_CENTER);
    gtk_box_append(GTK_BOX(row), *right_label);
  }
  if (right_widget) gtk_box_append(GTK_BOX(row), right_widget);
  return row;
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
  int tw = shell_token("start_tile_width", 92);
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *a = all->pdata[i];
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "app");
    gtk_widget_set_size_request(b, tw, -1);
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    g_autofree char *icon = app_tile_icon(a);
    GtkWidget *ic = k_icon_new(icon, shell_token("start_tile", 40));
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
  gtk_widget_set_tooltip_text(lock_btn, tr("lock"));
}

/* "Yesterday, 7:40 pm", "4:00 pm", "Monday" */
static char *when_text(const char *iso) {
  GDateTime *t0 = iso ? g_date_time_new_from_iso8601(iso, NULL) : NULL;
  if (!t0) return g_strdup("");
  GDateTime *t = g_date_time_to_local(t0), *now = g_date_time_new_now_local();
  g_date_time_unref(t0);
  int days = g_date_time_get_day_of_year(now) - g_date_time_get_day_of_year(t) +
             (g_date_time_get_year(now) - g_date_time_get_year(t)) * 365;
  g_autofree char *clock = fmt_clock(t);
  char *out;
  if (days <= 0) out = g_strdup(clock);
  else if (days == 1) out = trf("yesterday_at", clock, NULL);
  else if (days < 7) {
    g_autofree char *key = g_strdup_printf("days.%d", g_date_time_get_day_of_week(t) % 7);
    out = g_strdup(tr(key));
  } else out = fmt_date_short(t);
  g_date_time_unref(t);
  g_date_time_unref(now);
  return out;
}

static void update_today(void) {
  const PolicyState *p = policy();
  GDateTime *now = g_date_time_new_now_local();
  g_autofree char *d = fmt_date_long(now);   /* "Tuesday, 14 July" */
  gtk_label_set_text(GTK_LABEL(today_h), tr("today"));
  gtk_label_set_text(GTK_LABEL(today_d), d);
  gboolean limit = p->known && p->time_left >= 0;
  gtk_widget_set_visible(hero_ring, limit);
  if (limit) {
    g_autofree char *hm = g_strdup_printf("%d:%02d", p->time_left / 60, p->time_left % 60);
    gtk_label_set_text(GTK_LABEL(hero_hm), hm);
    gtk_label_set_text(GTK_LABEL(hero_hl), tr("hours_left"));
    k_ring_set(K_RING(g_object_get_data(G_OBJECT(hero_ring), "ring")), policy_time_fraction());
    GDateTime *end = g_date_time_add_minutes(now, p->time_left);
    g_autofree char *e = fmt_clock(end);
    g_date_time_unref(end);
    g_autofree char *s = trf("time_ends_set", e, NULL);
    gtk_label_set_text(GTK_LABEL(hero_t), tr("computer_time"));
    gtk_label_set_text(GTK_LABEL(hero_s), s);
  } else {
    gtk_label_set_text(GTK_LABEL(hero_t), tr("computer_time"));
    gtk_label_set_text(GTK_LABEL(hero_s), tr("no_limit"));
  }
  g_date_time_unref(now);

  JsonObject *c = feed_member("continue");
  const char *ct = feed_string(c, "title");
  gtk_widget_set_visible(cont, ct != NULL);
  if (ct) {
    gtk_label_set_text(GTK_LABEL(cont_k), tr("continue_reading"));
    gtk_label_set_text(GTK_LABEL(cont_t), ct);
    const char *cd = feed_string(c, "detail");
    gtk_label_set_text(GTK_LABEL(cont_d), cd ? cd : "");
    gtk_widget_set_visible(cont_d, cd != NULL);
    double pr = json_object_get_double_member_with_default(c, "progress", -1);
    gtk_widget_set_visible(cont_bar, pr >= 0);
    if (pr >= 0) gtk_progress_bar_set_fraction(GTK_PROGRESS_BAR(cont_bar), CLAMP(pr, 0, 1));
    g_object_set_data_full(G_OBJECT(cont), "link", g_strdup(feed_string(c, "link")), g_free);
  }

  JsonArray *hw = feed_array("homework");
  guint n = hw ? json_array_get_length(hw) : 0;
  gtk_widget_set_visible(hw_head, n > 0);
  gtk_widget_set_visible(hw_list, n > 0);
  clear_box(hw_list);
  gtk_label_set_text(GTK_LABEL(hw_h), tr("homework"));
  const char *from = feed_string(feed_object(), "homework_from");
  g_autofree char *fl = from ? trf("homework_from", from, NULL) : NULL;
  gtk_label_set_text(GTK_LABEL(hw_from), fl ? fl : "");
  for (guint i = 0; i < n && i < 4; i++) {
    JsonObject *o = json_array_get_object_element(hw, i);
    const char *text = feed_string(o, "text");
    if (!text) continue;
    gboolean done = json_object_get_boolean_member_with_default(o, "done", FALSE);
    GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    gtk_widget_add_css_class(row, "hw-i");
    if (done) gtk_widget_add_css_class(row, "done");
    GtkWidget *ck = gtk_center_box_new();
    gtk_widget_add_css_class(ck, "check");
    if (!done) gtk_widget_add_css_class(ck, "off");
    else gtk_center_box_set_center_widget(GTK_CENTER_BOX(ck), k_icon_new("check", 12));
    gtk_widget_set_valign(ck, GTK_ALIGN_START);
    gtk_box_append(GTK_BOX(row), ck);
    GtkWidget *l = label_cls("t", 0);
    gtk_label_set_text(GTK_LABEL(l), text);
    gtk_label_set_wrap(GTK_LABEL(l), TRUE);
    gtk_label_set_max_width_chars(GTK_LABEL(l), 40);
    gtk_box_append(GTK_BOX(row), l);
    gtk_box_append(GTK_BOX(hw_list), row);
  }
}

static void update_recent(void) {
  const char *q = gtk_editable_get_text(GTK_EDITABLE(search));
  JsonArray *rc = feed_array("recent");
  guint n = rc ? json_array_get_length(rc) : 0;
  gboolean show = n > 0 && !(q && *q) && !show_all;
  gtk_widget_set_visible(recent_head, show);
  gtk_widget_set_visible(recent_grid, show);
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(recent_grid))) gtk_grid_remove(GTK_GRID(recent_grid), c);
  gtk_label_set_text(GTK_LABEL(recent_h), tr("recent"));
  for (guint i = 0, k = 0; show && i < n && k < 4; i++) {
    JsonObject *o = json_array_get_object_element(rc, i);
    const char *t = feed_string(o, "title");
    if (!t) continue;
    KApp *a = feed_string(o, "app") ? apps_find(feed_string(o, "app")) : NULL;
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "recent-i");
    GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
    g_autofree char *icon = a ? app_tile_icon(a) : g_strdup("tile-files");
    GtkWidget *ic = k_icon_new(icon, 24);
    gtk_widget_set_valign(ic, GTK_ALIGN_CENTER);
    gtk_box_append(GTK_BOX(row), ic);
    GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    GtkWidget *tl = label_cls("b", 0);
    gtk_label_set_text(GTK_LABEL(tl), t);
    gtk_label_set_ellipsize(GTK_LABEL(tl), PANGO_ELLIPSIZE_END);
    gtk_label_set_max_width_chars(GTK_LABEL(tl), 22);
    GtkWidget *wl = label_cls("s", 0);
    g_autofree char *w = when_text(feed_string(o, "when"));
    gtk_label_set_text(GTK_LABEL(wl), w);
    gtk_box_append(GTK_BOX(col), tl);
    gtk_box_append(GTK_BOX(col), wl);
    gtk_box_append(GTK_BOX(row), col);
    gtk_button_set_child(GTK_BUTTON(b), row);
    g_object_set_data_full(G_OBJECT(b), "link", g_strdup(feed_string(o, "link")), g_free);
    g_signal_connect(b, "clicked", G_CALLBACK(on_link), NULL);
    gtk_grid_attach(GTK_GRID(recent_grid), b, k % 2, k / 2, 1, 1);
    k++;
  }
}

static void update_foot(void) {
  const char *who = profile_active() ? profile_name() : tr("student");
  gtk_label_set_text(GTK_LABEL(who_n), who);
  /* No subtitle: the computer's name is not the student's (and stays in English); a profile's class would go here. */
  gtk_widget_set_visible(who_s, FALSE);
  g_autofree char *initial = first_grapheme(who);
  gtk_label_set_text(GTK_LABEL(avatar_l), initial);
}

void launcher_feed_changed(void) {
  if (!launcher_visible()) return;
  update_today();
  update_recent();
}

static GtkWidget *icon_button(const char *icon, GCallback cb) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, "icon-btn");
  gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
  gtk_button_set_child(GTK_BUTTON(b), k_icon_new(icon, 16));
  g_signal_connect(b, "clicked", cb, NULL);
  return b;
}

static GtkWidget *build_today(void) {
  today_pane = gtk_box_new(GTK_ORIENTATION_VERTICAL, 12);
  gtk_widget_add_css_class(today_pane, "today");
  gtk_widget_set_size_request(today_pane, 272, -1);
  gtk_box_append(GTK_BOX(today_pane), pane_head(&today_h, &today_d, NULL));

  GtkWidget *hero = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(hero, "hero");
  hero_ring = gtk_overlay_new();
  GtkWidget *ring = k_ring_new(88, 7);
  gtk_overlay_set_child(GTK_OVERLAY(hero_ring), ring);
  g_object_set_data(G_OBJECT(hero_ring), "ring", ring);
  GtkWidget *arc = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_halign(arc, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(arc, GTK_ALIGN_CENTER);
  hero_hm = label_cls("hm", 0.5);
  gtk_widget_add_css_class(hero_hm, "num");
  hero_hl = label_cls("hl", 0.5);
  gtk_box_append(GTK_BOX(arc), hero_hm);
  gtk_box_append(GTK_BOX(arc), hero_hl);
  gtk_overlay_add_overlay(GTK_OVERLAY(hero_ring), arc);
  gtk_box_append(GTK_BOX(hero), hero_ring);
  GtkWidget *ht = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(ht, GTK_ALIGN_CENTER);
  hero_t = label_cls("strong", 0);
  hero_s = label_cls("s", 0);
  gtk_label_set_wrap(GTK_LABEL(hero_s), TRUE);
  gtk_label_set_max_width_chars(GTK_LABEL(hero_s), 20);
  gtk_box_append(GTK_BOX(ht), hero_t);
  gtk_box_append(GTK_BOX(ht), hero_s);
  gtk_box_append(GTK_BOX(hero), ht);
  gtk_box_append(GTK_BOX(today_pane), hero);

  cont = gtk_button_new();
  gtk_widget_add_css_class(cont, "cont");
  GtkWidget *cr = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  GtkWidget *cover = k_icon_new("tile-books", 36);
  gtk_widget_set_valign(cover, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(cr), cover);
  GtkWidget *cc = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_hexpand(cc, TRUE);
  cont_k = label_cls("s", 0);
  cont_t = label_cls("b", 0);
  gtk_label_set_ellipsize(GTK_LABEL(cont_t), PANGO_ELLIPSIZE_END);
  cont_bar = gtk_progress_bar_new();
  gtk_widget_add_css_class(cont_bar, "k-meter");
  cont_d = label_cls("s", 0);
  gtk_label_set_ellipsize(GTK_LABEL(cont_d), PANGO_ELLIPSIZE_END);
  gtk_box_append(GTK_BOX(cc), cont_k);
  gtk_box_append(GTK_BOX(cc), cont_t);
  gtk_box_append(GTK_BOX(cc), cont_bar);
  gtk_box_append(GTK_BOX(cc), cont_d);
  gtk_box_append(GTK_BOX(cr), cc);
  gtk_button_set_child(GTK_BUTTON(cont), cr);
  g_signal_connect(cont, "clicked", G_CALLBACK(on_link), NULL);
  gtk_widget_set_visible(cont, FALSE);
  gtk_box_append(GTK_BOX(today_pane), cont);

  hw_head = pane_head(&hw_h, &hw_from, NULL);
  gtk_widget_set_visible(hw_head, FALSE);
  gtk_box_append(GTK_BOX(today_pane), hw_head);
  hw_list = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  gtk_widget_add_css_class(hw_list, "hw");
  gtk_widget_set_visible(hw_list, FALSE);
  gtk_box_append(GTK_BOX(today_pane), hw_list);
  return today_pane;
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

  GtkWidget *panes = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 16);
  gtk_widget_add_css_class(panes, "start-panes");
  gtk_widget_set_vexpand(panes, TRUE);
  gtk_box_append(GTK_BOX(panes), build_today());

  GtkWidget *right = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(right, "apps-pane");
  gtk_widget_set_hexpand(right, TRUE);
  GtkWidget *ab = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 4);
  all_lbl = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(ab), all_lbl);
  gtk_box_append(GTK_BOX(ab), k_icon_new("right", 11));
  all_btn = gtk_button_new();
  gtk_widget_add_css_class(all_btn, "link-btn");
  gtk_widget_set_valign(all_btn, GTK_ALIGN_CENTER);
  gtk_button_set_child(GTK_BUTTON(all_btn), ab);
  g_signal_connect(all_btn, "clicked", G_CALLBACK(on_all), NULL);
  gtk_box_append(GTK_BOX(right), pane_head(&title, NULL, all_btn));
  grid = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  cols = (guint)MAX(1, shell_token("start_columns", 4));
  gtk_box_append(GTK_BOX(right), grid);
  empty = gtk_label_new(NULL);
  gtk_widget_add_css_class(empty, "start-empty");
  gtk_label_set_xalign(GTK_LABEL(empty), 0);
  gtk_widget_set_visible(empty, FALSE);
  gtk_box_append(GTK_BOX(right), empty);
  recent_head = pane_head(&recent_h, NULL, NULL);
  gtk_widget_add_css_class(recent_head, "recent-h");
  gtk_widget_set_visible(recent_head, FALSE);
  gtk_box_append(GTK_BOX(right), recent_head);
  recent_grid = gtk_grid_new();
  gtk_grid_set_column_spacing(GTK_GRID(recent_grid), 4);
  gtk_grid_set_row_spacing(GTK_GRID(recent_grid), 4);
  gtk_grid_set_column_homogeneous(GTK_GRID(recent_grid), TRUE);
  gtk_widget_set_visible(recent_grid, FALSE);
  gtk_box_append(GTK_BOX(right), recent_grid);
  gtk_box_append(GTK_BOX(panes), right);
  gtk_box_append(GTK_BOX(card), panes);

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
  lock_btn = icon_button("lock", G_CALLBACK(on_lock));
  gtk_box_append(GTK_BOX(foot), lock_btn);
  power_btn = icon_button("power", G_CALLBACK(on_power));
  gtk_box_append(GTK_BOX(foot), power_btn);
  gtk_box_append(GTK_BOX(card), foot);

  gtk_widget_set_size_request(card, shell_token("start_width", 720), -1);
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
    update_today();
    update_foot();
    feed_refresh(FALSE);
    panel_show(panel, TRUE);
    gtk_widget_grab_focus(search);
  } else {
    panel_show(panel, FALSE);
  }
  bar_update();
}

void launcher_apps_changed(void) { g_clear_pointer(&built, g_free); }

void launcher_toggle(void) { launcher_show(!launcher_visible()); }
