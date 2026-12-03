package core

import (
	"context"

	"github.com/joansgarcia/trace/tools/subscriptions"
)

// The kinds of change of an Issue.
const (
	// IssueCreated is the first Event of an Issue.
	IssueCreated ChangeKind = "created"
	// IssueUpdated is a later Event of an Issue.
	IssueUpdated ChangeKind = "updated"
	// IssueRegressed is a Regression: an Event for a resolved Issue.
	IssueRegressed ChangeKind = "regressed"
)

type ChangeKind string

type Change struct {
	Kind  ChangeKind
	Issue Issue
}

// PublishChanges wraps process as a processing function of the queue. It
// publishes only after process returns, so a subscriber never sees a change
// before it is committed.
func PublishChanges(publisher subscriptions.Publisher[Change], process func(ctx context.Context, data *DB, event []byte) ([]Change, error), data *DB) func(context.Context, []byte) error {
	return func(ctx context.Context, event []byte) error {
		changes, err := process(ctx, data, event)
		if err != nil {
			return err
		}
		for _, change := range changes {
			publisher.Publish(change)
		}
		return nil
	}
}
