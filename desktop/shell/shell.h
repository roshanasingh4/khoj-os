/* khoj-shell: the Khoj OS desktop shell (taskbar, Start, quick settings, notifications, lock screen, power menu,
 * wallpaper). One GTK4 process; every surface is a wlr-layer-shell surface (gtk4-layer-shell) on top of labwc.
 * The look is the identity in design/desktop/ (Abhrak), built from its tokens by desktop/theme/gen-theme.py. */
#pragma once
#include <gtk/gtk.h>
#include <json-glib/json-glib.h>

#define KHOJ_DATA_DIR_DEFAULT "/usr/share/khoj-os/desktop"
#define POLICYD_PORT 8731
#define WEB_PORT 8730

/* ---- i18n (i18n.c) ---- */
const char *tr(const char *key);           /* the string for the current language */
char *trf(const char *key, ...);
char *trn(const char *key, int n);
char *first_grapheme(const char *s);       /* "वि" from "विद्यार्थी", for avatars */           /* a count: {0} is n, and may be {0, plural, one {...} other {...}} */           /* tr() with {0}, {1}, ... filled from strings; NULL ends the list */
const char *shell_lang(void);              /* "en", "hi", "mr", "bn", "ta", "te", "gu" or "kn" */
gboolean shell_lang_indic(void);           /* an Indic script: the stylesheets' -hi sizes (larger type, line height) */
typedef struct { const char *code, *name; } KLang;   /* name in its own script, as every picker shows it */
const KLang *shell_languages(guint *n);    /* the eight, in i18n/languages.go's order */
const char *lang_display_name(const char *code);
void shell_set_lang(const char *lang);     /* updates every surface */
char *fmt_minutes(int minutes);            /* "1 h 20 min" / "1 घंटे 20 मिनट" */
char *fmt_minutes_short(int minutes);      /* "1 h 20 min" / "1:20 घंटे" */
char *fmt_clock(GDateTime *t);             /* "4:35 pm" / "शाम 4:35" */
char *fmt_date_short(GDateTime *t);        /* "Tue, 14 Jul" */
char *fmt_date_long(GDateTime *t);         /* "Tuesday, 14 July" */
const char *month_name(int month);         /* 1..12 */
const char *weekday_short(int dow);        /* 0 = Sunday: "Sun" */
const char *weekday_short2(int dow);       /* 0 = Sunday: "Su" / "र" */

/* ---- icons (icon.c) ---- */
/* KIcon: icons/<name>.svg drawn at the output's scale. currentColor becomes the widget's CSS colour, so the UI
 * icons follow the theme; the app tiles ("tile-books") carry their own colours. */
#define K_TYPE_ICON (k_icon_get_type())
G_DECLARE_FINAL_TYPE(KIcon, k_icon, K, ICON, GtkWidget)
GtkWidget *k_icon_new(const char *name, int size);
void k_icon_set_name(KIcon *icon, const char *name);
/* KRing: the time-left ring (track in the text colour at 18 %, arc in the needle colour). */
#define K_TYPE_RING (k_ring_get_type())
G_DECLARE_FINAL_TYPE(KRing, k_ring, K, RING, GtkWidget)
GtkWidget *k_ring_new(int size, int stroke);
void k_ring_set(KRing *r, double fraction);
GdkTexture *svg_texture(const char *path, int w, int h);   /* a whole SVG file, scaled to cover w x h */

/* ---- tiny HTTP/1.1 client for the local services (http.c) ---- */
/* status 0 means the service could not be reached. body is NUL-terminated (may be empty). */
typedef void (*HttpDone)(int status, const char *body, gpointer data);
void http_request(const char *method, int port, const char *path, const char *json_body, HttpDone done, gpointer data);

/* ---- apps (apps.c) ---- */
typedef struct {
  char *id, *policy_id, *icon, *name_en, *name_hi;
  char **exec;      /* argv; "@browser" is replaced by the Khoj browser and its desktop flags */
  char **match;     /* substrings of a window's app_id that belong to this app */
  gboolean pinned;
  GHashTable *names;   /* language code -> name, from "name" (any of the eight) */
  gboolean no_taskbar;  /* "taskbar": false: in Start only */
  gboolean flatpak;    /* from Khoj Apps (flatpak.c): icon is a file path */
  gboolean hidden;     /* not in Start or the taskbar: started only with launch:<id> */
  gboolean exam_off;   /* refused in exam mode, and closed when exam mode starts (Camera) */
  char *pending_arg;   /* one argument for the next start (a file, --page=...) */
} KApp;
void apps_load(const char *path);
char **apps_browser_argv(const char *const *extra);
int setup_main(const char *data_dir);   /* khoj-shell --setup (setup.c) */
GPtrArray *apps_all(void);
KApp *apps_find(const char *id);
char *app_tile_icon(const KApp *a);
void apps_add(KApp *a);
void flatpak_init(void);
void launcher_apps_changed(void);           /* the app list changed: rebuild the grid on next open */       /* "tile-books", or a Flatpak app's own icon file; NULL a: the browser's */
KApp *apps_for_window(const char *app_id);
const char *app_name(const KApp *app);
void apps_launch(KApp *app);                /* asks policyd first, then starts it or says why not */
void apps_launch_arg(KApp *app, const char *arg);   /* the same, with one more argument (open:, settings:) */
void apps_exam_changed(gboolean exam);
char *app_off_body(const char *name, const char *reason);   /* "Wikipedia is off until the exam ends at 11:00 am." */      /* policy.c: closes the exam_off apps when exam mode starts */
/* Other components' apps and icons (docs/contracts.md, "Desktop session"): <dir>/apps/<name>.json, <dir>/icons/ */
#define KHOJ_DESKTOP_EXTRA_DEFAULT "/usr/share/khoj-os/desktop.d"
const char *shell_extra_dir(void);
void shell_typing(const char *method);      /* typing:<method>|toggle|english|native|phonetic|inscript, main.c */
void shell_typing_follow(void);
gboolean shell_fcitx_running(void);         /* org.fcitx.Fcitx5 has an owner (never D-Bus-starts it) */             /* Ctrl+Space goes to the desktop language's method (Fcitx5) */
const char *shell_typing_method(void);      /* that method: the language code, or its InScript layout */
gboolean shell_typing_is_inscript(const char *im);
char *shell_typing_label(void);             /* "Tamil typing", in the desktop's language */
gboolean shell_lang_saved(void);            /* the student chose a language (settings.ini "lang"): it wins over policyd's */

/* ---- policyd state (policy.c) ---- */
typedef struct {
  gboolean known;        /* policyd answered at least once */
  gboolean now_allowed;
  gboolean exam_mode;
  int time_left;         /* minutes, -1 = no limit */
  int used_today;        /* minutes */
  char lang[3];
  char *device_name;
  GDateTime *shutdown_at;
  GDateTime *next_change;  /* when the computer may next be used (or stops being allowed) */
  gboolean locked;         /* locked by the guardian or the school (dashboard command): the PIN unlocks (/v1/unlock) */
  gboolean internet_paused;
  GDateTime *exam_until;   /* when exam mode ends, if policyd says (policy "exam_until") */
  int lock_in;             /* lock_in_seconds, or -1 */
  char *student_name;      /* /v1/state "student": who uses this computer (docs/contracts.md, "Desktop session"), or NULL */
  char *student_class;     /* its "class" ("7"), or NULL: the lock screen then shows no class line */
  char *student_section;   /* its "section" ("B"), or NULL */
  GDateTime *lock_at;      /* a lock is coming (the dashboard's lock with a delay): when it starts */
} PolicyState;
void policy_init(void);
const PolicyState *policy(void);
void policy_refresh(void);
double policy_time_fraction(void);          /* time left / (time left + used), 0..1 */

/* ---- system state over D-Bus (system.c) ---- */
typedef struct { char *ssid; int strength; gboolean secure, active; } WifiNet;
typedef struct {
  gboolean nm;                 /* NetworkManager reachable */
  const char *net_state;       /* connected|limited|connecting|disconnected|unavailable */
  const char *net_kind;        /* wifi|ethernet|other|NULL */
  char *ssid; int strength;
  gboolean wifi_device, wifi_enabled;
  GPtrArray *nets;             /* WifiNet*, one per name, active first then by signal */
  gboolean battery; int bat_percent; gboolean charging, plugged; int bat_minutes; /* -1 unknown */
  gboolean can_poweroff, can_reboot;
  int backlight;               /* 0..100, -1 = no backlight */
  char *bt_adapter;            /* BlueZ adapter object path, NULL = no Bluetooth */
  gboolean bt_powered; int bt_connected; /* devices connected */
} SysState;
void system_init(void);
const SysState *sys(void);
void system_refresh(void);
void system_wifi_scan(void);
void system_wifi_connect(const char *ssid, const char *password);
void system_power(const char *action);    /* "poweroff" | "reboot" */
void system_set_backlight(int percent);
void system_set_bluetooth(gboolean on);
/* the identity has an empty battery and one at 70 %: the fuller one from a third up, the empty one below */
static inline const char *battery_icon(const SysState *s) { return s->bat_percent >= 35 ? "battery-70" : "battery"; }

/* ---- night light: a warm gamma ramp on every output (nightlight.c, wlr-gamma-control) ---- */
/* ---- the session theme for the apps (portal.c, org.freedesktop.portal.Settings color-scheme) ---- */
void portal_init(void);
void portal_theme_changed(void);
void nightlight_init(void);
gboolean nightlight_available(void);   /* the compositor gives gamma control of at least one screen */
gboolean nightlight_on(void);
void nightlight_set(gboolean on);

/* ---- volume over ALSA (audio.c) ---- */
void audio_init(void);
gboolean audio_available(void);
int audio_percent(void);
gboolean audio_muted(void);
void audio_set_percent(int pct);
void audio_set_muted(gboolean muted);
void audio_step(int delta);

/* ---- windows from labwc (toplevels.c, wlr-foreign-toplevel-management) ---- */
typedef struct KTop KTop;
struct KTop {
  void *handle;
  char *title, *app_id;
  gboolean activated, minimized, maximized, fullscreen;
  gboolean ready;   /* got the first "done" */
  gboolean was_activated;
  gboolean was_maximized;
};
void toplevels_init(void);
GPtrArray *toplevels(void);                 /* KTop*, in the order they appeared */
void toplevel_activate(KTop *t);
void toplevel_minimize(KTop *t);
void toplevel_close(KTop *t);
/* the app in front, reported to khoj-policyd's POST /v1/focus on every change and every 15 s (focus.c) */
void focus_init(void);
void focus_changed(void);
/* khoj://app/<id>[?path=<file or folder in the home folder>] links (khojurl.c) */
void shell_open_url(const char *url);
/* Start's and the Today panel's feed from khoj-web (feed.c): continue reading, homework, recent files, school events */
void feed_refresh(gboolean force);
JsonObject *feed_object(void);
JsonObject *feed_member(const char *name);
JsonArray *feed_array(const char *name);
const char *feed_string(JsonObject *o, const char *name);
void launcher_feed_changed(void);
void notify_feed_changed(void);

/* ---- surfaces ---- */
void background_init(void);
void background_reload(void);
GdkPaintable *wallpaper_paintable(void);
GdkPaintable *lock_wallpaper_paintable(void);
void bar_init(void);
void bar_update(void);
void launcher_init(void);
void launcher_toggle(void);
void launcher_show(gboolean show);
gboolean launcher_visible(void);
void quick_init(void);
void quick_toggle(void);
void quick_show(gboolean show);
gboolean quick_visible(void);
void quick_update(void);
void quick_show_wifi(void);
void quick_join(const char *ssid);
void quick_show_lang(void);

/* ---- the on-screen keyboard (osk.c; osk/, khoj-osk) ---- */
gboolean osk_installed(void);
gboolean osk_visible(void);
gboolean osk_auto(void);      /* opens by itself when a text field gets focus */
void osk_reload(void);        /* "khoj-shell --cmd osk": khoj-osk's state file changed */
void osk_command(const char *cmd);
void osk_set_lang(const char *lang);

/* ---- high contrast and large text (a11y.c, khoj-web's /api/system/a11y) ---- */
void a11y_init(void);
void a11y_refresh(void);
void a11y_apply(void);        /* after a change of the setting or the theme */
gboolean a11y_contrast(void);
gboolean a11y_large(void);
void a11y_set(gboolean contrast, gboolean large);
void notify_init(void);
void notify_toggle(void);
void notify_show(gboolean show);
gboolean notify_visible(void);
int notify_count(void);
void power_init(void);
void power_show(gboolean show);
void lock_init(void);
void lock_show(gboolean time_over);        /* time_over: the guardian PIN unlocks (POST /v1/extend) */
void lock_remote(gboolean on);             /* locked by the guardian or school: the PIN unlocks (POST /v1/unlock) */
void lock_hide(void);
void lock_teacher(const char *message);  /* NULL lifts the teacher's lock */
void classroom_init(void);
const char *classroom_class_name(void);    /* the paired class's name, or NULL */

/* ---- the screen reader switch (screenreader.c, a11y/'s 127.0.0.1:8751) ---- */
void screenreader_init(void);
void screenreader_refresh(void);
gboolean screenreader_known(void);       /* the switch answered: a11y/ is installed */
gboolean screenreader_available(void);   /* Orca can run here */
gboolean screenreader_on(void);
void screenreader_set(gboolean on);
void lock_unlock(void);
gboolean lock_active(void);
void lock_update(void);
void osd_volume(void);

/* notifications: a popup above the tray, kept in the notification centre */
void toast(const char *icon, const char *title, const char *body);
/* family profiles (profile.c): /run/khoj/profile.json, and the switch back to the picker */
void profile_init(void);
gboolean profile_active(void);
const char *profile_name(void);
int profile_time_left(void);               /* minutes, or -1 */
void profile_switch(void);
void lockwarn_update(int seconds);   /* the "Save your work" countdown above everything; < 0 hides it */
void toast_for(const char *icon, const char *title, const char *body, int seconds);   /* shown for longer */
void notify_hold(const char *icon, const char *from, const char *title, const char *body, gboolean urgent, int seconds);
void notify_remove(const char *title, const char *body);
void sysnotice_init(void);                  /* /run/khoj-notify/ (lab/) as notifications */
void notify_full(const char *from_icon, const char *from, const char *title, const char *body, gboolean urgent);

/* close every flyout (Start, quick settings, notifications, power menu) */
void shell_close_panels(void);
/* something changed (language, network, battery, volume, windows, policy): redraw what shows it */
void shell_changed(void);
int shell_token(const char *name, int fallback);
const char *shell_data_dir(void);
gboolean shell_dark(void);
void shell_set_dark(gboolean dark);
gboolean shell_color(const char *token, GdkRGBA *out);   /* a token of the current theme (tokens.json) */

/* layer surface helper */
GtkWindow *layer_window(const char *name_space, int layer, gboolean kbd);
