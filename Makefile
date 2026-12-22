PREFIX ?= $(HOME)/.local

.PHONY: build install

build: filebro

filebro: $(wildcard *.go web/*.html web/assets/* web/assets/drawdb/* web/assets/drawdb/assets/*) go.mod go.sum
	CGO_ENABLED=0 go build -o $@ .

install: build
	install -D -m 0755 filebro "$(DESTDIR)$(PREFIX)/bin/filebro"
ifeq ($(PREFIX),$(HOME)/.local)
	install -D -m 0644 filebro.service "$(DESTDIR)$(or $(XDG_CONFIG_HOME),$(HOME)/.config)/systemd/user/filebro.service"
ifeq ($(DESTDIR),)
	systemctl --user daemon-reload
	systemctl --user enable filebro.service
	systemctl --user restart filebro.service
endif
endif
