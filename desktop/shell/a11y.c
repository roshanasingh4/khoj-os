/* High contrast and large text, one setting for the whole computer (docs/contracts.md, the reader-mode section):
 * khoj-web's GET/PUT /api/system/a11y { "contrast": bool, "large": bool }, which the pages and the browser extension
 * follow too. The shell follows it with a high-contrast layer over its stylesheet and a 1.25 text scale. While
 * khoj-web has no such endpoint the choice is kept in ~/.config/khoj-shell/a11y.json and applies to the shell. */
#include "shell.h"
#include <json-glib/json-glib.h>

#define WEB_PORT 8730

static gboolean contrast, large, applied_contrast, applied_large, applied_dark, ever;
static GtkCssProvider *hc;

gboolean a11y_contrast(void) { return contrast; }
gboolean a11y_large(void) { return large; }

static char *local_file(void) { return g_build_filename(g_get_user_config_dir(), "khoj-shell", "a11y.json", NULL); }

static char *body(void) {
  return g_strdup_printf("{\"contrast\":%s,\"large\":%s}", contrast ? "true" : "false", large ? "true" : "false");
}

static void parse(const char *json) {
  JsonParser *p = json_parser_new();
  if (json_parser_load_from_data(p, json, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    JsonObject *o = json_node_get_object(json_parser_get_root(p));
    contrast = json_object_get_boolean_member_with_default(o, "contrast", contrast);
    large = json_object_get_boolean_member_with_default(o, "large", large);
  }
  g_object_unref(p);
}

/* Black on white (white on black in the dark theme), with 2 px outlines: every surface, every label. */
static void apply_contrast(void) {
  GdkDisplay *d = gdk_display_get_default();
  if (hc) { gtk_style_context_remove_provider_for_display(d, GTK_STYLE_PROVIDER(hc)); g_clear_object(&hc); }
  if (!contrast) return;
  const char *bg = shell_dark() ? "#000000" : "#FFFFFF", *ink = shell_dark() ? "#FFFFFF" : "#000000";
  g_autofree char *css = g_strdup_printf(
    ".sheet, .k-bar, .toast, .qt .face, .qs-time, .power-choice .disc, entry.k-search, entry.k-field"
    " { background: %1$s; color: %2$s; box-shadow: inset 0 0 0 2px %2$s; }\n"
    "label, image { color: %2$s; opacity: 1; }\n"
    ".qt.on .face { background: %2$s; color: %1$s; } .qt.on .face label, .qt.on .face image { color: %1$s; }\n"
    "button:focus-visible { outline: 3px solid %2$s; outline-offset: 2px; }\n"
    "button:hover { box-shadow: inset 0 0 0 2px %2$s; }\n",
    bg, ink);
  hc = gtk_css_provider_new();
  gtk_css_provider_load_from_string(hc, css);
  gtk_style_context_add_provider_for_display(d, GTK_STYLE_PROVIDER(hc), GTK_STYLE_PROVIDER_PRIORITY_USER + 10);
}

/* The GTK apps (core-apps/: Files, Notes, Settings...) follow the same choice through GNOME's settings, when the
 * schemas are installed. */
static void gtk_apps_follow(void) {
  GSettingsSchemaSource *src = g_settings_schema_source_get_default();
  struct { const char *schema, *key; } K[] = { { "org.gnome.desktop.interface", "text-scaling-factor" },
                                               { "org.gnome.desktop.a11y.interface", "high-contrast" } };
  for (guint i = 0; src && i < G_N_ELEMENTS(K); i++) {
    g_autoptr(GSettingsSchema) sc = g_settings_schema_source_lookup(src, K[i].schema, TRUE);
    if (!sc || !g_settings_schema_has_key(sc, K[i].key)) continue;
    g_autoptr(GSettings) g = g_settings_new(K[i].schema);
    if (i == 0) {
      double want = large ? 1.25 : 1.0;
      if (g_settings_get_double(g, K[i].key) != want) g_settings_set_double(g, K[i].key, want);
    } else if (g_settings_get_boolean(g, K[i].key) != contrast) {
      g_settings_set_boolean(g, K[i].key, contrast);
    }
  }
}

void a11y_apply(void) {
  if (ever && applied_contrast == contrast && applied_large == large && applied_dark == shell_dark()) return;
  if (!ever || applied_contrast != contrast || applied_large != large) {
    gtk_apps_follow();
    portal_theme_changed();   /* appearance "contrast" for libadwaita */
  }
  if (!ever || applied_large != large)   /* GTK's font scale: 96 dpi is 1.0 */
    g_object_set(gtk_settings_get_default(), "gtk-xft-dpi", (int)(96 * 1024 * (large ? 1.25 : 1.0)), NULL);
  ever = TRUE;
  applied_contrast = contrast;
  applied_large = large;
  applied_dark = shell_dark();
  apply_contrast();
}

static void got(int status, const char *b, gpointer d) {
  (void)d;
  if (status == 200) {
    parse(b);
    shell_changed();
  }
}

void a11y_refresh(void) { http_request("GET", WEB_PORT, "/api/system/a11y", NULL, got, NULL); }

void a11y_set(gboolean c, gboolean l) {
  contrast = c;
  large = l;
  g_autofree char *j = body();
  g_autofree char *f = local_file();
  g_autofree char *dir = g_path_get_dirname(f);
  g_mkdir_with_parents(dir, 0700);
  g_file_set_contents(f, j, -1, NULL);
  http_request("PUT", WEB_PORT, "/api/system/a11y", j, NULL, NULL);
  shell_changed();
}

void a11y_init(void) {
  g_autofree char *f = local_file();
  g_autofree char *j = NULL;
  if (g_file_get_contents(f, &j, NULL, NULL)) parse(j);
  a11y_refresh();
  a11y_apply();
}
