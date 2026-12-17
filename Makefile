# Developer tasks. Tool versions are pinned in .tool-versions (asdf).
SHELL := /bin/bash
.DEFAULT_GOAL := help

BACKEND  := backend
FRONTEND := frontend

.PHONY: help setup tools deps \
        dev-backend dev-frontend \
        test test-backend test-frontend \
        coverage coverage-backend coverage-frontend \
        lint lint-backend lint-frontend lint-docker build clean

help: ## List available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

setup: tools deps ## Install pinned toolchain and all dependencies

tools: ## Install Node and Go versions from .tool-versions via asdf
	@command -v asdf >/dev/null || { echo "asdf not found: https://asdf-vm.com"; exit 1; }
	asdf plugin list | grep -qx nodejs || asdf plugin add nodejs
	asdf plugin list | grep -qx golang || asdf plugin add golang
	asdf install

deps: ## Download Go modules and install npm packages
	cd $(BACKEND) && go mod download
	cd $(FRONTEND) && npm ci

dev-backend: ## Run the API on :8080
	cd $(BACKEND) && go run ./cmd/api

dev-frontend: ## Run the Vite dev server (proxies /api to :8080)
	cd $(FRONTEND) && npm run dev

test: test-backend test-frontend ## Run all unit tests

test-backend:
	cd $(BACKEND) && go test -race ./...

test-frontend:
	cd $(FRONTEND) && npm test

coverage: coverage-backend coverage-frontend ## Generate coverage reports

coverage-backend:
	cd $(BACKEND) && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out

coverage-frontend:
	cd $(FRONTEND) && npm run coverage

lint: lint-backend lint-frontend lint-docker ## Run vet/format checks and linters

lint-backend:
	cd $(BACKEND) && test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	cd $(BACKEND) && go vet ./...

lint-frontend:
	cd $(FRONTEND) && npm run lint && npm run typecheck

# The Dockerfiles' toolchain versions must match .tool-versions.
lint-docker:
	@check() { want=$$(awk -v t="$$1" '$$1 == t {print $$2}' .tool-versions); \
	  grep -qx "ARG $$2=$$want" $$3 || { echo "$$3: $$2 must be $$want, as in .tool-versions"; exit 1; }; }; \
	check golang GO_VERSION $(BACKEND)/Dockerfile && \
	check nodejs NODE_VERSION $(FRONTEND)/Dockerfile

build: ## Build the API binary and the frontend bundle
	cd $(BACKEND) && go build -o bin/api ./cmd/api
	cd $(FRONTEND) && npm run build

clean: ## Remove build and coverage artifacts
	rm -rf $(BACKEND)/bin $(BACKEND)/coverage.out $(FRONTEND)/dist $(FRONTEND)/coverage
