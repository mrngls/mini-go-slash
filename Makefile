.DEFAULT_GOAL := check

APP := mini-go-slash
PKG := ./cmd/$(APP)
BIN := bin/$(APP)
GO_PACKAGES := ./cmd/... ./internal/...
POSTGRES_TESTS := ^TestPostgres

LINTER_VERSION := v2.15.0
LINTER := .local/bin/golangci-lint

tools: $(LINTER)

$(LINTER): Makefile
	mkdir -p .local/bin
	GOBIN="$(CURDIR)/.local/bin" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINTER_VERSION)

.PHONY: setup hooks-install dev build frontend-dev frontend-build frontend-typecheck frontend-lint test test-integration test-race cover fmt fmt-check vet check tools lint e2e-setup e2e

setup: tools
	go mod download
	npm ci

hooks-install:
	chmod +x .githooks/pre-commit
	git config --local core.hooksPath .githooks

frontend-dev:
	npm run frontend:dev

frontend-build: frontend-typecheck
	npm run frontend:build

frontend-typecheck:
	npm run frontend:typecheck

frontend-lint:
	npm run lint

dev: frontend-build
	go run $(PKG)

build: frontend-build
	mkdir -p bin
	go build -o $(BIN) $(PKG)

test:
	go test -skip "$(POSTGRES_TESTS)" $(GO_PACKAGES)

test-integration:
	go test -count=1 -run "$(POSTGRES_TESTS)" ./internal/storage

test-race:
	go test -race -skip "$(POSTGRES_TESTS)" $(GO_PACKAGES)

cover:
	go test -skip "$(POSTGRES_TESTS)" -coverprofile=coverage.out $(GO_PACKAGES)
	go tool cover -func=coverage.out

fmt: tools
	./$(LINTER) fmt $(GO_PACKAGES)
	npm run format

fmt-check: tools
	./$(LINTER) fmt --diff $(GO_PACKAGES)
	npm run format:check

vet:
	go vet $(GO_PACKAGES)

lint: tools
	./$(LINTER) run $(GO_PACKAGES)

check: fmt-check lint frontend-lint test frontend-typecheck
	go mod tidy -diff

e2e-setup:
	npm ci
	npx playwright install chromium

e2e:
	npm run test:e2e
