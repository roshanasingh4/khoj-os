/* The open windows, from labwc's zwlr_foreign_toplevel_manager_v1, for the taskbar: title, app id and state, and
 * activate / minimise / close. Uses GDK's own Wayland connection, so events arrive on the GTK main loop. */
#include "shell.h"
#include <gdk/wayland/gdkwayland.h>
#include <string.h>
#include <wayland-client.h>
#include "wlr-foreign-toplevel-management-unstable-v1-client-protocol.h"

static GPtrArray *tops;
static struct zwlr_foreign_toplevel_manager_v1 *manager;
static struct wl_seat *seat;

GPtrArray *toplevels(void) { return tops; }

static void top_free(KTop *t) {
  g_free(t->title);
  g_free(t->app_id);
  g_free(t);
}

static void h_title(void *d, struct zwlr_foreign_toplevel_handle_v1 *h, const char *title) {
  (void)h;
  KTop *t = d;
  g_free(t->title);
  t->title = g_strdup(title);
}

static void h_app_id(void *d, struct zwlr_foreign_toplevel_handle_v1 *h, const char *app_id) {
  (void)h;
  KTop *t = d;
  g_free(t->app_id);
  t->app_id = g_strdup(app_id);
}

static void h_output_enter(void *d, struct zwlr_foreign_toplevel_handle_v1 *h, struct wl_output *o) {
  (void)d; (void)h; (void)o;
}
static void h_output_leave(void *d, struct zwlr_foreign_toplevel_handle_v1 *h, struct wl_output *o) {
  (void)d; (void)h; (void)o;
}

static void h_state(void *d, struct zwlr_foreign_toplevel_handle_v1 *h, struct wl_array *state) {
  (void)h;
  KTop *t = d;
  t->activated = t->minimized = t->maximized = t->fullscreen = FALSE;
  uint32_t *s;
  wl_array_for_each(s, state) {
    if (*s == ZWLR_FOREIGN_TOPLEVEL_HANDLE_V1_STATE_ACTIVATED) t->activated = TRUE;
    if (*s == ZWLR_FOREIGN_TOPLEVEL_HANDLE_V1_STATE_MINIMIZED) t->minimized = TRUE;
    if (*s == ZWLR_FOREIGN_TOPLEVEL_HANDLE_V1_STATE_MAXIMIZED) t->maximized = TRUE;
    if (*s == ZWLR_FOREIGN_TOPLEVEL_HANDLE_V1_STATE_FULLSCREEN) t->fullscreen = TRUE;
  }
}

static void h_done(void *d, struct zwlr_foreign_toplevel_handle_v1 *h) {
  (void)h;
  KTop *t = d;
  if (!t->ready) g_message("window: app_id=%s title=%s", t->app_id ? t->app_id : "", t->title ? t->title : "");
  if (t->maximized != t->was_maximized || !t->ready)
    g_message("window: \"%s\" %s", t->title ? t->title : "", t->maximized ? "maximized" : "not maximized");
  t->was_maximized = t->maximized;
  /* A window the student clicked (or that just opened) closes the panels; title changes of the window that was
   * already active do not. */
  if (t->activated && (!t->was_activated || !t->ready)) shell_close_panels();
  t->was_activated = t->activated;
  t->ready = TRUE;
  shell_changed();
}

static void h_closed(void *d, struct zwlr_foreign_toplevel_handle_v1 *h) {
  KTop *t = d;
  g_ptr_array_remove(tops, t);
  zwlr_foreign_toplevel_handle_v1_destroy(h);
  top_free(t);
  shell_changed();
}

static void h_parent(void *d, struct zwlr_foreign_toplevel_handle_v1 *h, struct zwlr_foreign_toplevel_handle_v1 *p) {
  (void)d; (void)h; (void)p;
}

static const struct zwlr_foreign_toplevel_handle_v1_listener handle_listener = {
  .title = h_title, .app_id = h_app_id, .output_enter = h_output_enter, .output_leave = h_output_leave,
  .state = h_state, .done = h_done, .closed = h_closed, .parent = h_parent,
};

static void m_toplevel(void *d, struct zwlr_foreign_toplevel_manager_v1 *m, struct zwlr_foreign_toplevel_handle_v1 *h) {
  (void)d; (void)m;
  KTop *t = g_new0(KTop, 1);
  t->handle = h;
  g_ptr_array_add(tops, t);
  zwlr_foreign_toplevel_handle_v1_add_listener(h, &handle_listener, t);
}

static void m_finished(void *d, struct zwlr_foreign_toplevel_manager_v1 *m) {
  (void)d; (void)m;
  manager = NULL;
}

static const struct zwlr_foreign_toplevel_manager_v1_listener manager_listener = {
  .toplevel = m_toplevel, .finished = m_finished,
};

static void reg_global(void *d, struct wl_registry *r, uint32_t name, const char *iface, uint32_t version) {
  (void)d;
  if (!strcmp(iface, zwlr_foreign_toplevel_manager_v1_interface.name) && !manager) {
    manager = wl_registry_bind(r, name, &zwlr_foreign_toplevel_manager_v1_interface, MIN(version, 3));
    zwlr_foreign_toplevel_manager_v1_add_listener(manager, &manager_listener, NULL);
  }
}
static void reg_remove(void *d, struct wl_registry *r, uint32_t name) { (void)d; (void)r; (void)name; }
static const struct wl_registry_listener reg_listener = { .global = reg_global, .global_remove = reg_remove };

void toplevels_init(void) {
  tops = g_ptr_array_new();
  GdkDisplay *gd = gdk_display_get_default();
  if (!GDK_IS_WAYLAND_DISPLAY(gd)) return;
  struct wl_display *wd = gdk_wayland_display_get_wl_display(gd);
  seat = gdk_wayland_seat_get_wl_seat(gdk_display_get_default_seat(gd));
  struct wl_registry *reg = wl_display_get_registry(wd);
  wl_registry_add_listener(reg, &reg_listener, NULL);
  wl_display_roundtrip(wd);
  if (!manager) g_warning("the compositor has no wlr-foreign-toplevel-management: the taskbar shows no windows");
}

void toplevel_activate(KTop *t) {
  if (t->minimized) zwlr_foreign_toplevel_handle_v1_unset_minimized(t->handle);
  if (seat) zwlr_foreign_toplevel_handle_v1_activate(t->handle, seat);
}

void toplevel_minimize(KTop *t) { zwlr_foreign_toplevel_handle_v1_set_minimized(t->handle); }

void toplevel_close(KTop *t) { zwlr_foreign_toplevel_handle_v1_close(t->handle); }
