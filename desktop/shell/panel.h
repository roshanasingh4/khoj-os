#pragma once
#include "shell.h"

typedef struct Panel Panel;
Panel *panel_new(const char *name_space, GtkWidget *card, GtkAlign h, GtkAlign v, gboolean cover_bar);
void panel_show(Panel *p, gboolean show);
gboolean panel_visible(Panel *p);
void panel_set_keyboard(Panel *p, gboolean exclusive);
void panel_set_autoclose(Panel *p, gboolean autoclose);
void panel_on_hide(Panel *p, void (*fn)(void));
GtkWindow *panel_window(Panel *p);
