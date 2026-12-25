/* Panels (launcher, quick settings, power menu, toasts): an overlay layer surface over the work area with a card
 * in it. A click outside the card or Esc closes it. The card fades and slides in (theme: .k-card, .k-card.shown). */
#include "panel.h"
#include <gtk4-layer-shell.h>

struct Panel {
  GtkWindow *win;
  GtkWidget *card;
  gboolean kbd_exclusive, autoclose;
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
  gtk_box_append(GTK_BOX(root), card);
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
  return G_SOURCE_REMOVE;
}

void panel_show(Panel *p, gboolean show) {
  if (show) {
    if (p->hide_id) { g_source_remove(p->hide_id); p->hide_id = 0; }
    gtk_layer_set_keyboard_mode(p->win, p->kbd_exclusive ? GTK_LAYER_SHELL_KEYBOARD_MODE_EXCLUSIVE
                                                         : GTK_LAYER_SHELL_KEYBOARD_MODE_ON_DEMAND);
    gtk_window_present(p->win);
    g_timeout_add(16, add_shown, p);
  } else if (gtk_widget_get_visible(GTK_WIDGET(p->win)) && !p->hide_id) {
    gtk_widget_remove_css_class(p->card, "shown");
    gtk_layer_set_keyboard_mode(p->win, GTK_LAYER_SHELL_KEYBOARD_MODE_NONE);
    p->hide_id = g_timeout_add(shell_token("motion_fast", 120) + 20, really_hide, p);
    if (p->on_hide) p->on_hide();
  }
}
