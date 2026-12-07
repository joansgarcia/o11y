package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/joansgarcia/o11y/core"
)

type changeRecorder struct {
	changes []core.Change
}

func (r *changeRecorder) Publish(change core.Change) {
	r.changes = append(r.changes, change)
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
