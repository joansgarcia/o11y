# The domain lives in one core package, with migrations at the root

Supersedes [ADR 0004](./0004-db-package-owns-migrations.md) and [ADR 0005](./0005-domain-packages-under-pkg.md). The domain and its storage are a single Go package, `core/`, as in PocketBase: one file per subdomain and action, named `subdomain_action.go` (`db.go`, `db_lock_unix.go`, `ingest_redaction.go`, `issue_grouping.go`, `project.go`, `queue.go`, `raw.go`), instead of seven packages under `pkg/`. The subdomains call each other constantly (ingest uses projects, queue, raw and issues; issues uses raw), so the package boundaries only added imports and qualifiers without hiding anything, and the file prefix already tells a reader where a subdomain starts and ends. The schema moves out to `migrations/` at the root (the `.sql` files under `data/` and `ingest/`, plus `migrations.Load` and `migrations.Apply`): it is versioned data that operators and the CLI deal with on its own, and keeping it outside `core` lets `core` stay free of schema knowledge, as ADR 0004 required of `db`.

## Considered Options

- **Packages under `pkg/`** (ADR 0005): grouped the domain, but kept seven packages that import each other, and every call site paid a qualifier (`queue.New`, `issues.Event`, `raw.Event`).
- **`domain/` or `engine/`**: as valid as `core`, but `core` is the name PocketBase readers already expect, and `db` and `queue` are not domain concepts.
- **`migrations/` inside `core/`**: would put the schema back under the code that reads it, and the migrations runner imports `core`, so `core` could not import it back anyway.

## Consequences

- Import paths are `github.com/joansgarcia/trace/core` and `github.com/joansgarcia/trace/migrations`; `migrations` depends on `core`, never the reverse. Only the tests of `core` (`package core_test`) import `migrations`.
- With one namespace, a name that two subdomains shared takes the subdomain as a prefix: `IngestConfig`, `QueueConfig`, `NewQueue`, `NewProjects`, `NewIngestHandler`, `IngestHandler`, `ChangeKind`, `ErrIssueNotFound`, `ErrProjectNotFound`, `ListIssues`. The Raw Event type is `RawEvent`, and `Event` is the stored Event, as in the [glossary](../../GLOSSARY.md).
- A new subdomain is a new `subdomain_*.go` prefix in `core/`, not a new package; tests shared across subdomains live in `core/helpers_test.go`.
- Code that knows nothing of the domain goes to `tools/<name>/`, one Go package each, as in PocketBase: `tools/subscriptions` (the broker behind the changes of Issues) and `tools/ratelimit` (the token buckets of ingest). `tools/` never imports `core`; `core` keeps the domain side, such as `Change` and the burst of a Project. Scripts do not live in `tools/`: the fixture generator sits beside its fixtures, in `docs/raw/v1/generate.py`.
- Entry points and transport (`main.go`, `cmd/`, `apis/`) stay at the root, as do `bench/` and `ui/`. `pkg/` is gone.
