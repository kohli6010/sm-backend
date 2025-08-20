SWAG_DIR := $(shell if [ -n "$$(go env GOBIN)" ]; then echo "$$(go env GOBIN)"; else echo "$$(go env GOPATH)/bin"; fi)
SWAG_BIN := $(SWAG_DIR)/swag

.PHONY: tools
tools: ## Install dev tools (swag)
	@[ -x "$(SWAG_BIN)" ] || (echo "Installing swag..." && go install github.com/swaggo/swag/cmd/swag@latest)

.PHONY: docs
docs: ## Generate Swagger/OpenAPI docs into ./docs
	@[ -x "$(SWAG_BIN)" ] || (echo "swag not found; run 'make tools' or add Go bin to PATH" && exit 1)
	$(SWAG_BIN) init -g cmd/api/main.go -o ./docs --parseInternal
	@echo "Swagger docs generated in ./docs (import path: social-media-application-backend/docs)"

.PHONY: run
run: ## Run the API server (equivalent to 'go run ./cmd/api/main.go')
	@GIN_MODE=release go run ./cmd/api

.PHONY: build
build: ## Build the API binary into ./bin
	@mkdir -p bin
	@go build -o bin/api ./cmd/api
	@echo "Built bin/api"

.PHONY: help
help: ## Show targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .+' Makefile | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'
