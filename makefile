.PHONY: help build app dev stop update test

VERSION := v1.7.5
WEBUI_DIR ?= $(CURDIR)/../neuromed-webui

help:
	@echo "How to use:"
	@echo "  make build              Build binary and install to ~/.local/bin/agen"
	@echo "  make build ENABLE_LAN=1 Same, with LAN access compiled in (off by default, unauthenticated API on the LAN)"
	@echo "  make app                Attach TUI; spawn server daemon (HTTP + Discord + Telegram) if not running"
	@echo "  make dev                Same as app, but serves ../neuromed-webui (WEBUI_DIR) from disk so index.html/public edits need no rebuild; LAN access compiled in"
	@echo "  make stop               Stop the running server daemon"
	@echo "  make update             Update agen to the latest release (always overwrite)"
	@echo "  make test               Run all unit tests"

build:
	@git fetch --tags --force 2>/dev/null || true
	@go build -tags "fts5$(if $(ENABLE_LAN), lan)" -ldflags "-X github.com/pardnchiu/agenvoy/internal/runtime.CurrentVersion=$(VERSION)" -o agen ./cmd/app/ && mkdir -p "$$HOME/.local/bin" && mv agen "$$HOME/.local/bin/agen"
	@rm -rf "$$HOME/.config/agenvoy/skills/.system" "$$HOME/.config/agenvoy/vendor"
	@mkdir -p "$$HOME/.config/agenvoy/skills/.system"
	@[ -d extensions/skills ] && cp -R extensions/skills/. "$$HOME/.config/agenvoy/skills/.system/" || true
	@find "$$HOME/.config/agenvoy/skills/.system" -name __pycache__ -prune -exec rm -rf {} + 2>/dev/null || true

app:
	@$(MAKE) stop
	@$(MAKE) build
	@"$$HOME/.local/bin/agen"

dev:
	@$(MAKE) stop
	@$(MAKE) build ENABLE_LAN=1
	@AGENVOY_PAGE_DIR=$(WEBUI_DIR) "$$HOME/.local/bin/agen"

stop:
	go run ./cmd/app/ stop

update:
	@bash static/scripts/update.sh

test:
	@go test -v -count=1 ./...
