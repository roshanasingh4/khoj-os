/* Every string the shell shows, in English and Hindi. The language is policyd's "language" (set during first-boot
 * setup), so the shell and the pages agree; "khoj-shell --cmd lang:hi" switches it for a session. */
#include "shell.h"
#include <string.h>

typedef struct { const char *key, *en, *hi; } Str;

static const Str strings[] = {
  { "apps", "Apps", "ऐप" },
  { "search", "Search apps", "ऐप खोजें" },
  { "no_results", "No app has that name", "इस नाम का कोई ऐप नहीं है" },
  { "open_launcher", "Open apps", "ऐप खोलें" },
  { "quick", "Quick settings", "त्वरित सेटिंग" },
  { "wifi", "Wi-Fi", "वाई-फ़ाई" },
  { "ethernet", "Wired network", "तार वाला नेटवर्क" },
  { "network", "Network", "नेटवर्क" },
  { "connected", "Connected", "जुड़ा है" },
  { "limited", "No internet", "इंटरनेट नहीं" },
  { "connecting", "Connecting…", "जुड़ रहा है…" },
  { "disconnected", "Not connected", "जुड़ा नहीं है" },
  { "unavailable", "Network not available", "नेटवर्क उपलब्ध नहीं है" },
  { "wifi_off", "Wi-Fi is off", "वाई-फ़ाई बंद है" },
  { "no_wifi", "No Wi-Fi on this computer", "इस कंप्यूटर में वाई-फ़ाई नहीं है" },
  { "no_networks", "No networks found", "कोई नेटवर्क नहीं मिला" },
  { "password", "Password", "पासवर्ड" },
  { "connect", "Connect", "जोड़ें" },
  { "cancel", "Cancel", "रद्द करें" },
  { "password_short", "The password needs at least 8 characters", "पासवर्ड में कम से कम 8 अक्षर होने चाहिए" },
  { "connect_failed", "Could not join this network", "इस नेटवर्क से नहीं जुड़ पाए" },
  { "volume", "Volume", "आवाज़" },
  { "mute", "Mute", "आवाज़ बंद करें" },
  { "muted", "Muted", "आवाज़ बंद है" },
  { "no_sound", "No sound device", "कोई साउंड डिवाइस नहीं" },
  { "battery", "Battery", "बैटरी" },
  { "charging", "Charging", "चार्ज हो रही है" },
  { "plugged", "Plugged in", "चार्जर लगा है" },
  { "left", "%s left", "%s बाकी" },
  { "time_left", "%s of computer time left", "कंप्यूटर का %s समय बाकी" },
  { "time_left_short", "%s left", "%s बाकी" },
  { "exam", "Exam mode", "परीक्षा मोड" },
  { "power", "Power", "पावर" },
  { "power_title", "Save your work first", "पहले अपना काम सहेज लें" },
  { "power_body", "Shutting down or restarting closes your apps. Locking keeps them open.",
    "बंद करने या फिर से चालू करने पर ऐप बंद हो जाते हैं। लॉक करने पर वे खुले रहते हैं।" },
  { "poweroff", "Shut down", "बंद करें" },
  { "reboot", "Restart", "फिर से चालू करें" },
  { "power_failed", "The computer could not be turned off", "कंप्यूटर बंद नहीं हो पाया" },
  { "not_allowed", "This app is not allowed", "यह ऐप खोलने की अनुमति नहीं है" },
  { "not_listed", "Your parent or school has turned this app off.", "आपके माता-पिता या स्कूल ने यह ऐप बंद किया है।" },
  { "exam_mode", "This app is off during the exam.", "परीक्षा के समय यह ऐप बंद रहता है।" },
  { "time_over", "Computer time is over for now.", "अभी कंप्यूटर का समय खत्म हो गया है।" },
  { "policy_down", "Could not check if this app may open. Try again in a moment.",
    "जाँच नहीं हो पाई कि यह ऐप खुल सकता है। थोड़ी देर में फिर से कोशिश करें।" },
  { "launch_failed", "The app could not start", "ऐप शुरू नहीं हो पाया" },
  { "minutes_warn", "Computer time ends soon", "कंप्यूटर का समय जल्द खत्म होगा" },
  { "student", "Student", "विद्यार्थी" },
  { "close", "Close", "बंद करें" },
  { "left_today", "left today", "आज बाकी" },
  { "pinned", "Pinned", "पिन किए गए" },
  { "all_apps", "All apps", "सभी ऐप" },
  { "pinned_only", "Pinned", "पिन किए गए" },
  { "notifications", "Notifications", "सूचनाएँ" },
  { "clear_all", "Clear all", "सब हटाएँ" },
  { "no_notifications", "No new notifications", "कोई नई सूचना नहीं" },
  { "now", "Now", "अभी" },
  { "min_ago", "%d min ago", "%d मिनट पहले" },
  { "night_light", "Night light", "नाइट लाइट" },
  { "bluetooth", "Bluetooth", "ब्लूटूथ" },
  { "bt_connected", "%d connected", "%d जुड़े हैं" },
  { "night_none", "Not on this screen", "इस स्क्रीन पर नहीं" },
  { "teacher_lock", "Your teacher has paused this computer", "आपके शिक्षक ने यह कंप्यूटर रोका है" },
  { "teacher_lock_body", "Look up at the front of the class.", "कक्षा में सामने की ओर देखें।" },
  { "screen_reader", "Screen reader", "स्क्रीन रीडर" },
  { "sr_none", "Not installed", "इंस्टॉल नहीं है" },
  { "dark_theme", "Dark theme", "डार्क थीम" },
  { "on", "On", "चालू" },
  { "off", "Off", "बंद" },
  { "language", "Language", "भाषा" },
  { "lang_name", "English", "हिंदी" },
  { "brightness", "Brightness", "चमक" },
  { "time_card", "%s of computer time left", "कंप्यूटर का %s समय बाकी" },
  { "time_ends", "Today ends at %s. Set by your guardian.", "आज %s बजे खत्म होगा। आपके अभिभावक ने तय किया है।" },
  { "no_limit", "No time limit today", "आज कोई समय सीमा नहीं" },
  { "battery_line", "%d%%, about %s left", "%d%%, लगभग %s बाकी" },
  { "battery_charging", "%d%%, charging", "%d%%, चार्ज हो रही है" },
  { "battery_full", "%d%%, plugged in", "%d%%, चार्जर लगा है" },
  { "settings", "Settings", "सेटिंग्स" },
  { "lock", "Lock", "लॉक करें" },
  { "unlock", "Unlock", "खोलें" },
  { "guardian", "Guardian", "अभिभावक" },
  { "guardian_pin", "Guardian PIN", "अभिभावक का PIN" },
  { "time_over_title", "Computer time is over", "कंप्यूटर का समय खत्म हो गया" },
  { "time_over_body", "Ask your guardian for more time.", "और समय के लिए अपने अभिभावक से कहें।" },
  { "pin_wrong", "That PIN is not right", "यह PIN सही नहीं है" },
  { "pin_wait", "Too many tries. Wait %d s.", "बहुत बार गलत हुआ। %d सेकंड रुकें।" },
  { "lock_time_left", "Computer time left today:", "आज कंप्यूटर का बाकी समय:" },
  { "shutdown_in", "The computer turns off at %s.", "कंप्यूटर %s बजे बंद होगा।" },
  { "back", "Back", "वापस" },
  { "networks", "Wi-Fi networks", "वाई-फ़ाई नेटवर्क" },
  { "khoj_os", "Khoj OS", "खोज OS" },
  /* The clock, one key per part of the day, so each language words it its own way. */
  { "time.morning", "%s am", "सुबह %s" },
  { "time.afternoon", "%s pm", "दोपहर %s" },
  { "time.evening", "%s pm", "शाम %s" },
  { "time.night", "%s pm", "रात %s" },
  { "time.lateNight", "%s am", "रात %s" },
  { NULL, NULL, NULL }
};

static char lang[3] = "en";

const char *shell_lang(void) { return lang; }

void shell_set_lang(const char *l) {
  const char *want = (l && !strcmp(l, "hi")) ? "hi" : "en";
  if (!strcmp(want, lang)) return;
  g_strlcpy(lang, want, sizeof lang);
  shell_changed();
}

const char *tr(const char *key) {
  for (const Str *s = strings; s->key; s++)
    if (!strcmp(s->key, key)) return !strcmp(lang, "hi") ? s->hi : s->en;
  return key;
}

char *fmt_minutes(int m) {
  gboolean hi = !strcmp(lang, "hi");
  if (m < 60) return g_strdup_printf(hi ? "%d मिनट" : "%d min", m);
  if (m % 60 == 0) return g_strdup_printf(hi ? "%d घंटे" : "%d h", m / 60);
  return g_strdup_printf(hi ? "%d घंटे %d मिनट" : "%d h %d min", m / 60, m % 60);
}

/* The taskbar's short form: "1 h 20 min" / "1 घं 20 मि". */
char *fmt_minutes_short(int m) {
  if (strcmp(lang, "hi")) return fmt_minutes(m);
  /* The taskbar's two lines: "1:20 घंटे" over "आज बाकी" (Devanagari abbreviations read as broken words). */
  if (m < 60) return g_strdup_printf("%d मिनट", m);
  return g_strdup_printf("%d:%02d घंटे", m / 60, m % 60);
}

static const char *days_en[] = { "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday" };
static const char *days_hi[] = { "रविवार", "सोमवार", "मंगलवार", "बुधवार", "गुरुवार", "शुक्रवार", "शनिवार" };
static const char *dshort_hi[] = { "रवि", "सोम", "मंगल", "बुध", "गुरु", "शुक्र", "शनि" };
static const char *d2_en[] = { "Su", "Mo", "Tu", "We", "Th", "Fr", "Sa" };
static const char *d2_hi[] = { "र", "सो", "मं", "बु", "गु", "शु", "श" };
static const char *months_en[] = { "January", "February", "March", "April", "May", "June", "July", "August",
                                   "September", "October", "November", "December" };
static const char *months_hi[] = { "जनवरी", "फ़रवरी", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अगस्त", "सितंबर",
                                   "अक्टूबर", "नवंबर", "दिसंबर" };

static gboolean is_hi(void) { return !strcmp(lang, "hi"); }
static int dow0(GDateTime *t) { return g_date_time_get_day_of_week(t) % 7; } /* 0 = Sunday */

const char *month_name(int m) { return (is_hi() ? months_hi : months_en)[CLAMP(m, 1, 12) - 1]; }
const char *weekday_short2(int d) { return (is_hi() ? d2_hi : d2_en)[d % 7]; }

char *fmt_clock(GDateTime *t) {
  int h = g_date_time_get_hour(t), m = g_date_time_get_minute(t), h12 = h % 12 ? h % 12 : 12;
  const char *key = h < 4 ? "time.lateNight" : h < 12 ? "time.morning" : h < 16 ? "time.afternoon"
                  : h < 20 ? "time.evening" : "time.night";
  g_autofree char *hm = g_strdup_printf("%d:%02d", h12, m);
  return g_strdup_printf(tr(key), hm);
}

char *fmt_date_short(GDateTime *t) {
  int d = g_date_time_get_day_of_month(t), mo = g_date_time_get_month(t);
  if (is_hi()) return g_strdup_printf("%s, %d %s", dshort_hi[dow0(t)], d, months_hi[mo - 1]);
  char m3[4];
  g_strlcpy(m3, months_en[mo - 1], sizeof m3);
  char d3[4];
  g_strlcpy(d3, days_en[dow0(t)], sizeof d3);
  return g_strdup_printf("%s, %d %s %d", d3, d, m3, g_date_time_get_year(t));
}

char *fmt_date_long(GDateTime *t) {
  return g_strdup_printf("%s, %d %s", (is_hi() ? days_hi : days_en)[dow0(t)], g_date_time_get_day_of_month(t),
                         month_name(g_date_time_get_month(t)));
}
