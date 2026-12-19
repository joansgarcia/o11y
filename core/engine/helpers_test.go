package engine_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core/engine"
	"github.com/joansgarcia/o11y/core/migrations"
)

const timeout = 15 * time.Second

func openDatabase(t *testing.T, dir string) *engine.Database {
	t.Helper()

	s, err := engine.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	schema, err := migrations.Load(migrations.Files)
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	if err := migrations.Apply(t.Context(), s, schema); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return s
}

func waitPending(t *testing.T, q *engine.Queue, want int) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for q.Pending() != want {
		if time.Now().After(deadline) {
			t.Fatalf("pending = %d, want %d", q.Pending(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func listIssues(t *testing.T, data *engine.DB, projectID string) []engine.Issue {
	t.Helper()

	got, err := engine.ListIssues(t.Context(), data, projectID)
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}
	return got
}
