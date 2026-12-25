/* Night light: a warm colour ramp (about 4000 K) on every screen through wlr-gamma-control, which labwc offers.
 * The ramp is set once, by the compositor's hardware gamma tables, so it costs nothing per frame. Screens whose
 * driver has no gamma tables (some virtual and headless outputs) say so, and the quick setting says "Not on this
 * screen". The choice is kept in ~/.config/khoj-shell/night-light. */
#define _GNU_SOURCE
#include "shell.h"
#include "wlr-gamma-control-unstable-v1-client-protocol.h"
#include <gdk/wayland/gdkwayland.h>
#include <glib/gstdio.h>
#include <string.h>
#include <sys/mman.h>
#include <unistd.h>

typedef struct {
  uint32_t name;
  struct wl_output *out;
  struct zwlr_gamma_control_v1 *gc;
  uint32_t size;
  gboolean failed;
} Out;

static struct zwlr_gamma_control_manager_v1 *mgr;
static GPtrArray *outs;
static gboolean on;

static char *state_file(void) { return g_build_filename(g_get_user_config_dir(), "khoj-shell", "night-light", NULL); }

static int ramp_fd(uint32_t size, gboolean warm) {
  size_t len = (size_t)size * 3 * sizeof(uint16_t);
  int fd = memfd_create("khoj-night-light", MFD_CLOEXEC);
  if (fd < 0) return -1;
  if (ftruncate(fd, (off_t)len) < 0) { close(fd); return -1; }
  uint16_t *r = mmap(NULL, len, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
  if (r == MAP_FAILED) { close(fd); return -1; }
  const double k[3] = { 1.0, warm ? 0.84 : 1.0, warm ? 0.66 : 1.0 };
  for (int c = 0; c < 3; c++)
    for (uint32_t i = 0; i < size; i++) {
      double v = size > 1 ? (double)i / (size - 1) : 1;
      r[(size_t)c * size + i] = (uint16_t)(65535.0 * v * k[c] + 0.5);
    }
  munmap(r, len);
  return fd;
}

static void apply(Out *o) {
  if (!o->gc || !o->size || o->failed) return;
  int fd = ramp_fd(o->size, on);
  if (fd < 0) return;
  zwlr_gamma_control_v1_set_gamma(o->gc, fd);
  close(fd);
}

static void gc_size(void *d, struct zwlr_gamma_control_v1 *gc, uint32_t size) {
  (void)gc;
  Out *o = d;
  o->size = size;
  if (on) apply(o);
  shell_changed();
}
static void gc_failed(void *d, struct zwlr_gamma_control_v1 *gc) {
  Out *o = d;
  o->failed = TRUE;
  zwlr_gamma_control_v1_destroy(gc);
  o->gc = NULL;
  shell_changed();
}
static const struct zwlr_gamma_control_v1_listener gc_listener = { .gamma_size = gc_size, .failed = gc_failed };

static void control(Out *o) {
  if (!mgr || o->gc || o->failed) return;
  o->gc = zwlr_gamma_control_manager_v1_get_gamma_control(mgr, o->out);
  zwlr_gamma_control_v1_add_listener(o->gc, &gc_listener, o);
}

static void out_free(gpointer p) {
  Out *o = p;
  if (o->gc) zwlr_gamma_control_v1_destroy(o->gc);
  wl_output_release(o->out);
  g_free(o);
}

static void reg_global(void *d, struct wl_registry *r, uint32_t name, const char *iface, uint32_t version) {
  (void)d;
  if (!strcmp(iface, zwlr_gamma_control_manager_v1_interface.name) && !mgr) {
    mgr = wl_registry_bind(r, name, &zwlr_gamma_control_manager_v1_interface, 1);
    for (guint i = 0; i < outs->len; i++) control(outs->pdata[i]);
  } else if (!strcmp(iface, wl_output_interface.name) && version >= 3) {
    Out *o = g_new0(Out, 1);
    o->name = name;
    o->out = wl_registry_bind(r, name, &wl_output_interface, 3);
    g_ptr_array_add(outs, o);
    control(o);
  }
}
static void reg_remove(void *d, struct wl_registry *r, uint32_t name) {
  (void)d; (void)r;
  for (guint i = 0; i < outs->len; i++)
    if (((Out *)outs->pdata[i])->name == name) { g_ptr_array_remove_index(outs, i); shell_changed(); return; }
}
static const struct wl_registry_listener reg_listener = { .global = reg_global, .global_remove = reg_remove };

void nightlight_init(void) {
  outs = g_ptr_array_new_with_free_func(out_free);
  g_autofree char *f = state_file();
  on = g_file_test(f, G_FILE_TEST_EXISTS);
  GdkDisplay *gd = gdk_display_get_default();
  if (!GDK_IS_WAYLAND_DISPLAY(gd)) return;
  struct wl_registry *reg = wl_display_get_registry(gdk_wayland_display_get_wl_display(gd));
  wl_registry_add_listener(reg, &reg_listener, NULL);
}

gboolean nightlight_available(void) {
  for (guint i = 0; outs && i < outs->len; i++) {
    Out *o = outs->pdata[i];
    if (o->gc && o->size && !o->failed) return TRUE;
  }
  return FALSE;
}

gboolean nightlight_on(void) { return on; }

void nightlight_set(gboolean v) {
  on = v;
  g_autofree char *f = state_file();
  if (on) {
    g_autofree char *dir = g_path_get_dirname(f);
    g_mkdir_with_parents(dir, 0700);
    g_file_set_contents(f, "on\n", -1, NULL);
  } else {
    g_unlink(f);
  }
  for (guint i = 0; outs && i < outs->len; i++) apply(outs->pdata[i]);
  shell_changed();
}
