/* SPDX-License-Identifier: GPL-2.0-only */
#ifndef LABWC_A11Y_KEYBOARD_MONITOR_H
#define LABWC_A11Y_KEYBOARD_MONITOR_H

#include <stdbool.h>

struct wl_event_loop;
struct wlr_keyboard;
struct wlr_keyboard_key_event;

/**
 * a11y_keyboard_monitor_init() - Offer org.freedesktop.a11y.KeyboardMonitor
 * on the session bus.
 * @loop: the compositor's event loop, which also drives the bus connection.
 *
 * Connects in the background and keeps trying if the session bus is not
 * there yet. Setting LABWC_A11Y_KEYBOARD_MONITOR=0 turns it off.
 */
void a11y_keyboard_monitor_init(struct wl_event_loop *loop);

void a11y_keyboard_monitor_finish(void);

/**
 * a11y_keyboard_monitor_filter_key() - Report a key event to the screen
 * reader and decide whether it keeps the key for itself.
 * @keyboard: the keyboard the event came from (its xkb state is read).
 * @event: the key event, before wlroots updates the xkb state.
 *
 * Return: true if a screen reader grabbed the key, so the compositor must not
 * handle it or send it to any client.
 */
bool a11y_keyboard_monitor_filter_key(struct wlr_keyboard *keyboard,
	struct wlr_keyboard_key_event *event);

#endif /* LABWC_A11Y_KEYBOARD_MONITOR_H */
