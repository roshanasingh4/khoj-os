/* Language and typing. The language is the student's: khoj-shell keeps it (lang:<code>, settings.ini), Start and
 * the taskbar change at once and every app opened after that starts in it (LANG and LANGUAGE). Typing is lang/'s
 * Fcitx5 and follows the language (an English computer types Hindi): English, the language by sound (GoVarnam:
 * namaste, then Space, gives நமஸ்தே in Tamil) or its InScript layout; Ctrl+Space switches between English and the
 * way chosen here (settings.ini "typing_style", kept by khoj-shell). */
#include "ks.h"
#include <string.h>

/* docs/i18n.md: always this order, each in its own script. */
static const struct { const char *code, *own, *key; } LANGS[] = {
  { "en", "English", "lang.en" }, { "hi", "हिन्दी", "lang.hi" }, { "mr", "मराठी", "lang.mr" },
  { "bn", "বাংলা", "lang.bn" }, { "ta", "தமிழ்", "lang.ta" }, { "te", "తెలుగు", "lang.te" },
  { "gu", "ગુજરાતી", "lang.gu" }, { "kn", "ಕನ್ನಡ", "lang.kn" },
};
/* The same table as khoj-shell's (desktop/shell/main.c) and lang/'s Fcitx5 profile. */
static const struct { const char *code, *inscript, *word; } TYPING[] = {
  { "hi", "keyboard-in", "नमस्ते" },        { "mr", "keyboard-in-marathi", "नमस्ते" },
  { "gu", "keyboard-in-guj", "નમસ્તે" },     { "bn", "keyboard-in-ben_inscript", "নমস্তে" },
  { "kn", "keyboard-in-kan", "ನಮಸ್ತೆ" },     { "ta", "keyboard-in-tam", "நமஸ்தே" },
  { "te", "keyboard-in-tel", "నమస్తే" },
};
enum { IM_ENGLISH, IM_PHONETIC, IM_INSCRIPT, N_IMS };
static const char *const IM_WORDS[N_IMS] = { "english", "phonetic", "inscript" };

static guint typing_index(void) {
  for (guint i = 0; i < G_N_ELEMENTS(TYPING); i++)
    if (!strcmp(TYPING[i].code, ks_lang())) return i;
  return 0;   /* English: Hindi */
}
/* The typing language's name in the UI language: its own name when the UI is in it. */
static const char *typing_name(void) {
  const char *code = TYPING[typing_index()].code;
  for (guint i = 0; i < G_N_ELEMENTS(LANGS); i++)
    if (!strcmp(LANGS[i].code, code)) return !strcmp(code, ks_lang()) ? LANGS[i].own : T(LANGS[i].key);
  return code;
}
static char *TL(const char *key) { return TF(key, "lang", typing_name(), "word", TYPING[typing_index()].word, NULL); }

static GtkWidget *lang_checks[G_N_ELEMENTS(LANGS)], *im_checks[N_IMS], *g_typing, *typing_note;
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
  int which = GPOINTER_TO_INT(d);
  g_autofree char *cmd = g_strdup_printf("typing:%s", IM_WORDS[which]);
  if (ks_shell(cmd) || !ks_fcitx_running()) return;
  /* without the shell: the same, by hand */
  if (which != IM_ENGLISH) ks_ini_set("typing_style", IM_WORDS[which]);
  guint i = typing_index();
  const char *im = which == IM_ENGLISH ? NULL : which == IM_INSCRIPT ? TYPING[i].inscript : TYPING[i].code;
  const char *on[] = { "fcitx5-remote", "-s", im, NULL }, *off[] = { "fcitx5-remote", "-c", NULL };
  ks_spawn(im ? on : off);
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

  g_autofree char *desc = TL("typing.native_desc");
  g_typing = ks_group(p->box, "typing.title", NULL);
  adw_preferences_group_set_description(ADW_PREFERENCES_GROUP(g_typing), desc);
  const char *keys[N_IMS][2] = { { "typing.english", "typing.english_sub" },
                                 { "typing.native_phonetic", "typing.native_phonetic_sub" },
                                 { "typing.native_inscript", "typing.inscript_sub" } };
  GtkWidget *firstim = NULL;
  for (int i = 0; i < N_IMS; i++) {
    g_autofree char *title = TL(keys[i][0]), *sub = TL(keys[i][1]);
    GtkWidget *r = ks_row(g_typing, NULL, title, sub);
    GtkWidget *c = gtk_check_button_new();
    if (firstim) gtk_check_button_set_group(GTK_CHECK_BUTTON(c), GTK_CHECK_BUTTON(firstim));
    else firstim = c;
    gtk_widget_set_valign(c, GTK_ALIGN_CENTER);
    adw_action_row_add_prefix(ADW_ACTION_ROW(r), c);
    adw_action_row_set_activatable_widget(ADW_ACTION_ROW(r), c);
    g_signal_connect(c, "toggled", G_CALLBACK(pick_im), GINT_TO_POINTER(i));
    im_checks[i] = c;
  }
  GtkWidget *try = gtk_entry_new();
  g_object_set(try, "placeholder-text", T("typing.try_placeholder"), NULL);
  gtk_accessible_update_property(GTK_ACCESSIBLE(try), GTK_ACCESSIBLE_PROPERTY_LABEL, T("typing.try"), -1);
  gtk_widget_add_css_class(try, "ks-try");
  gtk_widget_set_name(try, "typing-try");   /* the app action focus:typing-try */
  g_autofree char *keys_line = TL("typing.native_keys");
  GtkWidget *tg = ks_group(p->box, "typing.try", NULL);
  adw_preferences_group_set_description(ADW_PREFERENCES_GROUP(tg), keys_line);
  adw_preferences_group_add(ADW_PREFERENCES_GROUP(tg), try);
  g_autofree char *missing = TL("typing.native_missing");
  typing_note = gtk_label_new(missing);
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
  g_autofree char *cur = ks_fcitx_running() ? ks_run(argv) : NULL;
  gboolean have = cur && *cur;
  gtk_widget_set_sensitive(g_typing, have);
  gtk_widget_set_visible(typing_note, !have);
  int sel = !have || !strcmp(cur, "keyboard-us") ? IM_ENGLISH : g_str_has_prefix(cur, "keyboard-in") ? IM_INSCRIPT : IM_PHONETIC;
  gtk_check_button_set_active(GTK_CHECK_BUTTON(im_checks[sel]), TRUE);
  updating = FALSE;
}
