package engine_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core/engine"
)

func TestIssueIgnoredWithinItsWindowSignalsNothing(t *testing.T) {
	hub := engine.NewHub()
	t.Cleanup(hub.Close)
	s := hub.Subscribe()

	hub.Publish(updated("i1", engine.StatusOpen))
	hub.Publish(updated("i1", engine.StatusIgnored))
	time.Sleep(1500 * time.Millisecond)

	if len(s.Messages()) > 0 {
		got := <-s.Messages()
		t.Errorf("signal = %s of %s, want none", got.Kind, got.Issue.ID)
	}
}

func updated(id string, status engine.Status) engine.Change {
	return engine.Change{Kind: engine.IssueUpdated, Issue: engine.Issue{ID: id, Status: status}}
}
