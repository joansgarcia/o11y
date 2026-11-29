package core_test

import (
	"database/sql"
	"testing"

	"github.com/joansgarcia/trace/core"
)

func TestOpenAppliesPragmas(t *testing.T) {
	s := openEmptyDatabase(t, t.TempDir())

	want := map[string]string{
		"busy_timeout":       "10000",
		"journal_mode":       "wal",
		"synchronous":        "1",
		"journal_size_limit": "200000000",
		"foreign_keys":       "1",
		"temp_store":         "2",
		"cache_size":         "-32000",
	}

	for name, file := range map[string]*core.DB{"ingest": s.Ingest, "data": s.Data} {
		for pool, conn := range map[string]*sql.DB{"read": file.Read, "write": file.Write} {
			for pragma, value := range want {
				var got string
				if err := conn.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil {
					t.Fatalf("%s %s: read %s: %v", name, pool, pragma, err)
				}
				if got != value {
					t.Errorf("%s %s: %s = %s, want %s", name, pool, pragma, got, value)
				}
			}
		}
	}
}

func TestOpenSplitsReadAndWritePools(t *testing.T) {
	s := openEmptyDatabase(t, t.TempDir())

	for name, file := range map[string]*core.DB{"ingest": s.Ingest, "data": s.Data} {
		if got := file.Write.Stats().MaxOpenConnections; got != 1 {
			t.Errorf("%s write pool has %d connections, want 1", name, got)
		}
		if got := file.Read.Stats().MaxOpenConnections; got <= 1 {
			t.Errorf("%s read pool has %d connections, want more than 1", name, got)
		}
	}
}

func openEmptyDatabase(t *testing.T, dir string) *core.Database {
	t.Helper()

	s, err := core.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	return s
}
