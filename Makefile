INSTALL_DIR ?= $(HOME)/.local/bin

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build janitor into bin/
	go build -o bin/janitor ./cmd/janitor

.PHONY: run
run: ## Run janitor
	go run ./cmd/janitor

.PHONY: test
test: ## Run all tests
	go test ./... -count=1

.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format all Go files
	go fmt ./...

.PHONY: modernize
modernize: ## Report modernizable Go patterns
	go fix -diff ./...

.PHONY: tidy
tidy: ## Tidy go.mod and go.sum
	go mod tidy

.PHONY: install
install: ## Install janitor to ~/.local/bin
	@mkdir -p "$(INSTALL_DIR)"
	GOBIN="$(INSTALL_DIR)" go install ./cmd/janitor
	@echo "installed $(INSTALL_DIR)/janitor"

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf bin/
