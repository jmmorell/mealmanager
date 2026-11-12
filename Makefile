TOOL := go tool -modfile=tools/go.mod
# gitleaks has its own module: its dependencies clash with golangci-lint's.
GITLEAKS := go tool -modfile=tools/gitleaks/go.mod gitleaks
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Every clone and CI run the Go version of go.mod, downloading it if needed. Its
# go directive alone is only a minimum: a newer installed Go would be used as it
# is, and generates different bytes for the spec embedded in api.gen.go.
GO_VERSION := $(shell sed -n 's/^go //p' go.mod 2>/dev/null)
ifneq ($(GO_VERSION),)
export GOTOOLCHAIN := go$(GO_VERSION)+auto
endif

# Every make run enables the git hooks, so that a fresh clone gets them without
# a setup step. Outside a git work tree, such as an exported tarball, it does nothing.
$(shell git rev-parse --is-inside-work-tree >/dev/null 2>&1 && git config core.hooksPath .githooks)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

.PHONY: check
check: generate-check tidy-check fmt-check lint test vulncheck test-hooks ## Run every check; the definition of done and of CI

.PHONY: generate
generate: ## Regenerate code from api/openapi.yaml and the SQL files
	$(TOOL) oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml
	$(TOOL) sqlc generate

.PHONY: generate-check
generate-check: ## Fail if generated code is out of date
	@scripts/check-generated.sh

.PHONY: tidy-check
tidy-check: ## Fail if go.mod or go.sum need tidying
	go mod tidy -diff
	cd tools && go mod tidy -diff
	cd tools/gitleaks && go mod tidy -diff

.PHONY: fmt
fmt: ## Format the code
	$(TOOL) golangci-lint fmt

.PHONY: fmt-check
fmt-check: ## Fail if the code is not formatted
	$(TOOL) golangci-lint fmt --diff

.PHONY: lint
lint: ## Run the linters, including the hexagon's import rules
	$(TOOL) golangci-lint run

.PHONY: test
test: ## Run all tests
	go test ./...

.PHONY: vulncheck
vulncheck: ## Fail if the code reaches a known vulnerability; SKIP_VULNCHECK=1 skips it, except in CI
ifeq ($(SKIP_VULNCHECK),1)
ifeq ($(CI),true)
	$(error SKIP_VULNCHECK is not allowed in CI)
endif
	@echo "warning: govulncheck skipped; the code is not checked for known vulnerabilities" >&2
else
	$(TOOL) govulncheck ./...
endif

.PHONY: test-hooks
test-hooks: ## Test the git hooks, the Claude Code git guard and the Makefile
# Git exports GIT_DIR to its hooks, and pre-push runs this target: the tests
# must ignore it and use their own repositories. /dev/null can't be a repository.
	@GIT_DIR=/dev/null scripts/test-hooks.sh >/dev/null

.PHONY: secrets
secrets: ## Scan the whole git history for leaked secrets
	$(GITLEAKS) git --redact --no-banner

.PHONY: secrets-staged
secrets-staged: ## Scan the staged changes for secrets
	$(GITLEAKS) git --pre-commit --staged --redact --no-banner

.PHONY: build
build: ## Build bin/api
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o bin/api ./cmd/api

.PHONY: run
run: ## Run the API, loading .env if it exists
	@set -a; [ ! -f .env ] || . ./.env; set +a; go run -ldflags "-X main.version=$(VERSION)" ./cmd/api

.PHONY: migration
migration: ## Create a SQL migration: make migration name=add_recipes
	@test -n "$(name)" || { echo "usage: make migration name=add_recipes" >&2; exit 2; }
	$(TOOL) goose -dir internal/adapters/sqlite/migrations -s create $(name) sql

.PHONY: prune-branches
prune-branches: ## Switch to an updated main and delete merged branches whose remote is gone
	@scripts/prune-branches.sh

.PHONY: hooks
hooks: ## Enable the git hooks; any other target also does it
	git config core.hooksPath .githooks
