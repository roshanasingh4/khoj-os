/* Khoj Settings (in.khoj.Settings): one window for Wi-Fi and Bluetooth, display, sound, language and typing,
 * accessibility, software updates, parental controls or school, profiles and About.
 *
 * GTK 4 + libadwaita, like the apps it sits next to (Files, Notes, Calculator...), so it shares their widgets, their
 * keyboard handling, screen reader support and the Khoj stylesheet (core-apps/theme). Written in C, like khoj-shell:
 * it starts in a fraction of a second and stays near 30 MB on the 4 GB, 2-core PCs Khoj OS is built for.
 *
 * It holds no state of its own. Everything is read from and written to the services that own it:
 *   khoj-web   127.0.0.1:8730  /api/system/... (Wi-Fi, volume, power, a11y)
 *   policyd    127.0.0.1:8731  /v1/state, /v1/pin/check, /v1/policy, /v1/pin, /v1/update (guardian PIN for writes),
 *                             POST /v1/update/check (no PIN)
 *   profiles   127.0.0.1:8740  /v1/profiles, /v1/session/end
 *   khoj-shell --cmd ...       theme, language, night light, large text, contrast, typing, Bluetooth power, reader
 *   BlueZ (system bus) for devices, logind for brightness, fcitx5-remote for typing, GSettings for the GTK apps.
 * See docs/contracts.md, "Core apps and Settings". */
#pragma once
#include <adwaita.h>
#include <json-glib/json-glib.h>

#define PORT_WEB 8730
#define PORT_POLICYD 8731
#define PORT_PROFILES 8740

/* ---- i18n (core.c): <data>/i18n/<lang>.json, the shared catalog format (docs/i18n.md), ICU subset ---- */
void ks_i18n_load(const char *lang);
const char *ks_lang(void);
const char *T(const char *key);
/* T with arguments: name, value pairs (strings), then NULL. "{n, plural, one {..} other {..}}" uses the value of n. */
char *TF(const char *key, ...) G_GNUC_NULL_TERMINATED;
char *ks_minutes(int minutes);             /* "1 h 20 min" in the UI language */

/* ---- JSON helpers ---- */
const char *jstr(JsonObject *o, const char *k, const char *def);
gboolean jbool(JsonObject *o, const char *k, gboolean def);
gint64 jint(JsonObject *o, const char *k, gint64 def);
JsonObject *jobj(JsonObject *o, const char *k);
JsonArray *jarr(JsonObject *o, const char *k);
gboolean jnull(JsonObject *o, const char *k);   /* missing or null */
char *jdump(JsonNode *n);

/* ---- HTTP to the local services (core.c). status 0: not reachable. obj: the JSON object answer or NULL. ---- */
typedef void (*KsDone)(int status, JsonObject *obj, gpointer data);
void ks_http(const char *method, int port, const char *path, const char *json_body, KsDone done, gpointer data);

/* ---- icons (core.c): Abhrak's stroked 24-grid icons, drawn in the widget's colour ---- */
GtkWidget *ks_icon(const char *name, int size);
void ks_icon_set(GtkWidget *icon, const char *name);

/* ---- the shell and the student's settings (core.c) ---- */
gboolean ks_shell(const char *cmd);        /* khoj-shell --cmd <cmd>; FALSE when the shell is not running */
char *ks_ini_get(const char *key);         /* ~/.config/khoj-desktop/settings.ini [desktop] */
void ks_ini_set(const char *key, const char *value);
GSettings *ks_gs(const char *schema);      /* NULL when the schema is not installed */
gboolean ks_gs_has(GSettings *g, const char *key);
gboolean ks_fcitx_running(void);           /* Fcitx5 is on the session bus (never D-Bus-started from here) */
char *ks_run(const char *const *argv);     /* stdout of a short command, stripped, or NULL */
void ks_spawn(const char *const *argv);

/* ---- policyd state, shared by the pages ---- */
JsonObject *ks_state(void);                /* the last GET /v1/state (NULL until it answered) */
void ks_state_refresh(void (*then)(void));

/* ---- UI kit (ui.c) ---- */
GtkWindow *ks_window(void);
void ks_toast(const char *text);
/* A page: title, an optional "hero" (icon, one plain sentence, one line under it, one main button) and groups. */
typedef struct {
  GtkWidget *root, *box;                  /* root goes into the stack; box takes groups */
  GtkWidget *hero, *hero_icon, *hero_title, *hero_sub, *hero_btn;
} KsPage;
KsPage *ks_page_new(const char *title_key, const char *hero_icon);
void ks_hero_set(KsPage *p, const char *icon, const char *title, const char *sub, const char *button);
GtkWidget *ks_group(GtkWidget *box, const char *title_key, const char *desc_key);
GtkWidget *ks_row(GtkWidget *group, const char *icon, const char *title, const char *subtitle);
GtkWidget *ks_switch_row(GtkWidget *group, const char *icon, const char *title, const char *subtitle);
GtkWidget *ks_button(const char *label, gboolean primary);
void ks_clear_group(GtkWidget *group);     /* removes the rows a page added to a group */
void ks_note(GtkWidget *box, const char *text);
void ks_set_visible_rows(GtkWidget *group, gboolean visible);
/* AdwAlertDialog with Cancel and one action; on_ok gets the extra child (or NULL). */
void ks_confirm(const char *heading, const char *body, const char *ok_label, gboolean destructive, GtkWidget *extra,
                void (*on_ok)(GtkWidget *extra, gpointer d), gpointer d);

/* ---- the on-screen keyboard (inview.c) ---- */
/* When the keyboard makes the window shorter, scroll the focused text field back into view. */
void ks_keep_field_in_view(GtkWindow *w);
void ks_focus_named(const char *name);     /* focus the shown widget with that name (gtk_widget_set_name), within 5 s */
GtkWidget *ks_first_field(GtkWidget *w);   /* the first text field in w, or NULL */

/* ---- guardian PIN (ui.c): asked once, kept for 5 minutes in memory only ---- */
const char *ks_pin(void);
void ks_pin_forget(void);
/* A card that asks for the PIN; calls done() when it was right. why: the sentence above the field. */
GtkWidget *ks_pin_gate(const char *why, void (*done)(void));
/* A dialog that asks for the PIN, for a single change on a page that is otherwise open (updates). */
void ks_pin_ask(void (*done)(void));
void ks_pin_from_env(void);                 /* KHOJ_SETTINGS_PIN, for CI: checked with policyd */
/* "Unlocked with the guardian PIN. Locks again by itself in N minutes." with "Lock now". */
GtkWidget *ks_pin_bar(void (*locked)(void));
char *ks_error_text(int status, JsonObject *err);   /* a policyd error as a plain sentence */
char *ks_pin_body(const char *extra_json);  /* {"guardian_pin": <pin>, <extra members>} */

/* ---- pages (pages_*.c). Each builds once, and refresh() runs when it is shown and every few seconds. ---- */
typedef struct {
  const char *id, *icon, *title_key;
  GtkWidget *(*build)(void);
  void (*refresh)(void);
} KsSection;
GtkWidget *network_build(void);  void network_refresh(void);
GtkWidget *display_build(void);  void display_refresh(void);
GtkWidget *sound_build(void);    void sound_refresh(void);
GtkWidget *language_build(void); void language_refresh(void);
GtkWidget *access_build(void);   void access_refresh(void);
GtkWidget *updates_build(void);  void updates_refresh(void);
GtkWidget *family_build(void);   void family_refresh(void);
GtkWidget *profiles_build(void); void profiles_refresh(void);
GtkWidget *about_build(void);    void about_refresh(void);
void network_ask_password(const char *ssid);   /* the "Join <ssid>" dialog with its password field */
void family_change_pin(void);              /* the "Change the PIN" dialog (needs the PIN) */
void updates_check(void);                  /* "Check for updates": POST /v1/update/check */
void ks_show_page(const char *id);         /* main.c */
void ks_rebuild(void);                     /* main.c: after a language change */
