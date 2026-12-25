// SPDX-License-Identifier: GPL-2.0-only
/*
 * org.freedesktop.a11y.KeyboardMonitor
 *
 * A screen reader needs to hear every key press, and to keep some keys for
 * its own commands (Orca uses Insert or Caps Lock as its modifier). On X11
 * it can do this itself. On Wayland only the compositor sees the keys, so the
 * compositor offers this D-Bus interface on the session bus, and at-spi2-core
 * (AtspiDeviceA11yManager, used by Orca 48 and later) talks to it.
 *
 * The interface is the one mutter, KWin and niri implement; mutter keeps its
 * description in data/dbus-interfaces/org.freedesktop.a11y.xml. The grab
 * rules follow niri (src/dbus/freedesktop_a11y.rs). Access control follows
 * mutter: only the client that owns "org.gnome.Orca.KeyboardMonitor", the
 * name at-spi2-core requests for Orca, may watch or grab keys.
 *
 * The PointerLocator interface (mouse review) is not offered.
 */
#define _POSIX_C_SOURCE 200809L
#include "config.h"
#include <errno.h>
#include <poll.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <wayland-server-core.h>
#include <wlr/types/wlr_keyboard.h>
#include <wlr/util/log.h>
#include <xkbcommon/xkbcommon.h>
#if HAVE_LIBSYSTEMD
#include <systemd/sd-bus.h>
#elif HAVE_LIBELOGIND
#include <elogind/sd-bus.h>
#elif HAVE_BASU
#include <basu/sd-bus.h>
#endif
#include "common/mem.h"
#include "input/a11y-keyboard-monitor.h"

#define A11Y_BUS_NAME "org.freedesktop.a11y.Manager"
#define A11Y_OBJECT_PATH "/org/freedesktop/a11y/Manager"
#define A11Y_INTERFACE "org.freedesktop.a11y.KeyboardMonitor"
#define ALLOWED_CLIENT_NAME "org.gnome.Orca.KeyboardMonitor"

#define DBUS_NAME "org.freedesktop.DBus"
#define DBUS_PATH "/org/freedesktop/DBus"

/* Caps Lock (Lock) and Num Lock (Mod2) do not change which grab matches */
#define LOCK_MODS ((1u << 1) | (1u << 4))

#define RECONNECT_DELAY_MS 2000
#define DEFAULT_REPEAT_DELAY_MS 600
#define MAX_MODIFIERS 64
#define MAX_KEYSTROKES 8192
#define MAX_SUPPRESSED 32
#define MAX_MODIFIER_PRESSES 8

struct keystroke {
	uint32_t keysym;
	uint32_t mods;
};

struct client {
	struct wl_list link;
	char *name; /* unique bus name */
	bool watched;
	bool grabbed;
	uint32_t *modifiers; /* keysyms */
	size_t nr_modifiers;
	struct keystroke *keystrokes;
	size_t nr_keystrokes;
};

/* A key whose press went to the screen reader only */
struct suppressed_key {
	uint32_t keycode;
	xkb_keysym_t keysym;
};

struct modifier_press {
	xkb_keysym_t keysym;
	uint64_t time_ms;
};

static struct {
	struct wl_event_loop *loop;
	struct wl_event_source *timer;
	struct wl_event_source *fd_source;
	sd_bus *bus;
	bool connect_failed_before;
	char *allowed_owner; /* unique name owning ALLOWED_CLIENT_NAME */
	struct wl_list clients;
	struct suppressed_key suppressed[MAX_SUPPRESSED];
	size_t nr_suppressed;
	struct modifier_press presses[MAX_MODIFIER_PRESSES];
	size_t nr_presses;
} kbmon;

static void connect_bus(void);

static uint64_t
now_ms(void)
{
	struct timespec now;

	clock_gettime(CLOCK_MONOTONIC, &now);
	return (uint64_t)now.tv_sec * 1000 + (uint64_t)now.tv_nsec / 1000000;
}

static struct client *
client_find(const char *name)
{
	struct client *client;

	wl_list_for_each(client, &kbmon.clients, link) {
		if (!strcmp(client->name, name)) {
			return client;
		}
	}
	return NULL;
}

static struct client *
client_get(const char *name)
{
	struct client *client = client_find(name);

	if (!client) {
		client = znew(*client);
		client->name = xstrdup(name);
		wl_list_insert(&kbmon.clients, &client->link);
		wlr_log(WLR_INFO, "a11y: %s uses the keyboard monitor", name);
	}
	return client;
}

static void
client_destroy(struct client *client)
{
	wlr_log(WLR_INFO, "a11y: %s no longer uses the keyboard monitor",
		client->name);
	wl_list_remove(&client->link);
	free(client->modifiers);
	free(client->keystrokes);
	free(client->name);
	free(client);
}

/* Destroys every client except @keep (all of them if @keep is NULL) */
static void
clients_destroy_except(const char *keep)
{
	struct client *client, *tmp;

	wl_list_for_each_safe(client, tmp, &kbmon.clients, link) {
		if (!keep || strcmp(client->name, keep)) {
			client_destroy(client);
		}
	}
}

static void
set_allowed_owner(const char *owner)
{
	if (owner && !*owner) {
		owner = NULL;
	}
	free(kbmon.allowed_owner);
	kbmon.allowed_owner = owner ? xstrdup(owner) : NULL;
	/* Watches and grabs belong to the current owner only */
	clients_destroy_except(owner);
	wlr_log(WLR_INFO, "a11y: %s is owned by %s", ALLOWED_CLIENT_NAME,
		owner ? owner : "nobody");
}

static int
find_suppressed(uint32_t keycode)
{
	for (size_t i = 0; i < kbmon.nr_suppressed; i++) {
		if (kbmon.suppressed[i].keycode == keycode) {
			return (int)i;
		}
	}
	return -1;
}

static bool
keysym_is_suppressed(xkb_keysym_t keysym)
{
	for (size_t i = 0; i < kbmon.nr_suppressed; i++) {
		if (kbmon.suppressed[i].keysym == keysym) {
			return true;
		}
	}
	return false;
}

static void
add_suppressed(uint32_t keycode, xkb_keysym_t keysym)
{
	if (kbmon.nr_suppressed == MAX_SUPPRESSED) {
		/* Its release will reach the client, which ignores it */
		return;
	}
	kbmon.suppressed[kbmon.nr_suppressed].keycode = keycode;
	kbmon.suppressed[kbmon.nr_suppressed].keysym = keysym;
	kbmon.nr_suppressed++;
}

static void
remove_suppressed(int index)
{
	kbmon.nr_suppressed--;
	kbmon.suppressed[index] = kbmon.suppressed[kbmon.nr_suppressed];
}

static bool
client_grabs_key(struct client *client, uint32_t mods, xkb_keysym_t keysym)
{
	if (client->grabbed) {
		return true;
	}
	for (size_t i = 0; i < client->nr_modifiers; i++) {
		/* The screen reader's modifier, or a key pressed while it is down */
		if (client->modifiers[i] == keysym
				|| keysym_is_suppressed(client->modifiers[i])) {
			return true;
		}
	}
	for (size_t i = 0; i < client->nr_keystrokes; i++) {
		struct keystroke *k = &client->keystrokes[i];

		if (k->keysym == keysym
				&& (k->mods & ~LOCK_MODS) == (mods & ~LOCK_MODS)) {
			return true;
		}
	}
	return false;
}

static bool
is_grabbed_modifier(xkb_keysym_t keysym)
{
	struct client *client;

	wl_list_for_each(client, &kbmon.clients, link) {
		for (size_t i = 0; i < client->nr_modifiers; i++) {
			if (client->modifiers[i] == keysym) {
				return true;
			}
		}
	}
	return false;
}

/*
 * Returns true if the grabbed modifier @keysym was also pressed less than
 * @delay_ms ago. The time comes from our own clock, not from the event:
 * virtual keyboards may send any timestamp (wtype always sends 0).
 */
static bool
modifier_pressed_twice(xkb_keysym_t keysym, uint64_t delay_ms)
{
	uint64_t now = now_ms();

	for (size_t i = 0; i < kbmon.nr_presses; i++) {
		struct modifier_press *press = &kbmon.presses[i];

		if (press->keysym == keysym) {
			bool twice = now - press->time_ms <= delay_ms;

			press->time_ms = now;
			return twice;
		}
	}
	if (kbmon.nr_presses == MAX_MODIFIER_PRESSES) {
		/* Forget the oldest entry */
		memmove(&kbmon.presses[0], &kbmon.presses[1],
			(MAX_MODIFIER_PRESSES - 1) * sizeof(kbmon.presses[0]));
		kbmon.nr_presses--;
	}
	kbmon.presses[kbmon.nr_presses].keysym = keysym;
	kbmon.presses[kbmon.nr_presses].time_ms = now;
	kbmon.nr_presses++;
	return false;
}

static void
update_bus_events(void)
{
	if (!kbmon.bus) {
		return;
	}

	int events = sd_bus_get_events(kbmon.bus);
	uint32_t mask = WL_EVENT_READABLE;

	if (events > 0 && (events & POLLOUT)) {
		mask |= WL_EVENT_WRITABLE;
	}
	wl_event_source_fd_update(kbmon.fd_source, mask);

	uint64_t until;
	int delay_ms = 0;

	if (sd_bus_get_timeout(kbmon.bus, &until) >= 0 && until != UINT64_MAX) {
		struct timespec now;

		clock_gettime(CLOCK_MONOTONIC, &now);
		uint64_t now_usec = (uint64_t)now.tv_sec * 1000000
			+ (uint64_t)now.tv_nsec / 1000;
		if (until <= now_usec) {
			delay_ms = 1;
		} else if (until - now_usec > (uint64_t)INT32_MAX * 1000) {
			delay_ms = INT32_MAX;
		} else {
			delay_ms = (int)((until - now_usec + 999) / 1000);
		}
	}
	wl_event_source_timer_update(kbmon.timer, delay_ms);
}

static void
disconnect_bus(void)
{
	if (kbmon.fd_source) {
		wl_event_source_remove(kbmon.fd_source);
		kbmon.fd_source = NULL;
	}
	set_allowed_owner(NULL);
	kbmon.bus = sd_bus_flush_close_unref(kbmon.bus);
}

static void
schedule_reconnect(void)
{
	wl_event_source_timer_update(kbmon.timer, RECONNECT_DELAY_MS);
}

static void
process_bus(void)
{
	int ret;

	do {
		ret = sd_bus_process(kbmon.bus, NULL);
	} while (ret > 0);

	if (ret < 0) {
		wlr_log(WLR_ERROR, "a11y: lost the session bus: %s",
			strerror(-ret));
		disconnect_bus();
		schedule_reconnect();
		return;
	}
	update_bus_events();
}

static int
handle_bus_fd(int fd, uint32_t mask, void *data)
{
	process_bus();
	if (kbmon.bus && (mask & (WL_EVENT_HANGUP | WL_EVENT_ERROR))) {
		wlr_log(WLR_ERROR, "a11y: the session bus hung up");
		disconnect_bus();
		schedule_reconnect();
	}
	return 0;
}

static int
handle_timer(void *data)
{
	if (kbmon.bus) {
		process_bus();
	} else {
		connect_bus();
	}
	return 0;
}

static void
emit_key_event(const char *destination, bool released, uint32_t state,
		uint32_t keysym, uint32_t unichar, uint16_t keycode)
{
	sd_bus_message *msg = NULL;
	int ret = sd_bus_message_new_signal(kbmon.bus, &msg, A11Y_OBJECT_PATH,
		A11Y_INTERFACE, "KeyEvent");

	/* Unicast: only the client that asked gets the keys */
	if (ret >= 0) {
		ret = sd_bus_message_set_destination(msg, destination);
	}
	if (ret >= 0) {
		ret = sd_bus_message_append(msg, "buuuq", (int)released, state,
			keysym, unichar, keycode);
	}
	if (ret >= 0) {
		ret = sd_bus_send(kbmon.bus, msg, NULL);
	}
	if (ret < 0) {
		wlr_log(WLR_DEBUG, "a11y: cannot send a key event to %s: %s",
			destination, strerror(-ret));
	}
	sd_bus_message_unref(msg);
}

bool
a11y_keyboard_monitor_filter_key(struct wlr_keyboard *keyboard,
		struct wlr_keyboard_key_event *event)
{
	if (!kbmon.bus || !keyboard->xkb_state
			|| (wl_list_empty(&kbmon.clients) && !kbmon.nr_suppressed)) {
		return false;
	}

	struct xkb_state *state = keyboard->xkb_state;
	bool released = event->state == WL_KEYBOARD_KEY_STATE_RELEASED;
	xkb_keycode_t xkb_keycode = event->keycode + 8;
	xkb_keysym_t keysym = xkb_state_key_get_one_sym(state, xkb_keycode);

	if (keysym == XKB_KEY_NoSymbol) {
		const xkb_keysym_t *syms;

		if (xkb_state_key_get_syms(state, xkb_keycode, &syms) > 0) {
			keysym = syms[0];
		}
	}
	/* The X11 modifier bits, as at-spi2-core expects */
	uint32_t mods = xkb_state_serialize_mods(state,
		XKB_STATE_MODS_EFFECTIVE) & 0xff;
	uint32_t unichar = xkb_state_key_get_utf32(state, xkb_keycode);

	struct client *client;

	wl_list_for_each(client, &kbmon.clients, link) {
		if (client->watched || client_grabs_key(client, mods, keysym)) {
			emit_key_event(client->name, released, mods, keysym,
				unichar, (uint16_t)xkb_keycode);
		}
	}
	update_bus_events();

	/* Never take away the way to a text console */
	if (keysym >= XKB_KEY_XF86Switch_VT_1
			&& keysym <= XKB_KEY_XF86Switch_VT_12) {
		return false;
	}

	int index = find_suppressed(event->keycode);

	if (is_grabbed_modifier(keysym)) {
		if (released && index < 0) {
			/* Release of a second press, which went to the client */
			return false;
		}
		uint64_t delay = keyboard->repeat_info.delay > 0
			? (uint64_t)keyboard->repeat_info.delay
			: DEFAULT_REPEAT_DELAY_MS;
		if (!released && modifier_pressed_twice(keysym, delay)) {
			/* Pressed twice quickly: the key does its usual job */
			return false;
		}
	}

	if (released) {
		if (index >= 0) {
			remove_suppressed(index);
			return true;
		}
		return false;
	}
	if (index >= 0) {
		/* Already down, for example on a second keyboard */
		return true;
	}
	wl_list_for_each(client, &kbmon.clients, link) {
		if (client_grabs_key(client, mods, keysym)) {
			add_suppressed(event->keycode, keysym);
			return true;
		}
	}
	return false;
}

static int
check_sender(sd_bus_message *msg, sd_bus_error *error, const char **sender)
{
	*sender = sd_bus_message_get_sender(msg);
	if (!*sender || !kbmon.allowed_owner
			|| strcmp(*sender, kbmon.allowed_owner)) {
		return sd_bus_error_setf(error, SD_BUS_ERROR_ACCESS_DENIED,
			"Only the owner of %s may use the keyboard monitor",
			ALLOWED_CLIENT_NAME);
	}
	return 0;
}

enum client_flag {
	FLAG_GRABBED,
	FLAG_WATCHED,
};

static int
set_client_flag(sd_bus_message *msg, sd_bus_error *error,
		enum client_flag flag, bool value)
{
	const char *sender;
	int ret = check_sender(msg, error, &sender);

	if (ret < 0) {
		return ret;
	}

	struct client *client = value ? client_get(sender) : client_find(sender);

	if (client) {
		if (flag == FLAG_GRABBED) {
			client->grabbed = value;
		} else {
			client->watched = value;
		}
		wlr_log(WLR_DEBUG, "a11y: %s %s the keyboard", sender,
			flag == FLAG_GRABBED
				? (value ? "grabbed" : "ungrabbed")
				: (value ? "watches" : "stopped watching"));
	}
	return sd_bus_reply_method_return(msg, "");
}

static int
handle_grab_keyboard(sd_bus_message *msg, void *data, sd_bus_error *error)
{
	return set_client_flag(msg, error, FLAG_GRABBED, true);
}

static int
handle_ungrab_keyboard(sd_bus_message *msg, void *data, sd_bus_error *error)
{
	return set_client_flag(msg, error, FLAG_GRABBED, false);
}

static int
handle_watch_keyboard(sd_bus_message *msg, void *data, sd_bus_error *error)
{
	return set_client_flag(msg, error, FLAG_WATCHED, true);
}

static int
handle_unwatch_keyboard(sd_bus_message *msg, void *data, sd_bus_error *error)
{
	return set_client_flag(msg, error, FLAG_WATCHED, false);
}

static void *
grow(void *array, size_t count, size_t *capacity, size_t size)
{
	if (count < *capacity) {
		return array;
	}
	*capacity = *capacity ? *capacity * 2 : 16;
	return xrealloc(array, *capacity * size);
}

static int
handle_set_key_grabs(sd_bus_message *msg, void *data, sd_bus_error *error)
{
	const char *sender;
	int ret = check_sender(msg, error, &sender);

	if (ret < 0) {
		return ret;
	}

	uint32_t *modifiers = NULL;
	struct keystroke *keystrokes = NULL;
	size_t nr_modifiers = 0, nr_keystrokes = 0, capacity = 0;
	uint32_t keysym, mods;

	ret = sd_bus_message_enter_container(msg, 'a', "u");
	if (ret < 0) {
		goto out;
	}
	while ((ret = sd_bus_message_read(msg, "u", &keysym)) > 0) {
		if (nr_modifiers == MAX_MODIFIERS) {
			ret = sd_bus_error_set(error, SD_BUS_ERROR_LIMITS_EXCEEDED,
				"Too many modifiers");
			goto out;
		}
		modifiers = grow(modifiers, nr_modifiers, &capacity,
			sizeof(*modifiers));
		modifiers[nr_modifiers++] = keysym;
	}
	if (ret < 0) {
		goto out;
	}
	ret = sd_bus_message_exit_container(msg);
	if (ret < 0) {
		goto out;
	}

	capacity = 0;
	ret = sd_bus_message_enter_container(msg, 'a', "(uu)");
	if (ret < 0) {
		goto out;
	}
	while ((ret = sd_bus_message_read(msg, "(uu)", &keysym, &mods)) > 0) {
		if (nr_keystrokes == MAX_KEYSTROKES) {
			ret = sd_bus_error_set(error, SD_BUS_ERROR_LIMITS_EXCEEDED,
				"Too many keystrokes");
			goto out;
		}
		keystrokes = grow(keystrokes, nr_keystrokes, &capacity,
			sizeof(*keystrokes));
		keystrokes[nr_keystrokes].keysym = keysym;
		keystrokes[nr_keystrokes].mods = mods;
		nr_keystrokes++;
	}
	if (ret < 0) {
		goto out;
	}
	ret = sd_bus_message_exit_container(msg);
	if (ret < 0) {
		goto out;
	}

	struct client *client = client_get(sender);

	free(client->modifiers);
	free(client->keystrokes);
	client->modifiers = modifiers;
	client->nr_modifiers = nr_modifiers;
	client->keystrokes = keystrokes;
	client->nr_keystrokes = nr_keystrokes;
	modifiers = NULL;
	keystrokes = NULL;
	wlr_log(WLR_DEBUG, "a11y: %s grabs %zu modifiers and %zu keystrokes",
		sender, nr_modifiers, nr_keystrokes);
	ret = sd_bus_reply_method_return(msg, "");
out:
	free(modifiers);
	free(keystrokes);
	return ret;
}

static const sd_bus_vtable keyboard_monitor_vtable[] = {
	SD_BUS_VTABLE_START(0),
	SD_BUS_METHOD("GrabKeyboard", "", "", handle_grab_keyboard,
		SD_BUS_VTABLE_UNPRIVILEGED),
	SD_BUS_METHOD("UngrabKeyboard", "", "", handle_ungrab_keyboard,
		SD_BUS_VTABLE_UNPRIVILEGED),
	SD_BUS_METHOD("WatchKeyboard", "", "", handle_watch_keyboard,
		SD_BUS_VTABLE_UNPRIVILEGED),
	SD_BUS_METHOD("UnwatchKeyboard", "", "", handle_unwatch_keyboard,
		SD_BUS_VTABLE_UNPRIVILEGED),
	SD_BUS_METHOD("SetKeyGrabs", "aua(uu)", "", handle_set_key_grabs,
		SD_BUS_VTABLE_UNPRIVILEGED),
	SD_BUS_SIGNAL("KeyEvent", "buuuq", 0),
	SD_BUS_VTABLE_END
};

static int
handle_name_owner_changed(sd_bus_message *msg, void *data,
		sd_bus_error *error)
{
	const char *name, *old_owner, *new_owner;

	if (sd_bus_message_read(msg, "sss", &name, &old_owner, &new_owner) < 0) {
		return 0;
	}
	if (!strcmp(name, ALLOWED_CLIENT_NAME)) {
		set_allowed_owner(new_owner);
	} else if (name[0] == ':' && !*new_owner) {
		/* A client closed its connection: its grabs end */
		struct client *client = client_find(name);

		if (client) {
			client_destroy(client);
		}
	}
	return 0;
}

static int
handle_get_name_owner(sd_bus_message *reply, void *data, sd_bus_error *error)
{
	const char *owner;

	/* An error just means nobody owns the name yet */
	if (!sd_bus_message_is_method_error(reply, NULL)
			&& sd_bus_message_read(reply, "s", &owner) >= 0) {
		set_allowed_owner(owner);
	}
	return 0;
}

static int
handle_request_name(sd_bus_message *reply, void *data, sd_bus_error *error)
{
	const sd_bus_error *e = sd_bus_message_get_error(reply);

	if (e) {
		wlr_log(WLR_ERROR, "a11y: cannot own %s: %s", A11Y_BUS_NAME,
			e->message ? e->message : e->name);
	} else {
		wlr_log(WLR_INFO, "a11y: keyboard monitor ready as %s",
			A11Y_BUS_NAME);
	}
	return 0;
}

static void
connect_bus(void)
{
	sd_bus *bus = NULL;
	int ret = sd_bus_open_user(&bus);

	if (ret >= 0) {
		ret = sd_bus_add_object_vtable(bus, NULL, A11Y_OBJECT_PATH,
			A11Y_INTERFACE, keyboard_monitor_vtable, NULL);
	}
	if (ret >= 0) {
		ret = sd_bus_match_signal_async(bus, NULL, DBUS_NAME, DBUS_PATH,
			DBUS_NAME, "NameOwnerChanged",
			handle_name_owner_changed, NULL, NULL);
	}
	if (ret >= 0) {
		/* Sent after AddMatch, so later changes arrive as signals */
		ret = sd_bus_call_method_async(bus, NULL, DBUS_NAME, DBUS_PATH,
			DBUS_NAME, "GetNameOwner", handle_get_name_owner, NULL,
			"s", ALLOWED_CLIENT_NAME);
	}
	if (ret >= 0) {
		ret = sd_bus_request_name_async(bus, NULL, A11Y_BUS_NAME, 0,
			handle_request_name, NULL);
	}
	if (ret >= 0) {
		ret = sd_bus_get_fd(bus);
	}
	if (ret >= 0) {
		kbmon.fd_source = wl_event_loop_add_fd(kbmon.loop, ret,
			WL_EVENT_READABLE, handle_bus_fd, NULL);
		if (!kbmon.fd_source) {
			ret = -ENOMEM;
		}
	}
	if (ret < 0) {
		wlr_log(kbmon.connect_failed_before ? WLR_DEBUG : WLR_ERROR,
			"a11y: cannot use the session bus (%s); trying again",
			strerror(-ret));
		kbmon.connect_failed_before = true;
		sd_bus_flush_close_unref(bus);
		schedule_reconnect();
		return;
	}

	kbmon.bus = bus;
	kbmon.connect_failed_before = false;
	update_bus_events();
}

void
a11y_keyboard_monitor_init(struct wl_event_loop *loop)
{
	const char *env = getenv("LABWC_A11Y_KEYBOARD_MONITOR");

	wl_list_init(&kbmon.clients);
	if (env && (!strcmp(env, "0") || !strcmp(env, "no"))) {
		wlr_log(WLR_INFO, "a11y: keyboard monitor turned off");
		return;
	}

	kbmon.loop = loop;
	kbmon.timer = wl_event_loop_add_timer(loop, handle_timer, NULL);
	if (!kbmon.timer) {
		wlr_log(WLR_ERROR, "a11y: cannot add a timer");
		kbmon.loop = NULL;
		return;
	}
	connect_bus();
}

void
a11y_keyboard_monitor_finish(void)
{
	if (!kbmon.loop) {
		return;
	}
	disconnect_bus();
	wl_event_source_remove(kbmon.timer);
	kbmon.timer = NULL;
	kbmon.loop = NULL;
}
