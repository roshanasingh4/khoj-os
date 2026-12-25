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
SRC = main.c i18n.c icon.c http.c apps.c policy.c system.c audio.c toplevels.c panel.c background.c bar.c \
      launcher.c quick.c notify.c power.c lock.c
OBJ = $(SRC:%.c=build/%.o) build/foreign-toplevel.o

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

build/%.o: %.c shell.h panel.h build/wlr-foreign-toplevel-management-unstable-v1-client-protocol.h
	@mkdir -p build
	$(CC) $(CFLAGS) -c -o $@ $<

clean:
	rm -rf build
.PHONY: clean
