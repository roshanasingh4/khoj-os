/* The power menu: shut down, restart or lock as one row of labelled buttons, over a dim scrim. Power goes through khoj-web (system.c). */
#include "panel.h"

static Panel *panel;
static GtkWidget *title, *body, *b_off, *b_reboot, *b_lock, *b_switch, *b_cancel;

static void on_off(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); system_power("poweroff"); }
static void on_reboot(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); system_power("reboot"); }
static void on_lock(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); lock_show(FALSE); }
static void on_switch(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); profile_switch(); }
static void on_cancel(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(FALSE); }

/* One of three labelled round buttons in a row: the icon on a neutral disc, the action's name under it. */
static GtkWidget *choice(const char *icon, GtkWidget **label, GCallback cb) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, "power-choice");
  gtk_widget_set_hexpand(b, TRUE);
  GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  GtkWidget *disc = gtk_center_box_new();
  gtk_widget_add_css_class(disc, "disc");
  gtk_widget_set_halign(disc, GTK_ALIGN_CENTER);
  gtk_center_box_set_center_widget(GTK_CENTER_BOX(disc), k_icon_new(icon, 20));
  gtk_box_append(GTK_BOX(col), disc);
  *label = gtk_label_new(NULL);
  gtk_label_set_justify(GTK_LABEL(*label), GTK_JUSTIFY_CENTER);
  gtk_label_set_wrap(GTK_LABEL(*label), TRUE);
  gtk_label_set_max_width_chars(GTK_LABEL(*label), 12);
  gtk_box_append(GTK_BOX(col), *label);
  gtk_button_set_child(GTK_BUTTON(b), col);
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
  b_switch = choice("user", &l, G_CALLBACK(on_switch));   /* family profiles: back to the profile picker */
  g_object_set_data(G_OBJECT(b_switch), "l", l);
  b_cancel = gtk_button_new_with_label("");
  gtk_widget_add_css_class(b_cancel, "btn");
  gtk_widget_add_css_class(b_cancel, "big");
  gtk_widget_set_halign(b_cancel, GTK_ALIGN_END);
  
  g_signal_connect(b_cancel, "clicked", G_CALLBACK(on_cancel), NULL);
  GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_box_set_homogeneous(GTK_BOX(row), TRUE);
  gtk_widget_add_css_class(row, "power-row");
  gtk_box_append(GTK_BOX(row), b_off);
  gtk_box_append(GTK_BOX(row), b_reboot);
  gtk_box_append(GTK_BOX(row), b_lock);
  gtk_box_append(GTK_BOX(row), b_switch);
  gtk_box_append(GTK_BOX(card), row);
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
    gtk_label_set_text(GTK_LABEL(g_object_get_data(G_OBJECT(b_switch), "l")), tr("switch_profile"));
    gtk_widget_set_visible(b_switch, profile_active());
    panel_show(panel, TRUE);
    gtk_widget_grab_focus(b_cancel);
  } else {
    panel_show(panel, FALSE);
  }
}
