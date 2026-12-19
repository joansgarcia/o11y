package engine_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/joansgarcia/o11y/core/engine"
)

const day = 24 * time.Hour

func TestRetentionDeletesEventsAsTheyExpire(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		data := openDatabase(t, t.TempDir()).Data
		project := addProject(t, data)
		recordMessage(t, data, project.ID, "cart", time.Now())
		startRetention(t, data, slog.New(slog.DiscardHandler), 30)

		time.Sleep(30 * day)
		synctest.Wait()
		kept := len(listIssues(t, data, project.ID))
		time.Sleep(2 * time.Hour)
		synctest.Wait()

		if left := len(listIssues(t, data, project.ID)); kept != 1 || left != 0 {
			t.Errorf("issues = %d after 30 days and %d two hours later, want 1 and 0", kept, left)
		}
	})
}

func TestRetentionDeletesMoreEventsThanOneBatchHolds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		data := openDatabase(t, t.TempDir()).Data
		project := addProject(t, data)
		for range 1000 {
			recordMessage(t, data, project.ID, "cart", time.Now().Add(-31*day))
		}
		recordMessage(t, data, project.ID, "kept", time.Now())

		startRetention(t, data, slog.New(slog.DiscardHandler), 30)
		synctest.Wait()

		events, err := engine.ListEvents(t.Context(), data, project.ID)
		if err != nil {
			t.Fatalf("list events: %v", err)
		}
		if issues := listIssues(t, data, project.ID); len(events) != 1 || len(issues) != 1 || issues[0].Title != "Error: kept" {
			t.Errorf("left %d Events and issues %+v, want only the recent one", len(events), issues)
		}
	})
}

func TestRetentionLogsTheEventsDeletedBeforeAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		data := openDatabase(t, t.TempDir()).Data
		project := addProject(t, data)
		for range 501 {
			recordMessage(t, data, project.ID, "cart", time.Now().Add(-31*day))
		}
		if _, err := data.Write.ExecContext(t.Context(), "CREATE TRIGGER fail BEFORE DELETE ON issues BEGIN SELECT RAISE(ABORT, 'broken'); END"); err != nil {
			t.Fatalf("create trigger: %v", err)
		}
		var logs bytes.Buffer

		startRetention(t, data, slog.New(slog.NewTextHandler(&logs, nil)), 30)
		synctest.Wait()

		if got := logs.String(); !strings.Contains(got, `msg="expired Events deleted" events=500`) || !strings.Contains(got, "broken") {
			t.Errorf("logs = %q, want the 500 Events deleted and the failure", got)
		}
	})
}

func addProject(t *testing.T, data *engine.DB) engine.Project {
	t.Helper()

	project, _, err := engine.NewProjects(data).Create(t.Context(), "checkout", "checkout")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func recordMessage(t *testing.T, data *engine.DB, projectID, message string, at time.Time) {
	t.Helper()

	event := engine.RawEvent{EventID: engine.NewID(), Level: engine.LevelError, Exceptions: []engine.Exception{{Type: "Error", Message: message}}}
	if _, err := engine.Record(t.Context(), data, projectID, at, event); err != nil {
		t.Fatalf("record event: %v", err)
	}
}

func startRetention(t *testing.T, data *engine.DB, logger *slog.Logger, days int) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		engine.NewRetention(data, logger, days, time.Now).Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-stopped
	})
}
