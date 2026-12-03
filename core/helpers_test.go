package core_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

// timeout bounds a wait that only runs out when the test fails. CI runs every
// package at once on 2 vCPUs with the race detector, where 5 s was too short.
const timeout = 15 * time.Second

func openDatabase(t *testing.T, dir string) *core.Database {
	t.Helper()

	s, err := core.Open(dir)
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

func waitPending(t *testing.T, q *core.Queue, want int) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for q.Pending() != want {
		if time.Now().After(deadline) {
			t.Fatalf("pending = %d, want %d", q.Pending(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func listIssues(t *testing.T, data *core.DB, projectID string) []core.Issue {
	t.Helper()

	got, err := core.ListIssues(t.Context(), data, projectID)
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}
	return got
}
