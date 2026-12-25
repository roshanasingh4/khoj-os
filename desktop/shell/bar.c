/* The taskbar (Abhrak): time left on the left; the launcher needle, pinned apps and open windows in the centre;
 * the on-screen keyboard, language, the tray (network, volume, battery), the clock and notifications on the right.
 * A 48 px bottom layer surface with an exclusive zone, so windows never cover it. */
#include "shell.h"
#include <gtk4-layer-shell.h>
#include <string.h>

static GtkWindow *win;
static GtkWidget *apps_box, *launcher_btn, *launcher_icon, *timeleft, *tl_ring, *tl1, *tl2, *tl_name;
static GtkWidget *lang_btn, *lang1, *lang2, *tray_btn, *net_icon, *vol_icon, *bat_icon;
static GtkWidget *clock_btn, *clock_time, *clock_date, *bell_btn, *badge, *osk_btn;
static GtkWidget *paused_btn, *paused_l;   /* "Internet paused" while the guardian or school paused it */
static char *signature;

static void on_launcher(GtkButton *b, gpointer d) { (void)b; (void)d; launcher_toggle(); }
static void on_tray(GtkButton *b, gpointer d) { (void)b; (void)d; quick_toggle(); }
static void on_clock(GtkButton *b, gpointer d) { (void)b; (void)d; notify_toggle(); }
/* The language the button switches to: English from any other language; from English, the computer's own
 * language (policyd's, set in setup), else Hindi. The full list of eight is in quick settings. */
/* The current language as a short mark in its own script: EN, हि, म, বা, த, తె, ગુ, ಕ. */
static const char *lang_mark(const char *code) {
  static const char *marks[][2] = { { "en", "EN" }, { "hi", "हि" }, { "mr", "म" }, { "bn", "বা" }, { "ta", "த" },
                                    { "te", "తె" }, { "gu", "ગુ" }, { "kn", "ಕ" } };
  for (guint i = 0; i < G_N_ELEMENTS(marks); i++) if (!g_strcmp0(code, marks[i][0])) return marks[i][1];
  return "EN";
}

static const char *lang_target(void) {
  if (strcmp(shell_lang(), "en")) return "en";
  const char *own = policy()->lang;
  return own[0] && strcmp(own, "en") ? own : "hi";
}
static void on_osk(GtkButton *b, gpointer d) { (void)b; (void)d; osk_command("toggle"); }
static void on_lang(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  shell_set_lang(lang_target());
}

/* ---- app buttons ---- */
typedef struct { KApp *app; GPtrArray *wins; } Slot;

static void slot_free(gpointer p) {
  Slot *s = p;
  g_ptr_array_unref(s->wins);
  g_free(s);
}

static void on_slot(GtkButton *b, gpointer d) {
  (void)d;
  KApp *app = g_object_get_data(G_OBJECT(b), "app");
  GPtrArray *wins = g_object_get_data(G_OBJECT(b), "wins");
  shell_close_panels();
  /* Drop windows that closed since the button was made. */
  GPtrArray *live = toplevels();
  for (guint i = wins ? wins->len : 0; i > 0; i--) {
    guint k;
    if (!live || !g_ptr_array_find(live, wins->pdata[i - 1], &k)) g_ptr_array_remove_index(wins, i - 1);
  }
  if (!wins || !wins->len) { if (app) apps_launch(app); return; }
  /* One window: show it, or minimise it if it is already in front. Several: go to the next one. */
  for (guint i = 0; i < wins->len; i++) {
    KTop *t = wins->pdata[i];
    if (t->activated && !t->minimized) {
      if (wins->len == 1) toplevel_minimize(t);
      else toplevel_activate(wins->pdata[(i + 1) % wins->len]);
      return;
    }
  }
  toplevel_activate(wins->pdata[0]);
}

static GtkWidget *tb_button(GtkWidget *icon, gboolean running) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, "tb-btn");
  gtk_widget_set_focus_on_click(b, FALSE);
  gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
  GtkWidget *ov = gtk_overlay_new();
  gtk_widget_set_halign(icon, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(icon, GTK_ALIGN_CENTER);
  gtk_overlay_set_child(GTK_OVERLAY(ov), icon);
  if (running) {
    GtkWidget *run = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_add_css_class(run, "tb-run");
    gtk_widget_set_halign(run, GTK_ALIGN_CENTER);
    gtk_widget_set_valign(run, GTK_ALIGN_END);
    gtk_overlay_add_overlay(GTK_OVERLAY(ov), run);
  }
  gtk_button_set_child(GTK_BUTTON(b), ov);
  return b;
}

static GtkWidget *slot_button(Slot *s) {
  g_autofree char *icon = g_strdup_printf("tile-%s", s->app ? s->app->icon : "browser");
  GtkWidget *b = tb_button(k_icon_new(icon, shell_token("task_icon", 26)), s->wins->len > 0);
  gboolean active = FALSE;
  for (guint i = 0; i < s->wins->len; i++) active |= ((KTop *)s->wins->pdata[i])->activated;
  if (active) gtk_widget_add_css_class(b, "focused");
  const char *tip = s->app ? app_name(s->app) : NULL;
  if (s->wins->len == 1 && ((KTop *)s->wins->pdata[0])->title && *((KTop *)s->wins->pdata[0])->title)
    tip = ((KTop *)s->wins->pdata[0])->title;
  if (tip) gtk_widget_set_tooltip_text(b, tip);
  g_object_set_data(G_OBJECT(b), "app", s->app);
  g_object_set_data_full(G_OBJECT(b), "wins", g_ptr_array_ref(s->wins), (GDestroyNotify)g_ptr_array_unref);
  g_signal_connect(b, "clicked", G_CALLBACK(on_slot), NULL);
  return b;
}

static void update_apps(void) {
  GPtrArray *slots = g_ptr_array_new_with_free_func(slot_free);
  GPtrArray *all = apps_all();
  for (guint i = 0; all && i < all->len; i++) {
    KApp *a = all->pdata[i];
    if (!a->pinned) continue;
    Slot *s = g_new0(Slot, 1);
    s->app = a;
    s->wins = g_ptr_array_new();
    g_ptr_array_add(slots, s);
  }
  GPtrArray *tops = toplevels();
  for (guint i = 0; tops && i < tops->len; i++) {
    KTop *t = tops->pdata[i];
    if (!t->ready) continue;
    KApp *a = apps_for_window(t->app_id);
    Slot *found = NULL;
    for (guint j = 0; a && j < slots->len && !found; j++)
      if (((Slot *)slots->pdata[j])->app == a) found = slots->pdata[j];
    if (!found) {
      found = g_new0(Slot, 1);
      found->app = a;
      found->wins = g_ptr_array_new();
      g_ptr_array_add(slots, found);
    }
    g_ptr_array_add(found->wins, t);
  }
  GString *sig = g_string_new(shell_lang());
  g_string_append(sig, shell_dark() ? "D" : "L");
  for (guint i = 0; i < slots->len; i++) {
    Slot *s = slots->pdata[i];
    g_string_append_printf(sig, "|%s", s->app ? s->app->id : "?");
    for (guint j = 0; j < s->wins->len; j++) {
      KTop *t = s->wins->pdata[j];
      g_string_append_printf(sig, ",%p%c%c:%s", t->handle, t->activated ? 'a' : '-', t->minimized ? 'm' : '-',
                             t->title ? t->title : "");
    }
  }
  if (g_strcmp0(sig->str, signature)) {
    g_free(signature);
    signature = g_strdup(sig->str);
    GtkWidget *c;
    while ((c = gtk_widget_get_first_child(apps_box))) gtk_box_remove(GTK_BOX(apps_box), c);
    for (guint i = 0; i < slots->len; i++) gtk_box_append(GTK_BOX(apps_box), slot_button(slots->pdata[i]));
  }
  g_string_free(sig, TRUE);
  g_ptr_array_unref(slots);
}

/* ---- tray ---- */
static const char *net_icon_name(const SysState *s) {
  if (s->net_kind && !strcmp(s->net_kind, "ethernet") && !strcmp(s->net_state, "connected")) return "monitor";
  return "wifi";
}

static void update_clock(void) {
  GDateTime *now = g_date_time_new_now_local();
  g_autofree char *t = fmt_clock(now);
  g_autofree char *d = fmt_date_short(now);
  gtk_label_set_text(GTK_LABEL(clock_time), t);
  gtk_label_set_text(GTK_LABEL(clock_date), d);
  g_date_time_unref(now);
}

static gboolean clock_tick(gpointer d) {
  (void)d;
  update_clock();
  GDateTime *now = g_date_time_new_now_local();
  int wait = 60 - g_date_time_get_second(now);
  g_date_time_unref(now);
  g_timeout_add_seconds(wait > 0 ? (guint)wait : 1, clock_tick, NULL);
  return G_SOURCE_REMOVE;
}

static void set_class(GtkWidget *w, const char *c, gboolean on) {
  if (on) gtk_widget_add_css_class(w, c); else gtk_widget_remove_css_class(w, c);
}

void bar_update(void) {
  if (!win) return;
  update_apps();
  const SysState *s = sys();
  k_icon_set_name(K_ICON(net_icon), net_icon_name(s));
  gboolean online = s->nm && (!strcmp(s->net_state, "connected") || !strcmp(s->net_state, "limited"));
  gtk_widget_set_opacity(net_icon, online ? 1.0 : 0.45);
  gtk_widget_set_visible(vol_icon, audio_available());
  gtk_widget_set_opacity(vol_icon, audio_muted() ? 0.45 : 1.0);
  gtk_widget_set_visible(bat_icon, s->battery);
  k_icon_set_name(K_ICON(bat_icon), battery_icon(s));
  k_icon_set_name(K_ICON(launcher_icon), shell_dark() ? "khoj-os-symbol-white" : "khoj-os-symbol-black");

  const PolicyState *p = policy();
  gtk_widget_set_visible(paused_btn, p->internet_paused);
  gtk_label_set_text(GTK_LABEL(paused_l), tr("internet_paused_pill"));
  gtk_widget_set_tooltip_text(paused_btn, tr("internet_paused_body"));
  /* One tray item: the profile's name (family profiles), the ring with an hourglass and "1:20"; the words in the
   * tooltip. The time is the profile's own when it has a limit (khoj-profiles), else the computer's. */
  int pl = profile_time_left();
  int tleft = pl >= 0 ? (p->known && p->time_left >= 0 ? MIN(pl, p->time_left) : pl) : (p->known ? p->time_left : -1);
  gboolean limit = tleft >= 0;
  const char *who = profile_active() ? profile_name() : NULL;
  gtk_widget_set_visible(tl_name, who != NULL);
  if (who) gtk_label_set_text(GTK_LABEL(tl_name), who);
  gtk_widget_set_visible(tl1, limit);
  gtk_widget_set_visible(gtk_widget_get_parent(tl_ring), limit);
  gtk_widget_set_visible(timeleft, limit || who);
  if (limit) {
    g_autofree char *hm = g_strdup_printf("%d:%02d", tleft / 60, tleft % 60);
    gtk_label_set_text(GTK_LABEL(tl1), hm);
    g_autofree char *m = fmt_minutes(tleft);
    g_autofree char *tip = who ? g_strdup_printf("%s: %s %s", who, m, tr("left_today")) : g_strdup_printf("%s %s", m, tr("left_today"));
    gtk_widget_set_tooltip_text(timeleft, tip);
    k_ring_set(K_RING(tl_ring), policy_time_fraction());   /* profile.json has no daily total: the computer's share */
  } else {
    gtk_widget_set_tooltip_text(timeleft, who);
  }
  /* Only the language it switches to, in that language's own script. */
  /* a bordered pill with the language now in use; clicking switches to English, or from English to the computer's
   * language (the full list is in quick settings) */
  gtk_label_set_text(GTK_LABEL(lang1), lang_mark(shell_lang()));
  g_autofree char *tip = g_strdup_printf("%s → %s", lang_display_name(shell_lang()), lang_display_name(lang_target()));
  gtk_widget_set_tooltip_text(lang_btn, tip);
  gtk_widget_set_visible(lang2, FALSE);
  int n = notify_count();
  gtk_widget_set_visible(badge, n > 0);
  g_autofree char *ns = g_strdup_printf("%d", n);
  gtk_label_set_text(GTK_LABEL(badge), ns);

  set_class(launcher_btn, "open", launcher_visible());
  set_class(tray_btn, "open", quick_visible());
  set_class(clock_btn, "open", notify_visible());
  gtk_widget_set_visible(osk_btn, osk_installed());
  set_class(osk_btn, "open", osk_visible());
  gtk_widget_set_tooltip_text(osk_btn, tr(osk_visible() ? "osk_hide" : "osk_show"));
  gtk_accessible_update_property(GTK_ACCESSIBLE(osk_btn), GTK_ACCESSIBLE_PROPERTY_LABEL, tr("osk"), -1);
  gtk_accessible_update_state(GTK_ACCESSIBLE(osk_btn), GTK_ACCESSIBLE_STATE_PRESSED,
                              osk_visible() ? GTK_ACCESSIBLE_TRISTATE_TRUE : GTK_ACCESSIBLE_TRISTATE_FALSE, -1);
  gtk_widget_set_tooltip_text(launcher_btn, tr("open_launcher"));
  gtk_widget_set_tooltip_text(tray_btn, tr("quick"));
  gtk_widget_set_tooltip_text(lang_btn, tr("language"));
  gtk_widget_set_tooltip_text(bell_btn, tr("notifications"));
  update_clock();
}

static GtkWidget *two_lines(GtkWidget **a, GtkWidget **b, const char *ca, const char *cb, float xalign) {
  GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(box, GTK_ALIGN_CENTER);
  *a = gtk_label_new(NULL);
  *b = gtk_label_new(NULL);
  gtk_widget_add_css_class(*a, ca);
  gtk_widget_add_css_class(*b, cb);
  gtk_label_set_xalign(GTK_LABEL(*a), xalign);
  gtk_label_set_xalign(GTK_LABEL(*b), xalign);
  gtk_box_append(GTK_BOX(box), *a);
  gtk_box_append(GTK_BOX(box), *b);
  return box;
}

static GtkWidget *flat_button(const char *css, GtkWidget *child, GCallback cb) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, css);
  gtk_widget_set_focus_on_click(b, FALSE);
  gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
  gtk_button_set_child(GTK_BUTTON(b), child);
  if (cb) g_signal_connect(b, "clicked", cb, NULL);
  return b;
}

void bar_init(void) {
  int h = shell_token("bar_height", 48);
  int ti = shell_token("tray_icon", 17);
  win = layer_window("khoj-taskbar", GTK_LAYER_SHELL_LAYER_TOP, FALSE);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_BOTTOM, TRUE);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_LEFT, TRUE);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_RIGHT, TRUE);
  gtk_layer_set_exclusive_zone(win, h);
  gtk_window_set_default_size(win, 800, h);

  GtkWidget *cb = gtk_center_box_new();
  gtk_widget_add_css_class(cb, "k-bar");
  gtk_widget_set_size_request(cb, -1, h);

  /* time left today: in the tray (below), an hourglass ring and "1:20" */
  GtkWidget *tlb = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
  GtkWidget *ring_ov = gtk_overlay_new();
  tl_ring = k_ring_new(24, 3);
  gtk_overlay_set_child(GTK_OVERLAY(ring_ov), tl_ring);
  GtkWidget *hg = k_icon_new("hourglass", 12);
  gtk_widget_add_css_class(hg, "hg");
  gtk_widget_set_halign(hg, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(hg, GTK_ALIGN_CENTER);
  gtk_overlay_add_overlay(GTK_OVERLAY(ring_ov), hg);
  gtk_widget_set_valign(ring_ov, GTK_ALIGN_CENTER);
  tl_name = gtk_label_new(NULL);   /* family profiles: whose time it is */
  gtk_widget_add_css_class(tl_name, "who");
  gtk_label_set_ellipsize(GTK_LABEL(tl_name), PANGO_ELLIPSIZE_END);
  gtk_label_set_max_width_chars(GTK_LABEL(tl_name), 12);
  gtk_widget_set_visible(tl_name, FALSE);
  gtk_box_append(GTK_BOX(tlb), tl_name);
  gtk_box_append(GTK_BOX(tlb), ring_ov);
  tl1 = gtk_label_new(NULL);
  gtk_widget_add_css_class(tl1, "t1");
  gtk_widget_add_css_class(tl1, "num");
  gtk_box_append(GTK_BOX(tlb), tl1);
  tl2 = NULL;
  timeleft = flat_button("timeleft", tlb, G_CALLBACK(on_tray));
  gtk_widget_set_visible(timeleft, FALSE);

  /* centre: the needle, then the apps */
  GtkWidget *center = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
  gtk_widget_add_css_class(center, "tb-center");
  launcher_icon = k_icon_new(shell_dark() ? "khoj-os-symbol-white" : "khoj-os-symbol-black", shell_token("launcher_icon", 26));   /* the one-colour Khoj OS symbol (branding/logo), a system button unlike the Browser tile */
  launcher_btn = tb_button(launcher_icon, FALSE);
  gtk_widget_add_css_class(launcher_btn, "launcher");
  g_signal_connect(launcher_btn, "clicked", G_CALLBACK(on_launcher), NULL);
  gtk_box_append(GTK_BOX(center), launcher_btn);
  apps_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
  gtk_box_append(GTK_BOX(center), apps_box);
  gtk_center_box_set_center_widget(GTK_CENTER_BOX(cb), center);

  /* right: language, tray, clock, notifications */
  GtkWidget *end = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
  gtk_widget_set_halign(end, GTK_ALIGN_END);
  /* The on-screen keyboard (osk/): opens and closes it; lit while it is open. */
  osk_btn = flat_button("osk-btn", k_icon_new("osk", ti + 3), G_CALLBACK(on_osk));
  gtk_widget_set_visible(osk_btn, FALSE);
  gtk_box_append(GTK_BOX(end), osk_btn);
  gtk_box_append(GTK_BOX(end), timeleft);   /* time left: the first thing in the tray, as in the mockups */
  lang_btn = flat_button("lang-btn", two_lines(&lang1, &lang2, "l1", "l2", 0.5), G_CALLBACK(on_lang));
  gtk_box_append(GTK_BOX(end), lang_btn);

  GtkWidget *tray = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
  net_icon = k_icon_new("wifi", ti);
  vol_icon = k_icon_new("volume", ti);
  bat_icon = k_icon_new("battery", ti);
  gtk_box_append(GTK_BOX(tray), net_icon);
  gtk_box_append(GTK_BOX(tray), vol_icon);
  gtk_box_append(GTK_BOX(tray), bat_icon);
  /* The internet paused from the dashboard: a pill before the tray; it opens quick settings like the tray. */
  GtkWidget *pb = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
  gtk_box_append(GTK_BOX(pb), k_icon_new("wifi-off", ti - 2));
  paused_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(pb), paused_l);
  paused_btn = flat_button("status-pill", pb, G_CALLBACK(on_tray));
  gtk_widget_set_visible(paused_btn, FALSE);
  gtk_box_append(GTK_BOX(end), paused_btn);
  tray_btn = flat_button("tray-pill", tray, G_CALLBACK(on_tray));
  gtk_box_append(GTK_BOX(end), tray_btn);

  clock_btn = flat_button("clock", two_lines(&clock_time, &clock_date, "c1", "c2", 1), G_CALLBACK(on_clock));
  gtk_widget_add_css_class(clock_btn, "num");
  gtk_box_append(GTK_BOX(end), clock_btn);

  GtkWidget *bell_ov = gtk_overlay_new();
  GtkWidget *bell = k_icon_new("bell", ti);
  gtk_widget_set_halign(bell, GTK_ALIGN_CENTER);
  gtk_overlay_set_child(GTK_OVERLAY(bell_ov), bell);
  badge = gtk_label_new("0");
  gtk_widget_add_css_class(badge, "badge");
  gtk_widget_set_halign(badge, GTK_ALIGN_END);
  gtk_widget_set_valign(badge, GTK_ALIGN_START);
  gtk_overlay_add_overlay(GTK_OVERLAY(bell_ov), badge);
  bell_btn = flat_button("bell", bell_ov, G_CALLBACK(on_clock));
  gtk_box_append(GTK_BOX(end), bell_btn);
  gtk_center_box_set_end_widget(GTK_CENTER_BOX(cb), end);

  gtk_window_set_child(win, cb);
  clock_tick(NULL);
  gtk_window_present(win);
}
