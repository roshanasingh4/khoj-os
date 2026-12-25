# The khojosk Fcitx5 module (libkhojosk.so). Built only in CI, inside debian:trixie (osk/ci/trixie-build.sh).
PKGS = Fcitx5Core Fcitx5Utils Fcitx5Config
CXXFLAGS ?= -O2 -g
CXXFLAGS += -std=c++17 -fPIC -Wall -Wextra -Wno-unused-parameter -D_FORTIFY_SOURCE=2 -fstack-protector-strong \
            $(shell pkg-config --cflags $(PKGS)) -I/usr/include/Fcitx5/Module
LDFLAGS += -shared -Wl,-z,relro,-z,now -Wl,--as-needed
LIBS = $(shell pkg-config --libs $(PKGS))

build/libkhojosk.so: khojosk.cpp
	@mkdir -p build
	$(CXX) $(CXXFLAGS) $(LDFLAGS) -o $@ $< $(LIBS)

clean:
	rm -rf build
.PHONY: clean
