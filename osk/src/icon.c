/* Icons: <data>/icons/<name>.svg (24 px grid, 1.6 px strokes in currentColor, like the identity's icons in
 * design/desktop/2-abhrak/os.js), drawn in the widget's CSS colour at the output's scale. */
#include "osk.h"
#include <librsvg/rsvg.h>
#include <string.h>

#define OSK_TYPE_ICON (osk_icon_get_type())
G_DECLARE_FINAL_TYPE(OskIcon, osk_icon, OSK, ICON, GtkWidget)

struct _OskIcon {
  GtkWidget parent;
  char *name;
  int size;
  GdkTexture *tex;
  char *tex_key;
};
G_DEFINE_FINAL_TYPE(OskIcon, osk_icon, GTK_TYPE_WIDGET)

static GHashTable *sources;

static const char *source(const char *name) {
  if (!sources) sources = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
  char *s = g_hash_table_lookup(sources, name);
  if (s) return s;
  g_autofree char *file = g_strdup_printf("%s.svg", name);
  g_autofree char *path = g_build_filename(osk_data_dir(), "icons", file, NULL);
  if (!g_file_get_contents(path, &s, NULL, NULL)) {
    g_warning("icon %s missing", path);
    s = g_strdup("");
  }
  g_hash_table_insert(sources, g_strdup(name), s);
  return s;
}

static GdkTexture *render(const char *name, int px, const GdkRGBA *c) {
  const char *src = source(name);
  if (!*src) return NULL;
  char hex[16];
  g_snprintf(hex, sizeof hex, "#%02x%02x%02x", (int)(c->red * 255 + .5), (int)(c->green * 255 + .5),
             (int)(c->blue * 255 + .5));
  GString *s = g_string_new(src);
  g_string_replace(s, "currentColor", hex, 0);
  RsvgHandle *h = rsvg_handle_new_from_data((const guint8 *)s->str, s->len, NULL);
  g_string_free(s, TRUE);
  if (!h) return NULL;
  cairo_surface_t *surf = cairo_image_surface_create(CAIRO_FORMAT_ARGB32, px, px);
  cairo_t *cr = cairo_create(surf);
  RsvgRectangle vp = { 0, 0, px, px };
  if (c->alpha < 1) cairo_push_group(cr);
  rsvg_handle_render_document(h, cr, &vp, NULL);
  if (c->alpha < 1) {
    cairo_pop_group_to_source(cr);
    cairo_paint_with_alpha(cr, c->alpha);
  }
  cairo_destroy(cr);
  g_object_unref(h);
  cairo_surface_flush(surf);
  GBytes *b = g_bytes_new(cairo_image_surface_get_data(surf),
                          (gsize)cairo_image_surface_get_stride(surf) * (gsize)px);
  GdkTexture *t = gdk_memory_texture_new(px, px, GDK_MEMORY_DEFAULT, b, (gsize)cairo_image_surface_get_stride(surf));
  g_bytes_unref(b);
  cairo_surface_destroy(surf);
  return t;
}

static void icon_snapshot(GtkWidget *w, GtkSnapshot *snap) {
  OskIcon *self = OSK_ICON(w);
  if (!self->name) return;
  GdkRGBA c;
  gtk_widget_get_color(w, &c);
  int scale = gtk_widget_get_scale_factor(w);
  int px = self->size * scale;
  g_autofree char *key = g_strdup_printf("%s/%d/%.3f/%.3f/%.3f/%.3f", self->name, px, c.red, c.green, c.blue, c.alpha);
  if (g_strcmp0(key, self->tex_key)) {
    g_clear_object(&self->tex);
    self->tex = render(self->name, px, &c);
    g_free(self->tex_key);
    self->tex_key = g_strdup(key);
  }
  if (!self->tex) return;
  float x = (gtk_widget_get_width(w) - self->size) / 2.0f, y = (gtk_widget_get_height(w) - self->size) / 2.0f;
  gtk_snapshot_append_texture(snap, self->tex, &GRAPHENE_RECT_INIT(x, y, self->size, self->size));
}

static void icon_measure(GtkWidget *w, GtkOrientation o, int for_size, int *min, int *nat, int *mb, int *nb) {
  (void)o; (void)for_size;
  *min = *nat = OSK_ICON(w)->size;
  *mb = *nb = -1;
}

static void icon_css_changed(GtkWidget *w, GtkCssStyleChange *change) {
  GTK_WIDGET_CLASS(osk_icon_parent_class)->css_changed(w, change);
  gtk_widget_queue_draw(w);
}

static void icon_finalize(GObject *o) {
  OskIcon *self = OSK_ICON(o);
  g_free(self->name);
  g_free(self->tex_key);
  g_clear_object(&self->tex);
  G_OBJECT_CLASS(osk_icon_parent_class)->finalize(o);
}

static void osk_icon_class_init(OskIconClass *k) {
  GTK_WIDGET_CLASS(k)->snapshot = icon_snapshot;
  GTK_WIDGET_CLASS(k)->measure = icon_measure;
  GTK_WIDGET_CLASS(k)->css_changed = icon_css_changed;
  G_OBJECT_CLASS(k)->finalize = icon_finalize;
}
static void osk_icon_init(OskIcon *self) { (void)self; }

GtkWidget *osk_icon_new(const char *name, int size) {
  OskIcon *i = g_object_new(OSK_TYPE_ICON, NULL);
  i->name = g_strdup(name);
  i->size = size;
  gtk_widget_set_can_target(GTK_WIDGET(i), FALSE);
  return GTK_WIDGET(i);
}

void osk_icon_set(GtkWidget *w, const char *name) {
  OskIcon *self = OSK_ICON(w);
  if (!g_strcmp0(self->name, name)) return;
  g_free(self->name);
  self->name = g_strdup(name);
  g_clear_pointer(&self->tex_key, g_free);
  gtk_widget_queue_draw(w);
}
