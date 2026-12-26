/* khoj-shell entry point: the GTK application, the theme, and a control socket so labwc key bindings and the
 * session scripts can drive the running shell:
 *   khoj-shell                       run the shell
 *   khoj-shell --cmd <command>       start | quick | notify | power | lock | close | refresh | launch:<app-id> |
 *                                    volume:up|down|mute | lang:<code> (en hi mr bn ta te gu kn) | theme:light|dark|toggle |
 *                                    toast:<title>|<body> | settings:<page> | open:<app-id>|<file> |
 *                                    night:on|off|toggle | contrast:on|off|toggle | text:large|normal|toggle |
 *                                    bt:on|off|toggle | reader:on|off|toggle | typing:toggle|english|native|phonetic|inscript|<fcitx5 method> |
 *                                    osk (the on-screen keyboard's state changed: osk.c) | url:<khoj://app/...> |
 *                                    activate:<app-id> (bring its window to the front)
 *   khoj-shell --open-url <url>      the same as --cmd url:<url> (the x-scheme-handler/khoj handler, khojurl.c)
 * The socket is $XDG_RUNTIME_DIR/khoj-shell.sock (the runtime dir is private to the student). */
#include "shell.h"
#include <gtk4-layer-shell.h>
#include <stdlib.h>
#include <gio/gunixsocketaddress.h>
#include <json-glib/json-glib.h>
#include <string.h>
#include <stdio.h>
#include <unistd.h>

static GKeyFile *theme_ini;
static const char *data_dir;
static gboolean dark;
static GtkCssProvider *css;
static JsonObject *tokens;   /* tokens.json: { light: {...}, dark: {...} } */

const char *shell_data_dir(void) { return data_dir; }
gboolean shell_dark(void) { return dark; }

int shell_token(const char *name, int fallback) {
  GError *err = NULL;
  if (!theme_ini) return fallback;
  int v = g_key_file_get_integer(theme_ini, "shell", name, &err);
  if (err) { g_error_free(err); return fallback; }
  return v;
}

gboolean shell_color(const char *token, GdkRGBA *out) {
  if (!tokens) return FALSE;
  JsonObject *t = json_object_get_object_member(tokens, dark ? "dark" : "light");
  const char *v = t ? json_object_get_string_member_with_default(t, token, NULL) : NULL;
  return v && gdk_rgba_parse(out, v);
}

GtkWindow *layer_window(const char *name_space, int layer, gboolean kbd) {
  GtkWindow *w = GTK_WINDOW(gtk_window_new());
  gtk_application_add_window(GTK_APPLICATION(g_application_get_default()), w);
  gtk_layer_init_for_window(w);
  gtk_layer_set_namespace(w, name_space);
  gtk_layer_set_layer(w, (GtkLayerShellLayer)layer);
  gtk_layer_set_keyboard_mode(w, kbd ? GTK_LAYER_SHELL_KEYBOARD_MODE_ON_DEMAND : GTK_LAYER_SHELL_KEYBOARD_MODE_NONE);
  gtk_widget_add_css_class(GTK_WIDGET(w), "k-layer");
  gtk_widget_add_css_class(GTK_WIDGET(w), name_space);
  return w;
}

void shell_close_panels(void) {
  launcher_show(FALSE);
  quick_show(FALSE);
  notify_show(FALSE);
  power_show(FALSE);
}

static void load_css(void);
static guint changed_id;
static gboolean changed_cb(gpointer d) {
  (void)d;
  changed_id = 0;
  load_css();   /* Indic scripts have their own type sizes (the identity's :root:lang(hi)) */
  a11y_apply();
  bar_update();
  quick_update();
  lock_update();
  focus_changed();   /* the window in front or the lock screen changed: tell policyd (focus.c) */
  return G_SOURCE_REMOVE;
}
void shell_changed(void) {
  if (!changed_id) changed_id = g_idle_add(changed_cb, NULL);
}

/* ---- light and dark ---- */
static char *settings_path(void) {
  return g_build_filename(g_get_user_config_dir(), "khoj-desktop", "settings.ini", NULL);
}

static char *ini_get(const char *key) {
  GKeyFile *k = g_key_file_new();
  g_autofree char *path = settings_path();
  char *v = g_key_file_load_from_file(k, path, G_KEY_FILE_NONE, NULL) ? g_key_file_get_string(k, "desktop", key, NULL)
                                                                     : NULL;
  g_key_file_unref(k);
  return v;
}
static void ini_set(const char *key, const char *value) {
  GKeyFile *k = g_key_file_new();
  g_autofree char *path = settings_path();
  g_key_file_load_from_file(k, path, G_KEY_FILE_KEEP_COMMENTS, NULL);
  g_key_file_set_string(k, "desktop", key, value);
  g_autofree char *dir = g_path_get_dirname(path);
  g_mkdir_with_parents(dir, 0700);
  g_key_file_save_to_file(k, path, NULL);
  g_key_file_unref(k);
}
gboolean shell_lang_saved(void) {
  g_autofree char *l = ini_get("lang");
  return l && *l;
}

/* on|off|toggle (and the given synonyms) against the current value */
static gboolean switch_arg(const char *v, gboolean cur, const char *on_word, const char *off_word) {
  if (!strcmp(v, "toggle")) return !cur;
  return !strcmp(v, "on") || (on_word && !strcmp(v, on_word)) ? TRUE : (!strcmp(v, "off") || (off_word && !strcmp(v, off_word))) ? FALSE : cur;
}

/* Indian-language typing (lang/'s Fcitx5) follows the computer's language: a Tamil desktop types Tamil, by sound
 * (GoVarnam, named by the language code) or InScript, as the student picked (settings.ini "typing_style": phonetic
 * or inscript). An English desktop types Hindi. Ctrl+Space switches English and that language: Fcitx5's default
 * input method is set to it whenever the language changes (fcitx5-remote -s, then -c when English was on). */
static const struct { const char *code, *inscript, *english; } TYPING[] = {
  { "hi", "keyboard-in", "Hindi" },         { "mr", "keyboard-in-marathi", "Marathi" },
  { "gu", "keyboard-in-guj", "Gujarati" },  { "bn", "keyboard-in-ben_inscript", "Bengali" },
  { "kn", "keyboard-in-kan", "Kannada" },   { "ta", "keyboard-in-tam", "Tamil" },
  { "te", "keyboard-in-tel", "Telugu" },
};
static guint typing_index(void) {
  for (guint i = 0; i < G_N_ELEMENTS(TYPING); i++)
    if (!strcmp(TYPING[i].code, shell_lang())) return i;
  return 0;   /* English: Hindi */
}
static gboolean typing_inscript(void) {
  g_autofree char *s = ini_get("typing_style");
  if (s && *s) return !strcmp(s, "inscript");
  g_autofree char *old = ini_get("typing_hindi");   /* the Hindi-only setting before */
  return old && g_str_has_prefix(old, "keyboard-in");
}
const char *shell_typing_method(void) {
  guint i = typing_index();
  return typing_inscript() ? TYPING[i].inscript : TYPING[i].code;
}
gboolean shell_typing_is_inscript(const char *im) { return im && g_str_has_prefix(im, "keyboard-in"); }
char *shell_typing_label(void) {   /* "{lang} typing", the language in the desktop's language */
  guint i = typing_index();
  const char *name = !strcmp(shell_lang(), "en") ? TYPING[i].english : lang_display_name(TYPING[i].code);
  g_auto(GStrv) parts = g_strsplit(tr("typing.native"), "{lang}", -1);
  return g_strjoinv(name, parts);
}
/* Only talk to a Fcitx5 that khoj-ime started: fcitx5-remote would D-Bus-start a plain one (without Khoj's
 * XDG_CONFIG_DIRS), which saves an English-only profile over Khoj's defaults. */
gboolean shell_fcitx_running(void) {
  GDBusConnection *bus = g_bus_get_sync(G_BUS_TYPE_SESSION, NULL, NULL);
  if (!bus) return FALSE;
  GVariant *r = g_dbus_connection_call_sync(bus, "org.freedesktop.DBus", "/org/freedesktop/DBus",
                                            "org.freedesktop.DBus", "NameHasOwner", g_variant_new("(s)", "org.fcitx.Fcitx5"),
                                            G_VARIANT_TYPE("(b)"), G_DBUS_CALL_FLAGS_NONE, 500, NULL, NULL);
  gboolean has = FALSE;
  if (r) { g_variant_get(r, "(b)", &has); g_variant_unref(r); }
  g_object_unref(bus);
  return has;
}
static char *fcitx_current(void) {
  if (!shell_fcitx_running()) return NULL;
  char *out = NULL;
  const char *q[] = { "fcitx5-remote", "-n", NULL };
  if (!g_spawn_sync(NULL, (char **)q, NULL, G_SPAWN_SEARCH_PATH | G_SPAWN_STDERR_TO_DEV_NULL, NULL, NULL, &out, NULL,
                    NULL, NULL)) return NULL;
  if (out) g_strstrip(out);
  if (out && !*out) g_clear_pointer(&out, g_free);
  return out;
}
static void fcitx(const char *a1, const char *a2) {
  if (!shell_fcitx_running()) return;
  const char *argv[] = { "fcitx5-remote", a1, a2, NULL };
  g_spawn_sync(NULL, (char **)argv, NULL, G_SPAWN_SEARCH_PATH | G_SPAWN_STDOUT_TO_DEV_NULL | G_SPAWN_STDERR_TO_DEV_NULL,
               NULL, NULL, NULL, NULL, NULL, NULL);
}
/* Make the language's method Fcitx5's default (Ctrl+Space), keeping English on if it was. */
void shell_typing_follow(void) {
  g_autofree char *cur = fcitx_current();
  const char *want = shell_typing_method();
  if (!cur || !strcmp(cur, want)) return;
  gboolean english = !strcmp(cur, "keyboard-us");
  fcitx("-s", want);
  if (english) fcitx("-c", NULL);
}
static void fcitx_appeared(GDBusConnection *c, const char *name, const char *owner, gpointer d) {
  (void)c; (void)name; (void)owner; (void)d;
  shell_typing_follow();   /* khoj-ime started Fcitx5: Ctrl+Space types the desktop's language */
}

/* typing:toggle (English or the language), english, native, phonetic, inscript, or an Fcitx5 method name. */
void shell_typing(const char *v) {
  if (!strcmp(v, "phonetic") || !strcmp(v, "inscript")) {
    ini_set("typing_style", v);
    v = "native";
  } else if (strcmp(v, "toggle") && strcmp(v, "english") && strcmp(v, "native") && strcmp(v, "keyboard-us")) {
    ini_set("typing_style", shell_typing_is_inscript(v) ? "inscript" : "phonetic");
    fcitx("-s", v);
    return;
  }
  if (!strcmp(v, "toggle")) {
    g_autofree char *cur = fcitx_current();
    v = !cur || !strcmp(cur, "keyboard-us") ? "native" : "english";
  }
  if (!strcmp(v, "native")) fcitx("-s", shell_typing_method());
  else fcitx("-c", NULL);
}

static char *css_loaded;
static void load_css(void) {
  g_autofree char *file = g_strdup_printf("shell-%s%s.css", dark ? "dark" : "light",
                                          shell_lang_indic() ? "-hi" : "");
  if (!g_strcmp0(file, css_loaded)) return;
  g_free(css_loaded);
  css_loaded = g_strdup(file);
  if (!css) {
    css = gtk_css_provider_new();
    /* Above the GTK theme and any user stylesheet, so the look is always the Khoj one. */
    gtk_style_context_add_provider_for_display(gdk_display_get_default(), GTK_STYLE_PROVIDER(css),
                                               GTK_STYLE_PROVIDER_PRIORITY_USER + 10);
  }
  g_autofree char *path = g_build_filename(data_dir, file, NULL);
  gtk_css_provider_load_from_path(css, path);
  g_object_set(gtk_settings_get_default(), "gtk-application-prefer-dark-theme", dark, NULL);
}

/* labwc runs from a copy of its config in the runtime dir (khoj-desktop-session), so the window theme can follow. */
static void labwc_theme(void) {
  const char *dir = g_getenv("KHOJ_LABWC_CONFIG");
  if (!dir || !*dir) return;
  g_autofree char *rc = g_build_filename(dir, "rc.xml", NULL);
  g_autofree char *text = NULL;
  if (!g_file_get_contents(rc, &text, NULL, NULL)) return;
  GString *s = g_string_new(text);
  g_string_replace(s, dark ? "<name>Khoj-Light</name>" : "<name>Khoj-Dark</name>",
                   dark ? "<name>Khoj-Dark</name>" : "<name>Khoj-Light</name>", 0);
  if (strcmp(s->str, text) && g_file_set_contents(rc, s->str, -1, NULL)) {
    char *argv[] = { "labwc", "--reconfigure", NULL };
    g_spawn_async(NULL, argv, NULL, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, NULL);
  }
  g_string_free(s, TRUE);
}

/* On screens up to 1366x768 app windows open maximized: labwc shrinks only maximized windows for the on-screen
 * keyboard's exclusive zone (osk/), so a Files or Text Editor window at its own size would be covered. Dialogs
 * (a parent, or a fixed size) and layer surfaces (the shell, the keyboard) are left alone. Written between the
 * khoj:small-screen markers of the runtime rc.xml, and labwc reconfigured, when the screen size changes. */
static void labwc_small_screen(void) {
  const char *dir = g_getenv("KHOJ_LABWC_CONFIG");
  GListModel *mons = gdk_display_get_monitors(gdk_display_get_default());
  GdkMonitor *m = g_list_model_get_n_items(mons) ? g_list_model_get_item(mons, 0) : NULL;
  if (!dir || !*dir || !m) { if (m) g_object_unref(m); return; }
  GdkRectangle g;
  gdk_monitor_get_geometry(m, &g);
  g_object_unref(m);
  if (g.width <= 0) return;
  gboolean small = g.width <= 1366 && g.height <= 768;
  g_autofree char *rc = g_build_filename(dir, "rc.xml", NULL);
  g_autofree char *text = NULL;
  if (!g_file_get_contents(rc, &text, NULL, NULL)) return;
  char *mark = strstr(text, "<!-- khoj:small-screen"), *end = strstr(text, "<!-- /khoj:small-screen -->");
  if (!mark || !end || end < mark) return;
  char *start = strstr(mark, "-->") + 3;
  g_autofree char *head = g_strndup(text, start - text);
  const char *rule = small ? "\n  <windowRules><windowRule identifier=\"*\" type=\"normal\">"
                             "<action name=\"Maximize\"/></windowRule></windowRules>\n  "
                           : "\n  ";
  g_autofree char *out = g_strconcat(head, rule, end, NULL);
  if (strcmp(out, text) && g_file_set_contents(rc, out, -1, NULL)) {
    char *argv[] = { "labwc", "--reconfigure", NULL };
    g_spawn_async(NULL, argv, NULL, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, NULL);
  }
  g_message("labwc: app windows open %s (%dx%d)", small ? "maximized" : "at their own size", g.width, g.height);
}

static void monitors_changed(void) { labwc_small_screen(); }
static void on_monitors(GListModel *l, guint p, guint r, guint a, gpointer d) {
  (void)l; (void)p; (void)r; (void)a; (void)d;
  monitors_changed();
}
static void on_geometry(GObject *o, GParamSpec *ps, gpointer d) { (void)o; (void)ps; (void)d; monitors_changed(); }

static void watch_screen(void) {
  GListModel *mons = gdk_display_get_monitors(gdk_display_get_default());
  g_signal_connect(mons, "items-changed", G_CALLBACK(on_monitors), NULL);
  for (guint i = 0; i < g_list_model_get_n_items(mons); i++) {
    GdkMonitor *m = g_list_model_get_item(mons, i);
    g_signal_connect(m, "notify::geometry", G_CALLBACK(on_geometry), NULL);
    g_object_unref(m);
  }
  labwc_small_screen();
}

void shell_set_dark(gboolean d) {
  if (d == dark && css) return;
  dark = d;
  load_css();
  background_reload();
  labwc_theme();
  portal_theme_changed();
  GKeyFile *k = g_key_file_new();
  g_autofree char *path = settings_path();
  g_key_file_load_from_file(k, path, G_KEY_FILE_KEEP_COMMENTS, NULL);
  g_key_file_set_string(k, "desktop", "theme", dark ? "dark" : "light");
  g_autofree char *dir = g_path_get_dirname(path);
  g_mkdir_with_parents(dir, 0700);
  g_key_file_save_to_file(k, path, NULL);
  g_key_file_unref(k);
  shell_changed();
}

/* desktop.yml's stand-in for the on-screen keyboard (osk/): a bottom slab on the top layer with an exclusive zone
 * of that many px, as the keyboard has; 0 removes it. */
static GtkWindow *fake_osk;
static void test_osk(int px) {
  if (fake_osk) { gtk_window_destroy(fake_osk); fake_osk = NULL; }
  if (px <= 0) return;
  fake_osk = layer_window("khoj-test-osk", GTK_LAYER_SHELL_LAYER_TOP, FALSE);
  gtk_layer_set_anchor(fake_osk, GTK_LAYER_SHELL_EDGE_BOTTOM, TRUE);
  gtk_layer_set_anchor(fake_osk, GTK_LAYER_SHELL_EDGE_LEFT, TRUE);
  gtk_layer_set_anchor(fake_osk, GTK_LAYER_SHELL_EDGE_RIGHT, TRUE);
  gtk_layer_set_exclusive_zone(fake_osk, px);
  GtkWidget *slab = gtk_label_new("on-screen keyboard");
  gtk_widget_add_css_class(slab, "test-osk");
  gtk_widget_set_size_request(slab, -1, px);
  gtk_window_set_child(fake_osk, slab);
  gtk_window_present(fake_osk);
}

/* ---- control socket ---- */
static void run_command(const char *cmd) {
  g_message("command: %s", cmd);
  if (!strcmp(cmd, "start") || !strcmp(cmd, "launcher")) launcher_toggle();
  else if (!strcmp(cmd, "quick")) quick_toggle();
  else if (!strcmp(cmd, "quick:wifi")) quick_show_wifi();
  else if (g_str_has_prefix(cmd, "quick:join:")) quick_join(cmd + 11);
  else if (g_str_has_prefix(cmd, "test-osk:")) test_osk(atoi(cmd + 9));
  else if (!strcmp(cmd, "notify")) notify_toggle();
  else if (!strcmp(cmd, "power")) { shell_close_panels(); power_show(TRUE); }
  else if (!strcmp(cmd, "switch-profile")) { shell_close_panels(); profile_switch(); }   /* the power menu's item */
  else if (!strcmp(cmd, "lock")) lock_show(FALSE);
  else if (!strcmp(cmd, "unlock")) lock_unlock();   /* as the Unlock button: never while computer time is over */
  else if (!strcmp(cmd, "close")) shell_close_panels();
  else if (!strcmp(cmd, "refresh")) { policy_refresh(); system_refresh(); }
  else if (g_str_has_prefix(cmd, "launch:")) {
    KApp *a = apps_find(cmd + 7);
    if (a) apps_launch(a); else g_warning("no app %s", cmd + 7);
  } else if (g_str_has_prefix(cmd, "url:")) {   /* url:khoj://app/<id>[?path=...] (khojurl.c) */
    shell_open_url(cmd + 4);
  } else if (g_str_has_prefix(cmd, "activate:")) {   /* activate:<app id>: bring its first window to the front */
    KApp *a = apps_find(cmd + 9);
    GPtrArray *tops = toplevels();
    for (guint i = 0; a && tops && i < tops->len; i++) {
      KTop *t = tops->pdata[i];
      if (t->ready && apps_for_window(t->app_id) == a) { toplevel_activate(t); break; }
    }
  } else if (g_str_has_prefix(cmd, "minimize:")) {   /* minimize:<app id>: every window of that app */
    KApp *a = apps_find(cmd + 9);
    GPtrArray *tops = toplevels();
    for (guint i = 0; a && tops && i < tops->len; i++) {
      KTop *t = tops->pdata[i];
      if (t->ready && apps_for_window(t->app_id) == a) toplevel_minimize(t);
    }
  } else if (g_str_has_prefix(cmd, "volume:")) {
    const char *v = cmd + 7;
    if (!strcmp(v, "up")) audio_step(5);
    else if (!strcmp(v, "down")) audio_step(-5);
    else if (!strcmp(v, "mute")) audio_set_muted(!audio_muted());
    osd_volume();
  } else if (!strcmp(cmd, "osk")) {
    osk_reload();
    shell_changed();
  } else if (g_str_has_prefix(cmd, "lang:")) {
    shell_set_lang(cmd + 5);
    ini_set("lang", shell_lang());   /* the student's choice, kept over policyd's from now on */
  } else if (g_str_has_prefix(cmd, "theme:")) shell_set_dark(!strcmp(cmd + 6, "toggle") ? !dark : !strcmp(cmd + 6, "dark"));
  else if (g_str_has_prefix(cmd, "settings:")) {   /* Khoj Settings at a page: settings:bluetooth */
    KApp *a = apps_find("settings");
    if (a) { g_autofree char *arg = g_strdup_printf("--page=%s", cmd + 9); apps_launch_arg(a, arg); }
  } else if (g_str_has_prefix(cmd, "open:")) {   /* open:<app-id>|<file>: an app with one file */
    char **p = g_strsplit(cmd + 5, "|", 2);
    KApp *a = p[0] ? apps_find(p[0]) : NULL;
    if (a && p[1] && *p[1]) apps_launch_arg(a, p[1]); else g_warning("bad %s", cmd);
    g_strfreev(p);
  } else if (g_str_has_prefix(cmd, "night:")) {
    if (nightlight_available()) nightlight_set(switch_arg(cmd + 6, nightlight_on(), NULL, NULL));
  } else if (g_str_has_prefix(cmd, "contrast:")) a11y_set(switch_arg(cmd + 9, a11y_contrast(), NULL, NULL), a11y_large());
  else if (g_str_has_prefix(cmd, "text:")) a11y_set(a11y_contrast(), switch_arg(cmd + 5, a11y_large(), "large", "normal"));
  else if (g_str_has_prefix(cmd, "bt:")) {
    if (sys()->bt_adapter) system_set_bluetooth(switch_arg(cmd + 3, sys()->bt_powered, NULL, NULL));
  } else if (g_str_has_prefix(cmd, "reader:")) {
    if (screenreader_available()) screenreader_set(switch_arg(cmd + 7, screenreader_on(), NULL, NULL));
  } else if (g_str_has_prefix(cmd, "typing:")) shell_typing(cmd + 7);
  else if (g_str_has_prefix(cmd, "toast:")) {
    char **p = g_strsplit(cmd + 6, "|", 2);
    toast("bell", p[0], p[0] ? p[1] : NULL);
    g_strfreev(p);
  } else g_warning("unknown command %s", cmd);
}

static gboolean on_incoming(GSocketService *svc, GSocketConnection *conn, GObject *src, gpointer d) {
  (void)svc; (void)src; (void)d;
  GInputStream *in = g_io_stream_get_input_stream(G_IO_STREAM(conn));
  char buf[512];
  gsize n = 0;
  if (g_input_stream_read_all(in, buf, sizeof buf - 1, &n, NULL, NULL)) {
    buf[n] = 0;
    g_strchomp(buf);
    if (n) run_command(buf);
  }
  return FALSE;
}

static char *socket_path(void) {
  return g_build_filename(g_get_user_runtime_dir(), "khoj-shell.sock", NULL);
}

static int send_command(const char *cmd) {
  g_autofree char *path = socket_path();
  /* The session starts the shell and the first app at the same time: wait up to 15 s for the socket. */
  for (int i = 0; i < 150; i++) {
    GSocketClient *c = g_socket_client_new();
    GSocketAddress *a = g_unix_socket_address_new(path);
    GSocketConnection *conn = g_socket_client_connect(c, G_SOCKET_CONNECTABLE(a), NULL, NULL);
    g_object_unref(a);
    g_object_unref(c);
    if (conn) {
      GOutputStream *out = g_io_stream_get_output_stream(G_IO_STREAM(conn));
      gboolean ok = g_output_stream_write_all(out, cmd, strlen(cmd), NULL, NULL, NULL);
      g_io_stream_close(G_IO_STREAM(conn), NULL, NULL);
      g_object_unref(conn);
      return ok ? 0 : 1;
    }
    g_usleep(100000);
  }
  g_printerr("khoj-shell: the shell is not running (%s)\n", path);
  return 1;
}

static void activate(GtkApplication *app, gpointer d) {
  (void)d;
  static gboolean done;
  if (done) return;
  done = TRUE;
  if (!gtk_layer_is_supported()) {
    g_printerr("khoj-shell: the compositor has no wlr-layer-shell\n");
    g_application_quit(G_APPLICATION(app));
    return;
  }
  g_application_hold(G_APPLICATION(app));

  g_autofree char *tok = g_build_filename(data_dir, "tokens.json", NULL);
  JsonParser *tp = json_parser_new();
  if (json_parser_load_from_file(tp, tok, NULL)) tokens = json_object_ref(json_node_get_object(json_parser_get_root(tp)));
  g_object_unref(tp);

  /* The theme: the student's last choice, else the build's default. */
  GKeyFile *k = g_key_file_new();
  g_autofree char *sp = settings_path();
  g_autofree char *def = g_key_file_get_string(theme_ini, "shell", "default_theme", NULL);
  g_autofree char *saved = g_key_file_load_from_file(k, sp, G_KEY_FILE_NONE, NULL)
                               ? g_key_file_get_string(k, "desktop", "theme", NULL) : NULL;
  g_key_file_unref(k);
  const char *env = g_getenv("KHOJ_DESKTOP_THEME");
  dark = !g_strcmp0(env && *env ? env : saved ? saved : def, "dark");
  load_css();
  g_autofree char *font = g_key_file_get_string(theme_ini, "shell", "font", NULL);
  g_object_set(gtk_settings_get_default(), "gtk-enable-animations", shell_token("animations", 1) != 0, NULL);
  if (font) {
    g_autofree char *f = g_strdup_printf("%s %d", font, shell_token("font_size", 10));
    g_object_set(gtk_settings_get_default(), "gtk-font-name", f, NULL);
  }
  /* Text as the identity's mockups draw it: greyscale antialiasing, slight hinting, unhinted metrics (no glyphs
   * snapped to whole pixels, which makes Noto Sans look heavy and uneven at 12-14 px). */
  g_object_set(gtk_settings_get_default(), "gtk-font-rendering", GTK_FONT_RENDERING_MANUAL,
               "gtk-hint-font-metrics", FALSE, "gtk-xft-antialias", 1, "gtk-xft-hinting", 1,
               "gtk-xft-hintstyle", "hintslight", "gtk-xft-rgba", "none", NULL);

  g_autofree char *apps = g_build_filename(data_dir, "apps.json", NULL);
  apps_load(apps);

  GError *err = NULL;
  g_autofree char *path = socket_path();
  unlink(path);
  GSocketService *svc = g_socket_service_new();
  GSocketAddress *a = g_unix_socket_address_new(path);
  if (!g_socket_listener_add_address(G_SOCKET_LISTENER(svc), a, G_SOCKET_TYPE_STREAM, G_SOCKET_PROTOCOL_DEFAULT,
                                     NULL, NULL, &err)) {
    g_warning("control socket %s: %s", path, err->message);
    g_clear_error(&err);
  }
  g_object_unref(a);
  g_signal_connect(svc, "incoming", G_CALLBACK(on_incoming), NULL);
  g_socket_service_start(svc);

  background_init();
  bar_init();
  launcher_init();
  quick_init();
  notify_init();
  power_init();
  lock_init();
  toplevels_init();
  nightlight_init();
  portal_init();
  a11y_init();
  osk_reload();
  audio_init();
  system_init();
  policy_init();
  classroom_init();
  focus_init();
  profile_init();
  flatpak_init();
  sysnotice_init();
  screenreader_init();
  labwc_theme();
  watch_screen();
  g_autofree char *saved_lang = ini_get("lang");   /* the student's language (Settings), over policyd's */
  if (saved_lang && *saved_lang) shell_set_lang(saved_lang);
  g_bus_watch_name(G_BUS_TYPE_SESSION, "org.fcitx.Fcitx5", G_BUS_NAME_WATCHER_FLAGS_NONE, fcitx_appeared, NULL, NULL,
                   NULL);   /* Fcitx5 (khoj-ime) starts with the session; never auto-started from here */
  shell_changed();
  g_print("khoj-shell: ready\n");
}

int main(int argc, char **argv) {
  if (argc == 3 && !strcmp(argv[1], "--cmd")) return send_command(argv[2]);
  if (argc == 3 && !strcmp(argv[1], "--open-url")) {
    g_autofree char *c = g_strconcat("url:", argv[2], NULL);
    return send_command(c);
  }
  if (argc == 2 && !strcmp(argv[1], "--version")) {
    printf("khoj-shell (GTK %u.%u.%u, gtk4-layer-shell %u.%u.%u)\n", gtk_get_major_version(), gtk_get_minor_version(),
           gtk_get_micro_version(), gtk_layer_get_major_version(), gtk_layer_get_minor_version(),
           gtk_layer_get_micro_version());
    return 0;
  }
  if (argc == 2 && !strcmp(argv[1], "--setup")) {
    const char *d = g_getenv("KHOJ_DESKTOP_DATA");
    return setup_main(d && *d ? d : KHOJ_DATA_DIR_DEFAULT);
  }
  if (argc > 1) {
    g_printerr("usage: khoj-shell [--cmd start|quick|notify|power|lock|close|refresh|launch:<id>|volume:up|down|mute|"
               "lang:<code>|theme:light|dark|toggle|toast:|settings:<page>|open:<id>|<file>|night:|contrast:|text:|bt:|"
               "reader:|typing:|osk|url:<khoj://...>|activate:<id>] | --open-url <khoj://app/...> | --setup | --version\n");
    return 2;
  }
  data_dir = g_getenv("KHOJ_DESKTOP_DATA");
  if (!data_dir || !*data_dir) data_dir = KHOJ_DATA_DIR_DEFAULT;
  theme_ini = g_key_file_new();
  g_autofree char *ini = g_build_filename(data_dir, "theme.ini", NULL);
  if (!g_key_file_load_from_file(theme_ini, ini, G_KEY_FILE_NONE, NULL)) g_warning("no %s", ini);
  /* Cheap and predictable on 4 GB PCs and on PCs without a working GPU driver. */
  g_setenv("GSK_RENDERER", g_getenv("KHOJ_SHELL_RENDERER") ? g_getenv("KHOJ_SHELL_RENDERER") : "cairo", FALSE);
  GtkApplication *app = gtk_application_new("in.khoj.Shell", G_APPLICATION_NON_UNIQUE);
  g_signal_connect(app, "activate", G_CALLBACK(activate), NULL);
  char *args[] = { argv[0], NULL };
  int r = g_application_run(G_APPLICATION(app), 1, args);
  g_object_unref(app);
  return r;
}
