GOLANGCI_LINT_VERSION := v2.15.0
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BINARY := trace
LDFLAGS := -s -w -X main.version=$(VERSION)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

# TAGS=ui embeds the Vite build in ui/build/, which pnpm build must produce
# first. Without it the binary serves a placeholder page.
TAGS ?=

.PHONY: dev build test lint bench

dev:
	go run . serve --log-level=debug

build:
	CGO_ENABLED=0 go build -tags "$(TAGS)" -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

test:
	go test -race ./...

lint:
	test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w on the files above"; exit 1; }
	$(GOLANGCI_LINT) run --build-tags "$(TAGS)"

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
