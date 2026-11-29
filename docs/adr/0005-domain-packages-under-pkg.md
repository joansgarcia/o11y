---
status: superseded by ADR-0006
---

# Domain packages live under pkg/

The Go packages of the domain and its storage live under one directory, `pkg/`: `pkg/db`, `pkg/hub`, `pkg/ingest`, `pkg/issues`, `pkg/queue`, `pkg/projects` and `pkg/raw`. This reverses the "flat packages at the root, no `internal/`, no `pkg/`" layout chosen in #18: the root already holds `ui/`, `sdks/`, `docs/`, `bench/` and the JS tooling, so with one package per subdomain beside them a reader could no longer tell the domain from the rest of the repo at a glance. Grouping them under `pkg/` keeps the root for entry points and non-Go parts, and leaves everything else in #18 as it was: one module, packages importable, and the only public contract the raw format and the binary, not the Go API.

## Considered Options

- **Flat packages at the root** (the layout of #18, PocketBase style): fine with three or four packages, but the domain grew to seven and mixed with the non-Go directories.
- **`internal/`**: would also group them, but makes them unimportable, and #18 deliberately kept them importable while declaring that semver does not cover the Go API.

## Consequences

- Import paths become `github.com/joansgarcia/trace/pkg/<name>`; `pkg/` adds no package of its own.
- Only the packages listed here move. Entry points and transport (`main.go`, `cmd/`, `apis/`) stay at the root, as do `bench/` and `tools/`.
- A new domain package goes under `pkg/` by default.
