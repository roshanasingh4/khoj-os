/* khoj-osk: the Khoj OS on-screen keyboard (see osk/README.md).
 *
 *   khoj-osk                   run the keyboard (khoj-osk-autostart keeps it running in the desktop session)
 *   khoj-osk --cmd <command>   talk to the running keyboard over $XDG_RUNTIME_DIR/khoj-osk.sock; prints the answer
 *     show | hide | toggle | settings | picker      the taskbar button and the quick-settings tile use these
 *     lang:<code>                                    the shell's language (en, hi, mr, bn, ta, te, gu, kn)
 *     layout:<id>                                    hi-easy, hi-inscript, en, ...
 *     set:<key>=<value>                              a setting (osk/README.md), saved
 *     select | next                                  the scanning switches
 *     press:<key id>                                 press a key as a tap would (tests)
 *     state | geometry                               JSON: what the keyboard shows; where its keys are
 *     reload                                         read the settings file again
 *   khoj-osk --version
 */
#include "osk.h"
#include <gtk4-layer-shell.h>
#include <json-glib/json-glib.h>
#include <gio/gunixsocketaddress.h>
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <string.h>

static Settings st;
static const char *data_dir;

Settings *settings(void) { return &st; }
const char *osk_data_dir(void) { return data_dir; }

/* ---------------------------------------------------------------- settings */
static char *settings_path(void) {
  return g_build_filename(g_get_user_config_dir(), "khoj-osk", "settings.ini", NULL);
}

static char *get_s(GKeyFile *k, const char *key, const char *def, const char *const *allowed) {
  g_autofree char *v = g_key_file_get_string(k, "osk", key, NULL);
  if (v && allowed) {
    gboolean ok = FALSE;
    for (int i = 0; allowed[i]; i++) ok |= !strcmp(allowed[i], v);
    if (!ok) g_clear_pointer(&v, g_free);
  }
  return g_strdup(v ? v : def);
}

static int get_i(GKeyFile *k, const char *key, int def, int lo, int hi) {
  GError *e = NULL;
  int v = g_key_file_get_integer(k, "osk", key, &e);
  if (e) { g_error_free(e); return def; }
  return CLAMP(v, lo, hi);
}

static gboolean get_b(GKeyFile *k, const char *key, gboolean def) {
  GError *e = NULL;
  gboolean v = g_key_file_get_boolean(k, "osk", key, &e);
  if (e) { g_error_free(e); return def; }
  return v;
}

static const char *const AUTO[] = { "touch", "always", "never", NULL };
static const char *const THEME[] = { "auto", "light", "dark", "contrast", NULL };
static const char *const MODE[] = { "touch", "dwell", "scan", NULL };
static const char *const SCAN[] = { "one", "two", NULL };
static const char *const POS[] = { "bottom", "top", NULL };

static void settings_load(void) {
  GKeyFile *k = g_key_file_new();
  g_autofree char *p = settings_path();
  g_key_file_load_from_file(k, p, G_KEY_FILE_NONE, NULL);
  g_free(st.auto_show); st.auto_show = get_s(k, "auto_show", "touch", AUTO);
  st.key_size = get_i(k, "key_size", 56, 48, 96);
  g_free(st.theme); st.theme = get_s(k, "theme", "auto", THEME);
  g_free(st.mode); st.mode = get_s(k, "mode", "touch", MODE);
  st.dwell_ms = get_i(k, "dwell_ms", 1000, 300, 5000);
  g_free(st.scan); st.scan = get_s(k, "scan", "one", SCAN);
  st.scan_ms = get_i(k, "scan_ms", 1400, 400, 6000);
  g_free(st.switch_keys); st.switch_keys = get_s(k, "switch_keys", "space,Return", NULL);
  st.sound = get_b(k, "sound", FALSE);
  st.haptic = get_b(k, "haptic", TRUE);
  st.number_row = get_b(k, "number_row", FALSE);
  st.native_digits = get_b(k, "native_digits", FALSE);
  g_free(st.position); st.position = get_s(k, "position", "bottom", POS);
  g_free(st.layout); st.layout = get_s(k, "layout", "", NULL);
  g_free(st.prev_layout); st.prev_layout = get_s(k, "prev_layout", "", NULL);
  g_free(st.styles); st.styles = get_s(k, "styles", "", NULL);
  g_key_file_unref(k);
}

void settings_save(void) {
  GKeyFile *k = g_key_file_new();
  g_autofree char *p = settings_path();
  g_key_file_load_from_file(k, p, G_KEY_FILE_KEEP_COMMENTS, NULL);
  g_key_file_set_string(k, "osk", "auto_show", st.auto_show);
  g_key_file_set_integer(k, "osk", "key_size", st.key_size);
  g_key_file_set_string(k, "osk", "theme", st.theme);
  g_key_file_set_string(k, "osk", "mode", st.mode);
  g_key_file_set_integer(k, "osk", "dwell_ms", st.dwell_ms);
  g_key_file_set_string(k, "osk", "scan", st.scan);
  g_key_file_set_integer(k, "osk", "scan_ms", st.scan_ms);
  g_key_file_set_string(k, "osk", "switch_keys", st.switch_keys);
  g_key_file_set_boolean(k, "osk", "sound", st.sound);
  g_key_file_set_boolean(k, "osk", "haptic", st.haptic);
  g_key_file_set_boolean(k, "osk", "number_row", st.number_row);
  g_key_file_set_boolean(k, "osk", "native_digits", st.native_digits);
  g_key_file_set_string(k, "osk", "position", st.position);
  g_key_file_set_string(k, "osk", "layout", st.layout ? st.layout : "");
  g_key_file_set_string(k, "osk", "prev_layout", st.prev_layout ? st.prev_layout : "");
  g_key_file_set_string(k, "osk", "styles", st.styles ? st.styles : "");
  g_autofree char *dir = g_path_get_dirname(p);
  g_mkdir_with_parents(dir, 0700);
  g_key_file_save_to_file(k, p, NULL);
  g_key_file_unref(k);
}

static gboolean one_of(const char *v, const char *const *allowed) {
  for (int i = 0; allowed[i]; i++) if (!strcmp(allowed[i], v)) return TRUE;
  return FALSE;
}

static gboolean parse_bool(const char *v, gboolean *out) {
  if (!strcmp(v, "true") || !strcmp(v, "on") || !strcmp(v, "1")) { *out = TRUE; return TRUE; }
  if (!strcmp(v, "false") || !strcmp(v, "off") || !strcmp(v, "0")) { *out = FALSE; return TRUE; }
  return FALSE;
}

static void set_str(char **field, const char *v) { g_free(*field); *field = g_strdup(v); }

gboolean settings_set(const char *key, const char *v) {
  enum { NONE, REBUILD, THEME_, ACCESS, POSITION, STATE, SETTINGS_PAGE } apply = NONE;
  if (!strcmp(key, "auto_show") && one_of(v, AUTO)) { set_str(&st.auto_show, v); apply = STATE; }
  else if (!strcmp(key, "key_size")) { st.key_size = CLAMP(atoi(v), 48, 96); apply = REBUILD; }
  else if (!strcmp(key, "theme") && one_of(v, THEME)) { set_str(&st.theme, v); apply = THEME_; }
  else if (!strcmp(key, "mode") && one_of(v, MODE)) { set_str(&st.mode, v); apply = ACCESS; }
  else if (!strcmp(key, "dwell_ms")) { st.dwell_ms = CLAMP(atoi(v), 300, 5000); apply = ACCESS; }
  else if (!strcmp(key, "scan") && one_of(v, SCAN)) { set_str(&st.scan, v); apply = ACCESS; }
  else if (!strcmp(key, "scan_ms")) { st.scan_ms = CLAMP(atoi(v), 400, 6000); apply = ACCESS; }
  else if (!strcmp(key, "switch_keys")) { set_str(&st.switch_keys, v); apply = ACCESS; }
  else if (!strcmp(key, "sound") && parse_bool(v, &st.sound)) apply = SETTINGS_PAGE;
  else if (!strcmp(key, "haptic") && parse_bool(v, &st.haptic)) apply = SETTINGS_PAGE;
  else if (!strcmp(key, "number_row") && parse_bool(v, &st.number_row)) apply = REBUILD;
  else if (!strcmp(key, "native_digits") && parse_bool(v, &st.native_digits)) apply = REBUILD;
  else if (!strcmp(key, "position") && one_of(v, POS)) { set_str(&st.position, v); apply = POSITION; }
  else if (!strcmp(key, "layout")) return kbd_set_layout(v, TRUE);
  else return FALSE;
  settings_save();
  switch (apply) {
  case REBUILD: kbd_rebuild(); break;
  case THEME_: kbd_apply_theme(); kbd_rebuild(); break;
  case ACCESS: kbd_rebuild(); access_mode_changed(); break;
  case POSITION: kbd_position_changed(); kbd_rebuild(); break;
  case STATE: kbd_rebuild(); kbd_publish(); break;
  case SETTINGS_PAGE: kbd_rebuild(); break;
  default: break;
  }
  return TRUE;
}

/* A touch screen: the seat has touch (libinput reports it for touch screens and pen displays). */
gboolean osk_has_touch(void) {
  if (g_getenv("KHOJ_OSK_TOUCH")) return !strcmp(g_getenv("KHOJ_OSK_TOUCH"), "1");
  GdkSeat *s = gdk_display_get_default_seat(gdk_display_get_default());
  return s && (gdk_seat_get_capabilities(s) & GDK_SEAT_CAPABILITY_TOUCH);
}

/* ---------------------------------------------------------------- the control socket */
static char *socket_path(void) { return g_build_filename(g_get_user_runtime_dir(), "khoj-osk.sock", NULL); }

static char *run_command(const char *cmd) {
  if (g_str_has_prefix(cmd, "press:") || g_str_has_prefix(cmd, "state") || g_str_has_prefix(cmd, "geometry")) {
    /* Tests ask often; the rest is logged. */
  } else {
    g_message("command: %s", cmd);
  }
  if (!strcmp(cmd, "show")) kbd_show(TRUE);
  else if (!strcmp(cmd, "hide")) kbd_hide();
  else if (!strcmp(cmd, "toggle")) kbd_toggle();
  else if (!strcmp(cmd, "settings")) { kbd_show(TRUE); kbd_open_settings(); }
  else if (!strcmp(cmd, "picker")) { kbd_show(TRUE); kbd_open_picker(); }
  else if (!strcmp(cmd, "select") || !strcmp(cmd, "next")) access_switch(cmd);
  else if (!strcmp(cmd, "reload")) { settings_load(); kbd_apply_theme(); kbd_rebuild(); access_mode_changed(); }
  else if (!strcmp(cmd, "state")) return kbd_state_json();
  else if (!strcmp(cmd, "geometry")) return kbd_geometry_json();
  else if (!strcmp(cmd, "version")) return g_strdup("khoj-osk 1");
  else if (g_str_has_prefix(cmd, "lang:")) kbd_set_ui_lang(cmd + 5);
  else if (g_str_has_prefix(cmd, "layout:")) { if (!kbd_set_layout(cmd + 7, TRUE)) return g_strdup("error: no such layout"); }
  else if (g_str_has_prefix(cmd, "press:")) { if (!kbd_press(cmd + 6)) return g_strdup_printf("error: no key %s here", cmd + 6); }
  else if (g_str_has_prefix(cmd, "theme:")) { if (!settings_set("theme", cmd + 6)) return g_strdup("error: no such theme"); }
  else if (g_str_has_prefix(cmd, "set:")) {
    g_auto(GStrv) kv = g_strsplit(cmd + 4, "=", 2);
    if (!kv[0] || !kv[1] || !settings_set(kv[0], kv[1])) return g_strdup_printf("error: cannot set %s", cmd + 4);
  } else {
    return g_strdup_printf("error: unknown command %s", cmd);
  }
  return g_strdup("ok");
}

static gboolean on_incoming(GSocketService *s, GSocketConnection *c, GObject *src, gpointer d) {
  (void)s; (void)src; (void)d;
  GDataInputStream *in = g_data_input_stream_new(g_io_stream_get_input_stream(G_IO_STREAM(c)));
  g_autofree char *line = g_data_input_stream_read_line_utf8(in, NULL, NULL, NULL);
  g_object_unref(in);
  if (line) {
    g_strstrip(line);
    g_autofree char *reply = run_command(line);
    GOutputStream *out = g_io_stream_get_output_stream(G_IO_STREAM(c));
    g_output_stream_write_all(out, reply, strlen(reply), NULL, NULL, NULL);
    g_output_stream_write_all(out, "\n", 1, NULL, NULL, NULL);
  }
  g_io_stream_close(G_IO_STREAM(c), NULL, NULL);
  return TRUE;
}

static int send_command(const char *cmd) {
  g_autofree char *path = socket_path();
  for (int i = 0; i < 100; i++) {
    GSocketClient *c = g_socket_client_new();
    GSocketAddress *a = g_unix_socket_address_new(path);
    GSocketConnection *conn = g_socket_client_connect(c, G_SOCKET_CONNECTABLE(a), NULL, NULL);
    g_object_unref(a);
    g_object_unref(c);
    if (conn) {
      GOutputStream *out = g_io_stream_get_output_stream(G_IO_STREAM(conn));
      g_autofree char *line = g_strdup_printf("%s\n", cmd);
      gboolean ok = g_output_stream_write_all(out, line, strlen(line), NULL, NULL, NULL);
      GString *reply = g_string_new(NULL);
      GInputStream *in = g_io_stream_get_input_stream(G_IO_STREAM(conn));
      char buf[4096];
      gssize n;
      while ((n = g_input_stream_read(in, buf, sizeof buf, NULL, NULL)) > 0) g_string_append_len(reply, buf, n);
      g_io_stream_close(G_IO_STREAM(conn), NULL, NULL);
      g_object_unref(conn);
      fputs(reply->str, stdout);
      gboolean err = g_str_has_prefix(reply->str, "error");
      g_string_free(reply, TRUE);
      return ok && !err ? 0 : 1;
    }
    g_usleep(100000);
  }
  g_printerr("khoj-osk: the keyboard is not running (%s)\n", path);
  return 1;
}

/* ---------------------------------------------------------------- start */
static void got_policy(int status, const char *body, gpointer d) {
  (void)d;
  if (status != 200) return;
  g_autoptr(JsonParser) p = json_parser_new();
  if (!json_parser_load_from_data(p, body, -1, NULL)) return;
  JsonNode *r = json_parser_get_root(p);
  if (!JSON_NODE_HOLDS_OBJECT(r)) return;
  JsonObject *o = json_node_get_object(r);
  if (json_object_has_member(o, "state") && JSON_NODE_HOLDS_OBJECT(json_object_get_member(o, "state")))
    o = json_object_get_object_member(o, "state");
  const char *lang = json_object_get_string_member_with_default(o, "language", NULL);
  if (lang) kbd_set_ui_lang(lang);
}

static void activate(GtkApplication *app, gpointer d) {
  (void)d;
  static gboolean done;
  if (done) return;
  done = TRUE;
  if (!gtk_layer_is_supported()) {
    g_printerr("khoj-osk: the compositor has no wlr-layer-shell\n");
    g_application_quit(G_APPLICATION(app));
    return;
  }
  g_application_hold(G_APPLICATION(app));
  settings_load();
  const char *ul = g_getenv("KHOJ_OSK_LANG");
  i18n_load(ul && *ul ? ul : "en");
  if (!layouts_load()) {
    g_printerr("khoj-osk: no layouts in %s/layouts\n", data_dir);
    g_application_quit(G_APPLICATION(app));
    return;
  }
  kbd_init();
  backend_init();

  GError *err = NULL;
  g_autofree char *path = socket_path();
  unlink(path);
  GSocketService *svc = g_socket_service_new();
  GSocketAddress *a = g_unix_socket_address_new(path);
  if (!g_socket_listener_add_address(G_SOCKET_LISTENER(svc), a, G_SOCKET_TYPE_STREAM, G_SOCKET_PROTOCOL_DEFAULT, NULL,
                                     NULL, &err)) {
    g_warning("control socket %s: %s", path, err->message);
    g_clear_error(&err);
  }
  g_object_unref(a);
  g_signal_connect(svc, "incoming", G_CALLBACK(on_incoming), NULL);
  g_socket_service_start(svc);

  /* The shell's language is policyd's (first-boot setup); the shell also tells us when it changes. */
  http_get(8731, "/v1/state", got_policy, NULL);
  g_print("khoj-osk: ready (layout %s, %s)\n", kbd_layout_id(), osk_has_touch() ? "touch screen" : "no touch screen");
}

int main(int argc, char **argv) {
  if (argc == 3 && !strcmp(argv[1], "--cmd")) return send_command(argv[2]);
  if (argc == 2 && !strcmp(argv[1], "--version")) {
    printf("khoj-osk (GTK %u.%u.%u, gtk4-layer-shell %u.%u.%u)\n", gtk_get_major_version(), gtk_get_minor_version(),
           gtk_get_micro_version(), gtk_layer_get_major_version(), gtk_layer_get_minor_version(),
           gtk_layer_get_micro_version());
    return 0;
  }
  if (argc > 1) {
    g_printerr("usage: khoj-osk [--cmd show|hide|toggle|settings|picker|lang:<code>|layout:<id>|set:<key>=<value>|"
               "select|next|press:<id>|state|geometry|reload]\n");
    return 2;
  }
  data_dir = g_getenv("KHOJ_OSK_DATA");
  if (!data_dir || !*data_dir) data_dir = OSK_DATA_DIR_DEFAULT;
  /* Cheap and predictable on 4 GB PCs and on PCs without a working GPU driver, as khoj-shell. */
  g_setenv("GSK_RENDERER", g_getenv("KHOJ_OSK_RENDERER") ? g_getenv("KHOJ_OSK_RENDERER") : "cairo", FALSE);
  GtkApplication *app = gtk_application_new("in.khoj.Osk", G_APPLICATION_NON_UNIQUE);
  g_signal_connect(app, "activate", G_CALLBACK(activate), NULL);
  char *args[] = { argv[0], NULL };
  int r = g_application_run(G_APPLICATION(app), 1, args);
  g_object_unref(app);
  return r;
}
