/* Panels (launcher, quick settings, power menu, toasts): an overlay layer surface over the work area with a card
 * in it. A click outside the card or Esc closes it. The card fades and slides in (theme: .k-card, .k-card.shown).
 * The work area shrinks when the on-screen keyboard (osk/) opens, by its exclusive zone: on 1024x600 that leaves
 * about 220 px, so the card scrolls, and once the size has settled the focused field is scrolled back into view
 * (GTK does that when focus moves, not on a resize; osk/tests/gtk-field.py is the pattern). */
#include "panel.h"
#include <gtk4-layer-shell.h>

struct Panel {
  GtkWindow *win;
  GtkWidget *card, *sw;
  gboolean kbd_exclusive, autoclose;
  double seen, stable;   /* the scroll page size now, and when the focus was last placed */
  int settle;            /* ticks since it last changed */
  guint follow_id;
  guint hide_id;
  void (*on_hide)(void);
};

static void pressed(GtkGestureClick *g, int n, double x, double y, gpointer d) {
  (void)n;
  Panel *p = d;
  GtkWidget *root = gtk_event_controller_get_widget(GTK_EVENT_CONTROLLER(g));
  GtkWidget *hit = gtk_widget_pick(root, x, y, GTK_PICK_DEFAULT);
  if (p->autoclose && (!hit || (hit != p->card && !gtk_widget_is_ancestor(hit, p->card)))) panel_show(p, FALSE);
}

static gboolean key(GtkEventControllerKey *k, guint keyval, guint code, GdkModifierType st, gpointer d) {
  (void)k; (void)code; (void)st;
  if (keyval == GDK_KEY_Escape) { panel_show(d, FALSE); return TRUE; }
  return FALSE;
}

static GtkWidget *focus_field(Panel *p) {
  GtkWidget *f = gtk_root_get_focus(GTK_ROOT(p->win));
  if (!f || !gtk_widget_is_ancestor(f, p->card)) return NULL;
  /* a field's text is a child of the entry: place the entry itself */
  for (GtkWidget *w = f; w && w != p->card; w = gtk_widget_get_parent(w))
    if (GTK_IS_EDITABLE(w) && !GTK_IS_TEXT(w)) return w;
  return f;
}

static gboolean report_focus(gpointer d) {
  Panel *p = d;
  GtkWidget *f = focus_field(p);
  graphene_rect_t r;
  if (f && gtk_widget_compute_bounds(f, p->sw, &r))
    g_message("panel: %s focus at %.0f-%.0f of %d px", gtk_layer_get_namespace(p->win), r.origin.y,
              r.origin.y + r.size.height, gtk_widget_get_height(p->sw));
  return G_SOURCE_REMOVE;
}

/* Scroll the least distance that shows the focused widget whole, 12 px clear of the edges. */
static void bring_focus(Panel *p) {
  GtkWidget *f = focus_field(p);
  if (!f) return;
  graphene_rect_t r;
  if (!gtk_widget_compute_bounds(f, p->sw, &r)) return;
  GtkAdjustment *a = gtk_scrolled_window_get_vadjustment(GTK_SCROLLED_WINDOW(p->sw));
  double top = r.origin.y, bottom = top + r.size.height, view = gtk_widget_get_height(p->sw);
  if (bottom + 12 > view) gtk_adjustment_set_value(a, gtk_adjustment_get_value(a) + bottom + 12 - view);
  else if (top < 12) gtk_adjustment_set_value(a, MAX(0, gtk_adjustment_get_value(a) - (12 - top)));
  g_timeout_add(150, report_focus, p);   /* where it is once the scroll is laid out */
}

static gboolean follow(gpointer d) {
  Panel *p = d;
  double page = gtk_adjustment_get_page_size(gtk_scrolled_window_get_vadjustment(GTK_SCROLLED_WINDOW(p->sw)));
  if (page != p->seen) { p->seen = page; p->settle = 0; return G_SOURCE_CONTINUE; }
  if (++p->settle == 3 && page != p->stable) {   /* 150 ms without a change */
    if (p->stable > 0 && page < p->stable) bring_focus(p);
    p->stable = page;
  }
  return G_SOURCE_CONTINUE;
}

Panel *panel_new(const char *ns, GtkWidget *card, GtkAlign h, GtkAlign v, gboolean cover_bar) {
  Panel *p = g_new0(Panel, 1);
  p->card = card;
  p->autoclose = TRUE;
  p->win = layer_window(ns, GTK_LAYER_SHELL_LAYER_OVERLAY, FALSE);
  gtk_widget_add_css_class(GTK_WIDGET(p->win), "k-panel");
  for (int e = 0; e < GTK_LAYER_SHELL_EDGE_ENTRY_NUMBER; e++) gtk_layer_set_anchor(p->win, e, TRUE);
  if (cover_bar) gtk_layer_set_exclusive_zone(p->win, -1);
  GtkWidget *root = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(root, "k-panel-root");
  gtk_widget_set_hexpand(root, TRUE);
  gtk_widget_set_vexpand(root, TRUE);
  gtk_widget_add_css_class(card, "k-card");
  gtk_widget_set_halign(card, h);
  gtk_widget_set_valign(card, v);
  gtk_widget_set_vexpand(card, TRUE);
  p->sw = gtk_scrolled_window_new();
  gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(p->sw), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
  gtk_scrolled_window_set_propagate_natural_height(GTK_SCROLLED_WINDOW(p->sw), TRUE);
  gtk_scrolled_window_set_propagate_natural_width(GTK_SCROLLED_WINDOW(p->sw), TRUE);
  gtk_widget_set_vexpand(p->sw, TRUE);
  gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(p->sw), card);   /* a GtkViewport: follows focus moves */
  gtk_box_append(GTK_BOX(root), p->sw);
  gtk_window_set_child(p->win, root);
  GtkGesture *g = gtk_gesture_click_new();
  gtk_gesture_single_set_button(GTK_GESTURE_SINGLE(g), 0);
  gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(g), GTK_PHASE_CAPTURE);
  g_signal_connect(g, "pressed", G_CALLBACK(pressed), p);
  gtk_widget_add_controller(root, GTK_EVENT_CONTROLLER(g));
  GtkEventController *k = gtk_event_controller_key_new();
  g_signal_connect(k, "key-pressed", G_CALLBACK(key), p);
  gtk_widget_add_controller(GTK_WIDGET(p->win), k);
  return p;
}

void panel_set_keyboard(Panel *p, gboolean exclusive) { p->kbd_exclusive = exclusive; }
void panel_set_autoclose(Panel *p, gboolean autoclose) { p->autoclose = autoclose; }
void panel_on_hide(Panel *p, void (*fn)(void)) { p->on_hide = fn; }
GtkWindow *panel_window(Panel *p) { return p->win; }

gboolean panel_visible(Panel *p) { return gtk_widget_get_visible(GTK_WIDGET(p->win)) && !p->hide_id; }

static gboolean add_shown(gpointer d) {
  Panel *p = d;
  gtk_widget_add_css_class(p->card, "shown");
  return G_SOURCE_REMOVE;
}

static gboolean really_hide(gpointer d) {
  Panel *p = d;
  p->hide_id = 0;
  gtk_widget_set_visible(GTK_WIDGET(p->win), FALSE);
  if (p->follow_id) { g_source_remove(p->follow_id); p->follow_id = 0; }
  return G_SOURCE_REMOVE;
}

void panel_show(Panel *p, gboolean show) {
  if (show) {
    if (p->hide_id) { g_source_remove(p->hide_id); p->hide_id = 0; }
    gtk_layer_set_keyboard_mode(p->win, p->kbd_exclusive ? GTK_LAYER_SHELL_KEYBOARD_MODE_EXCLUSIVE
                                                         : GTK_LAYER_SHELL_KEYBOARD_MODE_ON_DEMAND);
    gtk_window_present(p->win);
    g_timeout_add(16, add_shown, p);
    p->stable = p->seen = 0;
    if (!p->follow_id) p->follow_id = g_timeout_add(50, follow, p);
  } else if (gtk_widget_get_visible(GTK_WIDGET(p->win)) && !p->hide_id) {
    gtk_widget_remove_css_class(p->card, "shown");
    gtk_layer_set_keyboard_mode(p->win, GTK_LAYER_SHELL_KEYBOARD_MODE_NONE);
    p->hide_id = g_timeout_add(shell_token("motion_fast", 120) + 20, really_hide, p);
    if (p->on_hide) p->on_hide();
  }
}
