/* A copy of i18n/c/khoj-i18n.h; see khoj-i18n.c. */
/* Khoj OS catalogs for C programs (desktop/shell): reads <dir>/<locale>.json along the fallback chain with json-glib.
 * Format: docs/i18n.md. C catalogs use positional arguments {0}, {1}, ... filled with ready-made strings. */
#pragma once
#include <glib.h>

typedef struct KhojCatalog KhojCatalog;

/* Load the chain for locale ("mr", "mr_IN.UTF-8"). fallback: NULL for the default (mr, gu -> hi; others -> en),
 * or "hi"/"en" for every language. en.json must exist; returns NULL (and sets error) otherwise. */
KhojCatalog *khoj_i18n_load(const char *dir, const char *locale, const char *fallback, GError **error);
void khoj_i18n_free(KhojCatalog *cat);
/* The locale code asked for, normalised ("mr"). */
const char *khoj_i18n_locale(const KhojCatalog *cat);
/* The raw message, or the key itself when no catalog in the chain has it. Owned by the catalog. */
const char *khoj_i18n_get(const KhojCatalog *cat, const char *key);
/* Fill {0}..{9} from a NULL-terminated argument list; '' is a ', '{...}' is literal. Free with g_free. */
char *khoj_i18n_format(const char *msg, const char *const *args);
/* khoj_i18n_get then khoj_i18n_format. Free with g_free. */
char *khoj_i18n_t(const KhojCatalog *cat, const char *key, const char *const *args);
/* "mr_IN.UTF-8" -> "mr"; NULL for languages Khoj does not ship. */
const char *khoj_i18n_normalize(const char *tag);
