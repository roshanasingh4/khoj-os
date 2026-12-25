/* Khoj Settings: the window (a sidebar of sections and the open page), the command line and the language.
 *   khoj-settings [--page=<id>] [--lang=<code>]
 * Pages: network bluetooth display sound language access updates family profiles about ("wifi" and "bluetooth" open
 * the network page; "parental" and "school" the family page). One window: a second start shows the first one. */
#include "ks.h"
#include <locale.h>
#include <stdio.h>
#include <string.h>

GtkWindow *ks_main_window;
AdwToastOverlay *ks_toasts;

static const KsSection sections[] = {
  { "network", "wifi", "nav.network", network_build, network_refresh },
  { "display", "monitor", "nav.display", display_build, display_refresh },
  { "sound", "volume", "nav.sound", sound_build, sound_refresh },
  { "language", "globe", "nav.language", language_build, language_refresh },
  { "access", "access", "nav.access", access_build, access_refresh },
  { "updates", "update", "nav.updates", updates_build, updates_refresh },
  { "family", "shield", "nav.family", family_build, family_refresh },
  { "profiles", "users", "nav.profiles", profiles_build, profiles_refresh },
  { "about", "info", "nav.about", about_build, about_refresh },
};
#define N_SECTIONS G_N_ELEMENTS(sections)

static AdwNavigationSplitView *split;
static AdwNavigationPage *content_page;
static GtkWidget *stack, *nav, *search, *nav_rows[N_SECTIONS], *nav_labels[N_SECTIONS], *built[N_SECTIONS];
static GtkWidget *who_name, *who_sub, *avatar;
static int current = -1;
static char *want_page;
static guint tick;
static GtkCssProvider *css;

static int section_index(const char *id) {
  if (!id) return -1;
  if (!strcmp(id, "wifi") || !strcmp(id, "bluetooth")) id = "network";
  if (!strcmp(id, "parental") || !strcmp(id, "school")) id = "family";
  if (!strcmp(id, "typing")) id = "language";
  if (!strcmp(id, "accessibility")) id = "access";
  for (guint i = 0; i < N_SECTIONS; i++)
    if (!strcmp(sections[i].id, id)) return (int)i;
  return -1;
}

static const char *family_title_key(void) {
  return !g_strcmp0(jstr(ks_state(), "mode", "home"), "school") ? "nav.school" : "nav.family";
}

static void show_index(int i) {
  if (i < 0 || i >= (int)N_SECTIONS) return;
  if (!built[i]) {
    built[i] = sections[i].build();
    gtk_stack_add_named(GTK_STACK(stack), built[i], sections[i].id);
  }
  current = i;
  gtk_stack_set_visible_child(GTK_STACK(stack), built[i]);
  const char *tk = i == section_index("family") ? family_title_key() : sections[i].title_key;
  adw_navigation_page_set_title(content_page, T(tk));
  if (gtk_list_box_get_selected_row(GTK_LIST_BOX(nav)) != GTK_LIST_BOX_ROW(nav_rows[i]))
    gtk_list_box_select_row(GTK_LIST_BOX(nav), GTK_LIST_BOX_ROW(nav_rows[i]));
  if (sections[i].refresh) sections[i].refresh();
}

void ks_show_page(const char *id) {
  if (!stack) return;
  if (!id) {   /* the same page again: drop it and build it afresh (after the PIN locks or unlocks) */
    if (current < 0) return;
    int i = current;
    if (built[i]) { gtk_stack_remove(GTK_STACK(stack), built[i]); built[i] = NULL; }
    show_index(i);
    return;
  }
  int i = section_index(id);
  if (i >= 0) {
    show_index(i);
    adw_navigation_split_view_set_show_content(split, TRUE);
  }
}

static void on_row(GtkListBox *box, GtkListBoxRow *row, gpointer d) {
  (void)box; (void)d;
  if (!row) return;
  for (guint i = 0; i < N_SECTIONS; i++)
    if (GTK_LIST_BOX_ROW(nav_rows[i]) == row && (int)i != current) show_index((int)i);
}

static void on_activate_row(GtkListBox *box, GtkListBoxRow *row, gpointer d) {
  (void)box; (void)row; (void)d;
  adw_navigation_split_view_set_show_content(split, TRUE);
}

/* "Find a setting": the sections whose name or words (nav.<id>.words, in this language and English) match. */
static gboolean nav_filter(GtkListBoxRow *row, gpointer d) {
  (void)d;
  const char *q = search ? gtk_editable_get_text(GTK_EDITABLE(search)) : "";
  if (!q || !*q) return TRUE;
  int i = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(row), "index"));
  g_autofree char *wk = g_strdup_printf("%s.words", sections[i].title_key);
  g_autofree char *hay = g_strdup_printf("%s %s %s %s", T(sections[i].title_key), T(wk), sections[i].id,
                                         i == section_index("family") ? T("nav.school") : "");
  g_autofree char *h = g_utf8_casefold(hay, -1), *n = g_utf8_casefold(q, -1);
  return strstr(h, n) != NULL;
}

static void on_search(GtkSearchEntry *e, gpointer d) {
  (void)e; (void)d;
  gtk_list_box_invalidate_filter(GTK_LIST_BOX(nav));
}

static void on_search_activate(GtkSearchEntry *e, gpointer d) {
  (void)e; (void)d;
  for (guint i = 0; i < N_SECTIONS; i++)
    if (gtk_widget_get_child_visible(nav_rows[i]) && nav_filter(GTK_LIST_BOX_ROW(nav_rows[i]), NULL)) {
      ks_show_page(sections[i].id);
      return;
    }
}

static void update_who(void) {
  JsonObject *s = ks_state();
  const char *name = jstr(s, "device_name", "");
  g_autofree char *p = NULL;
  /* The active profile, when family profiles are set up (/run/khoj/profile.json). */
  g_autofree char *raw = NULL;
  const char *pf = g_getenv("KHOJ_PROFILE_JSON");
  if (g_file_get_contents(pf && *pf ? pf : "/run/khoj/profile.json", &raw, NULL, NULL)) {
    JsonParser *jp = json_parser_new();
    if (json_parser_load_from_data(jp, raw, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(jp)))
      p = g_strdup(jstr(json_node_get_object(json_parser_get_root(jp)), "name", NULL));
    g_object_unref(jp);
  }
  const char *who = p && *p ? p : T("who.student");
  gtk_label_set_text(GTK_LABEL(who_name), who);
  adw_avatar_set_text(ADW_AVATAR(avatar), who);
  g_autofree char *sub = *name ? TF("who.on_device", "device", name, NULL) : g_strdup(T("who.this_computer"));
  gtk_label_set_text(GTK_LABEL(who_sub), sub);
  int fam = section_index("family");
  gtk_label_set_text(GTK_LABEL(nav_labels[fam]), T(family_title_key()));
}

static gboolean on_tick(gpointer d) {
  (void)d;
  if (current >= 0 && sections[current].refresh && gtk_widget_get_mapped(GTK_WIDGET(ks_main_window)))
    sections[current].refresh();
  ks_state_refresh(update_who);
  return G_SOURCE_CONTINUE;
}

/* The Khoj palette for the theme libadwaita shows now (khoj-light.css or khoj-dark.css, next to gtk.css), swapped
 * live: one stylesheet cannot pick colours by theme in GTK 4.18 (theme/gen-gtk-css.py). */
static GtkCssProvider *palette;
static char *theme_dir(void) {
  const char *g = g_getenv("KHOJ_GTK_CSS");
  return g && *g ? g_path_get_dirname(g) : g_strdup("/usr/share/khoj-os/core-apps/gtk-4.0");
}
static void load_palette(void) {
  g_autofree char *dir = theme_dir();
  gboolean dark = adw_style_manager_get_dark(adw_style_manager_get_default());
  g_autofree char *p = g_build_filename(dir, dark ? "khoj-dark.css" : "khoj-light.css", NULL);
  if (!g_file_test(p, G_FILE_TEST_EXISTS)) return;
  if (!palette) {
    palette = gtk_css_provider_new();
    gtk_style_context_add_provider_for_display(gdk_display_get_default(), GTK_STYLE_PROVIDER(palette),
                                               GTK_STYLE_PROVIDER_PRIORITY_USER + 1);
  }
  gtk_css_provider_load_from_path(palette, p);
}
static void on_dark(GObject *o, GParamSpec *ps, gpointer d) { (void)o; (void)ps; (void)d; load_palette(); }

static void load_css(void) {
  /* Shape and type from gtk.css too, also when the session hook did not link the user stylesheet (a test session). */
  g_autofree char *dir = theme_dir();
  g_autofree char *gp = g_build_filename(dir, "gtk.css", NULL);
  static gboolean once;
  if (!once && g_file_test(gp, G_FILE_TEST_EXISTS)) {
    GtkCssProvider *k = gtk_css_provider_new();
    gtk_css_provider_load_from_path(k, gp);
    gtk_style_context_add_provider_for_display(gdk_display_get_default(), GTK_STYLE_PROVIDER(k),
                                               GTK_STYLE_PROVIDER_PRIORITY_APPLICATION - 1);
  }
  if (!once) g_signal_connect(adw_style_manager_get_default(), "notify::dark", G_CALLBACK(on_dark), NULL);
  once = TRUE;
  load_palette();
  if (!css) {
    css = gtk_css_provider_new();
    gtk_style_context_add_provider_for_display(gdk_display_get_default(), GTK_STYLE_PROVIDER(css),
                                               GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
  }
  const char *sd = g_getenv("KHOJ_SETTINGS_DATA");
  g_autofree char *path = g_build_filename(sd && *sd ? sd : "/usr/share/khoj-os/core-apps/settings",
                                           "settings.css", NULL);
  gtk_css_provider_load_from_path(css, path);
}

static GtkWidget *build_sidebar(void) {
  GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(box, "ks-side");
  GtkWidget *who = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
  gtk_widget_add_css_class(who, "ks-who");
  avatar = adw_avatar_new(44, T("who.student"), TRUE);
  gtk_box_append(GTK_BOX(who), avatar);
  GtkWidget *wt = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(wt, GTK_ALIGN_CENTER);
  who_name = gtk_label_new(T("who.student"));
  gtk_widget_add_css_class(who_name, "ks-who-name");
  who_sub = gtk_label_new(T("who.this_computer"));
  gtk_widget_add_css_class(who_sub, "ks-sub");
  for (GtkWidget *l = who_name; l; l = l == who_name ? who_sub : NULL) {
    gtk_label_set_xalign(GTK_LABEL(l), 0);
    gtk_label_set_ellipsize(GTK_LABEL(l), PANGO_ELLIPSIZE_END);
    gtk_box_append(GTK_BOX(wt), l);
  }
  gtk_box_append(GTK_BOX(who), wt);
  gtk_box_append(GTK_BOX(box), who);

  search = gtk_search_entry_new();
  g_object_set(search, "placeholder-text", T("nav.find"), NULL);
  gtk_accessible_update_property(GTK_ACCESSIBLE(search), GTK_ACCESSIBLE_PROPERTY_LABEL, T("nav.find"), -1);
  gtk_widget_add_css_class(search, "ks-find");
  g_signal_connect(search, "search-changed", G_CALLBACK(on_search), NULL);
  g_signal_connect(search, "activate", G_CALLBACK(on_search_activate), NULL);
  gtk_box_append(GTK_BOX(box), search);

  nav = gtk_list_box_new();
  gtk_widget_add_css_class(nav, "navigation-sidebar");
  gtk_widget_add_css_class(nav, "ks-nav");
  gtk_list_box_set_selection_mode(GTK_LIST_BOX(nav), GTK_SELECTION_SINGLE);
  gtk_list_box_set_filter_func(GTK_LIST_BOX(nav), nav_filter, NULL, NULL);
  for (guint i = 0; i < N_SECTIONS; i++) {
    GtkWidget *row = gtk_list_box_row_new();
    GtkWidget *h = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 12);
    gtk_box_append(GTK_BOX(h), ks_icon(sections[i].icon, 20));
    nav_labels[i] = gtk_label_new(T(sections[i].title_key));
    gtk_label_set_xalign(GTK_LABEL(nav_labels[i]), 0);
    gtk_label_set_ellipsize(GTK_LABEL(nav_labels[i]), PANGO_ELLIPSIZE_END);
    gtk_box_append(GTK_BOX(h), nav_labels[i]);
    gtk_list_box_row_set_child(GTK_LIST_BOX_ROW(row), h);
    g_object_set_data(G_OBJECT(row), "index", GINT_TO_POINTER(i));
    gtk_list_box_append(GTK_LIST_BOX(nav), row);
    nav_rows[i] = row;
  }
  g_signal_connect(nav, "row-selected", G_CALLBACK(on_row), NULL);
  g_signal_connect(nav, "row-activated", G_CALLBACK(on_activate_row), NULL);
  GtkWidget *sc = gtk_scrolled_window_new();
  gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(sc), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
  gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(sc), nav);
  gtk_widget_set_vexpand(sc, TRUE);
  gtk_box_append(GTK_BOX(box), sc);
  return box;
}

/* The sidebar and the page area, inside the split view. Built again after a language change. */
static void build_content(void) {
  memset(built, 0, sizeof built);
  current = -1;
  gtk_window_set_title(ks_main_window, T("app.title"));
  GtkWidget *stv = adw_toolbar_view_new();
  GtkWidget *shb = adw_header_bar_new();
  adw_header_bar_set_show_end_title_buttons(ADW_HEADER_BAR(shb), FALSE);
  adw_toolbar_view_add_top_bar(ADW_TOOLBAR_VIEW(stv), shb);
  adw_toolbar_view_set_content(ADW_TOOLBAR_VIEW(stv), build_sidebar());
  adw_navigation_split_view_set_sidebar(split, adw_navigation_page_new(stv, T("app.title")));

  GtkWidget *ctv = adw_toolbar_view_new();
  GtkWidget *chb = adw_header_bar_new();
  adw_header_bar_set_show_title(ADW_HEADER_BAR(chb), FALSE);
  adw_toolbar_view_add_top_bar(ADW_TOOLBAR_VIEW(ctv), chb);
  stack = gtk_stack_new();
  gtk_stack_set_transition_type(GTK_STACK(stack), GTK_STACK_TRANSITION_TYPE_CROSSFADE);
  gtk_stack_set_transition_duration(GTK_STACK(stack), 120);
  adw_toolbar_view_set_content(ADW_TOOLBAR_VIEW(ctv), stack);
  content_page = adw_navigation_page_new(ctv, T("nav.network"));
  adw_navigation_split_view_set_content(split, content_page);

  int first = section_index(want_page);
  show_index(first >= 0 ? first : 0);
  update_who();
}

static void build_window(GtkApplication *app) {
  GtkWidget *win = adw_application_window_new(app);
  ks_main_window = GTK_WINDOW(win);
  gtk_window_set_default_size(GTK_WINDOW(win), 980, 640);
  /* Short enough for the space the on-screen keyboard leaves on a 1024x600 screen (about 220 px). */
  gtk_widget_set_size_request(win, 360, 200);
  /* Up to 1366x768 (the usual old laptop) the window is maximized, so the keyboard's exclusive zone makes it shorter
   * (labwc resizes only maximized windows) and the focused field can be scrolled into view above it (inview.c). */
  GListModel *mons = gdk_display_get_monitors(gdk_display_get_default());
  GdkMonitor *mon = g_list_model_get_n_items(mons) ? g_list_model_get_item(mons, 0) : NULL;
  if (mon) {
    GdkRectangle geo;
    gdk_monitor_get_geometry(mon, &geo);
    if (geo.width <= 1366 || geo.height <= 768) gtk_window_maximize(GTK_WINDOW(win));
    g_object_unref(mon);
  }
  ks_keep_field_in_view(GTK_WINDOW(win));
  gtk_window_set_icon_name(GTK_WINDOW(win), "in.khoj.Settings");
  GtkWidget *sv = adw_navigation_split_view_new();
  split = ADW_NAVIGATION_SPLIT_VIEW(sv);
  adw_navigation_split_view_set_min_sidebar_width(split, 248);
  adw_navigation_split_view_set_max_sidebar_width(split, 280);
  adw_navigation_split_view_set_sidebar_width_fraction(split, 0.27);
  GtkWidget *ov = adw_toast_overlay_new();
  ks_toasts = ADW_TOAST_OVERLAY(ov);
  adw_toast_overlay_set_child(ks_toasts, sv);
  adw_application_window_set_content(ADW_APPLICATION_WINDOW(win), ov);
  AdwBreakpoint *bp = adw_breakpoint_new(adw_breakpoint_condition_parse("max-width: 620sp"));
  adw_breakpoint_add_setters(bp, G_OBJECT(sv), "collapsed", TRUE, NULL);
  adw_application_window_add_breakpoint(ADW_APPLICATION_WINDOW(win), bp);
  build_content();
}

void ks_rebuild(void) {
  const char *id = current >= 0 ? sections[current].id : NULL;
  g_free(want_page);
  want_page = g_strdup(id);
  build_content();
}

/* The language: the student's choice (settings.ini, written by the shell or the Language page), else the device's
 * (policyd, set during setup), else the environment. --lang wins (CI screenshots). */
static const char *choose_lang(const char *arg) {
  static char buf[8];
  if (arg && *arg) return arg;
  g_autofree char *ini = ks_ini_get("lang");
  if (ini && *ini) { g_strlcpy(buf, ini, sizeof buf); return buf; }
  const char *k = g_getenv("KHOJ_LANG");
  if (k && *k) return k;
  const char *l = g_getenv("LANGUAGE");
  if (!l || !*l) l = g_getenv("LANG");
  if (l && *l) { g_strlcpy(buf, l, 3); return buf; }
  return "en";
}

/* App actions on the session bus (org.gtk.Actions at /in/khoj/Settings), for the shell and for CI:
 *   check-updates   the Software updates page, and "Check for updates" on it
 *   focus <what>    wifi-password:<ssid> (the Join dialog), pin-dialog (the PIN dialog), new-pin (Change the PIN,
 *                   with the PIN), or a field's name: pin (the PIN card), typing-try (Language & typing) */
static void act_check(GSimpleAction *a, GVariant *v, gpointer d) {
  (void)a; (void)v; (void)d;
  if (!ks_main_window) return;
  ks_show_page("updates");
  updates_check();
}
static void act_focus(GSimpleAction *a, GVariant *v, gpointer d) {
  (void)a; (void)d;
  if (!ks_main_window) return;
  const char *what = g_variant_get_string(v, NULL);
  if (g_str_has_prefix(what, "wifi-password:")) { ks_show_page("network"); network_ask_password(what + 14); }
  else if (!strcmp(what, "pin-dialog")) ks_pin_ask(NULL);
  else if (!strcmp(what, "new-pin")) family_change_pin();
  else ks_focus_named(what);
}

static int on_command_line(GApplication *app, GApplicationCommandLine *cl, gpointer d) {
  (void)d;
  int argc;
  g_auto(GStrv) argv = g_application_command_line_get_arguments(cl, &argc);
  const char *page = NULL, *lang_arg = NULL;
  for (int i = 1; i < argc; i++) {
    if (g_str_has_prefix(argv[i], "--page=")) page = argv[i] + 7;
    else if (g_str_has_prefix(argv[i], "--lang=")) lang_arg = argv[i] + 7;
    else if (!strcmp(argv[i], "--version")) { g_application_command_line_print(cl, "khoj-settings 1\n"); return 0; }
  }
  if (!ks_main_window) {
    ks_i18n_load(choose_lang(lang_arg));
    load_css();
    g_free(want_page);
    want_page = g_strdup(page);
    build_window(GTK_APPLICATION(app));
    if (!tick) tick = g_timeout_add_seconds(4, on_tick, NULL);
    ks_pin_from_env();
    ks_state_refresh(update_who);
  } else {
    if (lang_arg && strcmp(lang_arg, ks_lang())) { ks_i18n_load(lang_arg); ks_rebuild(); }
    if (page) ks_show_page(page);
  }
  gtk_window_present(ks_main_window);
  return 0;
}

int main(int argc, char **argv) {
  if (argc == 2 && !strcmp(argv[1], "--version")) {   /* without a display, for the image build */
    printf("khoj-settings 1 (libadwaita %u.%u.%u)\n", adw_get_major_version(), adw_get_minor_version(),
           adw_get_micro_version());
    return 0;
  }
  setlocale(LC_ALL, "");
  /* The same renderer choice as khoj-shell: predictable on PCs without a working GPU driver. */
  g_setenv("GSK_RENDERER", g_getenv("KHOJ_SETTINGS_RENDERER") ? g_getenv("KHOJ_SETTINGS_RENDERER") : "cairo", FALSE);
  AdwApplication *app = adw_application_new("in.khoj.Settings", G_APPLICATION_HANDLES_COMMAND_LINE);
  static const GActionEntry actions[] = {
    { .name = "check-updates", .activate = act_check },
    { .name = "focus", .activate = act_focus, .parameter_type = "s" },
  };
  g_action_map_add_action_entries(G_ACTION_MAP(app), actions, G_N_ELEMENTS(actions), NULL);
  g_signal_connect(app, "command-line", G_CALLBACK(on_command_line), NULL);
  int r = g_application_run(G_APPLICATION(app), argc, argv);
  g_object_unref(app);
  return r;
}
