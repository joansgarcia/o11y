package migrations_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

// The test sequences are made up.
var (
	ingestV1 = migrations.Migration{Version: 1, Name: "init", SQL: "CREATE TABLE queue (id INTEGER PRIMARY KEY)"}
	ingestV2 = migrations.Migration{Version: 2, Name: "payload", SQL: "ALTER TABLE queue ADD COLUMN payload BLOB"}
	dataV1   = migrations.Migration{Version: 1, Name: "projects", SQL: "CREATE TABLE projects (id INTEGER PRIMARY KEY, name TEXT NOT NULL)"}
	dataV2   = migrations.Migration{Version: 2, Name: "project_slug", SQL: "ALTER TABLE projects ADD COLUMN slug TEXT"}
	dataV3   = migrations.Migration{Version: 3, Name: "issues", SQL: "CREATE TABLE issues (id INTEGER PRIMARY KEY)"}
)

func TestApplyNewDataDir(t *testing.T) {
	dir := t.TempDir()
	s := openDatabase(t, dir)

	migrate(t, s, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1, ingestV2},
		Data:   []migrations.Migration{dataV1, dataV2, dataV3},
	})

	assertVersion(t, "ingest.db", s.Ingest.Read, 2)
	assertVersion(t, "data.db", s.Data.Read, 3)
	assertBackups(t, dir)
}

func TestApplyOldDataSchema(t *testing.T) {
	dir := t.TempDir()
	migrateDir(t, dir, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1},
	}, "INSERT INTO projects (name) VALUES ('checkout')")
	s := openDatabase(t, dir)

	migrate(t, s, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1, dataV2, dataV3},
	})

	assertVersion(t, "ingest.db", s.Ingest.Read, 1)
	assertVersion(t, "data.db", s.Data.Read, 3)
	assertBackups(t, dir, "pre-migrate-1-3.db")

	backup, err := sql.Open("sqlite", filepath.Join(dir, "backups", "pre-migrate-1-3.db"))
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer func() { _ = backup.Close() }()
	assertVersion(t, "backup", backup, 1)
	var name string
	if err := backup.QueryRow("SELECT name FROM projects").Scan(&name); err != nil || name != "checkout" {
		t.Errorf("backup project = %q, %v; want checkout", name, err)
	}
}

func TestApplyIngestWithoutDataBackup(t *testing.T) {
	dir := t.TempDir()
	migrateDir(t, dir, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1},
	})
	s := openDatabase(t, dir)

	migrate(t, s, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1, ingestV2},
		Data:   []migrations.Migration{dataV1},
	})

	assertVersion(t, "ingest.db", s.Ingest.Read, 2)
	assertVersion(t, "data.db", s.Data.Read, 1)
	assertBackups(t, dir)
}

func TestApplyRejectsNewerSchema(t *testing.T) {
	dir := t.TempDir()
	migrateDir(t, dir, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1, dataV2, dataV3},
	})

	err := migrations.Apply(t.Context(), openDatabase(t, dir), &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1, dataV2},
	})

	want := "data.db schema version 3 is newer than this binary supports (2)"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want one containing %q", err, want)
	}
}

func TestApplyRejectsNewerSchemaWithoutChanges(t *testing.T) {
	dir := t.TempDir()
	migrateDir(t, dir, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1, dataV2, dataV3},
	})
	s := openDatabase(t, dir)

	err := migrations.Apply(t.Context(), s, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1, ingestV2},
		Data:   []migrations.Migration{dataV1, dataV2},
	})
	if err == nil {
		t.Fatal("migrate succeeded, want an error")
	}

	assertVersion(t, "ingest.db", s.Ingest.Read, 1)
}

func TestCheckRejectsPendingMigrations(t *testing.T) {
	dir := t.TempDir()
	migrateDir(t, dir, &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1, ingestV2},
		Data:   []migrations.Migration{dataV1},
	})

	err := migrations.Check(t.Context(), openDatabase(t, dir), &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1, ingestV2},
		Data:   []migrations.Migration{dataV1, dataV2},
	})

	if !errors.Is(err, migrations.ErrPending) {
		t.Errorf("error = %v, want migrations pending", err)
	}
}

func TestCheckAcceptsMigratedFiles(t *testing.T) {
	dir := t.TempDir()
	schema := &migrations.Schema{
		Ingest: []migrations.Migration{ingestV1},
		Data:   []migrations.Migration{dataV1, dataV2},
	}
	migrateDir(t, dir, schema)

	if err := migrations.Check(t.Context(), openDatabase(t, dir), schema); err != nil {
		t.Errorf("error = %v, want nil", err)
	}
}

func migrate(t *testing.T, s *core.Database, schema *migrations.Schema) {
	t.Helper()

	if err := migrations.Apply(t.Context(), s, schema); err != nil {
		t.Fatalf("migrate: %v", err)
	}
}

// migrateDir leaves dir with its files migrated by schema, as an earlier
// or later binary would, then runs statements on data.db.
func migrateDir(t *testing.T, dir string, schema *migrations.Schema, statements ...string) {
	t.Helper()

	s, err := core.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	migrate(t, s, schema)
	for _, statement := range statements {
		if _, err := s.Data.Write.Exec(statement); err != nil {
			t.Fatalf("exec %s: %v", statement, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
}

func assertVersion(t *testing.T, name string, db *sql.DB, want int) {
	t.Helper()

	var got int
	if err := db.QueryRow("PRAGMA user_version").Scan(&got); err != nil {
		t.Fatalf("read %s version: %v", name, err)
	}
	if got != want {
		t.Errorf("%s version = %d, want %d", name, got, want)
	}
}

func assertBackups(t *testing.T, dir string, want ...string) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(dir, "backups"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read backups: %v", err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("backups = %v, want %v", got, want)
	}
}

func openDatabase(t *testing.T, dir string) *core.Database {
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
