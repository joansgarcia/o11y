package migrations_test

import (
	"testing"

	"github.com/joansgarcia/trace/pkg/db"
	"github.com/joansgarcia/trace/pkg/db/migrations"
)

func TestBuiltInMigrationsApplyToANewDataDir(t *testing.T) {
	schema, err := migrations.Load(migrations.Files)
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	s, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	if err := migrations.Apply(t.Context(), s, schema); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	for name, want := range map[string]int{"ingest.db": len(schema.Ingest), "data.db": len(schema.Data)} {
		pool := s.Ingest.Read
		if name == "data.db" {
			pool = s.Data.Read
		}
		var got int
		if err := pool.QueryRow("PRAGMA user_version").Scan(&got); err != nil {
			t.Fatalf("read %s version: %v", name, err)
		}
		if got != want {
			t.Errorf("%s version = %d, want %d", name, got, want)
		}
	}
}
