/* KIcon: one of the Khoj OS icons (icons/<name>.svg, from web/www/shared/icons.svg), drawn in the widget's CSS
 * colour at the output's scale. The SVGs use currentColor; it is replaced with the colour before parsing, so the
 * same file works on the dark taskbar and on light panels. */
#include "shell.h"
#include <librsvg/rsvg.h>
#include <string.h>

struct _KIcon {
  GtkWidget parent;
  char *name;
  int size;
  GdkTexture *tex;
  char *tex_key;
};
G_DEFINE_FINAL_TYPE(KIcon, k_icon, GTK_TYPE_WIDGET)

static GHashTable *svg_cache; /* name -> char* SVG source */

static const char *svg_source(const char *name) {
  if (!svg_cache) svg_cache = g_hash_table_new_full(g_str_hash, g_str_equal, g_free, g_free);
  char *src = g_hash_table_lookup(svg_cache, name);
  if (src) return src;
  if (name[0] == '/') {   /* an app's own SVG icon (a Flatpak export), by its path */
    if (!g_file_get_contents(name, &src, NULL, NULL)) src = g_strdup("");
    g_hash_table_insert(svg_cache, g_strdup(name), src);
    return src;
  }
  g_autofree char *file = g_strdup_printf("%s.svg", name);
  g_autofree char *path = g_build_filename(shell_data_dir(), "icons", file, NULL);
  g_autofree char *extra = g_build_filename(shell_extra_dir(), "icons", file, NULL);
  if (!g_file_get_contents(path, &src, NULL, NULL) && !g_file_get_contents(extra, &src, NULL, NULL)) {
    g_warning("icon %s missing", path);
    src = g_strdup("");
  }
  g_hash_table_insert(svg_cache, g_strdup(name), src);
  return src;
}

static GdkTexture *render(const char *name, int px, const GdkRGBA *c) {
  if (name[0] == '/' && g_str_has_suffix(name, ".png")) {   /* an app's own PNG icon, scaled to the tile */
    GdkPixbuf *pb = gdk_pixbuf_new_from_file_at_size(name, px, px, NULL);
    if (!pb) return NULL;
    G_GNUC_BEGIN_IGNORE_DEPRECATIONS
    GdkTexture *t = gdk_texture_new_for_pixbuf(pb);
    G_GNUC_END_IGNORE_DEPRECATIONS
    g_object_unref(pb);
    return t;
  }
  const char *src = svg_source(name);
  if (!*src) return NULL;
  char hex[16];
  g_snprintf(hex, sizeof hex, "#%02x%02x%02x", (int)(c->red * 255 + .5), (int)(c->green * 255 + .5),
             (int)(c->blue * 255 + .5));
  GString *s = g_string_new(src);
  g_string_replace(s, "currentColor", hex, 0);
  GError *err = NULL;
  RsvgHandle *h = rsvg_handle_new_from_data((const guint8 *)s->str, s->len, &err);
  g_string_free(s, TRUE);
  if (!h) {
    g_warning("icon %s: %s", name, err->message);
    g_error_free(err);
    return NULL;
  }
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
  int stride = cairo_image_surface_get_stride(surf);
  GBytes *b = g_bytes_new(cairo_image_surface_get_data(surf), (gsize)stride * px);
  cairo_surface_destroy(surf);
  GdkTexture *t = gdk_memory_texture_new(px, px, GDK_MEMORY_DEFAULT, b, stride);
  g_bytes_unref(b);
  return t;
}

static void k_icon_snapshot(GtkWidget *w, GtkSnapshot *snap) {
  KIcon *self = K_ICON(w);
  if (!self->name) return;
  GdkRGBA c;
  gtk_widget_get_color(w, &c);
  int scale = gtk_widget_get_scale_factor(w);
  int px = self->size * scale;
  g_autofree char *key = g_strdup_printf("%s/%d/%.3f/%.3f/%.3f/%.3f", self->name, px, c.red, c.green, c.blue, c.alpha);
  if (!self->tex || g_strcmp0(key, self->tex_key)) {
    g_clear_object(&self->tex);
    g_free(self->tex_key);
    self->tex = render(self->name, px, &c);
    self->tex_key = g_strdup(key);
  }
  if (!self->tex) return;
  int W = gtk_widget_get_width(w), H = gtk_widget_get_height(w);
  graphene_rect_t r = GRAPHENE_RECT_INIT((W - self->size) / 2.0f, (H - self->size) / 2.0f, self->size, self->size);
  gtk_snapshot_append_texture(snap, self->tex, &r);
}

static void k_icon_measure(GtkWidget *w, GtkOrientation o, int for_size, int *min, int *nat, int *mb, int *nb) {
  (void)o; (void)for_size;
  *min = *nat = K_ICON(w)->size;
  *mb = *nb = -1;
}

static void k_icon_finalize(GObject *o) {
  KIcon *self = K_ICON(o);
  g_free(self->name);
  g_free(self->tex_key);
  g_clear_object(&self->tex);
  G_OBJECT_CLASS(k_icon_parent_class)->finalize(o);
}

static void k_icon_class_init(KIconClass *k) {
  GTK_WIDGET_CLASS(k)->snapshot = k_icon_snapshot;
  GTK_WIDGET_CLASS(k)->measure = k_icon_measure;
  G_OBJECT_CLASS(k)->finalize = k_icon_finalize;
  gtk_widget_class_set_css_name(GTK_WIDGET_CLASS(k), "kicon");
}

static void k_icon_init(KIcon *self) { self->size = 24; }

GtkWidget *k_icon_new(const char *name, int size) {
  KIcon *i = g_object_new(K_TYPE_ICON, NULL);
  i->name = g_strdup(name);
  i->size = size;
  return GTK_WIDGET(i);
}

void k_icon_set_name(KIcon *i, const char *name) {
  if (!g_strcmp0(i->name, name)) return;
  g_free(i->name);
  i->name = g_strdup(name);
  gtk_widget_queue_draw(GTK_WIDGET(i));
}

/* ---- KRing ---- */
struct _KRing {
  GtkWidget parent;
  int size, stroke;
  double frac;
};
G_DEFINE_FINAL_TYPE(KRing, k_ring, GTK_TYPE_WIDGET)

static void k_ring_snapshot(GtkWidget *w, GtkSnapshot *snap) {
  KRing *r = K_RING(w);
  GdkRGBA fg, needle;
  gtk_widget_get_color(w, &fg);
  if (!shell_color("needle", &needle)) needle = fg;
  graphene_rect_t b = GRAPHENE_RECT_INIT(0, 0, r->size, r->size);
  cairo_t *cr = gtk_snapshot_append_cairo(snap, &b);
  double c = r->size / 2.0, rad = (r->size - r->stroke) / 2.0;
  cairo_set_line_width(cr, r->stroke);
  cairo_set_source_rgba(cr, fg.red, fg.green, fg.blue, 0.18);
  cairo_arc(cr, c, c, rad, 0, 2 * G_PI);
  cairo_stroke(cr);
  if (r->frac > 0) {
    cairo_set_line_cap(cr, CAIRO_LINE_CAP_ROUND);
    gdk_cairo_set_source_rgba(cr, &needle);
    cairo_arc(cr, c, c, rad, -G_PI / 2, -G_PI / 2 + 2 * G_PI * MIN(r->frac, 1.0));
    cairo_stroke(cr);
  }
  cairo_destroy(cr);
}

static void k_ring_measure(GtkWidget *w, GtkOrientation o, int for_size, int *min, int *nat, int *mb, int *nb) {
  (void)o; (void)for_size;
  *min = *nat = K_RING(w)->size;
  *mb = *nb = -1;
}

static void k_ring_class_init(KRingClass *k) {
  GTK_WIDGET_CLASS(k)->snapshot = k_ring_snapshot;
  GTK_WIDGET_CLASS(k)->measure = k_ring_measure;
  gtk_widget_class_set_css_name(GTK_WIDGET_CLASS(k), "kring");
}
static void k_ring_init(KRing *r) { r->size = 26; r->stroke = 3; }

GtkWidget *k_ring_new(int size, int stroke) {
  KRing *r = g_object_new(K_TYPE_RING, NULL);
  r->size = size;
  r->stroke = stroke;
  gtk_widget_set_valign(GTK_WIDGET(r), GTK_ALIGN_CENTER);
  return GTK_WIDGET(r);
}

void k_ring_set(KRing *r, double f) {
  if (f == r->frac) return;
  r->frac = f;
  gtk_widget_queue_draw(GTK_WIDGET(r));
}

/* A whole SVG (the wallpaper), rendered once to cover w x h, like CSS "xMidYMid slice". */
GdkTexture *svg_texture(const char *path, int w, int h) {
  GError *err = NULL;
  RsvgHandle *hd = rsvg_handle_new_from_file(path, &err);
  if (!hd) {
    g_warning("%s: %s", path, err->message);
    g_error_free(err);
    return NULL;
  }
  double sw = 0, sh = 0;
  if (!rsvg_handle_get_intrinsic_size_in_pixels(hd, &sw, &sh) || sw <= 0) {
    RsvgRectangle vb;
    gboolean has_vb = FALSE;
    rsvg_handle_get_intrinsic_dimensions(hd, NULL, NULL, NULL, NULL, &has_vb, &vb);
    sw = has_vb ? vb.width : w;
    sh = has_vb ? vb.height : h;
  }
  double s = MAX(w / sw, h / sh);
  cairo_surface_t *surf = cairo_image_surface_create(CAIRO_FORMAT_ARGB32, w, h);
  cairo_t *cr = cairo_create(surf);
  RsvgRectangle vp = { (w - sw * s) / 2, (h - sh * s) / 2, sw * s, sh * s };
  rsvg_handle_render_document(hd, cr, &vp, NULL);
  cairo_destroy(cr);
  g_object_unref(hd);
  cairo_surface_flush(surf);
  int stride = cairo_image_surface_get_stride(surf);
  GBytes *b = g_bytes_new(cairo_image_surface_get_data(surf), (gsize)stride * h);
  cairo_surface_destroy(surf);
  GdkTexture *t = gdk_memory_texture_new(w, h, GDK_MEMORY_DEFAULT, b, stride);
  g_bytes_unref(b);
  return t;
}
