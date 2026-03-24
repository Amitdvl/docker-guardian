APP_NAME := docker-guardian
APP_SUPPORT_DIR := $(HOME)/Library/Application\ Support/$(APP_NAME)
APP_BINARY := $(APP_SUPPORT_DIR)/$(APP_NAME)
APP_BIN_DIR := $(APP_SUPPORT_DIR)/bin
LAUNCH_AGENT := $(HOME)/Library/LaunchAgents/com.docker-guardian.plist
STDOUT_LOG := $(HOME)/Library/Logs/$(APP_NAME)-launchd.out.log
STDERR_LOG := $(HOME)/Library/Logs/$(APP_NAME)-launchd.err.log

.PHONY: build test clean install uninstall

build:
	mkdir -p ./dist
	go build -o ./dist/$(APP_NAME) ./cmd/docker-guardian

test:
	go test ./...

clean:
	rm -rf ./dist

install:
	mkdir -p ./dist "$(APP_SUPPORT_DIR)" "$(APP_BIN_DIR)" "$(HOME)/Library/LaunchAgents" "$(HOME)/Library/Logs"
	go build -o "$(APP_BINARY)" ./cmd/docker-guardian
	./scripts/install_terminal_notifier.sh "$(APP_BIN_DIR)"
	sed \
		-e 's|__APP_BINARY__|$(APP_BINARY)|g' \
		-e 's|__APP_DIR__|$(APP_SUPPORT_DIR)|g' \
		-e 's|__STDOUT_LOG__|$(STDOUT_LOG)|g' \
		-e 's|__STDERR_LOG__|$(STDERR_LOG)|g' \
		./launchd/com.docker-guardian.plist.template > "$(LAUNCH_AGENT)"
	launchctl bootout "gui/$$(id -u)" "$(LAUNCH_AGENT)" >/dev/null 2>&1 || true
	launchctl bootstrap "gui/$$(id -u)" "$(LAUNCH_AGENT)"
	launchctl kickstart -k "gui/$$(id -u)/com.docker-guardian"

uninstall:
	launchctl bootout "gui/$$(id -u)" "$(LAUNCH_AGENT)" >/dev/null 2>&1 || true
	rm -f "$(LAUNCH_AGENT)"
	rm -rf "$(APP_SUPPORT_DIR)"
