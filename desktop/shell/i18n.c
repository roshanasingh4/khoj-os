/* The shell's strings: desktop/shell/i18n/<locale>.json (installed in /usr/share/khoj-os/i18n/shell/), read with the
 * shared loader (khoj-i18n.c, docs/i18n.md) along the fallback chain (mr, gu -> hi; others -> en). The language is
 * policyd's "language" (set during first-boot setup), so the shell and the pages agree; the quick setting and
 * "khoj-shell --cmd lang:<code>" switch it for a session. */
#include "shell.h"
#include "khoj-i18n.h"
#include <stdarg.h>
#include <string.h>

static const KLang langs[] = {
  { "en", "English" }, { "hi", "हिन्दी" }, { "mr", "मराठी" }, { "bn", "বাংলা" },
  { "ta", "தமிழ்" }, { "te", "తెలుగు" }, { "gu", "ગુજરાતી" }, { "kn", "ಕನ್ನಡ" },
};

static char lang[4] = "";
static KhojCatalog *cat;

const KLang *shell_languages(guint *n) {
  *n = G_N_ELEMENTS(langs);
  return langs;
}

const char *lang_display_name(const char *code) {
  for (guint i = 0; i < G_N_ELEMENTS(langs); i++)
    if (!g_strcmp0(langs[i].code, code)) return langs[i].name;
  return code;
}

const char *shell_lang(void) { return *lang ? lang : "en"; }
gboolean shell_lang_indic(void) { return strcmp(shell_lang(), "en") != 0; }

static const char *catalog_dir(void) {
  const char *d = g_getenv("KHOJ_SHELL_I18N_DIR");
  return d && *d ? d : "/usr/share/khoj-os/i18n/shell";
}

void shell_set_lang(const char *l) {
  const char *want = khoj_i18n_normalize(l ? l : "en");
  if (!want) want = "en";
  if (cat && !strcmp(want, lang)) return;
  GError *err = NULL;
  KhojCatalog *c = khoj_i18n_load(catalog_dir(), want, NULL, &err);
  if (!c) {
    g_warning("i18n: %s", err ? err->message : "no catalog");
    g_clear_error(&err);
    if (cat) return;
  }
  if (cat) khoj_i18n_free(cat);
  cat = c;
  g_strlcpy(lang, want, sizeof lang);
  osk_set_lang(lang);   /* the on-screen keyboard follows: its strings, and a layout for the language */
  shell_typing_follow();   /* and Ctrl+Space types the language (main.c) */
  shell_changed();
}

const char *tr(const char *key) {
  if (!cat) shell_set_lang("en");
  return cat ? khoj_i18n_get(cat, key) : key;
}

/* tr() with the message's {0}, {1}, ... filled from the NULL-terminated string arguments. */
char *trf(const char *key, ...) {
  const char *args[11] = { NULL };
  va_list ap;
  va_start(ap, key);
  for (int i = 0; i < 10; i++) {
    const char *a = va_arg(ap, const char *);
    if (!a) break;
    args[i] = a;
  }
  va_end(ap);
  return khoj_i18n_format(tr(key), args);
}

/* CLDR's "one" for the shell's languages: 0 and 1 in hi, bn, gu, kn; exactly 1 in en, mr, ta, te. */
static gboolean plural_one(int n) {
  const char *l = shell_lang();
  gboolean zero_too = !strcmp(l, "hi") || !strcmp(l, "bn") || !strcmp(l, "gu") || !strcmp(l, "kn");
  return n == 1 || (zero_too && n == 0);
}

/* The end of the {...} group that starts at p (p points at '{'), or NULL. */
static const char *group_end(const char *p) {
  int depth = 0;
  for (; *p; p++) {
    if (*p == '{') depth++;
    else if (*p == '}' && --depth == 0) return p;
  }
  return NULL;
}

/* Resolve "{0, plural, one {# item} other {# items}}" for n ("=N" selectors too; '#' is n), leaving the rest of the
 * message as it is. The shared loader fills only plain {0}..{9}; plurals are the shell's to choose. */
static char *resolve_plural(const char *msg, int n) {
  GString *out = g_string_new(NULL);
  const char *p = msg;
  for (;;) {
    const char *q = strstr(p, "{0, plural,");
    if (!q) q = strstr(p, "{0,plural,");
    const char *end = q ? group_end(q) : NULL;
    if (!q || !end) { g_string_append(out, p); break; }
    g_string_append_len(out, p, q - p);
    const char *c = strstr(q, "plural,") + 7, *pick = NULL, *pick_end = NULL, *other = NULL, *other_end = NULL;
    char exact[16];
    g_snprintf(exact, sizeof exact, "=%d", n);
    while (c < end) {
      while (c < end && g_ascii_isspace(*c)) c++;
      const char *sel = c;
      while (c < end && *c != '{' && !g_ascii_isspace(*c)) c++;
      g_autofree char *name = g_strndup(sel, c - sel);
      while (c < end && *c != '{') c++;
      if (c >= end) break;
      const char *body_end = group_end(c);
      if (!body_end || body_end > end) break;
      if (!strcmp(name, exact) || (!pick && !strcmp(name, "one") && plural_one(n))) { pick = c + 1; pick_end = body_end; }
      if (!strcmp(name, "other")) { other = c + 1; other_end = body_end; }
      c = body_end + 1;
    }
    if (!pick) { pick = other; pick_end = other_end; }
    for (const char *t = pick; t && t < pick_end; t++) {
      if (*t == '#') g_string_append_printf(out, "%d", n);
      else g_string_append_c(out, *t);
    }
    p = end + 1;
  }
  return g_string_free(out, FALSE);
}

/* A count message: {0} is n (and may be a plural). */
char *trn(const char *key, int n) {
  g_autofree char *m = resolve_plural(tr(key), n);
  g_autofree char *ns = g_strdup_printf("%d", n);
  const char *args[] = { ns, NULL };
  return khoj_i18n_format(m, args);
}

/* The first user-perceived letter: a base character with its vowel signs, virama, nukta and joiners ("वि", not
 * "व"; "क्ष" keeps the conjunct). For avatars. */
char *first_grapheme(const char *s) {
  if (!s || !*s) return g_strdup("");
  const char *p = g_utf8_next_char(s);
  while (*p) {
    gunichar c = g_utf8_get_char(p), prev = g_utf8_get_char(g_utf8_prev_char(p));
    gboolean virama_join = g_unichar_combining_class(prev) == 9 && g_unichar_isalpha(c);  /* a conjunct */
    if (!g_unichar_ismark(c) && c != 0x200D && c != 0x200C && !virama_join) break;
    p = g_utf8_next_char(p);
  }
  return g_strndup(s, p - s);
}

char *fmt_minutes(int m) {
  g_autofree char *a = g_strdup_printf("%d", m < 60 ? m : m / 60);
  if (m < 60) return trf("min", a, NULL);
  if (m % 60 == 0) return trf("h", a, NULL);
  g_autofree char *b = g_strdup_printf("%d", m % 60);
  return trf("h_min", a, b, NULL);
}

/* "1 h 20 min"; Hindi "1 घंटे 20 मिनट" ({2} is the minutes in two digits, for a catalog that wants "1:05") */
char *fmt_minutes_short(int m) {
  if (m < 60) {
    g_autofree char *a = g_strdup_printf("%d", m);
    return trf("bar_time_min", a, NULL);
  }
  g_autofree char *h = g_strdup_printf("%d", m / 60);
  g_autofree char *mm = g_strdup_printf("%d", m % 60);
  g_autofree char *m2 = g_strdup_printf("%02d", m % 60);
  if (m % 60 == 0) return trf("h", h, NULL);
  return trf("bar_time", h, mm, m2, NULL);
}

static const char *nth(const char *base, int i) {
  char key[24];
  g_snprintf(key, sizeof key, "%s.%d", base, i);
  return tr(g_intern_string(key));   /* tr() hands back the key when it is missing: never a stack buffer */
}
static int dow0(GDateTime *t) { return g_date_time_get_day_of_week(t) % 7; } /* 0 = Sunday */

const char *month_name(int m) { return nth("months", CLAMP(m, 1, 12) - 1); }
const char *weekday_short2(int d) { return nth("d2", d % 7); }
const char *weekday_short(int d) { return nth("dshort", d % 7); }

char *fmt_clock(GDateTime *t) {
  int h = g_date_time_get_hour(t), m = g_date_time_get_minute(t), h12 = h % 12 ? h % 12 : 12;
  const char *key = h < 4 ? "time.lateNight" : h < 12 ? "time.morning" : h < 16 ? "time.afternoon"
                  : h < 20 ? "time.evening" : "time.night";
  g_autofree char *hm = g_strdup_printf("%d:%02d", h12, m);
  return trf(key, hm, NULL);
}

char *fmt_date_short(GDateTime *t) {
  g_autofree char *d = g_strdup_printf("%d", g_date_time_get_day_of_month(t));
  g_autofree char *y = g_strdup_printf("%d", g_date_time_get_year(t));
  return trf("date_short", nth("dshort", dow0(t)), d, nth("mshort", g_date_time_get_month(t) - 1), y, NULL);
}

char *fmt_date_long(GDateTime *t) {
  g_autofree char *d = g_strdup_printf("%d", g_date_time_get_day_of_month(t));
  return trf("date_long", nth("days", dow0(t)), d, month_name(g_date_time_get_month(t)), NULL);
}
