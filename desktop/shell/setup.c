/* khoj-shell --setup: first-boot setup on labwc (khoj-desktop-setup.service), so the screen reader works from the first
 * screen (Orca needs labwc's KeyboardMonitor; Cage has none). No taskbar and nothing else: the browser full screen on
 * the setup pages (KHOJ_START_URL, else /setup/), opened again if it closes. When khoj-policyd says the computer is
 * set up, labwc is asked to exit; the unit then starts the computer's usual session. */
#include "shell.h"
#include <json-glib/json-glib.h>
#include <signal.h>

static GMainLoop *loop;
static char *url;
static gboolean done;
static GPid browser;
static guint fails;

static void open_browser(void);

static void browser_exited(GPid pid, int status, gpointer d) {
  (void)status; (void)d;
  g_spawn_close_pid(pid);
  browser = 0;
  if (done) return;
  if (++fails > 20) g_usleep(5 * G_USEC_PER_SEC);
  open_browser();
}

static void open_browser(void) {
  const char *extra[] = { "--kiosk", "--no-first-run", url, NULL };
  g_auto(GStrv) argv = apps_browser_argv(extra);
  if (!argv) { g_warning("setup: the Khoj browser is not installed"); return; }
  GError *err = NULL;
  if (!g_spawn_async(NULL, argv, NULL, G_SPAWN_DO_NOT_REAP_CHILD, NULL, NULL, &browser, &err)) {
    g_warning("setup: %s", err->message);
    g_error_free(err);
    return;
  }
  g_child_watch_add(browser, browser_exited, NULL);
}

static gboolean poll_cb(gpointer d);

static void got_state(int status, const char *body, gpointer d) {
  (void)d;
  gboolean onboarded = FALSE;
  if (status == 200) {
    JsonParser *p = json_parser_new();
    if (json_parser_load_from_data(p, body, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p)))
      onboarded = json_object_get_boolean_member_with_default(json_node_get_object(json_parser_get_root(p)),
                                                              "onboarded", FALSE);
    g_object_unref(p);
  }
  if (onboarded) {
    g_message("setup: the computer is set up; ending the setup session");
    done = TRUE;
    /* Give the last setup page (it may hand over to the tour) a moment, then leave. */
    g_usleep(2 * G_USEC_PER_SEC);
    if (browser) kill(browser, SIGTERM);
    const char *ex[] = { "labwc", "--exit", NULL };
    g_spawn_async(NULL, (char **)ex, NULL, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, NULL);
    g_main_loop_quit(loop);
    return;
  }
  g_timeout_add_seconds(3, poll_cb, NULL);
}

static gboolean poll_cb(gpointer d) {
  (void)d;
  http_request("GET", POLICYD_PORT, "/v1/state", NULL, got_state, NULL);
  return G_SOURCE_REMOVE;
}

int setup_main(const char *data_dir) {
  g_autofree char *apps = g_build_filename(data_dir, "apps.json", NULL);
  apps_load(apps);
  const char *u = g_getenv("KHOJ_START_URL");
  url = g_strdup(u && *u ? u : "http://127.0.0.1:8730/setup/");
  loop = g_main_loop_new(NULL, FALSE);
  open_browser();
  poll_cb(NULL);
  g_main_loop_run(loop);
  return 0;
}
