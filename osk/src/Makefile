# khoj-osk. Built only in CI, inside a debian:trixie container (osk/ci/trixie-build.sh).
# gtk4-layer-shell must come before libwayland-client on the link line (it wraps libwayland's calls).
PKGS_LS = gtk4-layer-shell-0
PKGS = gtk4 gtk4-wayland gio-unix-2.0 json-glib-1.0 librsvg-2.0 alsa wayland-client
CFLAGS ?= -O2 -g
CFLAGS += -std=gnu11 -Wall -Wextra -Wno-unused-parameter -Werror=implicit-function-declaration \
          -Werror=incompatible-pointer-types -D_FORTIFY_SOURCE=2 -fstack-protector-strong \
          $(shell pkg-config --cflags $(PKGS_LS) $(PKGS)) -Ibuild
LDFLAGS += -Wl,-z,relro,-z,now -Wl,--as-needed
LIBS = $(shell pkg-config --libs $(PKGS_LS)) $(shell pkg-config --libs $(PKGS)) -lm -lpthread

PROTO = protocol/virtual-keyboard-unstable-v1.xml
SRC = main.c kbd.c access.c layout.c i18n.c icon.c http.c feedback.c backend.c
OBJ = $(SRC:%.c=build/%.o) build/virtual-keyboard.o

build/khoj-osk: $(OBJ)
	$(CC) $(LDFLAGS) -o $@ $(OBJ) $(LIBS)

build/virtual-keyboard-unstable-v1-client-protocol.h: $(PROTO)
	@mkdir -p build
	wayland-scanner client-header $< $@

build/virtual-keyboard.c: $(PROTO)
	@mkdir -p build
	wayland-scanner private-code $< $@

build/virtual-keyboard.o: build/virtual-keyboard.c
	$(CC) $(CFLAGS) -c -o $@ $<

build/%.o: %.c osk.h build/virtual-keyboard-unstable-v1-client-protocol.h
	@mkdir -p build
	$(CC) $(CFLAGS) -c -o $@ $<

clean:
	rm -rf build
.PHONY: clean
