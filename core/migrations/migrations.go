package migrations

import "embed"

//go:embed ingest/*.sql data/*.sql
var Files embed.FS
