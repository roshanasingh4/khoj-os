/* About: the logo, the computer's name, the Khoj OS version and update channel, what is inside (processor, memory,
 * storage) and the licences, which open in Notes. */
#include "ks.h"
#include <string.h>
#include <sys/statvfs.h>

static KsPage *pg;
static GtkWidget *r_name, *r_version, *r_channel, *r_storage;

static char *file_line(const char *path, const char *prefix) {
  g_autofree char *raw = NULL;
  if (!g_file_get_contents(path, &raw, NULL, NULL)) return NULL;
  g_auto(GStrv) lines = g_strsplit(raw, "\n", -1);
  for (char **l = lines; *l; l++)
    if (g_str_has_prefix(*l, prefix)) {
      char *v = g_strstrip(g_strdup(*l + strlen(prefix)));
      if (*v == '"' || *v == ':') memmove(v, v + 1, strlen(v));
      size_t n = strlen(v);
      if (n && v[n - 1] == '"') v[n - 1] = 0;
      return g_strstrip(v);
    }
  return NULL;
}

static char *cpu(void) {
  char *m = file_line("/proc/cpuinfo", "model name");
  if (!m) return g_strdup("?");
  /* "Intel(R) Celeron(R) N4020 CPU @ 1.10GHz" reads better without the marks */
  GString *s = g_string_new(m);
  g_free(m);
  g_string_replace(s, "(R)", "", 0);
  g_string_replace(s, "(TM)", "", 0);
  g_string_replace(s, "  ", " ", 0);
  int cores = (int)g_get_num_processors();
  g_autofree char *n = g_strdup_printf("%d", cores);
  g_autofree char *c = TF("about.cores", "n", n, NULL);
  g_string_append_printf(s, ", %s", c);
  return g_string_free(s, FALSE);
}

static char *memory(void) {
  g_autofree char *m = file_line("/proc/meminfo", "MemTotal:");
  if (!m) return g_strdup("?");
  double gb = g_ascii_strtod(m, NULL) / 1024.0 / 1024.0;
  g_autofree char *v = g_strdup_printf("%.0f", gb < 1 ? 1 : gb + 0.3);   /* 3.7 GiB usable is a 4 GB PC */
  return TF("about.gb", "n", v, NULL);
}

static char *storage(void) {
  struct statvfs s;
  const char *p = g_file_test("/var/home", G_FILE_TEST_IS_DIR) ? "/var/home" : "/";
  if (statvfs(p, &s)) return g_strdup("?");
  double total = (double)s.f_blocks * s.f_frsize / 1e9, avail = (double)s.f_bavail * s.f_frsize / 1e9;
  g_autofree char *t = g_strdup_printf("%.0f", total), *a = g_strdup_printf("%.0f", avail);
  return TF("about.storage_v", "free", a, "total", t, NULL);
}

static void on_licences(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  const char *dir = g_getenv("KHOJ_SETTINGS_DATA");
  g_autofree char *base = g_strdup(dir && *dir ? dir : "/usr/share/khoj-os/core-apps/settings");
  g_autofree char *up = g_path_get_dirname(base);
  g_autofree char *path = g_build_filename(up, "LICENSES.md", NULL);
  const char *argv[] = { "gnome-text-editor", "--standalone", path, NULL };
  ks_spawn(argv);
}

GtkWidget *about_build(void) {
  pg = ks_page_new("nav.about", NULL);
  GtkWidget *top = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
  gtk_widget_add_css_class(top, "ks-about");
  const char *logo = g_getenv("KHOJ_LOGO");
  if (!logo || !*logo) logo = "/usr/share/khoj-os/branding/logo/khoj-os-symbol.svg";
  if (g_file_test(logo, G_FILE_TEST_EXISTS)) {
    GtkWidget *pic = gtk_picture_new_for_filename(logo);
    gtk_picture_set_content_fit(GTK_PICTURE(pic), GTK_CONTENT_FIT_CONTAIN);
    gtk_widget_set_size_request(pic, 72, 72);
    gtk_widget_set_halign(pic, GTK_ALIGN_CENTER);
    gtk_accessible_update_property(GTK_ACCESSIBLE(pic), GTK_ACCESSIBLE_PROPERTY_LABEL, "Khoj OS", -1);
    gtk_box_append(GTK_BOX(top), pic);
  } else {
    g_critical("about: the Khoj OS logo is missing (%s); branding/ installs it", logo);
  }
  GtkWidget *name = gtk_label_new("Khoj OS");
  gtk_widget_add_css_class(name, "ks-about-name");
  gtk_box_append(GTK_BOX(top), name);
  GtkWidget *tag = gtk_label_new(T("about.tagline"));
  gtk_widget_add_css_class(tag, "ks-sub");
  gtk_label_set_wrap(GTK_LABEL(tag), TRUE);
  gtk_label_set_justify(GTK_LABEL(tag), GTK_JUSTIFY_CENTER);
  gtk_box_append(GTK_BOX(top), tag);
  gtk_box_append(GTK_BOX(pg->box), top);

  GtkWidget *g = ks_group(pg->box, "about.this", NULL);
  r_name = ks_row(g, "device", T("about.name"), NULL);
  r_version = ks_row(g, "info", T("about.version"), NULL);
  r_channel = ks_row(g, "update", T("about.channel"), NULL);
  GtkWidget *h = ks_group(pg->box, "about.inside", NULL);
  g_autofree char *c = cpu(), *m = memory();
  ks_row(h, "chip", T("about.cpu"), c);
  ks_row(h, "grid", T("about.memory"), m);
  r_storage = ks_row(h, "disk", T("about.storage"), NULL);
  GtkWidget *l = ks_group(pg->box, NULL, NULL);
  GtkWidget *lr = ks_row(l, "doc", T("about.licences"), T("about.licences_sub"));
  GtkWidget *b = ks_button(T("about.licences_btn"), FALSE);
  g_signal_connect(b, "clicked", G_CALLBACK(on_licences), NULL);
  adw_action_row_add_suffix(ADW_ACTION_ROW(lr), b);
  return pg->root;
}

static void got_update(int status, JsonObject *o, gpointer d) {
  (void)d;
  if (!pg) return;
  JsonObject *st = status == 200 ? jobj(o, "status") : NULL;
  const char *ch = status == 200 ? jstr(o, "channel", NULL) : NULL;
  g_autofree char *ver = st && jstr(st, "booted_version", NULL) ? g_strdup(jstr(st, "booted_version", NULL)) : NULL;
  if (!ver) {
    g_autofree char *raw = NULL;
    const char *sp = g_getenv("KHOJ_UPDATE_STATUS");
    if (g_file_get_contents(sp && *sp ? sp : "/run/khoj-update/status.json", &raw, NULL, NULL)) {
      JsonParser *p = json_parser_new();
      if (json_parser_load_from_data(p, raw, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
        JsonObject *so = json_node_get_object(json_parser_get_root(p));
        if (jstr(so, "booted_version", NULL)) ver = g_strdup(jstr(so, "booted_version", NULL));
      }
      g_object_unref(p);
    }
  }
  if (!ver) ver = file_line("/etc/os-release", "VERSION=");
  if (!ch) ch = jstr(jobj(ks_state(), "policy"), "update_channel", "stable");
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_version), ver ? ver : T("upd.version_unknown"));
  g_autofree char *ck = g_strdup_printf("upd.%s", ch);
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_channel), T(ck));
  const char *dn = jstr(ks_state(), "device_name", "");
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_name), *dn ? dn : g_get_host_name());
  g_autofree char *s = storage();
  adw_action_row_set_subtitle(ADW_ACTION_ROW(r_storage), s);
}

void about_refresh(void) { ks_http("GET", PORT_POLICYD, "/v1/update", NULL, got_update, NULL); }
