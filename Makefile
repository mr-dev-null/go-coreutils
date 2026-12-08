BIN_DIR := bin
CMD_DIR := cmd
COMMANDS := $(notdir $(wildcard $(CMD_DIR)/*))
GO ?= go

.DEFAULT_GOAL := build
.PHONY: build install run test fmt vet check clean help

build: ## Build every command into ./bin
	@mkdir -p $(BIN_DIR)
	@for cmd in $(COMMANDS); do \
		echo "Building $$cmd..."; \
		$(GO) build -o $(BIN_DIR)/$$cmd ./$(CMD_DIR)/$$cmd || exit 1; \
	done
	@echo "All commands built successfully!"

install: ## Install every command into GOPATH/bin
	@$(GO) install ./$(CMD_DIR)/...

run: build ## Run one command, e.g. make run CMD=rev ARGS=file.txt
	@if [ -z "$(CMD)" ]; then \
		echo "Please specify a command to run. Example: make run CMD=rev ARGS=file.txt"; \
		exit 1; \
	fi
	@$(BIN_DIR)/$(CMD) $(ARGS)

test: ## Run the test suite
	@$(GO) test ./...

fmt: ## Format every Go file
	@gofmt -l -w .

vet: ## Run go vet
	@$(GO) vet ./...

check: fmt vet test ## Format, vet, and test

clean: ## Remove build artifacts
	@rm -rf $(BIN_DIR)

help: ## Show this help
	@echo "  make build        - Build all commands into ./bin"
	@echo "  make run CMD=name - Run a specific command (e.g., make run CMD=rev ARGS=file.txt)"
	@echo "  make install      - Install all binaries to GOPATH/bin"
	@echo "  make test         - Run all tests"
	@echo "  make fmt          - Format all Go files"
	@echo "  make vet          - Run go vet"
	@echo "  make check        - Format, vet, and test"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make help         - Show this help message"
