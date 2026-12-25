/* Pressing keys without a click, for students with motor difficulties.
 *
 * Dwell ("Resting the pointer"): hold the pointer still on a key and it presses itself after the resting time; the
 * key fills from the bottom while it waits. Then the pointer has to leave the key before it can press it again, so a
 * shaky hand does not type a letter twice (Delete keeps deleting while the pointer rests on it).
 *
 * Switch scanning: the keyboard highlights its rows in turn, then the keys of the chosen row.
 *   One switch: the highlight moves by itself (Highlight speed); the switch chooses. After two rounds of a row
 *               without a choice, it goes back to the rows.
 *   Two switches: the first moves the highlight, the second chooses.
 * A switch is a click or tap anywhere on the keyboard, or a key from the "switch_keys" setting (space and Enter by
 * default: switch boxes send those), which Fcitx5's khojosk module takes from the field while scanning is on, or
 * "khoj-osk --cmd select|next".
 */
#include "osk.h"
#include <math.h>
#include <string.h>

/* ---------------------------------------------------------------- dwell */
static GtkWidget *target, *used;   /* the key being rested on; the key just pressed (must be left first) */
static gint64 start_us;
static guint tick_id;

static double progress(void) {
  if (!target) return 0;
  double p = (double)(g_get_monotonic_time() - start_us) / (settings()->dwell_ms * 1000.0);
  return CLAMP(p, 0, 1);
}

static void fill_draw(GtkDrawingArea *a, cairo_t *cr, int w, int h, gpointer btn) {
  (void)a;
  if (btn != target) return;
  double p = progress();
  GdkRGBA c;
  gtk_widget_get_color(GTK_WIDGET(a), &c);
  double r = 6, top = h * (1 - p);
  /* rising fill, clipped to the key's rounded shape */
  cairo_new_sub_path(cr);
  cairo_arc(cr, w - r, r, r, -M_PI / 2, 0);
  cairo_arc(cr, w - r, h - r, r, 0, M_PI / 2);
  cairo_arc(cr, r, h - r, r, M_PI / 2, M_PI);
  cairo_arc(cr, r, r, r, M_PI, 3 * M_PI / 2);
  cairo_close_path(cr);
  cairo_clip(cr);
  cairo_set_source_rgba(cr, c.red, c.green, c.blue, 0.26);
  cairo_rectangle(cr, 0, top, w, h - top);
  cairo_fill(cr);
  cairo_set_source_rgba(cr, c.red, c.green, c.blue, 0.9);
  cairo_rectangle(cr, 0, MAX(0, top - 1.5), w, 3);
  cairo_fill(cr);
}

static GtkWidget *fill_of(GtkWidget *btn) { return g_object_get_data(G_OBJECT(btn), "osk-fill"); }

static void stop(void) {
  if (tick_id) { g_source_remove(tick_id); tick_id = 0; }
  GtkWidget *t = target;
  g_clear_weak_pointer(&target);
  if (t && fill_of(t)) gtk_widget_queue_draw(fill_of(t));
}

static gboolean tick(gpointer d) {
  (void)d;
  if (!target || !gtk_widget_get_mapped(target)) { stop(); return G_SOURCE_REMOVE; }
  if (fill_of(target)) gtk_widget_queue_draw(fill_of(target));
  if (progress() >= 1) {
    GtkWidget *b = target;
    gboolean repeat = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(b), "osk-repeat"));
    if (repeat) start_us = g_get_monotonic_time();
    else { g_set_weak_pointer(&used, b); stop(); }
    press_flash(b);
    g_signal_emit_by_name(b, "clicked");
    return repeat ? G_SOURCE_CONTINUE : G_SOURCE_REMOVE;
  }
  return G_SOURCE_CONTINUE;
}

static void begin(GtkWidget *btn) {
  stop();
  if (!gtk_widget_is_sensitive(btn)) return;
  g_set_weak_pointer(&target, btn);   /* weak: a rebuild may drop the key */
  start_us = g_get_monotonic_time();
  tick_id = g_timeout_add(33, tick, NULL);
}

static void on_enter(GtkEventControllerMotion *m, double x, double y, gpointer btn) {
  (void)m; (void)x; (void)y;
  if (strcmp(settings()->mode, "dwell") || btn == used) return;
  begin(btn);
}

static void on_leave(GtkEventControllerMotion *m, gpointer btn) {
  (void)m;
  if (used == btn) g_clear_weak_pointer(&used);
  if (target == btn) stop();
}

static void on_destroy(GtkWidget *btn, gpointer d) {
  (void)d;
  if (target == btn) stop();
  if (used == btn) g_clear_weak_pointer(&used);
}

void access_attach(GtkWidget *btn) {
  GtkWidget *child = gtk_button_get_child(GTK_BUTTON(btn));
  GtkWidget *ov;
  if (child && GTK_IS_OVERLAY(child)) {
    ov = child;
  } else {
    ov = gtk_overlay_new();
    if (child) {
      g_object_ref(child);
      gtk_button_set_child(GTK_BUTTON(btn), NULL);
      gtk_overlay_set_child(GTK_OVERLAY(ov), child);
      g_object_unref(child);
    }
    gtk_button_set_child(GTK_BUTTON(btn), ov);
  }
  GtkWidget *fill = gtk_drawing_area_new();
  gtk_widget_add_css_class(fill, "dwell-fill");
  gtk_widget_set_can_target(fill, FALSE);
  gtk_drawing_area_set_draw_func(GTK_DRAWING_AREA(fill), fill_draw, btn, NULL);
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), fill);
  g_object_set_data(G_OBJECT(btn), "osk-fill", fill);
  g_object_set_data(G_OBJECT(btn), "osk-btn", GINT_TO_POINTER(1));
  gtk_widget_set_focus_on_click(btn, FALSE);
  gtk_widget_set_focusable(btn, FALSE);
  GtkEventController *m = gtk_event_controller_motion_new();
  g_signal_connect(m, "enter", G_CALLBACK(on_enter), btn);
  g_signal_connect(m, "leave", G_CALLBACK(on_leave), btn);
  gtk_widget_add_controller(btn, m);
  g_signal_connect(btn, "destroy", G_CALLBACK(on_destroy), NULL);
}

/* ---------------------------------------------------------------- scanning */
static GPtrArray *groups;
static int level;       /* 0: rows, 1: keys of a row */
static int gi, ki, rounds;
static guint scan_id;

static void collect_buttons(GtkWidget *w, GPtrArray *out) {
  for (GtkWidget *c = gtk_widget_get_first_child(w); c; c = gtk_widget_get_next_sibling(c)) {
    if (!gtk_widget_get_mapped(c)) continue;
    if (GTK_IS_BUTTON(c) && g_object_get_data(G_OBJECT(c), "osk-btn")) {
      if (gtk_widget_is_sensitive(c) && !gtk_widget_has_css_class(c, "blank")) g_ptr_array_add(out, g_object_ref(c));
      continue;
    }
    collect_buttons(c, out);
  }
}

static void collect_groups(GtkWidget *w, GPtrArray *out) {
  for (GtkWidget *c = gtk_widget_get_first_child(w); c; c = gtk_widget_get_next_sibling(c)) {
    if (!gtk_widget_get_mapped(c)) continue;
    if (g_object_get_data(G_OBJECT(c), "scan-row")) {
      /* The groups keep their buttons alive: a rebuild can drop the page while the marks are still on it. */
      GPtrArray *g = g_ptr_array_new_with_free_func(g_object_unref);
      collect_buttons(c, g);
      if (g->len) g_ptr_array_add(out, g); else g_ptr_array_unref(g);
      continue;
    }
    collect_groups(c, out);
  }
}

GPtrArray *access_groups(void) {
  GPtrArray *out = g_ptr_array_new_with_free_func((GDestroyNotify)g_ptr_array_unref);
  GtkWindow *w = kbd_window();
  if (w && gtk_window_get_child(w)) collect_groups(gtk_window_get_child(w), out);
  return out;
}

static void clear_marks(void) {
  for (guint i = 0; groups && i < groups->len; i++) {
    GPtrArray *g = groups->pdata[i];
    for (guint j = 0; j < g->len; j++) {
      gtk_widget_remove_css_class(g->pdata[j], "scan-group");
      gtk_widget_remove_css_class(g->pdata[j], "scan-on");
    }
  }
}

/* On a short screen Settings and the picker scroll: bring the highlighted row into view. */
static void into_view(GtkWidget *w) {
  GtkWidget *sw = gtk_widget_get_ancestor(w, GTK_TYPE_SCROLLED_WINDOW);
  if (!sw) return;
  graphene_rect_t r;
  GtkWidget *child = gtk_scrolled_window_get_child(GTK_SCROLLED_WINDOW(sw));
  if (!child || !gtk_widget_compute_bounds(w, child, &r)) return;
  GtkAdjustment *a = gtk_scrolled_window_get_vadjustment(GTK_SCROLLED_WINDOW(sw));
  double top = gtk_adjustment_get_value(a), page = gtk_adjustment_get_page_size(a);
  if (r.origin.y < top) gtk_adjustment_set_value(a, r.origin.y - 8);
  else if (r.origin.y + r.size.height > top + page) gtk_adjustment_set_value(a, r.origin.y + r.size.height - page + 8);
}

static void mark(void) {
  clear_marks();
  if (!groups || !groups->len) return;
  GPtrArray *g = groups->pdata[gi];
  if (level == 0) for (guint j = 0; j < g->len; j++) gtk_widget_add_css_class(g->pdata[j], "scan-group");
  else gtk_widget_add_css_class(g->pdata[ki], "scan-on");
  into_view(g->pdata[level == 0 ? 0 : ki]);
}

static gboolean scanning(void) { return !strcmp(settings()->mode, "scan") && kbd_visible(); }

static void step(void) {
  if (!groups || !groups->len) return;
  if (level == 0) {
    gi = (gi + 1) % (int)groups->len;
  } else {
    GPtrArray *g = groups->pdata[gi];
    if (++ki >= (int)g->len) {
      ki = 0;
      if (++rounds >= 2 && !strcmp(settings()->scan, "one")) level = 0;
    }
  }
  mark();
}

static gboolean scan_tick(gpointer d) {
  (void)d;
  if (!scanning()) { scan_id = 0; return G_SOURCE_REMOVE; }
  step();
  return G_SOURCE_CONTINUE;
}

static void restart_timer(void) {
  if (scan_id) { g_source_remove(scan_id); scan_id = 0; }
  if (scanning() && !strcmp(settings()->scan, "one"))
    scan_id = g_timeout_add((guint)MAX(400, settings()->scan_ms), scan_tick, NULL);
}

static void regroup(gboolean keep) {
  clear_marks();
  if (groups) g_ptr_array_unref(groups);
  groups = scanning() ? access_groups() : NULL;
  if (!keep || !groups || gi >= (int)groups->len) { level = 0; gi = 0; ki = 0; }
  if (groups && level == 1 && ki >= (int)((GPtrArray *)groups->pdata[gi])->len) { level = 0; ki = 0; }
  mark();
  restart_timer();
}

static gboolean regroup_idle(gpointer d) {
  regroup(GPOINTER_TO_INT(d));
  return G_SOURCE_REMOVE;
}

void access_page_changed(void) {
  /* After GTK has mapped the new widgets. */
  g_idle_add(regroup_idle, GINT_TO_POINTER(0));
}

void access_mode_changed(void) {
  stop();
  g_clear_weak_pointer(&used);
  regroup(FALSE);
  backend_grab_switches(scanning() ? settings()->switch_keys : NULL);
}

static void choose(void) {
  if (!groups || !groups->len) { regroup(FALSE); if (!groups || !groups->len) return; }
  GPtrArray *g = groups->pdata[gi];
  if (level == 0 && g->len > 1) {
    level = 1; ki = 0; rounds = 0;
    mark();
    restart_timer();
    return;
  }
  GtkWidget *b = g->pdata[level == 0 ? 0 : ki];
  press_flash(b);
  level = 0;
  g_signal_emit_by_name(b, "clicked");
  /* The press may have rebuilt the page (a new layout, settings): find the rows again, staying on this row. */
  g_idle_add(regroup_idle, GINT_TO_POINTER(1));
}

void access_switch(const char *what) {
  if (!scanning()) return;
  if (!groups) regroup(FALSE);
  gboolean two = !strcmp(settings()->scan, "two");
  gboolean next = !strcmp(what, "next");
  if (!next && strcmp(what, "select")) {
    /* A key name from Fcitx5: with two switches the first key in switch_keys moves, the second chooses. */
    g_auto(GStrv) keys = g_strsplit(settings()->switch_keys, ",", -1);
    next = two && keys[0] && !g_ascii_strcasecmp(g_strstrip(keys[0]), what);
  }
  if (next) { step(); restart_timer(); }
  else choose();
}
