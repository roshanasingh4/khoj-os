# Khoj Settings. Built in the trixie container by core-apps/ci-prebuild.sh (never on a developer machine).
PKGS = libadwaita-1 json-glib-1.0 librsvg-2.0 gio-unix-2.0
CFLAGS ?= -O2 -g
override CFLAGS += -std=gnu11 -Wall -Wextra -Wno-unused-parameter -Wno-missing-field-initializers $(shell pkg-config --cflags $(PKGS))
override LDLIBS += $(shell pkg-config --libs $(PKGS)) -lm
SRC = $(wildcard src/*.c)
OBJ = $(SRC:.c=.o)

khoj-settings: $(OBJ)
	$(CC) $(LDFLAGS) -o $@ $(OBJ) $(LDLIBS)

src/%.o: src/%.c src/ks.h
	$(CC) $(CFLAGS) -c -o $@ $<

clean:
	rm -f khoj-settings $(OBJ)

.PHONY: clean
