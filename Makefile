.DEFAULT_GOAL := check

APP := mini-go-slash
PKG := ./cmd/$(APP)
BIN := bin/$(APP)

LINTER_VERSION := v2.15.0
LINTER := .local/bin/golangci-lint

tools: $(LINTER)

$(LINTER): Makefile
	mkdir -p .local/bin
	GOBIN="$(CURDIR)/.local/bin" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINTER_VERSION)

.PHONY: setup dev build test test-race cover fmt vet check tools lint e2e-setup e2e

setup: tools
	go mod download

dev:
	go run $(PKG)

build:
	mkdir -p bin
	go build -o $(BIN) $(PKG)

test:
	go test ./...

test-race:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

fmt: tools
	./$(LINTER) fmt

vet:
	go vet ./...

lint: tools
	./$(LINTER) run ./...

check: lint test
	go mod tidy -diff

e2e-setup:
	npm ci
	npx playwright install chromium

e2e:
	npm run test:e2e