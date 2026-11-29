---
status: superseded by ADR-0006
---

# The db package owns the data directory and its migrations

All access to the SQLite files of [ADR 0001](0001-sqlite-single-process.md) lives in one package, `db/`, with their schema in its subpackage `db/migrations/`: `db` opens `ingest.db` and `data.db` (pragmas, read and write pools, the directory lock), and `db/migrations` holds the `.sql` files and applies them (`migrations.Load`, `migrations.Apply`). The schema is a part of the database, not a sibling of it, so a reader finds every file that touches SQLite under one directory. `migrations` depends on `db`, never the reverse, so `db` stays free of schema knowledge and its tests run on made-up schemas.

## Considered Options

- **`store/` with `migrations/` beside it** (the previous layout): two top-level packages for one concern, and "store" said nothing about what it held.
- **`migrations/` as the parent of `store/`**: every domain package (`queue`, `projects`, `issues`) would import its data access from `migrations/store`, as if it were a detail of the migrations.
- **`database/`**: as clear, but longer, and close to the standard library's `database/sql`.
- **`datadir/`**: names where the files are, not the layer that reads and writes them.

## Consequences

- A local variable named `db` shadows the package; name it after the file it holds instead, such as `data` or `ingest`.
- The type of the two open files is `db.Database` and the type of one file is `db.DB`.
