GOLANGCI_LINT_VERSION := v2.15.0
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BINARY := trace
LDFLAGS := -s -w -X main.version=$(VERSION)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: dev ui build test lint bench

# dev serves the API on :8090 and the UI through Vite, which proxies /api to
# it. Stopping either stops both.
dev:
	@trap 'kill 0' EXIT; pnpm --dir ui dev & go run . serve --log-level=debug

ui:
	pnpm build

build: ui
	CGO_ENABLED=0 go build -tags ui -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

# test runs the server twice: with the placeholder page and with the UI
# embedded.
test: ui
	pnpm test
	go test -race ./...
	go test -race -tags ui ./apis ./cmd ./ui

lint:
	test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w on the files above"; exit 1; }
	$(GOLANGCI_LINT) run
	pnpm lint
	pnpm typecheck

# bench verifies ADR 0001 against a real server, through its ingest endpoint.
# BENCH_SERVER wraps the binary, such as to limit its CPUs and memory;
# BENCH_FLAGS passes flags to the load generator (go run ./bench -h). The
# recipe reads it from the environment, so the shell never parses its value
# as commands.
BENCH_SERVER ?=
BENCH_FLAGS ?=
export BENCH_FLAGS

bench: build
	go run ./bench -server "$(strip $(BENCH_SERVER) bin/$(BINARY))" $$BENCH_FLAGS
