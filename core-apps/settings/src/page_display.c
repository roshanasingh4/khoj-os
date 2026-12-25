/* Display, Sound and Accessibility. The switches change the setting through khoj-shell when it runs (so quick
 * settings shows the same thing at once) and fall back to the GNOME setting itself, which the GTK apps follow. */
#include "ks.h"
#include <stdlib.h>
#include <string.h>

static gboolean updating;

static GSettings *iface(void) { return ks_gs("org.gnome.desktop.interface"); }
static GSettings *a11y(void) { return ks_gs("org.gnome.desktop.a11y.interface"); }

/* What the shell keeps (desktop/shell: settings.ini theme, khoj-shell/night-light, khoj-shell/a11y.json). */
static char *shell_file(const char *name) { return g_build_filename(g_get_user_config_dir(), "khoj-shell", name, NULL); }
static gboolean is_dark(void) {
  g_autofree char *t = ks_ini_get("theme");
  if (t) return !strcmp(t, "dark");
  GSettings *g = iface();
  return ks_gs_has(g, "color-scheme") && g_settings_get_enum(g, "color-scheme") == 1;   /* prefer-dark */
}
static gboolean shell_a11y(const char *key, gboolean *out) {
  g_autofree char *f = shell_file("a11y.json"), *raw = NULL;
  if (!g_file_get_contents(f, &raw, NULL, NULL)) return FALSE;
  JsonParser *p = json_parser_new();
  gboolean ok = json_parser_load_from_data(p, raw, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p));
  if (ok) *out = jbool(json_node_get_object(json_parser_get_root(p)), key, FALSE);
  g_object_unref(p);
  return ok;
}
static gboolean is_large(void) {
  gboolean v;
  if (shell_a11y("large", &v)) return v;
  GSettings *g = iface();
  return ks_gs_has(g, "text-scaling-factor") && g_settings_get_double(g, "text-scaling-factor") > 1.05;
}
static gboolean is_night(void) {
  g_autofree char *f = shell_file("night-light");
  return g_file_test(f, G_FILE_TEST_EXISTS);
}
static gboolean is_contrast(void) {
  gboolean v;
  if (shell_a11y("contrast", &v)) return v;
  return ks_gs_has(a11y(), "high-contrast") && g_settings_get_boolean(a11y(), "high-contrast");
}
/* The screen reader belongs to a11y/ (khoj-a11y-ctl on 127.0.0.1:8751); -1 until it answered, -2 not installed. */
static int reader_state = -1;
static gboolean is_calm(void) {
  return ks_gs_has(iface(), "enable-animations") && !g_settings_get_boolean(iface(), "enable-animations");
}

static void set_dark(gboolean on) {
  if (!ks_shell(on ? "theme:dark" : "theme:light")) ks_ini_set("theme", on ? "dark" : "light");
  /* GTK apps take it from the shell's portal; also GNOME's setting, for a session without the shell */
  if (ks_gs_has(iface(), "color-scheme")) g_settings_set_string(iface(), "color-scheme", on ? "prefer-dark" : "default");
}
static void set_large(gboolean on) {
  if (!ks_shell(on ? "text:large" : "text:normal") && ks_gs_has(iface(), "text-scaling-factor"))
    g_settings_set_double(iface(), "text-scaling-factor", on ? 1.25 : 1.0);
}
static void set_night(gboolean on) {
  if (!ks_shell(on ? "night:on" : "night:off")) ks_toast(T("display.night_none"));
}
static void set_contrast(gboolean on) {
  if (!ks_shell(on ? "contrast:on" : "contrast:off") && ks_gs_has(a11y(), "high-contrast"))
    g_settings_set_boolean(a11y(), "high-contrast", on);
}
static void set_reader(gboolean on) {
  if (!ks_shell(on ? "reader:on" : "reader:off")) {
    ks_http("POST", 8751, "/v1/screen-reader", on ? "{\"enabled\":true}" : "{\"enabled\":false}", NULL, NULL);
  }
}
static void set_calm(gboolean on) {
  if (ks_gs_has(iface(), "enable-animations")) g_settings_set_boolean(iface(), "enable-animations", !on);
}

typedef void (*Setter)(gboolean);
static void on_switch(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps;
  if (updating) return;
  ((Setter)d)(adw_switch_row_get_active(ADW_SWITCH_ROW(o)));
}
static GtkWidget *switch_row(GtkWidget *group, const char *icon, const char *title, const char *sub, Setter set) {
  GtkWidget *r = ks_switch_row(group, icon, T(title), T(sub));
  g_signal_connect(r, "notify::active", G_CALLBACK(on_switch), (gpointer)set);
  return r;
}
static void sync_switch(GtkWidget *r, gboolean on) {
  if (!r) return;
  updating = TRUE;
  if (adw_switch_row_get_active(ADW_SWITCH_ROW(r)) != on) adw_switch_row_set_active(ADW_SWITCH_ROW(r), on);
  updating = FALSE;
}

/* ================================================================ Display */
static GtkWidget *d_light, *d_dark, *d_night, *d_large, *d_bright_row, *d_bright, *d_bright_v;
static guint bright_timer;

static const char *backlight_dir(void) {
  const char *d = g_getenv("KHOJ_BACKLIGHT_DIR");
  return d && *d ? d : "/sys/class/backlight";
}
static char *backlight(int *max, int *cur) {
  GDir *d = g_dir_open(backlight_dir(), 0, NULL);
  const char *n = d ? g_dir_read_name(d) : NULL;
  char *name = n ? g_strdup(n) : NULL;
  if (d) g_dir_close(d);
  if (!name) return NULL;
  g_autofree char *mp = g_build_filename(backlight_dir(), name, "max_brightness", NULL);
  g_autofree char *bp = g_build_filename(backlight_dir(), name, "brightness", NULL);
  g_autofree char *m = NULL, *b = NULL;
  if (!g_file_get_contents(mp, &m, NULL, NULL) || !g_file_get_contents(bp, &b, NULL, NULL) || atoi(m) <= 0) {
    g_free(name);
    return NULL;
  }
  *max = atoi(m);
  *cur = atoi(b);
  return name;
}

static gboolean bright_apply(gpointer d) {
  (void)d;
  bright_timer = 0;
  int max = 0, cur = 0;
  g_autofree char *name = backlight(&max, &cur);
  GDBusConnection *bus = g_bus_get_sync(G_BUS_TYPE_SYSTEM, NULL, NULL);
  if (!name || !bus) return G_SOURCE_REMOVE;
  int pct = (int)gtk_range_get_value(GTK_RANGE(d_bright));
  guint32 v = (guint32)MAX(1, pct * max / 100);
  /* logind lets the user of the active session set the backlight; no other rights are needed */
  g_dbus_connection_call(bus, "org.freedesktop.login1", "/org/freedesktop/login1/session/auto",
                         "org.freedesktop.login1.Session", "SetBrightness",
                         g_variant_new("(ssu)", "backlight", name, v), NULL, G_DBUS_CALL_FLAGS_NONE, 2000, NULL, NULL,
                         NULL);
  g_object_unref(bus);
  return G_SOURCE_REMOVE;
}

static void on_bright(GtkRange *r, gpointer d) {
  (void)d;
  g_autofree char *v = g_strdup_printf("%d%%", (int)gtk_range_get_value(r));
  gtk_label_set_text(GTK_LABEL(d_bright_v), v);
  if (updating) return;
  if (bright_timer) g_source_remove(bright_timer);
  bright_timer = g_timeout_add(120, bright_apply, NULL);
}

static void on_theme(GtkToggleButton *b, gpointer d) {
  if (updating || !gtk_toggle_button_get_active(b)) return;
  set_dark(GPOINTER_TO_INT(d));
}

/* A small drawing of the desktop in that theme: a window (header, a card) over the mica, and the taskbar. */
static GtkWidget *theme_card(gboolean dark) {
  GtkWidget *b = gtk_toggle_button_new();
  gtk_widget_add_css_class(b, "ks-theme");
  GtkWidget *v = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
  GtkWidget *pic = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(pic, "ks-mini");
  gtk_widget_add_css_class(pic, dark ? "dark" : "light");
  GtkWidget *win = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
  gtk_widget_add_css_class(win, "ks-mini-win");
  GtkWidget *bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(bar, "ks-mini-line");
  gtk_box_append(GTK_BOX(win), bar);
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  gtk_widget_add_css_class(card, "ks-mini-card");
  for (int i = 0; i < 3; i++) {
    GtkWidget *l = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_add_css_class(l, i == 0 ? "ks-mini-accent" : "ks-mini-text");
    if (i == 2) gtk_widget_set_margin_end(l, 34);
    gtk_box_append(GTK_BOX(card), l);
  }
  gtk_widget_set_vexpand(card, TRUE);
  gtk_box_append(GTK_BOX(win), card);
  gtk_widget_set_vexpand(win, TRUE);
  gtk_box_append(GTK_BOX(pic), win);
  GtkWidget *task = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_add_css_class(task, "ks-mini-task");
  gtk_box_append(GTK_BOX(pic), task);
  gtk_box_append(GTK_BOX(v), pic);
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_widget_set_halign(row, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(row), ks_icon(dark ? "moon" : "sun", 18));
  GtkWidget *l = gtk_label_new(T(dark ? "display.dark" : "display.light"));
  gtk_widget_add_css_class(l, "ks-theme-label");
  gtk_box_append(GTK_BOX(row), l);
  gtk_box_append(GTK_BOX(v), row);
  gtk_button_set_child(GTK_BUTTON(b), v);
  gtk_accessible_update_property(GTK_ACCESSIBLE(b), GTK_ACCESSIBLE_PROPERTY_LABEL,
                                 T(dark ? "display.dark" : "display.light"), -1);
  g_signal_connect(b, "toggled", G_CALLBACK(on_theme), GINT_TO_POINTER(dark));
  gtk_widget_set_hexpand(b, TRUE);
  return b;
}

GtkWidget *display_build(void) {
  KsPage *p = ks_page_new("nav.display", NULL);
  GtkWidget *g = ks_group(p->box, "display.theme", "display.theme_desc");
  GtkWidget *cards = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 16);
  gtk_box_set_homogeneous(GTK_BOX(cards), TRUE);
  gtk_widget_add_css_class(cards, "ks-themes");
  d_light = theme_card(FALSE);
  d_dark = theme_card(TRUE);
  gtk_toggle_button_set_group(GTK_TOGGLE_BUTTON(d_dark), GTK_TOGGLE_BUTTON(d_light));
  gtk_box_append(GTK_BOX(cards), d_light);
  gtk_box_append(GTK_BOX(cards), d_dark);
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(g), cards);

  GtkWidget *s = ks_group(p->box, "display.screen", NULL);
  d_bright_row = ks_row(s, "sun", T("display.brightness"), NULL);
  d_bright = gtk_scale_new_with_range(GTK_ORIENTATION_HORIZONTAL, 5, 100, 1);
  gtk_scale_set_draw_value(GTK_SCALE(d_bright), FALSE);
  gtk_widget_set_size_request(d_bright, 220, -1);
  gtk_widget_set_hexpand(d_bright, TRUE);
  gtk_widget_set_valign(d_bright, GTK_ALIGN_CENTER);
  gtk_accessible_update_property(GTK_ACCESSIBLE(d_bright), GTK_ACCESSIBLE_PROPERTY_LABEL, T("display.brightness"), -1);
  g_signal_connect(d_bright, "value-changed", G_CALLBACK(on_bright), NULL);
  adw_action_row_add_suffix(ADW_ACTION_ROW(d_bright_row), d_bright);
  d_bright_v = gtk_label_new("");
  gtk_widget_add_css_class(d_bright_v, "ks-num");
  gtk_label_set_width_chars(GTK_LABEL(d_bright_v), 4);
  gtk_label_set_xalign(GTK_LABEL(d_bright_v), 1);
  adw_action_row_add_suffix(ADW_ACTION_ROW(d_bright_row), d_bright_v);
  d_night = switch_row(s, "night", "display.night", "display.night_sub", set_night);
  d_large = switch_row(s, "textsize", "display.large", "display.large_sub", set_large);
  return p->root;
}

void display_refresh(void) {
  updating = TRUE;
  gboolean dark = is_dark();
  gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(dark ? d_dark : d_light), TRUE);
  int max = 0, cur = 0;
  g_autofree char *bl = backlight(&max, &cur);
  gtk_widget_set_visible(d_bright_row, bl != NULL);
  if (bl && !bright_timer) gtk_range_set_value(GTK_RANGE(d_bright), (cur * 100.0 + max / 2) / max);
  updating = FALSE;
  sync_switch(d_night, is_night());
  sync_switch(d_large, is_large());
}

/* ================================================================ Sound */
static KsPage *sp;
static GtkWidget *s_scale, *s_mute, *s_row, *s_val;
static guint vol_timer;
static gboolean have_volume;
static GtkMediaStream *test_sound;

static void vol_answer(int status, JsonObject *o, gpointer d);

static gboolean vol_send(gpointer d) {
  (void)d;
  vol_timer = 0;
  g_autofree char *b = g_strdup_printf("{\"percent\":%d}", (int)gtk_range_get_value(GTK_RANGE(s_scale)));
  ks_http("POST", PORT_WEB, "/api/system/volume", b, NULL, NULL);
  return G_SOURCE_REMOVE;
}

static void on_vol(GtkRange *r, gpointer d) {
  (void)d;
  g_autofree char *v = g_strdup_printf("%d%%", (int)gtk_range_get_value(r));
  gtk_label_set_text(GTK_LABEL(s_val), v);
  if (updating) return;
  if (vol_timer) g_source_remove(vol_timer);
  vol_timer = g_timeout_add(150, vol_send, NULL);
}

static void on_mute(GObject *o, GParamSpec *ps, gpointer d) {
  (void)ps; (void)d;
  if (updating) return;
  gboolean m = adw_switch_row_get_active(ADW_SWITCH_ROW(o));
  ks_http("POST", PORT_WEB, "/api/system/volume", m ? "{\"muted\":true}" : "{\"muted\":false}", vol_answer, NULL);
}

static void vol_answer(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (!sp) return;
  JsonObject *v = status == 200 ? jobj(o, "volume") : NULL;
  if (status == 200 && !v && jobj(o, "network") == NULL && json_object_has_member(o, "percent")) v = o;
  have_volume = v != NULL;
  gtk_widget_set_visible(s_row, have_volume);
  gtk_widget_set_visible(s_mute, have_volume);
  gtk_widget_set_sensitive(sp->hero_btn, have_volume);
  if (!v) {
    ks_hero_set(sp, "mute", T(status == 200 ? "sound.none" : "sound.unknown"), T("sound.none_sub"), NULL);
    return;
  }
  int pct = (int)jint(v, "percent", 0);
  gboolean muted = jbool(v, "muted", FALSE);
  updating = TRUE;
  if (!vol_timer) gtk_range_set_value(GTK_RANGE(s_scale), pct);
  adw_switch_row_set_active(ADW_SWITCH_ROW(s_mute), muted);
  updating = FALSE;
  g_autofree char *n = g_strdup_printf("%d", pct);
  g_autofree char *t = muted ? g_strdup(T("sound.muted")) : TF("sound.level", "n", n, NULL);
  ks_hero_set(sp, muted ? "mute" : "volume", t, T(muted ? "sound.muted_sub" : "sound.level_sub"), T("sound.test"));
}

static void on_test(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  static const char *names[] = { "audio-volume-change", "message-new-instant", "complete", "bell", NULL };
  for (const char **n = names; *n; n++) {
    g_autofree char *path = g_strdup_printf("/usr/share/sounds/khoj/stereo/%s.oga", *n);
    if (!g_file_test(path, G_FILE_TEST_EXISTS)) continue;
    g_clear_object(&test_sound);
    test_sound = gtk_media_file_new_for_filename(path);
    gtk_media_stream_play(test_sound);
    return;
  }
  const char *argv[] = { "speaker-test", "-t", "sine", "-f", "660", "-l", "1", "-s", "1", NULL };
  ks_spawn(argv);
}

GtkWidget *sound_build(void) {
  sp = ks_page_new("nav.sound", "volume");
  g_signal_connect(sp->hero_btn, "clicked", G_CALLBACK(on_test), NULL);
  GtkWidget *g = ks_group(sp->box, "sound.output", "sound.output_desc");
  s_row = ks_row(g, "speaker", T("sound.volume"), NULL);
  s_scale = gtk_scale_new_with_range(GTK_ORIENTATION_HORIZONTAL, 0, 100, 1);
  gtk_scale_set_draw_value(GTK_SCALE(s_scale), FALSE);
  gtk_widget_set_size_request(s_scale, 240, -1);
  gtk_widget_set_hexpand(s_scale, TRUE);
  gtk_widget_set_valign(s_scale, GTK_ALIGN_CENTER);
  gtk_accessible_update_property(GTK_ACCESSIBLE(s_scale), GTK_ACCESSIBLE_PROPERTY_LABEL, T("sound.volume"), -1);
  g_signal_connect(s_scale, "value-changed", G_CALLBACK(on_vol), NULL);
  adw_action_row_add_suffix(ADW_ACTION_ROW(s_row), s_scale);
  s_val = gtk_label_new("");
  gtk_widget_add_css_class(s_val, "ks-num");
  gtk_label_set_width_chars(GTK_LABEL(s_val), 4);
  gtk_label_set_xalign(GTK_LABEL(s_val), 1);
  adw_action_row_add_suffix(ADW_ACTION_ROW(s_row), s_val);
  s_mute = ks_switch_row(g, "mute", T("sound.mute"), T("sound.mute_sub"));
  g_signal_connect(s_mute, "notify::active", G_CALLBACK(on_mute), NULL);
  ks_note(sp->box, T("sound.keys"));
  return sp->root;
}

void sound_refresh(void) { ks_http("GET", PORT_WEB, "/api/system/status", NULL, vol_answer, NULL); }

/* ================================================================ Accessibility */
static GtkWidget *a_reader, *a_contrast, *a_large, *a_calm;

static void zoom(GtkButton *b, gpointer d) {
  (void)b;
  /* labwc's magnifier keys (desktop/labwc/rc.xml): Windows key + = and Windows key + - */
  const char *key = d;
  const char *argv[] = { "wtype", "-M", "logo", "-k", key, "-m", "logo", NULL };
  ks_spawn(argv);
}

/* The on-screen keyboard (osk/, khoj-osk): whether it opens by itself when a text field gets focus (its state file,
 * $XDG_RUNTIME_DIR/khoj-osk.state, says "auto=1"), and its own settings (key size, look, resting and switches). */
static GtkWidget *a_osk;
static gboolean osk_auto(void) {
  g_autofree char *path = g_build_filename(g_get_user_runtime_dir(), "khoj-osk.state", NULL);
  g_autofree char *s = NULL;
  return g_file_get_contents(path, &s, NULL, NULL) && strstr(s, "auto=1") != NULL;
}
static void set_osk(gboolean on) {
  const char *argv[] = { "khoj-osk", "--cmd", on ? "set:auto_show=always" : "set:auto_show=never", NULL };
  ks_spawn(argv);
}
static void osk_settings(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  const char *argv[] = { "khoj-osk", "--cmd", "settings", NULL };
  ks_spawn(argv);
}

GtkWidget *access_build(void) {
  KsPage *p = ks_page_new("nav.access", NULL);
  GtkWidget *see = ks_group(p->box, "access.seeing", NULL);
  a_reader = switch_row(see, "speaker", "access.reader", "access.reader_sub", set_reader);
  a_contrast = switch_row(see, "contrast", "access.contrast", "access.contrast_sub", set_contrast);
  a_large = switch_row(see, "textsize", "display.large", "display.large_sub", set_large);
  a_calm = switch_row(see, "motion", "access.calm", "access.calm_sub", set_calm);
  GtkWidget *mg = ks_group(p->box, "access.magnifier", "access.magnifier_desc");
  GtkWidget *r = ks_row(mg, "zoomin", T("access.zoom"), T("access.zoom_keys"));
  GtkWidget *out = ks_button(T("access.zoom_out"), FALSE);
  GtkWidget *in = ks_button(T("access.zoom_in"), FALSE);
  g_signal_connect(out, "clicked", G_CALLBACK(zoom), (gpointer)"minus");
  g_signal_connect(in, "clicked", G_CALLBACK(zoom), (gpointer)"equal");
  adw_action_row_add_suffix(ADW_ACTION_ROW(r), out);
  adw_action_row_add_suffix(ADW_ACTION_ROW(r), in);
  g_autofree char *osk = g_find_program_in_path("khoj-osk");
  a_osk = NULL;
  if (osk) {
    GtkWidget *ty = ks_group(p->box, "access.typing", NULL);
    a_osk = switch_row(ty, "keyboard", "access.osk", "access.osk_sub", set_osk);
    GtkWidget *kr = ks_row(ty, "keyboard", T("access.osk_settings"), T("access.osk_settings_sub"));
    GtkWidget *open = ks_button(T("access.osk_open"), FALSE);
    g_signal_connect(open, "clicked", G_CALLBACK(osk_settings), NULL);
    adw_action_row_add_suffix(ADW_ACTION_ROW(kr), open);
  }
  return p->root;
}

static void got_reader(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (!a_reader) return;
  gboolean avail = (status == 200 || status == 503) && jbool(o, "available", FALSE);
  reader_state = avail ? jbool(o, "enabled", FALSE) : -2;
  gtk_widget_set_sensitive(a_reader, avail);
  if (!avail) adw_action_row_set_subtitle(ADW_ACTION_ROW(a_reader), T("access.reader_none"));
  sync_switch(a_reader, reader_state == 1);
}

void access_refresh(void) {
  ks_http("GET", 8751, "/v1/screen-reader", NULL, got_reader, NULL);
  sync_switch(a_contrast, is_contrast());
  sync_switch(a_large, is_large());
  sync_switch(a_calm, is_calm());
  sync_switch(a_osk, osk_auto());
}
