/* Language and typing. The language is the student's: khoj-shell keeps it (lang:<code>, settings.ini), Start and
 * the taskbar change at once and every app opened after that starts in it (LANG and LANGUAGE). Typing is lang/'s
 * Fcitx5: English, Hindi phonetic (GoVarnam: namaste, then Space, gives नमस्ते) and Hindi InScript; Ctrl+Space
 * switches between English and the Hindi method chosen here. */
#include "ks.h"
#include <string.h>

/* docs/i18n.md: always this order, each in its own script. */
static const struct { const char *code, *own, *key; } LANGS[] = {
  { "en", "English", "lang.en" }, { "hi", "हिन्दी", "lang.hi" }, { "mr", "मराठी", "lang.mr" },
  { "bn", "বাংলা", "lang.bn" }, { "ta", "தமிழ்", "lang.ta" }, { "te", "తెలుగు", "lang.te" },
  { "gu", "ગુજરાતી", "lang.gu" }, { "kn", "ಕನ್ನಡ", "lang.kn" },
};
static const struct { const char *im, *title, *sub; } IMS[] = {
  { "keyboard-us", "typing.english", "typing.english_sub" },
  { "hi", "typing.phonetic", "typing.phonetic_sub" },
  { "keyboard-in", "typing.inscript", "typing.inscript_sub" },
};

static GtkWidget *lang_checks[G_N_ELEMENTS(LANGS)], *im_checks[G_N_ELEMENTS(IMS)], *g_typing, *typing_note;
static gboolean updating;

static gboolean rebuild_later(gpointer d) {
  ks_i18n_load(d);
  ks_rebuild();
  ks_toast(T("lang.changed"));
  return G_SOURCE_REMOVE;
}

static void pick_lang(GtkCheckButton *c, gpointer d) {
  if (updating || !gtk_check_button_get_active(c)) return;
  const char *code = d;
  if (!strcmp(code, ks_lang())) return;
  g_autofree char *cmd = g_strdup_printf("lang:%s", code);
  if (!ks_shell(cmd)) ks_ini_set("lang", code);
  g_idle_add(rebuild_later, (gpointer)code);   /* not while this button's signal runs: the page is rebuilt */
}

static void pick_im(GtkCheckButton *c, gpointer d) {
  if (updating || !gtk_check_button_get_active(c)) return;
  const char *im = d;
  if (strcmp(im, "keyboard-us")) ks_ini_set("typing_hindi", im);
  g_autofree char *cmd = g_strdup_printf("typing:%s", im);
  if (!ks_shell(cmd)) {
    const char *argv[] = { "fcitx5-remote", "-s", im, NULL };
    ks_spawn(argv);
  }
}

GtkWidget *language_build(void) {
  KsPage *p = ks_page_new("nav.language", NULL);
  GtkWidget *g = ks_group(p->box, "lang.title", "lang.desc");
  GtkWidget *first = NULL;
  for (guint i = 0; i < G_N_ELEMENTS(LANGS); i++) {
    GtkWidget *r = ks_row(g, NULL, LANGS[i].own, strcmp(LANGS[i].code, ks_lang()) ? T(LANGS[i].key) : NULL);
    GtkWidget *c = gtk_check_button_new();
    if (first) gtk_check_button_set_group(GTK_CHECK_BUTTON(c), GTK_CHECK_BUTTON(first));
    else first = c;
    gtk_widget_set_valign(c, GTK_ALIGN_CENTER);
    adw_action_row_add_prefix(ADW_ACTION_ROW(r), c);
    adw_action_row_set_activatable_widget(ADW_ACTION_ROW(r), c);
    gtk_widget_add_css_class(r, "ks-lang");
    g_signal_connect(c, "toggled", G_CALLBACK(pick_lang), (gpointer)LANGS[i].code);
    lang_checks[i] = c;
  }

  g_typing = ks_group(p->box, "typing.title", "typing.desc");
  GtkWidget *firstim = NULL;
  for (guint i = 0; i < G_N_ELEMENTS(IMS); i++) {
    GtkWidget *r = ks_row(g_typing, NULL, T(IMS[i].title), T(IMS[i].sub));
    GtkWidget *c = gtk_check_button_new();
    if (firstim) gtk_check_button_set_group(GTK_CHECK_BUTTON(c), GTK_CHECK_BUTTON(firstim));
    else firstim = c;
    gtk_widget_set_valign(c, GTK_ALIGN_CENTER);
    adw_action_row_add_prefix(ADW_ACTION_ROW(r), c);
    adw_action_row_set_activatable_widget(ADW_ACTION_ROW(r), c);
    g_signal_connect(c, "toggled", G_CALLBACK(pick_im), (gpointer)IMS[i].im);
    im_checks[i] = c;
  }
  GtkWidget *try = gtk_entry_new();
  g_object_set(try, "placeholder-text", T("typing.try_placeholder"), NULL);
  gtk_accessible_update_property(GTK_ACCESSIBLE(try), GTK_ACCESSIBLE_PROPERTY_LABEL, T("typing.try"), -1);
  gtk_widget_add_css_class(try, "ks-try");
  GtkWidget *tg = ks_group(p->box, "typing.try", "typing.keys");
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(tg), try);
  typing_note = gtk_label_new(T("typing.missing"));
  gtk_widget_add_css_class(typing_note, "ks-note");
  gtk_label_set_wrap(GTK_LABEL(typing_note), TRUE);
  gtk_label_set_xalign(GTK_LABEL(typing_note), 0);
  gtk_box_append(GTK_BOX(p->box), typing_note);
  return p->root;
}

void language_refresh(void) {
  updating = TRUE;
  for (guint i = 0; i < G_N_ELEMENTS(LANGS); i++)
    if (!strcmp(LANGS[i].code, ks_lang())) gtk_check_button_set_active(GTK_CHECK_BUTTON(lang_checks[i]), TRUE);
  const char *argv[] = { "fcitx5-remote", "-n", NULL };
  g_autofree char *cur = ks_run(argv);
  gboolean have = cur && *cur;
  gtk_widget_set_sensitive(g_typing, have);
  gtk_widget_set_visible(typing_note, !have);
  g_autofree char *pref = ks_ini_get("typing_hindi");
  const char *sel = have && strcmp(cur, "keyboard-us") ? cur : "keyboard-us";
  for (guint i = 0; i < G_N_ELEMENTS(IMS); i++)
    if (!strcmp(IMS[i].im, sel)) gtk_check_button_set_active(GTK_CHECK_BUTTON(im_checks[i]), TRUE);
  (void)pref;
  updating = FALSE;
}
