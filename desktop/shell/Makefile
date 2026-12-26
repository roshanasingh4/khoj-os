# khoj-shell. Built only in CI, inside a debian:trixie container (desktop/build-in-container.sh).
# gtk4-layer-shell must come before libwayland-client on the link line (it wraps libwayland's calls).
PKGS_LS = gtk4-layer-shell-0
PKGS = gtk4 gtk4-wayland json-glib-1.0 librsvg-2.0 alsa wayland-client
CFLAGS ?= -O2 -g
CFLAGS += -std=gnu11 -Wall -Wextra -Wno-unused-parameter -Werror=implicit-function-declaration \
          -Werror=incompatible-pointer-types -D_FORTIFY_SOURCE=2 -fstack-protector-strong \
          $(shell pkg-config --cflags $(PKGS_LS) $(PKGS)) -Ibuild
LDFLAGS += -Wl,-z,relro,-z,now -Wl,--as-needed
LIBS = $(shell pkg-config --libs $(PKGS_LS)) $(shell pkg-config --libs $(PKGS)) -lm

PROTO = protocol/wlr-foreign-toplevel-management-unstable-v1.xml
GAMMA = protocol/wlr-gamma-control-unstable-v1.xml
HDRS = build/wlr-foreign-toplevel-management-unstable-v1-client-protocol.h build/wlr-gamma-control-unstable-v1-client-protocol.h
SRC = main.c i18n.c icon.c http.c apps.c policy.c system.c audio.c toplevels.c panel.c background.c bar.c \
      launcher.c quick.c notify.c power.c lock.c nightlight.c portal.c classroom.c screenreader.c setup.c a11y.c osk.c focus.c khojurl.c feed.c lockwarn.c profile.c flatpak.c sysnotice.c khoj-i18n.c
OBJ = $(SRC:%.c=build/%.o) build/foreign-toplevel.o build/gamma-control.o

build/khoj-shell: $(OBJ)
	$(CC) $(LDFLAGS) -o $@ $(OBJ) $(LIBS)

build/wlr-foreign-toplevel-management-unstable-v1-client-protocol.h: $(PROTO)
	@mkdir -p build
	wayland-scanner client-header $< $@

build/foreign-toplevel.c: $(PROTO)
	@mkdir -p build
	wayland-scanner private-code $< $@

build/foreign-toplevel.o: build/foreign-toplevel.c
	$(CC) $(CFLAGS) -c -o $@ $<

build/wlr-gamma-control-unstable-v1-client-protocol.h: $(GAMMA)
	@mkdir -p build
	wayland-scanner client-header $< $@

build/gamma-control.c: $(GAMMA)
	@mkdir -p build
	wayland-scanner private-code $< $@

build/gamma-control.o: build/gamma-control.c
	$(CC) $(CFLAGS) -c -o $@ $<

build/%.o: %.c shell.h panel.h khoj-i18n.h $(HDRS)
	@mkdir -p build
	$(CC) $(CFLAGS) -c -o $@ $<

clean:
	rm -rf build
.PHONY: clean
