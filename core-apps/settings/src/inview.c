/* The focused text field stays in view when the on-screen keyboard opens (osk/). The keyboard has an exclusive zone,
 * so labwc makes a maximized window shorter; on a 1024x600 screen that leaves about 220 px. GTK scrolls a field into
 * view when focus moves to it, not when the window is resized, so a field low on a page (or in a dialog) would end
 * up behind the keyboard. Once the size has settled (150 ms without a change), the focused field is scrolled the
 * least distance that shows it whole, 12 px clear of the edges, in its nearest GtkScrolledWindow: a page, or the
 * scrolling part of an AdwAlertDialog. The same pattern as desktop/shell/panel.c and osk/tests/gtk-field.py.
 * Each placement is logged ("settings: focus at ..."), which core-apps.yml reads at 1024x600. */
#include "ks.h"

static GtkWindow *win;
static int stable;        /* the window height the field was last placed for */
static guint settle_id;
static GWeakRef last;     /* the last text field that had focus */

static GtkWidget *field_of(GtkWidget *f) {
  /* a field's text is a child of the entry: place the entry itself */
  for (GtkWidget *w = f; w; w = gtk_widget_get_parent(w))
    if (GTK_IS_EDITABLE(w) && !GTK_IS_TEXT(w)) return w;
  return NULL;
}

static GtkWidget *scroller_of(GtkWidget *f) {
  for (GtkWidget *w = gtk_widget_get_parent(f); w; w = gtk_widget_get_parent(w))
    if (GTK_IS_SCROLLED_WINDOW(w)) return w;
  return NULL;
}

/* How much of the scrolled window is on screen: its height, cut by the window's bottom edge. */
static double view_of(GtkWidget *sw) {
  double h = gtk_widget_get_height(sw);
  graphene_point_t o = GRAPHENE_POINT_INIT(0, 0), at;
  if (gtk_widget_compute_point(sw, GTK_WIDGET(win), &o, &at))
    h = MIN(h, gtk_widget_get_height(GTK_WIDGET(win)) - at.y);
  return h;
}

static GtkWidget *focused(void) {
  GtkWidget *f = gtk_root_get_focus(GTK_ROOT(win));
  return f ? field_of(f) : NULL;
}

static gboolean report(gpointer d) {
  (void)d;
  GtkWidget *f = focused(), *sw = f ? scroller_of(f) : NULL;
  graphene_rect_t r, rw;
  if (f && sw && gtk_widget_compute_bounds(f, sw, &r) && gtk_widget_compute_bounds(f, GTK_WIDGET(win), &rw))
    g_message("settings: focus at %.0f-%.0f of %.0f px in its scroll, %.0f-%.0f of the %d px window", r.origin.y,
              r.origin.y + r.size.height, view_of(sw), rw.origin.y, rw.origin.y + rw.size.height,
              gtk_widget_get_height(GTK_WIDGET(win)));
  else g_message("settings: no text field to place (%s)", f ? "not in a scroll" : "no focus");
  return G_SOURCE_REMOVE;
}

static void bring(void) {
  GtkWidget *f = focused();
  if (!f) {   /* a dialog that changed shape with the window can drop the focus: give it back */
    GtkWidget *l = g_weak_ref_get(&last);
    if (l && gtk_widget_get_mapped(l) && gtk_widget_get_root(l) == GTK_ROOT(win)) {
      gtk_widget_grab_focus(l);
      f = focused();
    }
    if (l) g_object_unref(l);
  }
  GtkWidget *sw = f ? scroller_of(f) : NULL;
  graphene_rect_t r;
  if (sw && gtk_widget_compute_bounds(f, sw, &r)) {
    GtkAdjustment *a = gtk_scrolled_window_get_vadjustment(GTK_SCROLLED_WINDOW(sw));
    double top = r.origin.y, bottom = top + r.size.height, view = view_of(sw);
    if (bottom + 12 > view) gtk_adjustment_set_value(a, gtk_adjustment_get_value(a) + bottom + 12 - view);
    else if (top < 12) gtk_adjustment_set_value(a, MAX(0, gtk_adjustment_get_value(a) - (12 - top)));
  }
  g_timeout_add(150, report, NULL);   /* where it is once the scroll is laid out */
}

static gboolean settled(gpointer d) {
  (void)d;
  settle_id = 0;
  int h = gtk_widget_get_height(GTK_WIDGET(win));
  if (stable > 0 && h < stable) bring();
  stable = h;
  return G_SOURCE_REMOVE;
}

static void resized(GdkSurface *s, GParamSpec *ps, gpointer d) {
  (void)s; (void)ps; (void)d;
  if (settle_id) g_source_remove(settle_id);
  settle_id = g_timeout_add(150, settled, NULL);
}

static void focus_moved(GtkWindow *w, GParamSpec *ps, gpointer d) {
  (void)ps; (void)d;
  GtkWidget *f = gtk_root_get_focus(GTK_ROOT(w));
  if (f && field_of(f)) g_weak_ref_set(&last, field_of(f));
}

static void realized(GtkWidget *w, gpointer d) {
  (void)d;
  g_signal_connect(gtk_native_get_surface(GTK_NATIVE(w)), "notify::height", G_CALLBACK(resized), NULL);
}

void ks_keep_field_in_view(GtkWindow *w) {
  win = w;
  g_weak_ref_init(&last, NULL);
  g_signal_connect(w, "realize", G_CALLBACK(realized), NULL);
  g_signal_connect(w, "notify::focus-widget", G_CALLBACK(focus_moved), NULL);
}

/* ---- focus on request: the app action "focus" (main.c), for the shell and for CI ---- */
static GtkWidget *find_named(GtkWidget *w, const char *name) {
  if (gtk_widget_get_mapped(w) && !g_strcmp0(gtk_widget_get_name(w), name)) return w;
  for (GtkWidget *c = gtk_widget_get_first_child(w); c; c = gtk_widget_get_next_sibling(c)) {
    GtkWidget *x = find_named(c, name);
    if (x) return x;
  }
  return NULL;
}

typedef struct { char *name; int tries; } Want;

static gboolean try_focus(gpointer d) {
  Want *n = d;
  GtkWidget *w = win ? find_named(GTK_WIDGET(win), n->name) : NULL;
  if (w) gtk_widget_grab_focus(w);
  else if (++n->tries < 20) return G_SOURCE_CONTINUE;   /* pages build after policyd answers: up to 5 s */
  else g_message("settings: no field named %s", n->name);
  g_free(n->name);
  g_free(n);
  return G_SOURCE_REMOVE;
}

void ks_focus_named(const char *name) {
  Want *n = g_new0(Want, 1);
  n->name = g_strdup(name);
  if (try_focus(n) == G_SOURCE_CONTINUE) g_timeout_add(250, try_focus, n);
}

GtkWidget *ks_first_field(GtkWidget *w) {
  if (!w) return NULL;
  if (GTK_IS_EDITABLE(w) && !GTK_IS_TEXT(w)) return w;
  for (GtkWidget *c = gtk_widget_get_first_child(w); c; c = gtk_widget_get_next_sibling(c)) {
    GtkWidget *x = ks_first_field(c);
    if (x) return x;
  }
  return NULL;
}
