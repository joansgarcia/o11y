package core_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/trace/core"
)

func TestIssueIgnoredWithinItsWindowSignalsNothing(t *testing.T) {
	hub := core.NewHub()
	t.Cleanup(hub.Close)
	s := hub.Subscribe()

	hub.Publish(updated("i1", core.StatusOpen))
	hub.Publish(updated("i1", core.StatusIgnored))
	time.Sleep(1500 * time.Millisecond)

	if len(s.Messages()) > 0 {
		got := <-s.Messages()
		t.Errorf("signal = %s of %s, want none", got.Kind, got.Issue.ID)
	}
}

func updated(id string, status core.Status) core.Change {
	return core.Change{Kind: core.IssueUpdated, Issue: core.Issue{ID: id, Status: status}}
}
