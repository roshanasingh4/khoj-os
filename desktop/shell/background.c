/* The wallpaper: the identity's "Sahyadri" scene (wallpaper-<theme>.svg), rendered once per output size and
 * theme into a texture on a background layer surface. Never redrawn per frame, so it costs nothing on old PCs.
 * A click on the desktop closes any open flyout. */
#include "shell.h"
#include <gtk4-layer-shell.h>

static GtkWindow *win;
static GtkWidget *pic;
static GdkTexture *tex;
static int tex_w, tex_h;
static gboolean tex_dark;

GdkPaintable *wallpaper_paintable(void) { return tex ? GDK_PAINTABLE(tex) : NULL; }

/* The lock screen's scene: the same, with the compass rings and ticks kept faint (lock-<theme>.svg); the desktop's
 * has none. Rendered at the desktop's size when the lock screen first needs it. */
static GdkTexture *lock_tex;
static int lock_w, lock_h;
static gboolean lock_dark;
GdkPaintable *lock_wallpaper_paintable(void) {
  if (!tex) return NULL;
  if (!lock_tex || lock_w != tex_w || lock_h != tex_h || lock_dark != shell_dark()) {
    g_autofree char *file = g_strdup_printf("lock-%s.svg", shell_dark() ? "dark" : "light");
    g_autofree char *path = g_build_filename(shell_data_dir(), file, NULL);
    GdkTexture *t = svg_texture(path, tex_w, tex_h);
    if (!t) return GDK_PAINTABLE(tex);
    g_clear_object(&lock_tex);
    lock_tex = t;
    lock_w = tex_w;
    lock_h = tex_h;
    lock_dark = shell_dark();
  }
  return GDK_PAINTABLE(lock_tex);
}

static void render_for(int w, int h) {
  if (w <= 0 || h <= 0) return;
  int scale = gtk_widget_get_scale_factor(GTK_WIDGET(win));
  if (tex && tex_w == w * scale && tex_h == h * scale && tex_dark == shell_dark()) return;
  g_autofree char *file = g_strdup_printf("wallpaper-%s.svg", shell_dark() ? "dark" : "light");
  g_autofree char *path = g_build_filename(shell_data_dir(), file, NULL);
  GdkTexture *t = svg_texture(path, w * scale, h * scale);
  if (!t) return;
  g_clear_object(&tex);
  tex = t;
  tex_w = w * scale;
  tex_h = h * scale;
  tex_dark = shell_dark();
  gtk_picture_set_paintable(GTK_PICTURE(pic), GDK_PAINTABLE(tex));
  lock_update();
}

static void on_resize(GtkDrawingArea *a, int w, int h, gpointer d) {
  (void)a; (void)d;
  render_for(w, h);
}

static gboolean first_render(gpointer d) {
  (void)d;
  render_for(gtk_widget_get_width(pic), gtk_widget_get_height(pic));
  return G_SOURCE_REMOVE;
}

void background_reload(void) {
  if (pic) render_for(gtk_widget_get_width(pic), gtk_widget_get_height(pic));
}

static void pressed(GtkGestureClick *g, int n, double x, double y, gpointer d) {
  (void)g; (void)n; (void)x; (void)y; (void)d;
  shell_close_panels();
}

void background_init(void) {
  win = layer_window("khoj-wallpaper", GTK_LAYER_SHELL_LAYER_BACKGROUND, FALSE);
  for (int e = 0; e < GTK_LAYER_SHELL_EDGE_ENTRY_NUMBER; e++) gtk_layer_set_anchor(win, e, TRUE);
  gtk_layer_set_exclusive_zone(win, -1);
  gtk_widget_add_css_class(GTK_WIDGET(win), "khoj-wallpaper");
  pic = gtk_picture_new();
  gtk_picture_set_content_fit(GTK_PICTURE(pic), GTK_CONTENT_FIT_COVER);
  gtk_widget_set_hexpand(pic, TRUE);
  gtk_widget_set_vexpand(pic, TRUE);
  /* An empty drawing area on top, only to hear about the surface's size. */
  GtkWidget *ov = gtk_overlay_new();
  gtk_overlay_set_child(GTK_OVERLAY(ov), pic);
  GtkWidget *sizer = gtk_drawing_area_new();
  gtk_widget_set_hexpand(sizer, TRUE);
  gtk_widget_set_vexpand(sizer, TRUE);
  g_signal_connect(sizer, "resize", G_CALLBACK(on_resize), NULL);
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), sizer);
  gtk_window_set_child(win, ov);
  GtkGesture *g = gtk_gesture_click_new();
  g_signal_connect(g, "pressed", G_CALLBACK(pressed), NULL);
  gtk_widget_add_controller(ov, GTK_EVENT_CONTROLLER(g));
  gtk_window_present(win);
  g_timeout_add(50, first_render, NULL);
}
