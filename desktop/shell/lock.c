/* The lock screen (Abhrak): the wallpaper with a large clock, the student, and today's time left.
 *  - Locked by the student (Super+L, the power menu): Enter or the arrow unlocks. Students have no PIN on Khoj OS.
 *  - Computer time is over (khoj-policyd now_allowed false): only a guardian can unlock, with the guardian PIN,
 *    which asks khoj-policyd for 30 more minutes (POST /v1/extend). The "Guardian" button gives the same PIN field
 *    on a normal lock (POST /v1/pin/check).
 * A full-screen overlay layer surface with the keyboard to itself. */
#include "shell.h"
#include <gtk4-layer-shell.h>
#include <json-glib/json-glib.h>
#include <string.h>

static GtkWindow *win;
static GtkWidget *pic, *time_l, *date_l, *name_l, *cls_l, *msg_t, *msg_b, *unlock_btn, *unlock_l, *pin_box, *pin;
static GtkWidget *avatar_l, *guard_av, *open_l, *power_l, *switch_btn, *switch_l;
static GtkWidget *err_l, *pill, *pill_ring, *pill_l, *guard_btn, *guard_l, *lang_l, *bat_box, *bat_l, *net_icon;
static gboolean active, time_over, guardian_mode;
static gboolean remote;   /* locked from the dashboard (policyd "locked"): the PIN unlocks with POST /v1/unlock */
static char *teacher_msg;        /* the class teacher's lock (classroom.c), NULL when none */
static gboolean teacher_raised;  /* the teacher's lock put the lock screen up (it was not already locked) */
static guint tick_id;

gboolean lock_active(void) { return active; }

static void set_mode(void) {
  if (teacher_msg) {   /* nothing to unlock with: it lifts when the teacher unlocks */
    gtk_widget_set_visible(unlock_btn, FALSE);
    gtk_widget_set_visible(pin_box, FALSE);
    gtk_widget_set_visible(guard_btn, FALSE);
    gtk_widget_set_visible(msg_t, TRUE);
    gtk_widget_set_visible(msg_b, TRUE);
    gtk_widget_set_visible(err_l, FALSE);
    return;
  }
  gboolean pinmode = time_over || remote || guardian_mode;
  gtk_widget_set_visible(unlock_btn, !pinmode);
  gtk_widget_set_visible(pin_box, pinmode);
  gtk_widget_set_visible(msg_t, time_over || remote);
  gtk_widget_set_visible(msg_b, time_over || remote);
  gtk_widget_set_visible(guard_btn, !pinmode);
  gtk_widget_set_visible(err_l, FALSE);
  if (pinmode) gtk_widget_grab_focus(pin);
  else gtk_widget_grab_focus(unlock_btn);
}

void lock_update(void) {
  if (!win || !active) return;
  GdkPaintable *p = lock_wallpaper_paintable();
  if (p && gtk_picture_get_paintable(GTK_PICTURE(pic)) != p) gtk_picture_set_paintable(GTK_PICTURE(pic), p);
  GDateTime *now = g_date_time_new_now_local();
  int h = g_date_time_get_hour(now);
  g_autofree char *t = g_strdup_printf("%d:%02d", h % 12 ? h % 12 : 12, g_date_time_get_minute(now));
  g_autofree char *d = fmt_date_long(now);
  gtk_label_set_text(GTK_LABEL(time_l), t);
  gtk_label_set_text(GTK_LABEL(date_l), d);
  g_date_time_unref(now);
  const PolicyState *ps = policy();
  /* Who: the family profile, else the student policyd names, else "Student". */
  const char *who = profile_active() ? profile_name() : ps->student_name ? ps->student_name : tr("student");
  gtk_label_set_text(GTK_LABEL(name_l), who);
  g_autofree char *initial = first_grapheme(who);
  gtk_label_set_text(GTK_LABEL(avatar_l), initial);
  /* The class line only when something says the class (docs/contracts.md, "Desktop session"): policyd's "student",
   * else the class this computer is paired with. Never the computer's name. */
  g_autofree char *cls = ps->student_class
                           ? (ps->student_section ? trf("class_n_section", ps->student_class, ps->student_section, NULL)
                                                  : trf("class_n", ps->student_class, NULL))
                           : profile_active() ? NULL   /* a family profile: only the class it set itself */
                                              : g_strdup(classroom_class_name());   /* a school PC paired with a class */
  gtk_label_set_text(GTK_LABEL(cls_l), cls ? cls : "");
  gtk_widget_set_visible(cls_l, cls != NULL);
  /* Time over: when the computer opens again (policyd's next_change). */
  g_autofree char *again = NULL;
  if (time_over && ps->next_change) {
    GDateTime *at = g_date_time_to_local(ps->next_change), *now2 = g_date_time_new_now_local();
    g_autofree char *clock = fmt_clock(at);
    int days = g_date_time_get_day_of_year(at) - g_date_time_get_day_of_year(now2) +
               (g_date_time_get_year(at) - g_date_time_get_year(now2)) * 365;
    if (days <= 0) again = trf("open_again_today", clock, NULL);
    else if (days == 1) again = trf("open_again_tomorrow", clock, NULL);
    else {
      g_autofree char *day = fmt_date_long(at);
      again = trf("open_again_on", day, clock, NULL);
    }
    g_date_time_unref(at);
    g_date_time_unref(now2);
  }
  gtk_widget_set_visible(open_l, again != NULL && !teacher_msg && !remote);
  if (again) gtk_label_set_text(GTK_LABEL(open_l), again);
  gtk_label_set_text(GTK_LABEL(power_l), tr("poweroff"));
  gtk_label_set_text(GTK_LABEL(msg_t), tr("time_over_title"));
  if (teacher_msg) {
    gtk_label_set_text(GTK_LABEL(msg_t), tr("teacher_lock"));
    gtk_label_set_text(GTK_LABEL(msg_b), *teacher_msg ? teacher_msg : tr("teacher_lock_body"));
  } else if (remote) {
    gtk_label_set_text(GTK_LABEL(msg_t), tr("remote_lock_title"));
    gtk_label_set_text(GTK_LABEL(msg_b), tr("remote_lock_body"));
  } else if (ps->shutdown_at) {
    GDateTime *local = g_date_time_to_local(ps->shutdown_at);
    g_autofree char *at = fmt_clock(local);
    g_autofree char *m = trf("shutdown_in", at, NULL);
    g_autofree char *b = g_strdup_printf("%s %s", tr("time_over_body"), m);
    gtk_label_set_text(GTK_LABEL(msg_b), b);
    g_date_time_unref(local);
  } else {
    gtk_label_set_text(GTK_LABEL(msg_b), tr("time_over_body"));
  }
  gtk_label_set_text(GTK_LABEL(unlock_l), tr("unlock"));
  g_object_set(pin, "placeholder-text", tr("guardian_pin"), NULL);
  gtk_label_set_text(GTK_LABEL(guard_l), tr("guardian"));   /* "Parent or teacher" */
  g_autofree char *gi = first_grapheme(tr("guardian"));
  gtk_label_set_text(GTK_LABEL(guard_av), gi);
  gtk_label_set_text(GTK_LABEL(switch_l), tr("switch_profile"));
  /* Back to the profile picker: another child's turn, also when this one's time is over; not while the teacher or
   * the guardian has locked the computer. */
  gtk_widget_set_visible(switch_btn, profile_active() && !teacher_msg && !remote && !guardian_mode);
  gboolean limit = ps->known && ps->time_left >= 0 && !time_over && !remote;
  gtk_widget_set_visible(pill, limit);
  if (limit) {
    g_autofree char *m = fmt_minutes(ps->time_left);
    GDateTime *now3 = g_date_time_new_now_local(), *end = g_date_time_add_minutes(now3, ps->time_left);
    g_autofree char *at = fmt_clock(end);
    g_date_time_unref(now3);
    g_date_time_unref(end);
    g_autofree char *line = trf("lock_locks_at", at, NULL);
    g_autofree char *mk = g_markup_printf_escaped("%s <span alpha=\"70%%\">(%s)</span>", line, m);
    gtk_label_set_markup(GTK_LABEL(pill_l), mk);
    k_ring_set(K_RING(pill_ring), policy_time_fraction());
  }
  gtk_label_set_text(GTK_LABEL(lang_l), lang_display_name(shell_lang()));
  const SysState *s = sys();
  gtk_widget_set_visible(bat_box, s->battery);
  if (s->battery) {
    g_autofree char *b = g_strdup_printf("%d%%", s->bat_percent);
    gtk_label_set_text(GTK_LABEL(bat_l), b);
  }
  gboolean online = s->nm && (!strcmp(s->net_state, "connected") || !strcmp(s->net_state, "limited"));
  gtk_widget_set_opacity(net_icon, online ? 1 : 0.5);
}

static gboolean tick(gpointer d) {
  (void)d;
  lock_update();
  return G_SOURCE_CONTINUE;
}

void lock_show(gboolean over) {
  if (!win) return;
  if (active && time_over == over) return;
  shell_close_panels();
  time_over = over;
  guardian_mode = FALSE;
  active = TRUE;
  g_message("lock: %s", over ? "computer time is over" : "locked");
  gtk_editable_set_text(GTK_EDITABLE(pin), "");
  gtk_window_present(win);
  set_mode();
  lock_update();
  if (!tick_id) tick_id = g_timeout_add_seconds(10, tick, NULL);
}

static void really_unlock(void) {
  active = FALSE;
  time_over = guardian_mode = remote = FALSE;
  gtk_editable_set_text(GTK_EDITABLE(pin), "");
  gtk_widget_set_visible(GTK_WIDGET(win), FALSE);
  if (tick_id) { g_source_remove(tick_id); tick_id = 0; }
  g_message("lock: unlocked");
}

/* Locked by the guardian or the school from the dashboard (policyd "locked"): over every window until the dashboard
 * unlocks or a guardian types the PIN here (POST /v1/unlock). */
void lock_remote(gboolean on) {
  if (!win || on == remote) return;
  remote = on;
  g_message("lock: %s", on ? "locked by the guardian" : "the guardian's lock lifted");
  if (on) {
    if (!active) {
      shell_close_panels();
      active = TRUE;
      guardian_mode = FALSE;
      gtk_editable_set_text(GTK_EDITABLE(pin), "");
      gtk_window_present(win);
      if (!tick_id) tick_id = g_timeout_add_seconds(10, tick, NULL);
    }
  } else if (active && !time_over && !teacher_msg) {
    really_unlock();
    return;
  }
  set_mode();
  lock_update();
}

void lock_unlock(void) {
  if (active && !time_over && !remote && !teacher_msg) really_unlock();
}

void lock_hide(void) {
  if (!active || !time_over) return;
  if (teacher_msg) { time_over = FALSE; teacher_raised = TRUE; set_mode(); lock_update(); return; }
  really_unlock();
}

/* The class teacher's lock, over every window, with the teacher's message; message NULL lifts it. */
void lock_teacher(const char *message) {
  if (!win || !g_strcmp0(message, teacher_msg)) return;
  gboolean was = teacher_msg != NULL;
  g_free(teacher_msg);
  teacher_msg = g_strdup(message);
  if (teacher_msg) {
    if (!was) teacher_raised = !active;
    g_message("lock: the teacher locked this computer");
    if (!active) {
      shell_close_panels();
      active = TRUE;
      guardian_mode = FALSE;
      gtk_window_present(win);
      if (!tick_id) tick_id = g_timeout_add_seconds(10, tick, NULL);
    }
    set_mode();
    lock_update();
  } else if (active) {
    g_message("lock: the teacher unlocked this computer");
    if (time_over || !teacher_raised) { set_mode(); lock_update(); }
    else really_unlock();
  }
}

static void on_unlock(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  if (!time_over && !remote && !teacher_msg) really_unlock();
}

static void on_switch(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  profile_switch();
}

static void on_guardian(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  guardian_mode = TRUE;
  set_mode();
}

static void pin_answer(int status, const char *body, gpointer d) {
  (void)d;
  g_message("lock: policyd answered %d", status);
  if (status == 200 || status == 204) {
    really_unlock();
    policy_refresh();
    return;
  }
  g_autofree char *msg = NULL;
  JsonParser *p = json_parser_new();
  if (json_parser_load_from_data(p, body, -1, NULL) && JSON_NODE_HOLDS_OBJECT(json_parser_get_root(p))) {
    JsonObject *o = json_node_get_object(json_parser_get_root(p));
    if (status == 429) {
      g_autofree char *w = g_strdup_printf("%d", (int)json_object_get_int_member_with_default(o, "retry_after", 30));
      msg = trf("pin_wait", w, NULL);
    }
  }
  g_object_unref(p);
  if (!msg) msg = g_strdup(status == 0 ? tr("policy_down") : tr("pin_wrong"));
  gtk_label_set_text(GTK_LABEL(err_l), msg);
  gtk_widget_set_visible(err_l, TRUE);
  gtk_widget_set_sensitive(pin_box, TRUE);
  gtk_widget_grab_focus(pin);
}

static void on_pin(void) {
  const char *v = gtk_editable_get_text(GTK_EDITABLE(pin));
  if (!v || !*v) return;
  JsonBuilder *b = json_builder_new();
  json_builder_begin_object(b);
  json_builder_set_member_name(b, "guardian_pin");
  json_builder_add_string_value(b, v);
  if (time_over && !remote) {
    json_builder_set_member_name(b, "minutes");
    json_builder_add_int_value(b, 30);
  }
  json_builder_end_object(b);
  JsonGenerator *g = json_generator_new();
  JsonNode *root = json_builder_get_root(b);
  json_generator_set_root(g, root);
  char *body = json_generator_to_data(g, NULL);
  http_request("POST", POLICYD_PORT, remote ? "/v1/unlock" : time_over ? "/v1/extend" : "/v1/pin/check", body, pin_answer, NULL);
  memset(body, 0, strlen(body));
  g_free(body);
  json_node_unref(root);
  g_object_unref(g);
  g_object_unref(b);
  gtk_editable_set_text(GTK_EDITABLE(pin), "");
  gtk_widget_set_sensitive(pin_box, FALSE);
}
static void on_pin_activate(GtkEntry *e, gpointer d) { (void)e; (void)d; on_pin(); }
static void on_pin_go(GtkButton *b, gpointer d) { (void)b; (void)d; on_pin(); }
static void on_power(GtkButton *b, gpointer d) { (void)b; (void)d; power_show(TRUE); }
static void on_lang(GtkButton *b, gpointer d) {
  (void)b; (void)d;
  /* The lock screen's language button steps through the eight languages. */
  guint n;
  const KLang *ls = shell_languages(&n);
  guint i = 0;
  while (i < n && strcmp(ls[i].code, shell_lang())) i++;
  shell_set_lang(ls[(i + 1) % n].code);
  lock_update();
}

static gboolean key(GtkEventControllerKey *k, guint keyval, guint code, GdkModifierType st, gpointer d) {
  (void)k; (void)code; (void)st; (void)d;
  if (keyval == GDK_KEY_Escape && guardian_mode && !time_over && !remote) { guardian_mode = FALSE; set_mode(); return TRUE; }
  return FALSE;
}

static GtkWidget *label(const char *css) {
  GtkWidget *l = gtk_label_new(NULL);
  gtk_widget_add_css_class(l, css);
  return l;
}

static GtkWidget *avatar(const char *letter, GtkWidget **label) {
  GtkWidget *a = gtk_center_box_new();
  gtk_widget_add_css_class(a, "avatar");
  gtk_widget_set_halign(a, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(a, GTK_ALIGN_CENTER);
  GtkWidget *l = gtk_label_new(letter);
  gtk_center_box_set_center_widget(GTK_CENTER_BOX(a), l);
  if (label) *label = l;
  return a;
}

void lock_init(void) {
  win = layer_window("khoj-lock", GTK_LAYER_SHELL_LAYER_OVERLAY, FALSE);
  for (int e = 0; e < GTK_LAYER_SHELL_EDGE_ENTRY_NUMBER; e++) gtk_layer_set_anchor(win, e, TRUE);
  gtk_layer_set_exclusive_zone(win, -1);
  gtk_layer_set_keyboard_mode(win, GTK_LAYER_SHELL_KEYBOARD_MODE_EXCLUSIVE);
  GtkWidget *ov = gtk_overlay_new();
  gtk_widget_add_css_class(ov, "lock");
  pic = gtk_picture_new();
  gtk_picture_set_content_fit(GTK_PICTURE(pic), GTK_CONTENT_FIT_COVER);
  gtk_overlay_set_child(GTK_OVERLAY(ov), pic);
  GtkWidget *shade = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_add_css_class(shade, "lock-shade");
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), shade);

  GtkWidget *top = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(top, GTK_ALIGN_START);
  gtk_widget_set_halign(top, GTK_ALIGN_CENTER);
  gtk_widget_set_margin_top(top, 54);
  time_l = label("lock-time-big");
  gtk_widget_add_css_class(time_l, "num");
  date_l = label("lock-date");
  gtk_box_append(GTK_BOX(top), time_l);
  gtk_box_append(GTK_BOX(top), date_l);
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), top);

  GtkWidget *user = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_valign(user, GTK_ALIGN_END);
  gtk_widget_set_halign(user, GTK_ALIGN_CENTER);
  gtk_widget_set_margin_bottom(user, 74);
  gtk_box_append(GTK_BOX(user), avatar("S", &avatar_l));
  name_l = label("lock-name");
  cls_l = label("lock-cls");
  gtk_box_append(GTK_BOX(user), name_l);
  gtk_box_append(GTK_BOX(user), cls_l);
  msg_t = label("lock-name");
  gtk_widget_add_css_class(msg_t, "lock-title");
  msg_b = label("lock-msg");
  gtk_label_set_wrap(GTK_LABEL(msg_b), TRUE);
  gtk_label_set_justify(GTK_LABEL(msg_b), GTK_JUSTIFY_CENTER);
  gtk_label_set_max_width_chars(GTK_LABEL(msg_b), 44);
  gtk_box_append(GTK_BOX(user), msg_t);
  gtk_box_append(GTK_BOX(user), msg_b);
  open_l = label("lock-msg");
  gtk_label_set_wrap(GTK_LABEL(open_l), TRUE);
  gtk_label_set_justify(GTK_LABEL(open_l), GTK_JUSTIFY_CENTER);
  gtk_label_set_max_width_chars(GTK_LABEL(open_l), 44);
  gtk_widget_set_visible(open_l, FALSE);
  gtk_box_append(GTK_BOX(user), open_l);

  /* the student's way back in: a filled 48 px button that says what it does, not a field */
  unlock_btn = gtk_button_new();
  gtk_widget_add_css_class(unlock_btn, "lock-go");
  gtk_widget_set_halign(unlock_btn, GTK_ALIGN_CENTER);
  GtkWidget *ur = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
  gtk_widget_set_halign(ur, GTK_ALIGN_CENTER);
  gtk_box_append(GTK_BOX(ur), k_icon_new("unlock", 18));
  unlock_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(ur), unlock_l);
  gtk_button_set_child(GTK_BUTTON(unlock_btn), ur);
  g_signal_connect(unlock_btn, "clicked", G_CALLBACK(on_unlock), NULL);
  gtk_box_append(GTK_BOX(user), unlock_btn);

  /* the guardian PIN */
  pin_box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
  gtk_widget_set_halign(pin_box, GTK_ALIGN_CENTER);
  GtkWidget *pin_ov = gtk_overlay_new();
  pin = gtk_password_entry_new();
  gtk_widget_add_css_class(pin, "pin");
  g_signal_connect(pin, "activate", G_CALLBACK(on_pin_activate), NULL);
  gtk_overlay_set_child(GTK_OVERLAY(pin_ov), pin);
  GtkWidget *go = gtk_button_new();
  gtk_widget_add_css_class(go, "pin-go");
  gtk_widget_set_halign(go, GTK_ALIGN_END);
  gtk_widget_set_valign(go, GTK_ALIGN_CENTER);
  gtk_widget_set_margin_end(go, 4);
  gtk_button_set_child(GTK_BUTTON(go), k_icon_new("send", 15));
  g_signal_connect(go, "clicked", G_CALLBACK(on_pin_go), NULL);
  gtk_overlay_add_overlay(GTK_OVERLAY(pin_ov), go);
  gtk_box_append(GTK_BOX(pin_box), pin_ov);
  gtk_box_append(GTK_BOX(user), pin_box);
  err_l = label("lock-err");
  gtk_box_append(GTK_BOX(user), err_l);

  pill = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
  gtk_widget_add_css_class(pill, "lock-pill");
  gtk_widget_set_halign(pill, GTK_ALIGN_CENTER);
  pill_ring = k_ring_new(28, 3);
  pill_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(pill), pill_ring);
  gtk_box_append(GTK_BOX(pill), pill_l);
  gtk_box_append(GTK_BOX(user), pill);
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), user);

  GtkWidget *other = gtk_box_new(GTK_ORIENTATION_VERTICAL, 4);
  gtk_widget_add_css_class(other, "lock-other");
  gtk_widget_set_halign(other, GTK_ALIGN_START);
  gtk_widget_set_valign(other, GTK_ALIGN_END);
  gtk_widget_set_margin_start(other, 22);
  gtk_widget_set_margin_bottom(other, 20);
  guard_btn = gtk_button_new();
  GtkWidget *gr = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_box_append(GTK_BOX(gr), avatar("P", &guard_av));
  guard_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(gr), guard_l);
  gtk_button_set_child(GTK_BUTTON(guard_btn), gr);
  g_signal_connect(guard_btn, "clicked", G_CALLBACK(on_guardian), NULL);
  gtk_widget_set_halign(guard_btn, GTK_ALIGN_START);   /* each as wide as its words */
  gtk_box_append(GTK_BOX(other), guard_btn);
  switch_btn = gtk_button_new();
  GtkWidget *sw = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  GtkWidget *swi = gtk_center_box_new();
  gtk_widget_add_css_class(swi, "avatar");
  gtk_widget_add_css_class(swi, "switch");
  gtk_widget_set_valign(swi, GTK_ALIGN_CENTER);
  gtk_center_box_set_center_widget(GTK_CENTER_BOX(swi), k_icon_new("user", 14));
  gtk_box_append(GTK_BOX(sw), swi);
  switch_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(sw), switch_l);
  gtk_button_set_child(GTK_BUTTON(switch_btn), sw);
  gtk_widget_set_visible(switch_btn, FALSE);
  gtk_widget_set_halign(switch_btn, GTK_ALIGN_START);
  g_signal_connect(switch_btn, "clicked", G_CALLBACK(on_switch), NULL);
  gtk_box_prepend(GTK_BOX(other), switch_btn);
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), other);

  GtkWidget *tray = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
  gtk_widget_add_css_class(tray, "lock-tray");
  gtk_widget_set_halign(tray, GTK_ALIGN_END);
  gtk_widget_set_valign(tray, GTK_ALIGN_END);
  gtk_widget_set_margin_end(tray, 22);
  gtk_widget_set_margin_bottom(tray, 20);
  GtkWidget *lb = gtk_button_new();
  lang_l = gtk_label_new(NULL);
  gtk_button_set_child(GTK_BUTTON(lb), lang_l);
  g_signal_connect(lb, "clicked", G_CALLBACK(on_lang), NULL);
  gtk_box_append(GTK_BOX(tray), lb);
  GtkWidget *nb = gtk_button_new();
  net_icon = k_icon_new("wifi", 18);
  gtk_button_set_child(GTK_BUTTON(nb), net_icon);
  gtk_widget_set_can_target(nb, FALSE);
  gtk_box_append(GTK_BOX(tray), nb);
  bat_box = gtk_button_new();
  GtkWidget *br = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_box_append(GTK_BOX(br), k_icon_new("battery", 18));
  bat_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(br), bat_l);
  gtk_button_set_child(GTK_BUTTON(bat_box), br);
  gtk_widget_set_can_target(bat_box, FALSE);
  gtk_box_append(GTK_BOX(tray), bat_box);
  GtkWidget *pb = gtk_button_new();
  GtkWidget *pr = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
  gtk_box_append(GTK_BOX(pr), k_icon_new("power", 18));
  power_l = gtk_label_new(NULL);
  gtk_box_append(GTK_BOX(pr), power_l);
  gtk_button_set_child(GTK_BUTTON(pb), pr);
  g_signal_connect(pb, "clicked", G_CALLBACK(on_power), NULL);
  gtk_box_append(GTK_BOX(tray), pb);
  gtk_overlay_add_overlay(GTK_OVERLAY(ov), tray);

  GtkEventController *k = gtk_event_controller_key_new();
  g_signal_connect(k, "key-pressed", G_CALLBACK(key), NULL);
  gtk_widget_add_controller(GTK_WIDGET(win), k);
  gtk_window_set_child(win, ov);
}
