package cmd_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core/engine"
)

const purgeTime = 500 * time.Millisecond

func TestServeKeepsEventsForeverByDefault(t *testing.T) {
	dir := t.TempDir()
	recordOldEvent(t, dir, 31)

	serveUntil(t, dir, "http server listening", purgeTime)

	server := startServer(t, dir)
	issues, err := engine.ListIssues(t.Context(), server.Database().Data, "")
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}
	if len(issues) != 1 {
		t.Errorf("issues = %d, want the old one kept", len(issues))
	}
}

func TestServeDeletesEventsOlderThanTheRetentionDays(t *testing.T) {
	dir := t.TempDir()
	recordOldEvent(t, dir, 31)
	t.Setenv("O11Y_RETENTION_DAYS", "30")

	serveUntil(t, dir, "expired Events deleted", 0)
}

func TestServeRejectsInvalidRetentionDays(t *testing.T) {
	for _, days := range []string{"-1", "36501"} {
		t.Run(days, func(t *testing.T) {
			res := execute(t, "serve", "--http=127.0.0.1:0", "--dir="+t.TempDir(), "--retention-days="+days)

			assertFailure(t, res, "invalid retention days "+days)
		})
	}
}

func recordOldEvent(t *testing.T, dir string, days int) {
	t.Helper()

	server := startServer(t, dir)
	projectID := createProject(t, server.Database(), "checkout")
	event := engine.RawEvent{EventID: engine.NewID(), Level: engine.LevelError, Exceptions: []engine.Exception{{Type: "Error", Message: "cart"}}}
	if _, err := engine.Record(t.Context(), server.Database().Data, projectID, time.Now().AddDate(0, 0, -days), event); err != nil {
		t.Fatalf("record event: %v", err)
	}
	server.stop()
}
