/* The on-screen keyboard (osk/, khoj-osk): the taskbar's keyboard button and the quick-settings tile.
 * khoj-osk keeps its state in $XDG_RUNTIME_DIR/khoj-osk.state ("visible=0|1", "auto=0|1") and runs
 * "khoj-shell --cmd osk" whenever it changes; the shell reads it then. The shell drives the keyboard with
 * "khoj-osk --cmd <command>" (docs/contracts.md, "On-screen keyboard"). With khoj-osk not installed, both are hidden. */
#include "shell.h"
#include <string.h>

static int installed = -1;
static gboolean visible, autoshow;
static char last_lang[8];

gboolean osk_installed(void) {
  if (installed < 0) {
    g_autofree char *p = g_find_program_in_path("khoj-osk");
    installed = p != NULL;
  }
  return installed;
}

gboolean osk_visible(void) { return visible; }
gboolean osk_auto(void) { return autoshow; }

void osk_command(const char *cmd) {
  if (!osk_installed()) return;
  g_autofree char *p = g_find_program_in_path("khoj-osk");
  if (!p) return;
  char *argv[] = { p, "--cmd", (char *)cmd, NULL };
  g_spawn_async(NULL, argv, NULL, G_SPAWN_STDOUT_TO_DEV_NULL | G_SPAWN_STDERR_TO_DEV_NULL, NULL, NULL, NULL, NULL);
}

void osk_set_lang(const char *lang) {
  if (!lang || !strcmp(lang, last_lang)) return;
  g_strlcpy(last_lang, lang, sizeof last_lang);
  g_autofree char *c = g_strdup_printf("lang:%s", lang);
  osk_command(c);
}

void osk_reload(void) {
  g_autofree char *path = g_build_filename(g_get_user_runtime_dir(), "khoj-osk.state", NULL);
  g_autofree char *s = NULL;
  visible = FALSE;
  autoshow = FALSE;
  if (!g_file_get_contents(path, &s, NULL, NULL)) return;
  g_auto(GStrv) lines = g_strsplit(s, "\n", -1);
  for (int i = 0; lines[i]; i++) {
    if (!strcmp(lines[i], "visible=1")) visible = TRUE;
    else if (!strcmp(lines[i], "auto=1")) autoshow = TRUE;
  }
}
