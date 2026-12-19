GOLANGCI_LINT_VERSION := v2.15.0
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BINARY := o11y
LDFLAGS := -s -w -X main.version=$(VERSION)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

TAGS ?=

.PHONY: dev dev-core dev-web build test lint bench

dev:
	$(MAKE) -j2 dev-core dev-web

dev-core:
	cd core && go run . serve --log-level=debug

dev-web:
	pnpm --filter @geto11y/web dev

build:
	cd core && CGO_ENABLED=0 go build -tags "$(TAGS)" -trimpath -ldflags "$(LDFLAGS)" -o ../bin/$(BINARY) .

test:
	cd core && go test -race ./...

lint:
	cd core && test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w on the files above"; exit 1; }
	cd core && $(GOLANGCI_LINT) run --config ../.golangci.yml --build-tags "$(TAGS)"

BENCH_SERVER ?=
BENCH_FLAGS ?=
export BENCH_FLAGS

bench: build
	cd core && go run ./bench -server "$(strip $(BENCH_SERVER) $(CURDIR)/bin/$(BINARY))" $$BENCH_FLAGS
