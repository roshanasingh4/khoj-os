/* Quick settings (Abhrak): tiles for Wi-Fi, Bluetooth, dark theme, night light and language (icon, name and state
 * inside each tile, filled with the accent when on); brightness and volume sliders; the time-left
 * card; battery, Settings and power. The Wi-Fi tile's arrow opens the list of networks, where a network is joined
 * through khoj-web (see system.c). Only controls that work on Khoj OS are shown. */
#include "panel.h"
#include <string.h>

static Panel *panel;
static GtkWidget *stack, *t_wifi, *t_wifi_sub, *t_dark, *t_dark_sub, *t_lang, *t_lang_sub;
static GtkWidget *t_bt, *t_bt_sub, *t_night, *t_night_sub, *t_sr, *t_sr_sub, *t_hc, *t_hc_sub, *t_lt, *t_lt_sub, *t_vol, *t_vol_sub, *tile_grid;
static GtkWidget *t_ty, *t_ty_sub, *t_osk, *t_osk_sub;
static GtkWidget *lang_list, *lang_head;
static char *lang_sig;
static char *tiles_sig;
static GtkWidget *row_bright, *s_bright, *v_bright, *row_vol, *s_vol, *v_vol, *vol_icon;
static GtkWidget *time_card, *time_ring, *time_b, *time_s, *bat_box, *bat_icon, *bat_l;
static GtkWidget *act_lock, *act_reboot, *act_off, *nm_bright, *nm_vol, *time_bat, *time_bat_icon;   /* Lock, Restart, Shut down: the last row */
static GtkWidget *net_list, *net_note;
static char *net_sig, *join_ssid;
static gboolean updating;

static GtkWidget *tile(const char *icon, gboolean split, GtkWidget **qt, GtkWidget **label, GtkWidget **sub,
                       GCallback main_cb, GCallback split_cb) {
  *qt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(*qt, "qt");
  GtkWidget *face = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(face, "face");
  gtk_widget_set_overflow(face, GTK_OVERFLOW_HIDDEN);
  GtkWidget *mb = gtk_button_new();
  gtk_widget_add_css_class(mb, "main");
  gtk_widget_set_hexpand(mb, TRUE);
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  GtkWidget *ic = k_icon_new(icon, 20);
  gtk_widget_add_css_class(ic, "qi");
  gtk_widget_set_valign(ic, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(row), ic);
  GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(col, GTK_ALIGN_CENTER);
  gtk_widget_set_hexpand(col, TRUE);
  gtk_box_append(GTK_BOX(row), col);
  *label = gtk_label_new(NULL);
  gtk_widget_add_css_class(*label, "qlabel");
  gtk_label_set_xalign(GTK_LABEL(*label), 0);
  /* the main line never stops mid-word: it wraps to a second line, and only then is clamped */
  gtk_label_set_wrap(GTK_LABEL(*label), TRUE);
  gtk_label_set_wrap_mode(GTK_LABEL(*label), PANGO_WRAP_WORD);
  gtk_label_set_lines(GTK_LABEL(*label), 2);
  gtk_label_set_max_width_chars(GTK_LABEL(*label), 14);
  gtk_label_set_ellipsize(GTK_LABEL(*label), PANGO_ELLIPSIZE_END);
  gtk_box_append(GTK_BOX(col), *label);
  *sub = gtk_label_new(NULL);
  gtk_widget_add_css_class(*sub, "qsub");
  gtk_label_set_xalign(GTK_LABEL(*sub), 0);
  gtk_label_set_ellipsize(GTK_LABEL(*sub), PANGO_ELLIPSIZE_END);
  gtk_label_set_max_width_chars(GTK_LABEL(*sub), 14);
  gtk_box_append(GTK_BOX(col), *sub);
  gtk_button_set_child(GTK_BUTTON(mb), row);
  g_signal_connect(mb, "clicked", main_cb, NULL);
  gtk_box_append(GTK_BOX(face), mb);
  if (split) {
    GtkWidget *sb = gtk_button_new();
    gtk_widget_add_css_class(sb, "split");
    gtk_button_set_child(GTK_BUTTON(sb), k_icon_new("right", 12));
    g_signal_connect(sb, "clicked", split_cb, NULL);
    gtk_box_append(GTK_BOX(face), sb);
  }
  gtk_box_append(GTK_BOX(*qt), face);
  g_object_set_data(G_OBJECT(*qt), "label", *label);
  g_object_set_data(G_OBJECT(*qt), "main", mb);
  return *qt;
}

static void set_tile(GtkWidget *qt, gboolean on, const char *name) {
  if (on) gtk_widget_add_css_class(qt, "on"); else gtk_widget_remove_css_class(qt, "on");
  GtkWidget *lbl = g_object_get_data(G_OBJECT(qt), "label");
  gtk_label_set_text(GTK_LABEL(lbl), name);
  if (shell_lang_indic()) gtk_widget_add_css_class(lbl, "indic"); else gtk_widget_remove_css_class(lbl, "indic");
  GtkWidget *mb = g_object_get_data(G_OBJECT(qt), "main");
  gtk_accessible_update_state(GTK_ACCESSIBLE(mb), GTK_ACCESSIBLE_STATE_PRESSED,
                              on ? GTK_ACCESSIBLE_TRISTATE_TRUE : GTK_ACCESSIBLE_TRISTATE_FALSE, -1);
}

/* Two to a row (the mockups' repeat(2, minmax(0, 1fr))), in a fixed order; a tile whose hardware is missing (Bluetooth) leaves no hole. */
static void lay_tiles(void) {
  GtkWidget *all[] = { t_wifi, t_bt, t_vol, t_dark, t_night, t_lang, t_ty, t_osk, t_sr, t_hc, t_lt };
  GString *sig = g_string_new(NULL);
  for (guint i = 0; i < G_N_ELEMENTS(all); i++) g_string_append_c(sig, gtk_widget_get_visible(all[i]) ? '1' : '0');
  if (!g_strcmp0(sig->str, tiles_sig)) { g_string_free(sig, TRUE); return; }
  g_free(tiles_sig);
  tiles_sig = g_string_free(sig, FALSE);
  int n = 0;   /* quick_init holds a reference on every tile, so one out of the grid lives on */
  for (guint i = 0; i < G_N_ELEMENTS(all); i++) {
    if (gtk_widget_get_parent(all[i])) gtk_grid_remove(GTK_GRID(tile_grid), all[i]);
    if (tiles_sig[i] == '1') { gtk_grid_attach(GTK_GRID(tile_grid), all[i], n % 2, n / 2, 1, 1); n++; }
  }
}

static void open_wifi(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  g_clear_pointer(&net_sig, g_free);
  gtk_stack_set_visible_child_name(GTK_STACK(stack), "wifi");
  system_wifi_scan();
  quick_update();
}
static void back(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  gtk_stack_set_visible_child_name(GTK_STACK(stack), "main");
}
static void toggle_dark(GtkButton *b, gpointer d) { (void)b; (void)d; shell_set_dark(!shell_dark()); }
/* Typing in the desktop's language (lang/'s Fcitx5, main.c): the tile switches English and that language, as
 * Ctrl+Space does; its arrow opens Settings' Language & typing page (by sound or InScript). */
static char *typing_now(void) {
  if (!shell_fcitx_running()) return NULL;
  char *out = NULL;
  const char *q[] = { "fcitx5-remote", "-n", NULL };
  if (!g_spawn_sync(NULL, (char **)q, NULL, G_SPAWN_SEARCH_PATH | G_SPAWN_STDERR_TO_DEV_NULL, NULL, NULL, &out, NULL,
                    NULL, NULL)) return NULL;
  if (out) g_strstrip(out);
  if (out && !*out) g_clear_pointer(&out, g_free);
  return out;
}
static void toggle_typing(GtkButton *b, gpointer d);
static void typing_settings(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  quick_show(FALSE);
  KApp *a = apps_find("settings");
  if (a) apps_launch_arg(a, "--page=language");
}
/* The on-screen keyboard (osk/): the tile turns "opens by itself when a field gets focus" on and off; its arrow opens
 * the keyboard with its own settings. */
static void toggle_osk(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  osk_command(osk_auto() ? "set:auto_show=never" : "set:auto_show=always");
}
static void osk_settings(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  quick_show(FALSE);
  osk_command("settings");
}
static void toggle_bt(GtkButton *b, gpointer d) { (void)b; (void)d; system_set_bluetooth(!sys()->bt_powered); }
static void toggle_sr(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (screenreader_available()) screenreader_set(!screenreader_on());
}
static void toggle_night(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (nightlight_available()) nightlight_set(!nightlight_on());
}
/* ---- language page: the eight languages, each in its own script ---- */
static void on_lang_row(GtkButton *b, gpointer d) {
  (void)d;
  shell_set_lang(g_object_get_data(G_OBJECT(b), "code"));
}
static void build_langs(void) {
  if (!g_strcmp0(lang_sig, shell_lang())) return;
  g_free(lang_sig);
  lang_sig = g_strdup(shell_lang());
  gtk_label_set_text(GTK_LABEL(lang_head), tr("language_page"));
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(lang_list))) gtk_box_remove(GTK_BOX(lang_list), c);
  guint n;
  const KLang *ls = shell_languages(&n);
  for (guint i = 0; i < n; i++) {
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "net-row");
    gboolean cur = !strcmp(ls[i].code, shell_lang());
    if (cur) gtk_widget_add_css_class(b, "active");
    GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
    GtkWidget *nl = gtk_label_new(ls[i].name);
    gtk_label_set_xalign(GTK_LABEL(nl), 0);
    gtk_widget_set_hexpand(nl, TRUE);
    gtk_box_append(GTK_BOX(row), nl);
    GtkWidget *ck = k_icon_new("right", 12);
    gtk_widget_set_opacity(ck, cur ? 0 : 0.5);
    gtk_box_append(GTK_BOX(row), ck);
    gtk_button_set_child(GTK_BUTTON(b), row);
    g_object_set_data(G_OBJECT(b), "code", (gpointer)ls[i].code);
    gtk_accessible_update_state(GTK_ACCESSIBLE(b), GTK_ACCESSIBLE_STATE_SELECTED, cur, -1);
    g_signal_connect(b, "clicked", G_CALLBACK(on_lang_row), NULL);
    gtk_box_append(GTK_BOX(lang_list), b);
  }
}
static void toggle_lang(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  g_clear_pointer(&lang_sig, g_free);
  gtk_stack_set_visible_child_name(GTK_STACK(stack), "lang");
  build_langs();
}
static void toggle_hc(GtkButton *b, gpointer d) { (void)b; (void)d; a11y_set(!a11y_contrast(), a11y_large()); }
static void toggle_lt(GtkButton *b, gpointer d) { (void)b; (void)d; a11y_set(a11y_contrast(), !a11y_large()); }

static void on_vol(GtkRange *r, gpointer d) {
  (void)d;
  if (updating) return;
  audio_set_percent((int)gtk_range_get_value(r));
}
static void on_bright(GtkRange *r, gpointer d) {
  (void)d;
  if (updating) return;
  system_set_backlight((int)gtk_range_get_value(r));
  g_autofree char *n = g_strdup_printf("%d", (int)gtk_range_get_value(r));
  g_autofree char *v = g_strdup_printf("%s%%", n);
  gtk_label_set_text(GTK_LABEL(v_bright), v);
}
static void on_mute(GtkButton *b, gpointer d) { (void)b; (void)d; audio_set_muted(!audio_muted()); }

static void on_act(GtkButton *b, gpointer d) {
  (void)b;
  const char *what = d;
  quick_show(FALSE);
  if (!strcmp(what, "lock")) lock_show(FALSE);
  else system_power(what);   /* "reboot" | "poweroff" */
}

static GtkWidget *act_button(const char *icon, const char *what, GtkWidget **label) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, "qs-act");
  gtk_widget_set_hexpand(b, TRUE);
  GtkWidget *bx = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  gtk_widget_set_halign(bx, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(bx, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(bx), k_icon_new(icon, 18));
  *label = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(bx), *label);
  gtk_button_set_child(GTK_BUTTON(b), bx);
  g_object_set_data(G_OBJECT(b), "l", *label);
  g_signal_connect(b, "clicked", G_CALLBACK(on_act), (gpointer)what);
  return b;
}

static GtkWidget *slider(const char *icon, GtkWidget **row, GtkWidget **scale, GtkWidget **val, GCallback cb,
                         GtkWidget **icon_out, GCallback icon_cb, GtkWidget **name) {
  *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(*row, "slider");
  GtkWidget *ic = k_icon_new(icon, 18);
  if (icon_cb) {
    GtkWidget *b = gtk_button_new();
    gtk_button_set_child(GTK_BUTTON(b), ic);
    g_signal_connect(b, "clicked", icon_cb, NULL);
    gtk_box_append(GTK_BOX(*row), b);
  } else {
    gtk_box_append(GTK_BOX(*row), ic);
  }
  if (icon_out) *icon_out = ic;
  *name = gtk_label_new(NULL);
  gtk_widget_add_css_class(*name, "nm");
  gtk_label_set_xalign(GTK_LABEL(*name), 0);
  gtk_widget_set_size_request(*name, 76, -1);
  gtk_box_append(GTK_BOX(*row), *name);
  *scale = gtk_scale_new_with_range(GTK_ORIENTATION_HORIZONTAL, 0, 100, 1);
  gtk_scale_set_draw_value(GTK_SCALE(*scale), FALSE);
  gtk_widget_add_css_class(*scale, "k-scale");
  gtk_widget_set_hexpand(*scale, TRUE);
  g_signal_connect(*scale, "value-changed", cb, NULL);
  gtk_box_append(GTK_BOX(*row), *scale);
  *val = gtk_label_new("0");
  gtk_label_set_width_chars(GTK_LABEL(*val), 4);
  gtk_widget_add_css_class(*val, "v");
  gtk_widget_add_css_class(*val, "num");
  gtk_label_set_xalign(GTK_LABEL(*val), 1);
  gtk_box_append(GTK_BOX(*row), *val);
  return *row;
}

/* ---- Wi-Fi page ---- */
static void do_join(GtkWidget *entry) {
  const char *ssid = g_object_get_data(G_OBJECT(entry), "ssid");
  const char *pw = entry ? gtk_editable_get_text(GTK_EDITABLE(entry)) : "";
  if (*pw && strlen(pw) < 8) { toast("lock", tr("wifi"), tr("password_short")); return; }
  system_wifi_connect(ssid, pw);
  gtk_editable_set_text(GTK_EDITABLE(entry), "");
  g_clear_pointer(&join_ssid, g_free);
  g_clear_pointer(&net_sig, g_free);
  quick_update();
}
static void on_join_entry(GtkEntry *e, gpointer d) { (void)d; do_join(GTK_WIDGET(e)); }
static void on_join_btn(GtkButton *b, gpointer d) { (void)b; do_join(d); }

static void on_net(GtkButton *b, gpointer d) {
  (void)d;
  const char *ssid = g_object_get_data(G_OBJECT(b), "ssid");
  gboolean secure = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(b), "secure"));
  gboolean active = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(b), "active"));
  if (active) return;
  if (!secure) { system_wifi_connect(ssid, ""); return; }
  g_free(join_ssid);
  join_ssid = g_strdup(ssid);
  g_clear_pointer(&net_sig, g_free);
  quick_update();
}

static const char *strength_icon(int s) { (void)s; return "wifi"; }

static void build_nets(void) {
  const SysState *s = sys();
  GString *sig = g_string_new(shell_lang());
  g_string_append_printf(sig, "|%s|%d|%s", s->net_state, s->wifi_device, join_ssid ? join_ssid : "");
  for (guint i = 0; s->nets && i < s->nets->len; i++) {
    WifiNet *n = s->nets->pdata[i];
    g_string_append_printf(sig, "|%s/%d/%d/%d", n->ssid, n->strength / 20, n->secure, n->active);
  }
  if (!g_strcmp0(sig->str, net_sig)) { g_string_free(sig, TRUE); return; }
  g_free(net_sig);
  net_sig = g_string_free(sig, FALSE);
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(net_list))) gtk_box_remove(GTK_BOX(net_list), c);
  const char *note = !s->nm ? tr("unavailable") : !s->wifi_device ? tr("no_wifi")
                   : !s->wifi_enabled ? tr("wifi_off") : (!s->nets || !s->nets->len) ? tr("no_networks") : NULL;
  gtk_widget_set_visible(net_note, note != NULL);
  if (note) gtk_label_set_text(GTK_LABEL(net_note), note);
  for (guint i = 0; s->nets && i < s->nets->len && i < 8; i++) {
    WifiNet *n = s->nets->pdata[i];
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "net-row");
    if (n->active) gtk_widget_add_css_class(b, "active");
    GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
    GtkWidget *ic = k_icon_new(strength_icon(n->strength), 18);
    gtk_widget_set_opacity(ic, n->strength > 66 ? 1 : n->strength > 33 ? 0.75 : 0.5);
    gtk_box_append(GTK_BOX(row), ic);
    GtkWidget *txt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_valign(txt, GTK_ALIGN_CENTER);
    gtk_widget_set_hexpand(txt, TRUE);
    GtkWidget *nl = gtk_label_new(n->ssid);
    gtk_label_set_xalign(GTK_LABEL(nl), 0);
    gtk_label_set_ellipsize(GTK_LABEL(nl), PANGO_ELLIPSIZE_END);
    gtk_box_append(GTK_BOX(txt), nl);
    if (n->active) {
      GtkWidget *sl = gtk_label_new(tr(!strcmp(s->net_state, "limited") ? "limited" : "connected"));
      gtk_widget_add_css_class(sl, "s");
      gtk_label_set_xalign(GTK_LABEL(sl), 0);
      gtk_box_append(GTK_BOX(txt), sl);
    }
    gtk_box_append(GTK_BOX(row), txt);
    if (n->secure) gtk_box_append(GTK_BOX(row), k_icon_new("lock", 14));
    gtk_button_set_child(GTK_BUTTON(b), row);
    g_object_set_data_full(G_OBJECT(b), "ssid", g_strdup(n->ssid), g_free);
    g_object_set_data(G_OBJECT(b), "secure", GINT_TO_POINTER(n->secure));
    g_object_set_data(G_OBJECT(b), "active", GINT_TO_POINTER(n->active));
    g_signal_connect(b, "clicked", G_CALLBACK(on_net), NULL);
    gtk_box_append(GTK_BOX(net_list), b);
    if (join_ssid && !strcmp(join_ssid, n->ssid)) {
      GtkWidget *j = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
      gtk_widget_add_css_class(j, "net-join");
      GtkWidget *e = gtk_password_entry_new();
      gtk_password_entry_set_show_peek_icon(GTK_PASSWORD_ENTRY(e), TRUE);
      gtk_widget_add_css_class(e, "k-field");
      gtk_widget_set_hexpand(e, TRUE);
      g_object_set(e, "placeholder-text", tr("password"), NULL);
      g_object_set_data_full(G_OBJECT(e), "ssid", g_strdup(n->ssid), g_free);
      g_signal_connect(e, "activate", G_CALLBACK(on_join_entry), NULL);
      gtk_box_append(GTK_BOX(j), e);
      GtkWidget *cb = gtk_button_new_with_label(tr("connect"));
      gtk_widget_add_css_class(cb, "btn");
      gtk_widget_add_css_class(cb, "primary");
      gtk_widget_add_css_class(cb, "big");
      g_signal_connect(cb, "clicked", G_CALLBACK(on_join_btn), e);
      gtk_box_append(GTK_BOX(j), cb);
      gtk_box_append(GTK_BOX(net_list), j);
      gtk_widget_grab_focus(e);
    }
  }
}

void quick_update(void) {
  if (!panel) return;
  const SysState *s = sys();
  const PolicyState *p = policy();
  updating = TRUE;
  gboolean wifi_on = s->nm && s->net_kind && !strcmp(s->net_kind, "wifi");
  set_tile(t_wifi, wifi_on, s->net_kind && !strcmp(s->net_kind, "ethernet") ? tr("ethernet") : tr("wifi"));
  gtk_label_set_text(GTK_LABEL(t_wifi_sub), wifi_on && s->ssid ? s->ssid : tr(s->nm ? s->net_state : "unavailable"));
  gtk_widget_set_visible(t_bt, s->bt_adapter != NULL);
  set_tile(t_bt, s->bt_powered, tr("bluetooth"));
  g_autofree char *btc = s->bt_connected > 0 ? trn("bt_connected", s->bt_connected) : NULL;
  gtk_label_set_text(GTK_LABEL(t_bt_sub), btc ? btc : tr(s->bt_powered ? "on" : "off"));
  set_tile(t_dark, shell_dark(), tr("dark_theme"));
  gtk_label_set_text(GTK_LABEL(t_dark_sub), tr(shell_dark() ? "on" : "off"));
  gboolean nl = nightlight_available();
  set_tile(t_night, nl && nightlight_on(), tr("night_light"));
  gtk_label_set_text(GTK_LABEL(t_night_sub), !nl ? tr("night_none") : tr(nightlight_on() ? "on" : "off"));
  if (nl) gtk_widget_remove_css_class(t_night, "off"); else gtk_widget_add_css_class(t_night, "off");
  gtk_widget_set_sensitive(t_night, nl);
  gtk_widget_set_visible(t_night, nl);   /* a tile only for what this computer can do */
  gtk_widget_set_visible(t_sr, screenreader_known());
  gboolean sra = screenreader_available();
  set_tile(t_sr, sra && screenreader_on(), tr("screen_reader"));
  gtk_label_set_text(GTK_LABEL(t_sr_sub), !sra ? tr("sr_none") : tr(screenreader_on() ? "on" : "off"));
  if (sra) gtk_widget_remove_css_class(t_sr, "off"); else gtk_widget_add_css_class(t_sr, "off");
  gtk_widget_set_sensitive(t_sr, sra);
  gtk_widget_set_visible(t_vol, audio_available());
  set_tile(t_vol, audio_available() && !audio_muted(), tr("volume_tile"));
  gtk_label_set_text(GTK_LABEL(t_vol_sub), tr(audio_available() && !audio_muted() ? "on" : "muted"));
  set_tile(t_hc, a11y_contrast(), tr("high_contrast"));
  gtk_label_set_text(GTK_LABEL(t_hc_sub), tr(a11y_contrast() ? "on" : "off"));
  set_tile(t_lt, a11y_large(), tr("large_text"));
  gtk_label_set_text(GTK_LABEL(t_lt_sub), tr(a11y_large() ? "on" : "off"));
  if (quick_visible()) {
    g_autofree char *im = typing_now();
    gtk_widget_set_visible(t_ty, im != NULL);
    gboolean native = im && strcmp(im, "keyboard-us");
    g_autofree char *label = shell_typing_label();
    set_tile(t_ty, native, label);
    gtk_label_set_text(GTK_LABEL(t_ty_sub), native ? tr(shell_typing_is_inscript(im) ? "typing_inscript" : "typing_phonetic")
                                                   : tr("off"));
  }
  gtk_widget_set_visible(t_osk, osk_installed());
  set_tile(t_osk, osk_auto(), tr("osk"));
  gtk_label_set_text(GTK_LABEL(t_osk_sub), tr(osk_auto() ? "osk_auto" : "osk_manual"));
  /* the main line is the language in its own script ("English", "हिंदी"), the small line says what the tile is */
  set_tile(t_lang, FALSE, lang_display_name(shell_lang()));
  gtk_label_set_text(GTK_LABEL(t_lang_sub), tr("language"));
  if (!g_strcmp0(gtk_stack_get_visible_child_name(GTK_STACK(stack)), "lang")) build_langs();
  lay_tiles();

  gtk_label_set_text(GTK_LABEL(nm_bright), tr("brightness"));
  gtk_label_set_text(GTK_LABEL(nm_vol), tr("volume_tile"));
  gtk_widget_set_visible(time_bat, s->battery);
  if (s->battery) {
    g_autofree char *bp = g_strdup_printf("%d%%", s->bat_percent);
    gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(time_bat), "l")), bp);
    k_icon_set_name(K_ICON(time_bat_icon), battery_icon(s));
  }
  gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(act_lock), "l")), tr("lock"));
  gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(act_reboot), "l")), tr("reboot_short"));
  gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(act_off), "l")), tr("poweroff_short"));
  gtk_widget_set_visible(act_reboot, s->can_reboot);
  gtk_widget_set_visible(act_off, s->can_poweroff);
  gtk_widget_set_visible(row_bright, s->backlight >= 0);
  if (s->backlight >= 0) {
    gtk_range_set_value(GTK_RANGE(s_bright), s->backlight);
    g_autofree char *n = g_strdup_printf("%d", s->backlight);
    g_autofree char *v = g_strdup_printf("%s%%", n);
    gtk_label_set_text(GTK_LABEL(v_bright), v);
  }
  gtk_widget_set_visible(row_vol, audio_available());
  if (audio_available()) {
    int v = audio_muted() ? 0 : audio_percent();
    gtk_range_set_value(GTK_RANGE(s_vol), v);
    g_autofree char *n = g_strdup_printf("%d", v);
    g_autofree char *vs = g_strdup_printf("%s%%", n);
    gtk_label_set_text(GTK_LABEL(v_vol), vs);
    gtk_widget_set_opacity(vol_icon, audio_muted() ? 0.45 : 1);
  }

  gboolean limit = p->known && p->time_left >= 0;
  gtk_widget_set_visible(time_card, limit || p->known);
  if (limit) {
    g_autofree char *m = fmt_minutes(p->time_left);
    g_autofree char *b = trf("time_card", m, NULL);
    GDateTime *now = g_date_time_new_now_local();
    GDateTime *end = g_date_time_add_minutes(now, p->time_left);
    g_autofree char *e = fmt_clock(end);
    g_autofree char *sline = trf("time_ends", e, NULL);
    g_date_time_unref(now);
    g_date_time_unref(end);
    gtk_label_set_text(GTK_LABEL(time_b), b);
    gtk_label_set_text(GTK_LABEL(time_s), sline);
    gtk_widget_set_visible(time_s, TRUE);
    k_ring_set(K_RING(time_ring), policy_time_fraction());
  } else {
    gtk_label_set_text(GTK_LABEL(time_b), tr("no_limit"));
    gtk_widget_set_visible(time_s, FALSE);
    k_ring_set(K_RING(time_ring), 1);
  }

  gtk_widget_set_visible(bat_box, s->battery);
  if (s->battery) {
    k_icon_set_name(K_ICON(bat_icon), battery_icon(s));
    g_autofree char *l = NULL;
    g_autofree char *pc = g_strdup_printf("%d", s->bat_percent);
    if (s->charging) l = trf("battery_charging", pc, NULL);
    else if (s->plugged || s->bat_minutes < 0) l = trf("battery_full", pc, NULL);
    else {
      g_autofree char *m = fmt_minutes(s->bat_minutes);
      l = trf("battery_line", pc, m, NULL);
    }
    gtk_label_set_text(GTK_LABEL(bat_l), l);
  }
  if (!g_strcmp0(gtk_stack_get_visible_child_name(GTK_STACK(stack)), "wifi")) build_nets();
  updating = FALSE;
}

void quick_init(void) {
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(card, "sheet");
  gtk_widget_add_css_class(card, "qs");
  gtk_widget_set_overflow(card, GTK_OVERFLOW_HIDDEN);
  stack = gtk_stack_new();
  gtk_stack_set_transition_type(GTK_STACK(stack), GTK_STACK_TRANSITION_TYPE_CROSSFADE);
  gtk_stack_set_transition_duration(GTK_STACK(stack), (guint)shell_token("motion_fast", 120));
  gtk_stack_set_vhomogeneous(GTK_STACK(stack), FALSE);
  gtk_stack_set_interpolate_size(GTK_STACK(stack), TRUE);

  /* main page */
  GtkWidget *page = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  tile_grid = gtk_grid_new();
  gtk_widget_add_css_class(tile_grid, "qs-tiles");
  gtk_grid_set_column_spacing(GTK_GRID(tile_grid), 8);
  gtk_grid_set_row_spacing(GTK_GRID(tile_grid), 8);
  gtk_grid_set_column_homogeneous(GTK_GRID(tile_grid), TRUE);
  GtkWidget *l;
  tile("wifi", TRUE, &t_wifi, &l, &t_wifi_sub, G_CALLBACK(open_wifi), G_CALLBACK(open_wifi));
  tile("bluetooth", FALSE, &t_bt, &l, &t_bt_sub, G_CALLBACK(toggle_bt), NULL);
  tile("moon", FALSE, &t_dark, &l, &t_dark_sub, G_CALLBACK(toggle_dark), NULL);
  tile("night", FALSE, &t_night, &l, &t_night_sub, G_CALLBACK(toggle_night), NULL);
  tile("globe", FALSE, &t_lang, &l, &t_lang_sub, G_CALLBACK(toggle_lang), NULL);   /* the whole tile switches; the taskbar pill too */
  tile("volume", FALSE, &t_vol, &l, &t_vol_sub, G_CALLBACK(on_mute), NULL);
  tile("palette", FALSE, &t_hc, &l, &t_hc_sub, G_CALLBACK(toggle_hc), NULL);
  tile("textsize", FALSE, &t_lt, &l, &t_lt_sub, G_CALLBACK(toggle_lt), NULL);
  tile("access", FALSE, &t_sr, &l, &t_sr_sub, G_CALLBACK(toggle_sr), NULL);
  tile("keyboard", TRUE, &t_ty, &l, &t_ty_sub, G_CALLBACK(toggle_typing), G_CALLBACK(typing_settings));
  tile("osk", TRUE, &t_osk, &l, &t_osk_sub, G_CALLBACK(toggle_osk), G_CALLBACK(osk_settings));
  GtkWidget *own[] = { t_wifi, t_bt, t_vol, t_dark, t_night, t_lang, t_ty, t_osk, t_sr, t_hc, t_lt };
  for (guint i = 0; i < G_N_ELEMENTS(own); i++) g_object_ref_sink(own[i]);
  gtk_widget_set_visible(t_bt, FALSE);
  gtk_widget_set_visible(t_sr, FALSE);
  gtk_widget_set_visible(t_ty, FALSE);
  gtk_widget_set_visible(t_vol, FALSE);
  gtk_widget_set_visible(t_osk, FALSE);
  lay_tiles();
  time_card = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(time_card, "qs-time");
  GtkWidget *tro = gtk_overlay_new();
  time_ring = k_ring_new(44, 4);
  gtk_overlay_set_child(GTK_OVERLAY(tro), time_ring);
  GtkWidget *thg = k_icon_new("hourglass", 16);
  gtk_widget_add_css_class(thg, "hg");
  gtk_widget_set_halign(thg, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(thg, GTK_ALIGN_CENTER);
  gtk_overlay_add_overlay(GTK_OVERLAY(tro), thg);
  gtk_widget_set_valign(tro, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(time_card), tro);
  GtkWidget *tt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(tt, GTK_ALIGN_CENTER);
  time_b = gtk_label_new(NULL);
  time_s = gtk_label_new(NULL);
  gtk_widget_add_css_class(time_b, "b");
  gtk_widget_add_css_class(time_s, "s");
  gtk_label_set_xalign(GTK_LABEL(time_b), 0);
  gtk_label_set_xalign(GTK_LABEL(time_s), 0);
  gtk_label_set_wrap(GTK_LABEL(time_b), TRUE);
  gtk_label_set_wrap(GTK_LABEL(time_s), TRUE);
  gtk_label_set_max_width_chars(GTK_LABEL(time_s), 34);
  gtk_box_append(GTK_BOX(tt), time_b);
  gtk_box_append(GTK_BOX(tt), time_s);
  gtk_box_append(GTK_BOX(time_card), tt);
  gtk_widget_set_hexpand(tt, TRUE);
  /* the battery, top right of the time card */
  time_bat = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 4);
  gtk_widget_add_css_class(time_bat, "bat");
  gtk_widget_set_valign(time_bat, GTK_ALIGN_START);
  time_bat_icon = k_icon_new("battery", 16);
  gtk_box_append(GTK_BOX(time_bat), time_bat_icon);
  GtkWidget *tbl = gtk_label_new(NULL);
  gtk_widget_add_css_class(tbl, "num");
  gtk_box_append(GTK_BOX(time_bat), tbl);
  g_object_set_data(G_OBJECT(time_bat), "l", tbl);
  gtk_box_append(GTK_BOX(time_card), time_bat);
  gtk_box_append(GTK_BOX(page), time_card);
  gtk_box_append(GTK_BOX(page), tile_grid);
  GtkWidget *sliders = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  gtk_widget_add_css_class(sliders, "sliders");
  gtk_box_append(GTK_BOX(sliders), slider("sun", &row_bright, &s_bright, &v_bright, G_CALLBACK(on_bright), NULL, NULL, &nm_bright));
  gtk_box_append(GTK_BOX(sliders), slider("volume", &row_vol, &s_vol, &v_vol, G_CALLBACK(on_vol), &vol_icon,
                                          G_CALLBACK(on_mute), &nm_vol));
  gtk_box_append(GTK_BOX(page), sliders);
  GtkWidget *acts = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_box_set_homogeneous(GTK_BOX(acts), TRUE);
  gtk_widget_add_css_class(acts, "qs-acts");
  act_lock = act_button("lock", "lock", &l);
  act_reboot = act_button("restart", "reboot", &l);
  act_off = act_button("power", "poweroff", &l);
  gtk_box_append(GTK_BOX(acts), act_lock);
  gtk_box_append(GTK_BOX(acts), act_reboot);
  gtk_box_append(GTK_BOX(acts), act_off);
  gtk_box_append(GTK_BOX(page), acts);
  gtk_stack_add_named(GTK_STACK(stack), page, "main");

  /* Wi-Fi page */
  GtkWidget *wp = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  GtkWidget *head = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  GtkWidget *bb = gtk_button_new();
  gtk_widget_add_css_class(bb, "icon-btn");
  gtk_button_set_child(GTK_BUTTON(bb), k_icon_new("left", 14));
  g_signal_connect(bb, "clicked", G_CALLBACK(back), NULL);
  gtk_box_append(GTK_BOX(head), bb);
  GtkWidget *hl = gtk_label_new(NULL);
  gtk_widget_add_css_class(hl, "qs-page-head");
  g_object_set_data(G_OBJECT(card), "head", hl);
  gtk_box_append(GTK_BOX(head), hl);
  gtk_box_append(GTK_BOX(wp), head);
  net_note = gtk_label_new(NULL);
  gtk_widget_add_css_class(net_note, "qs-note");
  gtk_label_set_xalign(GTK_LABEL(net_note), 0);
  gtk_box_append(GTK_BOX(wp), net_note);
  net_list = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
  gtk_box_append(GTK_BOX(wp), net_list);
  gtk_stack_add_named(GTK_STACK(stack), wp, "wifi");

  /* language page */
  GtkWidget *lp = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  GtkWidget *lhead = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  GtkWidget *lb = gtk_button_new();
  gtk_widget_add_css_class(lb, "icon-btn");
  gtk_button_set_child(GTK_BUTTON(lb), k_icon_new("left", 14));
  g_signal_connect(lb, "clicked", G_CALLBACK(back), NULL);
  gtk_box_append(GTK_BOX(lhead), lb);
  lang_head = gtk_label_new(NULL);
  gtk_widget_add_css_class(lang_head, "qs-page-head");
  gtk_box_append(GTK_BOX(lhead), lang_head);
  gtk_box_append(GTK_BOX(lp), lhead);
  lang_list = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
  gtk_box_append(GTK_BOX(lp), lang_list);
  gtk_stack_add_named(GTK_STACK(stack), lp, "lang");
  gtk_box_append(GTK_BOX(card), stack);

  /* no foot: the battery is in the time card, Lock, Restart and Shut down are the last row, Settings is in Start */
  bat_box = g_object_ref_sink(gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0));
  bat_icon = g_object_ref_sink(k_icon_new("battery", 16));
  bat_l = g_object_ref_sink(gtk_label_new(NULL));

  gtk_widget_set_size_request(card, shell_token("qs_width", 372), -1);
  gtk_widget_set_margin_end(card, shell_token("fly_margin", 12));
  gtk_widget_set_margin_bottom(card, shell_token("start_bottom", 10));
  panel = panel_new("khoj-quick", card, GTK_ALIGN_END, GTK_ALIGN_END, FALSE);
  panel_on_hide(panel, bar_update);
  g_object_set_data(G_OBJECT(panel_window(panel)), "head", hl);
}

gboolean quick_visible(void) { return panel && panel_visible(panel); }

void quick_show(gboolean show) {
  if (!panel) return;
  if (show) {
    launcher_show(FALSE);
    notify_show(FALSE);
    power_show(FALSE);
    gtk_stack_set_visible_child_name(GTK_STACK(stack), "main");
    GtkWidget *hl = g_object_get_data(G_OBJECT(panel_window(panel)), "head");
    gtk_label_set_text(GTK_LABEL(hl), tr("networks"));
    quick_update();
    system_refresh();
    screenreader_refresh();
    a11y_refresh();
    panel_show(panel, TRUE);
  } else {
    panel_show(panel, FALSE);
    g_clear_pointer(&join_ssid, g_free);
  }
  bar_update();
}

void quick_toggle(void) { quick_show(!quick_visible()); }

void quick_show_lang(void) {
  quick_show(TRUE);
  toggle_lang(NULL, NULL);
}

void quick_show_wifi(void) {
  quick_show(TRUE);
  open_wifi(NULL, NULL);
}

/* The Wi-Fi page with the password field open for one network, as a tap on it does (desktop.yml's keyboard check). */
void quick_join(const char *ssid) {
  quick_show_wifi();
  g_free(join_ssid);
  join_ssid = g_strdup(ssid);
  g_clear_pointer(&net_sig, g_free);
  quick_update();
}

static gboolean typing_redraw(gpointer d) { (void)d; quick_update(); return G_SOURCE_REMOVE; }
static void toggle_typing(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  g_autofree char *im = typing_now();
  if (!im) return;
  shell_typing("toggle");   /* English, or the desktop language's method */
  g_timeout_add(400, typing_redraw, NULL);
}
