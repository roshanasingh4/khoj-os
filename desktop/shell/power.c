/* The power menu: lock, restart or shut down, over a dim scrim. Power goes through khoj-web (system.c). */
#include "panel.h"

static Panel *panel;
static GtkWidget *title, *body, *b_off, *b_reboot, *b_lock, *b_cancel;

static void on_off(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); system_power("poweroff"); }
static void on_reboot(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); system_power("reboot"); }
static void on_lock(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); lock_show(FALSE); }
static void on_cancel(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); }

static GtkWidget *choice(const char *icon, GtkWidget **label, GCallback cb) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, "power-choice");
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_box_append(GTK_BOX(row), k_icon_new(icon, 18));
  *label = gtk_label_new(NULL);
  gtk_label_set_xalign(GTK_LABEL(*label), 0);
  gtk_box_append(GTK_BOX(row), *label);
  gtk_button_set_child(GTK_BUTTON(b), row);
  g_signal_connect(b, "clicked", cb, NULL);
  return b;
}

void power_init(void) {
  GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(card, "sheet");
  gtk_widget_add_css_class(card, "power");
  title = gtk_label_new(NULL);
  gtk_widget_add_css_class(title, "b");
  gtk_label_set_xalign(GTK_LABEL(title), 0);
  body = gtk_label_new(NULL);
  gtk_widget_add_css_class(body, "s");
  gtk_label_set_xalign(GTK_LABEL(body), 0);
  gtk_label_set_wrap(GTK_LABEL(body), TRUE);
  gtk_box_append(GTK_BOX(card), title);
  gtk_box_append(GTK_BOX(card), body);
  GtkWidget *l;
  b_off = choice("power", &l, G_CALLBACK(on_off));
  g_object_set_data(G_OBJECT(b_off), "l", l);
  b_reboot = choice("update", &l, G_CALLBACK(on_reboot));
  g_object_set_data(G_OBJECT(b_reboot), "l", l);
  b_lock = choice("lock", &l, G_CALLBACK(on_lock));
  g_object_set_data(G_OBJECT(b_lock), "l", l);
  b_cancel = gtk_button_new_with_label("");
  gtk_widget_add_css_class(b_cancel, "btn");
  gtk_widget_add_css_class(b_cancel, "big");
  gtk_widget_set_halign(b_cancel, GTK_ALIGN_END);
  gtk_widget_set_margin_top(b_cancel, 8);
  g_signal_connect(b_cancel, "clicked", G_CALLBACK(on_cancel), NULL);
  gtk_box_append(GTK_BOX(card), b_off);
  gtk_box_append(GTK_BOX(card), b_reboot);
  gtk_box_append(GTK_BOX(card), b_lock);
  gtk_box_append(GTK_BOX(card), b_cancel);
  panel = panel_new("khoj-power", card, GTK_ALIGN_CENTER, GTK_ALIGN_CENTER, TRUE);
  gtk_widget_add_css_class(GTK_WIDGET(panel_window(panel)), "k-scrim");
  panel_set_keyboard(panel, TRUE);
}

void power_show(gboolean show) {
  if (!panel) return;
  if (show) {
    gtk_label_set_text(GTK_LABEL(title), tr("power_title"));
    gtk_label_set_text(GTK_LABEL(body), tr("power_body"));
    gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(b_off), "l")), tr("poweroff"));
    gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(b_reboot), "l")), tr("reboot"));
    gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(b_lock), "l")), tr("lock"));
    gtk_button_set_label(GTK_BUTTON(b_cancel), tr("cancel"));
    gtk_widget_set_visible(b_off, sys()->can_poweroff);
    gtk_widget_set_visible(b_reboot, sys()->can_reboot);
    panel_show(panel, TRUE);
    gtk_widget_grab_focus(b_cancel);
  } else {
    panel_show(panel, FALSE);
  }
}
