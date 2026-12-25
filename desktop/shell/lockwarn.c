/* The warning before a lock sent from the dashboard (docs/contracts.md, "Warning before the lock"): while /v1/state
 * has lock_at, a notice at the top of the screen, above every app and panel, says "Save your work" and counts down
 * lock_in_seconds. It has no button that hides it; it goes when lock_at goes (the lock came, or was called off). */
#include "shell.h"
#include <gtk4-layer-shell.h>

static GtkWindow *win;
static GtkWidget *title_l, *body_l;
static gint64 deadline;   /* monotonic, µs */
static guint tick_id;

static int seconds_left(void) {
  gint64 left = deadline - g_get_monotonic_time();
  return left <= 0 ? 0 : (int)((left + G_USEC_PER_SEC - 1) / G_USEC_PER_SEC);
}

static void paint(void) {
  int n = seconds_left();
  g_autofree char *ns = g_strdup_printf("%d:%02d", n / 60, n % 60);   /* "1:00", counting down */
  g_autofree char *b = trf("lockwarn_body", ns, NULL);
  gtk_label_set_text(GTK_LABEL(title_l), tr("lockwarn_title"));
  gtk_label_set_text(GTK_LABEL(body_l), b);
}

static gboolean tick(gpointer d) {
  (void)d;
  paint();
  return G_SOURCE_CONTINUE;
}

static void build(void) {
  win = layer_window("khoj-lockwarn", GTK_LAYER_SHELL_LAYER_OVERLAY, FALSE);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_TOP, TRUE);
  gtk_layer_set_exclusive_zone(win, -1);   /* over maximised windows too, not pushing them down */
  GtkWidget *pad = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 14);
  gtk_widget_add_css_class(card, "sheet");
  gtk_widget_add_css_class(card, "lockwarn");
  gtk_widget_set_margin_start(card, 18);
  gtk_widget_set_margin_end(card, 18);
  gtk_widget_set_margin_top(card, 16);
  gtk_widget_set_margin_bottom(card, 20);
  GtkWidget *ic = k_icon_new("lock", 20);
  gtk_widget_add_css_class(ic, "ic");
  gtk_widget_set_valign(ic, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(card), ic);
  GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
  gtk_widget_set_valign(col, GTK_ALIGN_CENTER);
  title_l = gtk_label_new(NULL);
  gtk_widget_add_css_class(title_l, "tt");
  gtk_label_set_xalign(GTK_LABEL(title_l), 0);
  body_l = gtk_label_new(NULL);
  gtk_widget_add_css_class(body_l, "tb");
  gtk_widget_add_css_class(body_l, "num");
  gtk_label_set_xalign(GTK_LABEL(body_l), 0);
  gtk_box_append(GTK_BOX(col), title_l);
  gtk_box_append(GTK_BOX(col), body_l);
  gtk_box_append(GTK_BOX(card), col);
  gtk_box_append(GTK_BOX(pad), card);
  gtk_window_set_child(win, pad);
  /* a screen reader says it when it appears */
  gtk_accessible_update_relation(GTK_ACCESSIBLE(card), GTK_ACCESSIBLE_RELATION_LABELLED_BY, title_l, NULL,
                                 GTK_ACCESSIBLE_RELATION_DESCRIBED_BY, body_l, NULL, -1);
}

/* From the state: seconds until the lock (lock_in_seconds, else from lock_at), or < 0 when none is coming. */
void lockwarn_update(int seconds) {
  if (seconds < 0) {
    if (tick_id) { g_source_remove(tick_id); tick_id = 0; }
    if (win && gtk_widget_get_visible(GTK_WIDGET(win))) {
      gtk_widget_set_visible(GTK_WIDGET(win), FALSE);
      g_message("lockwarn: gone");
    }
    return;
  }
  if (!win) build();
  deadline = g_get_monotonic_time() + (gint64)seconds * G_USEC_PER_SEC;
  paint();
  if (!tick_id) tick_id = g_timeout_add_seconds(1, tick, NULL);
  if (!gtk_widget_get_visible(GTK_WIDGET(win))) {
    gtk_window_present(win);
    g_message("lockwarn: shown, %d s", seconds);
  }
}
