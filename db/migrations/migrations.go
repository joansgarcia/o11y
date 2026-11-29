package migrations

import "embed"

// Files holds the "ingest" and "data" directories.
//
//go:embed ingest/*.sql data/*.sql
var Files embed.FS
