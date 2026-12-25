/* CI: cc test.c khoj-i18n.c $(pkg-config --cflags --libs json-glib-1.0) && ./a.out <dir with en/hi/mr json> */
#include "khoj-i18n.h"
#include <stdio.h>
#include <string.h>

static int fails;
#define EQ(a, b) do { const char *x_ = (a), *y_ = (b); if (strcmp(x_, y_)) { printf("FAIL %s:%d: \"%s\" != \"%s\"\n", __FILE__, __LINE__, x_, y_); fails++; } } while (0)

int main(int argc, char **argv) {
  if (argc < 2) return 2;
  GError *e = NULL;
  KhojCatalog *mr = khoj_i18n_load(argv[1], "mr_IN.UTF-8", NULL, &e);
  if (!mr) { printf("FAIL load: %s\n", e->message); return 1; }
  EQ(khoj_i18n_locale(mr), "mr");
  EQ(khoj_i18n_get(mr, "a"), "अ");          /* from hi */
  EQ(khoj_i18n_get(mr, "only_en"), "E");    /* from en */
  EQ(khoj_i18n_get(mr, "missing"), "missing");
  const char *args[] = { "5 min", NULL };
  g_autofree char *s = khoj_i18n_t(mr, "left", args);
  EQ(s, "5 min उरले");
  g_autofree char *q = khoj_i18n_format("It''s '{0}' {0}%", args);
  EQ(q, "It's {0} 5 min%");
  KhojCatalog *ta = khoj_i18n_load(argv[1], "ta", NULL, NULL);
  EQ(khoj_i18n_get(ta, "a"), "A");          /* ta falls back to en */
  KhojCatalog *ta_hi = khoj_i18n_load(argv[1], "ta", "hi", NULL);
  EQ(khoj_i18n_get(ta_hi, "a"), "अ");
  if (khoj_i18n_normalize("xyz") || !khoj_i18n_normalize("KN")) { puts("FAIL normalize"); fails++; }
  if (khoj_i18n_load("/nonexistent", "hi", NULL, NULL)) { puts("FAIL no en.json accepted"); fails++; }
  khoj_i18n_free(mr); khoj_i18n_free(ta); khoj_i18n_free(ta_hi);
  printf("%s\n", fails ? "FAILED" : "ok");
  return fails != 0;
}
