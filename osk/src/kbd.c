/* The keyboard surface: a layer-shell slab docked at the bottom (or top) edge, above the taskbar, with an exclusive
 * zone so windows make room for it. A toolbar (language, the letter being formed, move, settings, hide) and a stack
 * of pages: the layout's pages (letters, numbers and symbols), the settings, and the language picker.
 *
 * The easy Indian layouts know what comes next. After a consonant the vowel shelf shows the vowel signs on that
 * consonant (का कि की ...); after the join key (halant) the consonants show the joined letters (क्त क्ष ...).
 * The toolbar shows the letter being formed, large, with a short hint. */
#include "osk.h"
#include <gtk4-layer-shell.h>
#include <json-glib/json-glib.h>
#include <string.h>

enum { ST_NONE, ST_CONS, ST_JOIN };
enum {
  F_FOCUSED = 1 << 0, F_PASSWORD = 1 << 1, F_EMAIL = 1 << 2, F_URL = 1 << 3, F_NUMBER = 1 << 4, F_NOOSK = 1 << 6,
};

typedef struct { Key *k; GtkWidget *btn, *glyph, *corner, *legend, *icon, *caption; char *page; } KeyW;

static GtkWindow *win;
static GtkWidget *root, *bar, *bar_keys, *bar_page, *pages, *keys_stack;
static GtkWidget *b_lang, *b_lang_name, *b_lang_style, *b_center, *b_preview, *b_hint, *b_title;
static GtkCssProvider *theme_css, *metric_css;
static Layout *lay;
static char *page_id;
static GPtrArray *kws;
static int tstate;
static GString *cluster;
static int shift;
static gboolean shown, by_auto, contrast;
static guint32 fflags;
static guint hide_id;
static char *restore_layout;   /* the layout to go back to after an email or web address field */
static int built_width, built_h;
static char *state_sig;
static char theme_in_use[16] = "light";
static double ptr_x = -1, ptr_y = -1;   /* the pointer over the keyboard, in its own coordinates (tests find it) */

static void refresh(void);
static void build_settings(void);
static void build_picker(void);
static void update_bar(void);

GtkWindow *kbd_window(void) { return win; }
gboolean kbd_visible(void) { return shown; }
const char *kbd_layout_id(void) { return lay ? lay->id : ""; }

void set_class(GtkWidget *w, const char *c, gboolean on) {
  if (on) gtk_widget_add_css_class(w, c); else gtk_widget_remove_css_class(w, c);
}

static const char *visible_page_name(void) {
  const char *n = pages ? gtk_stack_get_visible_child_name(GTK_STACK(pages)) : NULL;
  return n ? n : "keys";
}

const char *kbd_page(void) {
  if (strcmp(visible_page_name(), "keys")) return visible_page_name();
  return page_id ? page_id : "main";
}

GtkWidget *kbd_visible_page(void) { return pages ? gtk_stack_get_visible_child(GTK_STACK(pages)) : NULL; }

/* ---------------------------------------------------------------- sizes */
static int monitor_width(void) {
  GdkDisplay *d = gdk_display_get_default();
  GListModel *m = gdk_display_get_monitors(d);
  int w = 1366;
  if (g_list_model_get_n_items(m) > 0) {
    GdkMonitor *mon = g_list_model_get_item(m, 0);
    GdkRectangle r;
    gdk_monitor_get_geometry(mon, &r);
    if (r.width > 0) w = r.width;
    g_object_unref(mon);
  }
  return w;
}

#define SP 6
/* The key height: the student's size, but the keyboard (its rows and the bar) never takes more than 55% of the
 * screen's height, so the app above keeps room for the field being typed in (a window cannot shrink below its own
 * smallest size). Never below 48 px. */
static int key_h(void) {
  int want = CLAMP(settings()->key_size, 48, 96);
  guint rows = 0;
  for (guint i = 0; lay && lay->pages && i < lay->pages->len; i++)
    rows = MAX(rows, ((Page *)lay->pages->pdata[i])->rows->len);
  GdkDisplay *d = gdk_display_get_default();
  GdkMonitor *m = NULL;
  GdkSurface *surf = win ? gtk_native_get_surface(GTK_NATIVE(win)) : NULL;
  if (d && surf) m = gdk_display_get_monitor_at_surface(d, surf);
  if (!m && d && g_list_model_get_n_items(gdk_display_get_monitors(d)))
    m = g_list_model_get_item(gdk_display_get_monitors(d), 0), g_object_unref(m);
  if (!m || !rows) return want;
  GdkRectangle geo;
  gdk_monitor_get_geometry(m, &geo);
  int fit = (int)((geo.height * 0.55 - 96) / rows) - SP;   /* 96: the toolbar and the margins */
  return MAX(48, MIN(want, fit));
}
static int span(double w, double unit) { return (int)(w * (unit + SP) - SP + 0.5); }

static void load_metrics(void) {
  int h = key_h();
  gboolean latin = lay && !g_strcmp0(lay->script, "latn");
  int g = (int)(h * (latin ? 0.40 : 0.46) + 0.5);
  g_autofree char *css = g_strdup_printf(
    ".key .glyph { font-size: %dpx; }\n.key .glyph.long { font-size: %dpx; }\n.key .glyph.longer { font-size: %dpx; }\n"
    ".key .corner, .key .legend { font-size: %dpx; }\n.key .fnlabel { font-size: %dpx; }\n"
    ".key .caption { font-size: %dpx; }\n.preview { font-size: %dpx; }\n",
    g, (int)(h * 0.36 + .5), (int)(h * 0.29 + .5), MAX(11, (int)(h * 0.21 + .5)), MAX(13, (int)(h * 0.26 + .5)),
    MAX(13, (int)(h * 0.25 + .5)), 26);
  gtk_css_provider_load_from_string(metric_css, css);
}

/* ---------------------------------------------------------------- what a key shows and types */
static gboolean is_in(GHashTable *set, gunichar c) { return set && g_hash_table_contains(set, GINT_TO_POINTER(c)); }

static gunichar last_char(const char *s) {
  if (!s || !*s) return 0;
  const char *p = g_utf8_find_prev_char(s, s + strlen(s));
  return p ? g_utf8_get_char(p) : 0;
}

static gboolean easy(void) { return lay && lay->consonants; }

static const char *key_text(Key *k) {
  if (k->native && settings()->native_digits && lay && lay->digits) return k->native;
  if (shift && k->shift) return k->shift;
  if (easy() && tstate == ST_CONS && k->sign) return k->sign;
  return k->text;
}

/* The label, and whether it is a preview of the letter formed (sign or conjunct on the last consonant). */
static char *key_label(Key *k, gboolean *preview) {
  *preview = FALSE;
  if (k->native && settings()->native_digits && lay && lay->digits) return g_strdup(k->native);
  if (shift && k->shift) return g_strdup(k->shift);
  if (easy() && tstate == ST_CONS && k->sign) {
    *preview = TRUE;
    return g_strconcat(cluster->str, k->sign, NULL);
  }
  if (easy() && tstate == ST_JOIN && k->cls && !strcmp(k->cls, "cons") && k->text) {
    *preview = TRUE;
    return g_strconcat(cluster->str, k->text, NULL);
  }
  return g_strdup(k->label ? k->label : k->text ? k->text : "");
}

static const char *fn_name(const char *a) {
  if (!a) return NULL;
  if (!strcmp(a, "backspace")) return tr("key.backspace");
  if (!strcmp(a, "enter")) return tr("key.enter");
  if (g_str_has_prefix(a, "shift")) return tr("key.shift");
  if (!strcmp(a, "space")) return tr("key.space");
  if (!strcmp(a, "join")) return tr("key.join");
  if (!strcmp(a, "page:sym")) return tr("key.symbols");
  if (!strcmp(a, "page:main")) return tr("key.letters");
  if (!strcmp(a, "globe")) return tr("key.globe");
  if (!strcmp(a, "digits")) return tr("key.digits");
  if (!strcmp(a, "left")) return tr("key.left");
  if (!strcmp(a, "right")) return tr("key.right");
  return a;
}

static Layout *globe_target(void) {
  Layout *p = layout_get(settings()->prev_layout);
  if (p && p != lay) return p;
  /* Nothing used before: English from an Indian language, Hindi from English. */
  return layout_get(lay && strcmp(lay->lang, "en") ? "en" : "hi-easy");
}

static void face(KeyW *kw) {
  Key *k = kw->k;
  const char *a = k->action;
  if (a && strcmp(a, "join")) {
    const char *name = fn_name(a);
    if (!strcmp(a, "shift")) {
      osk_icon_set(kw->icon, shift == 2 ? "shift-lock" : shift == 1 ? "shift-on" : "shift");
      set_class(kw->btn, "latched", shift == 1);
      set_class(kw->btn, "locked", shift == 2);
    } else if (!strcmp(a, "page:sym") && kw->glyph) {
      gtk_label_set_text(GTK_LABEL(kw->glyph),
                         settings()->native_digits && k->native_label ? k->native_label : (k->label ? k->label : "123"));
    } else if (!strcmp(a, "digits") && kw->glyph && lay && lay->digits) {
      /* Shows what it gives: the other digits. */
      g_autofree char *nat = g_utf8_substring(lay->digits, 1, 4);
      gtk_label_set_text(GTK_LABEL(kw->glyph), settings()->native_digits ? "123" : nat);
    } else if (!strcmp(a, "globe") && kw->caption) {
      Layout *t = globe_target();
      /* What it switches to, the same on every screen: ABC, or the language's first letters (अ आ). */
      gtk_label_set_text(GTK_LABEL(kw->caption),
                         !t ? "" : !strcmp(t->lang, "en") ? "ABC" : t->letters ? t->letters : t->short_name);
    } else if (!strcmp(a, "space") && kw->caption) {
      gtk_label_set_text(GTK_LABEL(kw->caption), lay ? lay->name : "");
    }
    gtk_accessible_update_property(GTK_ACCESSIBLE(kw->btn), GTK_ACCESSIBLE_PROPERTY_LABEL, name, -1);
    return;
  }
  gboolean preview;
  g_autofree char *label = key_label(k, &preview);
  if (kw->glyph) {
    gtk_label_set_text(GTK_LABEL(kw->glyph), label);
    glong n = g_utf8_strlen(label, -1);
    gboolean join = a && !strcmp(a, "join");
    set_class(kw->glyph, "long", (n >= 4 && n < 6) || join);
    set_class(kw->glyph, "longer", n >= 6 && !join);
  }
  if (kw->corner) {
    /* InScript: the other half of the key, small in the corner. */
    const char *other = shift ? k->text : k->shift;
    gtk_label_set_text(GTK_LABEL(kw->corner), other && g_strcmp0(other, label) ? other : "");
  }
  set_class(kw->btn, "preview", preview && k->cls && !strcmp(k->cls, "cons"));
  set_class(kw->btn, "sign", easy() && tstate == ST_CONS && k->sign);
  if (a && !strcmp(a, "join")) set_class(kw->btn, "armed", tstate == ST_JOIN);
  const char *text = key_text(k);
  const char *desc = shift && k->shift_desc ? k->shift_desc : k->desc;
  gtk_accessible_update_property(GTK_ACCESSIBLE(kw->btn), GTK_ACCESSIBLE_PROPERTY_LABEL,
                                 k->blank ? tr("key.hidden") : (text ? text : label),
                                 GTK_ACCESSIBLE_PROPERTY_DESCRIPTION, desc ? desc : "", -1);
}

static void refresh(void) {
  for (guint i = 0; kws && i < kws->len; i++) face(kws->pdata[i]);
  update_bar();
}

/* ---------------------------------------------------------------- the letter being formed */
static void reset_state(void) {
  tstate = ST_NONE;
  g_string_truncate(cluster, 0);
}

static void after_text(const char *text) {
  if (!easy()) { reset_state(); return; }
  gunichar c = last_char(text);
  if (is_in(lay->consonants, c)) {
    if (tstate == ST_JOIN) g_string_append(cluster, text); else g_string_assign(cluster, text);
    tstate = ST_CONS;
  } else if (is_in(lay->nuktas, c) && tstate == ST_CONS) {
    g_string_append(cluster, text);
  } else if (lay->halant && !strcmp(text, lay->halant) && tstate == ST_CONS) {
    g_string_append(cluster, text);
    tstate = ST_JOIN;
  } else if (is_in(lay->signs, c) && cluster->len) {
    g_string_append(cluster, text);
    tstate = ST_NONE;
  } else {
    g_string_assign(cluster, text && strcmp(text, " ") ? text : "");
    tstate = ST_NONE;
  }
}

static void after_backspace(void) {
  if (!cluster->len) { tstate = ST_NONE; return; }
  const char *end = cluster->str + cluster->len;
  const char *p = g_utf8_find_prev_char(cluster->str, end);
  g_string_truncate(cluster, p ? (gsize)(p - cluster->str) : 0);
  gunichar c = last_char(cluster->str);
  if (!easy() || !c) tstate = ST_NONE;
  else if (is_in(lay->consonants, c) || is_in(lay->nuktas, c)) tstate = ST_CONS;
  else if (lay->halant && c == g_utf8_get_char(lay->halant)) tstate = ST_JOIN;
  else tstate = ST_NONE;
}

/* ---------------------------------------------------------------- pressing */
static void show_page(const char *id);

static void activate(KeyW *kw) {
  Key *k = kw->k;
  if (k->blank) return;
  const char *a = k->action;
  gboolean secret = (fflags & F_PASSWORD) != 0;
  if (!a || !strcmp(a, "join")) {
    const char *text = key_text(k);
    if (!text) return;
    feedback_key(kw->btn, secret ? tr("key.hidden") : text);
    backend_commit(text);
    after_text(text);
    if (shift == 1) shift = 0;
    refresh();
    return;
  }
  feedback_key(kw->btn, fn_name(a));
  if (!strcmp(a, "backspace")) {
    backend_key("BackSpace");
    after_backspace();
  } else if (!strcmp(a, "enter")) {
    backend_key("Return");
    reset_state();
  } else if (!strcmp(a, "space")) {
    backend_commit(" ");
    reset_state();
    if (shift == 1) shift = 0;
  } else if (g_str_has_prefix(a, "shift")) {
    shift = (shift + 1) % 3;
  } else if (g_str_has_prefix(a, "page:")) {
    show_page(a + 5);
    return;
  } else if (!strcmp(a, "globe")) {
    Layout *t = globe_target();
    if (t) kbd_set_layout(t->id, TRUE);
    return;
  } else if (!strcmp(a, "digits")) {
    settings_set("native_digits", settings()->native_digits ? "false" : "true");
    return;
  } else if (!strcmp(a, "left") || !strcmp(a, "right")) {
    backend_key(!strcmp(a, "left") ? "Left" : "Right");
    reset_state();
  }
  refresh();
}

static void on_key(GtkButton *b, gpointer d) { (void)b; activate(d); }

static guint repeat_id;
static gboolean repeat_tick(gpointer d) { activate(d); return G_SOURCE_CONTINUE; }
static void repeat_start(GtkGestureLongPress *g, double x, double y, gpointer d) {
  (void)g; (void)x; (void)y;
  if (!repeat_id) repeat_id = g_timeout_add(90, repeat_tick, d);
}
static void repeat_stop(GtkGesture *g, GdkEventSequence *s, gpointer d) {
  (void)g; (void)s; (void)d;
  if (repeat_id) { g_source_remove(repeat_id); repeat_id = 0; }
}

static void kw_free(gpointer p) {
  KeyW *kw = p;
  g_free(kw->page);
  g_free(kw);
}

static const char *icon_for(const char *a) {
  if (!a) return NULL;
  if (!strcmp(a, "backspace")) return "backspace";
  if (!strcmp(a, "enter")) return "enter";
  if (g_str_has_prefix(a, "shift")) return "shift";
  if (!strcmp(a, "left")) return "left";
  if (!strcmp(a, "right")) return "right";
  if (!strcmp(a, "globe")) return "globe";
  return NULL;
}

static GtkWidget *make_key(Key *k, const char *page, double unit) {
  KeyW *kw = g_new0(KeyW, 1);
  kw->k = k;
  kw->page = g_strdup(page);
  GtkWidget *b = gtk_button_new();
  kw->btn = b;
  gtk_widget_add_css_class(b, "key");
  const char *a = k->action;
  if (k->cls) gtk_widget_add_css_class(b, k->cls);
  if (a && strcmp(a, "join") && strcmp(a, "space")) gtk_widget_add_css_class(b, strcmp(a, "enter") ? "fn" : "enter");
  if (a && !strcmp(a, "space")) gtk_widget_add_css_class(b, "space");
  if (k->blank) gtk_widget_add_css_class(b, "blank");
  gtk_widget_set_size_request(b, span(k->w, unit), key_h());
  GtkWidget *ov = gtk_overlay_new();
  const char *icon = icon_for(a);
  int h = key_h();
  if (icon) {
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_halign(box, GTK_ALIGN_CENTER);
    gtk_widget_set_valign(box, GTK_ALIGN_CENTER);
    kw->icon = osk_icon_new(icon, MAX(20, (int)(h * 0.42)));
    gtk_box_append(GTK_BOX(box), kw->icon);
    if (!strcmp(a, "globe")) {
      kw->caption = gtk_label_new(NULL);
      gtk_widget_add_css_class(kw->caption, "caption");
      gtk_box_append(GTK_BOX(box), kw->caption);
    }
    gtk_overlay_set_child(GTK_OVERLAY(ov), box);
  } else if (a && !strcmp(a, "space")) {
    kw->caption = gtk_label_new(NULL);
    gtk_widget_add_css_class(kw->caption, "caption");
    gtk_overlay_set_child(GTK_OVERLAY(ov), kw->caption);
  } else if (a && !strcmp(a, "join")) {
    /* The halant with its word: "Join" / "जोड़ें". */
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_halign(box, GTK_ALIGN_CENTER);
    gtk_widget_set_valign(box, GTK_ALIGN_CENTER);
    kw->glyph = gtk_label_new(k->label ? k->label : k->text);
    gtk_widget_add_css_class(kw->glyph, "glyph");
    gtk_widget_add_css_class(kw->glyph, "long");   /* a little smaller, to leave room for the word */
    gtk_box_append(GTK_BOX(box), kw->glyph);
    GtkWidget *w = gtk_label_new(tr("key.join_word"));
    gtk_widget_add_css_class(w, "word");
    gtk_box_append(GTK_BOX(box), w);
    gtk_overlay_set_child(GTK_OVERLAY(ov), box);
  } else {
    kw->glyph = gtk_label_new(k->label ? k->label : k->text);
    gtk_widget_add_css_class(kw->glyph, a ? "fnlabel" : "glyph");
    gtk_overlay_set_child(GTK_OVERLAY(ov), kw->glyph);
  }
  if (k->shift && k->legend) {   /* InScript: the shifted letter in the corner, the Latin key at the bottom */
    kw->corner = gtk_label_new(NULL);
    gtk_widget_add_css_class(kw->corner, "corner");
    gtk_widget_add_css_class(kw->corner, "glyph-small");
    gtk_widget_set_halign(kw->corner, GTK_ALIGN_END);
    gtk_widget_set_valign(kw->corner, GTK_ALIGN_START);
    gtk_widget_set_margin_end(kw->corner, 6);
    gtk_widget_set_margin_top(kw->corner, 2);
    gtk_widget_set_can_target(kw->corner, FALSE);
    gtk_overlay_add_overlay(GTK_OVERLAY(ov), kw->corner);
  }
  if (k->legend) {
    g_autofree char *up = g_utf8_strup(k->legend, -1);
    kw->legend = gtk_label_new(up);
    gtk_widget_add_css_class(kw->legend, "legend");
    gtk_widget_set_halign(kw->legend, GTK_ALIGN_START);
    gtk_widget_set_valign(kw->legend, GTK_ALIGN_END);
    gtk_widget_set_margin_start(kw->legend, 6);
    gtk_widget_set_margin_bottom(kw->legend, 3);
    gtk_widget_set_can_target(kw->legend, FALSE);
    gtk_overlay_add_overlay(GTK_OVERLAY(ov), kw->legend);
  }
  gtk_button_set_child(GTK_BUTTON(b), ov);
  access_attach(b);
  g_object_set_data_full(G_OBJECT(b), "osk-id", g_strdup(k->id), g_free);
  g_signal_connect(b, "clicked", G_CALLBACK(on_key), kw);
  if (a && !strcmp(a, "backspace")) {
    g_object_set_data(G_OBJECT(b), "osk-repeat", GINT_TO_POINTER(1));
    GtkGesture *lp = gtk_gesture_long_press_new();
    gtk_gesture_long_press_set_delay_factor(GTK_GESTURE_LONG_PRESS(lp), 1.0);
    g_signal_connect(lp, "pressed", G_CALLBACK(repeat_start), kw);
    g_signal_connect(lp, "end", G_CALLBACK(repeat_stop), NULL);
    g_signal_connect(lp, "cancelled", G_CALLBACK(repeat_stop), NULL);
    gtk_widget_add_controller(b, GTK_EVENT_CONTROLLER(lp));
  }
  g_ptr_array_add(kws, kw);
  return b;
}

static GtkWidget *build_page(Page *pg) {
  GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, SP);
  gtk_widget_add_css_class(box, "osk-keys");
  if (lay->script) gtk_widget_add_css_class(box, lay->script);
  gtk_widget_set_halign(box, GTK_ALIGN_CENTER);
  double units = 0;
  for (guint r = 0; r < pg->rows->len; r++) {
    Row *row = pg->rows->pdata[r];
    if (row->numrow && !settings()->number_row) continue;
    double u = 0;
    for (guint i = 0; i < row->keys->len; i++) u += ((Key *)row->keys->pdata[i])->w;
    units = MAX(units, u);
  }
  int avail = monitor_width() - 24;
  double unit = MIN(key_h() * 1.12, (avail + SP) / MAX(units, 1) - SP);
  int width = span(units, unit);
  for (guint r = 0; r < pg->rows->len; r++) {
    Row *row = pg->rows->pdata[r];
    if (row->numrow && !settings()->number_row) continue;
    GtkWidget *rb = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, SP);
    gtk_widget_add_css_class(rb, "osk-row");
    gtk_widget_set_size_request(rb, width, -1);
    g_object_set_data(G_OBJECT(rb), "scan-row", GINT_TO_POINTER(1));
    double u = 0;
    for (guint i = 0; i < row->keys->len; i++) u += ((Key *)row->keys->pdata[i])->w;
    gboolean pushed = FALSE;
    for (guint i = 0; i < row->keys->len; i++) {
      Key *k = row->keys->pdata[i];
      if (k->gap) {
        GtkWidget *g = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
        gtk_widget_set_size_request(g, MAX(0, span(k->w, unit)), -1);
        gtk_box_append(GTK_BOX(rb), g);
        continue;
      }
      if (k->end && !pushed && u < units - 0.01) {
        GtkWidget *sp = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
        gtk_widget_set_hexpand(sp, TRUE);
        gtk_box_append(GTK_BOX(rb), sp);
        pushed = TRUE;
      }
      gtk_box_append(GTK_BOX(rb), make_key(k, pg->id, unit));
    }
    gtk_box_append(GTK_BOX(box), rb);
  }
  return box;
}

static void build_keys(void) {
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(keys_stack))) gtk_stack_remove(GTK_STACK(keys_stack), c);
  if (kws) g_ptr_array_unref(kws);
  kws = g_ptr_array_new_with_free_func(kw_free);
  built_width = monitor_width();
  built_h = key_h();
  if (!lay) return;
  for (guint i = 0; i < lay->pages->len; i++) {
    Page *pg = lay->pages->pdata[i];
    gtk_stack_add_named(GTK_STACK(keys_stack), build_page(pg), pg->id);
  }
  if (!layout_page(lay, page_id) || strcmp(layout_page(lay, page_id)->id, page_id)) {
    g_free(page_id);
    page_id = g_strdup("main");
  }
  gtk_stack_set_visible_child_name(GTK_STACK(keys_stack), page_id);
}

static gboolean fit_idle(gpointer d) {
  (void)d;
  if (win) gtk_window_set_default_size(win, 1, 1);
  return G_SOURCE_REMOVE;
}
static void fit_window(void) { g_idle_add(fit_idle, NULL); }
static void fit_cb(GObject *o, GParamSpec *ps, gpointer d) { (void)o; (void)ps; (void)d; fit_window(); }

static void show_page(const char *id) {
  char *copy = g_strdup(id);   /* id may be page_id itself */
  g_free(page_id);
  page_id = copy;
  gtk_stack_set_visible_child_name(GTK_STACK(keys_stack), page_id);
  gtk_stack_set_visible_child_name(GTK_STACK(pages), "keys");
  refresh();
  access_page_changed();
}

/* ---------------------------------------------------------------- toolbar */
/* A sign named on its own in the hint (the halant in "press ् to join") is drawn on a dotted circle, as on the
 * keys, and in the layout's script: a Hindi hint over the Tamil keyboard names Tamil's pulli. */
static char *hint_marks(const char *hint) {
  GString *o = g_string_new(NULL);
  gunichar prev = ' ';
  for (const char *p = hint; *p; p = g_utf8_next_char(p)) {
    gunichar c = g_utf8_get_char(p);
    if (g_unichar_ismark(c) && (prev == ' ' || p == hint)) {
      g_string_append_unichar(o, 0x25CC);
      if (lay && lay->halant && *lay->halant && c >= 0x094D && c <= 0x0D4D && (c & 0x7F) == 0x4D) g_string_append(o, lay->halant);
      else g_string_append_unichar(o, c);
    } else {
      g_string_append_unichar(o, c);
    }
    prev = c;
  }
  return g_string_free(o, FALSE);
}

static void update_bar(void) {
  if (!bar) return;
  gboolean keys = !strcmp(visible_page_name(), "keys");
  gtk_stack_set_visible_child_name(GTK_STACK(bar), keys ? "keys" : "page");
  if (!keys) {
    gtk_label_set_text(GTK_LABEL(b_title), !strcmp(visible_page_name(), "settings") ? tr("settings.title")
                                                                                     : tr("picker.title"));
    return;
  }
  if (!lay) return;
  gtk_label_set_text(GTK_LABEL(b_lang_name), lay->name);
  g_autofree char *sk = g_strdup_printf("style.%s", lay->style);
  gtk_label_set_text(GTK_LABEL(b_lang_style), tr(sk));
  for (const char *const *s = (const char *const[]){ "latn", "deva", "beng", "taml", "telu", "gujr", "knda", NULL }; *s; s++) {
    set_class(b_center, *s, !g_strcmp0(lay->script, *s));
    set_class(b_lang_name, *s, !g_strcmp0(lay->script, *s));
  }
  gtk_label_set_text(GTK_LABEL(b_preview), cluster->str);
  const char *hint = "";
  if (easy() && tstate == ST_CONS) hint = tr("hint.cons");
  else if (easy() && tstate == ST_JOIN) hint = tr("hint.join");
  g_autofree char *shown_hint = hint_marks(hint);
  gtk_label_set_text(GTK_LABEL(b_hint), shown_hint);
  gtk_accessible_update_property(GTK_ACCESSIBLE(b_lang), GTK_ACCESSIBLE_PROPERTY_LABEL, tr("bar.language"), -1);
}

static void on_bar(GtkButton *b, gpointer d) {
  (void)b;
  const char *what = d;
  if (!strcmp(what, "lang")) kbd_open_picker();
  else if (!strcmp(what, "settings")) kbd_open_settings();
  else if (!strcmp(what, "hide")) kbd_hide();
  else if (!strcmp(what, "move")) settings_set("position", strcmp(settings()->position, "top") ? "top" : "bottom");
  else if (!strcmp(what, "done")) show_page(page_id ? page_id : "main");
}

static GtkWidget *bar_button(const char *id, GtkWidget *child, const char *tip_key) {
  GtkWidget *b = gtk_button_new();
  gtk_widget_add_css_class(b, "bar-btn");
  gtk_widget_set_valign(b, GTK_ALIGN_CENTER);
  gtk_button_set_child(GTK_BUTTON(b), child);
  access_attach(b);
  g_object_set_data_full(G_OBJECT(b), "osk-id", g_strdup_printf("@%s", id), g_free);
  g_object_set_data_full(G_OBJECT(b), "osk-tip", g_strdup(tip_key), g_free);
  g_signal_connect(b, "clicked", G_CALLBACK(on_bar), (gpointer)id);
  return b;
}

/* A bar button's face: its icon with its word under it (touch screens never show tooltips). */
static GtkWidget *icon_word(const char *icon, int size, const char *word) {
  GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 1);
  gtk_widget_set_valign(box, GTK_ALIGN_CENTER);
  GtkWidget *i = osk_icon_new(icon, size);
  gtk_widget_set_halign(i, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(box), i);
  GtkWidget *l = gtk_label_new(tr(word));
  gtk_widget_add_css_class(l, "word");
  g_object_set_data(G_OBJECT(l), "osk-word", (gpointer)word);
  gtk_box_append(GTK_BOX(box), l);
  return box;
}

static void bar_tips(GtkWidget *w) {
  for (GtkWidget *c = gtk_widget_get_first_child(w); c; c = gtk_widget_get_next_sibling(c)) {
    const char *word = g_object_get_data(G_OBJECT(c), "osk-word");
    if (word) gtk_label_set_text(GTK_LABEL(c), tr(word));
    const char *t = g_object_get_data(G_OBJECT(c), "osk-tip");
    if (t) {
      gtk_widget_set_tooltip_text(c, tr(t));
      gtk_accessible_update_property(GTK_ACCESSIBLE(c), GTK_ACCESSIBLE_PROPERTY_LABEL, tr(t), -1);
    }
    bar_tips(c);
  }
}

static void build_bar(void) {
  bar = gtk_stack_new();
  gtk_widget_add_css_class(bar, "osk-bar");
  gtk_stack_set_hhomogeneous(GTK_STACK(bar), TRUE);

  bar_keys = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 4);
  g_object_set_data(G_OBJECT(bar_keys), "scan-row", GINT_TO_POINTER(1));
  GtkWidget *lb = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  GtkWidget *two = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(two, GTK_ALIGN_CENTER);
  b_lang_name = gtk_label_new(NULL);
  gtk_widget_add_css_class(b_lang_name, "name");
  gtk_label_set_xalign(GTK_LABEL(b_lang_name), 0);
  b_lang_style = gtk_label_new(NULL);
  gtk_widget_add_css_class(b_lang_style, "style");
  gtk_label_set_xalign(GTK_LABEL(b_lang_style), 0);
  gtk_box_append(GTK_BOX(two), b_lang_name);
  gtk_box_append(GTK_BOX(two), b_lang_style);
  gtk_box_append(GTK_BOX(lb), two);
  GtkWidget *chev = osk_icon_new("chevron-down", 16);
  gtk_widget_add_css_class(chev, "chev");
  gtk_widget_set_valign(chev, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(lb), chev);
  b_lang = bar_button("lang", lb, "bar.language");
  gtk_widget_add_css_class(b_lang, "bar-lang");
  gtk_box_append(GTK_BOX(bar_keys), b_lang);

  b_center = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 14);
  gtk_widget_set_hexpand(b_center, TRUE);
  gtk_widget_set_halign(b_center, GTK_ALIGN_CENTER);
  b_preview = gtk_label_new(NULL);
  gtk_widget_add_css_class(b_preview, "preview");
  gtk_widget_add_css_class(b_preview, "glyph");
  b_hint = gtk_label_new(NULL);
  gtk_widget_add_css_class(b_hint, "hint");
  gtk_label_set_ellipsize(GTK_LABEL(b_hint), PANGO_ELLIPSIZE_END);
  gtk_box_append(GTK_BOX(b_center), b_preview);
  gtk_box_append(GTK_BOX(b_center), b_hint);
  gtk_box_append(GTK_BOX(bar_keys), b_center);
  gtk_box_append(GTK_BOX(bar_keys), bar_button("move", icon_word("move", 20, "bar.move_word"), "bar.move"));
  gtk_box_append(GTK_BOX(bar_keys), bar_button("settings", icon_word("gear", 20, "bar.settings_word"), "bar.settings"));
  gtk_box_append(GTK_BOX(bar_keys), bar_button("hide", icon_word("hide", 22, "bar.hide_word"), "bar.hide"));
  gtk_stack_add_named(GTK_STACK(bar), bar_keys, "keys");

  bar_page = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  g_object_set_data(G_OBJECT(bar_page), "scan-row", GINT_TO_POINTER(1));
  b_title = gtk_label_new(NULL);
  gtk_widget_add_css_class(b_title, "bar-title");
  gtk_widget_set_hexpand(b_title, TRUE);
  gtk_label_set_xalign(GTK_LABEL(b_title), 0);
  gtk_box_append(GTK_BOX(bar_page), b_title);
  GtkWidget *done_l = gtk_label_new(NULL);
  GtkWidget *done = bar_button("done", done_l, NULL);
  g_object_set_data(G_OBJECT(done), "osk-done", done_l);
  gtk_widget_add_css_class(done, "bar-done");
  gtk_box_append(GTK_BOX(bar_page), done);
  g_object_set_data(G_OBJECT(bar_page), "done-label", done_l);
  gtk_stack_add_named(GTK_STACK(bar), bar_page, "page");
}

/* ---------------------------------------------------------------- settings */
typedef struct { const char *key, *title; const char *values[5]; const char *labels[5]; } SetRow;

static void on_option(GtkButton *b, gpointer d) {
  (void)d;
  const char *k = g_object_get_data(G_OBJECT(b), "set-key");
  const char *v = g_object_get_data(G_OBJECT(b), "set-value");
  settings_set(k, v);
}

static char *current_value(const char *key) {
  Settings *s = settings();
  if (!strcmp(key, "key_size")) return g_strdup_printf("%d", s->key_size);
  if (!strcmp(key, "dwell_ms")) return g_strdup_printf("%d", s->dwell_ms);
  if (!strcmp(key, "scan_ms")) return g_strdup_printf("%d", s->scan_ms);
  if (!strcmp(key, "sound")) return g_strdup(s->sound ? "true" : "false");
  if (!strcmp(key, "haptic")) return g_strdup(s->haptic ? "true" : "false");
  if (!strcmp(key, "number_row")) return g_strdup(s->number_row ? "true" : "false");
  if (!strcmp(key, "native_digits")) return g_strdup(s->native_digits ? "true" : "false");
  if (!strcmp(key, "theme")) return g_strdup(s->theme);
  if (!strcmp(key, "mode")) return g_strdup(s->mode);
  if (!strcmp(key, "scan")) return g_strdup(s->scan);
  if (!strcmp(key, "auto_show")) return g_strdup(s->auto_show);
  if (!strcmp(key, "position")) return g_strdup(s->position);
  return g_strdup("");
}

static GtkWidget *settings_page, *settings_scroll, *picker_page, *picker_scroll;

static int monitor_height(void) {
  GdkDisplay *d = gdk_display_get_default();
  GListModel *m = gdk_display_get_monitors(d);
  int h = 768;
  if (g_list_model_get_n_items(m) > 0) {
    GdkMonitor *mon = g_list_model_get_item(m, 0);
    GdkRectangle r;
    gdk_monitor_get_geometry(mon, &r);
    if (r.height > 0) h = r.height;
    g_object_unref(mon);
  }
  return h;
}

/* Settings and the picker scroll on a short screen. The window is sized from 1x1, so a scroller would shrink to
 * nothing: ask for the page's own height, up to the 55% (less the toolbar). */
static void fit_scroll(GtkWidget *sw, GtkWidget *child) {
  int lim = MAX(160, (int)(monitor_height() * 0.55) - 64), nat = 0;
  gtk_widget_measure(child, GTK_ORIENTATION_VERTICAL, monitor_width() - 24, NULL, &nat, NULL, NULL);
  int h = MIN(nat, lim);
  gtk_scrolled_window_set_min_content_height(GTK_SCROLLED_WINDOW(sw), -1);
  gtk_scrolled_window_set_max_content_height(GTK_SCROLLED_WINDOW(sw), h);
  gtk_scrolled_window_set_min_content_height(GTK_SCROLLED_WINDOW(sw), h);
}


static GtkWidget *seg_row(const SetRow *r, gboolean sensitive) {
  GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  GtkWidget *l = gtk_label_new(tr(r->title));
  gtk_widget_add_css_class(l, "set-label");
  gtk_label_set_xalign(GTK_LABEL(l), 0);
  gtk_box_append(GTK_BOX(col), l);
  GtkWidget *seg = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
  gtk_widget_add_css_class(seg, "seg");
  gtk_box_set_homogeneous(GTK_BOX(seg), TRUE);
  g_object_set_data(G_OBJECT(seg), "scan-row", GINT_TO_POINTER(1));
  g_autofree char *cur = current_value(r->key);
  for (int i = 0; i < 5 && r->values[i]; i++) {
    GtkWidget *b = gtk_button_new();
    GtkWidget *bl = gtk_label_new(NULL);
    if (!strcmp(r->key, "key_size")) {
      /* The sizes, shown as a letter of the keyboard's script at each size. */
      static const int pt[] = { 11, 14, 17, 20 };
      g_autofree char *letter = lay && lay->letters ? g_utf8_substring(lay->letters, 0, 1) : g_strdup("A");
      g_autofree char *m = g_markup_printf_escaped("<span size=\"%dpt\">%s</span>", pt[i], letter);
      gtk_label_set_markup(GTK_LABEL(bl), m);
      gtk_accessible_update_property(GTK_ACCESSIBLE(b), GTK_ACCESSIBLE_PROPERTY_LABEL, r->values[i], -1);
    } else if (r->labels[i][0] == '=') {
      gtk_label_set_text(GTK_LABEL(bl), r->labels[i] + 1);
    } else {
      gtk_label_set_text(GTK_LABEL(bl), tr(r->labels[i]));
    }
    /* Long choices ("Resting the pointer", Hindi and Tamil words) wrap onto a second line rather than being cut. */
    gtk_label_set_wrap(GTK_LABEL(bl), TRUE);
    gtk_label_set_wrap_mode(GTK_LABEL(bl), PANGO_WRAP_WORD_CHAR);
    gtk_label_set_justify(GTK_LABEL(bl), GTK_JUSTIFY_CENTER);
    gtk_label_set_lines(GTK_LABEL(bl), 2);
    gtk_label_set_ellipsize(GTK_LABEL(bl), PANGO_ELLIPSIZE_END);
    gtk_label_set_width_chars(GTK_LABEL(bl), 4);
    gtk_label_set_max_width_chars(GTK_LABEL(bl), 14);
    gtk_button_set_child(GTK_BUTTON(b), bl);
    set_class(b, "on", !strcmp(cur, r->values[i]));
    gtk_widget_set_sensitive(b, sensitive);
    access_attach(b);
    g_object_set_data(G_OBJECT(b), "set-key", (gpointer)r->key);
    g_object_set_data(G_OBJECT(b), "set-value", (gpointer)r->values[i]);
    g_object_set_data_full(G_OBJECT(b), "osk-id", g_strdup_printf("set:%s=%s", r->key, r->values[i]), g_free);
    g_signal_connect(b, "clicked", G_CALLBACK(on_option), NULL);
    gtk_box_append(GTK_BOX(seg), b);
  }
  gtk_box_append(GTK_BOX(col), seg);
  return col;
}

static void build_settings(void) {
  static char digits_label[32];
  if (lay && lay->digits) {
    g_autofree char *nat = g_utf8_substring(lay->digits, 1, 4);
    g_snprintf(digits_label, sizeof digits_label, "=%s", nat);
  } else {
    g_strlcpy(digits_label, "=123", sizeof digits_label);
  }
  const SetRow rows[] = {
    { "key_size", "settings.size", { "48", "56", "68", "80" }, { "", "", "", "" } },
    { "theme", "settings.look", { "auto", "light", "dark", "contrast" },
      { "look.auto", "look.light", "look.dark", "look.contrast" } },
    { "mode", "settings.typing", { "touch", "dwell", "scan" }, { "typing.touch", "typing.dwell", "typing.scan" } },
    { "dwell_ms", "settings.dwell", { "600", "1000", "1600" }, { "time.short", "time.medium", "time.long" } },
    { "scan", "settings.scan", { "one", "two" }, { "scan.one", "scan.two" } },
    { "scan_ms", "settings.speed", { "2000", "1400", "900" }, { "speed.slow", "speed.medium", "speed.fast" } },
    { "sound", "settings.sound", { "true", "false" }, { "on", "off" } },
    { "haptic", "settings.vibrate", { "true", "false" }, { "on", "off" } },
    { "number_row", "settings.numrow", { "true", "false" }, { "on", "off" } },
    { "native_digits", "settings.digits", { "false", "true" }, { "=123", digits_label } },
    { "auto_show", "settings.auto", { "touch", "always", "never" }, { "auto.touch", "auto.always", "auto.never" } },
    { "position", "settings.position", { "bottom", "top" }, { "position.bottom", "position.top" } },
  };
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(settings_page))) gtk_box_remove(GTK_BOX(settings_page), c);
  GtkWidget *grid = gtk_grid_new();
  gtk_grid_set_column_spacing(GTK_GRID(grid), 20);
  gtk_grid_set_row_spacing(GTK_GRID(grid), 12);
  gtk_grid_set_column_homogeneous(GTK_GRID(grid), TRUE);
  int cols = monitor_width() >= 1280 ? 3 : 2;
  int n = 0;
  Settings *s = settings();
  for (guint i = 0; i < G_N_ELEMENTS(rows); i++) {
    const SetRow *r = &rows[i];
    if (!strcmp(r->key, "native_digits") && !(lay && lay->digits)) continue;
    gboolean sens = TRUE;
    if (!strcmp(r->key, "dwell_ms")) sens = !strcmp(s->mode, "dwell");
    if (!strcmp(r->key, "scan")) sens = !strcmp(s->mode, "scan");
    if (!strcmp(r->key, "scan_ms")) sens = !strcmp(s->mode, "scan") && !strcmp(s->scan, "one");
    gtk_grid_attach(GTK_GRID(grid), seg_row(r, sens), n % cols, n / cols, 1, 1);
    n++;
  }
  gtk_widget_set_size_request(grid, MIN(monitor_width() - 48, 1240), -1);
  gtk_widget_set_halign(grid, GTK_ALIGN_CENTER);
  gtk_widget_set_margin_top(grid, 4);
  gtk_widget_set_margin_bottom(grid, 6);
  gtk_box_append(GTK_BOX(settings_page), grid);
  fit_scroll(settings_scroll, settings_page);
}

/* ---------------------------------------------------------------- language picker */
static void on_lang_tile(GtkButton *b, gpointer d) {
  (void)d;
  const char *code = g_object_get_data(G_OBJECT(b), "lang");
  g_autofree char *id = layout_preferred(code);
  if (id) kbd_set_layout(id, TRUE);
  show_page("main");
}

static void on_style(GtkButton *b, gpointer d) {
  (void)d;
  const char *id = g_object_get_data(G_OBJECT(b), "layout");
  kbd_set_layout(id, TRUE);
  show_page("main");
}

static void build_picker(void) {
  GtkWidget *c;
  while ((c = gtk_widget_get_first_child(picker_page))) gtk_box_remove(GTK_BOX(picker_page), c);
  GPtrArray *ls = langs();
  if (!ls) return;
  int width = MIN(monitor_width() - 48, 1100);
  int per = 4;
  GtkWidget *rowbox = NULL;
  for (guint i = 0; i < ls->len; i++) {
    Lang *lg = ls->pdata[i];
    if (i % per == 0) {
      rowbox = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
      gtk_box_set_homogeneous(GTK_BOX(rowbox), TRUE);
      gtk_widget_set_size_request(rowbox, width, -1);
      gtk_widget_set_halign(rowbox, GTK_ALIGN_CENTER);
      g_object_set_data(G_OBJECT(rowbox), "scan-row", GINT_TO_POINTER(1));
      gtk_box_append(GTK_BOX(picker_page), rowbox);
    }
    GtkWidget *b = gtk_button_new();
    gtk_widget_add_css_class(b, "lang-tile");
    set_class(b, "on", lay && !strcmp(lay->lang, lg->code));
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_valign(box, GTK_ALIGN_CENTER);
    GtkWidget *name = gtk_label_new(lg->name);
    gtk_widget_add_css_class(name, "name");
    if (lg->script) gtk_widget_add_css_class(name, lg->script);
    gtk_box_append(GTK_BOX(box), name);
    Layout *first = lg->layouts->len ? layout_get(lg->layouts->pdata[0]) : NULL;
    GtkWidget *sample = gtk_label_new(first && first->letters ? first->letters : "");
    gtk_widget_add_css_class(sample, "sample");
    if (lg->script) gtk_widget_add_css_class(sample, lg->script);
    gtk_box_append(GTK_BOX(box), sample);
    gtk_button_set_child(GTK_BUTTON(b), box);
    access_attach(b);
    g_object_set_data_full(G_OBJECT(b), "lang", g_strdup(lg->code), g_free);
    g_object_set_data_full(G_OBJECT(b), "osk-id", g_strdup_printf("lang:%s", lg->code), g_free);
    gtk_accessible_update_property(GTK_ACCESSIBLE(b), GTK_ACCESSIBLE_PROPERTY_LABEL, lg->name, -1);
    g_signal_connect(b, "clicked", G_CALLBACK(on_lang_tile), NULL);
    gtk_box_append(GTK_BOX(rowbox), b);
  }
  /* The keyboard for the current language: easy or InScript. */
  Lang *cur = lay ? lang_get(lay->lang) : NULL;
  if (cur && cur->layouts->len > 1) {
    GtkWidget *col = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_halign(col, GTK_ALIGN_CENTER);
    gtk_widget_set_margin_top(col, 6);
    GtkWidget *l = gtk_label_new(tr("picker.style"));
    gtk_widget_add_css_class(l, "set-label");
    gtk_label_set_xalign(GTK_LABEL(l), 0);
    gtk_box_append(GTK_BOX(col), l);
    GtkWidget *seg = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
    gtk_widget_add_css_class(seg, "seg");
    gtk_box_set_homogeneous(GTK_BOX(seg), TRUE);
    gtk_widget_set_size_request(seg, 420, -1);
    g_object_set_data(G_OBJECT(seg), "scan-row", GINT_TO_POINTER(1));
    for (guint i = 0; i < cur->layouts->len; i++) {
      Layout *l2 = layout_get(cur->layouts->pdata[i]);
      if (!l2) continue;
      g_autofree char *sk = g_strdup_printf("style.%s", l2->style);
      GtkWidget *b = gtk_button_new_with_label(tr(sk));
      set_class(b, "on", l2 == lay);
      access_attach(b);
      g_object_set_data_full(G_OBJECT(b), "layout", g_strdup(l2->id), g_free);
      g_object_set_data_full(G_OBJECT(b), "osk-id", g_strdup_printf("style:%s", l2->id), g_free);
      g_signal_connect(b, "clicked", G_CALLBACK(on_style), NULL);
      gtk_box_append(GTK_BOX(seg), b);
    }
    gtk_box_append(GTK_BOX(col), seg);
    gtk_box_append(GTK_BOX(picker_page), col);
  }
  fit_scroll(picker_scroll, picker_page);
}


void kbd_open_settings(void) {
  build_settings();
  gtk_stack_set_visible_child_name(GTK_STACK(pages), "settings");
  update_bar();
  access_page_changed();
}

void kbd_open_picker(void) {
  build_picker();
  gtk_stack_set_visible_child_name(GTK_STACK(pages), "picker");
  update_bar();
  access_page_changed();
}

/* ---------------------------------------------------------------- theme */
static char *desktop_theme(void) {
  const char *env = g_getenv("KHOJ_DESKTOP_THEME");
  if (env && *env) return g_strdup(env);
  g_autofree char *p = g_build_filename(g_get_user_config_dir(), "khoj-desktop", "settings.ini", NULL);
  GKeyFile *k = g_key_file_new();
  char *t = g_key_file_load_from_file(k, p, G_KEY_FILE_NONE, NULL) ? g_key_file_get_string(k, "desktop", "theme", NULL)
                                                                    : NULL;
  g_key_file_unref(k);
  return t ? t : g_strdup("light");
}

void kbd_apply_theme(void) {
  const char *t = settings()->theme;
  g_autofree char *dt = NULL;
  if (!strcmp(t, "auto")) {
    dt = desktop_theme();
    t = contrast ? "contrast" : (!strcmp(dt, "dark") ? "dark" : "light");
  }
  g_strlcpy(theme_in_use, t, sizeof theme_in_use);
  g_autofree char *file = g_strdup_printf("osk-%s.css", t);
  g_autofree char *path = g_build_filename(osk_data_dir(), "theme", file, NULL);
  gtk_css_provider_load_from_path(theme_css, path);
  g_object_set(gtk_settings_get_default(), "gtk-application-prefer-dark-theme", strcmp(t, "light") != 0, NULL);
}

static void got_a11y(int status, const char *body, gpointer d) {
  (void)d;
  if (status != 200) return;
  g_autoptr(JsonParser) p = json_parser_new();
  if (!json_parser_load_from_data(p, body, -1, NULL)) return;
  JsonNode *r = json_parser_get_root(p);
  if (!JSON_NODE_HOLDS_OBJECT(r)) return;
  gboolean c = json_object_get_boolean_member_with_default(json_node_get_object(r), "contrast", FALSE);
  if (c != contrast) { contrast = c; kbd_apply_theme(); }
}

static void on_desktop_settings(GFileMonitor *m, GFile *f, GFile *o, GFileMonitorEvent e, gpointer d) {
  (void)m; (void)f; (void)o; (void)d;
  if (e == G_FILE_MONITOR_EVENT_CHANGES_DONE_HINT || e == G_FILE_MONITOR_EVENT_CREATED ||
      e == G_FILE_MONITOR_EVENT_RENAMED || e == G_FILE_MONITOR_EVENT_MOVED_IN)
    kbd_apply_theme();
}

/* ---------------------------------------------------------------- showing and hiding */
static gboolean auto_on(void) {
  const char *a = settings()->auto_show;
  return !strcmp(a, "always") || (!strcmp(a, "touch") && osk_has_touch());
}

static void publish_state(void) {
  const char *rt = g_get_user_runtime_dir();
  g_autofree char *s = g_strdup_printf("visible=%d\nauto=%d\nlayout=%s\nlanguage=%s\n", shown, auto_on(),
                                       lay ? lay->id : "", lay ? lay->lang : "");
  if (!g_strcmp0(s, state_sig)) return;
  g_free(state_sig);
  state_sig = g_strdup(s);
  g_autofree char *p = g_build_filename(rt, "khoj-osk.state", NULL);
  g_file_set_contents(p, s, -1, NULL);
  /* The taskbar button and the quick-settings tile follow (desktop/shell/osk.c). */
  g_autofree char *shell = g_find_program_in_path("khoj-shell");
  if (shell) {
    char *argv[] = { shell, "--cmd", "osk", NULL };
    g_spawn_async(NULL, argv, NULL, G_SPAWN_STDOUT_TO_DEV_NULL | G_SPAWN_STDERR_TO_DEV_NULL, NULL, NULL, NULL, NULL);
  }
}

void kbd_publish(void) { publish_state(); }

void kbd_position_changed(void) {
  if (!win) return;
  gboolean top = !strcmp(settings()->position, "top");
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_TOP, top);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_BOTTOM, !top);
  set_class(root, "top", top);
  if (settings_page && !strcmp(visible_page_name(), "settings")) build_settings();
  access_page_changed();
}

void kbd_show(gboolean manual) {
  if (hide_id) { g_source_remove(hide_id); hide_id = 0; }
  if (!shown) {
    if (!strcmp(settings()->theme, "auto")) kbd_apply_theme();   /* the desktop's theme may have changed meanwhile */
    /* The screen may have changed (or was not known when the keys were built): the 55% limit holds when shown. */
    if (monitor_width() != built_width || key_h() != built_h) kbd_rebuild();
    kbd_position_changed();
    gtk_window_present(win);
    shown = TRUE;
    by_auto = !manual;
    http_get(8730, "/api/system/a11y", got_a11y, NULL);
  } else if (manual) {
    by_auto = FALSE;
  }
  publish_state();
  access_mode_changed();
  access_page_changed();
}

void kbd_hide(void) {
  if (hide_id) { g_source_remove(hide_id); hide_id = 0; }
  if (!shown) return;
  gtk_widget_set_visible(GTK_WIDGET(win), FALSE);
  shown = FALSE;
  if (strcmp(visible_page_name(), "keys")) show_page(page_id ? page_id : "main");
  if (restore_layout) { g_autofree char *r = restore_layout; restore_layout = NULL; kbd_set_layout(r, FALSE); }
  publish_state();
  access_mode_changed();
}

void kbd_toggle(void) { if (shown) kbd_hide(); else kbd_show(TRUE); }

static gboolean hide_later(gpointer d) {
  (void)d;
  hide_id = 0;
  kbd_hide();
  return G_SOURCE_REMOVE;
}

void kbd_focus(guint32 flags) {
  gboolean was = (fflags & F_FOCUSED) != 0;
  fflags = flags;
  if (!(flags & F_FOCUSED)) {
    if (was) reset_state();
    if (shown && by_auto && !hide_id) hide_id = g_timeout_add(400, hide_later, NULL);
    refresh();
    return;
  }
  if (hide_id) { g_source_remove(hide_id); hide_id = 0; }
  reset_state();
  if (restore_layout && !(flags & (F_EMAIL | F_URL))) {
    g_autofree char *r = restore_layout;
    restore_layout = NULL;
    kbd_set_layout(r, FALSE);
  }
  /* Email and web addresses are typed in English letters. */
  if ((flags & (F_EMAIL | F_URL)) && lay && strcmp(lay->lang, "en") && !restore_layout) {
    restore_layout = g_strdup(lay->id);
    kbd_set_layout("en", FALSE);
  }
  if (flags & F_NUMBER) show_page("sym");
  if (!shown && auto_on() && !(flags & F_NOOSK)) kbd_show(FALSE);
  refresh();
}

void kbd_input_method(const char *im) {
  /* The keyboard shows what Fcitx5 types: the shell picks the method (by sound or InScript, or English with
   * Ctrl+Space), and a language change on its own only changes the keyboard's look. */
  if (!im || (lay && lay->im && !strcmp(lay->im, im))) return;
  const char *id = layout_for_im(im);
  /* In an email or web address box the keyboard stays English: the method's layout is the one to go back to. */
  if ((fflags & F_FOCUSED) && (fflags & (F_EMAIL | F_URL))) {
    if (id && strcmp(id, "en")) { g_free(restore_layout); restore_layout = g_strdup(id); }
    if (lay && strcmp(lay->lang, "en")) kbd_set_layout("en", FALSE);
    return;
  }
  if (id && (!lay || strcmp(lay->id, id))) {
    g_message("input method %s: layout %s", im, id);
    kbd_set_layout(id, FALSE);
  }
}

/* ---------------------------------------------------------------- layouts */
static void remember_style(Layout *l) {
  if (!l || !strcmp(l->lang, "en")) return;
  GString *s = g_string_new(NULL);
  g_auto(GStrv) parts = g_strsplit(settings()->styles ? settings()->styles : "", ",", -1);
  for (int i = 0; parts[i]; i++) {
    g_autofree char *mine = g_strdup_printf("%s=", l->lang);
    if (!*parts[i] || g_str_has_prefix(parts[i], mine)) continue;
    g_string_append_printf(s, "%s%s", s->len ? "," : "", parts[i]);
  }
  g_string_append_printf(s, "%s%s=%s", s->len ? "," : "", l->lang, l->style);
  g_free(settings()->styles);
  settings()->styles = g_string_free(s, FALSE);
}

gboolean kbd_set_layout(const char *id, gboolean from_user) {
  Layout *l = layout_get(id);
  if (!l) return FALSE;
  if (lay != l) {
    if (lay) { g_free(settings()->prev_layout); settings()->prev_layout = g_strdup(lay->id); }
    lay = l;
    g_free(settings()->layout);
    settings()->layout = g_strdup(l->id);
    shift = 0;
    reset_state();
    g_free(page_id);
    page_id = g_strdup("main");
    kbd_rebuild();
  }
  if (from_user) {
    remember_style(l);
    if (l->im) backend_set_im(l->im);
  }
  settings_save();
  publish_state();
  return TRUE;
}

void kbd_set_ui_lang(const char *code) {
  gboolean changed = g_strcmp0(code, ui_lang()) != 0;
  i18n_load(code);
  if (changed || !lay) {
    g_autofree char *id = layout_preferred(ui_lang());
    if (id && (!lay || strcmp(lay->lang, ui_lang()))) { kbd_set_layout(id, FALSE); return; }
  }
  kbd_rebuild();
}

void kbd_rebuild(void) {
  if (!win) return;
  fit_window();
  load_metrics();
  const char *vis = visible_page_name();
  g_autofree char *keep = g_strdup(vis);
  build_keys();
  bar_tips(bar);
  GtkWidget *done_l = g_object_get_data(G_OBJECT(bar_page), "done-label");
  gtk_label_set_text(GTK_LABEL(done_l), tr("bar.done"));
  if (!strcmp(keep, "settings")) build_settings();
  else if (!strcmp(keep, "picker")) build_picker();
  refresh();
  access_page_changed();
}

gboolean kbd_press(const char *id) {
  GPtrArray *groups = access_groups();
  gboolean found = FALSE;
  for (guint i = 0; i < groups->len && !found; i++) {
    GPtrArray *g = groups->pdata[i];
    for (guint j = 0; j < g->len && !found; j++) {
      GtkWidget *b = g->pdata[j];
      if (!g_strcmp0(g_object_get_data(G_OBJECT(b), "osk-id"), id)) {
        press_flash(b);
        g_signal_emit_by_name(b, "clicked");
        found = TRUE;
      }
    }
  }
  g_ptr_array_unref(groups);
  return found;
}

/* ---------------------------------------------------------------- reports (khoj-osk --cmd state | geometry) */
char *kbd_state_json(void) {
  g_autoptr(JsonBuilder) b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "visible"); json_builder_add_boolean_value(b, shown);
  json_builder_set_member_name(b, "auto"); json_builder_add_boolean_value(b, auto_on());
  json_builder_set_member_name(b, "shown_by"); json_builder_add_string_value(b, shown ? (by_auto ? "focus" : "student") : "");
  json_builder_set_member_name(b, "layout"); json_builder_add_string_value(b, lay ? lay->id : "");
  json_builder_set_member_name(b, "page"); json_builder_add_string_value(b, kbd_page());
  json_builder_set_member_name(b, "ui_lang"); json_builder_add_string_value(b, ui_lang());
  json_builder_set_member_name(b, "backend"); json_builder_add_string_value(b, backend_ime() ? "fcitx5" : "virtual-keyboard");
  json_builder_set_member_name(b, "im"); json_builder_add_string_value(b, backend_im());
  /* The hint under the toolbar, and whether it had to be cut short (ellipsized) to fit. */
  json_builder_set_member_name(b, "hint");
  json_builder_add_string_value(b, b_hint ? gtk_label_get_text(GTK_LABEL(b_hint)) : "");
  json_builder_set_member_name(b, "hint_cut");
  json_builder_add_boolean_value(b, b_hint && pango_layout_is_ellipsized(gtk_label_get_layout(GTK_LABEL(b_hint))));
  json_builder_set_member_name(b, "focused"); json_builder_add_boolean_value(b, (fflags & F_FOCUSED) != 0);
  json_builder_set_member_name(b, "flags"); json_builder_add_int_value(b, fflags);
  json_builder_set_member_name(b, "letter"); json_builder_add_string_value(b, cluster->str);
  json_builder_set_member_name(b, "next"); json_builder_add_string_value(b, tstate == ST_CONS ? "sign" : tstate == ST_JOIN ? "join" : "");
  json_builder_set_member_name(b, "mode"); json_builder_add_string_value(b, settings()->mode);
  json_builder_set_member_name(b, "theme"); json_builder_add_string_value(b, theme_in_use);
  json_builder_set_member_name(b, "shift"); json_builder_add_int_value(b, shift);
  json_builder_set_member_name(b, "native_digits"); json_builder_add_boolean_value(b, settings()->native_digits);
  json_builder_set_member_name(b, "number_row"); json_builder_add_boolean_value(b, settings()->number_row);
  json_builder_set_member_name(b, "pointer");
  json_builder_begin_array(b);
  if (ptr_x >= 0) { json_builder_add_int_value(b, (gint64)ptr_x); json_builder_add_int_value(b, (gint64)ptr_y); }
  json_builder_end_array(b);
  json_builder_set_member_name(b, "position"); json_builder_add_string_value(b, settings()->position);
  json_builder_set_member_name(b, "width"); json_builder_add_int_value(b, shown ? gtk_widget_get_width(GTK_WIDGET(win)) : 0);
  json_builder_set_member_name(b, "height"); json_builder_add_int_value(b, shown ? gtk_widget_get_height(GTK_WIDGET(win)) : 0);
  json_builder_end_object(b);
  g_autoptr(JsonNode) n = json_builder_get_root(b);
  return json_to_string(n, FALSE);
}

char *kbd_geometry_json(void) {
  g_autoptr(JsonBuilder) b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "width"); json_builder_add_int_value(b, gtk_widget_get_width(GTK_WIDGET(win)));
  json_builder_set_member_name(b, "height"); json_builder_add_int_value(b, gtk_widget_get_height(GTK_WIDGET(win)));
  json_builder_set_member_name(b, "position"); json_builder_add_string_value(b, settings()->position);
  json_builder_set_member_name(b, "keys");
  json_builder_begin_array(b);
  GPtrArray *groups = access_groups();
  for (guint i = 0; i < groups->len; i++) {
    GPtrArray *g = groups->pdata[i];
    for (guint j = 0; j < g->len; j++) {
      GtkWidget *w = g->pdata[j];
      graphene_rect_t r;
      if (!gtk_widget_compute_bounds(w, GTK_WIDGET(win), &r)) continue;
      json_builder_begin_object(b);
      json_builder_set_member_name(b, "id");
      json_builder_add_string_value(b, g_object_get_data(G_OBJECT(w), "osk-id") ? g_object_get_data(G_OBJECT(w), "osk-id") : "");
      json_builder_set_member_name(b, "x"); json_builder_add_int_value(b, (gint64)r.origin.x);
      json_builder_set_member_name(b, "y"); json_builder_add_int_value(b, (gint64)r.origin.y);
      json_builder_set_member_name(b, "w"); json_builder_add_int_value(b, (gint64)r.size.width);
      json_builder_set_member_name(b, "h"); json_builder_add_int_value(b, (gint64)r.size.height);
      json_builder_set_member_name(b, "g"); json_builder_add_int_value(b, i);
      json_builder_set_member_name(b, "i"); json_builder_add_int_value(b, j);
      json_builder_end_object(b);
    }
  }
  g_ptr_array_unref(groups);
  json_builder_end_array(b);
  json_builder_end_object(b);
  g_autoptr(JsonNode) n = json_builder_get_root(b);
  return json_to_string(n, FALSE);
}

/* ---------------------------------------------------------------- setup */
static void on_motion(GtkEventControllerMotion *m, double x, double y, gpointer d) {
  (void)m; (void)d;
  ptr_x = x; ptr_y = y;
}
static void on_motion_leave(GtkEventControllerMotion *m, gpointer d) {
  (void)m; (void)d;
  ptr_x = ptr_y = -1;
}

static void on_switch_click(GtkGestureClick *g, int n, double x, double y, gpointer d) {
  (void)n; (void)x; (void)y; (void)d;
  if (strcmp(settings()->mode, "scan")) return;
  /* While scanning, a click or tap anywhere on the keyboard is the switch. */
  gtk_gesture_set_state(GTK_GESTURE(g), GTK_EVENT_SEQUENCE_CLAIMED);
  access_switch("select");
}

/* The screen changed size (another resolution, a projector): build the keys again for its width and height now,
 * not at the next show, so nothing runs off the edge while the keyboard is open. */
static gboolean geometry_idle(gpointer d) {
  (void)d;
  if (win && (monitor_width() != built_width || key_h() != built_h)) {
    g_message("screen %d px wide: keys rebuilt", monitor_width());
    kbd_rebuild();
  }
  return G_SOURCE_REMOVE;
}
static void geometry_changed(GObject *o, GParamSpec *ps, gpointer d) { (void)o; (void)ps; (void)d; g_idle_add(geometry_idle, NULL); }
static void watch_monitors(GListModel *m, guint pos, guint removed, guint added, gpointer d) {
  (void)removed; (void)d;
  for (guint i = pos; i < pos + added; i++) {
    GdkMonitor *mon = g_list_model_get_item(m, i);
    g_signal_connect(mon, "notify::geometry", G_CALLBACK(geometry_changed), NULL);
    g_object_unref(mon);
  }
  g_idle_add(geometry_idle, NULL);
}

void kbd_init(void) {
  cluster = g_string_new(NULL);
  theme_css = gtk_css_provider_new();
  metric_css = gtk_css_provider_new();
  GdkDisplay *d = gdk_display_get_default();
  gtk_style_context_add_provider_for_display(d, GTK_STYLE_PROVIDER(theme_css), GTK_STYLE_PROVIDER_PRIORITY_USER + 10);
  gtk_style_context_add_provider_for_display(d, GTK_STYLE_PROVIDER(metric_css), GTK_STYLE_PROVIDER_PRIORITY_USER + 11);
  kbd_apply_theme();

  win = GTK_WINDOW(gtk_window_new());
  gtk_application_add_window(GTK_APPLICATION(g_application_get_default()), win);
  gtk_window_set_title(win, "Khoj on-screen keyboard");
  gtk_layer_init_for_window(win);
  GListModel *mons = gdk_display_get_monitors(gdk_display_get_default());
  g_signal_connect(mons, "items-changed", G_CALLBACK(watch_monitors), NULL);
  watch_monitors(mons, 0, 0, g_list_model_get_n_items(mons), NULL);
  gtk_layer_set_namespace(win, "khoj-osk");
  gtk_layer_set_layer(win, GTK_LAYER_SHELL_LAYER_TOP);
  gtk_layer_set_keyboard_mode(win, GTK_LAYER_SHELL_KEYBOARD_MODE_NONE);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_LEFT, TRUE);
  gtk_layer_set_anchor(win, GTK_LAYER_SHELL_EDGE_RIGHT, TRUE);
  gtk_layer_auto_exclusive_zone_enable(win);
  gtk_widget_add_css_class(GTK_WIDGET(win), "osk-win");

  root = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(root, "osk");
  build_bar();
  gtk_box_append(GTK_BOX(root), bar);
  pages = gtk_stack_new();
  /* Each page takes only its own size: a hidden Settings page must not hold the keyboard wider than a small screen. */
  gtk_stack_set_vhomogeneous(GTK_STACK(pages), FALSE);
  gtk_stack_set_hhomogeneous(GTK_STACK(pages), FALSE);
  gtk_stack_set_transition_type(GTK_STACK(pages), GTK_STACK_TRANSITION_TYPE_NONE);
  keys_stack = gtk_stack_new();
  gtk_stack_set_vhomogeneous(GTK_STACK(keys_stack), FALSE);
  gtk_stack_set_hhomogeneous(GTK_STACK(keys_stack), FALSE);
  gtk_stack_add_named(GTK_STACK(pages), keys_stack, "keys");
  settings_page = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  /* Settings scroll on a short screen (1024x600): the keyboard keeps to its 55% on every page. */
  settings_scroll = gtk_scrolled_window_new();
  gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(settings_scroll), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
  gtk_scrolled_window_set_propagate_natural_height(GTK_SCROLLED_WINDOW(settings_scroll), TRUE);
  gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(settings_scroll), settings_page);
  gtk_stack_add_named(GTK_STACK(pages), settings_scroll, "settings");
  picker_page = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
  gtk_widget_set_margin_top(picker_page, 4);
  gtk_widget_set_margin_bottom(picker_page, 6);
  picker_scroll = gtk_scrolled_window_new();
  gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(picker_scroll), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
  gtk_scrolled_window_set_propagate_natural_height(GTK_SCROLLED_WINDOW(picker_scroll), TRUE);
  gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(picker_scroll), picker_page);
  gtk_stack_add_named(GTK_STACK(pages), picker_scroll, "picker");
  /* A window keeps its height when its content gets shorter (back from Settings, symbols to letters): make it fit
   * the page shown, so no empty band stays under the keys. */
  g_signal_connect(pages, "notify::visible-child", G_CALLBACK(fit_cb), NULL);
  g_signal_connect(keys_stack, "notify::visible-child", G_CALLBACK(fit_cb), NULL);
  gtk_box_append(GTK_BOX(root), pages);
  gtk_window_set_child(win, root);
  gtk_accessible_update_property(GTK_ACCESSIBLE(win), GTK_ACCESSIBLE_PROPERTY_LABEL, tr("osk.title"), -1);

  GtkGesture *g = gtk_gesture_click_new();
  gtk_gesture_single_set_button(GTK_GESTURE_SINGLE(g), 0);
  gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(g), GTK_PHASE_CAPTURE);
  g_signal_connect(g, "pressed", G_CALLBACK(on_switch_click), NULL);
  gtk_widget_add_controller(root, GTK_EVENT_CONTROLLER(g));
  GtkEventController *mo = gtk_event_controller_motion_new();
  g_signal_connect(mo, "enter", G_CALLBACK(on_motion), NULL);
  g_signal_connect(mo, "motion", G_CALLBACK(on_motion), NULL);
  g_signal_connect(mo, "leave", G_CALLBACK(on_motion_leave), NULL);
  gtk_widget_add_controller(root, mo);

  g_autofree char *ds = g_build_filename(g_get_user_config_dir(), "khoj-desktop", "settings.ini", NULL);
  GFile *f = g_file_new_for_path(ds);
  GFileMonitor *m = g_file_monitor_file(f, G_FILE_MONITOR_WATCH_MOVES, NULL, NULL);
  if (m) g_signal_connect(m, "changed", G_CALLBACK(on_desktop_settings), NULL);
  g_object_unref(f);

  Layout *l = layout_get(settings()->layout);
  if (!l) {
    g_autofree char *id = layout_preferred(ui_lang());
    l = layout_get(id);
  }
  if (!l) l = layout_get("en");
  lay = l;
  page_id = g_strdup("main");
  kbd_rebuild();
  kbd_position_changed();
  publish_state();
}
