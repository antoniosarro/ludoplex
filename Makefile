# Makefile for Ludoplex
.PHONY: all build build-backend build-ui clean test test-backend test-integration \
        lint lint-backend run run-backend run-ui dev install help \
        calibrate sample-capture sample-capture-region

# Configuration
BACKEND_DIR := backend
UI_DIR := ui
SAMPLE_DIR := sample
BUILD_DIR := build
BINARY_NAME := ludoplexd

# Go settings
GO := go
GOFLAGS := -v
LDFLAGS := -s -w
TEST_TIMEOUT := 120s

# AGS settings
AGS := ags

# Version (from git or fallback)
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS += -X github.com/antoniosarro/ludoplex/internal/ipc.Version=$(VERSION)

# Default target
all: build

#==============================================================================
# Build targets
#==============================================================================

## build: Build both backend and UI
build: build-backend build-ui
	@printf "\033[32m Build complete\033[0m\n"

## build-backend: Build the Go backend binaries
build-backend:
	@printf "\033[34mBuilding backend (version: $(VERSION))...\033[0m\n"
	@mkdir -p $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/$(BINARY_NAME) ./cmd/ludoplexd
	@cd $(BACKEND_DIR) && $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/ludoplex-scan ./cmd/ludoplex-scan
	@cd $(BACKEND_DIR) && $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/ludoplex-calibrate ./cmd/ludoplex-calibrate
	@cd $(BACKEND_DIR) && $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/ludoplex-client ./cmd/ludoplex-client
	@printf "\033[32m Backend built\033[0m\n"
	@printf "  - $(BUILD_DIR)/$(BINARY_NAME)\n"
	@printf "  - $(BUILD_DIR)/ludoplex-scan\n"
	@printf "  - $(BUILD_DIR)/ludoplex-calibrate\n"
	@printf "  - $(BUILD_DIR)/ludoplex-client\n"

## build-ui: Build the AGS UI (type check only, AGS bundles at runtime)
build-ui:
	@printf "\033[34mChecking UI types...\033[0m\n"
	@cd $(UI_DIR) && $(AGS) types 2>/dev/null || printf "\033[33mType generation skipped\033[0m\n"
	@printf "\033[32m UI checked\033[0m\n"

## build-fast: Quick build without verbose output
build-fast:
	@mkdir -p $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/$(BINARY_NAME) ./cmd/ludoplexd
	@cd $(BACKEND_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/ludoplex-scan ./cmd/ludoplex-scan
	@cd $(BACKEND_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/ludoplex-calibrate ./cmd/ludoplex-calibrate
	@cd $(BACKEND_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o ../$(BUILD_DIR)/ludoplex-client ./cmd/ludoplex-client

#==============================================================================
# Test targets
#==============================================================================

## test: Run all tests
test: test-backend
	@printf "\033[32m All tests passed\033[0m\n"

## test-backend: Run Go backend tests
test-backend:
	@printf "\033[34mRunning backend tests...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) test -timeout $(TEST_TIMEOUT) -v ./...

## test-short: Run Go backend tests (short output)
test-short:
	@printf "\033[34mRunning backend tests...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) test -timeout $(TEST_TIMEOUT) ./...
	@printf "\033[32m Tests passed\033[0m\n"

## test-cover: Run backend tests with coverage
test-cover:
	@printf "\033[34mRunning backend tests with coverage...\033[0m\n"
	@mkdir -p $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) test -timeout $(TEST_TIMEOUT) -v -coverprofile=../$(BUILD_DIR)/coverage.out ./...
	@cd $(BACKEND_DIR) && $(GO) tool cover -html=../$(BUILD_DIR)/coverage.out -o ../$(BUILD_DIR)/coverage.html
	@printf "\033[32m Coverage report: $(BUILD_DIR)/coverage.html\033[0m\n"

## test-race: Run backend tests with race detector
test-race:
	@printf "\033[34mRunning backend tests with race detector...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) test -timeout $(TEST_TIMEOUT) -v -race ./...

## test-integration: Run integration tests
test-integration: build-backend
	@printf "\033[34mRunning integration tests...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) test -timeout $(TEST_TIMEOUT) -v -tags=integration ./internal/integration/...

## test-bench: Run benchmarks
test-bench:
	@printf "\033[34mRunning benchmarks...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) test -bench=. -benchmem ./...

#==============================================================================
# Lint targets
#==============================================================================

## lint: Run all linters
lint: lint-backend
	@printf "\033[32m Linting complete\033[0m\n"

## lint-backend: Run Go linters
lint-backend:
	@printf "\033[34mLinting backend...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) vet ./...
	@if command -v staticcheck >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && staticcheck ./...; \
	else \
		printf "\033[33mWarning: staticcheck not installed\033[0m\n"; \
	fi
	@if command -v golangci-lint >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && golangci-lint run; \
	else \
		printf "\033[33mWarning: golangci-lint not installed\033[0m\n"; \
	fi

## fmt: Format all code
fmt: fmt-backend
	@printf "\033[32m Formatting complete\033[0m\n"

## fmt-backend: Format Go code
fmt-backend:
	@printf "\033[34mFormatting backend...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) fmt ./...
	@if command -v goimports >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && goimports -w .; \
	fi

#==============================================================================
# Run targets
#==============================================================================

## run: Run both backend and UI
run: build-fast run-backend-bg run-ui
	@$(MAKE) stop

## run-backend: Run the backend daemon
run-backend: build-fast
	@printf "\033[34mStarting backend daemon...\033[0m\n"
	$(BUILD_DIR)/$(BINARY_NAME) --verbose

## run-backend-bg: Run backend in background
run-backend-bg: build-fast
	@printf "\033[34mStarting backend in background...\033[0m\n"
	@$(BUILD_DIR)/$(BINARY_NAME) &
	@sleep 2
	@SOCKET_PATH="$${XDG_RUNTIME_DIR:-/tmp}/ludoplex.sock"; \
	if [ -S "$$SOCKET_PATH" ]; then \
		printf "\033[32m✓ Backend started (socket: %s)\033[0m\n" "$$SOCKET_PATH"; \
	else \
		printf "\033[31m✗ Backend failed to start (no socket found)\033[0m\n"; \
		exit 1; \
	fi

## run-ui: Run the AGS UI
run-ui:
	@printf "\033[34mStarting UI...\033[0m\n"
	@cd $(UI_DIR) && $(AGS) run .

## stop: Stop all running processes
stop:
	@printf "\033[34mStopping processes...\033[0m\n"
	@if [ -f "$(BUILD_DIR)/backend.pid" ]; then \
		kill $$(cat $(BUILD_DIR)/backend.pid) 2>/dev/null || true; \
		rm -f $(BUILD_DIR)/backend.pid; \
	fi
	@pkill -f "$(BINARY_NAME)" 2>/dev/null || true
	@printf "\033[32m Stopped\033[0m\n"

#==============================================================================
# Development targets
#==============================================================================

## dev: Start development mode with file watching
dev: build-fast
	@printf "\033[34mStarting development mode...\033[0m\n"
	@printf "Backend: make watch-backend\n"
	@printf "UI:      make run-ui\n"

## watch-backend: Watch and rebuild backend on changes
watch-backend:
	@printf "\033[34mWatching backend for changes...\033[0m\n"
	@if command -v entr >/dev/null 2>&1; then \
		find $(BACKEND_DIR) -name '*.go' | entr -r $(MAKE) run-backend; \
	else \
		printf "\033[33mInstall 'entr' for file watching: nix-shell -p entr\033[0m\n"; \
	fi

## deps: Download and tidy dependencies
deps:
	@printf "\033[34mDownloading dependencies...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) mod download
	@cd $(BACKEND_DIR) && $(GO) mod tidy
	@printf "\033[32m Dependencies ready\033[0m\n"

## deps-update: Update all dependencies
deps-update:
	@printf "\033[34mUpdating dependencies...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) get -u ./...
	@cd $(BACKEND_DIR) && $(GO) mod tidy
	@printf "\033[32m Dependencies updated\033[0m\n"

#==============================================================================
# Tool targets
#==============================================================================

## calibrate: Run region calibration
calibrate: build-fast
	@printf "\033[34mRunning calibration...\033[0m\n"
	@mkdir -p /tmp/ludoplex-calibrate
	$(BUILD_DIR)/ludoplex-calibrate --output /tmp/ludoplex-calibrate --coords
	@printf "\nCalibration images saved to /tmp/ludoplex-calibrate/\n"

## calibrate-image: Calibrate with a specific image
calibrate-image: build-fast
	@if [ -z "$(IMAGE)" ]; then \
		printf "\033[31mUsage: make calibrate-image IMAGE=path/to/image.png\033[0m\n"; \
		exit 1; \
	fi
	@mkdir -p /tmp/ludoplex-calibrate
	$(BUILD_DIR)/ludoplex-calibrate --image $(IMAGE) --output /tmp/ludoplex-calibrate --coords

## scan-test: Test scanning with a sample image
scan-test: build-fast
	@if [ -z "$(IMAGE)" ]; then \
		if [ -f "$(SAMPLE_DIR)/1.png" ]; then \
			$(BUILD_DIR)/ludoplex-scan --image $(SAMPLE_DIR)/1.png --region reward_screen --debug-dir /tmp/ludoplex-scan; \
		else \
			printf "\033[31mUsage: make scan-test IMAGE=path/to/image.png\033[0m\n"; \
			exit 1; \
		fi \
	else \
		$(BUILD_DIR)/ludoplex-scan --image $(IMAGE) --region reward_screen --debug-dir /tmp/ludoplex-scan; \
	fi

## client: Run interactive client
client: build-fast
	@$(BUILD_DIR)/ludoplex-client -i

#==============================================================================
# Sample/Test data targets
#==============================================================================

## sample-list: List sample images
sample-list:
	@printf "\033[34mSample images:\033[0m\n"
	@if [ -d "$(SAMPLE_DIR)" ]; then \
		ls -la $(SAMPLE_DIR)/*.png 2>/dev/null || printf "No PNG files found\n"; \
	else \
		printf "\033[33mSample directory not found. Create '$(SAMPLE_DIR)/' and add screenshots.\033[0m\n"; \
	fi

## sample-capture: Capture current screen to sample directory
sample-capture:
	@printf "\033[34mCapturing screen to sample directory...\033[0m\n"
	@mkdir -p $(SAMPLE_DIR)
	@FILENAME="$(SAMPLE_DIR)/capture_$$(date +%Y%m%d_%H%M%S).png"; \
	grim "$$FILENAME" && printf "\033[32m Saved: %s\033[0m\n" "$$FILENAME"

## sample-capture-region: Capture screen region to sample directory
sample-capture-region:
	@printf "\033[34mSelect region to capture...\033[0m\n"
	@mkdir -p $(SAMPLE_DIR)
	@FILENAME="$(SAMPLE_DIR)/region_$$(date +%Y%m%d_%H%M%S).png"; \
	grim -g "$$(slurp)" "$$FILENAME" && printf "\033[32m Saved: %s\033[0m\n" "$$FILENAME"

#==============================================================================
# Clean targets
#==============================================================================

## clean: Clean build artifacts
clean:
	@printf "\033[34mCleaning...\033[0m\n"
	@rm -rf $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) clean
	@rm -rf $(UI_DIR)/@girs 2>/dev/null || true
	@rm -rf $(UI_DIR)/node_modules 2>/dev/null || true
	@printf "\033[32m Clean\033[0m\n"

## clean-all: Clean everything including caches
clean-all: clean
	@printf "\033[34mDeep cleaning...\033[0m\n"
	@cd $(BACKEND_DIR) && $(GO) clean -cache -testcache
	@rm -rf $(BACKEND_DIR)/.go
	@rm -rf .direnv
	@printf "\033[32m Deep clean complete\033[0m\n"

#==============================================================================
# Install targets
#==============================================================================

## install: Install binaries to ~/.local/bin
install: build-backend
	@printf "\033[34mInstalling to ~/.local/bin...\033[0m\n"
	@mkdir -p ~/.local/bin
	@cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/
	@cp $(BUILD_DIR)/ludoplex-scan ~/.local/bin/
	@cp $(BUILD_DIR)/ludoplex-calibrate ~/.local/bin/
	@cp $(BUILD_DIR)/ludoplex-client ~/.local/bin/
	@printf "\033[32m Installed\033[0m\n"
	@printf "Make sure ~/.local/bin is in your PATH\n"

## uninstall: Remove installed binaries
uninstall:
	@printf "\033[34mUninstalling...\033[0m\n"
	@rm -f ~/.local/bin/$(BINARY_NAME)
	@rm -f ~/.local/bin/ludoplex-scan
	@rm -f ~/.local/bin/ludoplex-calibrate
	@rm -f ~/.local/bin/ludoplex-client
	@printf "\033[32m Uninstalled\033[0m\n"

#==============================================================================
# Info targets
#==============================================================================

## info: Show project info
info:
	@printf "\033[34mProject Info\033[0m\n"
	@printf "════════════════════════════════════════\n"
	@printf "Version:         %s\n" "$(VERSION)"
	@printf "Go version:      %s\n" "$$($(GO) version | cut -d' ' -f3)"
	@printf "Backend dir:     %s\n" "$(BACKEND_DIR)"
	@printf "UI dir:          %s\n" "$(UI_DIR)"
	@printf "Build dir:       %s\n" "$(BUILD_DIR)"
	@printf "\n"
	@printf "\033[34mEnvironment\033[0m\n"
	@printf "════════════════════════════════════════\n"
	@printf "TESSDATA_PREFIX: %s\n" "$${TESSDATA_PREFIX:-not set}"
	@printf "XDG_RUNTIME_DIR: %s\n" "$${XDG_RUNTIME_DIR:-not set}"
	@printf "WAYLAND_DISPLAY: %s\n" "$${WAYLAND_DISPLAY:-not set}"
	@printf "\n"
	@printf "\033[34mTools\033[0m\n"
	@printf "════════════════════════════════════════\n"
	@printf "grim:            %s\n" "$$(which grim 2>/dev/null || printf 'not found')"
	@printf "tesseract:       %s\n" "$$(which tesseract 2>/dev/null || printf 'not found')"
	@printf "ags:             %s\n" "$$(which ags 2>/dev/null || printf 'not found')"

## version: Show version
version:
	@printf "%s\n" "$(VERSION)"

## help: Show this help
help:
	@printf "\033[34mLudoplex Makefile\033[0m\n"
	@printf "════════════════════════════════════════\n"
	@printf "\n"
	@printf "Usage: make [target]\n"
	@printf "\n"
	@printf "\033[33mBuild:\033[0m\n"
	@grep -E '^## (build|all):' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@printf "\n"
	@printf "\033[33mTest:\033[0m\n"
	@grep -E '^## test' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@printf "\n"
	@printf "\033[33mRun:\033[0m\n"
	@grep -E '^## (run|stop|dev|watch)' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@printf "\n"
	@printf "\033[33mTools:\033[0m\n"
	@grep -E '^## (calibrate|scan-test|client):' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@printf "\n"
	@printf "\033[33mOther:\033[0m\n"
	@grep -E '^## (clean|install|uninstall|deps|info|help|fmt|lint):' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'