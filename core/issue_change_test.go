package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/joansgarcia/trace/core"
)

type changeRecorder struct {
	changes []core.Change
}

func (r *changeRecorder) Publish(change core.Change) {
	r.changes = append(r.changes, change)
}

func TestChangesArePublishedAfterTheEventIsCommitted(t *testing.T) {
	r := &changeRecorder{}
	created := core.Change{Kind: core.IssueCreated, Issue: core.Issue{ID: "i1", ProjectID: "p1"}}
	process := core.PublishChanges(r, func(context.Context, *core.DB, []byte) ([]core.Change, error) {
		if len(r.changes) > 0 {
			t.Error("published before the commit")
		}
		return []core.Change{created}, nil
	}, nil)

	if err := process(t.Context(), []byte("a")); err != nil {
		t.Fatalf("process: %v", err)
	}

	if len(r.changes) != 1 || r.changes[0] != created {
		t.Errorf("published = %+v, want [%+v]", r.changes, created)
	}
}

func TestEventThatChangesNothingPublishesNothing(t *testing.T) {
	r := &changeRecorder{}
	process := core.PublishChanges(r, func(context.Context, *core.DB, []byte) ([]core.Change, error) { return nil, nil }, nil)

	if err := process(t.Context(), []byte("a")); err != nil {
		t.Fatalf("process: %v", err)
	}

	if len(r.changes) > 0 {
		t.Errorf("published = %+v, want nothing", r.changes)
	}
}

func TestFailedEventPublishesNothing(t *testing.T) {
	r := &changeRecorder{}
	errBusy := errors.New("database is busy")
	process := core.PublishChanges(r, func(context.Context, *core.DB, []byte) ([]core.Change, error) {
		return []core.Change{{Kind: core.IssueUpdated}}, errBusy
	}, nil)

	if err := process(t.Context(), []byte("a")); !errors.Is(err, errBusy) {
		t.Errorf("err = %v, want %v", err, errBusy)
	}

	if len(r.changes) > 0 {
		t.Errorf("published = %+v, want nothing", r.changes)
	}
}
